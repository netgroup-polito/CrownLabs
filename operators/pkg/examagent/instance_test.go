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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-logr/logr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/klog/v2/textlogger"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

func TestInstanceCustomizationURLs(t *testing.T) {
	template := examTemplate("exam", clv1alpha2.Environment{Name: "desktop", EnvironmentType: clv1alpha2.ClassStandalone})
	kubeClient := examClientBuilder(t, template).Build()
	var logs bytes.Buffer
	logger := textlogger.NewLogger(textlogger.NewConfig(textlogger.Output(&logs)))
	handler := &InstanceHandler{Log: logger, Client: kubeClient, AdapterEndpoint: "/instance"}
	const endpoint = "/api/instance/exam-1"
	const statusURL = "https://example.test/status?token=private"
	const body = `{
		"id": "exam-1",
		"template": "exam",
		"customizationUrls": {
			"contentOrigin": "https://example.test/origin",
			"contentDestination": "https://example.test/destination",
			"statusCheck": "` + statusURL + `"
		},
		"labels": {"crownlabs.qtype.moodle.org/quizid": "42"}
	}`

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPut, endpoint, strings.NewReader(body)))
	if response.Code != http.StatusCreated {
		t.Fatalf("PUT status = %d, want %d: %s", response.Code, http.StatusCreated, response.Body)
	}
	var returned InstanceAdapter
	if err := json.Unmarshal(response.Body.Bytes(), &returned); err != nil {
		t.Fatal(err)
	}
	want := CustomizationUrls{
		ContentOrigin:      "https://example.test/origin",
		ContentDestination: "https://example.test/destination",
		StatusCheck:        statusURL,
	}
	if returned.ID != "exam-1" || returned.CustomizationUrls != want {
		t.Fatalf("PUT response = %+v, want exam-1 with customization URLs %+v", returned, want)
	}

	response = httptest.NewRecorder()
	legacyBody := strings.NewReader(`{"template":"exam","contentUrls":{"origin":"legacy-origin","destination":"legacy-destination"}}`)
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPut, endpoint, legacyBody))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("PUT with contentUrls returned %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body)
	}

	var stored clv1alpha2.Instance
	key := client.ObjectKey{Namespace: Options.Namespace, Name: "exam-1"}
	if err := kubeClient.Get(t.Context(), key, &stored); err != nil {
		t.Fatal(err)
	}
	wantContent := clv1alpha2.InstanceContentUrls{Origin: want.ContentOrigin, Destination: want.ContentDestination}
	if got := stored.Spec.ContentUrls["desktop"]; len(stored.Spec.ContentUrls) != 1 || got != wantContent {
		t.Fatalf("stored content URLs = %v, want desktop: %+v", stored.Spec.ContentUrls, wantContent)
	}
	if stored.Spec.StatusCheckURL != want.StatusCheck {
		t.Fatalf("stored status-check URL = %q, want %q", stored.Spec.StatusCheckURL, want.StatusCheck)
	}

	response = httptest.NewRecorder()
	bodyWithUnexpectedField := strings.NewReader(`{"customizationUrls":{"` + statusURL + `":true}}`)
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPut, endpoint, bodyWithUnexpectedField))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("PUT with an unexpected customization field returned %d, want %d", response.Code, http.StatusBadRequest)
	}
	if strings.Contains(logs.String(), "https://example.test/") {
		t.Fatal("request logging included a customization URL")
	}
}

