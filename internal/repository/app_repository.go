package repository

import (
	"context"
	"errors"

	"raqimetry-app/model/dto"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
)

var ErrNotFound = errors.New("data tidak ditemukan")

type AppRepository interface {
	GetProfile(ctx context.Context) (*dto.Profile, error)

	ListCategories(ctx context.Context) ([]dto.Category, error)
	ListTags(ctx context.Context) ([]dto.Tag, error)

	ListPosts(ctx context.Context, onlyPublished bool) ([]dto.Post, error)
	GetPostBySlug(ctx context.Context, slug string) (*dto.Post, error)
	CreatePost(ctx context.Context, p *dto.Post) error
	UpdatePost(ctx context.Context, p *dto.Post) error
	DeletePost(ctx context.Context, id string) error

	ListPortfolios(ctx context.Context, onlyPublished bool) ([]dto.Portfolio, error)
	GetPortfolioByID(ctx context.Context, id string) (*dto.Portfolio, error)
	CreatePortfolio(ctx context.Context, p *dto.Portfolio) error
	UpdatePortfolio(ctx context.Context, p *dto.Portfolio) error
	DeletePortfolio(ctx context.Context, id string) error

	UpdateProfile(ctx context.Context, p *dto.Profile) error
}

type appRepository struct {
	pool *pgxpool.Pool
}

func NewAppRepository(pool *pgxpool.Pool) AppRepository {
	return &appRepository{pool: pool}
}

func (r *appRepository) GetProfile(ctx context.Context) (*dto.Profile, error) {
	query := `
		SELECT id, full_name, headline, location, email, phone, linkedin_url,
		       summary, tech_stack, architecture_summary,
		       cv_pdf_media_id, portfolio_pdf_media_id, updated_at
		FROM app.profile
		LIMIT 1
	`
	var p dto.Profile
	err := r.pool.QueryRow(ctx, query).Scan(
		&p.ID, &p.FullName, &p.Headline, &p.Location, &p.Email, &p.Phone,
		&p.LinkedInURL, &p.Summary, &p.TechStack, &p.ArchitectureSummary,
		&p.CVPDFMediaID, &p.PortfolioPDFMediaID, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if p.TechStack == nil {
		p.TechStack = []string{}
	}
	return &p, nil
}

func (r *appRepository) UpdateProfile(ctx context.Context, p *dto.Profile) error {
	query := `
		UPDATE app.profile
		SET full_name = $2,
		    headline = $3,
		    location = $4,
		    email = $5,
		    phone = $6,
		    linkedin_url = $7,
		    summary = $8,
		    tech_stack = $9,
		    architecture_summary = $10,
		    cv_pdf_media_id = $11,
		    portfolio_pdf_media_id = $12,
		    updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at
	`
	err := r.pool.QueryRow(ctx, query,
		p.ID, p.FullName, p.Headline, p.Location, p.Email, p.Phone,
		p.LinkedInURL, p.Summary, p.TechStack, p.ArchitectureSummary,
		p.CVPDFMediaID, p.PortfolioPDFMediaID,
	).Scan(&p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func (r *appRepository) ListCategories(ctx context.Context) ([]dto.Category, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name, slug, description, created_at FROM app.categories ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]dto.Category, 0)
	for rows.Next() {
		var c dto.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (r *appRepository) ListTags(ctx context.Context) ([]dto.Tag, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name, slug, created_at FROM app.tags ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]dto.Tag, 0)
	for rows.Next() {
		var t dto.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, t)
	}
	return items, rows.Err()
}

