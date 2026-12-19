package permissions

import (
	"context"
	"errors"
	"testing"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/domain/dto/input"
)

type fakeRepo struct {
	permissions []dtos.PermissionDto
	err         error
}

func (f *fakeRepo) ListPermissions(context.Context) ([]dtos.PermissionDto, error) {
	return f.permissions, f.err
}

func TestListPermissions(t *testing.T) {
	repo := &fakeRepo{permissions: []dtos.PermissionDto{{ID: "p1", Name: "roles:read"}, {ID: "p2", Name: "users:read"}}}
	got, err := NewService(repo).ListPermissions(context.Background(), input.ListPermissionsRequest{})
	if err != nil || len(got) != 2 || got[0].Name != "roles:read" {
		t.Fatalf("ListPermissions = %+v, %v", got, err)
	}
}

func TestListPermissionsNeverReturnsNil(t *testing.T) {
	got, err := NewService(&fakeRepo{}).ListPermissions(context.Background(), input.ListPermissionsRequest{})
	if err != nil || got == nil {
		t.Fatalf("ListPermissions = %#v, %v; want an empty list", got, err)
	}
}

func TestListPermissionsPassesErrors(t *testing.T) {
	boom := errors.New("db down")
	if _, err := NewService(&fakeRepo{err: boom}).ListPermissions(context.Background(), input.ListPermissionsRequest{}); !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
}
