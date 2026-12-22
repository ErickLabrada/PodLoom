package users

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"

	commonInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application/interfaces"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/dto/input"
)

const (
	adminRoleID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	devRoleID   = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	usersReadID = "55555555-5555-4555-8555-555555555555"
	rolesReadID = "66666666-6666-4666-8666-666666666666"

	adminID = "11111111-1111-4111-8111-111111111111"
	aliceID = "22222222-2222-4222-8222-222222222222"
	otherID = "33333333-3333-4333-8333-333333333333"
)

var (
	pngBytes  = append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...)
	jpegBytes = append([]byte("\xFF\xD8\xFF\xE0"), make([]byte, 64)...)
	webpBytes = append([]byte("RIFF\x00\x00\x00\x00WEBPVP8 "), make([]byte, 64)...)
	gifBytes  = append([]byte("GIF89a"), make([]byte, 64)...)
)

// Fakes

type fakeRepo struct {
	users   map[string]*dtos.UserDto
	nextID  int
	failSet bool
	manages map[string]bool
}

func (f *fakeRepo) conflict(u dtos.UserDto) error {
	for id, other := range f.users {
		if id == u.ID {
			continue
		}
		if strings.EqualFold(other.Email, u.Email) {
			return &pgconn.PgError{Code: "23505", ConstraintName: "users_email_key"}
		}
		if other.Username == u.Username {
			return &pgconn.PgError{Code: "23505", ConstraintName: "users_username_key"}
		}
	}
	return nil
}

func (f *fakeRepo) ListUsers(_ context.Context, limit int, offset int) ([]dtos.UserDto, int, error) {
	var all []dtos.UserDto
	for _, id := range []string{adminID, aliceID, otherID} {
		if u, ok := f.users[id]; ok {
			all = append(all, *u)
		}
	}
	total := len(all)
	if offset > total {
		offset = total
	}
	end := min(offset+limit, total)
	return all[offset:end], total, nil
}

func (f *fakeRepo) GetUser(_ context.Context, id string) (*dtos.UserDto, error) {
	u, ok := f.users[id]
	if !ok {
		return nil, pgx.ErrNoRows
	}
	cp := *u
	return &cp, nil
}

func (f *fakeRepo) CreateUser(_ context.Context, u dtos.UserDto) (*dtos.UserDto, error) {
	if err := f.conflict(u); err != nil {
		return nil, err
	}
	f.nextID++
	u.ID = fmt.Sprintf("44444444-4444-4444-8444-%012d", f.nextID)
	u.MustChangePassword = true
	u.CreatedAt = time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	f.users[u.ID] = &u
	cp := u
	return &cp, nil
}

func (f *fakeRepo) UpdateUser(_ context.Context, u dtos.UserDto) (*dtos.UserDto, error) {
	stored, ok := f.users[u.ID]
	if !ok {
		return nil, pgx.ErrNoRows
	}
	if err := f.conflict(u); err != nil {
		return nil, err
	}
	stored.Email, stored.Username, stored.Names, stored.LastNames = u.Email, u.Username, u.Names, u.LastNames
	cp := *stored
	return &cp, nil
}

func (f *fakeRepo) DeleteUser(_ context.Context, id string) error {
	if _, ok := f.users[id]; !ok {
		return pgx.ErrNoRows
	}
	delete(f.users, id)
	return nil
}

func (f *fakeRepo) ManagesProjects(_ context.Context, id string) (bool, error) {
	return f.manages[id], nil
}

func (f *fakeRepo) SetPassword(_ context.Context, id string, hash string, mustChange bool) error {
	u, ok := f.users[id]
	if !ok {
		return pgx.ErrNoRows
	}
	u.Password, u.MustChangePassword = hash, mustChange
	return nil
}

func (f *fakeRepo) SetProfilePictureKey(_ context.Context, id string, key string) error {
	if f.failSet {
		return errors.New("database down")
	}
	u, ok := f.users[id]
	if !ok {
		return pgx.ErrNoRows
	}
	u.ProfilePictureKey = key
	return nil
}

var roleCatalog = map[string]dtos.RoleRefDto{
	adminRoleID: {ID: adminRoleID, Name: "Admin"},
	devRoleID:   {ID: devRoleID, Name: "Dev"},
}

var permissionCatalog = map[string]string{usersReadID: "users:read", rolesReadID: "roles:read"}

