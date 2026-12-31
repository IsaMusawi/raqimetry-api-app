package dto

import "time"

type Category struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	PostCount   int       `json:"post_count"`
	CreatedAt   time.Time `json:"created_at"`
}

type Tag struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	PostCount int       `json:"post_count"`
	CreatedAt time.Time `json:"created_at"`
}

type Post struct {
	ID           string     `json:"id"`
	Title        string     `json:"title"`
	Slug         string     `json:"slug"`
	Excerpt      string     `json:"excerpt"`
	Content      string     `json:"content"`
	CoverMediaID *string    `json:"cover_media_id,omitempty"`
	CategoryID   *string    `json:"category_id,omitempty"`
	Category     *Category  `json:"category,omitempty"`
	AuthorID     *string    `json:"author_id,omitempty"`
	Status       string     `json:"status"`
	PublishedAt  *time.Time `json:"published_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	Tags         []Tag      `json:"tags"`
	TagIDs       []string   `json:"tag_ids,omitempty"`
}

type PortfolioSection struct {
	ID          string `json:"id"`
	PortfolioID string `json:"portfolio_id"`
	Heading     string `json:"heading"`
	Body        string `json:"body"`
	SortOrder   int    `json:"sort_order"`
}

type Portfolio struct {
	ID           string             `json:"id"`
	Title        string             `json:"title"`
	Slug         string             `json:"slug"`
	Role         string             `json:"role"`
	ProjectType  string             `json:"project_type"`
	TechStack    []string           `json:"tech_stack"`
	RepoURL      string             `json:"repo_url"`
	Summary      string             `json:"summary"`
	CoverMediaID *string            `json:"cover_media_id,omitempty"`
	PDFMediaID   *string            `json:"pdf_media_id,omitempty"`
	SortOrder    int                `json:"sort_order"`
	IsPublished  bool               `json:"is_published"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
	Sections     []PortfolioSection `json:"sections,omitempty"`
}

type Profile struct {
	ID                  string    `json:"id"`
	FullName            string    `json:"full_name"`
	Headline            string    `json:"headline"`
	Location            string    `json:"location"`
	Email               string    `json:"email"`
	Phone               string    `json:"phone"`
	LinkedInURL         string    `json:"linkedin_url"`
	Summary             string    `json:"summary"`
	TechStack           []string  `json:"tech_stack"`
	ArchitectureSummary string    `json:"architecture_summary"`
	CVPDFMediaID        *string   `json:"cv_pdf_media_id,omitempty"`
	PortfolioPDFMediaID *string   `json:"portfolio_pdf_media_id,omitempty"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type AuthUser struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
}

type LoginRequest struct {
	Identifier string `json:"identifier" binding:"required"`
	Password   string `json:"password" binding:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}