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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/go-logr/logr"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/retry"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrlutil "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	clctx "github.com/netgroup-polito/CrownLabs/operators/pkg/clcontext"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/instautoctrl"
)

// CustomizationUrls contains optional URLs for advanced integration features
// used by the exam agent API.
type CustomizationUrls struct {
	ContentOrigin      string `json:"contentOrigin,omitempty"`
	ContentDestination string `json:"contentDestination,omitempty"`
	StatusCheck        string `json:"statusCheck,omitempty"`
}

// InstanceAdapter represents an Instance within the examagent.
type InstanceAdapter struct {
	ID                string            `json:"id"`
	Template          string            `json:"template"`
	Running           *bool             `json:"running,omitempty"`
	CustomizationUrls CustomizationUrls `json:"customizationUrls"`
	Phase             string            `json:"phase"`
	URL               string            `json:"url,omitempty"`
	Labels            map[string]string `json:"labels"`
}

// InstanceHandler is the handler for the InstanceAdapter.
type InstanceHandler struct {
	Log             logr.Logger
	Client          client.Client
	AdapterEndpoint string
	termination     instautoctrl.InstanceTerminationReconciler
}

// NewInstanceHandler builds an instance handler that can stop instances.
func NewInstanceHandler(log logr.Logger, kubeClient client.Client, adapterEndpoint string) *InstanceHandler {
	return &InstanceHandler{
		Log:             log,
		Client:          kubeClient,
		AdapterEndpoint: adapterEndpoint,
		termination:     instautoctrl.InstanceTerminationReconciler{Client: kubeClient},
	}
}

const (
	// XForwardedFor -> "X-Forwarded-For" header.
	XForwardedFor = "X-Forwarded-For"
)

var (
	errInvalidTemplate    = errors.New("invalid exam template")
	errInstanceTerminated = errors.New("instance terminated")
)

// isTerminated returns whether the termination workflow has already stopped the instance.
func isTerminated(instance *clv1alpha2.Instance) bool {
	return !instance.Spec.Running && instance.Labels[forge.InstanceTerminationSelectorLabel] == strconv.FormatBool(false)
}

