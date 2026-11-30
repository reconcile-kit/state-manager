package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/reconcile-kit/state-manager/internal/dto"
	"github.com/reconcile-kit/state-manager/internal/services/states"
)

func TestResourceResponseObjectID(t *testing.T) {
	t.Parallel()

	for _, suffix := range []string{"", "/status"} {
		t.Run(suffix, func(t *testing.T) {
			t.Parallel()

			repo := &objectIDRepository{}
			service := states.NewStateService(repo, objectIDEvents{}, nil)
			router := NewRouter(service, nil)
			path := "/api/v1/groups/group1/namespaces/ns1/kinds/type1/resources/resource1" + suffix
			body := strings.NewReader(`{"object_id":999,"shard_id":"shard1","version":1,"current_version":1,"spec":{},"status":{}}`)
			request := httptest.NewRequest(http.MethodPut, path, body)
			response := httptest.NewRecorder()

			router.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
			}

			var payload struct {
				ObjectID int `json:"object_id"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			if payload.ObjectID != 41 {
				t.Fatalf("object ID = %d, want persisted ID 41", payload.ObjectID)
			}
		})
	}
}

type objectIDRepository struct {
	states.ResourceRepository
}

func (*objectIDRepository) TxWrap(_ context.Context, fn func(pgx.Tx) (*dto.Resource, error)) (*dto.Resource, error) {
	return fn(nil)
}

func (*objectIDRepository) Lock(context.Context, pgx.Tx, *dto.ResourceID) error {
	return nil
}

func (*objectIDRepository) GetByResourceID(_ context.Context, _ pgx.Tx, id *dto.ResourceID) (*dto.Resource, error) {
	return &dto.Resource{
		ResourceFields: dto.ResourceFields{
			ResourceID: *id,
			ShardID:    "shard1",
		},
		ID:      41,
		Version: 1,
	}, nil
}

func (*objectIDRepository) Update(_ context.Context, _ pgx.Tx, opts *dto.ResourceUpdateOpts) (*dto.Resource, error) {
	return &dto.Resource{
		ResourceFields: opts.ResourceFields,
		ID:             41,
		Version:        2,
		Spec:           opts.Spec,
	}, nil
}

func (*objectIDRepository) UpdateStatus(_ context.Context, _ pgx.Tx, opts *dto.ResourceUpdateStatusOpts) (*dto.Resource, error) {
	return &dto.Resource{
		ResourceFields: opts.ResourceFields,
		ID:             41,
		Version:        opts.Version,
		CurrentVersion: opts.CurrentVersion,
		Status:         opts.Status,
	}, nil
}

func (*objectIDRepository) UpdateLabels(context.Context, pgx.Tx, int, map[string]string, map[string]string, []string) error {
	return nil
}

type objectIDEvents struct{}

func (objectIDEvents) Add(context.Context, string, string, dto.ResourceID) error {
	return nil
}
