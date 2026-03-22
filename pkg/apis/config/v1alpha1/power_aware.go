/*
Copyright 2022 The Katalyst Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:object:root=true
// +kubebuilder:resource:path=powerawareconfigurations,shortName=pac
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=.metadata.creationTimestamp
// +kubebuilder:printcolumn:name="SELECTOR",type=string,JSONPath=.spec.nodeLabelSelector
// +kubebuilder:printcolumn:name="PRIORITY",type=string,JSONPath=.spec.priority
// +kubebuilder:printcolumn:name="NODES",type=string,JSONPath=".spec.ephemeralSelector.nodeNames"
// +kubebuilder:printcolumn:name="DURATION",type=string,JSONPath=".spec.ephemeralSelector.lastDuration"
// +kubebuilder:printcolumn:name="VALID",type=string,JSONPath=".status.conditions[?(@.type==\"Valid\")].status"
// +kubebuilder:printcolumn:name="REASON",type=string,JSONPath=".status.conditions[?(@.type==\"Valid\")].reason"
// +kubebuilder:printcolumn:name="MESSAGE",type=string,JSONPath=".status.conditions[?(@.type==\"Valid\")].message"

// PowerAwareConfiguration is the Schema for the power aware plugin configuration API
type PowerAwareConfiguration struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   PowerAwareConfigurationSpec `json:"spec,omitempty"`
	Status GenericConfigStatus         `json:"status,omitempty"`
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:object:root=true

// PowerAwareConfigurationList contains a list of PowerAwareConfiguration
type PowerAwareConfigurationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []PowerAwareConfiguration `json:"items"`
}

// PowerAwareConfigurationSpec defines the desired state of PowerAwareConfiguration
type PowerAwareConfigurationSpec struct {
	GenericConfigSpec `json:",inline"`

	// Config is custom field for power aware configuration
	Config PowerAwareConfig `json:"config"`
}

type PowerAwareConfig struct {
	// DryRun is a flag to enable dry run mode, if true, power aware plugin will run in dry run mode
	// and won't perform actual power capping or eviction actions.
	// +optional
	DryRun *bool `json:"dryRun,omitempty"`

	// DisablePowerCapping is a flag to disable power capping, if true, power capping will be disabled.
	// +optional
	DisablePowerCapping *bool `json:"disablePowerCapping,omitempty"`

	// DisablePowerPressureEvict is a flag to disable power pressure eviction, if true, power pressure eviction will be disabled.
	// +optional
	DisablePowerPressureEvict *bool `json:"disablePowerPressureEvict,omitempty"`
}
