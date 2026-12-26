package controller

import (
	"errors"
	"net/http"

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

// --- Public Content Handlers ---

func (h *AppController) GetProfile(c *gin.Context) {
	p, err := h.svc.GetProfile(c.Request.Context())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "profil belum tersedia", "code": http.StatusNotFound})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p, "code": http.StatusOK})
}

func (h *AppController) ListCategories(c *gin.Context) {
	items, err := h.svc.ListCategories(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "code": http.StatusOK})
}

func (h *AppController) ListTags(c *gin.Context) {
	items, err := h.svc.ListTags(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "code": http.StatusOK})
}

func (h *AppController) ListPublicPosts(c *gin.Context) {
	items, err := h.svc.ListPosts(c.Request.Context(), true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "code": http.StatusOK})
}

func (h *AppController) GetPostBySlug(c *gin.Context) {
	p, err := h.svc.GetPostBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "artikel tidak ditemukan", "code": http.StatusNotFound})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p, "code": http.StatusOK})
}

func (h *AppController) ListPublicPortfolios(c *gin.Context) {
	items, err := h.svc.ListPortfolios(c.Request.Context(), true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "code": http.StatusOK})
}

func (h *AppController) GetPortfolioByID(c *gin.Context) {
	p, err := h.svc.GetPortfolioByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "portofolio tidak ditemukan", "code": http.StatusNotFound})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p, "code": http.StatusOK})
}

// --- Admin Blog & Portfolio Handlers ---

func (h *AppController) ListAllPosts(c *gin.Context) {
	items, err := h.svc.ListPosts(c.Request.Context(), false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "code": http.StatusOK})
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
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": created, "code": http.StatusCreated})
}

func (h *AppController) UpdatePost(c *gin.Context) {
	var p dto.Post
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": http.StatusBadRequest})
		return
	}
	updated, err := h.svc.UpdatePost(c.Request.Context(), c.Param("id"), &p)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "artikel tidak ditemukan", "code": http.StatusNotFound})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": updated, "code": http.StatusOK})
}

func (h *AppController) DeletePost(c *gin.Context) {
	if err := h.svc.DeletePost(c.Request.Context(), c.Param("id")); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "artikel tidak ditemukan", "code": http.StatusNotFound})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "artikel berhasil dihapus", "code": http.StatusOK})
}

func (h *AppController) ListAllPortfolios(c *gin.Context) {
	items, err := h.svc.ListPortfolios(c.Request.Context(), false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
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
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": created, "code": http.StatusCreated})
}

func (h *AppController) UpdatePortfolio(c *gin.Context) {
	var p dto.Portfolio
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error(), "code": http.StatusBadRequest})
		return
	}
	updated, err := h.svc.UpdatePortfolio(c.Request.Context(), c.Param("id"), &p)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "portofolio tidak ditemukan", "code": http.StatusNotFound})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": updated, "code": http.StatusOK})
}

func (h *AppController) DeletePortfolio(c *gin.Context) {
	if err := h.svc.DeletePortfolio(c.Request.Context(), c.Param("id")); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "portofolio tidak ditemukan", "code": http.StatusNotFound})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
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
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": updated, "message": "profile berhasil diperbarui", "code": http.StatusOK})
}