package auth

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo       *Repository
	jwtSecret  []byte
	rtDuration time.Duration
}

func NewService(repo *Repository, jwtSecret string, rtDuration time.Duration) *Service {
	return &Service{
		repo:       repo,
		jwtSecret:  []byte(jwtSecret),
		rtDuration: rtDuration,
	}
}

func (s *Service) GetUserByID(ctx context.Context, userID string) (*User, error) {
	return s.repo.GetUserByID(ctx, userID)
}

func (s *Service) Register(ctx context.Context, email, password string) (*User, error) {
	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	user := &User{Email: email, Password: string(hashed)}
	err := s.repo.CreateUser(ctx, user)
	return user, err
}

func (s *Service) Login(ctx context.Context, email, password string) (string, User, string, error) {
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return "", User{}, "", errors.New("invalid credentials")
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		return "", User{}, "", errors.New("invalid credentials")
	}

	accessToken, _ := s.GenerateAccessToken(user.ID)
	refreshToken, _ := s.GenerateRefreshToken(ctx, user.ID)

	return accessToken, *user, refreshToken, nil
}

func (s *Service) GenerateAccessToken(userID string) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Issuer:    "auth-service",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

// Generate refresh token
func (s *Service) GenerateRefreshToken(ctx context.Context, userID string) (string, error) {
	token := uuid.NewString()
	rt := &RefreshToken{
		Token:     token,
		UserID:    userID,
		ExpiresAt: time.Now().Add(s.rtDuration),
		Revoked:   false,
	}
	err := s.repo.SaveRefreshToken(ctx, rt)
	return token, err
}

func (s *Service) VerifyRefreshToken(ctx context.Context, token string) (string, error) {
	rt, err := s.repo.FindRefreshToken(ctx, token)
	if err != nil {
		return "", errors.New("invalid refresh token")
	}

	if rt.Revoked || time.Now().After(rt.ExpiresAt) {
		return "", errors.New("refresh token expired or revoked")
	}

	return rt.UserID, nil
}