func (f *fakeRepo) SetUserRoles(_ context.Context, id string, roleIDs []string) error {
	u, ok := f.users[id]
	if !ok {
		return pgx.ErrNoRows
	}
	u.Roles = []dtos.RoleRefDto{}
	for _, r := range roleIDs {
		u.Roles = append(u.Roles, roleCatalog[r])
	}
	return nil
}

func (f *fakeRepo) FindRoles(_ context.Context, ids []string) ([]dtos.RoleRefDto, error) {
	out := []dtos.RoleRefDto{}
	for _, id := range ids {
		if r, ok := roleCatalog[id]; ok {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f *fakeRepo) PermissionExists(_ context.Context, id string) (bool, error) {
	_, ok := permissionCatalog[id]
	return ok, nil
}

func (f *fakeRepo) ListGrants(_ context.Context, userID string) ([]dtos.GrantDto, error) {
	u, ok := f.users[userID]
	if !ok {
		return nil, pgx.ErrNoRows
	}
	return append([]dtos.GrantDto{}, u.Permissions...), nil
}

func (f *fakeRepo) UpsertGrant(_ context.Context, userID, permissionID string, expiresAt time.Time) error {
	u := f.users[userID]
	for i, g := range u.Permissions {
		if g.PermissionID == permissionID {
			u.Permissions[i].ExpiresAt = expiresAt
			return nil
		}
	}
	u.Permissions = append(u.Permissions, dtos.GrantDto{PermissionID: permissionID, Name: permissionCatalog[permissionID], ExpiresAt: expiresAt})
	return nil
}

func (f *fakeRepo) DeleteGrant(_ context.Context, userID, permissionID string) error {
	u := f.users[userID]
	kept := []dtos.GrantDto{}
	for _, g := range u.Permissions {
		if g.PermissionID != permissionID {
			kept = append(kept, g)
		}
	}
	u.Permissions = kept
	return nil
}

type storedObject struct {
	data        []byte
	contentType string
}

type fakeStorage struct {
	objects map[string]storedObject
	failPut bool
}

func (f *fakeStorage) Put(_ context.Context, key string, body io.Reader, size int64, contentType string) error {
	if f.failPut {
		return errors.New("storage down")
	}
	data, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	if int64(len(data)) != size {
		return fmt.Errorf("size %d does not match %d bytes", size, len(data))
	}
	f.objects[key] = storedObject{data: data, contentType: contentType}
	return nil
}

func (f *fakeStorage) Delete(_ context.Context, key string) error {
	delete(f.objects, key)
	return nil
}

func (f *fakeStorage) Get(_ context.Context, key string) (io.ReadCloser, error) {
	obj, ok := f.objects[key]
	if !ok {
		return nil, commonInterfaces.ErrObjectNotFound
	}
	return io.NopCloser(bytes.NewReader(obj.data)), nil
}

type fakeCache struct {
	deleted []string
}

func (f *fakeCache) DeleteUserAccess(_ context.Context, userID string) error {
	f.deleted = append(f.deleted, userID)
	return nil
}

type fixture struct {
	svc     *Service
	repo    *fakeRepo
	storage *fakeStorage
	cache   *fakeCache
}

func hash(t *testing.T, password string) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return string(h)
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	repo := &fakeRepo{users: map[string]*dtos.UserDto{
		adminID: {ID: adminID, Username: "admin", Email: "admin@podloom.com", Names: "Admin", LastNames: "PodLoom", Password: hash(t, "admin-pass"), Roles: []dtos.RoleRefDto{{ID: adminRoleID, Name: "Admin"}}},
		aliceID: {ID: aliceID, Username: "alice", Email: "alice@podloom.com", Names: "Alice", LastNames: "Liddell", Password: hash(t, "old-password"), Roles: []dtos.RoleRefDto{{ID: devRoleID, Name: "Dev"}}},
	}}
	storage := &fakeStorage{objects: map[string]storedObject{}}
	cache := &fakeCache{}
	svc := NewService(repo, storage, cache).(*Service)
	svc.hashCost = bcrypt.MinCost
	return fixture{svc: svc, repo: repo, storage: storage, cache: cache}
}

func strPtr(s string) *string { return &s }

var ctx = context.Background()

// Create

func TestCreateUserGeneratesAOneTimePassword(t *testing.T) {
	f := newFixture(t)

	created, err := f.svc.CreateUser(ctx, input.CreateUserRequest{
		Email: "  Bob@PodLoom.com ", Username: "bob", Names: " Bob ", LastNames: "Builder",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	pw := created.Password
	if len(pw) != 16 {
		t.Fatalf("password length = %d, want 16", len(pw))
	}
	var lower, upper, digit, symbol bool
	for _, r := range pw {
		switch {
		case unicode.IsLower(r):
			lower = true
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsDigit(r):
			digit = true
		default:
			symbol = true
		}
	}
	if !lower || !upper || !digit || !symbol {
		t.Fatalf("password %q should mix lower, upper, digits and symbols", pw)
	}

	stored := f.repo.users[created.User.ID]
	if stored == nil {
		t.Fatal("user was not stored")
	}
	if bcrypt.CompareHashAndPassword([]byte(stored.Password), []byte(pw)) != nil {
		t.Fatal("stored hash does not match the returned password")
	}
	if !stored.MustChangePassword || !created.User.MustChangePassword {
		t.Fatal("a new user must change the generated password")
	}
	if stored.Email != "bob@podloom.com" || stored.Names != "Bob" {
		t.Fatalf("stored = %+v, want trimmed, lowercase email", stored)
	}
	if created.User.Password != "" {
		t.Fatal("the created user must not carry the hash")
	}
}

func TestCreatedPasswordsDiffer(t *testing.T) {
	f := newFixture(t)
	a, err := f.svc.CreateUser(ctx, input.CreateUserRequest{Email: "a@podloom.com", Username: "aaa", Names: "A", LastNames: "A"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := f.svc.CreateUser(ctx, input.CreateUserRequest{Email: "b@podloom.com", Username: "bbb", Names: "B", LastNames: "B"})
	if err != nil {
		t.Fatal(err)
	}
	if a.Password == b.Password {
		t.Fatal("two users got the same generated password")
	}
}

func TestCreateUserRejectsDuplicates(t *testing.T) {
	f := newFixture(t)

	_, err := f.svc.CreateUser(ctx, input.CreateUserRequest{Email: "ALICE@podloom.com", Username: "alice2", Names: "A", LastNames: "L"})
	if !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("duplicate email: err = %v, want ErrEmailTaken", err)
	}
	_, err = f.svc.CreateUser(ctx, input.CreateUserRequest{Email: "new@podloom.com", Username: "alice", Names: "A", LastNames: "L"})
	if !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("duplicate username: err = %v, want ErrUsernameTaken", err)
	}
}

func TestCreateUserValidatesInput(t *testing.T) {
	f := newFixture(t)
	valid := input.CreateUserRequest{Email: "new@podloom.com", Username: "newbie", Names: "New", LastNames: "User"}

	cases := map[string]func(*input.CreateUserRequest){
		"missing email":      func(r *input.CreateUserRequest) { r.Email = "" },
		"bad email":          func(r *input.CreateUserRequest) { r.Email = "not-an-email" },
		"email with name":    func(r *input.CreateUserRequest) { r.Email = "Bob <bob@podloom.com>" },
		"short username":     func(r *input.CreateUserRequest) { r.Username = "ab" },
		"username spaces":    func(r *input.CreateUserRequest) { r.Username = "new user" },
		"long username":      func(r *input.CreateUserRequest) { r.Username = strings.Repeat("a", 33) },
		"missing names":      func(r *input.CreateUserRequest) { r.Names = "  " },
		"missing last names": func(r *input.CreateUserRequest) { r.LastNames = "" },
	}
	for name, change := range cases {
		req := valid
		change(&req)
		if _, err := f.svc.CreateUser(ctx, req); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: err = %v, want ErrInvalidInput", name, err)
		}
	}
	if len(f.repo.users) != 2 {
		t.Fatal("an invalid user was stored")
	}
}

// Read

func TestListUsersPagesAndBuildsAvatarUrls(t *testing.T) {
	f := newFixture(t)
	f.repo.users[aliceID].ProfilePictureKey = "avatars/alice/a.png"

	page, err := f.svc.ListUsers(ctx, input.ListUsersRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 2 || len(page.Users) != 2 || page.Limit != 50 || page.Offset != 0 {
		t.Fatalf("page = %+v, want 2 users, default limit 50", page)
	}
	if page.Users[1].ProfilePictureUrl != "/users/"+aliceID+"/avatar?v=a" {
		t.Fatalf("avatar url = %q", page.Users[1].ProfilePictureUrl)
	}
	for _, u := range page.Users {
		if u.Password != "" {
			t.Fatal("listed users must not carry password hashes")
		}
	}

	page, err = f.svc.ListUsers(ctx, input.ListUsersRequest{Limit: 1, Offset: 1})
	if err != nil || len(page.Users) != 1 || page.Users[0].ID != aliceID || page.Total != 2 {
		t.Fatalf("second page = %+v, %v", page, err)
	}

	page, err = f.svc.ListUsers(ctx, input.ListUsersRequest{Limit: 500})
	if err != nil || page.Limit != 100 {
		t.Fatalf("limit is capped at 100: %+v, %v", page, err)
	}

	if _, err := f.svc.ListUsers(ctx, input.ListUsersRequest{Offset: -1}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("negative offset: err = %v", err)
	}
}

func TestGetUserUnknownOrMalformedIsNotFound(t *testing.T) {
	f := newFixture(t)

	u, err := f.svc.GetUser(ctx, input.GetUserRequest{ID: aliceID})
	if err != nil || u.Username != "alice" || u.Password != "" {
		t.Fatalf("get alice = %+v, %v", u, err)
	}
	for _, id := range []string{otherID, "not-a-uuid", ""} {
		if _, err := f.svc.GetUser(ctx, input.GetUserRequest{ID: id}); !errors.Is(err, ErrUserNotFound) {
			t.Errorf("%q: err = %v, want ErrUserNotFound", id, err)
		}
	}
}

func TestGetMeReturnsTheCaller(t *testing.T) {
	f := newFixture(t)
	u, err := f.svc.GetMe(ctx, input.GetMeRequest{UserID: aliceID})
	if err != nil || u.ID != aliceID || u.Password != "" {
		t.Fatalf("me = %+v, %v", u, err)
	}
}

// Update

func TestUpdateMeChangesOnlyGivenFields(t *testing.T) {
	f := newFixture(t)

	u, err := f.svc.UpdateMe(ctx, input.UpdateMeRequest{UserID: aliceID, Names: strPtr("  Alicia "), LastNames: strPtr(" Pleasance Liddell ")})
	if err != nil {
		t.Fatal(err)
	}
	if u.Names != "Alicia" || u.LastNames != "Pleasance Liddell" || u.Username != "alice" || u.Email != "alice@podloom.com" {
		t.Fatalf("updated = %+v", u)
	}
	if u.Password != "" {
		t.Fatal("updated user must not carry the hash")
	}

	u, err = f.svc.UpdateMe(ctx, input.UpdateMeRequest{UserID: aliceID, Username: strPtr(" alice.l ")})
	if err != nil || u.Username != "alice.l" || u.Names != "Alicia" {
		t.Fatalf("update username = %+v, %v", u, err)
	}
}

func TestUpdateMeValidates(t *testing.T) {
	f := newFixture(t)

	cases := []struct {
		name string
		req  input.UpdateMeRequest
		want error
	}{
		{"taken username", input.UpdateMeRequest{Username: strPtr("admin")}, ErrUsernameTaken},
		{"bad username", input.UpdateMeRequest{Username: strPtr("a b")}, ErrInvalidInput},
		{"blank names", input.UpdateMeRequest{Names: strPtr("   ")}, ErrInvalidInput},
		{"blank last names", input.UpdateMeRequest{LastNames: strPtr("")}, ErrInvalidInput},
		{"long names", input.UpdateMeRequest{Names: strPtr(strings.Repeat("a", 101))}, ErrInvalidInput},
	}
	for _, c := range cases {
		c.req.UserID = aliceID
		if _, err := f.svc.UpdateMe(ctx, c.req); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
	if got := f.repo.users[aliceID]; got.Names != "Alice" || got.Username != "alice" {
		t.Fatalf("a rejected update was stored: %+v", got)
	}
	if _, err := f.svc.UpdateMe(ctx, input.UpdateMeRequest{UserID: otherID, Names: strPtr("X")}); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("unknown user: err = %v", err)
	}
}

// Delete

func TestDeleteUserKeepsTheAvatarAndClearsCachedAccess(t *testing.T) {
	f := newFixture(t)
	f.repo.users[aliceID].ProfilePictureKey = "avatars/alice/a.png"
	f.storage.objects["avatars/alice/a.png"] = storedObject{data: pngBytes}

	if err := f.svc.DeleteUser(ctx, input.DeleteUserRequest{ID: aliceID, ActorID: adminID}); err != nil {
		t.Fatal(err)
	}
	if _, ok := f.repo.users[aliceID]; ok {
		t.Fatal("user still stored")
	}
	if _, ok := f.storage.objects["avatars/alice/a.png"]; !ok {
		t.Fatal("a soft-deleted user keeps their files")
	}
	if len(f.cache.deleted) != 1 || f.cache.deleted[0] != aliceID {
		t.Fatalf("cached access removed for %v, want [%s]", f.cache.deleted, aliceID)
	}
}

func TestAdminCannotDeleteThemselves(t *testing.T) {
	f := newFixture(t)
	err := f.svc.DeleteUser(ctx, input.DeleteUserRequest{ID: adminID, ActorID: adminID})
	if !errors.Is(err, ErrCannotDeleteSelf) {
		t.Fatalf("err = %v, want ErrCannotDeleteSelf", err)
	}
	if _, ok := f.repo.users[adminID]; !ok {
		t.Fatal("admin was deleted")
	}
}

func TestDeleteUserNeedsTheirProjectsHandedOver(t *testing.T) {
	f := newFixture(t)
	f.repo.manages = map[string]bool{aliceID: true}

	err := f.svc.DeleteUser(ctx, input.DeleteUserRequest{ID: aliceID, ActorID: adminID})
	if !errors.Is(err, ErrManagesProjects) {
		t.Fatalf("err = %v, want ErrManagesProjects", err)
	}
	if _, ok := f.repo.users[aliceID]; !ok || len(f.cache.deleted) != 0 {
		t.Fatal("the manager was deleted")
	}
}

func TestDeleteUnknownUserIsNotFound(t *testing.T) {
	f := newFixture(t)
	if err := f.svc.DeleteUser(ctx, input.DeleteUserRequest{ID: otherID, ActorID: adminID}); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("err = %v, want ErrUserNotFound", err)
	}
}

// Password

func TestChangePasswordRules(t *testing.T) {
	f := newFixture(t)
	f.repo.users[aliceID].MustChangePassword = true

	cases := []struct {
		name            string
		current, newPwd string
		want            error
	}{
		{"wrong current", "wrong", "brand-new-pass", ErrWrongPassword},
		{"too short", "old-password", "short", ErrInvalidInput},
		{"too long", "old-password", strings.Repeat("x", 73), ErrInvalidInput},
		{"same as current", "old-password", "old-password", ErrInvalidInput},
	}
	for _, c := range cases {
		err := f.svc.ChangePassword(ctx, input.ChangePasswordRequest{UserID: aliceID, CurrentPassword: c.current, NewPassword: c.newPwd})
		if !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}

	err := f.svc.ChangePassword(ctx, input.ChangePasswordRequest{UserID: aliceID, CurrentPassword: "old-password", NewPassword: "brand-new-pass"})
	if err != nil {
		t.Fatal(err)
	}
	stored := f.repo.users[aliceID]
	if bcrypt.CompareHashAndPassword([]byte(stored.Password), []byte("brand-new-pass")) != nil {
		t.Fatal("new password was not stored")
	}
	if stored.MustChangePassword {
		t.Fatal("changing the password must clear the must-change flag")
	}
	if len(f.cache.deleted) != 1 || f.cache.deleted[0] != aliceID {
		t.Fatalf("cached access cleared for %v, want [%s] so the new flag applies at once", f.cache.deleted, aliceID)
	}
}

// Avatar

var avatarKey = regexp.MustCompile(`^avatars/` + aliceID + `/[0-9a-f]{32}\.(png|jpg|webp)$`)

func upload(f fixture, data []byte) (*dtos.UserDto, error) {
	return f.svc.UploadAvatar(ctx, input.UploadAvatarRequest{UserID: aliceID, File: bytes.NewReader(data), Size: int64(len(data))})
}

func TestUploadAvatarStoresTheImage(t *testing.T) {
	cases := map[string]struct {
		data        []byte
		contentType string
		ext         string
	}{
		"png":  {pngBytes, "image/png", ".png"},
		"jpeg": {jpegBytes, "image/jpeg", ".jpg"},
		"webp": {webpBytes, "image/webp", ".webp"},
	}
	for name, c := range cases {
		f := newFixture(t)
		u, err := upload(f, c.data)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		key := f.repo.users[aliceID].ProfilePictureKey
		if !avatarKey.MatchString(key) || !strings.HasSuffix(key, c.ext) {
			t.Fatalf("%s: key = %q", name, key)
		}
		obj, ok := f.storage.objects[key]
		if !ok || !bytes.Equal(obj.data, c.data) || obj.contentType != c.contentType {
			t.Fatalf("%s: stored %+v under %q", name, obj, key)
		}
		if u.ProfilePictureUrl != "/users/"+aliceID+"/avatar?v="+strings.TrimSuffix(path.Base(key), c.ext) {
			t.Fatalf("%s: url = %q", name, u.ProfilePictureUrl)
		}
	}
}

func TestUploadAvatarReplacesThePreviousImage(t *testing.T) {
	f := newFixture(t)
	if _, err := upload(f, pngBytes); err != nil {
		t.Fatal(err)
	}
	first := f.repo.users[aliceID].ProfilePictureKey

	if _, err := upload(f, jpegBytes); err != nil {
		t.Fatal(err)
	}
	second := f.repo.users[aliceID].ProfilePictureKey
	if second == first {
		t.Fatal("a new upload must get a new key")
	}
	if _, ok := f.storage.objects[first]; ok {
		t.Fatal("previous avatar was not deleted")
	}
	if len(f.storage.objects) != 1 {
		t.Fatalf("stored objects = %d, want 1", len(f.storage.objects))
	}
}

func TestUploadAvatarRejectsOtherTypes(t *testing.T) {
	f := newFixture(t)
	for name, data := range map[string][]byte{"gif": gifBytes, "text": []byte("hello, not an image"), "empty": {}} {
		if _, err := upload(f, data); !errors.Is(err, ErrUnsupportedImage) {
			t.Errorf("%s: err = %v, want ErrUnsupportedImage", name, err)
		}
	}
	if len(f.storage.objects) != 0 || f.repo.users[aliceID].ProfilePictureKey != "" {
		t.Fatal("a rejected file was stored")
	}
}

func TestUploadAvatarRejectsFilesOver2MB(t *testing.T) {
	f := newFixture(t)
	big := append(append([]byte{}, pngBytes...), make([]byte, 2<<20)...)

	if _, err := upload(f, big); !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("err = %v, want ErrFileTooLarge", err)
	}
	// A wrong, small Size must not let a large body through.
	_, err := f.svc.UploadAvatar(ctx, input.UploadAvatarRequest{UserID: aliceID, File: bytes.NewReader(big), Size: 10})
	if !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("lying size: err = %v, want ErrFileTooLarge", err)
	}
	if len(f.storage.objects) != 0 {
		t.Fatal("a large file was stored")
	}
}

