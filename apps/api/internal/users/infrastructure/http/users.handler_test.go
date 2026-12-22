package users

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	authService "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application"
	authDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	authInput "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/input"
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
	service "github.com/ErickLabrada/PodLoom/apps/api/internal/users/application"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/dto/input"
	output "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/dto/output"
)

const (
	adminID = "11111111-1111-4111-8111-111111111111"
	devID   = "22222222-2222-4222-8222-222222222222"
	aliceID = "33333333-3333-4333-8333-333333333333"
)

// Fake auth: the bearer token is the user id.

type fakeAuth struct {
	permissions map[string][]string
	mustChange  map[string]bool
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
func (f *fakeAuth) MustChangePassword(_ context.Context, userID string) (bool, error) {
	return f.mustChange[userID], nil
}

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

// Fake users service: records the last request and returns err when set.

type fakeUsers struct {
	err  error
	last any
	file []byte
}

func user(id string) *dtos.UserDto {
	return &dtos.UserDto{ID: id, Username: "u-" + id[:4], Email: id[:4] + "@podloom.com", Password: "$2a$10$hash", Names: "N", LastNames: "L", Roles: []dtos.RoleRefDto{{ID: "r-dev", Name: "Dev"}},
		Permissions: []dtos.GrantDto{{PermissionID: "p1", Name: "roles:read", ExpiresAt: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)}}}
}

func (f *fakeUsers) ListUsers(_ context.Context, req input.ListUsersRequest) (*dtos.UserPageDto, error) {
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return &dtos.UserPageDto{Users: []dtos.UserDto{*user(adminID), *user(aliceID)}, Total: 2, Limit: 50}, nil
}
func (f *fakeUsers) GetUser(_ context.Context, req input.GetUserRequest) (*dtos.UserDto, error) {
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return user(req.ID), nil
}
func (f *fakeUsers) CreateUser(_ context.Context, req input.CreateUserRequest) (*dtos.CreatedUserDto, error) {
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return &dtos.CreatedUserDto{User: *user(aliceID), Password: "Gen3rated!pass12"}, nil
}
func (f *fakeUsers) DeleteUser(_ context.Context, req input.DeleteUserRequest) error {
	f.last = req
	return f.err
}
func (f *fakeUsers) SetUserRoles(_ context.Context, req input.SetUserRolesRequest) (*dtos.UserDto, error) {
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return user(req.ID), nil
}
func (f *fakeUsers) ListUserPermissions(_ context.Context, req input.ListUserPermissionsRequest) ([]dtos.GrantDto, error) {
	f.last = req
	return user(req.ID).Permissions, f.err
}
func (f *fakeUsers) GrantUserPermission(_ context.Context, req input.GrantUserPermissionRequest) ([]dtos.GrantDto, error) {
	f.last = req
	return user(req.ID).Permissions, f.err
}
func (f *fakeUsers) RevokeUserPermission(_ context.Context, req input.RevokeUserPermissionRequest) ([]dtos.GrantDto, error) {
	f.last = req
	return []dtos.GrantDto{}, f.err
}
func (f *fakeUsers) GetMe(_ context.Context, req input.GetMeRequest) (*dtos.UserDto, error) {
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return user(req.UserID), nil
}
func (f *fakeUsers) UpdateMe(_ context.Context, req input.UpdateMeRequest) (*dtos.UserDto, error) {
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return user(req.UserID), nil
}
func (f *fakeUsers) ChangePassword(_ context.Context, req input.ChangePasswordRequest) error {
	f.last = req
	return f.err
}
func (f *fakeUsers) UploadAvatar(_ context.Context, req input.UploadAvatarRequest) (*dtos.UserDto, error) {
	data, err := io.ReadAll(req.File)
	if err != nil {
		return nil, err
	}
	f.file = data
	req.File = nil
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return user(req.UserID), nil
}
func (f *fakeUsers) DeleteAvatar(_ context.Context, req input.DeleteAvatarRequest) (*dtos.UserDto, error) {
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return user(req.UserID), nil
}

func (f *fakeUsers) GetAvatar(_ context.Context, req input.GetAvatarRequest) (*commonDtos.FileDto, error) {
	f.last = req
	if f.err != nil {
		return nil, f.err
	}
	return &commonDtos.FileDto{Body: io.NopCloser(strings.NewReader("png-bytes")), ContentType: "image/png"}, nil
}

func newServer() (http.Handler, *fakeUsers) {
	users := &fakeUsers{}
	auth := &fakeAuth{permissions: map[string][]string{
		adminID: {"users:read", "users:create", "users:update", "users:delete"},
		devID:   {},
		aliceID: {},
	}, mustChange: map[string]bool{aliceID: true}}
	return Routes(NewHandler(users), auth), users
}