func TestInstancePutID(t *testing.T) {
	template := examTemplate("exam", clv1alpha2.Environment{Name: "desktop", EnvironmentType: clv1alpha2.ClassStandalone})
	kubeClient := examClientBuilder(t, template).Build()
	mux := examInstanceMux(kubeClient)
	const endpoint = "/api/instance/exam-1"

	for _, tc := range []struct {
		path, body string
		wantStatus int
	}{
		{"/api/instance/", `{"id":"exam-1","template":"exam"}`, http.StatusBadRequest},
		{endpoint, `{"template":"exam"}`, http.StatusCreated},
		{endpoint, `{"template":"exam","labels":{"source":"moodle"}}`, http.StatusOK},
		{endpoint, `{"template":"exam","labels":{"source":"moodle"}}`, http.StatusOK},
		{endpoint, `{"id":"other-exam","template":"exam","running":false}`, http.StatusBadRequest},
	} {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodPut, tc.path, strings.NewReader(tc.body)))
		if response.Code != tc.wantStatus {
			t.Fatalf("PUT %s returned %d, want %d: %s", tc.path, response.Code, tc.wantStatus, response.Body)
		}
		if tc.wantStatus == http.StatusCreated || tc.wantStatus == http.StatusOK {
			result := response.Result()
			if err := result.Body.Close(); err != nil {
				t.Fatal(err)
			}
			if got := result.Header.Get("Content-Type"); got != "application/json" {
				t.Fatalf("PUT %s with status %d returned Content-Type %q, want application/json", tc.path, result.StatusCode, got)
			}
		}
	}

	var stored clv1alpha2.Instance
	key := client.ObjectKey{Namespace: Options.Namespace, Name: "exam-1"}
	if err := kubeClient.Get(t.Context(), key, &stored); err != nil {
		t.Fatal(err)
	}
	if stored.Spec.PrettyName != "Exam exam-1" || !stored.Spec.Running {
		t.Fatalf("instance spec changed unexpectedly: prettyName=%q, running=%v", stored.Spec.PrettyName, stored.Spec.Running)
	}
}

func TestInstanceGetAllowlist(t *testing.T) {
	kubeClient := examClientBuilder(t, runningExamInstance()).Build()
	mux := examInstanceMux(kubeClient)

	for _, tc := range []struct {
		name       string
		path       string
		ip         string
		wantStatus int
		wantJSON   bool
	}{
		{"unrestricted instance", "/api/instance/exam-1", "", http.StatusOK, true},
		{"unrestricted list", "/api/instances/", "", http.StatusOK, true},
		{"allowlisted instance", "/api/instance/exam-1", "192.0.2.1", http.StatusOK, true},
		{"allowlisted missing instance", "/api/instance/missing", "192.0.2.1", http.StatusNotFound, true},
		{"public redirect", "/api/instance/exam-1", "203.0.113.1", http.StatusFound, false},
		{"public missing instance", "/api/instance/missing", "203.0.113.1", http.StatusNotFound, false},
		{"allowlisted list", "/api/instances/", "192.0.2.1", http.StatusOK, true},
		{"public list", "/api/instances/", "203.0.113.1", http.StatusForbidden, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.ip != "" {
				setExamAllowlist(t)
			}
			request := httptest.NewRequest(http.MethodGet, tc.path, http.NoBody)
			request.Header.Set("Accept", "application/json")
			request.Header.Set(XForwardedFor, tc.ip)
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != tc.wantStatus {
				t.Fatalf("GET status = %d, want %d: %s", response.Code, tc.wantStatus, response.Body)
			}
			if tc.wantJSON {
				if got := response.Header().Get("Content-Type"); got != "application/json" {
					t.Errorf("Content-Type = %q, want application/json", got)
				}
				if tc.wantStatus == http.StatusOK && !strings.Contains(response.Body.String(), `"statusCheck":"https://example.test/status?token=private"`) {
					t.Errorf("allowlisted JSON omitted status-check URL: %s", response.Body)
				}
			} else if json.Valid(response.Body.Bytes()) || strings.Contains(response.Body.String(), "token=private") {
				t.Errorf("public GET returned instance JSON or exposed the status-check URL: %s", response.Body)
			}
			if tc.wantStatus == http.StatusFound && response.Header().Get("Location") != "https://exam.example.test/desktop/" {
				t.Errorf("redirect Location = %q", response.Header().Get("Location"))
			}
		})
	}
}