func TestUploadAvatarKeepsTheOldImageWhenSavingFails(t *testing.T) {
	f := newFixture(t)
	if _, err := upload(f, pngBytes); err != nil {
		t.Fatal(err)
	}
	old := f.repo.users[aliceID].ProfilePictureKey

	f.repo.failSet = true
	if _, err := upload(f, jpegBytes); err == nil {
		t.Fatal("expected an error")
	}
	if f.repo.users[aliceID].ProfilePictureKey != old {
		t.Fatal("key changed")
	}
	if _, ok := f.storage.objects[old]; !ok || len(f.storage.objects) != 1 {
		t.Fatalf("objects = %v, want only the old avatar", f.storage.objects)
	}
}

func TestGetAvatarReadsTheImage(t *testing.T) {
	f := newFixture(t)
	if _, err := upload(f, webpBytes); err != nil {
		t.Fatal(err)
	}

	file, err := f.svc.GetAvatar(ctx, input.GetAvatarRequest{ID: aliceID})
	if err != nil {
		t.Fatal(err)
	}
	defer file.Body.Close()
	data, _ := io.ReadAll(file.Body)
	if !bytes.Equal(data, webpBytes) || file.ContentType != "image/webp" {
		t.Fatalf("file = %q, %d bytes", file.ContentType, len(data))
	}
}

