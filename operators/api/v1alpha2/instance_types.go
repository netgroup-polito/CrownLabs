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

package v1alpha2

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +kubebuilder:validation:Enum="";"Importing";"Starting";"ResourceQuotaExceeded";"Running";"Ready";"Stopping";"Off";"Failed";"CreationLoopBackoff"

// EnvironmentPhase is an enumeration of the different phases associated with
// an instance of a given environment template.
type EnvironmentPhase string

const (
	// EnvironmentPhaseUnset -> the environment phase is unknown.
	EnvironmentPhaseUnset EnvironmentPhase = ""
	// EnvironmentPhaseImporting -> the image of the environment is being imported.
	EnvironmentPhaseImporting EnvironmentPhase = "Importing"
	// EnvironmentPhaseStarting -> the environment is starting.
	EnvironmentPhaseStarting EnvironmentPhase = "Starting"
	// EnvironmentPhaseResourceQuotaExceeded -> the environment could not start because the resource quota is exceeded.
	EnvironmentPhaseResourceQuotaExceeded EnvironmentPhase = "ResourceQuotaExceeded"
	// EnvironmentPhaseRunning -> the environment is running, but not yet ready.
	EnvironmentPhaseRunning EnvironmentPhase = "Running"
	// EnvironmentPhaseReady -> the environment is ready to be accessed.
	EnvironmentPhaseReady EnvironmentPhase = "Ready"
	// EnvironmentPhaseStopping -> the environment is being stopped.
	EnvironmentPhaseStopping EnvironmentPhase = "Stopping"
	// EnvironmentPhaseOff -> the environment is currently shut down.
	EnvironmentPhaseOff EnvironmentPhase = "Off"
	// EnvironmentPhaseFailed -> the environment has failed, and cannot be restarted.
	EnvironmentPhaseFailed EnvironmentPhase = "Failed"
	// EnvironmentPhaseCreationLoopBackoff -> the environment has encountered a temporary error during creation.
	EnvironmentPhaseCreationLoopBackoff EnvironmentPhase = "CreationLoopBackoff"
)

// InstanceContentUrls specifies optional urls for advanced integration features.
type InstanceContentUrls struct {
	// URL from which GET the archive to be extracted into Template.ContainerStartupOptions.ContentPath. This field, if set, OVERRIDES Template.ContainerStartupOptions.SourceArchiveURL.
	Origin string `json:"origin,omitempty"`

	// URL to which POST an archive with the contents found (at instance termination) in Template.ContainerStartupOptions.ContentPath.
	Destination string `json:"destination,omitempty"`
}

// InstanceSpec is the specification of the desired state of the Instance.
type InstanceSpec struct {
	// The reference to the Template to be instantiated.
	Template GenericRef `json:"template.crownlabs.polito.it/TemplateRef"`

	// The reference to the Tenant which owns the Instance object.
	Tenant GenericRef `json:"tenant.crownlabs.polito.it/TenantRef"`

	// +kubebuilder:default=true
	// +kubebuilder:validation:Optional

	// Whether the current instance is running or not.
	// The meaning of this flag is different depending on whether the instance
	// refers to a persistent environment or not. If the first case, it allows to
	// stop the environment (e.g. the underlying VM) without deleting the associated
	// disk. Setting the flag to true will restart the environment, attaching it
	// to the same disk used previously. Differently, if the environment is not
	// persistent, it only tears down the exposition objects, making the instance
	// effectively unreachable from outside the cluster, but allowing the
	// subsequent recreation without data loss.
	Running bool `json:"running"`

	// Custom name the user can assign and change at any time
	// in order to more easily identify the instance.
	// +kubebuilder:validation:Optional
	PrettyName string `json:"prettyName"`

	// Labels that are used for the selection of the node.
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`

	// StatusCheckURL urls for advanced integration features.
	StatusCheckURL string `json:"statusCheckUrl,omitempty"`

	ContentUrls map[string]InstanceContentUrls `json:"contentUrls,omitempty"`

	// Optional specification of the Instance service exposure.
	// If set, it will be used to expose the Instance services to the outside world.
	// LoadBalancer will be created with the specified ports thanks to MetalLB and annotations.
	PublicExposure *InstancePublicExposure `json:"publicExposure,omitempty"`
}

// InstanceAutomationStatus reflects the status of the instance's automation (termination and submission).
type InstanceAutomationStatus struct {
	// The last time the Instance desired status was checked.
	LastCheckTime metav1.Time `json:"lastCheckTime,omitempty"`

	// The (possibly expected) termination time of the Instance.
	TerminationTime metav1.Time `json:"terminationTime,omitempty"`

	// The time the Instance content submission has been completed.
	SubmissionTime metav1.Time `json:"submissionTime,omitempty"`
}

// InstanceStatusEnv reflects the status of an instance's environment.
type InstanceStatusEnv struct {
	// The name identifying the specific environment.
	// It is equivalent to the name of a template's environment.
	// +kubebuilder:validation:Pattern="^[a-z\\d][a-z\\d-]{2,10}[a-z\\d]$"
	Name string `json:"name"`

	// The current status Instance, with reference to the associated environment
	// (e.g. VM). This conveys which resource is being created, as well as
	// whether the associated VM is being scheduled, is running or ready to
	// accept incoming connections.
	Phase EnvironmentPhase `json:"phase,omitempty"`

	// Whether the Gateway or any other entity has accepted the exposition of the Instance to the outside world.
	// This is required for the Instance to be exposed to the outside world.
	// If not set, the Instance will not be exposed to the outside world.
	// +kubebuilder:default=false
	ExpositionAccepted bool `json:"expositionAccepted,omitempty"`

	// The internal IP address associated with the remote environment, which can
	// be used to access it through the SSH protocol (leveraging the SSH bastion
	// in case it is not contacted from another CrownLabs Instance).
	IP string `json:"ip,omitempty"`

	// The websocket endpoint of the graphical desktop served by QEMU's native VNC
	// server. Set only for VM environments with guiMode Native, which are not
	// reachable as a web page through the instance URL.
	VNCEndpoint string `json:"vncEndpoint,omitempty"`

	// The amount of time the Instance required to become ready for the first time
	// upon creation.
	InitialReadyTime string `json:"initialReadyTime,omitempty"`

	// Timestamps of the Instance automation phases (check, termination and submission).
	Automation InstanceAutomationStatus `json:"automation,omitempty"`
}

// InstanceStatus reflects the most recently observed status of the Instance.
type InstanceStatus struct {
	// The node on which the Instance is running.
	NodeName string `json:"nodeName,omitempty"`

	// The actual nodeSelector assigned to the Instance.
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`

	// The current phase of the Instance based on all environments.
	Phase EnvironmentPhase `json:"phase,omitempty"`

	// The URL that consitutes the root for the urls of each environment within the instance.
	// It is possible to access the remote desktop of the instance
	// (in case of graphical environments served as web pages: environments with
	// guiMode Native expose their desktop through vncEndpoint instead).
	URL string `json:"url,omitempty"`

	// Environments contains the status of the instance's environments.
	// +listType=map
	// +listMapKey=name
	Environments []InstanceStatusEnv `json:"environments,omitempty"`

	// The status of the Instance service exposure, if any.
	PublicExposure *InstancePublicExposureStatus `json:"publicExposure,omitempty"`
}

