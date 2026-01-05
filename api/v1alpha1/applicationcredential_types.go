package v1alpha1

import (
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// AccessRule encodes Keystone access rules (Train+).
type AccessRule struct {
    Method  string `json:"method"`
    Path    string `json:"path"`
    Service string `json:"service"`
}

// SecretTarget defines where to store/read secrets.
type SecretTarget struct {
    Name string `json:"name"`
    // default: "applicationCredentialSecret"
    Key string `json:"key,omitempty"`
}

type ManagementPolicy string

const (
    ManagementPolicyManaged   ManagementPolicy = "Managed"
    ManagementPolicyUnmanaged ManagementPolicy = "Unmanaged"
)

type OnDeletePolicy string

const (
    OnDeleteDelete OnDeletePolicy = "Delete"
    OnDeleteDetach OnDeletePolicy = "Detach"
)

// Spec of OpenStackApplicationCredential
type OpenStackApplicationCredentialSpec struct {
    Name        string       `json:"name"`
    Description *string      `json:"description,omitempty"`
    // RFC3339, e.g., 2026-12-31T23:59:59Z
    ExpiresAt    *string       `json:"expiresAt,omitempty"`
    Roles        []string      `json:"roles,omitempty"`
    Unrestricted *bool         `json:"unrestricted,omitempty"`
    AccessRules  []AccessRule  `json:"accessRules,omitempty"`
    // If omitted, defaults to Secret <metadata.name>/applicationCredentialSecret.
    SecretTarget *SecretTarget `json:"secretTarget,omitempty"`
    // Supply your own secret to Keystone at creation time.
    ProvidedSecretRef *SecretTarget `json:"providedSecretRef,omitempty"`
    ManagementPolicy  ManagementPolicy `json:"managementPolicy,omitempty"`
    OnDelete          OnDeletePolicy   `json:"onDelete,omitempty"`
}

// Status of OpenStackApplicationCredential
type OpenStackApplicationCredentialStatus struct {
    ID           string             `json:"id,omitempty"`
    ProjectID    string             `json:"projectID,omitempty"`
    Roles        []string           `json:"roles,omitempty"`
    Unrestricted bool               `json:"unrestricted,omitempty"`
    ExpiresAt    *string            `json:"expiresAt,omitempty"`
    SecretStored bool               `json:"secretStored,omitempty"`
    Conditions   []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
type OpenStackApplicationCredential struct {
    metav1.TypeMeta   `json:",inline"`
    metav1.ObjectMeta `json:"metadata,omitempty"`
    Spec              OpenStackApplicationCredentialSpec   `json:"spec,omitempty"`
    Status            OpenStackApplicationCredentialStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type OpenStackApplicationCredentialList struct {
    metav1.TypeMeta `json:",inline"`
    metav1.ListMeta `json:"metadata,omitempty"`
    Items           []OpenStackApplicationCredential `json:"items"`
}