func TestGetAvatarNotFound(t *testing.T) {
	f := newFixture(t)
	f.repo.users[adminID].ProfilePictureKey = "avatars/gone.png"

	for name, id := range map[string]string{"no picture": aliceID, "file missing": adminID, "unknown user": otherID, "bad id": "x"} {
		if _, err := f.svc.GetAvatar(ctx, input.GetAvatarRequest{ID: id}); !errors.Is(err, ErrAvatarNotFound) && !errors.Is(err, ErrUserNotFound) {
			t.Errorf("%s: err = %v, want a not found error", name, err)
		}
	}
}

func TestDeleteAvatarRemovesTheImage(t *testing.T) {
	f := newFixture(t)
	if _, err := upload(f, pngBytes); err != nil {
		t.Fatal(err)
	}

	u, err := f.svc.DeleteAvatar(ctx, input.DeleteAvatarRequest{UserID: aliceID})
	if err != nil {
		t.Fatal(err)
	}
	if u.ProfilePictureUrl != "" || f.repo.users[aliceID].ProfilePictureKey != "" || len(f.storage.objects) != 0 {
		t.Fatalf("avatar not removed: %+v, %v", u, f.storage.objects)
	}
}

// Roles and personal permissions (admin)

var fixedNow = time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)

func accessFixture(t *testing.T) fixture {
	f := newFixture(t)
	f.svc.now = func() time.Time { return fixedNow }
	return f
}

