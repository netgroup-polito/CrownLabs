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

package forge

import (
	"maps"
	"strconv"

	"sigs.k8s.io/controller-runtime/pkg/client"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	ctrlcommon "github.com/netgroup-polito/CrownLabs/operators/pkg/controller/common"
)

const (
	// LabelManagedByKey is the key of the label identifying the managing resource.
	LabelManagedByKey = "crownlabs.polito.it/managed-by"
	// LabelInstanceKey is the key of the label identifying the instance name.
	LabelInstanceKey = "crownlabs.polito.it/instance"
	// LabelWorkspaceKey is the key of the label identifying the workspace name.
	LabelWorkspaceKey = "crownlabs.polito.it/workspace"
	// LabelTemplateKey is the key of the label identifying the template name.
	LabelTemplateKey = "crownlabs.polito.it/template"
	// LabelTenantKey is the key of the label identifying the tenant name.
	LabelTenantKey = "crownlabs.polito.it/tenant"
	// LabelNameKey is the key of the label identifying the resource name.
	LabelNameKey = "crownlabs.polito.it/name"
	// LabelPersistentKey is the key of the label identifying if any environment is persistent.
	LabelPersistentKey = "crownlabs.polito.it/persistent"
	// LabelComponentKey is the key of the label identifying the component name.
	LabelComponentKey = "crownlabs.polito.it/component"
	// LabelMetricsEnabled is the key of the label identifying if metrics are enabled.
	LabelMetricsEnabled = "crownlabs.polito.it/metrics-enabled"
	// LabelTypeKey is the key of the label identifying the resource type.
	LabelTypeKey = "crownlabs.polito.it/type"
	// LabelVolumeTypeKey is the key of the label identifying the volume type.
	LabelVolumeTypeKey = "crownlabs.polito.it/volume-type"
	// LabelNodeSelectorKey is the key of the label identifying if a node selector is present.
	LabelNodeSelectorKey = "crownlabs.polito.it/has-node-selector"
	// LabelEnvironmentKey is the key of the label identifying the environment name.
	LabelEnvironmentKey = "crownlabs.polito.it/environment"
	// LabelNativeVNCKey is the key of the label identifying if the instance has native VNC enabled.
	LabelNativeVNCKey = "crownlabs.polito.it/native-vnc"
	// labelGuiModeKeyPrefix is the prefix of the per-environment Instance labels recording the
	// graphical interface mode each VM environment was created with.
	labelGuiModeKeyPrefix = "crownlabs.polito.it/gui-mode-"
	// GuiModeNoneLabelValue is the gui-mode label value of VM environments without a graphical interface.
	GuiModeNoneLabelValue = "None"

	// InstanceTerminationSelectorLabel -> label for Instances which have to be be checked for termination.
	InstanceTerminationSelectorLabel = "crownlabs.polito.it/watch-for-instance-termination"
	// InstanceSubmissionSelectorLabel -> label for Instances which have to be submitted.
	InstanceSubmissionSelectorLabel = "crownlabs.polito.it/instance-submission-requested"
	// InstanceSubmissionCompletedLabel -> label for Instances that have been submitted.
	InstanceSubmissionCompletedLabel = "crownlabs.polito.it/instance-submission-completed"
	// ProvisionJobLabel -> Key of the label added by the Provision Job to flag the PVC after it completed.
	ProvisionJobLabel = "crownlabs.polito.it/volume-provisioning"
	// InstanceInactivityIgnoreNamespace -> label added to the Namespace to ignore inactivity termination for Instances in it.
	InstanceInactivityIgnoreNamespace = "crownlabs.polito.it/instance-inactivity-ignore"
	// ExpirationIgnoreNamespace -> label added to the Namespace to ignore expiration termination for Instances in it.
	ExpirationIgnoreNamespace = "crownlabs.polito.it/expiration-ignore"

	// EnvironmentNameLabel -> Key of the label used to store the environment name.
	EnvironmentNameLabel = "crownlabs.polito.it/environment-name"

	labelManagedByInstanceValue  = "instance"
	labelManagedByTenantValue    = "tenant"
	labelManagedByWorkspaceValue = "workspace"
	labelManagedByShVolValue     = "sharedvolume"
	labelTypeWorkspaceValue      = "workspace"
	labelTypeTenantValue         = "tenant"
	labelTypeSandboxValue        = "sandbox"

	labelAllowInstanceAccessKey   = "crownlabs.polito.it/allow-instance-access"
	labelAllowInstanceAccessValue = "true"

	// ProvisionJobValueOk -> Value of the label added by the Provision Job to flag the PVC when everything worked fine.
	ProvisionJobValueOk = "completed"
	// ProvisionJobValuePending -> Value of the label added by the Provision Job to flag the PVC when it hasn't completed yet.
	ProvisionJobValuePending = "pending"

	// VolumeTypeValueShVol -> Value of the label for PVC which has been created by a Shared Volume.
	VolumeTypeValueShVol = "sharedvolume"
	// VolumeTypeValueMirror -> Value of the label for PVC which has been created to mirror another PVC.
	VolumeTypeValueMirror = "mirror"

	labelFirstNameKey = "crownlabs.polito.it/first-name"
	labelLastNameKey  = "crownlabs.polito.it/last-name"

	// AlertAnnotationNum -> the number of mail sent to the tenant to inform that the instance will be stopped/removed.
	AlertAnnotationNum = "crownlabs.polito.it/number-alerts-sent"

	// LastActivityAnnotation -> timestamp of the last access detected to the instance.
	LastActivityAnnotation = "crownlabs.polito.it/last-activity"

	// LastActivityCheckTimestampAnnotation -> timestamp of the last time Prometheus was queried for activity.
	LastActivityCheckTimestampAnnotation = "crownlabs.polito.it/last-activity-check-timestamp"

	// LastNotificationTimestampAnnotation -> timestamp of the last notification sent to the tenant.
	LastNotificationTimestampAnnotation = "crownlabs.polito.it/last-notification-timestamp"

	// LastRunningAnnotation ->  previous value of the `Running` field of the Instance.
	LastRunningAnnotation = "crownlabs.polito.it/last-running"

	// LastPoweredOffTimestampAnnotation -> timestamp of the last time the instance was powered off.
	LastPoweredOffTimestampAnnotation = "crownlabs.polito.it/last-powered-off-timestamp"

	// DestructionAlertsSentAnnotation -> the number of mail sent to the tenant to inform that the instance will be destroyed.
	DestructionAlertsSentAnnotation = "crownlabs.polito.it/destruction-alerts-sent"

	// LastDestructionNotificationTimestampAnnotation -> timestamp of the last notification sent to the tenant to inform that the instance will be destroyed.
	LastDestructionNotificationTimestampAnnotation = "crownlabs.polito.it/last-destruction-notification-timestamp"

	// NoWorkspacesLabelKey -> label to be set when no workspaces are associated to the tenant.
	NoWorkspacesLabelKey = "crownlabs.polito.it/no-workspaces"
	// NoWorkspacesLabelValue -> value of the label to be set when no workspaces are associated to the tenant.
	NoWorkspacesLabelValue = "true"

	// CustomNumberOfAlertsAnnotation -> annotation to mark an Instance as having a custom number of alerts.
	CustomNumberOfAlertsAnnotation = "crownlabs.polito.it/custom-number-alerts"

	// ExpiringWarningNotificationTimestampAnnotation -> annotation to store the timestamp of the expiring warning notification.
	ExpiringWarningNotificationTimestampAnnotation = "crownlabs.polito.it/expiring-warning-notification-timestamp"

	// NotifiedWorkspaceAnnotationPrefix -> prefix of the annotations, one per workspace, recording that the tenant has been
	// notified (via email) about being added to a workspace: the key is the prefix followed by the workspace name, and the value
	// is the RFC 3339 timestamp of when the addition was recorded, prefixed by "dry-run:" if notifications were disabled.
	NotifiedWorkspaceAnnotationPrefix = "notified-workspace.crownlabs.polito.it/"

	// AuthorizationAnnotationKey is the key of the annotation that shows which labels are requested on the target namespace to mirror the PVC.
	AuthorizationAnnotationKey = "pmp.crownlabs.polito.it/required-target-ns-labels"
	// MyDriveAuthorizationAnnotationValue is the value of the annotation in case mirror origin is a MyDrive PVC.
	MyDriveAuthorizationAnnotationValue = "crownlabs.polito.it/type=tenant,crownlabs.polito.it/name={tenant-id}"
	// ShVolAuthorizationAnnotationValue is the value of the annotation in case mirror origin is a SharedVolume PVC.
	ShVolAuthorizationAnnotationValue = "crownlabs.polito.it/type=tenant"

	// LabelSnapshotArtifactKey marks a PVC produced by the snapshot controller. Only volumes carrying
	// it may be used as a LocalVM source outside the public snapshot catalog.
	LabelSnapshotArtifactKey = "crownlabs.polito.it/snapshot-artifact"
	// LabelSnapshotArtifactValue is the value expected on LabelSnapshotArtifactKey.
	LabelSnapshotArtifactValue = "true"
)

