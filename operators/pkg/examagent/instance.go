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

// Package examagent contains the main logic and helpers
// for the crownlabs exam agent component.
package examagent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/go-logr/logr"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrlutil "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

// InstanceAdapter represents an Instance within the examagent.
type InstanceAdapter struct {
	ID          string                         `json:"id"`
	Template    string                         `json:"template"`
	Running     *bool                          `json:"running,omitempty"`
	ContentUrls clv1alpha2.InstanceContentUrls `json:"contentUrls"`
	Phase       string                         `json:"phase"`
	URL         string                         `json:"url,omitempty"`
	Labels      map[string]string              `json:"labels"`
}

// InstanceHandler is the handler for the InstanceAdapter.
type InstanceHandler struct {
	Log             logr.Logger
	Client          client.Client
	AdapterEndpoint string
}

const (
	// XForwardedFor -> "X-Forwarded-For" header.
	XForwardedFor = "X-Forwarded-For"
)

// ServeHTTP is the Instance handler for the examagent.
func (ih *InstanceHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log := ih.Log.WithValues("remote-ip", r.Header.Get(XForwardedFor), "method", r.Method, "path", r.URL.Path)

	log.Info("processing request", "query", r.URL.RawQuery)

	switch r.Method {
	case http.MethodGet:
		if ih.GetInstanceIDFromRequest(r) == "" {
			ih.HandleGetAll(w, r, log)
		} else {
			ih.HandleGet(w, r, log)
		}
	case http.MethodPut:
		ih.HandlePut(w, r, log)
	case http.MethodDelete:
		ih.HandleDelete(w, r, log)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprintf(w, "Method not allowed")
		return
	}
}

// HandleGet handles the GET request for the examagent.
func (ih *InstanceHandler) HandleGet(w http.ResponseWriter, r *http.Request, log logr.Logger) {
	inst := ih.EmptyInstanceFromRequest(r)
	log = log.WithValues("instance", inst.Name)

	if err := ih.Client.Get(r.Context(), forge.NamespacedNameFromObject(inst), inst); err != nil {
		if kerrors.IsNotFound(err) {
			log.Error(err, "instance not found")
			WriteError(w, r, log, http.StatusNotFound, "The requested Instance does not exist.")
			return
		}
		log.Error(err, "error retrieving instance")
		WriteError(w, r, log, http.StatusInternalServerError, "Cannot retrieve the requested instance.")
		return
	}
	var phase = inst.Status.Phase
	log = log.WithValues("phase", phase)

	if !AcceptsHTML(r) {
		if err := WriteJSON(w, AdapterFromInstance(inst)); err != nil {
			log.Error(err, "cannot encode instance")
			WriteError(w, r, log, http.StatusInternalServerError, "Cannot encode the requested instance.")
		}
		log.Info("sent JSON instance")
		return
	}

	switch phase {
	case clv1alpha2.EnvironmentPhaseReady:
		instanceURL := FirstEnvironmentURL(inst)
		if instanceURL == "" {
			log.Error(fmt.Errorf("no web page"), "cannot redirect")
			WriteError(w, r, log, http.StatusNotImplemented, "The requested Instance cannot be opened in the browser.")
			return
		}
		log.Info("redirecting", "url", instanceURL)
		http.Redirect(w, r, instanceURL, http.StatusFound)
	case clv1alpha2.EnvironmentPhaseOff:
		log.Error(fmt.Errorf("instance off"), "invalid phase")
		WriteError(w, r, log, http.StatusGone, "The requested Instance is not running.")
	case clv1alpha2.EnvironmentPhaseFailed, clv1alpha2.EnvironmentPhaseCreationLoopBackoff:
		log.Error(fmt.Errorf("instance failed"), "invalid phase")
		WriteError(w, r, log, http.StatusInternalServerError, "Something went wrong.")
	default:
		log.Info("sending starting-up page")

		w.Header().Add("refresh", "5")
		w.WriteHeader(http.StatusCreated)
		if err := WriteStartupPage(w); err != nil {
			log.Error(err, "error rendering startup page")
		}
	}
}