func roleNames(u *dtos.UserDto) string {
	names := []string{}
	for _, r := range u.Roles {
		names = append(names, r.Name)
	}
	return strings.Join(names, ",")
}

func TestSetUserRolesReplacesTheRolesAndClearsCachedAccess(t *testing.T) {
	f := accessFixture(t)
	u, err := f.svc.SetUserRoles(ctx, input.SetUserRolesRequest{ID: aliceID, ActorID: adminID, RoleIDs: []string{adminRoleID, devRoleID, devRoleID}})
	if err != nil || roleNames(u) != "Admin,Dev" {
		t.Fatalf("user = %+v, %v", u, err)
	}
	if len(f.cache.deleted) != 1 || f.cache.deleted[0] != aliceID {
		t.Fatalf("cached access cleared for %v, want [%s]", f.cache.deleted, aliceID)
	}
	if u, err = f.svc.SetUserRoles(ctx, input.SetUserRolesRequest{ID: aliceID, ActorID: adminID}); err != nil || len(u.Roles) != 0 {
		t.Fatalf("no roles = %+v, %v", u, err)
	}
}

func TestSetUserRolesValidates(t *testing.T) {
	f := accessFixture(t)
	if _, err := f.svc.SetUserRoles(ctx, input.SetUserRolesRequest{ID: aliceID, ActorID: adminID, RoleIDs: []string{otherID}}); !errors.Is(err, ErrUnknownRole) || !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("unknown role: err = %v", err)
	}
	if _, err := f.svc.SetUserRoles(ctx, input.SetUserRolesRequest{ID: aliceID, ActorID: adminID, RoleIDs: []string{"x"}}); !errors.Is(err, ErrUnknownRole) {
		t.Fatalf("bad role id: err = %v", err)
	}
	if _, err := f.svc.SetUserRoles(ctx, input.SetUserRolesRequest{ID: otherID, ActorID: adminID}); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("unknown user: err = %v", err)
	}
	if roleNames(f.repo.users[aliceID]) != "Dev" || len(f.cache.deleted) != 0 {
		t.Fatal("a rejected change was applied")
	}
}