// InstanceLabels receives in input a set of labels and returns the updated set depending on the specified template,
// along with a boolean value indicating whether an update should be performed.
func InstanceLabels(labels map[string]string, template *clv1alpha2.Template, instance *clv1alpha2.Instance) (map[string]string, bool) {
	labels = deepCopyLabels(labels)
	update := false

	update = updateLabel(labels, LabelManagedByKey, labelManagedByInstanceValue) || update
	update = updateLabel(labels, LabelWorkspaceKey, template.Spec.WorkspaceRef.Name) || update
	update = updateLabel(labels, LabelTemplateKey, template.Name) || update
	update = updateLabel(labels, LabelPersistentKey, persistentLabelValue(template.Spec.EnvironmentList)) || update
	update = updateLabel(labels, LabelNodeSelectorKey, nodeSelectorLabelValue(instance, template)) || update

	// Record the graphical interface mode each VM environment is created with. The label is
	// written once and never updated: later changes to the template must not affect the existing environments.
	for i := range template.Spec.EnvironmentList {
		environment := &template.Spec.EnvironmentList[i]
		if !isVMEnvironment(environment) {
			continue
		}
		key := GuiModeLabelKey(environment.Name)
		if _, found := labels[key]; !found {
			labels[key] = guiModeLabelValue(environment)
			update = true
		}
	}

	if instance != nil {
		if instance.Spec.StatusCheckURL != "" && labels[InstanceTerminationSelectorLabel] == "" {
			update = updateLabel(labels, InstanceTerminationSelectorLabel, strconv.FormatBool(true))
		}
	}

	return labels, update
}

