package controller

import (
	"errors"
	"net/http"
	"strings"

	"raqimetry-app/internal/repository"
	"raqimetry-app/internal/service"
	"raqimetry-app/model/constant"
	"raqimetry-app/model/dto"

	"github.com/gin-gonic/gin"
)

type AppController struct {
	svc *service.AppService
}

func NewAppController(svc *service.AppService) *AppController {
	return &AppController{svc: svc}
}

func handleAppError(c *gin.Context, err error, notFoundMsg string) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": notFoundMsg, "code": http.StatusNotFound})
	case errors.Is(err, repository.ErrConflict):
		c.JSON(http.StatusConflict, gin.H{"message": err.Error(), "code": http.StatusConflict})
	case errors.Is(err, repository.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": http.StatusBadRequest})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
	}
}

// --- Public Content Handlers ---

func (h *AppController) GetProfile(c *gin.Context) {
	p, err := h.svc.GetProfile(c.Request.Context())
	if err != nil {
		handleAppError(c, err, "profil belum tersedia")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p, "code": http.StatusOK})
}

func (h *AppController) ListCategories(c *gin.Context) {
	items, err := h.svc.ListCategories(c.Request.Context(), true)
	if err != nil {
		handleAppError(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "code": http.StatusOK})
}

func (h *AppController) ListTags(c *gin.Context) {
	items, err := h.svc.ListTags(c.Request.Context(), true)
	if err != nil {
		handleAppError(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "code": http.StatusOK})
}

func (h *AppController) ListPublicPosts(c *gin.Context) {
	categorySlug := c.Query("category")
	tagSlug := c.Query("tag")
	items, err := h.svc.ListPosts(c.Request.Context(), true, categorySlug, tagSlug)
	if err != nil {
		handleAppError(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "code": http.StatusOK})
}

func (h *AppController) GetPostBySlug(c *gin.Context) {
	p, err := h.svc.GetPostBySlug(c.Request.Context(), c.Param("slug"), true)
	if err != nil {
		handleAppError(c, err, "artikel tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p, "code": http.StatusOK})
}

func (h *AppController) ListPublicPortfolios(c *gin.Context) {
	items, err := h.svc.ListPortfolios(c.Request.Context(), true)
	if err != nil {
		handleAppError(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "code": http.StatusOK})
}

func (h *AppController) GetPortfolioByID(c *gin.Context) {
	p, err := h.svc.GetPortfolioByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		handleAppError(c, err, "portofolio tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p, "code": http.StatusOK})
}

// --- Admin Category Handlers ---

func (h *AppController) ListAllCategories(c *gin.Context) {
	items, err := h.svc.ListCategories(c.Request.Context(), false)
	if err != nil {
		handleAppError(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "code": http.StatusOK})
}

func (h *AppController) CreateCategory(c *gin.Context) {
	var req dto.Category
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": http.StatusBadRequest})
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "nama kategori wajib diisi", "code": http.StatusBadRequest})
		return
	}
	created, err := h.svc.CreateCategory(c.Request.Context(), &req)
	if err != nil {
		handleAppError(c, err, "kategori tidak ditemukan")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": created, "message": "kategori berhasil ditambahkan", "code": http.StatusCreated})
}

func (h *AppController) UpdateCategory(c *gin.Context) {
	var req dto.Category
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": http.StatusBadRequest})
		return
	}
	updated, err := h.svc.UpdateCategory(c.Request.Context(), c.Param("id"), &req)
	if err != nil {
		handleAppError(c, err, "kategori tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": updated, "message": "kategori berhasil diperbarui", "code": http.StatusOK})
}

func (h *AppController) DeleteCategory(c *gin.Context) {
	if err := h.svc.DeleteCategory(c.Request.Context(), c.Param("id")); err != nil {
		handleAppError(c, err, "kategori tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "kategori berhasil dihapus", "code": http.StatusOK})
}

// --- Admin Tag Handlers ---

func (h *AppController) ListAllTags(c *gin.Context) {
	items, err := h.svc.ListTags(c.Request.Context(), false)
	if err != nil {
		handleAppError(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "code": http.StatusOK})
}

func (h *AppController) CreateTag(c *gin.Context) {
	var req dto.Tag
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": http.StatusBadRequest})
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "nama tag wajib diisi", "code": http.StatusBadRequest})
		return
	}
	created, err := h.svc.CreateTag(c.Request.Context(), &req)
	if err != nil {
		handleAppError(c, err, "tag tidak ditemukan")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": created, "message": "tag berhasil ditambahkan", "code": http.StatusCreated})
}

