package handler

import (
	"errors"
	"net/http"

	"wf-server/internal/dto"
	"wf-server/internal/middleware"
	"wf-server/internal/repository"
	"wf-server/internal/service"
	"wf-server/pkg/app"
	"wf-server/pkg/errcode"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthHandler struct {
	authService *service.AuthService
	userRepo    *repository.UserRepo
}

func NewAuthHandler(authService *service.AuthService, userRepo *repository.UserRepo) *AuthHandler {
	return &AuthHandler{authService: authService, userRepo: userRepo}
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

	user, accessToken, refreshToken, err := h.authService.Login(req.Username, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCreds) {
			app.Error(c, http.StatusUnauthorized, errcode.ErrorUnauthorized, "invalid credentials")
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