// InstanceObjectLabels receives in input a set of labels and returns the updated set depending on the specified instance.
func InstanceObjectLabels(labels map[string]string, instance *clv1alpha2.Instance) map[string]string {
	labels = deepCopyLabels(labels)

	labels[LabelManagedByKey] = labelManagedByInstanceValue
	labels[LabelInstanceKey] = instance.Name
	labels[LabelTemplateKey] = instance.Spec.Template.Name
	labels[LabelTenantKey] = instance.Spec.Tenant.Name

	return labels
}

// EnvironmentObjectLabels receives in input a set of labels and returns the updated set depending on the specified environment.
func EnvironmentObjectLabels(labels map[string]string, instance *clv1alpha2.Instance, environment *clv1alpha2.Environment) map[string]string {
	labels = deepCopyLabels(labels)

	labels[LabelManagedByKey] = labelManagedByInstanceValue
	labels[LabelInstanceKey] = instance.Name
	labels[LabelEnvironmentKey] = environment.Name
	labels[LabelTemplateKey] = instance.Spec.Template.Name
	labels[LabelTenantKey] = instance.Spec.Tenant.Name

	return labels
}

// SandboxObjectLabels receives in input a set of labels and the tenant name, returns the updated set.
func SandboxObjectLabels(labels map[string]string, name string) map[string]string {
	labels = deepCopyLabels(labels)

	labels[LabelManagedByKey] = labelManagedByTenantValue
	labels[LabelTypeKey] = labelTypeSandboxValue
	labels[LabelTenantKey] = name

	return labels
}

// InstanceSelectorLabels returns a set of selector labels depending on the specified instance.
func InstanceSelectorLabels(instance *clv1alpha2.Instance) map[string]string {
	return map[string]string{
		LabelInstanceKey: instance.Name,
		LabelTemplateKey: instance.Spec.Template.Name,
		LabelTenantKey:   instance.Spec.Tenant.Name,
	}
}

