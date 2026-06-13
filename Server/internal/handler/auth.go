package handler

import (
	"errors"
	"net/http"

	"wf-server/internal/dto"
	"wf-server/internal/middleware"
	"wf-server/internal/service"
	"wf-server/pkg/app"
	"wf-server/pkg/errcode"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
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
// @Router       /api/v1/auth/register [post]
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
// @Router       /api/v1/auth/login [post]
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
// @Router       /api/v1/auth/me [get]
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
