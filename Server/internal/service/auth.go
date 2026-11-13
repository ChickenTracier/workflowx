package service

import (
	"errors"
	"log"
	"time"

	"wf-server/internal/config"
	"wf-server/internal/model"
	"wf-server/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrUserExists       = errors.New("username or email already exists")
	ErrInvalidCreds     = errors.New("invalid credentials")
	ErrUserNotFound     = errors.New("user not found")
	ErrUserBanned       = errors.New("user is banned")
	ErrEmailNotVerified = errors.New("email not verified")
)

type AuthService struct {
	userRepo      *repository.UserRepo
	jwtCfg        config.JWTConfig
	verifyService *VerifyService
}

func NewAuthService(userRepo *repository.UserRepo, jwtCfg config.JWTConfig, verifyService *VerifyService) *AuthService {
	return &AuthService{userRepo: userRepo, jwtCfg: jwtCfg, verifyService: verifyService}
}

func (s *AuthService) Register(username, email, password string) (*model.User, error) {
	_, err := s.userRepo.FindByUsername(username)
	if err == nil {
		return nil, ErrUserExists
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	_, err = s.userRepo.FindByEmail(email)
	if err == nil {
		return nil, ErrUserExists
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username:      username,
		Email:         email,
		PasswordHash:  string(hash),
		Role:          "user",
		EmailVerified: false,
	}
	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	if err := s.verifyService.SendCode(email, "register"); err != nil {
		log.Printf("failed to send verification code to %s: %v", email, err)
	}

	return user, nil
}

func (s *AuthService) Login(username, password string) (*model.User, string, string, error) {
	user, err := s.userRepo.FindByUsername(username)
	if err != nil {
		user, err = s.userRepo.FindByEmail(username)
		if err != nil {
			return nil, "", "", ErrInvalidCreds
		}
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, "", "", ErrInvalidCreds
	}
	if user.IsBanned {
		return nil, "", "", ErrUserBanned
	}

	accessToken, err := s.generateToken(user.ID, user.Username, s.jwtCfg.AccessTTL)
	if err != nil {
		return nil, "", "", err
	}

	refreshToken, err := s.generateToken(user.ID, user.Username, s.jwtCfg.RefreshTTL)
	if err != nil {
		return nil, "", "", err
	}

	return user, accessToken, refreshToken, nil
}

func (s *AuthService) GetUserByID(id uint) (*model.User, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func (s *AuthService) generateToken(userID uint, username string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtCfg.Secret))
}

func (s *AuthService) ParseToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		return []byte(s.jwtCfg.Secret), nil
	}, jwt.WithLeeway(30*time.Second))
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}