func (h *AppController) UpdateTag(c *gin.Context) {
	var req dto.Tag
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": http.StatusBadRequest})
		return
	}
	updated, err := h.svc.UpdateTag(c.Request.Context(), c.Param("id"), &req)
	if err != nil {
		handleAppError(c, err, "tag tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": updated, "message": "tag berhasil diperbarui", "code": http.StatusOK})
}

func (h *AppController) DeleteTag(c *gin.Context) {
	if err := h.svc.DeleteTag(c.Request.Context(), c.Param("id")); err != nil {
		handleAppError(c, err, "tag tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "tag berhasil dihapus", "code": http.StatusOK})
}

// --- Admin Blog & Portfolio Handlers ---

func (h *AppController) ListAllPosts(c *gin.Context) {
	items, err := h.svc.ListPosts(c.Request.Context(), false, c.Query("category"), c.Query("tag"))
	if err != nil {
		handleAppError(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "code": http.StatusOK})
}

func (h *AppController) GetPostByID(c *gin.Context) {
	p, err := h.svc.GetPostByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		handleAppError(c, err, "artikel tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p, "code": http.StatusOK})
}

func (h *AppController) CreatePost(c *gin.Context) {
	var p dto.Post
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": http.StatusBadRequest})
		return
	}
	u := c.MustGet(constant.CTX_USER_KEY).(*dto.AuthUser)
	created, err := h.svc.CreatePost(c.Request.Context(), &p, u.ID)
	if err != nil {
		handleAppError(c, err, "artikel tidak ditemukan")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": created, "message": "artikel berhasil ditambahkan", "code": http.StatusCreated})
}

func (h *AppController) UpdatePost(c *gin.Context) {
	var p dto.Post
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": http.StatusBadRequest})
		return
	}
	updated, err := h.svc.UpdatePost(c.Request.Context(), c.Param("id"), &p)
	if err != nil {
		handleAppError(c, err, "artikel tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": updated, "message": "artikel berhasil diperbarui", "code": http.StatusOK})
}

func (h *AppController) DeletePost(c *gin.Context) {
	if err := h.svc.DeletePost(c.Request.Context(), c.Param("id")); err != nil {
		handleAppError(c, err, "artikel tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "artikel berhasil dihapus", "code": http.StatusOK})
}

func (h *AppController) ListAllPortfolios(c *gin.Context) {
	items, err := h.svc.ListPortfolios(c.Request.Context(), false)
	if err != nil {
		handleAppError(c, err, "")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "code": http.StatusOK})
}

func (h *AppController) CreatePortfolio(c *gin.Context) {
	var p dto.Portfolio
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": http.StatusBadRequest})
		return
	}
	created, err := h.svc.CreatePortfolio(c.Request.Context(), &p)
	if err != nil {
		handleAppError(c, err, "portofolio tidak ditemukan")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": created, "message": "portofolio berhasil ditambahkan", "code": http.StatusCreated})
}

func (h *AppController) UpdatePortfolio(c *gin.Context) {
	var p dto.Portfolio
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": http.StatusBadRequest})
		return
	}
	updated, err := h.svc.UpdatePortfolio(c.Request.Context(), c.Param("id"), &p)
	if err != nil {
		handleAppError(c, err, "portofolio tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": updated, "message": "portofolio berhasil diperbarui", "code": http.StatusOK})
}

func (h *AppController) DeletePortfolio(c *gin.Context) {
	if err := h.svc.DeletePortfolio(c.Request.Context(), c.Param("id")); err != nil {
		handleAppError(c, err, "portofolio tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "portofolio berhasil dihapus", "code": http.StatusOK})
}

func (h *AppController) UpdateProfile(c *gin.Context) {
	var req dto.Profile
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": http.StatusBadRequest})
		return
	}

	updated, err := h.svc.UpdateProfile(c.Request.Context(), &req)
	if err != nil {
		handleAppError(c, err, "profil belum tersedia")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": updated, "message": "profile berhasil diperbarui", "code": http.StatusOK})
}