func (r *appRepository) ListPosts(ctx context.Context, onlyPublished bool) ([]dto.Post, error) {
	query := `
		SELECT id, title, slug, excerpt, content, cover_media_id, category_id, author_id, status, published_at, created_at, updated_at
		FROM app.posts
	`
	if onlyPublished {
		query += ` WHERE status = 'published'`
	}
	query += ` ORDER BY COALESCE(published_at, created_at) DESC`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	posts := make([]dto.Post, 0)
	for rows.Next() {
		var p dto.Post
		if err := rows.Scan(
			&p.ID, &p.Title, &p.Slug, &p.Excerpt, &p.Content, &p.CoverMediaID,
			&p.CategoryID, &p.AuthorID, &p.Status, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

func (r *appRepository) GetPostBySlug(ctx context.Context, slug string) (*dto.Post, error) {
	query := `
		SELECT id, title, slug, excerpt, content, cover_media_id, category_id, author_id, status, published_at, created_at, updated_at
		FROM app.posts
		WHERE slug = $1
	`
	var p dto.Post
	err := r.pool.QueryRow(ctx, query, slug).Scan(
		&p.ID, &p.Title, &p.Slug, &p.Excerpt, &p.Content, &p.CoverMediaID,
		&p.CategoryID, &p.AuthorID, &p.Status, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *appRepository) CreatePost(ctx context.Context, p *dto.Post) error {
	query := `
		INSERT INTO app.posts (id, title, slug, excerpt, content, cover_media_id, category_id, author_id, status, published_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING created_at, updated_at
	`
	return r.pool.QueryRow(ctx, query,
		p.ID, p.Title, p.Slug, p.Excerpt, p.Content, p.CoverMediaID, p.CategoryID, p.AuthorID, p.Status, p.PublishedAt,
	).Scan(&p.CreatedAt, &p.UpdatedAt)
}

func (r *appRepository) UpdatePost(ctx context.Context, p *dto.Post) error {
	query := `
		UPDATE app.posts
		SET title = $2, slug = $3, excerpt = $4, content = $5, cover_media_id = $6,
		    category_id = $7, status = $8, published_at = $9, updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at
	`
	err := r.pool.QueryRow(ctx, query,
		p.ID, p.Title, p.Slug, p.Excerpt, p.Content, p.CoverMediaID, p.CategoryID, p.Status, p.PublishedAt,
	).Scan(&p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func (r *appRepository) DeletePost(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM app.posts WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *appRepository) ListPortfolios(ctx context.Context, onlyPublished bool) ([]dto.Portfolio, error) {
	query := `
		SELECT id, title, slug, role, project_type, tech_stack, repo_url, summary, cover_media_id, pdf_media_id, sort_order, is_published, created_at, updated_at
		FROM app.portfolios
	`
	if onlyPublished {
		query += ` WHERE is_published = true`
	}
	query += ` ORDER BY sort_order ASC, created_at DESC`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]dto.Portfolio, 0)
	for rows.Next() {
		var p dto.Portfolio
		if err := rows.Scan(
			&p.ID, &p.Title, &p.Slug, &p.Role, &p.ProjectType, &p.TechStack,
			&p.RepoURL, &p.Summary, &p.CoverMediaID, &p.PDFMediaID, &p.SortOrder,
			&p.IsPublished, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (r *appRepository) GetPortfolioByID(ctx context.Context, id string) (*dto.Portfolio, error) {
	query := `
		SELECT id, title, slug, role, project_type, tech_stack, repo_url, summary, cover_media_id, pdf_media_id, sort_order, is_published, created_at, updated_at
		FROM app.portfolios
		WHERE id = $1
	`
	var p dto.Portfolio
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.Title, &p.Slug, &p.Role, &p.ProjectType, &p.TechStack,
		&p.RepoURL, &p.Summary, &p.CoverMediaID, &p.PDFMediaID, &p.SortOrder,
		&p.IsPublished, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	secRows, err := r.pool.Query(ctx, `
		SELECT id, portfolio_id, heading, body, sort_order
		FROM app.portfolio_sections
		WHERE portfolio_id = $1
		ORDER BY sort_order ASC
	`, p.ID)
	if err == nil {
		defer secRows.Close()
		for secRows.Next() {
			var s dto.PortfolioSection
			if err := secRows.Scan(&s.ID, &s.PortfolioID, &s.Heading, &s.Body, &s.SortOrder); err == nil {
				p.Sections = append(p.Sections, s)
			}
		}
	}
	return &p, nil
}

func (r *appRepository) CreatePortfolio(ctx context.Context, p *dto.Portfolio) error {
	query := `
		INSERT INTO app.portfolios (id, title, slug, role, project_type, tech_stack, repo_url, summary, cover_media_id, pdf_media_id, sort_order, is_published)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING created_at, updated_at
	`
	return r.pool.QueryRow(ctx, query,
		p.ID, p.Title, p.Slug, p.Role, p.ProjectType, p.TechStack,
		p.RepoURL, p.Summary, p.CoverMediaID, p.PDFMediaID, p.SortOrder, p.IsPublished,
	).Scan(&p.CreatedAt, &p.UpdatedAt)
}

func (r *appRepository) UpdatePortfolio(ctx context.Context, p *dto.Portfolio) error {
	query := `
		UPDATE app.portfolios
		SET title = $2, slug = $3, role = $4, project_type = $5, tech_stack = $6, repo_url = $7,
		    summary = $8, cover_media_id = $9, pdf_media_id = $10, sort_order = $11, is_published = $12, updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at
	`
	err := r.pool.QueryRow(ctx, query,
		p.ID, p.Title, p.Slug, p.Role, p.ProjectType, p.TechStack, p.RepoURL,
		p.Summary, p.CoverMediaID, p.PDFMediaID, p.SortOrder, p.IsPublished,
	).Scan(&p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func (r *appRepository) DeletePortfolio(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM app.portfolios WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

var Module = fx.Module("repository", fx.Provide(NewAppRepository))