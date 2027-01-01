package constant

import "errors"

const (
	APP_NAME           = "raqimetry-app"
	ERR_MESSAGE_RESULT = "Internal Server Error"
	PANIC_TITLE        = "[PANIC RECOVERY]"

	POST_STATUS_DRAFT     = "draft"
	POST_STATUS_PUBLISHED = "published"

	CTX_USER_KEY = "auth_user"
	ROLE_ADMIN   = "admin"

	FILE_TYPE_IMAGE        = "image"
	FILE_TYPE_DOCUMENT_PDF = "document_pdf"

	GRPC_CHUNK_SIZE = 32 * 1024        // 32 KB
	MAX_UPLOAD_SIZE = 20 * 1024 * 1024 // 20 MB
)

var (
	ErrNotFound     = errors.New("data tidak ditemukan")
	ErrConflict     = errors.New("data sudah ada atau duplikat (nama/slug sudah digunakan)")
	ErrInvalidInput = errors.New("input atau relasi data tidak valid")
)