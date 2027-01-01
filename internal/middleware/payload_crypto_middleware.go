package middleware

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"raqimetry-app/internal/config"

	"github.com/gin-gonic/gin"
)

type encryptedEnvelope struct {
	Payload string `json:"payload"`
}

type bufferedResponseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *bufferedResponseWriter) Write(b []byte) (int, error) {
	return w.body.Write(b)
}

func PayloadCrypto(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !cfg.PayloadCryptoEnabled {
			c.Next()
			return
		}

		path := c.Request.URL.Path
		if strings.HasSuffix(path, "/auth/login") ||
			strings.HasSuffix(path, "/auth/logout") ||
			strings.Contains(path, "/media/") {
			c.Next()
			return
		}

		rawKey := c.GetString(CtxPayloadKey)
		if rawKey == "" {
			c.Next()
			return
		}

		key, err := base64.StdEncoding.DecodeString(rawKey)
		if err != nil || len(key) != 32 {
			c.Next()
			return
		}

		// Decrypt incoming JSON payload if present
		ct := c.GetHeader("Content-Type")
		if (c.Request.Method == http.MethodPost || c.Request.Method == http.MethodPut || c.Request.Method == http.MethodPatch) &&
			strings.Contains(ct, "application/json") &&
			c.Request.Body != nil {
			rawBody, err := io.ReadAll(c.Request.Body)
			if err == nil && len(bytes.TrimSpace(rawBody)) > 0 {
				var env encryptedEnvelope
				if err := json.Unmarshal(rawBody, &env); err == nil && env.Payload != "" {
					plain, err := decryptAESGCM(key, env.Payload)
					if err != nil {
						c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
							"message": "gagal mendekripsi payload",
							"code":    http.StatusBadRequest,
						})
						return
					}
					c.Request.Body = io.NopCloser(bytes.NewReader(plain))
					c.Request.ContentLength = int64(len(plain))
				} else {
					c.Request.Body = io.NopCloser(bytes.NewReader(rawBody))
				}
			}
		}

		// Intercept response body to encrypt JSON output
		bw := &bufferedResponseWriter{
			ResponseWriter: c.Writer,
			body:           bytes.NewBuffer(nil),
		}
		c.Writer = bw

		c.Next()

		respBytes := bw.body.Bytes()
		respCT := bw.Header().Get("Content-Type")
		if len(respBytes) == 0 || !strings.Contains(respCT, "application/json") {
			c.Writer = bw.ResponseWriter
			_, _ = c.Writer.Write(respBytes)
			return
		}

		enc, err := encryptAESGCM(key, respBytes)
		if err != nil {
			c.Writer = bw.ResponseWriter
			_, _ = c.Writer.Write(respBytes)
			return
		}

		out, _ := json.Marshal(encryptedEnvelope{Payload: enc})
		c.Writer = bw.ResponseWriter
		c.Writer.Header().Set("X-Payload-Encrypted", "1")
		c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")
		c.Writer.Header().Del("Content-Length")
		_, _ = c.Writer.Write(out)
	}
}

func encryptAESGCM(key, plaintext []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, plaintext, nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

func decryptAESGCM(key []byte, encoded string) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(data) < gcm.NonceSize() {
		return nil, io.ErrUnexpectedEOF
	}
	nonce, ciphertext := data[:gcm.NonceSize()], data[gcm.NonceSize():]
	return gcm.Open(nil, nonce, ciphertext, nil)
}