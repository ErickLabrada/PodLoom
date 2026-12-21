package auth

import (
	"encoding/json"
	"reflect"
	"testing"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

func TestResponsesShareTheCommonBase(t *testing.T) {
	want := commonDtos.BaseResponse{Success: true, Msg: "ok"}

	if got := ToLoginResponse(true, "ok", dtos.AuthTokensDto{AccessToken: "a", UserID: "id", Username: "u", Roles: []string{"Dev"}}).BaseResponse; got != want {
		t.Errorf("login base = %+v, want %+v", got, want)
	}
	if got := ToRefreshResponse(true, "ok", dtos.AuthTokensDto{AccessToken: "a", UserID: "id", Username: "u", Roles: []string{"Dev"}}).BaseResponse; got != want {
		t.Errorf("refresh base = %+v, want %+v", got, want)
	}
	if got := ToLogoutResponse(true, "ok").BaseResponse; got != want {
		t.Errorf("logout base = %+v, want %+v", got, want)
	}
	if got := ToGenerateApiKeyResponse(true, "ok", "key").BaseResponse; got != want {
		t.Errorf("generate api key base = %+v, want %+v", got, want)
	}
	if got := ToDeleteApiKeyResponse(true, "ok").BaseResponse; got != want {
		t.Errorf("delete api key base = %+v, want %+v", got, want)
	}
}

func TestResponseJSONKeepsTheFlatEnvelope(t *testing.T) {
	keys := func(v any) []string {
		t.Helper()
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]json.RawMessage
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, k := range []string{"Success", "Msg", "Data", "BaseResponse"} {
			if _, ok := m[k]; ok {
				out = append(out, k)
			}
		}
		return out
	}

	withData := []string{"Success", "Msg", "Data"}
	if got := keys(ToLoginResponse(true, "ok", dtos.AuthTokensDto{AccessToken: "a", UserID: "id", Username: "u", Roles: []string{"Dev"}})); !reflect.DeepEqual(got, withData) {
		t.Errorf("login keys = %v, want %v", got, withData)
	}
	if got := keys(ToRefreshResponse(true, "ok", dtos.AuthTokensDto{AccessToken: "a", UserID: "id", Username: "u", Roles: []string{"Dev"}})); !reflect.DeepEqual(got, withData) {
		t.Errorf("refresh keys = %v, want %v", got, withData)
	}
	if got := keys(ToLogoutResponse(true, "ok")); !reflect.DeepEqual(got, []string{"Success", "Msg"}) {
		t.Errorf("logout keys = %v, want [Success Msg]", got)
	}
}

func TestResponsesCarryRoles(t *testing.T) {
	roles := []string{"Dev", "Intern"}
	if got := ToLoginResponse(true, "ok", dtos.AuthTokensDto{Roles: roles}).Data.Roles; !reflect.DeepEqual(got, roles) {
		t.Errorf("login roles = %v, want %v", got, roles)
	}
	if got := ToRefreshResponse(true, "ok", dtos.AuthTokensDto{Roles: roles}).Data.Roles; !reflect.DeepEqual(got, roles) {
		t.Errorf("refresh roles = %v, want %v", got, roles)
	}
}

func TestLoginAndRefreshDataCarryAccessDetails(t *testing.T) {
	tokens := dtos.AuthTokensDto{
		MustChangePassword: true,
		ProfilePictureUrl:  "https://cdn.test/a.png",
		Permissions:        []string{"users:read"},
	}
	login := ToLoginResponse(true, "ok", tokens).Data
	refresh := ToRefreshResponse(true, "ok", tokens).Data
	if !login.MustChangePassword || login.ProfilePictureUrl != tokens.ProfilePictureUrl || !reflect.DeepEqual(login.Permissions, tokens.Permissions) {
		t.Errorf("login data = %+v", login)
	}
	if !refresh.MustChangePassword || refresh.ProfilePictureUrl != tokens.ProfilePictureUrl || !reflect.DeepEqual(refresh.Permissions, tokens.Permissions) {
		t.Errorf("refresh data = %+v", refresh)
	}
}
