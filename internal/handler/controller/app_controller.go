package controller

import (
	"net/http"
	"strings"

	"raqimetry-app/internal/service"
	"raqimetry-app/internal/utils"
	"raqimetry-app/model/dto"

	"github.com/gin-gonic/gin"
)

type AppController struct {
	svc *service.AppService
}

func FnAppController(svc *service.AppService) *AppController {
	return &AppController{svc: svc}
}

// --- Public Content Handlers ---

func (h *AppController) GetProfile(c *gin.Context) {
	p, err := h.svc.GetProfile(c.Request.Context())
	if err != nil {
		utils.HandleAppError(c, err, "profil belum tersedia")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Code: http.StatusOK, Data: p})
}

func (h *AppController) ListCategories(c *gin.Context) {
	items, err := h.svc.ListCategories(c.Request.Context(), true)
	if err != nil {
		utils.HandleAppError(c, err, "")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Code: http.StatusOK, Data: items})
}

func (h *AppController) ListTags(c *gin.Context) {
	items, err := h.svc.ListTags(c.Request.Context(), true)
	if err != nil {
		utils.HandleAppError(c, err, "")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Code: http.StatusOK, Data: items})
}

// --- Admin Category Handlers ---

func (h *AppController) ListAllCategories(c *gin.Context) {
	items, err := h.svc.ListCategories(c.Request.Context(), false)
	if err != nil {
		utils.HandleAppError(c, err, "")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Code: http.StatusOK, Data: items})
}

func (h *AppController) CreateCategory(c *gin.Context) {
	var req dto.Category
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusBadRequest})
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: "nama kategori wajib diisi", Code: http.StatusBadRequest})
		return
	}
	created, err := h.svc.CreateCategory(c.Request.Context(), &req)
	if err != nil {
		utils.HandleAppError(c, err, "kategori tidak ditemukan")
		return
	}
	c.JSON(http.StatusCreated, dto.ApiResponse{Success: true, Data: created, Message: "kategori berhasil ditambahkan", Code: http.StatusCreated})
}

func (h *AppController) UpdateCategory(c *gin.Context) {
	var req dto.Category
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusBadRequest})
		return
	}
	updated, err := h.svc.UpdateCategory(c.Request.Context(), c.Param("id"), &req)
	if err != nil {
		utils.HandleAppError(c, err, "kategori tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Data: updated, Message: "kategori berhasil diperbarui", Code: http.StatusOK})
}

func (h *AppController) DeleteCategory(c *gin.Context) {
	if err := h.svc.DeleteCategory(c.Request.Context(), c.Param("id")); err != nil {
		utils.HandleAppError(c, err, "kategori tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Message: "kategori berhasil dihapus", Code: http.StatusOK})
}

// --- Admin Tag Handlers ---

func (h *AppController) ListAllTags(c *gin.Context) {
	items, err := h.svc.ListTags(c.Request.Context(), false)
	if err != nil {
		utils.HandleAppError(c, err, "")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Code: http.StatusOK, Data: items})
}

func (h *AppController) CreateTag(c *gin.Context) {
	var req dto.Tag
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusBadRequest})
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: "nama tag wajib diisi", Code: http.StatusBadRequest})
		return
	}
	created, err := h.svc.CreateTag(c.Request.Context(), &req)
	if err != nil {
		utils.HandleAppError(c, err, "tag tidak ditemukan")
		return
	}
	c.JSON(http.StatusCreated, dto.ApiResponse{Success: true, Data: created, Message: "tag berhasil ditambahkan", Code: http.StatusCreated})
}

func (h *AppController) UpdateTag(c *gin.Context) {
	var req dto.Tag
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusBadRequest})
		return
	}
	updated, err := h.svc.UpdateTag(c.Request.Context(), c.Param("id"), &req)
	if err != nil {
		utils.HandleAppError(c, err, "tag tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Data: updated, Message: "tag berhasil diperbarui", Code: http.StatusOK})
}

func (h *AppController) DeleteTag(c *gin.Context) {
	if err := h.svc.DeleteTag(c.Request.Context(), c.Param("id")); err != nil {
		utils.HandleAppError(c, err, "tag tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Message: "tag berhasil dihapus", Code: http.StatusOK})
}

// --- Admin Profile Handler ---

func (h *AppController) UpdateProfile(c *gin.Context) {
	var req dto.Profile
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusBadRequest})
		return
	}

	updated, err := h.svc.UpdateProfile(c.Request.Context(), &req)
	if err != nil {
		utils.HandleAppError(c, err, "profil belum tersedia")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Data: updated, Message: "profile berhasil diperbarui", Code: http.StatusOK})
}