// InstancePublicExposure defines the specifications for the public exposure of an instance.
type InstancePublicExposure struct {
	// The list of ports to expose.
	// If 'Port' is set to 0, a random port from the ephemeral range will be assigned.
	// If no ports are specified, the service will not be exposed with a LoadBalancer
	Ports []PublicServicePort `json:"ports,omitempty"`
}

// PublicServicePort defines the mapping of ports for a service.
type PublicServicePort struct {
	// A friendly name for the port.
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]{0,13}[a-z0-9])?$`
	Name string `json:"name"`
	// The public port to request. If 0 in spec, a random port from the ephemeral range will be assigned.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=65535
	// +kubebuilder:default=0
	Port int32 `json:"port"`
	// The port on the container to target.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	TargetPort int32 `json:"targetPort"`
	// The port protocol
	// +kubebuilder:validation:Enum=TCP;UDP;SCTP
	// +kubebuilder:default=TCP
	Protocol corev1.Protocol `json:"protocol,omitempty"`
}

// PublicExposurePhase is an enumeration of the different phases associated with the public exposure of an instance.
// +kubebuilder:validation:Enum="";"Provisioning";"Ready";"Error"
type PublicExposurePhase string

const (
	// PublicExposurePhaseUnset -> the public exposure phase is unknown or unset.
	PublicExposurePhaseUnset PublicExposurePhase = ""
	// PublicExposurePhaseProvisioning -> the public exposure is being provisioned.
	PublicExposurePhaseProvisioning PublicExposurePhase = "Provisioning"
	// PublicExposurePhaseReady -> the public exposure is ready and accessible.
	PublicExposurePhaseReady PublicExposurePhase = "Ready"
	// PublicExposurePhaseError -> an error occurred during public exposure provisioning.
	PublicExposurePhaseError PublicExposurePhase = "Error"
)

// InstancePublicExposureStatus defines the observed state of the public exposure.
type InstancePublicExposureStatus struct {
	// The external IP address assigned to the LoadBalancer service.
	ExternalIP string `json:"externalIP,omitempty"`
	// The list of port mappings with the actually assigned public ports in 'Port' field.
	Ports []PublicServicePort `json:"ports,omitempty"`
	// The current phase of the public exposure.
	Phase PublicExposurePhase `json:"phase,omitempty"`
	// Message provides more details about the status, especially in case of an error.
	Message string `json:"message,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName="inst"
// +kubebuilder:printcolumn:name="Pretty Name",type=string,JSONPath=`.spec.prettyName`
// +kubebuilder:printcolumn:name="Running",type=string,JSONPath=`.spec.running`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Exposition Accepted",type=boolean,JSONPath=`.status.environments[0].expositionAccepted`
// +kubebuilder:printcolumn:name="URL",type=string,JSONPath=`.status.environments[0].url`,priority=10
// +kubebuilder:printcolumn:name="IP Address",type=string,JSONPath=`.status.environments[0].ip`,priority=10
// +kubebuilder:printcolumn:name="Ready In",type=string,JSONPath=`.status.environments[0].initialReadyTime`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// Instance describes the instance of a CrownLabs environment Template.
type Instance struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   InstanceSpec   `json:"spec,omitempty"`
	Status InstanceStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// InstanceList contains a list of Instance objects.
type InstanceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Instance `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Instance{}, &InstanceList{})
}
