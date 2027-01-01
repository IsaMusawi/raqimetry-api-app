package utils

import (
	"errors"
	"net/http"
	"raqimetry-app/model/constant"
	"raqimetry-app/model/dto"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func MapDBError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return constant.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return constant.ErrConflict
		case "23503", "22P02":
			return constant.ErrInvalidInput
		}
	}
	return err
}

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonSlugChars.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func NormalizeOptionalString(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func DedupeStrings(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		if _, exists := seen[trimmed]; exists {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}

func ExtractTagIDs(p *dto.Post) (tagIDs []string, syncTags bool) {
	if p.TagIDs != nil {
		return DedupeStrings(p.TagIDs), true
	}
	if p.Tags != nil {
		ids := make([]string, 0, len(p.Tags))
		for _, t := range p.Tags {
			ids = append(ids, t.ID)
		}
		return DedupeStrings(ids), true
	}
	return nil, false
}

func HandleAppError(c *gin.Context, err error, notFoundMsg string) {
	switch {
	case errors.Is(err, constant.ErrNotFound):
		c.JSON(http.StatusNotFound, dto.ApiResponse{Success: false, Message: notFoundMsg, Code: http.StatusNotFound})
	case errors.Is(err, constant.ErrConflict):
		c.JSON(http.StatusConflict, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusConflict})
	case errors.Is(err, constant.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusBadRequest})
	default:
		c.JSON(http.StatusInternalServerError, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusInternalServerError})
	}
}