package controller

import (
	"net/http"

	"raqimetry-app/internal/service"
	"raqimetry-app/internal/utils"
	"raqimetry-app/model/dto"

	"github.com/gin-gonic/gin"
)

type PortofolioController struct {
	portofolioSvc *service.PortofolioService
}

func FnPortofolioController(portofolioSvc *service.PortofolioService) *PortofolioController {
	return &PortofolioController{
		portofolioSvc: portofolioSvc,
	}
}

func (h *PortofolioController) ListAllPortfolios(c *gin.Context) {
	items, err := h.portofolioSvc.ListPortfolios(c.Request.Context(), false)
	if err != nil {
		utils.HandleAppError(c, err, "")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Data: items, Code: http.StatusOK})
}

func (h *PortofolioController) CreatePortfolio(c *gin.Context) {
	var p dto.Portfolio
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusBadRequest})
		return
	}
	created, err := h.portofolioSvc.CreatePortfolio(c.Request.Context(), &p)
	if err != nil {
		utils.HandleAppError(c, err, "portofolio tidak ditemukan")
		return
	}
	c.JSON(http.StatusCreated, dto.ApiResponse{Success: true, Data: created, Message: "portofolio berhasil ditambahkan", Code: http.StatusCreated})
}

func (h *PortofolioController) UpdatePortfolio(c *gin.Context) {
	var p dto.Portfolio
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusBadRequest})
		return
	}
	updated, err := h.portofolioSvc.UpdatePortfolio(c.Request.Context(), c.Param("id"), &p)
	if err != nil {
		utils.HandleAppError(c, err, "portofolio tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Data: updated, Message: "portofolio berhasil diperbarui", Code: http.StatusOK})
}

func (h *PortofolioController) DeletePortfolio(c *gin.Context) {
	if err := h.portofolioSvc.DeletePortfolio(c.Request.Context(), c.Param("id")); err != nil {
		utils.HandleAppError(c, err, "portofolio tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Message: "portofolio berhasil dihapus", Code: http.StatusOK})
}

func (h *PortofolioController) ListPublicPortfolios(c *gin.Context) {
	items, err := h.portofolioSvc.ListPortfolios(c.Request.Context(), true)
	if err != nil {
		utils.HandleAppError(c, err, "")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Code: http.StatusOK, Data: items})
}

func (h *PortofolioController) GetPortfolioByID(c *gin.Context) {
	p, err := h.portofolioSvc.GetPortfolioByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		utils.HandleAppError(c, err, "portofolio tidak ditemukan")
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Code: http.StatusOK, Data: p})
}