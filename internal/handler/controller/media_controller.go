package controller

import (
	"context"
	"errors"
	"io"
	"net/http"

	"raqimetry-app/internal/config"
	"raqimetry-app/internal/grpcclient"
	"raqimetry-app/model/constant"
	"raqimetry-app/model/dto"
	imagev1 "raqimetry-app/proto/image/v1"

	"github.com/gin-gonic/gin"
)

type MediaController struct {
	clients *grpcclient.Clients
	cfg     *config.Config
}

func NewMediaController(clients *grpcclient.Clients, cfg *config.Config) *MediaController {
	return &MediaController{
		clients: clients,
		cfg:     cfg,
	}
}

func (h *MediaController) UploadMedia(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "field file wajib diunggah", "code": http.StatusBadRequest})
		return
	}
	if fileHeader.Size > constant.MAX_UPLOAD_SIZE {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ukuran file maksimal 20MB", "code": http.StatusBadRequest})
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error(), "code": http.StatusInternalServerError})
		return
	}
	defer f.Close()

	u := c.MustGet(constant.CTX_USER_KEY).(*dto.AuthUser)
	fileType := c.PostForm("file_type")
	mimeType := fileHeader.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), h.cfg.GRPCTimeout)
	defer cancel()

	stream, err := h.clients.Image.UploadFile(ctx)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"message": "gagal membuka stream ke api/image", "code": http.StatusBadGateway})
		return
	}

	if err := stream.Send(&imagev1.UploadFileRequest{
		Data: &imagev1.UploadFileRequest_Meta{
			Meta: &imagev1.FileUploadMeta{
				OriginalName: fileHeader.Filename,
				MimeType:     mimeType,
				FileType:     fileType,
				IsPublic:     true,
				UploadedBy:   u.ID,
			},
		},
	}); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"message": err.Error(), "code": http.StatusBadGateway})
		return
	}

	buf := make([]byte, constant.GRPC_CHUNK_SIZE)
	for {
		n, readErr := f.Read(buf)
		if n > 0 {
			if err := stream.Send(&imagev1.UploadFileRequest{
				Data: &imagev1.UploadFileRequest_Chunk{Chunk: buf[:n]},
			}); err != nil {
				c.JSON(http.StatusBadGateway, gin.H{"message": err.Error(), "code": http.StatusBadGateway})
				return
			}
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": readErr.Error(), "code": http.StatusInternalServerError})
			return
		}
	}

	resp, err := stream.CloseAndRecv()
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"message": err.Error(), "code": http.StatusBadGateway})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": resp.File, "code": http.StatusCreated})
}

func (h *MediaController) StreamMedia(c *gin.Context) {
	id := c.Param("id")
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.cfg.GRPCTimeout)
	defer cancel()

	stream, err := h.clients.Image.DownloadFile(ctx, &imagev1.DownloadFileRequest{Id: id})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "media tidak ditemukan", "code": http.StatusNotFound})
		return
	}

	first := true
	for {
		resp, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			if first {
				c.JSON(http.StatusNotFound, gin.H{"message": "media tidak ditemukan", "code": http.StatusNotFound})
			}
			return
		}

		switch payload := resp.Data.(type) {
		case *imagev1.DownloadFileResponse_Meta:
			c.Header("Content-Type", payload.Meta.MimeType)
			c.Header("Content-Disposition", `inline; filename="`+payload.Meta.OriginalName+`"`)
			c.Status(http.StatusOK)
			first = false
		case *imagev1.DownloadFileResponse_Chunk:
			_, _ = c.Writer.Write(payload.Chunk)
			c.Writer.Flush()
		}
	}
}

func (h *MediaController) DeleteMedia(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.cfg.GRPCTimeout)
	defer cancel()

	resp, err := h.clients.Image.DeleteFile(ctx, &imagev1.DeleteFileRequest{Id: c.Param("id")})
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"message": err.Error(), "code": http.StatusBadGateway})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": resp, "code": http.StatusOK})
}