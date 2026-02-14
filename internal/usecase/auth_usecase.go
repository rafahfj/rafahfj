package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rafahfj/laundryku-backend/internal/domain/entity"
	"github.com/rafahfj/laundryku-backend/internal/domain/repository"
	"github.com/rafahfj/laundryku-backend/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

type AuthUsecase struct {
	userRepo         repository.UserRepository
	tenantRepo       repository.TenantRepository
	refreshTokenRepo repository.RefreshTokenRepository
	planRepo         repository.PlanRepository
	subscriptionRepo repository.SubscriptionRepository
	jwtManager       *jwt.JWTManager
}

func NewAuthUsecase(
	userRepo repository.UserRepository,
	tenantRepo repository.TenantRepository,
	refreshTokenRepo repository.RefreshTokenRepository,
	planRepo repository.PlanRepository,
	subscriptionRepo repository.SubscriptionRepository,
	jwtManager *jwt.JWTManager,
) *AuthUsecase {
	return &AuthUsecase{
		userRepo:         userRepo,
		tenantRepo:       tenantRepo,
		refreshTokenRepo: refreshTokenRepo,
		planRepo:         planRepo,
		subscriptionRepo: subscriptionRepo,
		jwtManager:       jwtManager,
	}
}

type RegisterRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	FullName   string `json:"full_name"`
	TenantName string `json:"tenant_name"`
}

type RegisterResponse struct {
	User         *entity.User         `json:"user"`
	Tenant       *entity.Tenant       `json:"tenant"`
	Subscription *SubscriptionInfo    `json:"subscription"`
	Tokens       *TokenPair           `json:"tokens"`
}

type SubscriptionInfo struct {
	Plan           string `json:"plan"`
	Status         string `json:"status"`
	TrialAvailable bool   `json:"trial_available"`
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

func (u *AuthUsecase) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
	// Validate input
	if req.Email == "" || req.Password == "" || req.FullName == "" || req.TenantName == "" {
		return nil, fmt.Errorf("all fields are required")
	}

	// Check if email already exists
	existingUser, _ := u.userRepo.GetByEmail(ctx, req.Email)
	if existingUser != nil {
		return nil, fmt.Errorf("email already registered")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create tenant first
	tenant := &entity.Tenant{
		ID:        uuid.New(),
		Name:      req.TenantName,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := u.tenantRepo.Create(ctx, tenant); err != nil {
		return nil, fmt.Errorf("failed to create tenant: %w", err)
	}

	// Create user (owner)
	user := &entity.User{
		ID:           uuid.New(),
		TenantID:     tenant.ID,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		FullName:     req.FullName,
		Role:         entity.RoleOwner,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Set owner_id in tenant
	if err := u.tenantRepo.SetOwner(ctx, tenant.ID, user.ID); err != nil {
		return nil, fmt.Errorf("failed to set tenant owner: %w", err)
	}

	// Get FREE plan
	freePlan, err := u.planRepo.GetByCode(ctx, entity.PlanFree)
	if err != nil {
		return nil, fmt.Errorf("failed to get free plan: %w", err)
	}

	// Create FREE subscription
	subscription := &entity.Subscription{
		ID:          uuid.New(),
		TenantID:    tenant.ID,
		PlanID:      freePlan.ID,
		Status:      entity.StatusActive,
		StartedAt:   time.Now(),
		TrialUsed:   false,
		AutoRenewing: false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := u.subscriptionRepo.Create(ctx, subscription); err != nil {
		return nil, fmt.Errorf("failed to create subscription: %w", err)
	}

	// Generate tokens
	accessToken, err := u.jwtManager.GenerateAccessToken(user.ID, user.TenantID, user.Email, string(user.Role))
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := u.jwtManager.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store refresh token
	tokenHash := hashString(refreshToken)
	refreshTokenEntity := &entity.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(720 * time.Hour), // 30 days
		IsRevoked: false,
		CreatedAt: time.Now(),
	}

	if err := u.refreshTokenRepo.Create(ctx, refreshTokenEntity); err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	// Remove password hash from response
	user.PasswordHash = ""

	return &RegisterResponse{
		User:   user,
		Tenant: tenant,
		Subscription: &SubscriptionInfo{
			Plan:           string(freePlan.Code),
			Status:         string(subscription.Status),
			TrialAvailable: !subscription.TrialUsed,
		},
		Tokens: &TokenPair{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			ExpiresIn:    900, // 15 minutes
		},
	}, nil
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	User   *entity.User `json:"user"`
	Tokens *TokenPair   `json:"tokens"`
}

func (u *AuthUsecase) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	// Get user by email
	user, err := u.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, fmt.Errorf("account is deactivated")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	// Generate tokens
	accessToken, err := u.jwtManager.GenerateAccessToken(user.ID, user.TenantID, user.Email, string(user.Role))
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := u.jwtManager.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store refresh token
	tokenHash := hashString(refreshToken)
	refreshTokenEntity := &entity.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(720 * time.Hour),
		IsRevoked: false,
		CreatedAt: time.Now(),
	}

	if err := u.refreshTokenRepo.Create(ctx, refreshTokenEntity); err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	// Remove password hash from response
	user.PasswordHash = ""

	return &LoginResponse{
		User: user,
		Tokens: &TokenPair{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			ExpiresIn:    900,
		},
	}, nil
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (u *AuthUsecase) RefreshToken(ctx context.Context, req *RefreshTokenRequest) (*TokenPair, error) {
	// Validate refresh token
	userID, err := u.jwtManager.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token")
	}

	// Check if token exists and not revoked
	tokenHash := hashString(req.RefreshToken)
	storedToken, err := u.refreshTokenRepo.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token")
	}

	if storedToken.IsRevoked {
		return nil, fmt.Errorf("refresh token has been revoked")
	}

	if time.Now().After(storedToken.ExpiresAt) {
		return nil, fmt.Errorf("refresh token has expired")
	}

	// Get user
	user, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	if !user.IsActive {
		return nil, fmt.Errorf("account is deactivated")
	}

	// Generate new access token
	accessToken, err := u.jwtManager.GenerateAccessToken(user.ID, user.TenantID, user.Email, string(user.Role))
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: req.RefreshToken,
		ExpiresIn:    900,
	}, nil
}

func (u *AuthUsecase) Logout(ctx context.Context, refreshToken string) error {
	tokenHash := hashString(refreshToken)
	return u.refreshTokenRepo.RevokeByTokenHash(ctx, tokenHash)
}

func hashString(s string) string {
	hash := sha256.Sum256([]byte(s))
	return hex.EncodeToString(hash[:])
}
