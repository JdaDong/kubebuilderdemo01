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

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// AppServiceSpec defines the desired state of AppService
type AppServiceSpec struct {
	// Container image for the application.
	// +required
	Image string `json:"image"`

	// Number of replicas.
	// +optional
	// +default=1
	Replicas *int32 `json:"replicas,omitempty"`

	// Port to expose on the container.
	// +optional
	// +default=8080
	Port *int32 `json:"port,omitempty"`
}

// AppServiceStatus defines the observed state of AppService.
type AppServiceStatus struct {
	// ObservedReplicas is the actual number of running pods.
	// +optional
	ObservedReplicas int32 `json:"observedReplicas,omitempty"`

	// conditions represent the current state of the AppService resource.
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
// +kubebuilder:finalizer:Name=appservices.demo.my.domain
// +kubebuilder:description: AppService is a custom resource for managing applications

// AppService is the Schema for the appservices API
type AppService struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of AppService
	// +required
	Spec AppServiceSpec `json:"spec"`

	// status defines the observed state of AppService
	// +optional
	Status AppServiceStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// AppServiceList contains a list of AppService
type AppServiceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []AppService `json:"items"`
}

func init() {
	SchemeBuilder.Register(&AppService{}, &AppServiceList{})
}
