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

package mail

import (
	"context"
	"crypto/x509"
)

// ProcessEmailContentTemplate exposes processEmailContentTemplate to the tests.
func (m *Client) ProcessEmailContentTemplate(templatePath string, ph *Placeholders) (map[string]string, error) {
	return m.processEmailContentTemplate(templatePath, ph)
}

// SendEmail exposes sendEmail to the tests.
func (m *Client) SendEmail(ctx context.Context, recipient, emailContent string) error {
	return m.sendEmail(ctx, recipient, emailContent)
}

// SetRootCAs sets the certificate authorities trusted for the SMTP server.
func (m *Client) SetRootCAs(rootCAs *x509.CertPool) {
	m.rootCAs = rootCAs
}
