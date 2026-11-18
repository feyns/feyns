/*
Copyright 2026.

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
	"k8s.io/apimachinery/pkg/runtime"
)

// +kubebuilder:validation:Enum={Cordon,Manual}
// An event that starts a migration
type TriggerType string

const (
	// Migrated pods when their node is cordoned
	TriggerTypeCordon TriggerType = "Cordon"
	// Migrates pods when a user creates a migration
	TriggerTypeManual TriggerType = "Manual"
)

// Any event that makes the MigrationPolicy migrate matching pods
type Trigger struct {
	// +required
	// An event which starts the migration
	Type TriggerType `json:"type"`
}

// TargetSelection holds the rules a node must possess to receive a migrated pod
type TargetSelection struct {
	// +optional
	// +kubebuilder:default=true
	// Requires the target node to have the same architecture as the source node
	SameArch *bool `json:"sameArch,omitempty"`

	// +optional
	// +kubebuilder:default=true
	// Requires the target node to run the same kernel family as the source node
	RequireKernelFamily *bool `json:"requireKernelFamily,omitempty"`
}

// StoreReference names the CheckpointStore that holds checkpointed archives
type StoreReference struct {
	// +required
	// +kubebuilder:validation:MinLength=1
	// Name of the cluster-scoped CheckpointStore
	Name string `json:"name"`
}

// MigrationPolicySpec defines the desired state of MigrationPolicy
type MigrationPolicySpec struct {
	// +required
	// +kubebuilder:validation:XValidation:rule="(has(self.matchLabels) && size(self.matchLabels) > 0) || (has(self.matchExpressions) && size(self.matchExpressions) > 0)",message="selector must match at least one label; an empty selector would select every pod"
	// Used to pick the pods that the current MigrationPolicy may migrate.
	Selector *metav1.LabelSelector `json:"selector"`
	// +required
	// +kubebuilder:validation:MinItems=1
	// Lists the events that start a migration for matching pods
	Triggers []Trigger `json:"triggers"`
	// +optional
	// +kubebuilder:default={}
	// Sets the rules a node must pass to receive a migrated pod
	TargetSelection *TargetSelection `json:"targetSelection,omitempty"`

	// +required
	// Names the CheckpointStore where checkpoint archives are written
	StoreRef StoreReference `json:"storeRef"`

	// +optional
	// +kubebuilder:default=30
	// +kubebuilder:validation:Minimum=1
	// Longest duration that a pod may stay frozen. If a migration takes longer, it is aborted and the pod is evicted
	MaxPauseSeconds *int32 `json:"maxPauseSeconds,omitempty"`
}

// MigrationPolicyStatus defines the observed state of MigrationPolicy.
type MigrationPolicyStatus struct {

	// conditions represent the current state of the MigrationPolicy resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Available": the resource is fully functional
	// - "Progressing": the resource is being created or updated
	// - "Degraded": the resource failed to reach or maintain its desired state
	//
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=mp
// MigrationPolicy is the Schema for the migrationpolicies API
type MigrationPolicy struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of MigrationPolicy
	// +required
	Spec MigrationPolicySpec `json:"spec"`

	// status defines the observed state of MigrationPolicy
	// +optional
	Status MigrationPolicyStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// MigrationPolicyList contains a list of MigrationPolicy
type MigrationPolicyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []MigrationPolicy `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &MigrationPolicy{}, &MigrationPolicyList{})
		return nil
	})
}
