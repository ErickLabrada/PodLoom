package roles

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	authService "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application"
	authDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	authInput "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/input"
	service "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/application"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/domain/dto/input"
	output "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/domain/dto/output"
)

const roleID = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"

// Fake auth: the bearer token is the user id.
type fakeAuth struct{ permissions map[string][]string }

func (f *fakeAuth) Login(context.Context, authInput.LoginRequest) (*authDtos.AuthTokensDto, error) {
	return nil, errors.New("not used")
}
func (f *fakeAuth) Refresh(context.Context, authInput.RefreshRequest) (*authDtos.AuthTokensDto, error) {
	return nil, errors.New("not used")
}
func (f *fakeAuth) Logout(context.Context, authDtos.TokenClaimsDto, authInput.LogoutRequest) error {
	return errors.New("not used")
}
func (f *fakeAuth) ValidateAccessToken(_ context.Context, token string) (*authDtos.TokenClaimsDto, error) {
	if _, ok := f.permissions[token]; !ok {
		return nil, authService.ErrInvalidToken
	}
	return &authDtos.TokenClaimsDto{UserID: token, Type: authDtos.AccessTokenType}, nil
}
func (f *fakeAuth) HasPermissions(_ context.Context, userID string, permissions ...string) (bool, error) {
	granted := map[string]bool{}
	for _, p := range f.permissions[userID] {
		granted[p] = true
	}
	for _, p := range permissions {
		if !granted[p] {
			return false, nil
		}
	}
	return true, nil
}
func (f *fakeAuth) GenerateApiKey(context.Context, authInput.GenerateApiKeyRequest) (string, error) {
	return "", errors.New("not used")
}
func (f *fakeAuth) DeleteApiKey(context.Context, authInput.DeleteApiKeyRequest) error {
	return errors.New("not used")
}
func (f *fakeAuth) ValidateApiKey(context.Context, string) (*authDtos.TokenClaimsDto, error) {
	return nil, errors.New("not used")
}
func (f *fakeAuth) MustChangePassword(context.Context, string) (bool, error) { return false, nil }

// Fake roles service: records the last request and returns err when set.
type fakeRoles struct {
	last any
	err  error
}

func role(id string) *dtos.RoleDto {
	return &dtos.RoleDto{ID: id, Name: "Dev", Description: "Developer", UserCount: 2,
		Permissions: []dtos.PermissionDto{{ID: "p1", Name: "users:read", Description: "List users"}}}
}

func (f *fakeRoles) ListRoles(_ context.Context, req input.ListRolesRequest) ([]dtos.RoleDto, error) {
	f.last = req
	return []dtos.RoleDto{{ID: "a", Name: "Admin", System: true}, *role(roleID)}, f.err
}
func (f *fakeRoles) GetRole(_ context.Context, req input.GetRoleRequest) (*dtos.RoleDto, error) {
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return role(req.ID), nil
}
func (f *fakeRoles) CreateRole(_ context.Context, req input.CreateRoleRequest) (*dtos.RoleDto, error) {
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return role("new"), nil
}
func (f *fakeRoles) UpdateRole(_ context.Context, req input.UpdateRoleRequest) (*dtos.RoleDto, error) {
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return role(req.ID), nil
}
func (f *fakeRoles) SetRolePermissions(_ context.Context, req input.SetRolePermissionsRequest) (*dtos.RoleDto, error) {
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return role(req.ID), nil
}
func (f *fakeRoles) DeleteRole(_ context.Context, req input.DeleteRoleRequest) (*dtos.DeletedRoleDto, error) {
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return &dtos.DeletedRoleDto{AffectedUsers: 2}, nil
}

func newServer() (http.Handler, *fakeRoles) {
	roles := &fakeRoles{}
	auth := &fakeAuth{permissions: map[string][]string{
		"admin": {"roles:read", "roles:create", "roles:update", "roles:delete"},
		"dev":   {},
	}}
	return Routes(NewHandler(roles), auth), roles
}

func call(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, r)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %q", rec.Code, rec.Body.String())
	}
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("body %q: %v", rec.Body.String(), err)
	}
	return v
}

var routes = [][2]string{
	{"GET", "/"}, {"POST", "/"}, {"GET", "/" + roleID}, {"PATCH", "/" + roleID},
	{"PUT", "/" + roleID + "/permissions"}, {"DELETE", "/" + roleID},
}

