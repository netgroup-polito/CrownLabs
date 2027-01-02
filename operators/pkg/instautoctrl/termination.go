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

// Package instautoctrl contains the controller for Instance Termination and Submission automations.
package instautoctrl

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	"k8s.io/utils/trace"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/utils"
)

// InstanceTerminationReconciler watches for instances to be terminated.
type InstanceTerminationReconciler struct {
	client.Client
	EventsRecorder              events.EventRecorder
	Scheme                      *runtime.Scheme
	NamespaceWhitelist          metav1.LabelSelector
	StatusCheckRequestTimeout   time.Duration
	InstanceStatusCheckInterval time.Duration
	// This function, if configured, is deferred at the beginning of the Reconcile.
	// Specifically, it is meant to be set to GinkgoRecover during the tests,
	// in order to lead to a controlled failure in case the Reconcile panics.
	ReconcileDeferHook func()
}

// SetupWithManager registers a new controller for InstanceTerminationReconciler resources.
func (r *InstanceTerminationReconciler) SetupWithManager(mgr ctrl.Manager, concurrency int) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&clv1alpha2.Instance{}).
		Named("instance-termination").
		WithOptions(controller.Options{
			MaxConcurrentReconciles: concurrency,
		}).
		WithLogConstructor(utils.LogConstructor(mgr.GetLogger(), "InstanceTermination")).
		Complete(r)
}

// Reconcile reconciles the status of the Instance resource.
func (r *InstanceTerminationReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	if r.ReconcileDeferHook != nil {
		defer r.ReconcileDeferHook()
	}

	log := ctrl.LoggerFrom(ctx, "instance", req.NamespacedName)
	dbgLog := log.V(utils.LogDebugLevel)
	tracer := trace.New("reconcile", trace.Field{Key: "instance", Value: req.NamespacedName})
	ctx = ctrl.LoggerInto(trace.ContextWithTrace(ctx, tracer), log)

	if dbgLog.Enabled() {
		defer tracer.Log()
	} else {
		defer tracer.LogIfLong(r.StatusCheckRequestTimeout / 2)
	}

	// Get the instance object.
	var instance clv1alpha2.Instance
	if err := r.Get(ctx, req.NamespacedName, &instance); err != nil {
		if !kerrors.IsNotFound(err) {
			log.Error(err, "failed retrieving instance")
		}
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	tracer.Step("instance retrieved")

	// Skip if the instance has not to be terminated.
	if !utils.CheckSingleLabel(&instance, forge.InstanceTerminationSelectorLabel, strconv.FormatBool(true)) {
		dbgLog.Info("skipping instance", "reason", "label selector not matching", "label", forge.InstanceTerminationSelectorLabel)
		return ctrl.Result{}, nil
	}

	// Check the selector label, in order to know whether to perform or not reconciliation.
	if proceed, err := utils.CheckSelectorLabel(ctx, r.Client, instance.GetNamespace(), r.NamespaceWhitelist.MatchLabels); !proceed {
		if err != nil {
			err = fmt.Errorf("failed checking selector label: %w", err)
		}
		return ctrl.Result{}, err
	}

	tracer.Step("labels checked")

	// Check if the instance has to be terminated.
	terminate, err := r.CheckInstanceTermination(ctx, &instance)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("failed checking instance termination: %w", err)
	}

	tracer.Step("status checked checked")

	if terminate {
		err := r.TerminateInstance(ctrl.LoggerInto(ctx, dbgLog), &instance)
		if err != nil {
			err = fmt.Errorf("failed terminating instance: %w", err)
		} else {
			tracer.Step("instance terminated")
			log.Info("instance terminated")
		}
		return ctrl.Result{}, err
	}

	tracer.Step("instance requeued")

	dbgLog.Info("requeueing instance")
	return ctrl.Result{RequeueAfter: r.InstanceStatusCheckInterval}, nil
}

// CheckInstanceTermination checks if the Instance has to be terminated.
func (r *InstanceTerminationReconciler) CheckInstanceTermination(ctx context.Context, instance *clv1alpha2.Instance) (bool, error) {
	statusCheckURL := instance.Spec.StatusCheckURL
	if statusCheckURL == "" {
		return false, errors.New("status check url field is not set for Instance")
	}

	log := ctrl.LoggerFrom(ctx).WithName("status-check")
	log.Info("performing instance status check")

	statusCheckReponse := StatusCheckResponse{}
	statusCode, err := utils.HTTPGetJSONIntoStruct(ctx, statusCheckURL, &statusCheckReponse, r.StatusCheckRequestTimeout)
	if statusCode != http.StatusNotFound && err != nil {
		return false, err
	}

	switch statusCode {
	case http.StatusOK:
		deadline := metav1.Time{Time: statusCheckReponse.Deadline}
		if err := r.updateTerminationStatus(ctx, instance, &deadline, metav1.Now()); err != nil {
			return false, err
		}
		log.Info("termination not required")
		return false, nil
	case http.StatusNotFound:
		log.Info("termination required")
		return true, nil
	default:
		if err := r.updateTerminationStatus(ctx, instance, nil, metav1.Now()); err != nil {
			return false, err
		}
		return false, fmt.Errorf("failed: unexpected status code %d, retrieved error='%s'", statusCode, statusCheckReponse.Error)
	}
}

func (r *InstanceTerminationReconciler) updateTerminationStatus(ctx context.Context, instance *clv1alpha2.Instance, terminationTime *metav1.Time, lastCheckTime metav1.Time) error {
	if len(instance.Status.Environments) == 0 {
		return nil
	}

	original := instance.DeepCopy()
	for i := range instance.Status.Environments {
		automation := &instance.Status.Environments[i].Automation
		automation.LastCheckTime = lastCheckTime
		if terminationTime != nil {
			automation.TerminationTime = *terminationTime
		}
	}
	// A merge patch replaces the environment list, so reject concurrent changes to the instance.
	patch := client.MergeFromWithOptions(original, client.MergeFromWithOptimisticLock{})
	if err := r.Status().Patch(ctx, instance, patch); err != nil {
		return fmt.Errorf("failed patching instance termination status: %w", err)
	}
	return nil
}

// TerminateInstance terminates the Instance.
//
// The termination time is recorded before stopping the instance: once stopped, the instance
// no longer matches the termination selector, so a timestamp recorded afterwards could be lost.
// If stopping fails, the instance keeps running with the termination time already set, and
// the returned error lets the caller retry: the operation is idempotent and converges.
func (r *InstanceTerminationReconciler) TerminateInstance(ctx context.Context, instance *clv1alpha2.Instance) error {
	log := ctrl.LoggerFrom(ctx).WithName("termination")
	log.Info("terminating instance")

	submissionRequired := false

	now := metav1.Now()
	if err := r.updateTerminationStatus(ctx, instance, &now, now); err != nil {
		return err
	}

	environmentList, err := RetrieveEnvironmentList(ctx, r.Client, instance)
	if err != nil {
		log.Info("failed retrieving environment list", "error", err)
		return err
	}

	for _, environment := range environmentList {
		if err := CheckEnvironmentValidity(instance, environment); err != nil {
			log.Info("instance not eligible for submission", "error", err)
		} else {
			submissionRequired = true
			log.Info("submission required")
		}
		instance.SetLabels(forge.InstanceAutomationLabelsOnTermination(instance.GetLabels(), environment.Name, submissionRequired))
	}

	instance.Spec.Running = false

	return r.Update(ctx, instance)
}
