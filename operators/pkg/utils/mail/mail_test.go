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

package mail_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"io"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/netgroup-polito/CrownLabs/operators/pkg/utils/mail"
)

func TestMail(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Mail Test Suite")
}

var _ = Describe("Mail", func() {
	var tmpDir string

	var placeholders = mail.Placeholders{
		TenantName:   "Alice",
		TenantEmail:  "alice@example.com",
		PrettyName:   "Instance-1 Pretty",
		InstanceName: "instance-1",
	}

	BeforeEach(func() {
		var err error
		tmpDir, err = os.MkdirTemp("", "mailtest")
		Expect(err).ToNot(HaveOccurred())
	})

	AfterEach(func() {
		Expect(os.RemoveAll(tmpDir)).To(Succeed())
	})

	writeSMTPConfig := func(configDir string, content string) {
		Expect(os.MkdirAll(configDir, 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(configDir, "smtp-config.yaml"), []byte(content), 0o644)).To(Succeed())
	}

	writeTemplates := func(templateDir string) {
		defaultsDir := filepath.Join(templateDir, "defaults")

		Expect(os.MkdirAll(defaultsDir, 0o755)).To(Succeed())

		crownlabsTemplate := "From: {from}\nTo: {tenantEmail}\nSubject: Test\n\n{body}\n{footer}"
		headers := "footer: |\n  --\n  CrownLabs Team"

		Expect(os.WriteFile(filepath.Join(templateDir, "defaults_crownlabs_mail.eml"), []byte(crownlabsTemplate), 0o644)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(templateDir, "defaults_crownlabs_headers.yaml"), []byte(headers), 0o644)).To(Succeed())
	}

	Context("when the SMTP server does not respond after the TLS handshake", func() {
		var (
			client   *mail.Client
			listener net.Listener
		)

		// selfSignedCertificate returns a certificate for 127.0.0.1, and a pool trusting it.
		selfSignedCertificate := func() (tls.Certificate, *x509.CertPool) {
			key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
			Expect(err).ToNot(HaveOccurred())
			template := &x509.Certificate{
				SerialNumber:          big.NewInt(1),
				NotBefore:             time.Now().Add(-time.Hour),
				NotAfter:              time.Now().Add(time.Hour),
				IPAddresses:           []net.IP{net.IPv4(127, 0, 0, 1)},
				IsCA:                  true,
				BasicConstraintsValid: true,
				KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
				ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
			}
			der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
			Expect(err).ToNot(HaveOccurred())
			certificate, err := x509.ParseCertificate(der)
			Expect(err).ToNot(HaveOccurred())
			pool := x509.NewCertPool()
			pool.AddCert(certificate)
			return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, pool
		}

		send := func(ctx context.Context) <-chan error {
			result := make(chan error, 1)
			go func() { result <- client.SendEmail(ctx, placeholders.TenantEmail, "Subject: Test\r\n\r\nHello") }()
			return result
		}

		BeforeEach(func() {
			certificate, pool := selfSignedCertificate()
			var err error
			listener, err = tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
				Certificates: []tls.Certificate{certificate},
				MinVersion:   tls.VersionTLS12,
			})
			Expect(err).ToNot(HaveOccurred())

			// Complete the TLS handshake (on the first read), then never send the SMTP greeting.
			go func() {
				for {
					conn, err := listener.Accept()
					if err != nil {
						return
					}
					go func() {
						defer conn.Close()
						_, _ = io.Copy(io.Discard, conn)
					}()
				}
			}()

			client = &mail.Client{
				SMTPServer: "127.0.0.1",
				SMTPPort:   listener.Addr().(*net.TCPAddr).Port,
				From:       "sender@example.com",
				Timeout:    time.Hour,
			}
			client.SetRootCAs(pool)
		})

		AfterEach(func() {
			Expect(listener.Close()).To(Succeed())
		})

		It("gives up once the timeout expires", func() {
			client.Timeout = 200 * time.Millisecond
			Eventually(send(context.Background()), 5*time.Second).Should(Receive(MatchError(ContainSubstring("i/o timeout"))))
		})

		It("gives up once the context is canceled", func() {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			result := send(ctx)
			Consistently(result, 300*time.Millisecond).ShouldNot(Receive())
			cancel()
			Eventually(result, 5*time.Second).Should(Receive(HaveOccurred()))
		})
	})

	It("fails if SMTP config file is missing", func() {
		configDir := filepath.Join(tmpDir, "config")
		templateDir := filepath.Join(tmpDir, "templates")
		Expect(os.MkdirAll(templateDir, 0o755)).To(Succeed())

		client, err := mail.NewMailClientFromFilesystem(configDir, templateDir)
		Expect(client).To(BeNil())
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("failed to open SMTP config file"))
	})

	It("fails if SMTP config has missing fields", func() {
		configDir := filepath.Join(tmpDir, "config")
		templateDir := filepath.Join(tmpDir, "templates")
		writeSMTPConfig(configDir, `
smtpServer: "smtp.example.com"
smtpPort: "587"
smtpUsername: "user"
smtpPassword: "pass"
`)
		Expect(os.MkdirAll(templateDir, 0o755)).To(Succeed())

		client, err := mail.NewMailClientFromFilesystem(configDir, templateDir)
		Expect(client).To(BeNil())
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("one or more required SMTP configuration parameters are missing"))
	})

	Context("with correct SMTP config and templates", func() {
		var client *mail.Client

		BeforeEach(func() {
			configDir := filepath.Join(tmpDir, "config")
			templateDir := filepath.Join(tmpDir, "templates")

			writeSMTPConfig(configDir, `
smtpServer: "smtp.example.com"
smtpPort: "587"
smtpIdentity: "identity"
smtpUsername: "user"
smtpPassword: "pass"
smtpFrom: "sender@example.com"
`)
			writeTemplates(templateDir)

			var err error
			client, err = mail.NewMailClientFromFilesystem(configDir, templateDir)
			Expect(err).ToNot(HaveOccurred())
		})

		It("creates a client with proper SMTP settings", func() {
			Expect(client.SMTPServer).To(Equal("smtp.example.com"))
			Expect(client.SMTPPort).To(Equal(587))
			Expect(client.From).To(Equal("sender@example.com"))
		})

		It("combines template, headers, and content", func() {

			content := map[string]string{
				"tenantEmail": placeholders.TenantEmail,
				"body":        "Hello world",
			}
			email, err := client.PrepareFinalEmail(content)
			Expect(err).ToNot(HaveOccurred())
			Expect(email).To(ContainSubstring("From: sender@example.com"))
			Expect(email).To(ContainSubstring("Hello world"))
			Expect(email).To(ContainSubstring("CrownLabs Team"))
		})

		It("fails PrepareFinalEmail if template file is missing", func() {
			clientNoTemplate := &mail.Client{
				From:        client.From,
				TemplateDir: filepath.Join(tmpDir, "empty_templates"),
			}
			email, err := clientNoTemplate.PrepareFinalEmail(map[string]string{})
			Expect(email).To(BeEmpty())
			Expect(err).To(HaveOccurred())
		})

		It("handles empty placeholders correctly", func() {
			contentMap := map[string]string{
				"tenantName":   "",
				"tenantEmail":  "",
				"prettyName":   "",
				"instanceName": "",
				"footer":       "--\nCrownLabs Team",
				"body":         "Hello world",
				"from":         client.From,
			}
			email, err := client.PrepareFinalEmail(contentMap)
			Expect(err).ToNot(HaveOccurred())
			Expect(email).To(ContainSubstring("From: sender@example.com"))
			Expect(email).To(ContainSubstring("--\nCrownLabs Team"))
		})

		It("replaces all placeholders correctly in the email", func() {
			contentMap := map[string]string{
				"tenantName":   placeholders.TenantName,
				"tenantEmail":  placeholders.TenantEmail,
				"prettyName":   placeholders.PrettyName,
				"instanceName": placeholders.InstanceName,
				"footer":       "--\nCrownLabs Team",
				"body":         "Hello Alice, your instance Instance-1 Pretty (Instance-1) is ready!",
				"from":         client.From,
			}

			email, err := client.PrepareFinalEmail(contentMap)
			Expect(err).ToNot(HaveOccurred())

			// Check that placeholders are correctly replaced
			Expect(email).To(ContainSubstring("From: sender@example.com"))
			Expect(email).To(ContainSubstring("To: " + placeholders.TenantEmail))
			Expect(email).To(ContainSubstring("Hello Alice, your instance Instance-1 Pretty (Instance-1) is ready!"))
			Expect(email).To(ContainSubstring("--\nCrownLabs Team"))
		})

		It("inserts the content values in the email as they are", func() {
			email, err := client.PrepareFinalEmail(map[string]string{
				"tenantEmail": placeholders.TenantEmail,
				"body":        "Costs $1 $$ {from} { footer }",
			})
			Expect(err).ToNot(HaveOccurred())
			Expect(email).To(ContainSubstring("Costs $1 $$ {from} { footer }"))
		})

		Context("when processing an email content template", func() {
			const contentTemplate = "to: |-\n  { tenantEmail }\n" +
				"subject: |-\n  Added to { workspacePrettyName }\n" +
				"plaintext_content: |-\n  Added to { workspacePrettyName } as { workspaceRole }.\n" +
				"html_content: |-\n  <p>Added to <strong>{ workspacePrettyName }</strong> as { workspaceRole }.</p>\n"

			process := func(workspacePrettyName string) map[string]string {
				Expect(os.WriteFile(filepath.Join(client.TemplateDir, "content.yaml"), []byte(contentTemplate), 0o644)).To(Succeed())
				content, err := client.ProcessEmailContentTemplate("content.yaml", &mail.Placeholders{
					TenantEmail:         placeholders.TenantEmail,
					WorkspacePrettyName: workspacePrettyName,
					WorkspaceRole:       "user",
				})
				Expect(err).ToNot(HaveOccurred())
				return content
			}

			It("inserts dollar signs and placeholders in the values as they are", func() {
				Expect(process("Costs $1 $$ {tenantEmail}")).To(HaveKeyWithValue(
					"plaintext_content", "Added to Costs $1 $$ {tenantEmail} as user."))
			})

			It("escapes the values in the HTML fields only", func() {
				content := process(`R&D <Intro> "1"`)
				Expect(content).To(HaveKeyWithValue("html_content",
					"<p>Added to <strong>R&amp;D &lt;Intro&gt; &#34;1&#34;</strong> as user.</p>"))
				Expect(content).To(HaveKeyWithValue("plaintext_content", `Added to R&D <Intro> "1" as user.`))
				Expect(content).To(HaveKeyWithValue("subject", `Added to R&D <Intro> "1"`))
			})

			It("keeps the line breaks in the values out of the headers and of the template structure", func() {
				content := process("Evil\n  Bcc: bob@example.com\nhtml_content: injected")
				Expect(content).To(HaveLen(4))
				Expect(content).To(HaveKeyWithValue("to", placeholders.TenantEmail))
				Expect(content).To(HaveKeyWithValue("subject", "Added to Evil   Bcc: bob@example.com html_content: injected"))
				Expect(content).To(HaveKeyWithValue("plaintext_content",
					"Added to Evil\n  Bcc: bob@example.com\nhtml_content: injected as user."))
			})

			It("fails if the template is empty", func() {
				Expect(os.WriteFile(filepath.Join(client.TemplateDir, "empty.yaml"), nil, 0o644)).To(Succeed())
				_, err := client.ProcessEmailContentTemplate("empty.yaml", &placeholders)
				Expect(err).To(MatchError(ContainSubstring("is empty")))
			})
		})
	})
})
