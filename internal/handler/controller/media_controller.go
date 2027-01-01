package controller

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"raqimetry-app/internal/config"
	"raqimetry-app/internal/grpcclient"
	"raqimetry-app/model/constant"
	"raqimetry-app/model/dto"
	imagev1 "raqimetry-app/proto/image/v1"

	"github.com/gin-gonic/gin"
)

var allowedImageMimes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/gif":  true,
	"image/webp": true,
}

type MediaController struct {
	clients *grpcclient.Clients
	cfg     *config.Config
}

func FnMediaController(clients *grpcclient.Clients, cfg *config.Config) *MediaController {
	return &MediaController{
		clients: clients,
		cfg:     cfg,
	}
}

func (h *MediaController) UploadMedia(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: "field file wajib diunggah", Code: http.StatusBadRequest})
		return
	}
	if fileHeader.Size <= 0 {
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: "file kosong", Code: http.StatusBadRequest})
		return
	}
	if fileHeader.Size > constant.MAX_UPLOAD_SIZE {
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: "ukuran file maksimal 20MB", Code: http.StatusBadRequest})
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusInternalServerError})
		return
	}
	defer f.Close()

	// Baca maks 512 byte pertama untuk mendeteksi MIME type aktual
	head := make([]byte, 512)
	headN, headErr := io.ReadFull(f, head)
	if headErr != nil && !errors.Is(headErr, io.EOF) && !errors.Is(headErr, io.ErrUnexpectedEOF) {
		c.JSON(http.StatusInternalServerError, dto.ApiResponse{Success: false, Message: headErr.Error(), Code: http.StatusInternalServerError})
		return
	}
	head = head[:headN]
	if len(head) == 0 {
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: "file kosong", Code: http.StatusBadRequest})
		return
	}

	detectedMime := http.DetectContentType(head)
	if semi := strings.Index(detectedMime, ";"); semi != -1 {
		detectedMime = strings.TrimSpace(detectedMime[:semi])
	}
	if detectedMime != "application/pdf" && bytes.HasPrefix(bytes.TrimSpace(head), []byte("%PDF-")) {
		detectedMime = "application/pdf"
	}

	fileType := strings.TrimSpace(c.PostForm("file_type"))
	if fileType == "" {
		if allowedImageMimes[detectedMime] {
			fileType = constant.FILE_TYPE_IMAGE
		} else if detectedMime == "application/pdf" {
			fileType = constant.FILE_TYPE_DOCUMENT_PDF
		} else {
			c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: "tipe file tidak didukung (hanya JPG, PNG, GIF, WebP, atau PDF)", Code: http.StatusBadRequest})
			return
		}
	}

	switch fileType {
	case constant.FILE_TYPE_IMAGE:
		if !allowedImageMimes[detectedMime] {
			c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: "format gambar tidak didukung (gunakan JPG, PNG, GIF, atau WebP)", Code: http.StatusBadRequest})
			return
		}
	case constant.FILE_TYPE_DOCUMENT_PDF:
		if detectedMime != "application/pdf" {
			c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: "file dokumen harus berformat PDF valid", Code: http.StatusBadRequest})
			return
		}
	default:
		c.JSON(http.StatusBadRequest, dto.ApiResponse{Success: false, Message: "file_type harus 'image' atau 'document_pdf'", Code: http.StatusBadRequest})
		return
	}

	u := c.MustGet(constant.CTX_USER_KEY).(*dto.AuthUser)

	ctx, cancel := context.WithTimeout(c.Request.Context(), h.cfg.GRPCTimeout)
	defer cancel()

	stream, err := h.clients.Image.UploadFile(ctx)
	if err != nil {
		c.JSON(http.StatusBadGateway, dto.ApiResponse{Success: false, Message: "gagal membuka stream ke api/image", Code: http.StatusBadGateway})
		return
	}

	if err := stream.Send(&imagev1.UploadFileRequest{
		Data: &imagev1.UploadFileRequest_Meta{
			Meta: &imagev1.FileUploadMeta{
				OriginalName: filepath.Base(fileHeader.Filename),
				MimeType:     detectedMime,
				FileType:     fileType,
				IsPublic:     true,
				UploadedBy:   u.ID,
			},
		},
	}); err != nil {
		c.JSON(http.StatusBadGateway, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusBadGateway})
		return
	}

	// Kirim 512 byte pertama yang sudah dibaca untuk sniffing
	if err := stream.Send(&imagev1.UploadFileRequest{
		Data: &imagev1.UploadFileRequest_Chunk{Chunk: head},
	}); err != nil {
		c.JSON(http.StatusBadGateway, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusBadGateway})
		return
	}

	if !errors.Is(headErr, io.EOF) && !errors.Is(headErr, io.ErrUnexpectedEOF) {
		buf := make([]byte, constant.GRPC_CHUNK_SIZE)
		for {
			n, readErr := f.Read(buf)
			if n > 0 {
				if err := stream.Send(&imagev1.UploadFileRequest{
					Data: &imagev1.UploadFileRequest_Chunk{Chunk: buf[:n]},
				}); err != nil {
					c.JSON(http.StatusBadGateway, dto.ApiResponse{Message: err.Error(), Code: http.StatusBadGateway})
					return
				}
			}
			if errors.Is(readErr, io.EOF) {
				break
			}
			if readErr != nil {
				c.JSON(http.StatusInternalServerError, dto.ApiResponse{Success: false, Message: readErr.Error(), Code: http.StatusInternalServerError})
				return
			}
		}
	}

	resp, err := stream.CloseAndRecv()
	if err != nil {
		c.JSON(http.StatusBadGateway, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusBadGateway})
		return
	}

	c.JSON(http.StatusCreated, dto.ApiResponse{Success: true, Data: resp.File, Message: "file berhasil diunggah", Code: http.StatusCreated})
}

func (h *MediaController) StreamMedia(c *gin.Context) {
	id := c.Param("id")
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.cfg.GRPCTimeout)
	defer cancel()

	stream, err := h.clients.Image.DownloadFile(ctx, &imagev1.DownloadFileRequest{Id: id})
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ApiResponse{Success: false, Message: "media tidak ditemukan", Code: http.StatusNotFound})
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
				c.JSON(http.StatusNotFound, dto.ApiResponse{Success: false, Message: "media tidak ditemukan", Code: http.StatusNotFound})
			}
			return
		}

		switch payload := resp.Data.(type) {
		case *imagev1.DownloadFileResponse_Meta:
			disp := mime.FormatMediaType("inline", map[string]string{
				"filename": filepath.Base(payload.Meta.OriginalName),
			})
			if disp == "" {
				disp = "inline"
			}
			c.Header("Content-Type", payload.Meta.MimeType)
			c.Header("Content-Disposition", disp)
			c.Header("X-Content-Type-Options", "nosniff")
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
		c.JSON(http.StatusBadGateway, dto.ApiResponse{Success: false, Message: err.Error(), Code: http.StatusBadGateway})
		return
	}
	c.JSON(http.StatusOK, dto.ApiResponse{Success: true, Data: resp, Code: http.StatusOK})
}