package roles

import (
	"context"
	"errors"
	"sort"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/domain/dto/input"
)

const (
	adminRoleID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	devRoleID   = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	otherRoleID = "99999999-9999-4999-8999-999999999999"

	usersRead  = "11111111-1111-4111-8111-111111111111"
	rolesRead  = "22222222-2222-4222-8222-222222222222"
	rolesWrite = "33333333-3333-4333-8333-333333333333"
)

var catalog = map[string]dtos.PermissionDto{
	usersRead:  {ID: usersRead, Name: "users:read"},
	rolesRead:  {ID: rolesRead, Name: "roles:read"},
	rolesWrite: {ID: rolesWrite, Name: "roles:update"},
}

// In-memory roles; user ids per role stand in for user_roles.
type fakeRepo struct {
	roles   map[string]*dtos.RoleDto
	members map[string][]string
	nextID  int
}

func (f *fakeRepo) clone(r *dtos.RoleDto) *dtos.RoleDto {
	c := *r
	c.Permissions = append([]dtos.PermissionDto{}, r.Permissions...)
	c.UserCount = len(f.members[r.ID])
	return &c
}

func (f *fakeRepo) ListRoles(context.Context) ([]dtos.RoleDto, error) {
	out := []dtos.RoleDto{}
	for _, r := range f.roles {
		out = append(out, *f.clone(r))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (f *fakeRepo) GetRole(_ context.Context, id string) (*dtos.RoleDto, error) {
	r, ok := f.roles[id]
	if !ok {
		return nil, pgx.ErrNoRows
	}
	return f.clone(r), nil
}

func (f *fakeRepo) taken(name, except string) bool {
	for id, r := range f.roles {
		if id != except && strings.EqualFold(r.Name, name) {
			return true
		}
	}
	return false
}

func perms(ids []string) []dtos.PermissionDto {
	out := []dtos.PermissionDto{}
	for _, id := range ids {
		out = append(out, catalog[id])
	}
	return out
}

func (f *fakeRepo) CreateRole(_ context.Context, name, description string, permissionIDs []string) (*dtos.RoleDto, error) {
	if f.taken(name, "") {
		return nil, &pgconn.PgError{Code: "23505", ConstraintName: "roles_name_key"}
	}
	f.nextID++
	id := "new-role"
	f.roles[id] = &dtos.RoleDto{ID: id, Name: name, Description: description, Permissions: perms(permissionIDs)}
	return f.clone(f.roles[id]), nil
}

func (f *fakeRepo) UpdateRole(_ context.Context, id, name, description string) (*dtos.RoleDto, error) {
	r, ok := f.roles[id]
	if !ok {
		return nil, pgx.ErrNoRows
	}
	if f.taken(name, id) {
		return nil, &pgconn.PgError{Code: "23505", ConstraintName: "roles_name_key"}
	}
	r.Name, r.Description = name, description
	return f.clone(r), nil
}

func (f *fakeRepo) SetRolePermissions(_ context.Context, id string, permissionIDs []string) (*dtos.RoleDto, error) {
	r, ok := f.roles[id]
	if !ok {
		return nil, pgx.ErrNoRows
	}
	r.Permissions = perms(permissionIDs)
	return f.clone(r), nil
}

func (f *fakeRepo) DeleteRole(_ context.Context, id string) ([]string, error) {
	if _, ok := f.roles[id]; !ok {
		return nil, pgx.ErrNoRows
	}
	delete(f.roles, id)
	affected := f.members[id]
	delete(f.members, id)
	return affected, nil
}

func (f *fakeRepo) FindPermissionIDs(_ context.Context, ids []string) ([]string, error) {
	out := []string{}
	for _, id := range ids {
		if _, ok := catalog[id]; ok {
			out = append(out, id)
		}
	}
	return out, nil
}

type fakeCache struct {
	roles []string
	users []string
}

func (c *fakeCache) DeleteRole(_ context.Context, id string) error {
	c.roles = append(c.roles, id)
	return nil
}

func (c *fakeCache) DeleteUserAccess(_ context.Context, userID string) error {
	c.users = append(c.users, userID)
	return nil
}

type fixture struct {
	svc   *Service
	repo  *fakeRepo
	cache *fakeCache
}

func newFixture() fixture {
	repo := &fakeRepo{
		roles: map[string]*dtos.RoleDto{
			adminRoleID: {ID: adminRoleID, Name: "Admin", Description: "Full access", Permissions: perms([]string{rolesRead, rolesWrite, usersRead})},
			devRoleID:   {ID: devRoleID, Name: "Dev", Description: "Developer", Permissions: perms([]string{usersRead})},
		},
		members: map[string][]string{adminRoleID: {"u-admin"}, devRoleID: {"u-dev", "u-dev2"}},
	}
	cache := &fakeCache{}
	return fixture{svc: NewService(repo, cache).(*Service), repo: repo, cache: cache}
}

var ctx = context.Background()

func strPtr(s string) *string { return &s }

// Reading

func TestListRolesMarksTheSystemRole(t *testing.T) {
	f := newFixture()
	roles, err := f.svc.ListRoles(ctx, input.ListRolesRequest{})
	if err != nil || len(roles) != 2 {
		t.Fatalf("roles = %+v, %v", roles, err)
	}
	if roles[0].Name != "Admin" || !roles[0].System || roles[1].System {
		t.Fatalf("system flags = %+v", roles)
	}
	if roles[1].UserCount != 2 {
		t.Fatalf("Dev user count = %d, want 2", roles[1].UserCount)
	}
}

func TestGetRole(t *testing.T) {
	f := newFixture()
	if r, err := f.svc.GetRole(ctx, input.GetRoleRequest{ID: devRoleID}); err != nil || r.Name != "Dev" {
		t.Fatalf("role = %+v, %v", r, err)
	}
	for _, id := range []string{otherRoleID, "not-a-uuid"} {
		if _, err := f.svc.GetRole(ctx, input.GetRoleRequest{ID: id}); !errors.Is(err, ErrRoleNotFound) {
			t.Errorf("GetRole(%q): err = %v, want ErrRoleNotFound", id, err)
		}
	}
}

// Creating

func TestCreateRole(t *testing.T) {
	f := newFixture()
	r, err := f.svc.CreateRole(ctx, input.CreateRoleRequest{Name: "  Reviewer ", Description: " Reviews code ", PermissionIDs: []string{usersRead, usersRead}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Name != "Reviewer" || r.Description != "Reviews code" || len(r.Permissions) != 1 || r.Permissions[0].Name != "users:read" || r.System {
		t.Fatalf("created = %+v", r)
	}
}

func TestCreateRoleValidates(t *testing.T) {
	f := newFixture()
	cases := []struct {
		name string
		req  input.CreateRoleRequest
		want error
	}{
		{"blank name", input.CreateRoleRequest{Name: "  "}, ErrInvalidInput},
		{"long name", input.CreateRoleRequest{Name: strings.Repeat("r", 51)}, ErrInvalidInput},
		{"long description", input.CreateRoleRequest{Name: "Ok", Description: strings.Repeat("d", 201)}, ErrInvalidInput},
		{"unknown permission", input.CreateRoleRequest{Name: "Ok", PermissionIDs: []string{otherRoleID}}, ErrUnknownPermission},
		{"bad permission id", input.CreateRoleRequest{Name: "Ok", PermissionIDs: []string{"x"}}, ErrUnknownPermission},
		{"taken, any case", input.CreateRoleRequest{Name: "dev"}, ErrRoleNameTaken},
	}
	for _, c := range cases {
		if _, err := f.svc.CreateRole(ctx, c.req); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
	if !errors.Is(ErrUnknownPermission, ErrInvalidInput) {
		t.Error("an unknown permission is a kind of invalid input (400)")
	}
}

// Editing

func TestUpdateRoleChangesOnlyGivenFields(t *testing.T) {
	f := newFixture()
	r, err := f.svc.UpdateRole(ctx, input.UpdateRoleRequest{ID: devRoleID, Description: strPtr("Writes code")})
	if err != nil || r.Name != "Dev" || r.Description != "Writes code" {
		t.Fatalf("updated = %+v, %v", r, err)
	}
	r, err = f.svc.UpdateRole(ctx, input.UpdateRoleRequest{ID: devRoleID, Name: strPtr("Developer")})
	if err != nil || r.Name != "Developer" || r.Description != "Writes code" {
		t.Fatalf("renamed = %+v, %v", r, err)
	}
	if _, err := f.svc.UpdateRole(ctx, input.UpdateRoleRequest{ID: devRoleID, Name: strPtr("ADMIN")}); !errors.Is(err, ErrRoleNameTaken) {
		t.Fatalf("taken name: err = %v", err)
	}
}

func TestTheAdminRoleCannotBeRenamed(t *testing.T) {
	f := newFixture()
	if _, err := f.svc.UpdateRole(ctx, input.UpdateRoleRequest{ID: adminRoleID, Name: strPtr("Root")}); !errors.Is(err, ErrSystemRole) {
		t.Fatalf("rename: err = %v, want ErrSystemRole", err)
	}
	r, err := f.svc.UpdateRole(ctx, input.UpdateRoleRequest{ID: adminRoleID, Name: strPtr("Admin"), Description: strPtr("Everything")})
	if err != nil || r.Description != "Everything" {
		t.Fatalf("description only: %+v, %v", r, err)
	}
}

func TestSetRolePermissionsReplacesTheSetAndClearsTheCache(t *testing.T) {
	f := newFixture()
	r, err := f.svc.SetRolePermissions(ctx, input.SetRolePermissionsRequest{ID: devRoleID, PermissionIDs: []string{rolesRead, usersRead}})
	if err != nil || len(r.Permissions) != 2 {
		t.Fatalf("role = %+v, %v", r, err)
	}
	if len(f.cache.roles) != 1 || f.cache.roles[0] != devRoleID {
		t.Fatalf("role cache cleared for %v, want [%s]", f.cache.roles, devRoleID)
	}
	if _, err := f.svc.SetRolePermissions(ctx, input.SetRolePermissionsRequest{ID: devRoleID, PermissionIDs: []string{otherRoleID}}); !errors.Is(err, ErrUnknownPermission) {
		t.Fatalf("unknown permission: err = %v", err)
	}
	if got := f.repo.roles[devRoleID].Permissions; len(got) != 2 {
		t.Fatalf("a rejected change was stored: %+v", got)
	}
}

func TestTheAdminRolePermissionsAreFixed(t *testing.T) {
	f := newFixture()
	_, err := f.svc.SetRolePermissions(ctx, input.SetRolePermissionsRequest{ID: adminRoleID, PermissionIDs: []string{usersRead}})
	if !errors.Is(err, ErrSystemRole) {
		t.Fatalf("err = %v, want ErrSystemRole", err)
	}
	if len(f.repo.roles[adminRoleID].Permissions) != 3 || len(f.cache.roles) != 0 {
		t.Fatal("the Admin role was changed")
	}
}

// Deleting

func TestDeleteRoleClearsItsCachesAndReportsAffectedUsers(t *testing.T) {
	f := newFixture()
	res, err := f.svc.DeleteRole(ctx, input.DeleteRoleRequest{ID: devRoleID})
	if err != nil || res.AffectedUsers != 2 {
		t.Fatalf("deleted = %+v, %v", res, err)
	}
	if _, ok := f.repo.roles[devRoleID]; ok {
		t.Fatal("role still stored")
	}
	sort.Strings(f.cache.users)
	if len(f.cache.roles) != 1 || f.cache.roles[0] != devRoleID || strings.Join(f.cache.users, ",") != "u-dev,u-dev2" {
		t.Fatalf("cache cleared: roles %v users %v", f.cache.roles, f.cache.users)
	}
	if _, err := f.svc.DeleteRole(ctx, input.DeleteRoleRequest{ID: devRoleID}); !errors.Is(err, ErrRoleNotFound) {
		t.Fatalf("second delete: err = %v", err)
	}
}

func TestTheAdminRoleCannotBeDeleted(t *testing.T) {
	f := newFixture()
	if _, err := f.svc.DeleteRole(ctx, input.DeleteRoleRequest{ID: adminRoleID}); !errors.Is(err, ErrSystemRole) {
		t.Fatalf("err = %v, want ErrSystemRole", err)
	}
	if _, ok := f.repo.roles[adminRoleID]; !ok {
		t.Fatal("the Admin role was deleted")
	}
}
