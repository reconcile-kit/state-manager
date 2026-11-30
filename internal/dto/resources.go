package dto

import (
	"encoding/json"
	"time"

	apiresource "github.com/reconcile-kit/api/resource"
)

type ResourceID struct {
	ResourceGroup string `json:"resource_group"`
	Kind          string `json:"kind"`
	Namespace     string `json:"namespace"`
	Name          string `json:"name"`
}

type ResourceFields struct {
	ResourceID  `json:",inline"`
	ShardID     string            `json:"shard_id" validate:"required"`
	Finalizers  []string          `json:"finalizers"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
}

type Resource struct {
	ResourceFields `json:",inline"`

	// ID stays the same across updates. Recreating the resource under the same name assigns a new ID.
	//
	//	A (object_id=41, version=2) -> deleted -> B (object_id=42, version=1)
	ID int `json:"object_id" readonly:"true"`

	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
	DeletionTimestamp *time.Time      `json:"deletion_timestamp"`
	Version           int             `json:"version"`
	CurrentVersion    int             `json:"current_version"`
	Spec              json.RawMessage `json:"spec"`
	Status            json.RawMessage `json:"status"`
}

type ResourceCreateOpts struct {
	ResourceFields `json:",inline"`
	Spec           json.RawMessage `json:"spec"`
}

type ResourceUpdateOpts struct {
	ResourceFields `json:",inline"`
	Spec           json.RawMessage `json:"spec"`
	Version        *int            `json:"version,omitempty"`
}

type ResourceUpdateStatusOpts struct {
	ResourceFields `json:",inline"`
	Status         json.RawMessage `json:"status"`
	Version        int             `json:"version"`
	CurrentVersion int             `json:"current_version"`
}

type ListResourcesOpts struct {
	ResourceID
	ShardID        string `json:"shard_id"`
	Pending        bool   `json:"pending"`
	LabelSelectors []apiresource.LabelSelector

	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}
