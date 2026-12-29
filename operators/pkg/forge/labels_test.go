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

package forge_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	ctrlcommon "github.com/netgroup-polito/CrownLabs/operators/pkg/controller/common"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

var _ = Describe("Labels forging", func() {

	const (
		instanceName      = "kubernetes-0000"
		instanceNamespace = "tenant-tester"
		templateName      = "kubernetes"
		templateNamespace = "workspace-netgroup"
		tenantName        = "tester"
		workspaceName     = "netgroup"
		environmentName   = "control-plane"
		statusCheckURL    = "https://some/url"
		componentName     = "crownlabs-component"
		sandboxName       = "sandbox"
	)

	Describe("The forge.InstanceLabels function", func() {
		var template clv1alpha2.Template
		var instance clv1alpha2.Instance

		type InstanceLabelsCase struct {
			Input           map[string]string
			ExpectedOutput  map[string]string
			ExpectedUpdated bool
		}

		type InstancePersistentLabelCase struct {
			EnvironmentList []clv1alpha2.Environment
			ExpectedValue   string
		}

		type NodeSelectorEnabledLabelCase struct {
			TemplateNodeSelector *map[string]string
			InstanceNodeSelector map[string]string
			ExpectedValue        string
		}

		type InstanceAutomationLabelCase struct {
			Input          map[string]string
			ContentUrls    map[string]*clv1alpha2.InstanceContentUrls
			StatusCheckURL string
			ExpectedValue  string
		}

		BeforeEach(func() {
			template = clv1alpha2.Template{
				ObjectMeta: metav1.ObjectMeta{Name: templateName, Namespace: templateNamespace},
				Spec: clv1alpha2.TemplateSpec{
					WorkspaceRef: clv1alpha2.GenericRef{Name: workspaceName},
				},
			}
		})

		DescribeTable("Correctly populates the labels set",
			func(c InstanceLabelsCase) {
				output, updated := forge.InstanceLabels(c.Input, &template, nil)

				Expect(output).To(Equal(c.ExpectedOutput))
				Expect(updated).To(BeIdenticalTo(c.ExpectedUpdated))
			},
			Entry("When the input labels map is nil", InstanceLabelsCase{
				Input: nil,
				ExpectedOutput: map[string]string{
					"crownlabs.polito.it/managed-by":        "instance",
					"crownlabs.polito.it/workspace":         workspaceName,
					"crownlabs.polito.it/template":          templateName,
					"crownlabs.polito.it/persistent":        "false",
					"crownlabs.polito.it/has-node-selector": "false",
				},
				ExpectedUpdated: true,
			}),
			Entry("When the input labels map already contains the expected values", InstanceLabelsCase{
				Input: map[string]string{
					"crownlabs.polito.it/managed-by":        "instance",
					"crownlabs.polito.it/workspace":         workspaceName,
					"crownlabs.polito.it/template":          templateName,
					"crownlabs.polito.it/persistent":        "false",
					"user/key":                              "user/value",
					"crownlabs.polito.it/has-node-selector": "false",
				},
				ExpectedOutput: map[string]string{
					"crownlabs.polito.it/managed-by":        "instance",
					"crownlabs.polito.it/workspace":         workspaceName,
					"crownlabs.polito.it/template":          templateName,
					"crownlabs.polito.it/persistent":        "false",
					"user/key":                              "user/value",
					"crownlabs.polito.it/has-node-selector": "false",
				},
				ExpectedUpdated: false,
			}),
			Entry("When the input labels map contains only part of the expected values", InstanceLabelsCase{
				Input: map[string]string{
					"crownlabs.polito.it/workspace": workspaceName,
					"user/key":                      "user/value",
				},
				ExpectedOutput: map[string]string{
					"crownlabs.polito.it/managed-by":        "instance",
					"crownlabs.polito.it/workspace":         workspaceName,
					"crownlabs.polito.it/template":          templateName,
					"crownlabs.polito.it/persistent":        "false",
					"user/key":                              "user/value",
					"crownlabs.polito.it/has-node-selector": "false",
				},
				ExpectedUpdated: true,
			}),
		)

		DescribeTable("Correctly records the graphical interface mode of the VM environments",
			func(environment clv1alpha2.Environment, input map[string]string, expectedValue string) {
				template.Spec.EnvironmentList = []clv1alpha2.Environment{environment}
				output, _ := forge.InstanceLabels(input, &template, nil)

				key := forge.GuiModeLabelKey(environment.Name)
				if expectedValue == "" {
					Expect(output).NotTo(HaveKey(key))
				} else {
					Expect(output).To(HaveKeyWithValue(key, expectedValue))
				}
			},
			Entry("When the VM is served by native VNC",
				clv1alpha2.Environment{Name: "env-1", EnvironmentType: clv1alpha2.ClassVM, GuiMode: clv1alpha2.GuiModeNative},
				nil, "Native"),
			Entry("When the VM is served by noVNC",
				clv1alpha2.Environment{Name: "env-1", EnvironmentType: clv1alpha2.ClassCloudVM, GuiMode: clv1alpha2.GuiModeWeb},
				nil, "Web"),
			Entry("When the VM has no graphical interface",
				clv1alpha2.Environment{Name: "env-1", EnvironmentType: clv1alpha2.ClassLocalVM},
				nil, "None"),
			Entry("When the VM template predates guiMode and enables the GUI",
				clv1alpha2.Environment{Name: "env-1", EnvironmentType: clv1alpha2.ClassVM, GuiEnabled: true},
				nil, "Web"),
			Entry("When the label is already present, even if the template changed afterwards",
				clv1alpha2.Environment{Name: "env-1", EnvironmentType: clv1alpha2.ClassVM, GuiMode: clv1alpha2.GuiModeWeb},
				map[string]string{"crownlabs.polito.it/gui-mode-env-1": "Native"}, "Native"),
			Entry("When the environment is a container",
				clv1alpha2.Environment{Name: "env-1", EnvironmentType: clv1alpha2.ClassContainer, GuiMode: clv1alpha2.GuiModeWeb},
				nil, ""),
		)

		DescribeTable("Correctly configures the persistent label",
			func(c InstancePersistentLabelCase) {
				template.Spec.EnvironmentList = c.EnvironmentList
				output, _ := forge.InstanceLabels(map[string]string{}, &template, nil)
				Expect(output).To(HaveKeyWithValue("crownlabs.polito.it/persistent", c.ExpectedValue))
			},
			Entry("When a single, non-persistent environment is present", InstancePersistentLabelCase{
				EnvironmentList: []clv1alpha2.Environment{{Persistent: false}},
				ExpectedValue:   "false",
			}),
			Entry("When multiple, non-persistent environments are present", InstancePersistentLabelCase{
				EnvironmentList: []clv1alpha2.Environment{{Persistent: false}, {Persistent: false}},
				ExpectedValue:   "false",
			}),
			Entry("When a single, persistent environment is present", InstancePersistentLabelCase{
				EnvironmentList: []clv1alpha2.Environment{{Persistent: true}},
				ExpectedValue:   "true",
			}),
			Entry("When multiple, persistent environments are present", InstancePersistentLabelCase{
				EnvironmentList: []clv1alpha2.Environment{{Persistent: true}, {Persistent: true}},
				ExpectedValue:   "true",
			}),
			Entry("When multiple, mixed environments are present", InstancePersistentLabelCase{
				EnvironmentList: []clv1alpha2.Environment{{Persistent: false}, {Persistent: true}, {Persistent: false}},
				ExpectedValue:   "true",
			}),
		)

		DescribeTable("Correctly configures the node selection presence label",
			func(c NodeSelectorEnabledLabelCase) {
				template.Spec.NodeSelector = c.TemplateNodeSelector
				instance.Spec.NodeSelector = c.InstanceNodeSelector
				output, _ := forge.InstanceLabels(map[string]string{}, &template, &instance)
				Expect(output).To(HaveKeyWithValue("crownlabs.polito.it/has-node-selector", c.ExpectedValue))
			},
			Entry("When the node selector of the environment and the instance are present and different", NodeSelectorEnabledLabelCase{
				TemplateNodeSelector: &map[string]string{"key1": "val1"},
				InstanceNodeSelector: map[string]string{"key2": "val2"},
				ExpectedValue:        "true",
			}),
			Entry("When the node selector of the environment and the instance are present and equal", NodeSelectorEnabledLabelCase{
				TemplateNodeSelector: &map[string]string{"key": "val"},
				InstanceNodeSelector: map[string]string{"key": "val"},
				ExpectedValue:        "true",
			}),
			Entry("When the node selector of the environment is empty and the node selector of the instance is present", NodeSelectorEnabledLabelCase{
				TemplateNodeSelector: &map[string]string{},
				InstanceNodeSelector: map[string]string{"key": "val"},
				ExpectedValue:        "true",
			}),
			Entry("When the node selector of the environment is present and the node selector of the instance is empty", NodeSelectorEnabledLabelCase{
				TemplateNodeSelector: &map[string]string{"key": "val"},
				InstanceNodeSelector: map[string]string{},
				ExpectedValue:        "true",
			}),
			Entry("When the node selector of the environment is present and the node selector of the instance is nil", NodeSelectorEnabledLabelCase{
				TemplateNodeSelector: &map[string]string{"key": "val"},
				InstanceNodeSelector: nil,
				ExpectedValue:        "true",
			}),
			Entry("When the node selector of the environment is nil and the node selector of the instance is present", NodeSelectorEnabledLabelCase{
				TemplateNodeSelector: nil,
				InstanceNodeSelector: map[string]string{"key": "val"},
				ExpectedValue:        "false",
			}),
			Entry("When the node selector of the environment is nil and the node selector of the instance is empty", NodeSelectorEnabledLabelCase{
				TemplateNodeSelector: &map[string]string{"key": "val"},
				InstanceNodeSelector: map[string]string{},
				ExpectedValue:        "true",
			}),
			Entry("When the node selector of the environment is empty and the node selector of the instance is nil", NodeSelectorEnabledLabelCase{
				TemplateNodeSelector: &map[string]string{},
				InstanceNodeSelector: nil,
				ExpectedValue:        "false",
			}),
			Entry("When the node selector of the environment and the node selector of the instance are empty", NodeSelectorEnabledLabelCase{
				TemplateNodeSelector: &map[string]string{},
				InstanceNodeSelector: map[string]string{},
				ExpectedValue:        "false",
			}),
			Entry("When the node selector of the environment and the node selector of the instance are nil", NodeSelectorEnabledLabelCase{
				TemplateNodeSelector: nil,
				InstanceNodeSelector: nil,
				ExpectedValue:        "false",
			}),
		)

		DescribeTable("Correctly configures the automation labels",
			func(c InstanceAutomationLabelCase) {
				output, _ := forge.InstanceLabels(c.Input, &template, &clv1alpha2.Instance{
					Spec: clv1alpha2.InstanceSpec{
						ContentUrls: map[string]clv1alpha2.InstanceContentUrls{
							environmentName: {
								Destination: "",
							},
						},
						StatusCheckURL: c.StatusCheckURL,
					},
				})
				if c.ExpectedValue != "" {
					Expect(output).To(HaveKeyWithValue(forge.InstanceTerminationSelectorLabel, c.ExpectedValue))
				} else {
					Expect(output).NotTo(HaveKey(forge.InstanceTerminationSelectorLabel))
				}
			},
			Entry("When the Instance customizationUrls is nil", InstanceAutomationLabelCase{
				Input:          map[string]string{},
				StatusCheckURL: "",
				ExpectedValue:  "",
			}),
			Entry("When the Instance customizationUrls statusCheck is not set", InstanceAutomationLabelCase{
				Input:          map[string]string{},
				StatusCheckURL: "",
				ExpectedValue:  "",
			}),
			Entry("When the Instance customizationUrls statusCheck is set", InstanceAutomationLabelCase{
				Input:          map[string]string{},
				StatusCheckURL: statusCheckURL,
				ExpectedValue:  "true",
			}),
			Entry("When the Instance termination label was already set", InstanceAutomationLabelCase{
				Input: map[string]string{
					forge.InstanceTerminationSelectorLabel: "false",
				},
				StatusCheckURL: statusCheckURL,
				ExpectedValue:  "false",
			}),
		)

		Context("Checking side effects", func() {
			var input, expectedInput map[string]string

			BeforeEach(func() {
				input = map[string]string{"crownlabs.polito.it/managed-by": "whatever"}
				expectedInput = map[string]string{"crownlabs.polito.it/managed-by": "whatever"}
			})

			JustBeforeEach(func() { forge.InstanceLabels(input, &template, nil) })
			It("The original labels map is not modified", func() { Expect(input).To(Equal(expectedInput)) })
		})
	})

	Describe("The forge.EnvironmentWithRecordedGuiMode function", func() {
		DescribeTable("Returns the environment with the graphical interface mode recorded on the instance",
			func(environmentType clv1alpha2.EnvironmentType, templateMode clv1alpha2.GuiMode, labels map[string]string, expectedMode clv1alpha2.GuiMode) {
				environment := clv1alpha2.Environment{Name: "env-1", EnvironmentType: environmentType, GuiMode: templateMode}
				instance := clv1alpha2.Instance{ObjectMeta: metav1.ObjectMeta{Labels: labels}}

				output := forge.EnvironmentWithRecordedGuiMode(&environment, &instance)

				Expect(output.GuiMode).To(Equal(expectedMode))
				// The template environment must never be modified.
				Expect(environment.GuiMode).To(Equal(templateMode))
			},
			Entry("When the instance records Native and the template now says Web",
				clv1alpha2.ClassVM, clv1alpha2.GuiModeWeb,
				map[string]string{"crownlabs.polito.it/gui-mode-env-1": "Native"}, clv1alpha2.GuiModeNative),
			Entry("When the instance records Web and the template now says Native",
				clv1alpha2.ClassCloudVM, clv1alpha2.GuiModeNative,
				map[string]string{"crownlabs.polito.it/gui-mode-env-1": "Web"}, clv1alpha2.GuiModeWeb),
			Entry("When the instance records None and the template now says Native",
				clv1alpha2.ClassLocalVM, clv1alpha2.GuiModeNative,
				map[string]string{"crownlabs.polito.it/gui-mode-env-1": "None"}, clv1alpha2.GuiMode("")),
			Entry("When the instance records no mode (created before the label existed)",
				clv1alpha2.ClassVM, clv1alpha2.GuiModeNative,
				nil, clv1alpha2.GuiModeNative),
			Entry("When the recorded mode is not valid",
				clv1alpha2.ClassVM, clv1alpha2.GuiModeWeb,
				map[string]string{"crownlabs.polito.it/gui-mode-env-1": "Something"}, clv1alpha2.GuiModeWeb),
			Entry("When the environment is a container",
				clv1alpha2.ClassContainer, clv1alpha2.GuiModeWeb,
				map[string]string{"crownlabs.polito.it/gui-mode-env-1": "Native"}, clv1alpha2.GuiModeWeb),
		)

		DescribeTable("Falls back to guiEnabled when the template sets no guiMode",
			func(environmentType clv1alpha2.EnvironmentType, guiEnabled bool, labels map[string]string, expectedMode clv1alpha2.GuiMode) {
				environment := clv1alpha2.Environment{Name: "env-1", EnvironmentType: environmentType, GuiEnabled: guiEnabled}
				instance := clv1alpha2.Instance{ObjectMeta: metav1.ObjectMeta{Labels: labels}}

				output := forge.EnvironmentWithRecordedGuiMode(&environment, &instance)

				Expect(output.GuiMode).To(Equal(expectedMode))
				// The template environment must never be modified.
				Expect(environment.GuiMode).To(Equal(clv1alpha2.GuiMode("")))
			},
			Entry("When a container enables the GUI", clv1alpha2.ClassContainer, true, nil, clv1alpha2.GuiModeWeb),
			Entry("When a container disables the GUI", clv1alpha2.ClassContainer, false, nil, clv1alpha2.GuiMode("")),
			Entry("When a VM enables the GUI and the instance records no mode", clv1alpha2.ClassVM, true, nil, clv1alpha2.GuiModeWeb),
			Entry("When a VM enables the GUI but the instance records None", clv1alpha2.ClassVM, true,
				map[string]string{"crownlabs.polito.it/gui-mode-env-1": "None"}, clv1alpha2.GuiMode("")),
		)
	})

	Describe("The forge.EffectiveGuiMode function", func() {
		DescribeTable("Returns guiMode when set, otherwise the mode implied by guiEnabled",
			func(guiMode clv1alpha2.GuiMode, guiEnabled bool, expectedMode clv1alpha2.GuiMode) {
				environment := clv1alpha2.Environment{GuiMode: guiMode, GuiEnabled: guiEnabled}
				Expect(forge.EffectiveGuiMode(&environment)).To(Equal(expectedMode))
			},
			Entry("When guiMode is Native and guiEnabled is true", clv1alpha2.GuiModeNative, true, clv1alpha2.GuiModeNative),
			Entry("When guiMode is Web and guiEnabled is false", clv1alpha2.GuiModeWeb, false, clv1alpha2.GuiModeWeb),
			Entry("When guiMode is unset and guiEnabled is true", clv1alpha2.GuiMode(""), true, clv1alpha2.GuiModeWeb),
			Entry("When guiMode is unset and guiEnabled is false", clv1alpha2.GuiMode(""), false, clv1alpha2.GuiMode("")),
		)
	})

	Describe("The forge.InstanceObjectLabels function", func() {
		type ObjectLabelsCase struct {
			Input          map[string]string
			ExpectedOutput map[string]string
		}

		var instance clv1alpha2.Instance

		BeforeEach(func() {
			instance = clv1alpha2.Instance{
				ObjectMeta: metav1.ObjectMeta{Name: instanceName, Namespace: instanceNamespace},
				Spec: clv1alpha2.InstanceSpec{
					Template: clv1alpha2.GenericRef{Name: templateName, Namespace: templateNamespace},
					Tenant:   clv1alpha2.GenericRef{Name: tenantName},
				},
			}
		})

		DescribeTable("Correctly populates the labels set",
			func(c ObjectLabelsCase) {
				Expect(forge.InstanceObjectLabels(c.Input, &instance)).To(Equal(c.ExpectedOutput))
			},
			Entry("When the input labels map is nil", ObjectLabelsCase{
				Input: nil,
				ExpectedOutput: map[string]string{
					"crownlabs.polito.it/managed-by": "instance",
					"crownlabs.polito.it/instance":   instanceName,
					"crownlabs.polito.it/template":   templateName,
					"crownlabs.polito.it/tenant":     tenantName,
				},
			}),
			Entry("When the input labels map already contains the expected values", ObjectLabelsCase{
				Input: map[string]string{
					"crownlabs.polito.it/managed-by":        "instance",
					"crownlabs.polito.it/instance":          instanceName,
					"crownlabs.polito.it/template":          templateName,
					"crownlabs.polito.it/tenant":            tenantName,
					"user/key":                              "user/value",
					"crownlabs.polito.it/has-node-selector": "false",
				},
				ExpectedOutput: map[string]string{
					"crownlabs.polito.it/managed-by":        "instance",
					"crownlabs.polito.it/instance":          instanceName,
					"crownlabs.polito.it/template":          templateName,
					"crownlabs.polito.it/tenant":            tenantName,
					"user/key":                              "user/value",
					"crownlabs.polito.it/has-node-selector": "false",
				},
			}),
			Entry("When the input labels map contains only part of the expected values", ObjectLabelsCase{
				Input: map[string]string{
					"crownlabs.polito.it/managed-by": "instance",
					"crownlabs.polito.it/template":   templateName,
					"user/key":                       "user/value",
				},
				ExpectedOutput: map[string]string{
					"crownlabs.polito.it/managed-by": "instance",
					"crownlabs.polito.it/instance":   instanceName,
					"crownlabs.polito.it/template":   templateName,
					"crownlabs.polito.it/tenant":     tenantName,
					"user/key":                       "user/value",
				},
			}),
		)

		Context("Checking side effects", func() {
			var input, expectedInput map[string]string

			BeforeEach(func() {
				input = map[string]string{"crownlabs.polito.it/managed-by": "whatever"}
				expectedInput = map[string]string{"crownlabs.polito.it/managed-by": "whatever"}
			})

			JustBeforeEach(func() { forge.InstanceObjectLabels(input, &instance) })
			It("The original labels map is not modified", func() { Expect(input).To(Equal(expectedInput)) })
		})
	})

	Describe("The forge.SandboxObjectLabels function", func() {

		type ObjectLabelsCase struct {
			Input          map[string]string
			ExpectedOutput map[string]string
		}

		DescribeTable("Correctly populates the labels set",
			func(c ObjectLabelsCase) {
				Expect(forge.SandboxObjectLabels(c.Input, tenantName)).To(Equal(c.ExpectedOutput))
			},
			Entry("When the input labels map is nil", ObjectLabelsCase{
				Input: nil,
				ExpectedOutput: map[string]string{
					"crownlabs.polito.it/managed-by": "tenant",
					"crownlabs.polito.it/type":       sandboxName,
					"crownlabs.polito.it/tenant":     tenantName,
				},
			}),
			Entry("When the input labels map already contains the expected values", ObjectLabelsCase{
				Input: map[string]string{
					"crownlabs.polito.it/managed-by": "tenant",
					"crownlabs.polito.it/type":       sandboxName,
					"crownlabs.polito.it/tenant":     tenantName,
					"user/key":                       "user/value",
				},
				ExpectedOutput: map[string]string{
					"crownlabs.polito.it/managed-by": "tenant",
					"crownlabs.polito.it/type":       sandboxName,
					"crownlabs.polito.it/tenant":     tenantName,
					"user/key":                       "user/value",
				},
			}),
			Entry("When the input labels map contains only part of the expected values", ObjectLabelsCase{
				Input: map[string]string{
					"crownlabs.polito.it/managed-by": "tenant",
					"crownlabs.polito.it/type":       sandboxName,
					"user/key":                       "user/value",
				},
				ExpectedOutput: map[string]string{
					"crownlabs.polito.it/managed-by": "tenant",
					"crownlabs.polito.it/type":       sandboxName,
					"crownlabs.polito.it/tenant":     tenantName,
					"user/key":                       "user/value",
				},
			}),
		)

		Context("Checking side effects", func() {
			var input, expectedInput map[string]string

			BeforeEach(func() {
				input = map[string]string{"crownlabs.polito.it/managed-by": "whatever"}
				expectedInput = map[string]string{"crownlabs.polito.it/managed-by": "whatever"}
			})

			JustBeforeEach(func() { forge.SandboxObjectLabels(input, sandboxName) })
			It("The original labels map is not modified", func() { Expect(input).To(Equal(expectedInput)) })
		})
	})

	Describe("The forge.InstanceSelectorLabels function", func() {
		var instance clv1alpha2.Instance

		BeforeEach(func() {
			instance = clv1alpha2.Instance{
				ObjectMeta: metav1.ObjectMeta{Name: instanceName, Namespace: instanceNamespace},
				Spec: clv1alpha2.InstanceSpec{
					Template: clv1alpha2.GenericRef{Name: templateName, Namespace: templateNamespace},
					Tenant:   clv1alpha2.GenericRef{Name: tenantName},
				},
			}
		})

		Context("The selector labels are generated", func() {
			It("Should have the correct values", func() {
				Expect(forge.InstanceSelectorLabels(&instance)).To(Equal(map[string]string{
					"crownlabs.polito.it/instance": instanceName,
					"crownlabs.polito.it/template": templateName,
					"crownlabs.polito.it/tenant":   tenantName,
				}))
			})

			It("Should be a subset of the object labels", func() {
				selectorLabels := forge.InstanceSelectorLabels(&instance)
				objectLabels := forge.InstanceObjectLabels(nil, &instance)
				for key, value := range selectorLabels {
					Expect(objectLabels).To(HaveKeyWithValue(key, value))
				}
			})
		})
	})

	Describe("The forge.InstanceAutomationLabelsOnTermination function", func() {
		type AutomationLabelsOnTerminationCase struct {
			Input                 map[string]string
			InputSubmissionNeeded bool
			ExpectedOutput        map[string]string
		}
		DescribeTable("Correctly populates the labels set",
			func(c AutomationLabelsOnTerminationCase) {
				Expect(forge.InstanceAutomationLabelsOnTermination(c.Input, environmentName, c.InputSubmissionNeeded)).To(Equal(c.ExpectedOutput))
			},
			Entry("When the input labels map is nil", AutomationLabelsOnTerminationCase{
				Input:                 nil,
				InputSubmissionNeeded: true,
				ExpectedOutput: map[string]string{
					forge.InstanceTerminationSelectorLabel: "false",
					forge.InstanceSubmissionSelectorLabel:  "true",
					forge.EnvironmentNameLabel:             environmentName,
				},
			}),
			Entry("When the submission is not needed", AutomationLabelsOnTerminationCase{
				Input:                 nil,
				InputSubmissionNeeded: false,
				ExpectedOutput: map[string]string{
					forge.InstanceTerminationSelectorLabel: "false",
					forge.InstanceSubmissionSelectorLabel:  "false",
					forge.EnvironmentNameLabel:             environmentName,
				},
			}),
			Entry("When the input labels map contains other values", AutomationLabelsOnTerminationCase{
				Input:                 map[string]string{"some-key": "some-value"},
				InputSubmissionNeeded: true,
				ExpectedOutput: map[string]string{
					"some-key":                             "some-value",
					forge.InstanceTerminationSelectorLabel: "false",
					forge.InstanceSubmissionSelectorLabel:  "true",
					forge.EnvironmentNameLabel:             environmentName,
				},
			}),
			Entry("When the input labels map is already compliant", AutomationLabelsOnTerminationCase{
				Input: map[string]string{
					forge.InstanceTerminationSelectorLabel: "false",
					forge.InstanceSubmissionSelectorLabel:  "true",
					forge.EnvironmentNameLabel:             environmentName,
				},
				InputSubmissionNeeded: true,
				ExpectedOutput: map[string]string{
					forge.InstanceTerminationSelectorLabel: "false",
					forge.InstanceSubmissionSelectorLabel:  "true",
					forge.EnvironmentNameLabel:             environmentName,
				},
			}),
		)
		Context("Checking side effects", func() {
			var input, expectedInput map[string]string
			BeforeEach(func() {
				input = map[string]string{"crownlabs.polito.it/managed-by": "whatever"}
				expectedInput = map[string]string{"crownlabs.polito.it/managed-by": "whatever"}
			})
			JustBeforeEach(func() { forge.InstanceAutomationLabelsOnTermination(input, environmentName, true) })
			It("The original labels map is not modified", func() { Expect(input).To(Equal(expectedInput)) })
		})
	})

	Describe("The forge.InstanceAutomationLabelsOnSubmission function", func() {
		type AutomationLabelsOnSubmissionCase struct {
			Input                  map[string]string
			InputSubmissionSuccess bool
			ExpectedOutput         map[string]string
		}

		DescribeTable("Correctly populates the labels set",
			func(c AutomationLabelsOnSubmissionCase) {
				Expect(forge.InstanceAutomationLabelsOnSubmission(c.Input, environmentName, c.InputSubmissionSuccess)).To(Equal(c.ExpectedOutput))
			},
			Entry("When the input labels map contains other values", AutomationLabelsOnSubmissionCase{
				Input:                  map[string]string{"some-key": "some-value"},
				InputSubmissionSuccess: true,
				ExpectedOutput: map[string]string{
					"some-key":                             "some-value",
					forge.InstanceSubmissionSelectorLabel:  "false",
					forge.InstanceSubmissionCompletedLabel: "true",
					forge.EnvironmentNameLabel:             environmentName,
				},
			}),
			Entry("When the input labels map is nil", AutomationLabelsOnSubmissionCase{
				Input:                  nil,
				InputSubmissionSuccess: true,
				ExpectedOutput: map[string]string{
					forge.InstanceSubmissionSelectorLabel:  "false",
					forge.InstanceSubmissionCompletedLabel: "true",
					forge.EnvironmentNameLabel:             environmentName,
				},
			}),
			Entry("When the input labels map is already compliant", AutomationLabelsOnSubmissionCase{
				Input: map[string]string{
					forge.InstanceSubmissionSelectorLabel:  "false",
					forge.InstanceSubmissionCompletedLabel: "true",
					forge.EnvironmentNameLabel:             environmentName,
				},
				InputSubmissionSuccess: true,
				ExpectedOutput: map[string]string{
					forge.InstanceSubmissionSelectorLabel:  "false",
					forge.InstanceSubmissionCompletedLabel: "true",
					forge.EnvironmentNameLabel:             environmentName,
				},
			}),
			Entry("When the submission is not successful", AutomationLabelsOnSubmissionCase{
				Input:                  nil,
				InputSubmissionSuccess: false,
				ExpectedOutput: map[string]string{
					forge.InstanceSubmissionSelectorLabel:  "false",
					forge.InstanceSubmissionCompletedLabel: "false",
					forge.EnvironmentNameLabel:             environmentName,
				},
			}),
		)

		Context("Checking side effects", func() {
			var input, expectedInput map[string]string

			BeforeEach(func() {
				input = map[string]string{"crownlabs.polito.it/managed-by": "whatever"}
				expectedInput = map[string]string{"crownlabs.polito.it/managed-by": "whatever"}
			})

			JustBeforeEach(func() { forge.InstanceAutomationLabelsOnSubmission(input, environmentName, false) })
			It("The original labels map is not modified", func() { Expect(input).To(Equal(expectedInput)) })
		})
	})

	Describe("The forge.InstanceComponentLabels function", func() {
		var instance clv1alpha2.Instance

		BeforeEach(func() {
			instance = clv1alpha2.Instance{
				ObjectMeta: metav1.ObjectMeta{Name: instanceName, Namespace: instanceNamespace},
				Spec: clv1alpha2.InstanceSpec{
					Template: clv1alpha2.GenericRef{Name: templateName, Namespace: templateNamespace},
					Tenant:   clv1alpha2.GenericRef{Name: tenantName},
				},
			}
		})

		Context("The component labels are generated", func() {
			It("Should be a superset of the object labels", func() {
				componentLabels := forge.InstanceComponentLabels(&instance, componentName)
				objectLabels := forge.InstanceObjectLabels(nil, &instance)
				for key, value := range objectLabels {
					Expect(componentLabels).To(HaveKeyWithValue(key, value))
				}
			})

			It("Should contain the component label", func() {
				Expect(forge.InstanceComponentLabels(&instance, componentName)).To(HaveKeyWithValue("crownlabs.polito.it/component", componentName))
			})
		})
	})

	Describe("The forge.MonitorableServiceLabels function", func() {
		const (
			externalLabel = "external-annotation"
			externalValue = "external-value"
		)
		expectedResult := map[string]string{
			"crownlabs.polito.it/metrics-enabled": "true",
		}
		It("Should set the correct values", func() {
			Expect(forge.MonitorableServiceLabels(nil)).To(Equal(expectedResult))
		})
		It("Should override incorrect values", func() {
			Expect(forge.MonitorableServiceLabels(map[string]string{
				"crownlabs.polito.it/metrics-enabled": "NOP",
			})).To(Equal(expectedResult))
		})
		It("Should not alter original values", func() {
			Expect(forge.MonitorableServiceLabels(map[string]string{
				externalLabel: externalValue,
			})).To(Equal(map[string]string{
				"crownlabs.polito.it/metrics-enabled": "true",
				externalLabel:                         externalValue,
			}))
		})

		Context("Checking side effects", func() {
			var input, expectedInput map[string]string
			BeforeEach(func() {
				input = map[string]string{externalLabel: externalValue}
				expectedInput = map[string]string{externalLabel: externalValue}
			})

			JustBeforeEach(func() { forge.MonitorableServiceLabels(input) })
			It("The original annotations map is not modified", func() { Expect(input).To(Equal(expectedInput)) })
		})
	})

	Describe("The forge.SharedVolumeLabels function", func() {
		var (
			input    map[string]string
			output   map[string]string
			updated  bool
			expected = map[string]string{
				"key":                            "value",
				"crownlabs.polito.it/managed-by": "sharedvolume",
			}
		)

		JustBeforeEach(func() {
			output, updated = forge.SharedVolumeLabels(input)
		})

		When("the managed-by label has not been added yet", func() {
			BeforeEach(func() {
				input = map[string]string{
					"key": "value",
				}
			})

			It("Should have the same labels", func() {
				Expect(output).To(Equal(expected))
				Expect(updated).To(BeTrue())
			})
		})

		When("the managed-by label has been added yet", func() {
			BeforeEach(func() {
				input = map[string]string{
					"key":                            "value",
					"crownlabs.polito.it/managed-by": "sharedvolume",
				}
			})

			It("Should have the same labels", func() {
				Expect(output).To(Equal(expected))
				Expect(updated).To(BeFalse())
			})
		})
	})

	Describe("The forge.SharedVolumeObjectLabels function", func() {
		var (
			input    map[string]string
			output   map[string]string
			expected = map[string]string{
				"key":                             "value",
				"crownlabs.polito.it/managed-by":  "sharedvolume",
				"crownlabs.polito.it/volume-type": "sharedvolume",
			}
		)

		BeforeEach(func() {
			input = map[string]string{
				"key": "value",
			}
		})
		JustBeforeEach(func() {
			output = forge.SharedVolumeObjectLabels(input)
		})

		It("Should have the same labels", func() {
			Expect(output).To(Equal(expected))
		})
	})

	Describe("UpdateWorkspaceResourceCommonLabels", func() {
		It("Should add target label and managed-by label to existing labels", func() {
			inputLabels := map[string]string{
				"existing-label": "existing-value",
			}

			targetLabel := ctrlcommon.NewLabel("test-key", "test-value")

			resultLabels := forge.UpdateWorkspaceResourceCommonLabels(inputLabels, targetLabel)

			Expect(resultLabels).To(HaveLen(3))
			Expect(resultLabels).To(HaveKeyWithValue("existing-label", "existing-value"))
			Expect(resultLabels).To(HaveKeyWithValue("test-key", "test-value"))
			Expect(resultLabels).To(HaveKeyWithValue("crownlabs.polito.it/managed-by", "workspace"))
		})

		It("Should initialize labels map when nil", func() {
			var inputLabels map[string]string

			targetLabel := ctrlcommon.NewLabel("test-key", "test-value")

			resultLabels := forge.UpdateWorkspaceResourceCommonLabels(inputLabels, targetLabel)

			Expect(resultLabels).To(HaveLen(2))
			Expect(resultLabels).To(HaveKeyWithValue("test-key", "test-value"))
			Expect(resultLabels).To(HaveKeyWithValue("crownlabs.polito.it/managed-by", "workspace"))
		})
	})
})
