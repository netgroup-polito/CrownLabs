// Copyright 2020-2026 Politecnico di Torino
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package mail provides utilities for sending templated emails via SMTP.
// It supports loading configuration and templates from Kubernetes ConfigMaps,
// formatting email content with dynamic placeholders, and sending messages
// using standard SMTP authentication.
package mail

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"html"
	"io"
	"net/mail"
	"net/smtp"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gopkg.in/yaml.v3"
	ctrl "sigs.k8s.io/controller-runtime"
)

// Client is a simple SMTP client for sending emails.
type Client struct {
	SMTPServer  string
	SMTPPort    int
	Auth        smtp.Auth
	From        string
	TemplateDir string

	// Timeout bounds the whole delivery of each email, from the connection to the SMTP server to
	// its closure. DefaultTimeout is used if it is not positive.
	Timeout time.Duration

	// rootCAs are the certificate authorities trusted for the SMTP server: the system ones if nil.
	// Only the tests change it.
	rootCAs *x509.CertPool
}

const (
	// CrownlabsMailTemplatePath is the default path for the CrownLabs email template.
	CrownlabsMailTemplatePath string = "defaults_crownlabs_mail.eml"
	// HeaderFooterTemplatePath is the default path for the header/footer template.
	HeaderFooterTemplatePath string = "defaults_crownlabs_headers.yaml"

	// DefaultTimeout is the default value of Client.Timeout.
	DefaultTimeout = 10 * time.Second
)

// Placeholders is a struct that holds the placeholders values for the email content.
// Each field corresponds to a placeholder in the email template.
// The `name` tag specifies the placeholder name to be used in the template.
// e.g. `{tenantName}` will be replaced with the value of `TenantName` field.
type Placeholders struct {
	TenantName    string `name:"tenantName"`
	TenantEmail   string `name:"tenantEmail"`
	PrettyName    string `name:"prettyName"`
	InstanceName  string `name:"instanceName"`
	RemainingTime string `name:"remainingTime"`

	WorkspacePrettyName string `name:"workspacePrettyName"`
	WorkspaceRole       string `name:"workspaceRole"`
}

// NewMailClientFromFilesystem creates a new Client instance that reads configs and templates from filesystem paths.
func NewMailClientFromFilesystem(configDir, templateDir string) (*Client, error) {
	// Load SMTP configuration from filesystem
	configPath := filepath.Join(configDir, "smtp-config.yaml")

	configFile, err := os.Open(filepath.Clean(configPath))
	if err != nil {
		return nil, fmt.Errorf("failed to open SMTP config file %s: %w", configPath, err)
	}
	defer configFile.Close()

	configData, err := io.ReadAll(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read SMTP config file: %w", err)
	}

	var smtpConfigData map[string]string
	if err := yaml.Unmarshal(configData, &smtpConfigData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal smtp-config.yaml: %w", err)
	}

	smtpServer := smtpConfigData["smtpServer"]
	smtpPortStr := smtpConfigData["smtpPort"]
	smtpIdentity := smtpConfigData["smtpIdentity"]
	smtpUsername := smtpConfigData["smtpUsername"]
	smtpPassword := smtpConfigData["smtpPassword"]
	smtpFrom := smtpConfigData["smtpFrom"]

	if smtpServer == "" || smtpPortStr == "" ||
		smtpUsername == "" || smtpPassword == "" || smtpFrom == "" {
		return nil, fmt.Errorf("one or more required SMTP configuration parameters are missing")
	}

	smtpPort, err := strconv.Atoi(smtpPortStr)
	if err != nil {
		return nil, fmt.Errorf("invalid smtpPort value '%s': %w", smtpPortStr, err)
	}

	auth := smtp.PlainAuth(smtpIdentity, smtpUsername, smtpPassword, smtpServer)
	return &Client{
		SMTPServer:  smtpServer,
		SMTPPort:    smtpPort,
		Auth:        auth,
		From:        smtpFrom,
		TemplateDir: templateDir,
	}, nil
}