func TestResponseContentTypes(t *testing.T) {
	pending := runningExamInstance()
	pending.Name = "starting"
	pending.Status.Phase = ""
	template := examTemplate("exam", clv1alpha2.Environment{Name: "desktop", EnvironmentType: clv1alpha2.ClassStandalone})
	kubeClient := examClientBuilder(t, runningExamInstance(), pending, template).Build()
	setExamAllowlist(t)
	mux := examInstanceMux(kubeClient)
	mux.Handle("/api/templates/", &TemplateHandler{Log: logr.Discard(), Client: kubeClient})

	const (
		allowedIP = "192.0.2.1"
		publicIP  = "203.0.113.1"
		instance  = "/api/instance/exam-1"
		jsonType  = "application/json"
		htmlType  = "text/html; charset=utf-8"
		textType  = "text/plain; charset=utf-8"
	)
	for _, tc := range []struct {
		method, path, ip string
		status           int
		contentType      string
	}{
		{http.MethodGet, "/api/templates/", allowedIP, http.StatusOK, jsonType},
		{http.MethodPost, "/api/templates/", allowedIP, http.StatusMethodNotAllowed, textType},
		{http.MethodGet, "/api/instances/", allowedIP, http.StatusOK, jsonType},
		{http.MethodGet, "/api/instances/", publicIP, http.StatusForbidden, textType},
		{http.MethodGet, instance, publicIP, http.StatusFound, htmlType},
		{http.MethodGet, "/api/instance/starting", publicIP, http.StatusCreated, htmlType},
		{http.MethodGet, "/api/instance/missing", publicIP, http.StatusNotFound, htmlType},
		{http.MethodGet, "/api/instance/missing", allowedIP, http.StatusNotFound, jsonType},
		{http.MethodPut, instance, allowedIP, http.StatusBadRequest, textType},
		{http.MethodPost, instance + "/stop", publicIP, http.StatusForbidden, textType},
		{http.MethodPost, instance + "/stop", allowedIP, http.StatusNoContent, ""},
		{http.MethodDelete, instance, allowedIP, http.StatusOK, ""},
		{http.MethodDelete, instance, allowedIP, http.StatusNotFound, textType},
	} {
		request := httptest.NewRequest(tc.method, tc.path, http.NoBody)
		request.Header.Set("Accept", jsonType)
		request.Header.Set(XForwardedFor, tc.ip)
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)

		result := response.Result()
		if err := result.Body.Close(); err != nil {
			t.Fatal(err)
		}
		if got := result.Header.Get("Content-Type"); result.StatusCode != tc.status || got != tc.contentType {
			t.Errorf("%s %s from %s returned (%d, %q), want (%d, %q)", tc.method, tc.path, tc.ip, result.StatusCode, got, tc.status, tc.contentType)
		}
		if tc.contentType == "" && response.Body.Len() != 0 {
			t.Errorf("%s %s returned a body without a Content-Type: %q", tc.method, tc.path, response.Body)
		}
	}
}