func TestEveryRouteNeedsATokenAndItsPermission(t *testing.T) {
	h, roles := newServer()
	for _, rt := range routes {
		if code := call(h, rt[0], rt[1], "", "{}").Code; code != http.StatusUnauthorized {
			t.Errorf("%s %s without token: %d, want 401", rt[0], rt[1], code)
		}
		if code := call(h, rt[0], rt[1], "dev", "{}").Code; code != http.StatusForbidden {
			t.Errorf("%s %s without permission: %d, want 403", rt[0], rt[1], code)
		}
	}
	if roles.last != nil {
		t.Fatalf("service was called: %+v", roles.last)
	}
}

func TestListRolesResponse(t *testing.T) {
	h, _ := newServer()
	res := decode[output.ListRolesResponse](t, call(h, "GET", "/", "admin", ""))
	if !res.Success || len(res.Data) != 2 || !res.Data[0].System || res.Data[1].UserCount != 2 {
		t.Fatalf("response = %+v", res)
	}
	if p := res.Data[1].Permissions; len(p) != 1 || p[0] != (output.PermissionData{ID: "p1", Name: "users:read", Description: "List users"}) {
		t.Fatalf("permissions = %+v", p)
	}
	if res.Data[0].Permissions == nil {
		t.Fatal("permissions should be an empty list, not null")
	}
}

func TestCreateRolePassesTheBody(t *testing.T) {
	h, roles := newServer()
	decode[output.CreateRoleResponse](t, call(h, "POST", "/", "admin", `{"Name":"Reviewer","Description":"Reviews","PermissionIDs":["p1"]}`))
	req, ok := roles.last.(input.CreateRoleRequest)
	if !ok || req.Name != "Reviewer" || req.Description != "Reviews" || len(req.PermissionIDs) != 1 {
		t.Fatalf("request = %+v", roles.last)
	}
}

func TestUpdateRoleTakesTheIDFromThePath(t *testing.T) {
	h, roles := newServer()
	decode[output.UpdateRoleResponse](t, call(h, "PATCH", "/"+roleID, "admin", `{"ID":"other","Description":"New"}`))
	req, ok := roles.last.(input.UpdateRoleRequest)
	if !ok || req.ID != roleID || req.Name != nil || req.Description == nil || *req.Description != "New" {
		t.Fatalf("request = %+v", roles.last)
	}
}

func TestSetRolePermissions(t *testing.T) {
	h, roles := newServer()
	decode[output.SetRolePermissionsResponse](t, call(h, "PUT", "/"+roleID+"/permissions", "admin", `{"PermissionIDs":["p1","p2"]}`))
	req, ok := roles.last.(input.SetRolePermissionsRequest)
	if !ok || req.ID != roleID || len(req.PermissionIDs) != 2 {
		t.Fatalf("request = %+v", roles.last)
	}
}

func TestDeleteRoleReportsAffectedUsers(t *testing.T) {
	h, _ := newServer()
	res := decode[output.DeleteRoleResponse](t, call(h, "DELETE", "/"+roleID, "admin", ""))
	if !res.Success || res.Data.AffectedUsers != 2 {
		t.Fatalf("response = %+v", res)
	}
}

func TestErrorsMapToStatusCodes(t *testing.T) {
	cases := []struct {
		err  error
		want int
	}{
		{service.ErrRoleNotFound, http.StatusNotFound},
		{service.ErrRoleNameTaken, http.StatusConflict},
		{service.ErrSystemRole, http.StatusConflict},
		{fmt.Errorf("%w: name is required", service.ErrInvalidInput), http.StatusBadRequest},
		{service.ErrUnknownPermission, http.StatusBadRequest},
		{errors.New("database exploded"), http.StatusInternalServerError},
	}
	for _, c := range cases {
		h, roles := newServer()
		roles.err = c.err
		rec := call(h, "PATCH", "/"+roleID, "admin", `{"Name":"X"}`)
		if rec.Code != c.want {
			t.Errorf("%v: status = %d, want %d", c.err, rec.Code, c.want)
		}
		if c.want == http.StatusInternalServerError && strings.Contains(rec.Body.String(), "exploded") {
			t.Error("internal errors must not leak")
		}
	}
}

func TestBadJSONIsABadRequest(t *testing.T) {
	h, roles := newServer()
	for _, rt := range [][2]string{{"POST", "/"}, {"PATCH", "/" + roleID}, {"PUT", "/" + roleID + "/permissions"}} {
		if code := call(h, rt[0], rt[1], "admin", "{nope").Code; code != http.StatusBadRequest {
			t.Errorf("%s %s: %d, want 400", rt[0], rt[1], code)
		}
	}
	if roles.last != nil {
		t.Fatal("service was called with a bad body")
	}
}
