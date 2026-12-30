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

// Package main contains the entrypoint for the Crownlabs unified operator.
package main

import (
	"flag"
	"time"

	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/klog/v2"
	virtv1 "kubevirt.io/api/core/v1"
	cdiv1beta1 "kubevirt.io/containerized-data-importer-api/pkg/apis/core/v1beta1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"

	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/activity"
	ctrlcommon "github.com/netgroup-polito/CrownLabs/operators/pkg/controller/common"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

var (
	rscheme        = runtime.NewScheme()
	enableWebhooks bool
	reschedule     = ctrlcommon.Rescheduler{
		RequeueAfterMin: 1 * 24 * time.Hour,
		RequeueAfterMax: 7 * 24 * time.Hour,
	}
)

func init() {
	utilruntime.Must(scheme.AddToScheme(rscheme))

	utilruntime.Must(clv1alpha1.AddToScheme(rscheme))
	utilruntime.Must(clv1alpha2.AddToScheme(rscheme))
	utilruntime.Must(virtv1.AddToScheme(rscheme))
	utilruntime.Must(cdiv1beta1.AddToScheme(rscheme))
	utilruntime.Must(gatewayv1.Install(rscheme))
}

func main() {
	// General settings
	var metricsAddr string
	var healthProbeAddr string
	var enableLeaderElection bool
	var tenantNamespaceCommonLabelsStr string
	var targetLabelStr string
	flag.StringVar(&metricsAddr, "metrics-addr", ":8080", "The address the metric endpoint binds to.")
	flag.StringVar(&healthProbeAddr, "health-probe-bind-address", ":8081", "The address the probe endpoint binds to.")
	flag.BoolVar(&enableLeaderElection, "enable-leader-election", false,
		"Enable leader election for controller manager. "+
			"Enabling this will ensure there is only one active controller manager.")
	flag.StringVar(&tenantNamespaceCommonLabelsStr, "tenant-namespace-common-labels", "", "A comma-separated key=value list converted into common labels to stamp on tenant namespaces")
	flag.StringVar(&targetLabelStr, "target-label", "", "Label selector in key=value format used by controllers to select managed resources")
	flag.DurationVar(&reschedule.RequeueAfterMin, "reschedule-min", reschedule.RequeueAfterMin,
		"Minimum duration to wait before requeuing the reconciliation. "+
			"Set to 0 to disable requeuing. "+
			"Default is 1 day.")
	flag.DurationVar(&reschedule.RequeueAfterMax, "reschedule-max", reschedule.RequeueAfterMax,
		"Maximum duration to wait before requeuing the reconciliation. "+
			"Set to 0 to disable requeuing. "+
			"Default is 7 days.")

	// Enabling modules
	var enableTenant bool
	var enableWorkspace bool
	var enableInstance bool
	var enableTemplate bool
	var enableInstanceSnapshot bool
	var enableSharedVolume bool
	var enablePmp bool
	var enableKeycloak bool
	var enableImageList bool
	flag.BoolVar(&enableTenant, "enable-tenant", false, "Enable the tenant controller.")
	flag.BoolVar(&enableWorkspace, "enable-workspace", false, "Enable the workspace controller.")
	flag.BoolVar(&enableInstance, "enable-instance", false, "Enable the instance webhook when webhooks are enabled.")
	flag.BoolVar(&enableTemplate, "enable-template", false, "Enable the template controller. Defaults to --enable-instance.")
	flag.BoolVar(&enableInstanceSnapshot, "enable-instancesnapshot", true, "Enable the instance snapshot controller.")
	flag.BoolVar(&enableSharedVolume, "enable-sharedvolume", false, "Enable the sharedvolume controller.")
	flag.BoolVar(&enablePmp, "enable-pmp", false, "Enable the PVC mirror provisioner.")
	flag.BoolVar(&enableKeycloak, "enable-keycloak", false, "Enable the Keycloak integration.")
	flag.BoolVar(&enableImageList, "enable-imagelist", false, "Enable the image list updater.")

	var enableActivityTracking bool
	var activityDebounceInterval time.Duration
	var activityALSBindAddr string
	flag.BoolVar(&enableActivityTracking, "enable-activity-tracking", false, "Enable tracking user activity via Envoy Access Log Service.")
	flag.DurationVar(&activityDebounceInterval, "activity-debounce-interval", activity.DefaultDebounceInterval, "Debounce interval for activity updates.")
	flag.StringVar(&activityALSBindAddr, "activity-als-bind-addr", ":9000", "The bind address for Envoy gRPC Access Log Service.")

	flag.BoolVar(&enableWebhooks, "enable-webhooks", true, "Enable the webhooks server.")

	klog.InitFlags(nil)
	flag.Parse()

	// Honor an explicit --enable-template=false even when Instances are enabled.
	templateFlagSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "enable-template" {
			templateFlagSet = true
		}
	})
	if !templateFlagSet {
		enableTemplate = enableInstance
	}

	// Set the ctrl.Log to klogr, which is compatible with klog
	ctrl.SetLogger(klog.NewKlogr())

	ctx := ctrl.SetupSignalHandler()
	log := ctrl.Log.WithName("setup")

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:                 rscheme,
		Metrics:                server.Options{BindAddress: metricsAddr},
		WebhookServer:          webhook.NewServer(webhook.Options{Port: 9443}),
		LeaderElection:         enableLeaderElection,
		HealthProbeBindAddress: healthProbeAddr,
		LivenessEndpointName:   "/healthz",
		ReadinessEndpointName:  "/ready",
	})
	if err != nil {
		klog.Fatal(err, "Unable to create manager")
	}

	tenantNamespaceCommonLabels, err := forge.MapFromKVString(tenantNamespaceCommonLabelsStr)
	if err != nil {
		klog.Fatal(err, "Unable to parse tenant namespace common labels")
	}

	targetLabel, err := ctrlcommon.ParseLabel(targetLabelStr)
	if err != nil {
		klog.Fatal(err, "Unable to parse target label")
	}

	tenantNamespaceCommonLabels[targetLabel.GetKey()] = targetLabel.GetValue()

	log.Info("Selecting resources with label", "label", targetLabel.GetKey()+"="+targetLabel.GetValue())

	tenantNamespaceCommonLabels = forge.StaticTenantNamespaceLabels(tenantNamespaceCommonLabels)

	// enabling Keycloak if modules that needs it are enabled
	enableKeycloak = enableKeycloak && (enableTenant || enableWorkspace)
	if enableKeycloak {
		err := setupKeycloak(ctx, log)
		if err != nil {
			klog.Fatal(err, "Unable to setup Keycloak actor")
		}
	} else {
		log.Info("Keycloak actor will not be initialized (not needed)")
	}

	if enableTenant {
		log.Info("Starting the tenant controller")
		err := setupTenant(mgr, log, tenantNamespaceCommonLabels, targetLabel)
		if err != nil {
			klog.Fatal(err, "Unable to create tenant controller")
		}
	}

	if enableWorkspace {
		log.Info("Starting the workspace controller")
		err := setupWorkspace(mgr, log, targetLabel)
		if err != nil {
			klog.Fatal(err, "Unable to create workspace controller")
		}
	}

	if enableTemplate {
		log.Info("Starting the template controller")
		if err := setupTemplate(mgr, targetLabel); err != nil {
			klog.Fatal(err, "Unable to create template controller")
		}
	}

	if enableInstance {
		log.Info("Starting the instance webhook")
		if err := setupInstance(mgr); err != nil {
			klog.Fatal(err, "Unable to set up instance webhook")
		}
	}

	if enableInstanceSnapshot {
		log.Info("Starting the instance snapshot controller")
		if err := setupInstanceSnapshot(mgr); err != nil {
			klog.Fatal(err, "Unable to create instance snapshot controller")
		}
	}

	if enableSharedVolume {
		log.Info("Starting the sharedvolume controller")
		err := setupSharedVolume(mgr, targetLabel)
		if err != nil {
			klog.Fatal(err, "Unable to create sharedvolume controller")
		}
	}

	if enableImageList {
		log.Info("Starting the image list updater")
		err := setupImageList(mgr, log)
		if err != nil {
			klog.Fatal(err, "Unable to setup image list updater")
		}
	}
	if enablePmp {
		log.Info("Starting the PVC mirror provisioner")
		err := setupPmp(ctx, mgr, log, targetLabel)
		if err != nil {
			klog.Fatal(err, "Unable to create PVC mirror provisioner")
		}
	}

	if enableActivityTracking {
		log.Info("Activity Tracking via Envoy ALS enabled", "bindAddr", activityALSBindAddr, "debounceInterval", activityDebounceInterval)
		activityTracker := activity.NewTracker(mgr.GetClient(), activityDebounceInterval).WithLogger(log)
		alsServer := activity.NewALSServer(activityTracker, activityALSBindAddr, log)
		if err := mgr.Add(alsServer); err != nil {
			klog.Fatal(err, "Unable to add ALS server to manager")
		}
	}

	// Setup operator probes
	if err := addOperatorProbes(mgr); err != nil {
		klog.Fatal(err, "Unable to set up operator probes")
	}

	// Start the operator
	log.Info("Starting manager")
	if err := mgr.Start(ctx); err != nil {
		klog.Fatal(err, "Failed starting manager")
	}
}

func addOperatorProbes(mgr manager.Manager) error {
	// Add readiness probe
	err := mgr.AddReadyzCheck("ready-ping", healthz.Ping)
	if err != nil {
		return err
	}

	// Add liveness probe
	err = mgr.AddHealthzCheck("health-ping", healthz.Ping)
	if err != nil {
		return err
	}

	return nil
}