// HandlePut handles the PUT request for a InstanceAdapter api call.
func (ih *InstanceHandler) HandlePut(w http.ResponseWriter, r *http.Request, log logr.Logger) {
	if err := Options.CheckAllowedIP(r.Header.Get(XForwardedFor)); err != nil {
		log.Error(err, "unauthorized")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, "Forbidden")
		return
	}

	// get Instance from the request
	adapter, err := InstanceAdapterFromRequest(r, log)
	if err != nil {
		log.Error(err, "cannot parse request")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, "Bad request")
		return
	}

	instance := ih.EmptyInstanceFromRequest(r)
	log = log.WithValues("instance", instance.Name)

	op, err := ctrl.CreateOrUpdate(r.Context(), ih.Client, instance, func() error {
		instance.Spec = InstanceSpecFromAdapter(&adapter)
		instance.SetLabels(labels.Merge(instance.GetLabels(), adapter.Labels))
		return nil
	})

	log = log.WithValues("operation", op)

	if err != nil {
		log.Error(err, "failed performing operation")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "Instance %s cannot be %s", instance.Name, op)
		return
	}

	switch op {
	case ctrlutil.OperationResultCreated:
		w.WriteHeader(http.StatusCreated)
	case ctrlutil.OperationResultUpdated:
		w.WriteHeader(http.StatusOK)
	case ctrlutil.OperationResultNone:
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusInternalServerError)
	}

	if err := WriteJSON(w, AdapterFromInstance(instance)); err != nil {
		fmt.Fprint(w, op)
		log.Error(err, "operation complete but cannot encode instance")
		return
	}
	log.Info("success")
}

// HandleGetAll handles the GET request for all the instances.
func (ih *InstanceHandler) HandleGetAll(w http.ResponseWriter, r *http.Request, log logr.Logger) {
	if err := Options.CheckAllowedIP(r.Header.Get(XForwardedFor)); err != nil {
		log.Error(err, "unauthorized")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, "Forbidden")
		return
	}

	clientOptions := []client.ListOption{client.InNamespace(Options.Namespace)}
	if r.URL.Query().Encode() != "" {
		clientOptions = append(clientOptions, client.MatchingLabels(ValuesToMap(r.URL.Query())))
	}

	var instances clv1alpha2.InstanceList
	if err := ih.Client.List(r.Context(), &instances, clientOptions...); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "Error retrieving instances")
		log.Error(err, "error retrieving instances")
		return
	}

	adapters := make([]InstanceAdapter, len(instances.Items))
	for i := range instances.Items {
		adapters[i] = *AdapterFromInstance(&instances.Items[i])
	}

	if err := WriteJSON(w, adapters); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "Internal server error")
		log.Error(err, "cannot encode instances")
		return
	}
}

// HandleDelete handles the DELETE request for a InstanceAdapter api call.
func (ih *InstanceHandler) HandleDelete(w http.ResponseWriter, r *http.Request, log logr.Logger) {
	if err := Options.CheckAllowedIP(r.Header.Get(XForwardedFor)); err != nil {
		log.Error(err, "unauthorized")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, "Forbidden")
		return
	}

	inst := ih.EmptyInstanceFromRequest(r)
	log = log.WithValues("instance", inst.Name, "operation", "delete")
	if err := ih.Client.Delete(r.Context(), inst); err != nil {
		log.Error(err, "failed performing operation")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "Error deleting instance")
		return
	}

	log.Info("success")
}

// GetInstanceIDFromRequest returns the instance id from the request.
func (ih *InstanceHandler) GetInstanceIDFromRequest(r *http.Request) string {
	InstanceEP := path.Join(Options.BasePath, ih.AdapterEndpoint) + "/"
	instID := strings.Replace(r.URL.Path, InstanceEP, "", 1)
	return instID
}