// decodeErrorReason describes a request decoding error without echoing values from the body,
// so that it is safe to log (customization URLs may contain secrets).
func decodeErrorReason(err error) string {
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	switch {
	case errors.Is(err, io.EOF):
		return "empty request body"
	case errors.Is(err, io.ErrUnexpectedEOF):
		return "truncated JSON body"
	case errors.As(err, &syntaxErr):
		return fmt.Sprintf("malformed JSON at offset %d", syntaxErr.Offset)
	case errors.As(err, &typeErr):
		return fmt.Sprintf("field %q must be of type %s", typeErr.Field, typeErr.Type)
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		return "unknown field in request body (the legacy contentUrls field was replaced by customizationUrls)"
	default:
		return "invalid JSON body"
	}
}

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
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// HandleGet handles the GET request for the examagent.
func (ih *InstanceHandler) HandleGet(w http.ResponseWriter, r *http.Request, log logr.Logger) {
	asHTML := AcceptsHTML(r) || Options.CheckAllowedIP(r.Header.Get(XForwardedFor)) != nil
	w.Header().Set("Cache-Control", "no-store")
	inst := ih.EmptyInstanceFromRequest(r)
	log = log.WithValues("instance", inst.Name)

	if err := ih.Client.Get(r.Context(), forge.NamespacedNameFromObject(inst), inst); err != nil {
		if kerrors.IsNotFound(err) {
			log.Error(err, "instance not found")
			WriteError(w, log, http.StatusNotFound, "The requested Instance does not exist.", asHTML)
			return
		}
		log.Error(err, "error retrieving instance")
		WriteError(w, log, http.StatusInternalServerError, "Cannot retrieve the requested instance.", asHTML)
		return
	}
	var phase = inst.Status.Phase
	log = log.WithValues("phase", phase)

	if !asHTML {
		if err := WriteJSON(w, http.StatusOK, AdapterFromInstance(inst)); err != nil {
			log.Error(err, "cannot write instance response")
			return
		}
		log.Info("sent JSON instance")
		return
	}

	switch phase {
	case clv1alpha2.EnvironmentPhaseReady:
		if len(inst.Status.Environments) == 0 {
			WriteError(w, log, http.StatusInternalServerError, "The requested Instance has no environment.", asHTML)
			return
		}
		instanceURL := fmt.Sprintf("%v%v/", inst.Status.URL, inst.Status.Environments[0].Name)
		log.Info("redirecting", "url", instanceURL)
		http.Redirect(w, r, instanceURL, http.StatusFound)
	case clv1alpha2.EnvironmentPhaseOff:
		log.Error(fmt.Errorf("instance off"), "invalid phase")
		WriteError(w, log, http.StatusGone, "The requested Instance is not running.", asHTML)
	case clv1alpha2.EnvironmentPhaseFailed, clv1alpha2.EnvironmentPhaseCreationLoopBackoff:
		log.Error(fmt.Errorf("instance failed"), "invalid phase")
		WriteError(w, log, http.StatusInternalServerError, "Something went wrong.", asHTML)
	default:
		log.Info("sending starting-up page")

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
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
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// get Instance from the request
	adapter, err := InstanceAdapterFromRequest(r)
	if err != nil {
		reason := decodeErrorReason(err)
		log.Info("cannot parse request", "reason", reason)
		http.Error(w, "Bad request: "+reason, http.StatusBadRequest)
		return
	}

	instance := ih.EmptyInstanceFromRequest(r)
	log = log.WithValues("instance", instance.Name)
	if instance.Name == "" {
		http.Error(w, "The request path must contain an instance ID.", http.StatusBadRequest)
		return
	}
	if adapter.ID != "" && adapter.ID != instance.Name {
		http.Error(w, "The request body ID must match the instance ID in the path.", http.StatusBadRequest)
		return
	}
	adapter.ID = instance.Name

	spec, err := InstanceSpecFromAdapter(r.Context(), ih.Client, &adapter)
	if err != nil {
		log.Error(err, "cannot compute instance spec")
		switch {
		case errors.Is(err, errInvalidTemplate):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case kerrors.IsNotFound(err):
			http.Error(w, "The referenced template does not exist.", http.StatusBadRequest)
		default:
			http.Error(w, "Cannot retrieve the referenced template.", http.StatusInternalServerError)
		}
		return
	}

	op, err := ctrl.CreateOrUpdate(r.Context(), ih.Client, instance, func() error {
		if isTerminated(instance) {
			return errInstanceTerminated
		}
		instance.Spec = spec
		instance.SetLabels(labels.Merge(instance.GetLabels(), adapter.Labels))
		return nil
	})

	log = log.WithValues("operation", op)

	if errors.Is(err, errInstanceTerminated) {
		log.Info("refusing to update a terminated instance")
		http.Error(w, "The requested Instance has been terminated and cannot be modified.", http.StatusConflict)
		return
	}
	if err != nil {
		log.Error(err, "failed performing operation")
		http.Error(w, fmt.Sprintf("Instance %s cannot be %s", instance.Name, op), http.StatusInternalServerError)
		return
	}

	var code int
	switch op {
	case ctrlutil.OperationResultCreated:
		code = http.StatusCreated
	case ctrlutil.OperationResultUpdated, ctrlutil.OperationResultNone:
		code = http.StatusOK
	default:
		code = http.StatusInternalServerError
	}

	if err := WriteJSON(w, code, AdapterFromInstance(instance)); err != nil {
		log.Error(err, "operation complete but cannot write instance response")
		return
	}
	log.Info("success")
}

// HandleGetAll handles the GET request for all the instances.
func (ih *InstanceHandler) HandleGetAll(w http.ResponseWriter, r *http.Request, log logr.Logger) {
	w.Header().Set("Cache-Control", "no-store")
	if err := Options.CheckAllowedIP(r.Header.Get(XForwardedFor)); err != nil {
		log.Error(err, "unauthorized")
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	clientOptions := []client.ListOption{client.InNamespace(Options.Namespace)}
	if r.URL.Query().Encode() != "" {
		clientOptions = append(clientOptions, client.MatchingLabels(ValuesToMap(r.URL.Query())))
	}

	var instances clv1alpha2.InstanceList
	if err := ih.Client.List(r.Context(), &instances, clientOptions...); err != nil {
		http.Error(w, "Error retrieving instances", http.StatusInternalServerError)
		log.Error(err, "error retrieving instances")
		return
	}

	adapters := make([]InstanceAdapter, len(instances.Items))
	for i := range instances.Items {
		adapters[i] = *AdapterFromInstance(&instances.Items[i])
	}

	if err := WriteJSON(w, http.StatusOK, adapters); err != nil {
		log.Error(err, "cannot write instances response")
	}
}

// HandleStop applies the same termination and submission workflow as a status-check shutdown.
func (ih *InstanceHandler) HandleStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := Options.CheckAllowedIP(r.Header.Get(XForwardedFor)); err != nil {
		ih.Log.Error(err, "unauthorized")
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	key := client.ObjectKey{Namespace: Options.Namespace, Name: r.PathValue("id")}
	log := ih.Log.WithValues("instance", key.Name)
	ctx := ctrl.LoggerInto(r.Context(), log)
	err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
		var instance clv1alpha2.Instance
		if err := ih.Client.Get(ctx, key, &instance); err != nil {
			return err
		}
		if isTerminated(&instance) {
			return nil
		}

		var template clv1alpha2.Template
		templateKey := forge.NamespacedNameFromGenericRef(instance.Spec.Template)
		if err := ih.Client.Get(ctx, templateKey, &template); err != nil {
			if kerrors.IsNotFound(err) {
				return fmt.Errorf("%w: template %q does not exist", errInvalidTemplate, templateKey)
			}
			return fmt.Errorf("failed retrieving instance template %s: %w", templateKey, err)
		}
		if err := validateExamTemplate(&template); err != nil {
			return err
		}
		// Embed the template, so that the termination workflow does not retrieve it again.
		ctx, _ := clctx.TemplateInto(ctx, &template)
		return ih.termination.TerminateInstance(ctx, &instance)
	})
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case kerrors.IsNotFound(err):
		http.Error(w, "The requested Instance does not exist.", http.StatusNotFound)
	case errors.Is(err, errInvalidTemplate):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		log.Error(err, "cannot stop instance")
		http.Error(w, "Cannot stop the requested instance.", http.StatusInternalServerError)
	}
}