func TestAdminsCannotRemoveTheirOwnAdminRole(t *testing.T) {
	f := accessFixture(t)
	_, err := f.svc.SetUserRoles(ctx, input.SetUserRolesRequest{ID: adminID, ActorID: adminID, RoleIDs: []string{devRoleID}})
	if !errors.Is(err, ErrCannotRemoveOwnAdmin) {
		t.Fatalf("err = %v, want ErrCannotRemoveOwnAdmin", err)
	}
	if roleNames(f.repo.users[adminID]) != "Admin" {
		t.Fatal("the admin lost the Admin role")
	}
	if u, err := f.svc.SetUserRoles(ctx, input.SetUserRolesRequest{ID: adminID, ActorID: adminID, RoleIDs: []string{adminRoleID, devRoleID}}); err != nil || roleNames(u) != "Admin,Dev" {
		t.Fatalf("keeping Admin: %+v, %v", u, err)
	}
	f.repo.users[aliceID].Roles = []dtos.RoleRefDto{roleCatalog[adminRoleID]}
	if _, err := f.svc.SetUserRoles(ctx, input.SetUserRolesRequest{ID: aliceID, ActorID: adminID, RoleIDs: nil}); err != nil {
		t.Fatalf("removing someone else's Admin role: %v", err)
	}
}

