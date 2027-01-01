package middleware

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

const CtxPayloadKey = "payload_key"

func AuthRequired(clients *grpcclient.Clients, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "authorization header Bearer token wajib diisi",
				"code":    http.StatusUnauthorized,
			})
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		ctx, cancel := context.WithTimeout(c.Request.Context(), cfg.GRPCTimeout)
		defer cancel()

		resp, err := clients.Auth.ValidateToken(ctx, &authv1.ValidateTokenRequest{
			AccessToken: token,
		})
		if err != nil || !resp.GetValid() || resp.GetUser() == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "token tidak valid atau sudah kedaluwarsa",
				"code":    http.StatusUnauthorized,
			})
			return
		}

		u := resp.GetUser()
		c.Set(constant.CTX_USER_KEY, &dto.AuthUser{
			ID:       u.Id,
			Email:    u.Email,
			Username: u.Username,
			FullName: u.FullName,
			Role:     u.Role,
		})
		c.Set(CtxPayloadKey, resp.GetPayloadKey())
		c.Next()
	}
}