// HandleDelete handles the DELETE request for a InstanceAdapter api call.
func (ih *InstanceHandler) HandleDelete(w http.ResponseWriter, r *http.Request, log logr.Logger) {
	if err := Options.CheckAllowedIP(r.Header.Get(XForwardedFor)); err != nil {
		log.Error(err, "unauthorized")
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	inst := ih.EmptyInstanceFromRequest(r)
	log = log.WithValues("instance", inst.Name, "operation", "delete")
	if err := ih.Client.Delete(r.Context(), inst); err != nil {
		if kerrors.IsNotFound(err) {
			http.Error(w, "The requested Instance does not exist.", http.StatusNotFound)
			return
		}
		log.Error(err, "failed performing operation")
		http.Error(w, "Error deleting instance", http.StatusInternalServerError)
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

// InstanceAdapterFromRequest parses an InstanceAdapter from a request.
func InstanceAdapterFromRequest(r *http.Request) (InstanceAdapter, error) {
	inst := InstanceAdapter{}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&inst)
	return inst, err
}

// InstanceSpecFromAdapter creates an InstanceSpec from a given InstanceAdapter.
// It uses the referenced template's sole environment as the key in the ContentUrls map.
func InstanceSpecFromAdapter(ctx context.Context, cl client.Client, instReq *InstanceAdapter) (clv1alpha2.InstanceSpec, error) {
	running := ptr.Deref(instReq.Running, true)

	if instReq.Template == "" {
		return clv1alpha2.InstanceSpec{}, fmt.Errorf("%w: a template name is required", errInvalidTemplate)
	}

	tmpl := &clv1alpha2.Template{}
	if err := cl.Get(ctx, types.NamespacedName{Name: instReq.Template, Namespace: Options.Namespace}, tmpl); err != nil {
		return clv1alpha2.InstanceSpec{}, fmt.Errorf("failed to retrieve template %q: %w", instReq.Template, err)
	}

	if err := validateExamTemplate(tmpl); err != nil {
		return clv1alpha2.InstanceSpec{}, err
	}

	envName := tmpl.Spec.EnvironmentList[0].Name
	contentUrls := map[string]clv1alpha2.InstanceContentUrls{
		envName: {
			Origin:      instReq.CustomizationUrls.ContentOrigin,
			Destination: instReq.CustomizationUrls.ContentDestination,
		},
	}

	return clv1alpha2.InstanceSpec{
		Template: clv1alpha2.GenericRef{
			Name:      instReq.Template,
			Namespace: Options.Namespace,
		},
		Running: running,
		Tenant: clv1alpha2.GenericRef{
			Name: clv1alpha2.SVCTenantName,
		},
		PrettyName:     fmt.Sprintf("Exam %s", instReq.ID),
		ContentUrls:    contentUrls,
		StatusCheckURL: instReq.CustomizationUrls.StatusCheck,
	}, nil
}

// AdapterFromInstance creates an InstanceAdapter from a given Instance.
func AdapterFromInstance(inst *clv1alpha2.Instance) *InstanceAdapter {
	adapter := &InstanceAdapter{
		ID:       inst.Name,
		Template: inst.Spec.Template.Name,
		Running:  ptr.To(inst.Spec.Running),
		URL:      inst.Status.URL,
		Phase:    string(inst.Status.Phase),
		Labels:   inst.GetLabels(),
	}
	// Use the phase and URL of the first environment if available
	if len(inst.Status.Environments) > 0 {
		adapter.URL = fmt.Sprintf("%v%v/", inst.Status.URL, inst.Status.Environments[0].Name)
	} else {
		adapter.URL = ""
	}

	// Populate CustomizationUrls from the instance spec.
	adapter.CustomizationUrls.StatusCheck = inst.Spec.StatusCheckURL
	if len(inst.Spec.ContentUrls) > 0 {
		for _, contentURL := range inst.Spec.ContentUrls {
			adapter.CustomizationUrls.ContentOrigin = contentURL.Origin
			adapter.CustomizationUrls.ContentDestination = contentURL.Destination
			break
		}
	}

	return adapter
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