// getPlaceholderMap returns a map of placeholder where the key is the placeholder name and the value is the placeholder value.
func getPlaceholderMap(placeholders *Placeholders) map[string]string {
	if placeholders == nil {
		return make(map[string]string)
	}

	placeholdersType := reflect.TypeOf(placeholders)
	placeholdersValue := reflect.ValueOf(placeholders)

	// Handle pointer to struct
	if placeholdersType.Kind() == reflect.Pointer {
		if placeholdersValue.IsNil() {
			return make(map[string]string)
		}
		placeholdersType = placeholdersType.Elem()
		placeholdersValue = placeholdersValue.Elem()
	}

	placeholdersMap := make(map[string]string)
	for i := 0; i < placeholdersType.NumField(); i++ {
		structField := placeholdersType.Field(i)

		fieldName := structField.Tag.Get("name")
		if fieldName == "" {
			fieldName = structField.Name
		}

		fieldValue := placeholdersValue.Field(i)

		// Skip unexported fields that can't be accessed
		if !fieldValue.CanInterface() {
			continue
		}
		value := fmt.Sprintf("%v", fieldValue.Interface())

		placeholdersMap[fieldName] = value
	}

	return placeholdersMap
}

// placeholderPattern matches a placeholder, in both the {key} and { key } formats, capturing its key.
var placeholderPattern = regexp.MustCompile(`\{\s*([^{}\s]+)\s*\}`)

// headerLineBreaks replaces line breaks with spaces, as a line break in a header would start a new header.
var headerLineBreaks = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ")

// replacePlaceholders replaces, in a single pass, each placeholder in content with its value, passed
// through escape (if not nil). Values are inserted as they are: neither the placeholders nor the `$`
// they contain are expanded. Placeholders without a value are left untouched.
func replacePlaceholders(content string, values map[string]string, escape func(string) string) string {
	return placeholderPattern.ReplaceAllStringFunc(content, func(placeholder string) string {
		value, ok := values[placeholderPattern.FindStringSubmatch(placeholder)[1]]
		if !ok {
			return placeholder
		}
		if escape != nil {
			value = escape(value)
		}
		return value
	})
}

// placeholderEscaper returns how the placeholder values are to be escaped in the given field of an
// email content template: HTML-escaped in the HTML fields, as they are in the plain text ones, and
// on a single line in the others, which end up in the email headers (e.g., subject).
func placeholderEscaper(field string) func(string) string {
	switch {
	case strings.HasPrefix(field, "html_"):
		return html.EscapeString
	case strings.HasPrefix(field, "plaintext_"):
		return nil
	default:
		return headerLineBreaks.Replace
	}
}

// SendCrownLabsMail sends an email using the SMTP server configured in the Client.
func (m *Client) SendCrownLabsMail(ctx context.Context, emailContentTemplatePath string, ph *Placeholders) error {
	log := ctrl.LoggerFrom(ctx)

	if emailContentTemplatePath == "" {
		return fmt.Errorf("email content template path is required")
	}

	emailContent, err := m.processEmailContentTemplate(emailContentTemplatePath, ph)
	if err != nil {
		log.Error(err, "Failed to process email content template")
		return err
	}

	formattedEmail, err := m.PrepareFinalEmail(emailContent)
	if err != nil {
		log.Error(err, "Failed to prepare final email")
		return err
	}

	return m.sendEmail(ctx, ph.TenantEmail, formattedEmail)
}

// readTemplateFile reads a template file from the filesystem.
func (m *Client) readTemplateFile(templatePath string) ([]byte, error) {
	fullPath := filepath.Join(m.TemplateDir, templatePath)

	file, err := os.Open(filepath.Clean(fullPath))
	if err != nil {
		return nil, fmt.Errorf("failed to open template file %s: %w", fullPath, err)
	}
	defer file.Close()

	return io.ReadAll(file)
}

// processEmailContentTemplate loads and processes the content template file.
func (m *Client) processEmailContentTemplate(templatePath string, ph *Placeholders) (map[string]string, error) {
	// Get the email content template
	emailContentTemplate, err := m.readTemplateFile(templatePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read email content template: %w", err)
	}

	// Parse content template YAML to extract content fields
	var emailValues map[string]string
	if err := yaml.Unmarshal(emailContentTemplate, &emailValues); err != nil {
		return nil, fmt.Errorf("failed to parse email content template: %w", err)
	}
	if len(emailValues) == 0 {
		return nil, fmt.Errorf("email content template %s is empty", templatePath)
	}

	// Convert placeholders struct to a map
	phMap := getPlaceholderMap(ph)

	// Substitute placeholders field by field, once the template has been parsed, so that the values
	// cannot alter its structure, and each is escaped according to where it ends up.
	for field, content := range emailValues {
		emailValues[field] = replacePlaceholders(content, phMap, placeholderEscaper(field))
	}

	return emailValues, nil
}

