package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/application/interfaces"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/input"
	output "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/output"
	mappers "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/mappers"
)

type Service struct {
	repository interfaces.AuthRepository
	jwtSecret  string
}

func NewService(jwtSecret string, repository interfaces.AuthRepository) interfaces.AuthInterface {
	return &Service{
		repository: repository,
		jwtSecret:  jwtSecret,
	}
}

func (s *Service) Login(ctx context.Context, req input.LoginRequest) (*output.LoginResponse, error) {
	user, err := s.repository.GetUser(ctx, req.Username)
	if err != nil {
		fmt.Println("Error fetching user", err)
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		fmt.Println("Unauthorized user")
		return nil, err
	}

	accessToken, err := s.generateToken(user, time.Hour*2, "access")
	if err != nil {
		fmt.Println("Error generating AccessToken", err)
	}

	res := mappers.ToLoginResponse(true, "Access Granted", accessToken, user.Username)

	return &res, nil

}

func (s *Service) generateToken(u *dtos.UserDto, duration time.Duration, tokenType string) (string, error) {
	claims := jwt.MapClaims{
		"exp": time.Now().Add(duration).Unix(),
		"iat": time.Now().Unix(),
		"typ": tokenType,
	}

	if tokenType == "access" {
		claims["username"] = u.Username
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}