// EmptyInstanceFromRequest returns an Instance from a given request with just the ObjectMeta field set.
func (ih *InstanceHandler) EmptyInstanceFromRequest(r *http.Request) *clv1alpha2.Instance {
	return &clv1alpha2.Instance{
		ObjectMeta: metav1.ObjectMeta{Name: ih.GetInstanceIDFromRequest(r), Namespace: Options.Namespace},
	}
}

// InstanceAdapterFromRequest parses a InstanceAdapter from a request.
func InstanceAdapterFromRequest(r *http.Request, log logr.Logger) (InstanceAdapter, error) {
	inst := InstanceAdapter{}

	if Options.PrintRequestBody {
		body, _ := io.ReadAll(r.Body)
		log.Info("logging raw request", "body", string(body))
		r.Body = io.NopCloser(bytes.NewBuffer(body))
	}

	err := json.NewDecoder(r.Body).Decode(&inst)
	return inst, err
}

// InstanceSpecFromAdapter creates an InstanceSpec from a given InstanceAdapter.
func InstanceSpecFromAdapter(instReq *InstanceAdapter) clv1alpha2.InstanceSpec {
	running := ptr.Deref(instReq.Running, true)

	contentUrls := make(map[string]clv1alpha2.InstanceContentUrls)
	contentUrls["default"] = instReq.ContentUrls

	return clv1alpha2.InstanceSpec{
		Template: clv1alpha2.GenericRef{
			Name:      instReq.Template,
			Namespace: Options.Namespace,
		},
		Running: running,
		Tenant: clv1alpha2.GenericRef{
			Name: clv1alpha2.SVCTenantName,
		},
		PrettyName:  fmt.Sprintf("Exam %s", instReq.ID),
		ContentUrls: contentUrls,
	}
}

// AdapterFromInstance creates an InstanceAdapter from a given Instance.
func AdapterFromInstance(inst *clv1alpha2.Instance) *InstanceAdapter {
	adapter := &InstanceAdapter{
		ID:       inst.Name,
		Template: inst.Spec.Template.Name,
		Running:  ptr.To(inst.Spec.Running),
		URL:      FirstEnvironmentURL(inst),
		Phase:    string(inst.Status.Phase),
		Labels:   inst.GetLabels(),
	}

	// get the first ContentUrl if available
	if len(inst.Spec.ContentUrls) > 0 {
		for _, contentURL := range inst.Spec.ContentUrls {
			adapter.ContentUrls = contentURL
			break
		}
	}

	return adapter
}

// nativeVNCConsolePath is the path of the frontend page showing the desktops served by QEMU's
// native VNC server: it must match the route of the page in the frontend.
const nativeVNCConsolePath = "/vnc"

// FirstEnvironmentURL returns the address opening the first environment of the instance in the
// browser, or an empty string if it has none: e.g., because it has no graphical desktop.
func FirstEnvironmentURL(inst *clv1alpha2.Instance) string {
	if len(inst.Status.Environments) == 0 {
		return ""
	}
	environment := &inst.Status.Environments[0]

	if environment.VNCEndpoint != "" {
		endpoint, err := url.Parse(environment.VNCEndpoint)
		if err != nil || endpoint.Host == "" {
			return ""
		}
		return fmt.Sprintf("https://%v%v/%v/%v", endpoint.Host, nativeVNCConsolePath, inst.UID, environment.Name)
	}

	if inst.Status.URL == "" {
		return ""
	}
	return fmt.Sprintf("%v%v/", inst.Status.URL, environment.Name)
}

// ValuesToMap converts a url.Values to a map[string]string. In case of duplicate keys, the first value is used; in case of no values or empty first value, "true" is set automatically as a value.
func ValuesToMap(values url.Values) map[string]string {
	result := make(map[string]string)
	for key, value := range values {
		if len(value) > 0 && value[0] != "" {
			result[key] = value[0]
		} else {
			result[key] = "true"
		}
	}
	return result
}
