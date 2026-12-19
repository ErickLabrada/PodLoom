package users

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/dto"
)

func testUser() dtos.UserDto {
	return dtos.UserDto{
		ID: "id-1", Username: "alice", Email: "alice@podloom.com", Password: "$2a$10$secret-hash",
		Names: "Alice", LastNames: "Liddell", ProfilePictureKey: "avatars/id-1/a.png",
		ProfilePictureUrl: "https://cdn.test/avatars/id-1/a.png", MustChangePassword: true,
		Roles: []dtos.RoleRefDto{{ID: "r1", Name: "Dev"}}, CreatedAt: time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC),
	}
}

func jsonOf(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestUserDataNeverCarriesThePasswordOrKey(t *testing.T) {
	data := ToUserData(testUser())
	out := jsonOf(t, data)
	if strings.Contains(out, `"Password"`) || strings.Contains(out, "secret-hash") || strings.Contains(out, "ProfilePictureKey") {
		t.Fatalf("user data leaks private fields: %s", out)
	}
	if data.ID != "id-1" || data.ProfilePictureUrl != "https://cdn.test/avatars/id-1/a.png" || !data.MustChangePassword || data.Roles[0].Name != "Dev" || data.Roles[0].ID != "r1" {
		t.Fatalf("user data = %+v", data)
	}
}

func TestUserDataRolesAreNeverNull(t *testing.T) {
	u := testUser()
	u.Roles = nil
	if out := jsonOf(t, ToUserData(u)); !strings.Contains(out, `"Roles":[]`) || !strings.Contains(out, `"Permissions":[]`) {
		t.Fatalf("roles should be an empty list: %s", out)
	}
}

func TestResponsesUseTheCommonEnvelope(t *testing.T) {
	u := testUser()
	withData := []any{
		ToListUsersResponse(true, "ok", dtos.UserPageDto{Users: []dtos.UserDto{u}, Total: 1, Limit: 50}),
		ToGetUserResponse(true, "ok", u),
		ToCreateUserResponse(true, "ok", dtos.CreatedUserDto{User: u, Password: "Gen3rated!pass"}),
		ToGetMeResponse(true, "ok", u),
		ToUpdateMeResponse(true, "ok", u),
		ToUploadAvatarResponse(true, "ok", u),
		ToDeleteAvatarResponse(true, "ok", u),
		ToSetUserRolesResponse(true, "ok", u),
		ToListUserPermissionsResponse(true, "ok", nil),
		ToGrantUserPermissionResponse(true, "ok", nil),
		ToRevokeUserPermissionResponse(true, "ok", nil),
	}
	for _, res := range withData {
		out := jsonOf(t, res)
		if !strings.HasPrefix(out, `{"Success":true,"Msg":"ok","Data":`) {
			t.Errorf("envelope = %s", out)
		}
		if strings.Contains(out, "secret-hash") {
			t.Errorf("hash leaked: %s", out)
		}
	}
	for _, res := range []any{ToDeleteUserResponse(true, "ok"), ToChangePasswordResponse(true, "ok")} {
		if out := jsonOf(t, res); out != `{"Success":true,"Msg":"ok"}` {
			t.Errorf("envelope without data = %s", out)
		}
	}
}

func TestGrantListsAreNeverNull(t *testing.T) {
	if out := jsonOf(t, ToRevokeUserPermissionResponse(true, "ok", nil)); !strings.HasSuffix(out, `"Data":[]}`) {
		t.Fatalf("grants should be an empty list: %s", out)
	}
}

func TestCreateUserResponseCarriesTheGeneratedPassword(t *testing.T) {
	res := ToCreateUserResponse(true, "ok", dtos.CreatedUserDto{User: testUser(), Password: "Gen3rated!pass"})
	if res.Data.Password != "Gen3rated!pass" || res.Data.User.ID != "id-1" {
		t.Fatalf("data = %+v", res.Data)
	}
}

func TestListUsersResponseCarriesPaging(t *testing.T) {
	res := ToListUsersResponse(true, "ok", dtos.UserPageDto{Users: []dtos.UserDto{testUser()}, Total: 7, Limit: 1, Offset: 3})
	if res.Data.Total != 7 || res.Data.Limit != 1 || res.Data.Offset != 3 || len(res.Data.Users) != 1 {
		t.Fatalf("data = %+v", res.Data)
	}
	empty := ToListUsersResponse(true, "ok", dtos.UserPageDto{})
	if out := jsonOf(t, empty); !strings.Contains(out, `"Users":[]`) {
		t.Fatalf("no users should be an empty list: %s", out)
	}
}
