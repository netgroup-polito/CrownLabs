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

package examagent

import (
	"fmt"
	"net/http"

	"github.com/go-logr/logr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
)

// TemplateHandler is the handler for the TemplateAdapter.
type TemplateHandler struct {
	Log    logr.Logger
	Client client.Client
}

// TemplateAdapter represents a Template within the examagent.
type TemplateAdapter struct {
	Name       string      `json:"name"`
	PrettyName string      `json:"prettyName"`
	Persistent bool        `json:"persistent"`
	CreatedAt  metav1.Time `json:"createdAt"`
}

func supportsExamTemplate(template *clv1alpha2.Template) bool {
	if len(template.Spec.EnvironmentList) != 1 {
		return false
	}
	environmentType := template.Spec.EnvironmentList[0].EnvironmentType
	return environmentType == clv1alpha2.ClassStandalone || environmentType == clv1alpha2.ClassLocalVM
}

func validateExamTemplate(template *clv1alpha2.Template) error {
	if !supportsExamTemplate(template) {
		return fmt.Errorf("%w: template %q must have a single Standalone or LocalVM environment", errInvalidTemplate, template.Name)
	}
	return nil
}

// ServeHTTP is the handler for the TemplateAdapter.
func (th *TemplateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log := th.Log.WithValues("remote-ip", r.Header.Get(XForwardedFor), "method", r.Method, "path", r.URL.Path)

	log.Info("processing request", "query", r.URL.RawQuery)

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	templates := clv1alpha2.TemplateList{}
	if err := th.Client.List(r.Context(), &templates, client.InNamespace(Options.Namespace)); err != nil {
		log.Error(err, "unable to list templates")
		http.Error(w, "Error retrieving templates", http.StatusInternalServerError)
		return
	}

	agentTemplates := make([]TemplateAdapter, 0, len(templates.Items))

	for i := range templates.Items {
		template := &templates.Items[i]
		if !supportsExamTemplate(template) {
			continue
		}
		agentTemplates = append(agentTemplates, TemplateAdapter{
			Name:       template.Name,
			PrettyName: template.Spec.PrettyName,
			CreatedAt:  template.CreationTimestamp,
			Persistent: template.Spec.EnvironmentList[0].Persistent,
		})
	}

	if err := WriteJSON(w, http.StatusOK, agentTemplates); err != nil {
		log.Error(err, "unable to write templates response")
	}
}