func call(h http.Handler, method, path, token string, body io.Reader, contentType string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, body)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func callJSON(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	return call(h, method, path, token, r, "application/json")
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %q", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content type = %q", ct)
	}
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return v
}

func multipartBody(t *testing.T, field string, data []byte) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile(field, "avatar.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf, mw.FormDataContentType()
}

// Access

func TestEveryRouteNeedsAToken(t *testing.T) {
	h, _ := newServer()
	routes := [][2]string{
		{"GET", "/"}, {"POST", "/"}, {"GET", "/" + aliceID}, {"DELETE", "/" + aliceID},
		{"GET", "/me"}, {"PATCH", "/me"}, {"PUT", "/me/password"}, {"PUT", "/me/avatar"}, {"DELETE", "/me/avatar"},
	}
	for _, rt := range routes {
		for _, token := range []string{"", "forged-token"} {
			if rec := callJSON(h, rt[0], rt[1], token, ""); rec.Code != http.StatusUnauthorized {
				t.Errorf("%s %s with token %q: status = %d, want 401", rt[0], rt[1], token, rec.Code)
			}
		}
	}
}

func TestAdminRoutesNeedTheirPermission(t *testing.T) {
	h, users := newServer()
	routes := [][2]string{{"GET", "/"}, {"POST", "/"}, {"GET", "/" + aliceID}, {"DELETE", "/" + aliceID}}
	for _, rt := range routes {
		if rec := callJSON(h, rt[0], rt[1], devID, `{}`); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s as dev: status = %d, want 403", rt[0], rt[1], rec.Code)
		}
	}
	if users.last != nil {
		t.Fatalf("service was called for a forbidden request: %+v", users.last)
	}
}

func TestSelfRoutesNeedNoPermission(t *testing.T) {
	h, _ := newServer()
	if rec := callJSON(h, "GET", "/me", devID, ""); rec.Code != http.StatusOK {
		t.Fatalf("GET /me as dev: status = %d", rec.Code)
	}
}

// Admin endpoints

func TestListUsers(t *testing.T) {
	h, users := newServer()

	rec := callJSON(h, "GET", "/?limit=10&offset=20", adminID, "")
	res := decode[output.ListUsersResponse](t, rec)
	if users.last != (input.ListUsersRequest{Limit: 10, Offset: 20}) {
		t.Fatalf("request = %+v", users.last)
	}
	if !res.Success || res.Data.Total != 2 || len(res.Data.Users) != 2 {
		t.Fatalf("response = %+v", res)
	}
	if strings.Contains(rec.Body.String(), "$2a$") || strings.Contains(rec.Body.String(), `"Password"`) {
		t.Fatalf("response leaks password hashes: %s", rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("responses must not be cached")
	}
}

func TestListUsersRejectsBadPaging(t *testing.T) {
	h, _ := newServer()
	for _, q := range []string{"limit=abc", "offset=x", "limit=1.5"} {
		if rec := callJSON(h, "GET", "/?"+q, adminID, ""); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", q, rec.Code)
		}
	}
}

func TestGetUser(t *testing.T) {
	h, users := newServer()
	res := decode[output.GetUserResponse](t, callJSON(h, "GET", "/"+aliceID, adminID, ""))
	if users.last != (input.GetUserRequest{ID: aliceID}) || res.Data.ID != aliceID {
		t.Fatalf("request %+v, response %+v", users.last, res)
	}
}

func TestCreateUserReturnsTheGeneratedPassword(t *testing.T) {
	h, users := newServer()
	rec := callJSON(h, "POST", "/", adminID, `{"Email":"bob@podloom.com","Username":"bob","Names":"Bob","LastNames":"Builder"}`)
	res := decode[output.CreateUserResponse](t, rec)

	want := input.CreateUserRequest{Email: "bob@podloom.com", Username: "bob", Names: "Bob", LastNames: "Builder"}
	if users.last != want {
		t.Fatalf("request = %+v", users.last)
	}
	if !res.Success || res.Data.Password != "Gen3rated!pass12" || res.Data.User.ID != aliceID {
		t.Fatalf("response = %+v", res)
	}
}

func TestBadJSONIsABadRequest(t *testing.T) {
	h, users := newServer()
	for _, rt := range [][3]string{{"POST", "/", adminID}, {"PATCH", "/me", devID}, {"PUT", "/me/password", devID}} {
		if rec := callJSON(h, rt[0], rt[1], rt[2], `{not json`); rec.Code != http.StatusBadRequest {
			t.Errorf("%s %s: status = %d, want 400", rt[0], rt[1], rec.Code)
		}
	}
	if users.last != nil {
		t.Fatal("service was called with a bad body")
	}
}

