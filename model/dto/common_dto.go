package dto

type ApiResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Code 	int 		`json:"code"`
	Data    any         `json:"data,omitempty"`  // omit jika nil (saat error atau delete)
	Meta    *Meta       `json:"meta,omitempty"`  // opsional, untuk pagination
	Error   *ErrorInfo  `json:"error,omitempty"` // omit jika sukses
}

// Meta untuk informasi pagination
type Meta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

// ErrorInfo untuk detail error yang aman ditampilkan ke client
type ErrorInfo struct {
	Code    string `json:"code"`              // misal: "VALIDATION_ERROR", "NOT_FOUND"
	Details any    `json:"details,omitempty"` // misal: map field error validasi
}