func TestStopExamInstance(t *testing.T) {
	instance := runningExamInstance()
	// A manual stop must work without a status-check URL.
	instance.Spec.StatusCheckURL = ""
	template := examTemplate("exam", clv1alpha2.Environment{Name: "desktop", EnvironmentType: clv1alpha2.ClassStandalone, Persistent: true})
	const concurrentIP = "192.0.2.7"
	patchAttempts := 0
	updateAttempts := 0
	kubeClient := examClientBuilder(t, instance, template).WithInterceptorFuncs(interceptor.Funcs{
		SubResourcePatch: func(ctx context.Context, kubeClient client.Client, subresource string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
			patchAttempts++
			if patchAttempts == 1 {
				var current clv1alpha2.Instance
				if err := kubeClient.Get(ctx, client.ObjectKeyFromObject(obj), &current); err != nil {
					return err
				}
				current.Status.Environments[0].IP = concurrentIP
				if err := kubeClient.Status().Update(ctx, &current); err != nil {
					return err
				}
			}
			return kubeClient.SubResource(subresource).Patch(ctx, obj, patch, opts...)
		},
		Update: func(ctx context.Context, kubeClient client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
			updateAttempts++
			if updateAttempts == 1 {
				var current clv1alpha2.Instance
				if err := kubeClient.Get(ctx, client.ObjectKeyFromObject(obj), &current); err != nil {
					return err
				}
				current.SetLabels(map[string]string{"concurrent": "true"})
				if err := kubeClient.Update(ctx, &current); err != nil {
					return err
				}
			}
			return kubeClient.Update(ctx, obj, opts...)
		},
	}).Build()
	mux := examInstanceMux(kubeClient)

	stop := func(method, name, ip string, wantStatus int) {
		t.Helper()
		request := httptest.NewRequest(method, "/api/instance/"+name+"/stop", http.NoBody)
		request.Header.Set(XForwardedFor, ip)
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != wantStatus {
			t.Fatalf("%s /instance/%s/stop = %d, want %d: %s", method, name, response.Code, wantStatus, response.Body)
		}
	}

	setExamAllowlist(t)
	stop(http.MethodPost, "exam-1", "203.0.113.1", http.StatusForbidden)
	stop(http.MethodGet, "exam-1", "192.0.2.1", http.StatusMethodNotAllowed)
	stop(http.MethodPost, "missing", "192.0.2.1", http.StatusNotFound)
	key := client.ObjectKeyFromObject(instance)
	var stored clv1alpha2.Instance
	if err := kubeClient.Get(t.Context(), key, &stored); err != nil || !stored.Spec.Running {
		t.Fatalf("instance changed before an authorized stop: running=%v, err=%v", stored.Spec.Running, err)
	}

	stop(http.MethodPost, "exam-1", "192.0.2.1", http.StatusNoContent)
	if err := kubeClient.Get(t.Context(), key, &stored); err != nil {
		t.Fatal(err)
	}
	if patchAttempts != 3 || stored.Status.Environments[0].IP != concurrentIP {
		t.Fatalf("stop did not preserve concurrent environment status: attempts=%d, IP=%q", patchAttempts, stored.Status.Environments[0].IP)
	}
	if updateAttempts != 2 || stored.Labels["concurrent"] != "true" {
		t.Fatalf("stop did not preserve concurrent instance update: attempts=%d, labels=%v", updateAttempts, stored.Labels)
	}
	if stored.Spec.Running || stored.Labels[forge.InstanceTerminationSelectorLabel] != "false" ||
		stored.Labels[forge.InstanceSubmissionSelectorLabel] != "true" || stored.Labels[forge.EnvironmentNameLabel] != "desktop" {
		t.Fatalf("stop did not persist shutdown and submission: running=%v, labels=%v", stored.Spec.Running, stored.Labels)
	}
	automation := stored.Status.Environments[0].Automation
	if automation.TerminationTime.IsZero() || !automation.TerminationTime.Equal(&automation.LastCheckTime) {
		t.Fatalf("unexpected stop timestamps: %+v", automation)
	}

	Options.AllowedIPs = ""
	stop(http.MethodPost, "exam-1", "", http.StatusNoContent)
	resourceVersion := stored.ResourceVersion
	if err := kubeClient.Get(t.Context(), key, &stored); err != nil || stored.ResourceVersion != resourceVersion {
		t.Fatalf("repeat stop changed the instance: version=%s, err=%v", stored.ResourceVersion, err)
	}

	// A PUT must not restart an instance the termination workflow has stopped.
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodPut, "/api/instance/exam-1", strings.NewReader(`{"template":"exam","labels":{"source":"moodle"}}`)))
	if response.Code != http.StatusConflict {
		t.Fatalf("PUT on a stopped instance returned %d, want %d: %s", response.Code, http.StatusConflict, response.Body)
	}
	if err := kubeClient.Get(t.Context(), key, &stored); err != nil || stored.Spec.Running || stored.ResourceVersion != resourceVersion {
		t.Fatalf("PUT changed a stopped instance: running=%v, version=%s, err=%v", stored.Spec.Running, stored.ResourceVersion, err)
	}
}

func TestStopRetrievesTemplateOnce(t *testing.T) {
	template := examTemplate("exam", clv1alpha2.Environment{Name: "desktop", EnvironmentType: clv1alpha2.ClassStandalone, Persistent: true})
	templateGets := 0
	kubeClient := examClientBuilder(t, runningExamInstance(), template).WithInterceptorFuncs(interceptor.Funcs{
		Get: func(ctx context.Context, kubeClient client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
			if _, ok := obj.(*clv1alpha2.Template); ok {
				templateGets++
			}
			return kubeClient.Get(ctx, key, obj, opts...)
		},
	}).Build()
	mux := examInstanceMux(kubeClient)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/instance/exam-1/stop", http.NoBody))
	if response.Code != http.StatusNoContent {
		t.Fatalf("POST stop = %d, want %d: %s", response.Code, http.StatusNoContent, response.Body)
	}
	if templateGets != 1 {
		t.Fatalf("stop retrieved the template %d times, want 1", templateGets)
	}
}