func TestDeleteUserPassesTheCaller(t *testing.T) {
	h, users := newServer()
	res := decode[output.DeleteUserResponse](t, callJSON(h, "DELETE", "/"+aliceID, adminID, ""))
	if users.last != (input.DeleteUserRequest{ID: aliceID, ActorID: adminID}) || !res.Success {
		t.Fatalf("request %+v, response %+v", users.last, res)
	}
}

// Self-service endpoints

func TestGetMe(t *testing.T) {
	h, users := newServer()
	res := decode[output.GetMeResponse](t, callJSON(h, "GET", "/me", devID, ""))
	if users.last != (input.GetMeRequest{UserID: devID}) || res.Data.ID != devID {
		t.Fatalf("request %+v, response %+v", users.last, res)
	}
}

func TestUpdateMeActsOnTheCallerNotTheBody(t *testing.T) {
	h, users := newServer()
	decode[output.UpdateMeResponse](t, callJSON(h, "PATCH", "/me", devID, `{"UserID":"`+adminID+`","Username":"newname"}`))
	req, ok := users.last.(input.UpdateMeRequest)
	if !ok || req.UserID != devID || req.Username == nil || *req.Username != "newname" || req.Names != nil || req.LastNames != nil {
		t.Fatalf("request = %+v", users.last)
	}
}

func TestUpdateMePassesNames(t *testing.T) {
	h, users := newServer()
	decode[output.UpdateMeResponse](t, callJSON(h, "PATCH", "/me", devID, `{"Names":"Dev","LastNames":"Ops"}`))
	req, ok := users.last.(input.UpdateMeRequest)
	if !ok || req.Username != nil || req.Names == nil || *req.Names != "Dev" || req.LastNames == nil || *req.LastNames != "Ops" {
		t.Fatalf("request = %+v", users.last)
	}
}

func TestAdminsCannotEditOtherUsers(t *testing.T) {
	h, users := newServer()
	rec := callJSON(h, "PATCH", "/"+aliceID, adminID, `{"Names":"Alicia"}`)
	if rec.Code != http.StatusMethodNotAllowed && rec.Code != http.StatusNotFound {
		t.Fatalf("PATCH /{id}: status = %d, want 404 or 405", rec.Code)
	}
	if users.last != nil {
		t.Fatalf("service was called: %+v", users.last)
	}
}

func TestChangePasswordActsOnTheCaller(t *testing.T) {
	h, users := newServer()
	res := decode[output.ChangePasswordResponse](t, callJSON(h, "PUT", "/me/password", devID, `{"UserID":"`+adminID+`","CurrentPassword":"old-pass","NewPassword":"new-password"}`))
	if users.last != (input.ChangePasswordRequest{UserID: devID, CurrentPassword: "old-pass", NewPassword: "new-password"}) || !res.Success {
		t.Fatalf("request %+v, response %+v", users.last, res)
	}
}

func TestUploadAvatarReadsTheFileField(t *testing.T) {
	h, users := newServer()
	data := []byte("\x89PNG\r\n\x1a\nimage-bytes")
	body, ct := multipartBody(t, "file", data)

	res := decode[output.UploadAvatarResponse](t, call(h, "PUT", "/me/avatar", devID, body, ct))
	if users.last != (input.UploadAvatarRequest{UserID: devID, Size: int64(len(data))}) || !bytes.Equal(users.file, data) {
		t.Fatalf("request %+v, file %q", users.last, users.file)
	}
	if res.Data.ID != devID {
		t.Fatalf("response = %+v", res)
	}
}

