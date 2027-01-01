package controller

import (
	"net/http"

	"raqimetry-app/internal/service"
	"raqimetry-app/internal/utils"
	"raqimetry-app/model/constant"
	"raqimetry-app/model/dto"

	"github.com/gin-gonic/gin"
)

type BlogController struct {
	blogSvc *service.BlogService
}

func FnBlogController(blogSvc *service.BlogService) *BlogController {
	return &BlogController{
		blogSvc: blogSvc,
	}
}

// --- Admin Blog & Portfolio Handlers ---

func (h *BlogController) ListAllPosts(c *gin.Context) {
	items, err := h.blogSvc.ListPosts(c.Request.Context(), false, c.Query("category"), c.Query("tag"))
	if err != nil {
		utils.HandleAppError(c, err, "")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Code: http.StatusOK, Data: items})
}

func (h *BlogController) GetPostByID(c *gin.Context) {
	p, err := h.blogSvc.GetPostByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		utils.HandleAppError(c, err, "artikel tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Code: http.StatusOK, Data: p})
}

func (h *BlogController) CreatePost(c *gin.Context) {
	var p dto.Post
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusBadRequest})
		return
	}
	u := c.MustGet(constant.CTX_USER_KEY).(*dto.AuthUser)
	created, err := h.blogSvc.CreatePost(c.Request.Context(), &p, u.ID)
	if err != nil {
		utils.HandleAppError(c, err, "artikel tidak ditemukan")
		return
	}
	c.JSON(http.StatusCreated, dto.ApiResponse{Success: true, Data: created, Message: "artikel berhasil ditambahkan", Code: http.StatusCreated})
}

func (h *BlogController) UpdatePost(c *gin.Context) {
	var p dto.Post
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusBadRequest})
		return
	}
	updated, err := h.blogSvc.UpdatePost(c.Request.Context(), c.Param("id"), &p)
	if err != nil {
		utils.HandleAppError(c, err, "artikel tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Data: updated, Message: "artikel berhasil diperbarui", Code: http.StatusOK})
}

func (h *BlogController) DeletePost(c *gin.Context) {
	if err := h.blogSvc.DeletePost(c.Request.Context(), c.Param("id")); err != nil {
		utils.HandleAppError(c, err, "artikel tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Message: "artikel berhasil dihapus", Code: http.StatusOK})
}

func (h *BlogController) ListPublicPosts(c *gin.Context) {
	categorySlug := c.Query("category")
	tagSlug := c.Query("tag")
	items, err := h.blogSvc.ListPosts(c.Request.Context(), true, categorySlug, tagSlug)
	if err != nil {
		utils.HandleAppError(c, err, "")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Code: http.StatusOK, Data: items})
}

func (h *BlogController) GetPostBySlug(c *gin.Context) {
	p, err := h.blogSvc.GetPostBySlug(c.Request.Context(), c.Param("slug"), true)
	if err != nil {
		utils.HandleAppError(c, err, "artikel tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Code: http.StatusOK, Data: p})
}