func TestInstancePutBadRequestReason(t *testing.T) {
	template := examTemplate("exam", clv1alpha2.Environment{Name: "desktop", EnvironmentType: clv1alpha2.ClassStandalone})
	kubeClient := examClientBuilder(t, template).Build()
	var logs bytes.Buffer
	logger := textlogger.NewLogger(textlogger.NewConfig(textlogger.Output(&logs)))
	handler := &InstanceHandler{Log: logger, Client: kubeClient, AdapterEndpoint: "/instance"}

	for _, tc := range []struct{ body, wantReason string }{
		{``, "empty request body"},
		{`{"template":`, "truncated JSON body"},
		{`{"template":"exam",}`, "malformed JSON at offset"},
		{`{"template":"exam","running":"yes"}`, "must be of type bool"},
		{`{"template":"exam","contentUrls":{"origin":"https://example.test/secret"}}`, "unknown field"},
	} {
		logs.Reset()
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodPut, "/api/instance/exam-1", strings.NewReader(tc.body)))
		if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), tc.wantReason) {
			t.Errorf("PUT %q = %d %q, want 400 containing %q", tc.body, response.Code, response.Body, tc.wantReason)
		}
		if !strings.Contains(logs.String(), tc.wantReason) {
			t.Errorf("PUT %q did not log the reason: %s", tc.body, logs.String())
		}
		if strings.Contains(logs.String(), "example.test") {
			t.Errorf("PUT %q logged request body values: %s", tc.body, logs.String())
		}
	}
}

func TestStopRejectsUnsupportedTemplates(t *testing.T) {
	for _, template := range []*clv1alpha2.Template{
		examTemplate("container", clv1alpha2.Environment{Name: "desktop", EnvironmentType: clv1alpha2.ClassContainer}),
		examTemplate("local-vm", clv1alpha2.Environment{Name: "desktop", EnvironmentType: clv1alpha2.ClassLocalVM}),
		examTemplate("empty"),
		examTemplate("multiple", clv1alpha2.Environment{Name: "desktop", EnvironmentType: clv1alpha2.ClassStandalone},
			clv1alpha2.Environment{Name: "terminal", EnvironmentType: clv1alpha2.ClassLocalVM}),
	} {
		t.Run(template.Name, func(t *testing.T) {
			instance := runningExamInstance()
			instance.Spec.Template.Name = template.Name
			kubeClient := examClientBuilder(t, instance, template).Build()
			key := client.ObjectKeyFromObject(instance)
			if err := kubeClient.Get(t.Context(), key, instance); err != nil {
				t.Fatal(err)
			}

			response := httptest.NewRecorder()
			examInstanceMux(kubeClient).ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/instance/exam-1/stop", http.NoBody))
			if response.Code != http.StatusBadRequest {
				t.Fatalf("stop returned %d, want %d: %s", response.Code, http.StatusBadRequest, response.Body)
			}

			var stored clv1alpha2.Instance
			if err := kubeClient.Get(t.Context(), key, &stored); err != nil {
				t.Fatal(err)
			}
			if stored.ResourceVersion != instance.ResourceVersion {
				t.Fatalf("stop changed an instance with an unsupported template: resourceVersion = %s, want %s", stored.ResourceVersion, instance.ResourceVersion)
			}
		})
	}
}