// EnvironmentSelectorLabels returns a set of selector labels depending on the specified environment.
func EnvironmentSelectorLabels(instance *clv1alpha2.Instance, environment *clv1alpha2.Environment) map[string]string {
	return map[string]string{
		LabelInstanceKey:    instance.Name,
		LabelEnvironmentKey: environment.Name,
		LabelTemplateKey:    instance.Spec.Template.Name,
		LabelTenantKey:      instance.Spec.Tenant.Name,
	}
}

// InstanceAutomationLabelsOnTermination returns a set of labels to be set on an instance when it is terminated.
func InstanceAutomationLabelsOnTermination(labels map[string]string, envName string, submissionRequired bool) map[string]string {
	labels = deepCopyLabels(labels)
	labels[EnvironmentNameLabel] = envName
	labels[InstanceTerminationSelectorLabel] = strconv.FormatBool(false)
	labels[InstanceSubmissionSelectorLabel] = strconv.FormatBool(submissionRequired)
	return labels
}

// InstanceAutomationLabelsOnSubmission returns a set of labels to be set on an instance when it is submitted.
func InstanceAutomationLabelsOnSubmission(labels map[string]string, envName string, submissionSucceded bool) map[string]string {
	labels = deepCopyLabels(labels)
	labels[EnvironmentNameLabel] = envName
	labels[InstanceSubmissionSelectorLabel] = strconv.FormatBool(false)
	labels[InstanceSubmissionCompletedLabel] = strconv.FormatBool(submissionSucceded)
	return labels
}

// MonitorableServiceLabels returns adds a label for a service so that it is monitored by the Instance ServiceMonitor.
func MonitorableServiceLabels(labels map[string]string) map[string]string {
	labels = deepCopyLabels(labels)
	labels[LabelMetricsEnabled] = strconv.FormatBool(true)
	return labels
}

// InstanceComponentLabels returns a set of labels to be set on an instance component when it is created.
func InstanceComponentLabels(instance *clv1alpha2.Instance, componentName string) map[string]string {
	return InstanceObjectLabels(map[string]string{
		LabelComponentKey: componentName,
	}, instance)
}

// SharedVolumeLabels receives in input a set of labels and returns the updated set.
func SharedVolumeLabels(labels map[string]string) (map[string]string, bool) {
	labels = deepCopyLabels(labels)
	update := false

	update = updateLabel(labels, LabelManagedByKey, labelManagedByShVolValue) || update

	return labels, update
}

// SharedVolumeObjectLabels receives in input a set of labels and returns the updated set depending on the specified shared volume.
func SharedVolumeObjectLabels(labels map[string]string) map[string]string {
	labels = deepCopyLabels(labels)

	labels[LabelManagedByKey] = labelManagedByShVolValue
	labels[LabelVolumeTypeKey] = VolumeTypeValueShVol

	return labels
}

// TenantLabels receives in input a set of labels and returns the updated set depending on the specified tenant.
func TenantLabels(labels map[string]string, tenant *clv1alpha2.Tenant, targetLabel ctrlcommon.KVLabel) map[string]string {
	labels = deepCopyLabels(labels)

	labels = UpdateTenantResourceCommonLabels(labels, targetLabel)
	labels[labelFirstNameKey] = CleanTenantName(tenant.Spec.FirstName)
	labels[labelLastNameKey] = CleanTenantName(tenant.Spec.LastName)

	return labels
}

// TenantNamespaceLabels receives in input a set of labels and returns the updated set for a tenant namespace.
func TenantNamespaceLabels(labels map[string]string, tenant *clv1alpha2.Tenant, tenantCommonNSLabels map[string]string) map[string]string {
	labels = deepCopyLabels(labels)

	maps.Copy(labels, tenantCommonNSLabels)
	labels[LabelNameKey] = tenant.Name

	return labels
}

// deepCopyLabels creates a copy of the labels map.
func deepCopyLabels(input map[string]string) map[string]string {
	output := map[string]string{}
	maps.Copy(output, input)
	return output
}

// updateLabel configures a map entry to a given value, and returns whether a change was performed.
func updateLabel(labels map[string]string, key, value string) bool {
	if labels[key] != value {
		labels[key] = value
		return true
	}
	return false
}