// parseDomain extracts the domain from an email address.
func parseDomain(email string) (string, error) {
	address, err := mail.ParseAddress(email)
	if err != nil {
		return "", fmt.Errorf("failed to parse email address from %q: %w", email, err)
	}

	at := strings.LastIndex(address.Address, "@")
	if at == -1 || at == len(address.Address)-1 {
		return "", fmt.Errorf("invalid email address, missing or misplaced @: %q", address.Address)
	}
	return strings.ToLower(address.Address[at+1:]), nil
}

// generateMessageID generates a unique message ID based on the sender's email domain.
func generateMessageID(from string) (string, error) {
	domain, err := parseDomain(from)
	if err != nil {
		return "", fmt.Errorf("failed to parse domain from email address %q: %w", from, err)
	}

	messageID := fmt.Sprintf("<%s@%s>", uuid.NewString(), domain)
	return messageID, nil
}

// PrepareFinalEmail prepares the final email by combining the base template with content.
func (m *Client) PrepareFinalEmail(emailContent map[string]string) (string, error) {
	// Get the entire email template
	crownlabsEmailTemplate, err := m.readTemplateFile(CrownlabsMailTemplatePath)
	if err != nil {
		return "", fmt.Errorf("failed to read email template: %w", err)
	}

	// Get headers template
	headerFooterTemplate, err := m.readTemplateFile(HeaderFooterTemplatePath)
	if err != nil {
		return "", fmt.Errorf("failed to read header/footer template: %w", err)
	}

	// Parse headers template
	var headerFooter map[string]string
	if err := yaml.Unmarshal(headerFooterTemplate, &headerFooter); err != nil {
		return "", fmt.Errorf("failed to parse header/footer template: %w", err)
	}

	// Add headers and footers to the email content map
	for key, value := range headerFooter {
		emailContent[key] = value
	}

	// Add sender info to email content
	emailContent["from"] = m.From

	// Add unique message ID to email
	messageID, err := generateMessageID(m.From)
	if err != nil {
		return "", fmt.Errorf("failed to generate message ID: %w", err)
	}
	emailContent["message-id"] = messageID

	// Add date to email content
	emailContent["date"] = time.Now().Format(time.RFC1123Z)

	if len(crownlabsEmailTemplate) == 0 {
		return "", fmt.Errorf("email template %s is empty", CrownlabsMailTemplatePath)
	}

	// Substitute placeholders with formatted content, already escaped by processEmailContentTemplate
	return replacePlaceholders(string(crownlabsEmailTemplate), emailContent, nil), nil
}

// sendEmail sends the email to the recipient using SSL/TLS connection. The whole SMTP session is
// bounded by the Client timeout and by the context, so that an unresponsive server cannot block the
// caller (e.g., a reconciler worker) indefinitely.
func (m *Client) sendEmail(ctx context.Context, recipient, emailContent string) error {
	msg := []byte(emailContent)
	address := fmt.Sprintf("%s:%d", m.SMTPServer, m.SMTPPort)
	to := []string{recipient}

	timeout := m.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	dialer := tls.Dialer{
		Config: &tls.Config{
			ServerName: m.SMTPServer,
			MinVersion: tls.VersionTLS12,
			RootCAs:    m.rootCAs,
		},
	}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("failed to establish TLS connection: %w", err)
	}
	defer conn.Close()

	// DialContext bounds the connection establishment (TLS handshake included) only: the deadline
	// bounds the SMTP commands that follow as well, which are interrupted also if the context is
	// canceled earlier (e.g., the operator is shutting down).
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return fmt.Errorf("failed to set the SMTP connection deadline: %w", err)
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Now()) })
	defer stop()

	client, err := smtp.NewClient(conn, m.SMTPServer)
	if err != nil {
		return fmt.Errorf("failed to create SMTP client: %w", err)
	}
	defer func() {
		_ = client.Quit()
		_ = client.Close()
	}()

	if err := client.Auth(m.Auth); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}
	if err := client.Mail(m.From); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}
	for _, addr := range to {
		if err := client.Rcpt(addr); err != nil {
			return fmt.Errorf("failed to set recipient %s: %w", addr, err)
		}
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to get data writer: %w", err)
	}

	if _, err := writer.Write(msg); err != nil {
		_ = writer.Close()
		return fmt.Errorf("failed to write message: %w", err)
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to close data writer: %w", err)
	}

	return nil
}
