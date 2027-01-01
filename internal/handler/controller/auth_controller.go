package controller

import (
	"context"
	"net/http"
	"strings"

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

func FnAuthController(clients *grpcclient.Clients, cfg *config.Config) *AuthController {
	return &AuthController{
		clients: clients,
		cfg:     cfg,
	}
}

func (h *AuthController) parseSameSite() http.SameSite {
	switch strings.ToLower(h.cfg.RefreshCookieSameSite) {
	case "strict":
		return http.SameSiteStrictMode
	case "none":
		return http.SameSiteNoneMode
	default:
		return http.SameSiteLaxMode
	}
}

func (h *AuthController) setRefreshCookie(c *gin.Context, token string) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     h.cfg.RefreshCookieName,
		Value:    token,
		Path:     h.cfg.RefreshCookiePath,
		Domain:   h.cfg.RefreshCookieDomain,
		MaxAge:   h.cfg.RefreshCookieMaxAge,
		HttpOnly: true,
		Secure:   h.cfg.RefreshCookieSecure,
		SameSite: h.parseSameSite(),
	})
}

func (h *AuthController) clearRefreshCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     h.cfg.RefreshCookieName,
		Value:    "",
		Path:     h.cfg.RefreshCookiePath,
		Domain:   h.cfg.RefreshCookieDomain,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cfg.RefreshCookieSecure,
		SameSite: h.parseSameSite(),
	})
}

func (h *AuthController) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusBadRequest})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.cfg.GRPCTimeout)
	defer cancel()

	resp, err := h.clients.Auth.Login(ctx, &authv1.LoginRequest{
		Identifier: req.Identifier,
		Password:   req.Password,
	})
	if err != nil {
		c.JSON(http.StatusUnauthorized, dto.ApiResponse{Success: false, Message: "login gagal: periksa email/username dan password", Code: http.StatusUnauthorized})
		return
	}

	h.setRefreshCookie(c, resp.RefreshToken)
	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"access_token":       resp.AccessToken,
			"token_type":         resp.TokenType,
			"expires_in_seconds": resp.ExpiresInSeconds,
			"user":               resp.User,
			"payload_key":        resp.PayloadKey,
		},
		"code": http.StatusOK,
	})
}

func (h *AuthController) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie(h.cfg.RefreshCookieName)
	if err != nil || refreshToken == "" {
		c.JSON(http.StatusUnauthorized, dto.ApiResponse{Success: false, Message: "refresh token tidak ditemukan", Code: http.StatusUnauthorized})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), h.cfg.GRPCTimeout)
	defer cancel()

	resp, err := h.clients.Auth.RefreshToken(ctx, &authv1.RefreshTokenRequest{
		RefreshToken: refreshToken,
	})
	if err != nil {
		h.clearRefreshCookie(c)
		c.JSON(http.StatusUnauthorized, dto.ApiResponse{Success: false, Message: "refresh token tidak valid", Code: http.StatusUnauthorized})
		return
	}

	h.setRefreshCookie(c, resp.RefreshToken)
	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"access_token":       resp.AccessToken,
			"token_type":         resp.TokenType,
			"expires_in_seconds": resp.ExpiresInSeconds,
			"user":               resp.User,
			"payload_key":        resp.PayloadKey,
		},
		"code": http.StatusOK,
	})
}

func (h *AuthController) Logout(c *gin.Context) {
	refreshToken, _ := c.Cookie(h.cfg.RefreshCookieName)
	h.clearRefreshCookie(c)

	if refreshToken == "" {
		c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Data: gin.H{"success": true, "message": "logout selesai"}, Code: http.StatusOK})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), h.cfg.GRPCTimeout)
	defer cancel()

	resp, err := h.clients.Auth.Logout(ctx, &authv1.LogoutRequest{
		RefreshToken: refreshToken,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusInternalServerError})
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Data: resp, Code: http.StatusOK})
}

func (h *AuthController) Me(c *gin.Context) {
	user, _ := c.Get(constant.CTX_USER_KEY)
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Data: user, Code: http.StatusOK})
}

func (h *AuthController) ChangePassword(c *gin.Context) {
	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusBadRequest})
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
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: "gagal mengubah password: periksa password lama dan minimal 8 karakter", Code: http.StatusBadRequest})
		return
	}

	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Data: resp, Message: resp.Message, Code: http.StatusOK})
}