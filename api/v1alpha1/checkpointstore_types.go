/*
Copyright 2026 The Feyns Authors.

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

// StoreType is the kind of backend that a CheckpointStore
// +kubebuilder:validation:Enum=S3
type StoreType string

const (
	StoreTypeS3 StoreType = "S3"
)

// S3Encryption configures server-side encryption for archives in the bucket.
type S3Encryption struct {
	// kmsKeyID is the KMS key to encrypt archives with. If empty, the bucket's default encryption is used.
	// +optional
	KMSKeyID string `json:"kmsKeyID,omitempty"`
}

type S3Store struct {
	// URI is the bucket URI used to access.
	// +required
	// +kubebuilder:validation:MinLength=3
	// +kubebuilder:validation:MaxLength=1024
	// +kubebuilder:validation:XValidation:rule="isURL(self)",message="uri must be a URL"
	// +kubebuilder:validation:XValidation:rule="isURL(self) && url(self).getScheme() == 's3'",message="uri must start with s3://"
	URI string `json:"uri"`

	// region of the bucket. S3-compatible stores such as MinIO accept any value.
	// +required
	// +kubebuilder:validation:MinLength=1
	Region string `json:"region"`

	// endpoint is the URL of an S3-compatible store such as MinIO or R2. Leave empty for AWS.
	// +optional
	// +kubebuilder:validation:Pattern=`^https?://`
	Endpoint string `json:"endpoint,omitempty"`

	// forcePathStyle addresses the bucket as endpoint/bucket instead of bucket.endpoint. MinIO usually needs it.
	// +optional
	// +kubebuilder:default=false
	ForcePathStyle *bool `json:"forcePathStyle,omitempty"`

	// encryption configures server-side encryption. Archives are always sent over TLS.
	// +optional
	Encryption *S3Encryption `json:"encryption,omitempty"`
}

// +kubebuilder:validation:XValidation:rule="self.type != 'S3' || has(self.s3)",message="s3 must be set when type is S3"
// CheckpointStoreSpec defines the desired state of CheckpointStore
type CheckpointStoreSpec struct {
	// type is the kind of store. Only S3 is supported today.
	// +required
	Type StoreType `json:"type"`

	// s3 configures the bucket. Required when type is S3.
	// +optional
	S3 *S3Store `json:"s3,omitempty"`
}

// CheckpointStoreStatus defines the observed state of CheckpointStore.
type CheckpointStoreStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the CheckpointStore resource.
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

	// observedGeneration is the metadata.generation the controller last acted on.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster

// CheckpointStore is the Schema for the checkpointstores API
type CheckpointStore struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of CheckpointStore
	// +required
	Spec CheckpointStoreSpec `json:"spec"`

	// status defines the observed state of CheckpointStore
	// +optional
	Status CheckpointStoreStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// CheckpointStoreList contains a list of CheckpointStore
type CheckpointStoreList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []CheckpointStore `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &CheckpointStore{}, &CheckpointStoreList{})
		return nil
	})
}
