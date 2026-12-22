package users

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/mail"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"

	commonInterfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application/interfaces"
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
	commonMappers "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/mappers"
	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/users/application/interfaces"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/dto/input"
)

const (
	MaxAvatarBytes = 2 << 20

	// The system role (see the roles module).
	adminRoleName = "Admin"

	defaultPageSize = 50
	maxPageSize     = 100

	generatedPasswordLength = 16
	minPasswordLength       = 8
	// bcrypt ignores everything after 72 bytes.
	maxPasswordBytes = 72
)

var (
	uuidPattern     = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	usernamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{3,32}$`)

	avatarTypes = map[string]string{
		"image/png":  ".png",
		"image/jpeg": ".jpg",
		"image/webp": ".webp",
	}

	passwordClasses = []string{
		"abcdefghijkmnopqrstuvwxyz",
		"ABCDEFGHJKLMNPQRSTUVWXYZ",
		"23456789",
		"!@#$%^&*-_=+?",
	}
)

type Service struct {
	repository interfaces.UsersRepository
	storage    commonInterfaces.StorageRepository
	cache      interfaces.CacheRepository
	hashCost   int
	now        func() time.Time
}

func NewService(repository interfaces.UsersRepository, storage commonInterfaces.StorageRepository, cache interfaces.CacheRepository) interfaces.UsersInterface {
	return &Service{
		repository: repository,
		storage:    storage,
		cache:      cache,
		hashCost:   bcrypt.DefaultCost,
		now:        time.Now,
	}
}

func (s *Service) ListUsers(ctx context.Context, req input.ListUsersRequest) (*dtos.UserPageDto, error) {
	limit := req.Limit
	if limit <= 0 {
		limit = defaultPageSize
	}
	limit = min(limit, maxPageSize)
	if req.Offset < 0 {
		return nil, fmt.Errorf("%w: offset can't be negative", ErrInvalidInput)
	}

	users, total, err := s.repository.ListUsers(ctx, limit, req.Offset)
	if err != nil {
		return nil, err
	}
	for i := range users {
		s.present(&users[i])
	}
	return &dtos.UserPageDto{Users: users, Total: total, Limit: limit, Offset: req.Offset}, nil
}

func (s *Service) GetUser(ctx context.Context, req input.GetUserRequest) (*dtos.UserDto, error) {
	user, err := s.user(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	s.present(user)
	return user, nil
}

func (s *Service) GetMe(ctx context.Context, req input.GetMeRequest) (*dtos.UserDto, error) {
	return s.GetUser(ctx, input.GetUserRequest{ID: req.UserID})
}

func (s *Service) CreateUser(ctx context.Context, req input.CreateUserRequest) (*dtos.CreatedUserDto, error) {
	user := dtos.UserDto{
		Email:     normalizeEmail(req.Email),
		Username:  strings.TrimSpace(req.Username),
		Names:     strings.TrimSpace(req.Names),
		LastNames: strings.TrimSpace(req.LastNames),
	}
	if err := validateProfile(user); err != nil {
		return nil, err
	}

	password, err := generatePassword()
	if err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.hashCost)
	if err != nil {
		return nil, err
	}
	user.Password = string(hash)
	user.MustChangePassword = true

	created, err := s.repository.CreateUser(ctx, user)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	s.present(created)
	return &dtos.CreatedUserDto{User: *created, Password: password}, nil
}

func (s *Service) UpdateMe(ctx context.Context, req input.UpdateMeRequest) (*dtos.UserDto, error) {
	user, err := s.user(ctx, req.UserID)
	if err != nil {
		return nil, err
	}
	if req.Username != nil {
		user.Username = strings.TrimSpace(*req.Username)
	}
	if req.Names != nil {
		user.Names = strings.TrimSpace(*req.Names)
	}
	if req.LastNames != nil {
		user.LastNames = strings.TrimSpace(*req.LastNames)
	}
	return s.save(ctx, *user)
}

func (s *Service) DeleteUser(ctx context.Context, req input.DeleteUserRequest) error {
	if req.ID == req.ActorID {
		return ErrCannotDeleteSelf
	}
	user, err := s.user(ctx, req.ID)
	if err != nil {
		return err
	}
	manages, err := s.repository.ManagesProjects(ctx, user.ID)
	if err != nil {
		return err
	}
	if manages {
		return ErrManagesProjects
	}
	if err := s.repository.DeleteUser(ctx, user.ID); err != nil {
		return mapRepositoryError(err)
	}

	// The user is gone; failing to clear the cache is logged, not returned.
	if err := s.cache.DeleteUserAccess(ctx, user.ID); err != nil {
		fmt.Println("removing cached access of removed user:", err)
	}
	return nil
}

func (s *Service) ChangePassword(ctx context.Context, req input.ChangePasswordRequest) error {
	user, err := s.user(ctx, req.UserID)
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.CurrentPassword)) != nil {
		return ErrWrongPassword
	}
	if len([]rune(req.NewPassword)) < minPasswordLength {
		return fmt.Errorf("%w: password must be at least %d characters", ErrInvalidInput, minPasswordLength)
	}
	if len(req.NewPassword) > maxPasswordBytes {
		return fmt.Errorf("%w: password must be at most %d bytes", ErrInvalidInput, maxPasswordBytes)
	}
	if req.NewPassword == req.CurrentPassword {
		return fmt.Errorf("%w: new password must be different from the current one", ErrInvalidInput)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), s.hashCost)
	if err != nil {
		return err
	}
	if err := s.repository.SetPassword(ctx, user.ID, string(hash), false); err != nil {
		return mapRepositoryError(err)
	}
	// The cached access carries the must-change flag; drop it so the next
	// request reloads it.
	if err := s.cache.DeleteUserAccess(ctx, user.ID); err != nil {
		fmt.Println("clearing cached access after password change:", err)
	}
	return nil
}

func (s *Service) UploadAvatar(ctx context.Context, req input.UploadAvatarRequest) (*dtos.UserDto, error) {
	if req.Size > MaxAvatarBytes {
		return nil, ErrFileTooLarge
	}
	// Read one byte past the limit so a body larger than its declared size
	// is caught too.
	data, err := io.ReadAll(io.LimitReader(req.File, MaxAvatarBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxAvatarBytes {
		return nil, ErrFileTooLarge
	}
	contentType := http.DetectContentType(data)
	ext, ok := avatarTypes[contentType]
	if len(data) == 0 || !ok {
		return nil, ErrUnsupportedImage
	}

	user, err := s.user(ctx, req.UserID)
	if err != nil {
		return nil, err
	}
	name, err := randomHex(16)
	if err != nil {
		return nil, err
	}
	key := "avatars/" + user.ID + "/" + name + ext

	if err := s.storage.Put(ctx, key, bytes.NewReader(data), int64(len(data)), contentType); err != nil {
		return nil, fmt.Errorf("storing avatar: %w", err)
	}
	if err := s.repository.SetProfilePictureKey(ctx, user.ID, key); err != nil {
		if delErr := s.storage.Delete(ctx, key); delErr != nil {
			fmt.Println("removing unsaved avatar:", delErr)
		}
		return nil, mapRepositoryError(err)
	}
	s.deleteObject(ctx, user.ProfilePictureKey)

	user.ProfilePictureKey = key
	s.present(user)
	return user, nil
}

func (s *Service) GetAvatar(ctx context.Context, req input.GetAvatarRequest) (*commonDtos.FileDto, error) {
	user, err := s.user(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	if user.ProfilePictureKey == "" {
		return nil, ErrAvatarNotFound
	}
	body, err := s.storage.Get(ctx, user.ProfilePictureKey)
	if errors.Is(err, commonInterfaces.ErrObjectNotFound) {
		return nil, ErrAvatarNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("reading avatar: %w", err)
	}

	contentType := "application/octet-stream"
	for t, ext := range avatarTypes {
		if path.Ext(user.ProfilePictureKey) == ext {
			contentType = t
		}
	}
	return &commonDtos.FileDto{Body: body, ContentType: contentType}, nil
}

func (s *Service) DeleteAvatar(ctx context.Context, req input.DeleteAvatarRequest) (*dtos.UserDto, error) {
	user, err := s.user(ctx, req.UserID)
	if err != nil {
		return nil, err
	}
	if err := s.repository.SetProfilePictureKey(ctx, user.ID, ""); err != nil {
		return nil, mapRepositoryError(err)
	}
	s.deleteObject(ctx, user.ProfilePictureKey)

	user.ProfilePictureKey = ""
	s.present(user)
	return user, nil
}

// Replaces the user's roles. Admins can't take the Admin role off their own
// account, so there is always someone left who can manage access.
func (s *Service) SetUserRoles(ctx context.Context, req input.SetUserRolesRequest) (*dtos.UserDto, error) {
	roleIDs, err := uniqueIDs(req.RoleIDs, ErrUnknownRole)
	if err != nil {
		return nil, err
	}
	roles := []dtos.RoleRefDto{}
	if len(roleIDs) > 0 {
		if roles, err = s.repository.FindRoles(ctx, roleIDs); err != nil {
			return nil, err
		}
		if len(roles) != len(roleIDs) {
			return nil, ErrUnknownRole
		}
	}

	user, err := s.user(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	if req.ID == req.ActorID && hasRole(user.Roles, adminRoleName) && !hasRole(roles, adminRoleName) {
		return nil, ErrCannotRemoveOwnAdmin
	}

	if err := s.repository.SetUserRoles(ctx, user.ID, roleIDs); err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := s.cache.DeleteUserAccess(ctx, user.ID); err != nil {
		return nil, fmt.Errorf("clearing cached access: %w", err)
	}
	return s.GetUser(ctx, input.GetUserRequest{ID: user.ID})
}

func (s *Service) ListUserPermissions(ctx context.Context, req input.ListUserPermissionsRequest) ([]dtos.GrantDto, error) {
	if !uuidPattern.MatchString(req.ID) {
		return nil, ErrUserNotFound
	}
	grants, err := s.repository.ListGrants(ctx, req.ID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if grants == nil {
		grants = []dtos.GrantDto{}
	}
	return grants, nil
}

// Personal permissions are always temporary: the expiry is required and must
// be in the future. Granting one the user already has moves its expiry.
func (s *Service) GrantUserPermission(ctx context.Context, req input.GrantUserPermissionRequest) ([]dtos.GrantDto, error) {
	if req.ExpiresAt.IsZero() || !req.ExpiresAt.After(s.now()) {
		return nil, fmt.Errorf("%w: the expiry must be in the future", ErrInvalidInput)
	}
	permissionID, err := s.permissionID(ctx, req.PermissionID)
	if err != nil {
		return nil, err
	}
	user, err := s.user(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	if err := s.repository.UpsertGrant(ctx, user.ID, permissionID, req.ExpiresAt.UTC()); err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := s.cache.DeleteUserAccess(ctx, user.ID); err != nil {
		return nil, fmt.Errorf("clearing cached access: %w", err)
	}
	return s.ListUserPermissions(ctx, input.ListUserPermissionsRequest{ID: user.ID})
}

func (s *Service) RevokeUserPermission(ctx context.Context, req input.RevokeUserPermissionRequest) ([]dtos.GrantDto, error) {
	permissionID := strings.ToLower(strings.TrimSpace(req.PermissionID))
	if !uuidPattern.MatchString(permissionID) {
		return nil, ErrUnknownPermission
	}
	user, err := s.user(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	if err := s.repository.DeleteGrant(ctx, user.ID, permissionID); err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := s.cache.DeleteUserAccess(ctx, user.ID); err != nil {
		return nil, fmt.Errorf("clearing cached access: %w", err)
	}
	return s.ListUserPermissions(ctx, input.ListUserPermissionsRequest{ID: user.ID})
}

func (s *Service) permissionID(ctx context.Context, id string) (string, error) {
	id = strings.ToLower(strings.TrimSpace(id))
	if !uuidPattern.MatchString(id) {
		return "", ErrUnknownPermission
	}
	exists, err := s.repository.PermissionExists(ctx, id)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", ErrUnknownPermission
	}
	return id, nil
}

func uniqueIDs(ids []string, invalid error) ([]string, error) {
	unique := []string{}
	seen := map[string]bool{}
	for _, id := range ids {
		id = strings.ToLower(strings.TrimSpace(id))
		if !uuidPattern.MatchString(id) {
			return nil, invalid
		}
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	return unique, nil
}

func hasRole(roles []dtos.RoleRefDto, name string) bool {
	for _, r := range roles {
		if r.Name == name {
			return true
		}
	}
	return false
}

func (s *Service) user(ctx context.Context, id string) (*dtos.UserDto, error) {
	if !uuidPattern.MatchString(id) {
		return nil, ErrUserNotFound
	}
	user, err := s.repository.GetUser(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	return user, nil
}

func (s *Service) save(ctx context.Context, user dtos.UserDto) (*dtos.UserDto, error) {
	if err := validateProfile(user); err != nil {
		return nil, err
	}
	updated, err := s.repository.UpdateUser(ctx, user)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	s.present(updated)
	return updated, nil
}

func (s *Service) deleteObject(ctx context.Context, key string) {
	if key == "" {
		return
	}
	if err := s.storage.Delete(ctx, key); err != nil {
		fmt.Println("deleting old avatar:", err)
	}
}

// Drops the hash and builds the avatar URL before a user leaves the service.
func (s *Service) present(user *dtos.UserDto) {
	user.Password = ""
	user.ProfilePictureUrl = commonMappers.ToAvatarUrl(user.ID, user.ProfilePictureKey)
}

func validateProfile(user dtos.UserDto) error {
	if addr, err := mail.ParseAddress(user.Email); err != nil || addr.Address != user.Email || addr.Name != "" {
		return fmt.Errorf("%w: enter a valid email address", ErrInvalidInput)
	}
	if !usernamePattern.MatchString(user.Username) {
		return fmt.Errorf("%w: username must be 3 to 32 letters, digits, dots, dashes or underscores", ErrInvalidInput)
	}
	if user.Names == "" || len(user.Names) > 100 {
		return fmt.Errorf("%w: names are required (up to 100 characters)", ErrInvalidInput)
	}
	if user.LastNames == "" || len(user.LastNames) > 100 {
		return fmt.Errorf("%w: last names are required (up to 100 characters)", ErrInvalidInput)
	}
	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func mapRepositoryError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrUserNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "users_email_key":
			return ErrEmailTaken
		case "users_username_key":
			return ErrUsernameTaken
		}
	}
	return err
}

// One character from each class, the rest from all of them, shuffled.
func generatePassword() (string, error) {
	all := strings.Join(passwordClasses, "")
	out := make([]byte, 0, generatedPasswordLength)
	for _, class := range passwordClasses {
		c, err := randomChar(class)
		if err != nil {
			return "", err
		}
		out = append(out, c)
	}
	for len(out) < generatedPasswordLength {
		c, err := randomChar(all)
		if err != nil {
			return "", err
		}
		out = append(out, c)
	}
	for i := len(out) - 1; i > 0; i-- {
		j, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return "", err
		}
		out[i], out[j.Int64()] = out[j.Int64()], out[i]
	}
	return string(out), nil
}

func randomChar(set string) (byte, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(set))))
	if err != nil {
		return 0, err
	}
	return set[n.Int64()], nil
}

func randomHex(bytes int) (string, error) {
	b := make([]byte, bytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