func TestExamTemplateEligibility(t *testing.T) {
	builder := examClientBuilder(t,
		examTemplate("standalone", clv1alpha2.Environment{Name: "desktop", EnvironmentType: clv1alpha2.ClassStandalone, Persistent: true}),
		examTemplate("local-vm", clv1alpha2.Environment{Name: "desktop", EnvironmentType: clv1alpha2.ClassLocalVM}),
		examTemplate("container", clv1alpha2.Environment{Name: "desktop", EnvironmentType: clv1alpha2.ClassContainer}),
		examTemplate("empty"),
		examTemplate("multiple", clv1alpha2.Environment{Name: "desktop", EnvironmentType: clv1alpha2.ClassStandalone}, clv1alpha2.Environment{Name: "terminal", EnvironmentType: clv1alpha2.ClassLocalVM}),
	)

	handler := &TemplateHandler{Log: logr.Discard(), Client: builder.Build()}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/templates/", http.NoBody))
	if response.Code != http.StatusOK {
		t.Fatalf("GET templates status = %d: %s", response.Code, response.Body)
	}
	var templates []TemplateAdapter
	if err := json.Unmarshal(response.Body.Bytes(), &templates); err != nil {
		t.Fatal(err)
	}
	if len(templates) != 1 || templates[0].Name != "standalone" || !templates[0].Persistent {
		t.Fatalf("GET templates = %+v, want only the persistent Standalone template", templates)
	}

	for _, template := range []string{"", "empty", "multiple", "missing", "container", "local-vm"} {
		checkExamTemplatePutStatus(t, builder.Build(), template, http.StatusBadRequest)
	}

	unavailable := builder.WithInterceptorFuncs(interceptor.Funcs{
		Get: func(context.Context, client.WithWatch, client.ObjectKey, client.Object, ...client.GetOption) error {
			return errors.New("Kubernetes API unavailable")
		},
	}).Build()
	checkExamTemplatePutStatus(t, unavailable, "standalone", http.StatusInternalServerError)
}

func checkExamTemplatePutStatus(t *testing.T, kubeClient client.Client, template string, want int) {
	t.Helper()
	handler := &InstanceHandler{Log: logr.Discard(), Client: kubeClient, AdapterEndpoint: "/instance"}
	response := httptest.NewRecorder()
	body := strings.NewReader(`{"template":"` + template + `"}`)
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPut, "/api/instance/exam-1", body))
	if response.Code != want {
		t.Errorf("PUT with template %q returned %d, want %d: %s", template, response.Code, want, response.Body)
	}
}

func examTemplate(name string, environments ...clv1alpha2.Environment) *clv1alpha2.Template {
	return &clv1alpha2.Template{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "exams"},
		Spec:       clv1alpha2.TemplateSpec{EnvironmentList: environments},
	}
}

func runningExamInstance() *clv1alpha2.Instance {
	return &clv1alpha2.Instance{
		ObjectMeta: metav1.ObjectMeta{Name: "exam-1", Namespace: "exams"},
		Spec: clv1alpha2.InstanceSpec{
			Template:       clv1alpha2.GenericRef{Name: "exam", Namespace: "exams"},
			Running:        true,
			ContentUrls:    map[string]clv1alpha2.InstanceContentUrls{"desktop": {Destination: "https://example.test/submission"}},
			StatusCheckURL: "https://example.test/status?token=private",
		},
		Status: clv1alpha2.InstanceStatus{
			Phase:        clv1alpha2.EnvironmentPhaseReady,
			URL:          "https://exam.example.test/",
			Environments: []clv1alpha2.InstanceStatusEnv{{Name: "desktop"}},
		},
	}
}

func examInstanceMux(kubeClient client.Client) *http.ServeMux {
	mux := http.NewServeMux()
	handler := NewInstanceHandler(logr.Discard(), kubeClient, "/instance")
	mux.HandleFunc("/api/instance/{id}/stop", handler.HandleStop)
	mux.Handle("/api/instance/", handler)
	mux.Handle("/api/instances/", &InstanceHandler{Log: logr.Discard(), Client: kubeClient, AdapterEndpoint: "/instances"})
	return mux
}

func setExamAllowlist(t *testing.T) {
	t.Helper()
	previousOptions := Options
	t.Cleanup(func() { Options = previousOptions })
	const cidr = "192.0.2.0/24"
	_, allowlisted, err := net.ParseCIDR(cidr)
	if err != nil {
		t.Fatal(err)
	}
	Options.AllowedIPs = cidr
	Options.ipNets = []*net.IPNet{allowlisted}
}

func examClientBuilder(t *testing.T, objects ...client.Object) *fake.ClientBuilder {
	t.Helper()
	previousOptions := Options
	t.Cleanup(func() { Options = previousOptions })
	Options = options{Namespace: "exams", BasePath: "/api"}

	scheme := runtime.NewScheme()
	if err := clv1alpha2.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	return fake.NewClientBuilder().WithScheme(scheme).WithStatusSubresource(&clv1alpha2.Instance{}).WithObjects(objects...)
}