// persistentLabelValue returns the value to be assigned to the persistent label, depending on the environment list.
func persistentLabelValue(environmentList []clv1alpha2.Environment) string {
	for i := range environmentList {
		if environmentList[i].Persistent {
			return strconv.FormatBool(true)
		}
	}
	return strconv.FormatBool(false)
}

// nodeSelectorLabelValue returns the value to be assigned to the node selector label, depending on the presence or the absence of the field.
func nodeSelectorLabelValue(instance *clv1alpha2.Instance, template *clv1alpha2.Template) string {
	if instance != nil && template != nil {
		nodeSel := NodeSelectorLabels(instance, template)
		if len(nodeSel) > 0 {
			return strconv.FormatBool(true)
		}
	}
	return strconv.FormatBool(false)
}

// InstanceNameFromLabels receives in input a set of labels and returns the instance name, if any.
func InstanceNameFromLabels(labels map[string]string) (string, bool) {
	// if LabelInstanceKey is present instance will receive the associated value and found will be set to true.
	instance, found := labels[LabelInstanceKey]
	return instance, found
}

// UpdateWorkspaceResourceCommonLabels updates the common labels for resources managed by the workspace controller.
// Note: uses nil check instead of deepCopyLabels for performance optimization (lightweight function with minimal overhead).
func UpdateWorkspaceResourceCommonLabels(labels map[string]string, targetLabel ctrlcommon.KVLabel) map[string]string {
	if labels == nil {
		labels = make(map[string]string, 1)
	}
	labels[targetLabel.GetKey()] = targetLabel.GetValue()
	labels[LabelManagedByKey] = labelManagedByWorkspaceValue

	return labels
}

// TemplateLabelSelector returns a label selector for a specific template name.
func TemplateLabelSelector(templateName string) client.MatchingLabels {
	return client.MatchingLabels{
		LabelTemplateKey: templateName,
	}
}

// GuiModeLabelKey returns the key of the Instance label recording the graphical interface
// mode of the given environment.
func GuiModeLabelKey(environmentName string) string {
	return labelGuiModeKeyPrefix + environmentName
}

// guiModeLabelValue returns the gui-mode label value describing the given environment.
func guiModeLabelValue(environment *clv1alpha2.Environment) string {
	guiMode := EffectiveGuiMode(environment)
	if guiMode == "" {
		return GuiModeNoneLabelValue
	}
	return string(guiMode)
}

// EffectiveGuiMode returns how the graphical desktop of the environment is reached: guiMode
// when set, otherwise the one implied by the legacy guiEnabled flag (true means Web).
func EffectiveGuiMode(environment *clv1alpha2.Environment) clv1alpha2.GuiMode {
	if environment.GuiMode != "" {
		return environment.GuiMode
	}
	if environment.GuiEnabled {
		return clv1alpha2.GuiModeWeb
	}
	return ""
}

// isVMEnvironment returns whether the environment is backed by a KubeVirt virtual machine.
func isVMEnvironment(environment *clv1alpha2.Environment) bool {
	switch environment.EnvironmentType {
	case clv1alpha2.ClassVM, clv1alpha2.ClassCloudVM, clv1alpha2.ClassLocalVM:
		return true
	default:
		return false
	}
}

// EnvironmentWithRecordedGuiMode returns the given template environment as the instance was created with:
// VM environments keep the graphical interface mode recorded on the instance, while the others
// (and the VMs with no valid recorded mode) take the effective mode of the template.
func EnvironmentWithRecordedGuiMode(environment *clv1alpha2.Environment, instance *clv1alpha2.Instance) *clv1alpha2.Environment {
	guiMode := EffectiveGuiMode(environment)
	if isVMEnvironment(environment) {
		switch instance.GetLabels()[GuiModeLabelKey(environment.Name)] {
		case string(clv1alpha2.GuiModeNative):
			guiMode = clv1alpha2.GuiModeNative
		case string(clv1alpha2.GuiModeWeb):
			guiMode = clv1alpha2.GuiModeWeb
		case GuiModeNoneLabelValue:
			guiMode = ""
		}
	}

	if guiMode == environment.GuiMode {
		return environment
	}
	recorded := environment.DeepCopy()
	recorded.GuiMode = guiMode
	return recorded
}
