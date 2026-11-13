package handler

import (
	"errors"
	"fmt"
	"log"
	"net/http"

	"wf-server/internal/dto"
	"wf-server/internal/middleware"
	"wf-server/internal/repository"
	"wf-server/internal/service"
	"wf-server/pkg/app"
	"wf-server/pkg/errcode"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthHandler struct {
	authService   *service.AuthService
	userRepo      *repository.UserRepo
	altchaService *service.AltchaService
}

func NewAuthHandler(authService *service.AuthService, userRepo *repository.UserRepo, altchaService *service.AltchaService) *AuthHandler {
	return &AuthHandler{authService: authService, userRepo: userRepo, altchaService: altchaService}
}

// Register godoc
// @Summary      Register new user
// @Description  Create a new user account
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body dto.RegisterRequest true "Registration info"
// @Success      200  {object} app.Response{data=dto.UserResponse}
// @Failure      400  {object} app.Response
// @Failure      409  {object} app.Response
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, err.Error())
		return
	}

	if err := h.checkAltcha(c, req.AltchaPayload); err != nil {
		return
	}

	user, err := h.authService.Register(req.Username, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrUserExists) {
			app.Error(c, http.StatusConflict, errcode.ErrorConflict, "username or email already exists")
			return
		}
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, dto.ToUserResponse(user))
}

// Login godoc
// @Summary      User login
// @Description  Login with username/email and password
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body dto.LoginRequest true "Login credentials"
// @Success      200  {object} app.Response{data=dto.AuthResponse}
// @Failure      400  {object} app.Response
// @Failure      401  {object} app.Response
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, err.Error())
		return
	}

	if err := h.checkAltcha(c, req.AltchaPayload); err != nil {
		return
	}

	user, accessToken, refreshToken, err := h.authService.Login(req.Username, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCreds) {
			app.Error(c, http.StatusUnauthorized, errcode.ErrorUnauthorized, "invalid credentials")
			return
		}
		if errors.Is(err, service.ErrUserBanned) {
			app.Error(c, http.StatusForbidden, errcode.ErrorForbidden, "account is banned")
			return
		}
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, dto.AuthResponse{
		User:         dto.ToUserResponse(user),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}

// Me godoc
// @Summary      Get current user
// @Description  Get the current authenticated user's info
// @Tags         auth
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object} app.Response{data=dto.UserResponse}
// @Failure      401  {object} app.Response
// @Router       /auth/me [get]
func (h *AuthHandler) Me(c *gin.Context) {
	userID := middleware.GetUserID(c)
	user, err := h.authService.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
			return
		}
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, dto.ToUserResponse(user))
}

// UpdateSettings godoc
// @Summary      Update user settings
// @Description  Update current user settings (private_favorites)
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body dto.UpdateSettingsRequest true "Settings"
// @Success      200  {object} app.Response{data=dto.UserResponse}
// @Failure      401  {object} app.Response
// @Router       /auth/settings [patch]
func (h *AuthHandler) UpdateSettings(c *gin.Context) {
	var req dto.UpdateSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, err.Error())
		return
	}

	userID := middleware.GetUserID(c)
	user, err := h.userRepo.FindByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
			return
		}
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	if req.PrivateFavorites != nil {
		user.PrivateFavorites = *req.PrivateFavorites
	}

	if req.PreferredLanguage != nil {
		user.PreferredLanguage = *req.PreferredLanguage
	}

	if err := h.userRepo.Update(user); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, dto.ToUserResponse(user))
}

func (h *AuthHandler) checkAltcha(c *gin.Context, payload string) error {
	log.Printf("[altcha] check — enabled=%t, payloadLen=%d", h.altchaService.Enabled(), len(payload))
	if !h.altchaService.Enabled() {
		return nil
	}
	if payload == "" {
		log.Printf("[altcha] check — empty payload, rejecting")
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, "altcha payload required")
		return fmt.Errorf("missing payload")
	}
	ok, err := h.altchaService.VerifySolution(payload)
	if err != nil || !ok {
		log.Printf("[altcha] check — verify failed: ok=%t, err=%v", ok, err)
		app.Error(c, http.StatusForbidden, errcode.ErrorForbidden, "altcha verification failed")
		return fmt.Errorf("altcha failed")
	}
	log.Printf("[altcha] check — passed")
	return nil
}

func (h *AuthHandler) AltchaStatus(c *gin.Context) {
	app.Success(c, gin.H{"enabled": h.altchaService.Enabled()})
}

func (h *AuthHandler) AltchaChallenge(c *gin.Context) {
	if !h.altchaService.Enabled() {
		app.Success(c, gin.H{"enabled": false})
		return
	}
	challenge, err := h.altchaService.CreateChallenge()
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}
	c.Data(http.StatusOK, "application/json", []byte(challenge))
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid)
		return
	}

	user, err := h.userRepo.FindByID(userID)
	if err != nil {
		app.Error(c, http.StatusNotFound, errcode.ErrorNotFound)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, "old password is incorrect")
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	user.PasswordHash = string(hashed)
	if err := h.userRepo.Update(user); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, nil)
}

func (h *AuthHandler) TurnstileConfig(c *gin.Context) {}
