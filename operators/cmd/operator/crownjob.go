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
	"flag"
	"fmt"
	"time"

	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"
	kueueclientset "sigs.k8s.io/kueue/client-go/clientset/versioned"

	ctrlcommon "github.com/netgroup-polito/CrownLabs/operators/pkg/controller/common"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/controller/crownjob"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

var (
	crownJobRuntimeClasses          string
	crownJobCapacity                string
	crownJobDefaultMaxRunTime       time.Duration
	crownJobDefaultMaxResources     string
	crownJobFinishedJobTTL          time.Duration
	maxConcurrentCrownJobReconciles int
	crownJobContainerEnvOpts        forge.ContainerEnvOpts
)

const (
	crownJobCtrl = "CrownJob"
)

func init() {
	flag.StringVar(&crownJobRuntimeClasses, "crownjob-runtime-classes", "",
		"The RuntimeClass of the jobs that request a given resource, as a comma-separated list of resource=runtimeClass (e.g., nvidia.com/gpu=nvidia)")
	flag.StringVar(&crownJobCapacity, "crownjob-capacity", "",
		"The job capacity, shared by the job queues of all the Workspaces, as a comma-separated list of resource=quantity (e.g., cpu=64,memory=256Gi,nvidia.com/gpu=8); empty: nothing is shared")
	flag.DurationVar(&crownJobDefaultMaxRunTime, "crownjob-default-max-run-time", 2*time.Hour,
		"The maximum run time of a job when neither its Template nor its Workspace set one (a positive Go duration, e.g., 2h, 90m)")
	flag.StringVar(&crownJobDefaultMaxResources, "crownjob-default-max-resources", "",
		"The most that one job may ask for of the resources that the jobLimits of its Workspace do not list, as a comma-separated list of resource=quantity (e.g., nvidia.com/gpu=1); empty: no bound")
	flag.StringVar(&crownJobContainerEnvOpts.ImagesTag, "container-env-sidecars-tag", "latest",
		"The tag of the content-tools image, which runs the log helper of the jobs")
	flag.StringVar(&crownJobContainerEnvOpts.ContentToolsImg, "container-env-content-tools-img", "crownlabs/content-tools",
		"The content-tools image (without its tag), which runs the log helper of the jobs: the sidecar of each job pod that saves its log into the run folder")
	flag.DurationVar(&crownJobFinishedJobTTL, "crownjob-finished-job-ttl", 10*time.Minute,
		"How long the Job of a CrownJob is kept after it ends, with its pods (a positive Go duration, e.g., 10m, 1h; the CrownJob is kept)")
	flag.IntVar(&maxConcurrentCrownJobReconciles, "max-concurrent-reconciles-crownjob", 1,
		"The maximum number of concurrent Reconciles which can be run for the CrownJob controllers")
}

// setupCrownJob configures the CrownJob controller, the controller keeping the Instances while their jobs run,
// and the controller of the job queues of the Workspaces.
func setupCrownJob(mgr manager.Manager, targetLabel ctrlcommon.KVLabel) error {
	runtimeClasses, err := forge.MapFromKVString(crownJobRuntimeClasses)
	if err != nil {
		return fmt.Errorf("invalid value of --crownjob-runtime-classes: %w", err)
	}
	capacity, err := forge.CrownJobResourceList(crownJobCapacity)
	if err != nil {
		return fmt.Errorf("invalid value of --crownjob-capacity: %w", err)
	}
	defaultMaxResources, err := forge.CrownJobResourceList(crownJobDefaultMaxResources)
	if err != nil {
		return fmt.Errorf("invalid value of --crownjob-default-max-resources: %w", err)
	}
	if crownJobDefaultMaxRunTime <= 0 {
		return fmt.Errorf("invalid value of --crownjob-default-max-run-time: %s, it must be a positive duration", crownJobDefaultMaxRunTime)
	}
	if crownJobFinishedJobTTL <= 0 {
		return fmt.Errorf("invalid value of --crownjob-finished-job-ttl: %s, it must be a positive duration", crownJobFinishedJobTTL)
	}
	if err := checkKueueKinds(mgr); err != nil {
		return err
	}

	// The visibility API of Kueue (the waiting Workloads of a ClusterQueue, for the queue positions) is an aggregated API,
	// read with the typed clientset of Kueue, built from the configuration of the manager.
	kueueClient, err := kueueclientset.NewForConfig(mgr.GetConfig())
	if err != nil {
		return fmt.Errorf("failed creating the kueue client: %w", err)
	}

	if err := (&crownjob.Reconciler{
		Client:              mgr.GetClient(),
		APIReader:           mgr.GetAPIReader(),
		TargetLabel:         targetLabel,
		EventsRecorder:      mgr.GetEventRecorderFor(crownJobCtrl),
		RuntimeClasses:      runtimeClasses,
		DefaultMaxRunTime:   crownJobDefaultMaxRunTime,
		DefaultMaxResources: defaultMaxResources,
		ContainerEnvOpts:    crownJobContainerEnvOpts,
		FinishedJobTTL:      crownJobFinishedJobTTL,
		Visibility:          kueueClient.VisibilityV1beta2(),
	}).SetupWithManager(mgr, maxConcurrentCrownJobReconciles); err != nil {
		return err
	}

	if err := (&crownjob.InstanceReconciler{
		Client:         mgr.GetClient(),
		APIReader:      mgr.GetAPIReader(),
		TargetLabel:    targetLabel,
		EventsRecorder: mgr.GetEventRecorderFor(crownJobCtrl),
	}).SetupWithManager(mgr, maxConcurrentCrownJobReconciles); err != nil {
		return err
	}

	return (&crownjob.QueueReconciler{
		Client:      mgr.GetClient(),
		APIReader:   mgr.GetAPIReader(),
		TargetLabel: targetLabel,
		Capacity:    capacity,
	}).SetupWithManager(mgr, maxConcurrentCrownJobReconciles)
}

// checkKueueKinds returns an error if the cluster does not serve the Kueue kinds used by the CrownJob controllers, in
// the version of the Go types of Kueue (kueuev1beta2.GroupVersion).
func checkKueueKinds(mgr manager.Manager) error {
	for _, obj := range []runtime.Object{
		&kueuev1beta2.ClusterQueue{}, &kueuev1beta2.LocalQueue{}, &kueuev1beta2.ResourceFlavor{},
		&kueuev1beta2.WorkloadPriorityClass{}, &kueuev1beta2.Workload{}, &kueuev1beta2.Cohort{},
	} {
		gvk, err := apiutil.GVKForObject(obj, mgr.GetScheme())
		if err != nil {
			return fmt.Errorf("the CrownJob controller needs the Kueue types in the scheme of the operator: %w", err)
		}
		if _, err := mgr.GetRESTMapper().RESTMapping(gvk.GroupKind(), gvk.Version); err != nil {
			return fmt.Errorf("the CrownJob controller needs Kueue, but the cluster does not serve %s %s (%w): install Kueue, or set --enable-crownjob=false",
				gvk.Kind, gvk.GroupVersion(), err)
		}
	}
	return nil
}