func TestUploadAvatarWithoutAFileIsABadRequest(t *testing.T) {
	h, users := newServer()
	body, ct := multipartBody(t, "picture", []byte("x"))
	if rec := call(h, "PUT", "/me/avatar", devID, body, ct); rec.Code != http.StatusBadRequest {
		t.Fatalf("wrong field: status = %d, want 400", rec.Code)
	}
	if rec := callJSON(h, "PUT", "/me/avatar", devID, `{}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("json body: status = %d, want 400", rec.Code)
	}
	if users.last != nil {
		t.Fatal("service was called")
	}
}

func TestUploadAvatarRejectsHugeBodiesEarly(t *testing.T) {
	h, users := newServer()
	body, ct := multipartBody(t, "file", make([]byte, 3<<20))
	if rec := call(h, "PUT", "/me/avatar", devID, body, ct); rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rec.Code)
	}
	if users.last != nil {
		t.Fatal("service was called")
	}
}

func TestDeleteAvatar(t *testing.T) {
	h, users := newServer()
	res := decode[output.DeleteAvatarResponse](t, callJSON(h, "DELETE", "/me/avatar", devID, ""))
	if users.last != (input.DeleteAvatarRequest{UserID: devID}) || res.Data.ID != devID {
		t.Fatalf("request %+v, response %+v", users.last, res)
	}
}

// Errors

func TestServiceErrorsMapToStatusCodes(t *testing.T) {
	cases := []struct {
		err    error
		status int
		body   string
	}{
		{service.ErrUserNotFound, http.StatusNotFound, "user not found"},
		{service.ErrEmailTaken, http.StatusConflict, "email already in use"},
		{service.ErrUsernameTaken, http.StatusConflict, "username already taken"},
		{service.ErrCannotDeleteSelf, http.StatusConflict, "you can't delete your own account"},
		{fmt.Errorf("%w: enter a valid email address", service.ErrInvalidInput), http.StatusBadRequest, "invalid input: enter a valid email address"},
		{service.ErrWrongPassword, http.StatusBadRequest, "current password is incorrect"},
		{service.ErrFileTooLarge, http.StatusRequestEntityTooLarge, "file is larger than 2 MB"},
		{service.ErrUnsupportedImage, http.StatusUnsupportedMediaType, "file must be a PNG, JPEG or WebP image"},
		{errors.New("database exploded"), http.StatusInternalServerError, "internal server error"},
	}
	for _, c := range cases {
		h, users := newServer()
		users.err = c.err
		rec := callJSON(h, "GET", "/me", devID, "")
		if rec.Code != c.status || strings.TrimSpace(rec.Body.String()) != c.body {
			t.Errorf("%v: got %d %q, want %d %q", c.err, rec.Code, rec.Body.String(), c.status, c.body)
		}
	}
}

func TestPendingPasswordChangeOnlyAllowsProfileAndPassword(t *testing.T) {
	h, _ := newServer()

	allowed := []struct{ method, path, body string }{
		{http.MethodGet, "/me", ""},
		{http.MethodPut, "/me/password", `{"CurrentPassword":"temporary-pass","NewPassword":"brand-new-pass"}`},
	}
	for _, c := range allowed {
		if rec := callJSON(h, c.method, c.path, aliceID, c.body); rec.Code != http.StatusOK {
			t.Errorf("%s %s: status = %d, want 200", c.method, c.path, rec.Code)
		}
	}

	blocked := []struct{ method, path, body string }{
		{http.MethodPatch, "/me", `{"Username":"alice2"}`},
		{http.MethodDelete, "/me/avatar", ""},
		{http.MethodGet, "/", ""},
	}
	for _, c := range blocked {
		rec := callJSON(h, c.method, c.path, aliceID, c.body)
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "password change required") {
			t.Errorf("%s %s: status = %d body %q, want 403 password change required", c.method, c.path, rec.Code, rec.Body.String())
		}
	}
}

// Email is set when an admin creates the account and never changes after.
func TestOnlyCreatingAUserTakesAnEmail(t *testing.T) {
	requests := []any{
		input.ListUsersRequest{}, input.GetUserRequest{}, input.DeleteUserRequest{},
		input.GetMeRequest{}, input.UpdateMeRequest{}, input.ChangePasswordRequest{},
		input.UploadAvatarRequest{}, input.DeleteAvatarRequest{},
	}
	for _, req := range requests {
		if _, ok := reflect.TypeOf(req).FieldByName("Email"); ok {
			t.Errorf("%T accepts an Email", req)
		}
	}
	if _, ok := reflect.TypeOf(input.CreateUserRequest{}).FieldByName("Email"); !ok {
		t.Error("CreateUserRequest should take the Email")
	}
}

func TestUpdateMeIgnoresEmail(t *testing.T) {
	h, users := newServer()
	callJSON(h, "PATCH", "/me", devID, `{"Email":"new@podloom.com","Names":"Dev"}`)
	req, ok := users.last.(input.UpdateMeRequest)
	if !ok || req.Names == nil || req.Username != nil || req.LastNames != nil {
		t.Fatalf("request = %+v", users.last)
	}
}

// Access: roles and personal permissions

var accessRoutes = [][2]string{
	{"PUT", "/" + aliceID + "/roles"},
	{"GET", "/" + aliceID + "/permissions"},
	{"POST", "/" + aliceID + "/permissions"},
	{"DELETE", "/" + aliceID + "/permissions/p1"},
}

func TestAccessRoutesNeedUsersUpdate(t *testing.T) {
	h, users := newServer()
	for _, rt := range accessRoutes {
		if code := callJSON(h, rt[0], rt[1], "", "{}").Code; code != http.StatusUnauthorized {
			t.Errorf("%s %s without token: %d, want 401", rt[0], rt[1], code)
		}
		if code := callJSON(h, rt[0], rt[1], devID, "{}").Code; code != http.StatusForbidden {
			t.Errorf("%s %s as dev: %d, want 403", rt[0], rt[1], code)
		}
	}
	if users.last != nil {
		t.Fatalf("service was called: %+v", users.last)
	}
}

func TestSetUserRolesPassesTheCaller(t *testing.T) {
	h, users := newServer()
	res := decode[output.SetUserRolesResponse](t, callJSON(h, "PUT", "/"+aliceID+"/roles", adminID, `{"ID":"x","ActorID":"y","RoleIDs":["r1","r2"]}`))
	req, ok := users.last.(input.SetUserRolesRequest)
	if !ok || req.ID != aliceID || req.ActorID != adminID || len(req.RoleIDs) != 2 {
		t.Fatalf("request = %+v", users.last)
	}
	if len(res.Data.Roles) != 1 || res.Data.Roles[0] != (output.RoleData{ID: "r-dev", Name: "Dev"}) {
		t.Fatalf("roles = %+v", res.Data.Roles)
	}
	if len(res.Data.Permissions) != 1 || res.Data.Permissions[0].Name != "roles:read" {
		t.Fatalf("permissions = %+v", res.Data.Permissions)
	}
}

func TestPersonalPermissionRoutes(t *testing.T) {
	h, users := newServer()
	list := decode[output.ListUserPermissionsResponse](t, callJSON(h, "GET", "/"+aliceID+"/permissions", adminID, ""))
	if len(list.Data) != 1 || list.Data[0].PermissionID != "p1" || list.Data[0].ExpiresAt.Year() != 2027 {
		t.Fatalf("list = %+v", list)
	}

	decode[output.GrantUserPermissionResponse](t, callJSON(h, "POST", "/"+aliceID+"/permissions", adminID, `{"PermissionID":"p1","ExpiresAt":"2027-02-01T10:00:00Z"}`))
	grant, ok := users.last.(input.GrantUserPermissionRequest)
	if !ok || grant.ID != aliceID || grant.PermissionID != "p1" || !grant.ExpiresAt.Equal(time.Date(2027, 2, 1, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("grant request = %+v", users.last)
	}

	revoked := decode[output.RevokeUserPermissionResponse](t, callJSON(h, "DELETE", "/"+aliceID+"/permissions/p1", adminID, ""))
	if users.last != (input.RevokeUserPermissionRequest{ID: aliceID, PermissionID: "p1"}) || revoked.Data == nil {
		t.Fatalf("revoke request = %+v, response %+v", users.last, revoked)
	}
}

func TestAccessErrorsMapToStatusCodes(t *testing.T) {
	cases := []struct {
		err  error
		want int
	}{
		{service.ErrUnknownRole, http.StatusBadRequest},
		{service.ErrUnknownPermission, http.StatusBadRequest},
		{service.ErrCannotRemoveOwnAdmin, http.StatusConflict},
	}
	for _, c := range cases {
		h, users := newServer()
		users.err = c.err
		if code := callJSON(h, "PUT", "/"+aliceID+"/roles", adminID, `{"RoleIDs":[]}`).Code; code != c.want {
			t.Errorf("%v: status = %d, want %d", c.err, code, c.want)
		}
	}
}

func TestAvatarsAreOnlyServedToSignedInUsers(t *testing.T) {
	h, users := newServer()

	if rec := callJSON(h, http.MethodGet, "/"+adminID+"/avatar", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("signed out: status = %d, want 401", rec.Code)
	}

	// No permission needed: teammates see each other's pictures.
	rec := callJSON(h, http.MethodGet, "/"+adminID+"/avatar?v=a", devID, "")
	if rec.Code != http.StatusOK || rec.Body.String() != "png-bytes" {
		t.Fatalf("status = %d, body %q", rec.Code, rec.Body.String())
	}
	if users.last != (input.GetAvatarRequest{ID: adminID}) {
		t.Fatalf("request = %+v", users.last)
	}
	for header, want := range map[string]string{"Content-Type": "image/png", "X-Content-Type-Options": "nosniff", "Cache-Control": "private, no-store"} {
		if got := rec.Header().Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}

	users.err = service.ErrAvatarNotFound
	if rec := callJSON(h, http.MethodGet, "/"+adminID+"/avatar", devID, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("no picture: status = %d, want 404", rec.Code)
	}
}
