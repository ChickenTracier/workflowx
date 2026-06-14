package handler

import (
	"errors"
	"net/http"

	"wf-server/internal/dto"
	"wf-server/internal/service"
	"wf-server/pkg/app"
	"wf-server/pkg/errcode"

	"github.com/gin-gonic/gin"
)

type VerifyHandler struct {
	verifyService *service.VerifyService
}

func NewVerifyHandler(verifyService *service.VerifyService) *VerifyHandler {
	return &VerifyHandler{verifyService: verifyService}
}

// VerifyEmail godoc
// @Summary      Verify email with code
// @Description  Verify user email using the 6-digit code sent during registration
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body dto.VerifyEmailRequest true "Verification data"
// @Success      200  {object} app.Response
// @Failure      400  {object} app.Response
// @Router       /auth/verify-email [post]
func (h *VerifyHandler) VerifyEmail(c *gin.Context) {
	var req dto.VerifyEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, err.Error())
		return
	}

	_, err := h.verifyService.VerifyEmail(req.Email, req.Code)
	if err != nil {
		if errors.Is(err, service.ErrVerifyCodeInvalid) || errors.Is(err, service.ErrVerifyCodeExpired) {
			app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, err.Error())
			return
		}
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, nil)
}

// ResendCode godoc
// @Summary      Resend verification code
// @Description  Resend a new verification code to the email address
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body dto.ResendCodeRequest true "Email data"
// @Success      200  {object} app.Response
// @Failure      400  {object} app.Response
// @Router       /auth/resend-code [post]
func (h *VerifyHandler) ResendCode(c *gin.Context) {
	var req dto.ResendCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, err.Error())
		return
	}

	if err := h.verifyService.SendCode(req.Email, req.Type); err != nil {
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, nil)
}

// VerifyByCode godoc
// @Summary      Verify email by code only
// @Description  Verify user email using just the 6-digit code (email is looked up from DB)
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body dto.VerifyCodeRequest true "Verification code"
// @Success      200  {object} app.Response
// @Failure      400  {object} app.Response
// @Router       /auth/verify-code [post]
func (h *VerifyHandler) VerifyByCode(c *gin.Context) {
	var req dto.VerifyCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, err.Error())
		return
	}

	_, err := h.verifyService.VerifyByCode(req.Code)
	if err != nil {
		if errors.Is(err, service.ErrVerifyCodeInvalid) || errors.Is(err, service.ErrVerifyCodeExpired) {
			app.Error(c, http.StatusBadRequest, errcode.ErrorParamInvalid, err.Error())
			return
		}
		app.Error(c, http.StatusInternalServerError, errcode.ErrorInternal)
		return
	}

	app.Success(c, nil)
}
