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

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	admissionv1 "k8s.io/api/admission/v1"
	authv1 "k8s.io/api/authentication/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	ctrlcommon "github.com/netgroup-polito/CrownLabs/operators/pkg/controller/common"
)

type webhookTestManager struct {
	manager.Manager
	scheme *runtime.Scheme
	client client.Client
	server webhook.Server
}

func (m *webhookTestManager) GetConfig() *rest.Config          { return &rest.Config{} }
func (m *webhookTestManager) GetScheme() *runtime.Scheme       { return m.scheme }
func (m *webhookTestManager) GetClient() client.Client         { return m.client }
func (m *webhookTestManager) GetAPIReader() client.Reader      { return m.client }
func (m *webhookTestManager) GetWebhookServer() webhook.Server { return m.server }

func TestRegisteredWebhookAdmission(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := clv1alpha2.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	mgr := &webhookTestManager{
		scheme: scheme,
		client: fake.NewClientBuilder().WithScheme(scheme).Build(),
		server: webhook.NewServer(webhook.Options{}),
	}
	if err := setupTenantWebhook(mgr, ctrlcommon.NewLabel("crownlabs.polito.it/op-sel", "test"), nil); err != nil {
		t.Fatal(err)
	}
	if err := setupInstanceWebhook(mgr); err != nil {
		t.Fatal(err)
	}
	if err := setupInstanceSnapshotWebhook(mgr); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		path      string
		object    runtime.Object
		oldObject runtime.Object
		operation admissionv1.Operation
		groups    []string
		denied    bool
		patch     string
	}{
		{name: "tenant validator create", path: TenantValidatorWebhookPath, object: &clv1alpha2.Tenant{}, operation: admissionv1.Create, groups: []string{"system:masters"}},
		{name: "tenant validator update", path: TenantValidatorWebhookPath, object: &clv1alpha2.Tenant{}, operation: admissionv1.Update, groups: []string{"system:masters"}},
		{name: "tenant defaulter create", path: TenantDefaulterWebhookPath, object: &clv1alpha2.Tenant{}, operation: admissionv1.Create, patch: "op-sel"},
		{name: "tenant defaulter update", path: TenantDefaulterWebhookPath, object: &clv1alpha2.Tenant{}, operation: admissionv1.Update},
		{
			name:      "tenant selector change without bypass",
			path:      TenantDefaulterWebhookPath,
			object:    &clv1alpha2.Tenant{ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"crownlabs.polito.it/op-sel": "new"}}},
			oldObject: &clv1alpha2.Tenant{ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"crownlabs.polito.it/op-sel": "old"}}},
			operation: admissionv1.Update,
			patch:     "old",
		},
		{name: "instance validator create", path: InstanceValidatorWebhookPath, object: &clv1alpha2.Instance{}, operation: admissionv1.Create, denied: true},
		{name: "instance validator update", path: InstanceValidatorWebhookPath, object: &clv1alpha2.Instance{}, operation: admissionv1.Update},
		{name: "snapshot validator create", path: InstanceSnapshotValidatorWebhookPath, object: &clv1alpha2.InstanceSnapshot{}, operation: admissionv1.Create, groups: []string{"system:masters"}},
		{name: "snapshot validator update", path: InstanceSnapshotValidatorWebhookPath, object: &clv1alpha2.InstanceSnapshot{}, operation: admissionv1.Update},
		{name: "snapshot validator rejects missing owner", path: InstanceSnapshotValidatorWebhookPath, object: &clv1alpha2.InstanceSnapshot{}, operation: admissionv1.Create, denied: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := json.Marshal(tt.object)
			if err != nil {
				t.Fatal(err)
			}
			req := admissionv1.AdmissionReview{
				TypeMeta: metav1.TypeMeta{APIVersion: "admission.k8s.io/v1", Kind: "AdmissionReview"},
				Request: &admissionv1.AdmissionRequest{
					UID: "test", Name: "test", Operation: tt.operation,
					UserInfo: authv1.UserInfo{Username: "test", Groups: tt.groups},
					Object:   runtime.RawExtension{Raw: raw},
				},
			}
			if tt.operation == admissionv1.Update {
				oldRaw := raw
				if tt.oldObject != nil {
					oldRaw, err = json.Marshal(tt.oldObject)
					if err != nil {
						t.Fatal(err)
					}
				}
				req.Request.OldObject = runtime.RawExtension{Raw: oldRaw}
			}
			body, err := json.Marshal(req)
			if err != nil {
				t.Fatal(err)
			}
			httpReq := httptest.NewRequest(http.MethodPost, tt.path, bytes.NewReader(body))
			httpReq.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			mgr.server.WebhookMux().ServeHTTP(recorder, httpReq)
			if recorder.Code != http.StatusOK {
				t.Fatalf("HTTP status = %d, body = %s", recorder.Code, recorder.Body.String())
			}
			var response admissionv1.AdmissionReview
			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			if response.Response == nil || response.Response.Allowed == tt.denied ||
				(response.Response.Result != nil && response.Response.Result.Code >= http.StatusInternalServerError) {
				t.Fatalf("unexpected admission response: %s", recorder.Body.String())
			}
			if tt.patch != "" && !strings.Contains(string(response.Response.Patch), tt.patch) {
				t.Fatalf("expected patch containing %q, got %s", tt.patch, response.Response.Patch)
			}
		})
	}
}
