package controller

import (
	"context"
	"net/http"

	"raqimetry-app/internal/config"
	"raqimetry-app/internal/grpcclient"
	"raqimetry-app/model/constant"
	"raqimetry-app/model/dto"
	authv1 "raqimetry-app/proto/auth/v1"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	clients *grpcclient.Clients
	cfg     *config.Config
}

func NewAuthController(clients *grpcclient.Clients, cfg *config.Config) *AuthController {
	return &AuthController{
		clients: clients,
		cfg:     cfg,
	}
}

func (h *AuthController) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": http.StatusBadRequest})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.cfg.GRPCTimeout)
	defer cancel()

	resp, err := h.clients.Auth.Login(ctx, &authv1.LoginRequest{
		Identifier: req.Identifier,
		Password:   req.Password,
	})
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "login gagal: periksa email/username dan password", "code": http.StatusUnauthorized})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": resp, "code": http.StatusOK})
}

func (h *AuthController) Refresh(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": http.StatusBadRequest})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.cfg.GRPCTimeout)
	defer cancel()

	resp, err := h.clients.Auth.RefreshToken(ctx, &authv1.RefreshTokenRequest{
		RefreshToken: req.RefreshToken,
	})
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "refresh token tidak valid", "code": http.StatusUnauthorized})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": resp, "code": http.StatusOK})
}

func (h *AuthController) Logout(c *gin.Context) {
	var req dto.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": http.StatusBadRequest})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.cfg.GRPCTimeout)
	defer cancel()

	resp, err := h.clients.Auth.Logout(ctx, &authv1.LogoutRequest{
		RefreshToken: req.RefreshToken,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": resp, "code": http.StatusOK})
}

func (h *AuthController) Me(c *gin.Context) {
	user, _ := c.Get(constant.CTX_USER_KEY)
	c.JSON(http.StatusOK, gin.H{"data": user, "code": http.StatusOK})
}

func (h *AuthController) ChangePassword(c *gin.Context) {
	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": http.StatusBadRequest})
		return
	}

	u := c.MustGet(constant.CTX_USER_KEY).(*dto.AuthUser)

	ctx, cancel := context.WithTimeout(c.Request.Context(), h.cfg.GRPCTimeout)
	defer cancel()

	resp, err := h.clients.Auth.ChangePassword(ctx, &authv1.ChangePasswordRequest{
		UserId:      u.ID,
		OldPassword: req.OldPassword,
		NewPassword: req.NewPassword,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "gagal mengubah password: periksa password lama dan minimal 8 karakter", "code": http.StatusBadRequest})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp, "message": resp.Message, "code": http.StatusOK})
}