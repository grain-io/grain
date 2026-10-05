package service

import (
	"analytics/internal/entity"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserDisabled       = errors.New("user account is disabled")
	ErrInvalidToken       = errors.New("invalid or expired authentication token")
	ErrPermissionDenied   = errors.New("permission denied")
	ErrInvalidRole        = errors.New("invalid role specified")
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *entity.User) error
	GetUserByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	GetUserByEmail(ctx context.Context, email string) (*entity.User, error)
	ListUsers(ctx context.Context) ([]*entity.User, error)
	CountUsers(ctx context.Context) (int64, error)
	UpdateUserRole(ctx context.Context, id uuid.UUID, role entity.RoleName) error
	UpdateUserStatus(ctx context.Context, id uuid.UUID, isActive bool) error
	GetRole(ctx context.Context, name entity.RoleName) (*entity.Role, error)
	ListRoles(ctx context.Context) ([]entity.Role, error)
}

type TokenClaims struct {
	UserID    uuid.UUID       `json:"sub"`
	Email     string          `json:"email"`
	Role      entity.RoleName `json:"role"`
	ExpiresAt int64           `json:"exp"`
}

type UserService struct {
	userRepo  UserRepository
	jwtSecret []byte
	tokenTTL  time.Duration
}

func NewUserService(userRepo UserRepository, secret string, tokenTTL time.Duration) *UserService {
	if secret == "" {
		secret = "default-analytics-rbac-secret-key-change-in-production"
	}
	if tokenTTL <= 0 {
		tokenTTL = 24 * time.Hour
	}
	return &UserService{
		userRepo:  userRepo,
		jwtSecret: []byte(secret),
		tokenTTL:  tokenTTL,
	}
}

func (s *UserService) Register(ctx context.Context, email, password, fullName string, role entity.RoleName) (*entity.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || password == "" {
		return nil, errors.New("email and password are required")
	}

	if role == "" {
		role = entity.RoleViewer
	}

	if _, err := s.userRepo.GetRole(ctx, role); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidRole, role)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	now := time.Now().UTC()
	user := &entity.User{
		ID:        uuid.New(),
		Email:     email,
		Password:  string(hashedPassword),
		FullName:  strings.TrimSpace(fullName),
		Role:      role,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.userRepo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) Login(ctx context.Context, email, password string) (string, *entity.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return "", nil, ErrInvalidCredentials
	}

	if !user.IsActive {
		return "", nil, ErrUserDisabled
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", nil, ErrInvalidCredentials
	}

	token, err := s.generateToken(user)
	if err != nil {
		return "", nil, fmt.Errorf("generate token: %w", err)
	}

	return token, user, nil
}

func (s *UserService) VerifyToken(ctx context.Context, tokenStr string) (*entity.User, error) {
	claims, err := s.parseToken(tokenStr)
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.GetUserByID(ctx, claims.UserID)
	if err != nil {
		return nil, ErrInvalidToken
	}

	if !user.IsActive {
		return nil, ErrUserDisabled
	}

	return user, nil
}

func (s *UserService) HasPermission(ctx context.Context, roleName entity.RoleName, perm entity.Permission) (bool, error) {
	role, err := s.userRepo.GetRole(ctx, roleName)
	if err != nil {
		return false, err
	}
	return entity.HasPermission(*role, perm), nil
}

func (s *UserService) GetUser(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	return s.userRepo.GetUserByID(ctx, id)
}

func (s *UserService) ListUsers(ctx context.Context) ([]*entity.User, error) {
	return s.userRepo.ListUsers(ctx)
}

func (s *UserService) CountUsers(ctx context.Context) (int64, error) {
	return s.userRepo.CountUsers(ctx)
}

func (s *UserService) SetupInitialAdmin(ctx context.Context, email, password, fullName string) (*entity.User, string, error) {
	count, err := s.userRepo.CountUsers(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("count users: %w", err)
	}
	if count > 0 {
		return nil, "", errors.New("initial admin is already configured")
	}

	user, err := s.Register(ctx, email, password, fullName, entity.RoleAdmin)
	if err != nil {
		return nil, "", err
	}

	token, err := s.generateToken(user)
	if err != nil {
		return nil, "", fmt.Errorf("generate token: %w", err)
	}

	return user, token, nil
}

func (s *UserService) UpdateUserRole(ctx context.Context, id uuid.UUID, role entity.RoleName) error {
	if _, err := s.userRepo.GetRole(ctx, role); err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidRole, role)
	}
	return s.userRepo.UpdateUserRole(ctx, id, role)
}

func (s *UserService) UpdateUserStatus(ctx context.Context, id uuid.UUID, isActive bool) error {
	return s.userRepo.UpdateUserStatus(ctx, id, isActive)
}

func (s *UserService) ListRoles(ctx context.Context) ([]entity.Role, error) {
	return s.userRepo.ListRoles(ctx)
}

func (s *UserService) generateToken(user *entity.User) (string, error) {
	claims := TokenClaims{
		UserID:    user.ID,
		Email:     user.Email,
		Role:      user.Role,
		ExpiresAt: time.Now().Add(s.tokenTTL).Unix(),
	}

	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	encodedPayload := base64.RawURLEncoding.EncodeToString(payload)
	sig := s.sign(encodedPayload)
	return fmt.Sprintf("%s.%s", encodedPayload, sig), nil
}

func (s *UserService) parseToken(tokenStr string) (*TokenClaims, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 2 {
		return nil, ErrInvalidToken
	}

	encodedPayload, sig := parts[0], parts[1]
	expectedSig := s.sign(encodedPayload)
	if !hmac.Equal([]byte(sig), []byte(expectedSig)) {
		return nil, ErrInvalidToken
	}

	payload, err := base64.RawURLEncoding.DecodeString(encodedPayload)
	if err != nil {
		return nil, ErrInvalidToken
	}

	var claims TokenClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, ErrInvalidToken
	}

	if time.Now().Unix() > claims.ExpiresAt {
		return nil, ErrInvalidToken
	}

	return &claims, nil
}

func (s *UserService) sign(data string) string {
	mac := hmac.New(sha256.New, s.jwtSecret)
	mac.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