func TestGrantingAPermissionAddsOrExtendsIt(t *testing.T) {
	f := accessFixture(t)
	grants, err := f.svc.GrantUserPermission(ctx, input.GrantUserPermissionRequest{ID: aliceID, PermissionID: usersReadID, ExpiresAt: fixedNow.Add(time.Hour)})
	if err != nil || len(grants) != 1 || grants[0].Name != "users:read" {
		t.Fatalf("grants = %+v, %v", grants, err)
	}
	grants, err = f.svc.GrantUserPermission(ctx, input.GrantUserPermissionRequest{ID: aliceID, PermissionID: usersReadID, ExpiresAt: fixedNow.Add(48 * time.Hour)})
	if err != nil || len(grants) != 1 || !grants[0].ExpiresAt.Equal(fixedNow.Add(48*time.Hour)) {
		t.Fatalf("re-granted = %+v, %v", grants, err)
	}
	if len(f.cache.deleted) != 2 || f.cache.deleted[1] != aliceID {
		t.Fatalf("cached access cleared for %v", f.cache.deleted)
	}
}

func TestGrantingAPermissionValidates(t *testing.T) {
	f := accessFixture(t)
	cases := []struct {
		name string
		req  input.GrantUserPermissionRequest
		want error
	}{
		{"no expiry", input.GrantUserPermissionRequest{ID: aliceID, PermissionID: usersReadID}, ErrInvalidInput},
		{"expiry now", input.GrantUserPermissionRequest{ID: aliceID, PermissionID: usersReadID, ExpiresAt: fixedNow}, ErrInvalidInput},
		{"expiry past", input.GrantUserPermissionRequest{ID: aliceID, PermissionID: usersReadID, ExpiresAt: fixedNow.Add(-time.Minute)}, ErrInvalidInput},
		{"unknown permission", input.GrantUserPermissionRequest{ID: aliceID, PermissionID: otherID, ExpiresAt: fixedNow.Add(time.Hour)}, ErrUnknownPermission},
		{"bad permission id", input.GrantUserPermissionRequest{ID: aliceID, PermissionID: "x", ExpiresAt: fixedNow.Add(time.Hour)}, ErrUnknownPermission},
		{"unknown user", input.GrantUserPermissionRequest{ID: otherID, PermissionID: usersReadID, ExpiresAt: fixedNow.Add(time.Hour)}, ErrUserNotFound},
	}
	for _, c := range cases {
		if _, err := f.svc.GrantUserPermission(ctx, c.req); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
	if len(f.repo.users[aliceID].Permissions) != 0 || len(f.cache.deleted) != 0 {
		t.Fatal("a rejected grant was stored")
	}
}

func TestRevokingAPermission(t *testing.T) {
	f := accessFixture(t)
	f.repo.users[aliceID].Permissions = []dtos.GrantDto{
		{PermissionID: usersReadID, Name: "users:read", ExpiresAt: fixedNow.Add(time.Hour)},
		{PermissionID: rolesReadID, Name: "roles:read", ExpiresAt: fixedNow.Add(time.Hour)},
	}
	grants, err := f.svc.RevokeUserPermission(ctx, input.RevokeUserPermissionRequest{ID: aliceID, PermissionID: usersReadID})
	if err != nil || len(grants) != 1 || grants[0].Name != "roles:read" {
		t.Fatalf("grants = %+v, %v", grants, err)
	}
	if len(f.cache.deleted) != 1 || f.cache.deleted[0] != aliceID {
		t.Fatalf("cached access cleared for %v", f.cache.deleted)
	}
	if _, err := f.svc.RevokeUserPermission(ctx, input.RevokeUserPermissionRequest{ID: aliceID, PermissionID: usersReadID}); err != nil {
		t.Fatalf("revoking twice: %v", err)
	}
	if _, err := f.svc.ListUserPermissions(ctx, input.ListUserPermissionsRequest{ID: otherID}); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("unknown user: err = %v", err)
	}
}
