package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"raqimetry-app/model/dto"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
)

var (
	ErrNotFound     = errors.New("data tidak ditemukan")
	ErrConflict     = errors.New("data sudah ada atau duplikat (nama/slug sudah digunakan)")
	ErrInvalidInput = errors.New("input atau relasi data tidak valid")
)

func mapDBError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return ErrConflict
		case "23503", "22P02":
			return ErrInvalidInput
		}
	}
	return err
}

type AppRepository interface {
	GetProfile(ctx context.Context) (*dto.Profile, error)
	UpdateProfile(ctx context.Context, p *dto.Profile) error

	ListCategories(ctx context.Context, onlyPublishedCount bool) ([]dto.Category, error)
	GetCategoryByID(ctx context.Context, id string) (*dto.Category, error)
	CreateCategory(ctx context.Context, c *dto.Category) error
	UpdateCategory(ctx context.Context, c *dto.Category) error
	DeleteCategory(ctx context.Context, id string) error

	ListTags(ctx context.Context, onlyPublishedCount bool) ([]dto.Tag, error)
	GetTagByID(ctx context.Context, id string) (*dto.Tag, error)
	CreateTag(ctx context.Context, t *dto.Tag) error
	UpdateTag(ctx context.Context, t *dto.Tag) error
	DeleteTag(ctx context.Context, id string) error

	ListPosts(ctx context.Context, onlyPublished bool, categorySlug, tagSlug string) ([]dto.Post, error)
	GetPostBySlug(ctx context.Context, slug string, onlyPublished bool) (*dto.Post, error)
	GetPostByID(ctx context.Context, id string) (*dto.Post, error)
	CreatePost(ctx context.Context, p *dto.Post, tagIDs []string) error
	UpdatePost(ctx context.Context, p *dto.Post, tagIDs []string, syncTags bool) error
	DeletePost(ctx context.Context, id string) error

	ListPortfolios(ctx context.Context, onlyPublished bool) ([]dto.Portfolio, error)
	GetPortfolioByID(ctx context.Context, id string) (*dto.Portfolio, error)
	CreatePortfolio(ctx context.Context, p *dto.Portfolio) error
	UpdatePortfolio(ctx context.Context, p *dto.Portfolio) error
	DeletePortfolio(ctx context.Context, id string) error
}

type appRepository struct {
	pool *pgxpool.Pool
}

func NewAppRepository(pool *pgxpool.Pool) AppRepository {
	return &appRepository{pool: pool}
}

// --- Profile ---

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
		return nil, mapDBError(err)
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
	return mapDBError(err)
}

// --- Categories ---

func (r *appRepository) ListCategories(ctx context.Context, onlyPublishedCount bool) ([]dto.Category, error) {
	countExpr := "COUNT(p.id)"
	if onlyPublishedCount {
		countExpr = "COUNT(p.id) FILTER (WHERE p.status = 'published')"
	}
	query := fmt.Sprintf(`
		SELECT c.id, c.name, c.slug, c.description, %s AS post_count, c.created_at
		FROM app.categories c
		LEFT JOIN app.posts p ON p.category_id = c.id
		GROUP BY c.id
		ORDER BY c.name ASC
	`, countExpr)

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]dto.Category, 0)
	for rows.Next() {
		var c dto.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.PostCount, &c.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (r *appRepository) GetCategoryByID(ctx context.Context, id string) (*dto.Category, error) {
	var c dto.Category
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, slug, description, created_at
		FROM app.categories
		WHERE id = $1
	`, id).Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.CreatedAt)
	if err != nil {
		return nil, mapDBError(err)
	}
	return &c, nil
}

func (r *appRepository) CreateCategory(ctx context.Context, c *dto.Category) error {
	err := r.pool.QueryRow(ctx, `
		INSERT INTO app.categories (id, name, slug, description)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at
	`, c.ID, c.Name, c.Slug, c.Description).Scan(&c.CreatedAt)
	return mapDBError(err)
}

func (r *appRepository) UpdateCategory(ctx context.Context, c *dto.Category) error {
	err := r.pool.QueryRow(ctx, `
		UPDATE app.categories
		SET name = $2, slug = $3, description = $4
		WHERE id = $1
		RETURNING created_at
	`, c.ID, c.Name, c.Slug, c.Description).Scan(&c.CreatedAt)
	return mapDBError(err)
}

func (r *appRepository) DeleteCategory(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM app.categories WHERE id = $1`, id)
	if err != nil {
		return mapDBError(err)
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Tags ---

func (r *appRepository) ListTags(ctx context.Context, onlyPublishedCount bool) ([]dto.Tag, error) {
	countExpr := "COUNT(p.id)"
	if onlyPublishedCount {
		countExpr = "COUNT(p.id) FILTER (WHERE p.status = 'published')"
	}
	query := fmt.Sprintf(`
		SELECT t.id, t.name, t.slug, %s AS post_count, t.created_at
		FROM app.tags t
		LEFT JOIN app.post_tags pt ON pt.tag_id = t.id
		LEFT JOIN app.posts p ON p.id = pt.post_id
		GROUP BY t.id
		ORDER BY t.name ASC
	`, countExpr)

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]dto.Tag, 0)
	for rows.Next() {
		var t dto.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.PostCount, &t.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, t)
	}
	return items, rows.Err()
}

func (r *appRepository) GetTagByID(ctx context.Context, id string) (*dto.Tag, error) {
	var t dto.Tag
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, slug, created_at
		FROM app.tags
		WHERE id = $1
	`, id).Scan(&t.ID, &t.Name, &t.Slug, &t.CreatedAt)
	if err != nil {
		return nil, mapDBError(err)
	}
	return &t, nil
}

func (r *appRepository) CreateTag(ctx context.Context, t *dto.Tag) error {
	err := r.pool.QueryRow(ctx, `
		INSERT INTO app.tags (id, name, slug)
		VALUES ($1, $2, $3)
		RETURNING created_at
	`, t.ID, t.Name, t.Slug).Scan(&t.CreatedAt)
	return mapDBError(err)
}

func (r *appRepository) UpdateTag(ctx context.Context, t *dto.Tag) error {
	err := r.pool.QueryRow(ctx, `
		UPDATE app.tags
		SET name = $2, slug = $3
		WHERE id = $1
		RETURNING created_at
	`, t.ID, t.Name, t.Slug).Scan(&t.CreatedAt)
	return mapDBError(err)
}

func (r *appRepository) DeleteTag(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM app.tags WHERE id = $1`, id)
	if err != nil {
		return mapDBError(err)
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Posts ---

func (r *appRepository) loadTagsForPosts(ctx context.Context, postIDs []string) (map[string][]dto.Tag, error) {
	result := make(map[string][]dto.Tag, len(postIDs))
	if len(postIDs) == 0 {
		return result, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT pt.post_id, t.id, t.name, t.slug, t.created_at
		FROM app.post_tags pt
		JOIN app.tags t ON t.id = pt.tag_id
		WHERE pt.post_id = ANY($1::uuid[])
		ORDER BY t.name ASC
	`, postIDs)
	if err != nil {
		return nil, mapDBError(err)
	}
	defer rows.Close()

	for rows.Next() {
		var postID string
		var t dto.Tag
		if err := rows.Scan(&postID, &t.ID, &t.Name, &t.Slug, &t.CreatedAt); err != nil {
			return nil, err
		}
		result[postID] = append(result[postID], t)
	}
	return result, rows.Err()
}

func scanPostWithCategory(row pgx.Row) (dto.Post, error) {
	var p dto.Post
	var catID, catName, catSlug, catDesc *string
	var catCreatedAt *time.Time

	err := row.Scan(
		&p.ID, &p.Title, &p.Slug, &p.Excerpt, &p.Content, &p.CoverMediaID,
		&p.CategoryID, &p.AuthorID, &p.Status, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt,
		&catID, &catName, &catSlug, &catDesc, &catCreatedAt,
	)
	if err != nil {
		return p, err
	}
	if catID != nil && catName != nil && catSlug != nil {
		cat := dto.Category{
			ID:   *catID,
			Name: *catName,
			Slug: *catSlug,
		}
		if catDesc != nil {
			cat.Description = *catDesc
		}
		if catCreatedAt != nil {
			cat.CreatedAt = *catCreatedAt
		}
		p.Category = &cat
	}
	p.Tags = make([]dto.Tag, 0)
	return p, nil
}

func (r *appRepository) ListPosts(ctx context.Context, onlyPublished bool, categorySlug, tagSlug string) ([]dto.Post, error) {
	query := `
		SELECT p.id, p.title, p.slug, p.excerpt, p.content, p.cover_media_id,
		       p.category_id, p.author_id, p.status, p.published_at, p.created_at, p.updated_at,
		       c.id, c.name, c.slug, c.description, c.created_at
		FROM app.posts p
		LEFT JOIN app.categories c ON c.id = p.category_id
	`
	conditions := make([]string, 0, 3)
	args := make([]any, 0, 2)
	argIdx := 1

	if onlyPublished {
		conditions = append(conditions, `p.status = 'published'`)
	}
	if categorySlug != "" {
		conditions = append(conditions, fmt.Sprintf(`c.slug = $%d`, argIdx))
		args = append(args, categorySlug)
		argIdx++
	}
	if tagSlug != "" {
		conditions = append(conditions, fmt.Sprintf(`EXISTS (
			SELECT 1
			FROM app.post_tags pt
			JOIN app.tags t ON t.id = pt.tag_id
			WHERE pt.post_id = p.id AND t.slug = $%d
		)`, argIdx))
		args = append(args, tagSlug)
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += ` ORDER BY COALESCE(p.published_at, p.created_at) DESC`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	posts := make([]dto.Post, 0)
	postIDs := make([]string, 0)
	for rows.Next() {
		p, err := scanPostWithCategory(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		posts = append(posts, p)
		postIDs = append(postIDs, p.ID)
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		return nil, rowsErr
	}

	tagsByPost, err := r.loadTagsForPosts(ctx, postIDs)
	if err != nil {
		return nil, err
	}
	for i := range posts {
		if tags, ok := tagsByPost[posts[i].ID]; ok {
			posts[i].Tags = tags
		}
	}

	return posts, nil
}

func (r *appRepository) GetPostBySlug(ctx context.Context, slug string, onlyPublished bool) (*dto.Post, error) {
	query := `
		SELECT p.id, p.title, p.slug, p.excerpt, p.content, p.cover_media_id,
		       p.category_id, p.author_id, p.status, p.published_at, p.created_at, p.updated_at,
		       c.id, c.name, c.slug, c.description, c.created_at
		FROM app.posts p
		LEFT JOIN app.categories c ON c.id = p.category_id
		WHERE p.slug = $1
	`
	if onlyPublished {
		query += ` AND p.status = 'published'`
	}

	p, err := scanPostWithCategory(r.pool.QueryRow(ctx, query, slug))
	if err != nil {
		return nil, mapDBError(err)
	}

	tagsByPost, err := r.loadTagsForPosts(ctx, []string{p.ID})
	if err != nil {
		return nil, err
	}
	if tags, ok := tagsByPost[p.ID]; ok {
		p.Tags = tags
	}
	return &p, nil
}

func (r *appRepository) GetPostByID(ctx context.Context, id string) (*dto.Post, error) {
	query := `
		SELECT p.id, p.title, p.slug, p.excerpt, p.content, p.cover_media_id,
		       p.category_id, p.author_id, p.status, p.published_at, p.created_at, p.updated_at,
		       c.id, c.name, c.slug, c.description, c.created_at
		FROM app.posts p
		LEFT JOIN app.categories c ON c.id = p.category_id
		WHERE p.id = $1
	`
	p, err := scanPostWithCategory(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		return nil, mapDBError(err)
	}

	tagsByPost, err := r.loadTagsForPosts(ctx, []string{p.ID})
	if err != nil {
		return nil, err
	}
	if tags, ok := tagsByPost[p.ID]; ok {
		p.Tags = tags
	}
	return &p, nil
}

func (r *appRepository) CreatePost(ctx context.Context, p *dto.Post, tagIDs []string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	query := `
		INSERT INTO app.posts (id, title, slug, excerpt, content, cover_media_id, category_id, author_id, status, published_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING created_at, updated_at
	`
	if err := tx.QueryRow(ctx, query,
		p.ID, p.Title, p.Slug, p.Excerpt, p.Content, p.CoverMediaID, p.CategoryID, p.AuthorID, p.Status, p.PublishedAt,
	).Scan(&p.CreatedAt, &p.UpdatedAt); err != nil {
		return mapDBError(err)
	}

	for _, tagID := range tagIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO app.post_tags (post_id, tag_id)
			VALUES ($1, $2)
			ON CONFLICT DO NOTHING
		`, p.ID, tagID); err != nil {
			return mapDBError(err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return mapDBError(err)
	}

	hydrated, err := r.GetPostByID(ctx, p.ID)
	if err != nil {
		return err
	}
	*p = *hydrated
	return nil
}

func (r *appRepository) UpdatePost(ctx context.Context, p *dto.Post, tagIDs []string, syncTags bool) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	query := `
		UPDATE app.posts
		SET title = $2, slug = $3, excerpt = $4, content = $5, cover_media_id = $6,
		    category_id = $7, status = $8, published_at = $9, updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at
	`
	if err := tx.QueryRow(ctx, query,
		p.ID, p.Title, p.Slug, p.Excerpt, p.Content, p.CoverMediaID, p.CategoryID, p.Status, p.PublishedAt,
	).Scan(&p.UpdatedAt); err != nil {
		return mapDBError(err)
	}

	if syncTags {
		if _, err := tx.Exec(ctx, `DELETE FROM app.post_tags WHERE post_id = $1`, p.ID); err != nil {
			return mapDBError(err)
		}
		for _, tagID := range tagIDs {
			if _, err := tx.Exec(ctx, `
				INSERT INTO app.post_tags (post_id, tag_id)
				VALUES ($1, $2)
				ON CONFLICT DO NOTHING
			`, p.ID, tagID); err != nil {
				return mapDBError(err)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return mapDBError(err)
	}

	hydrated, err := r.GetPostByID(ctx, p.ID)
	if err != nil {
		return err
	}
	*p = *hydrated
	return nil
}

func (r *appRepository) DeletePost(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM app.posts WHERE id = $1`, id)
	if err != nil {
		return mapDBError(err)
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Portfolios ---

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
		return nil, mapDBError(err)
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
	return mapDBError(r.pool.QueryRow(ctx, query,
		p.ID, p.Title, p.Slug, p.Role, p.ProjectType, p.TechStack,
		p.RepoURL, p.Summary, p.CoverMediaID, p.PDFMediaID, p.SortOrder, p.IsPublished,
	).Scan(&p.CreatedAt, &p.UpdatedAt))
}

func (r *appRepository) UpdatePortfolio(ctx context.Context, p *dto.Portfolio) error {
	query := `
		UPDATE app.portfolios
		SET title = $2, slug = $3, role = $4, project_type = $5, tech_stack = $6, repo_url = $7,
		    summary = $8, cover_media_id = $9, pdf_media_id = $10, sort_order = $11, is_published = $12, updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at
	`
	return mapDBError(r.pool.QueryRow(ctx, query,
		p.ID, p.Title, p.Slug, p.Role, p.ProjectType, p.TechStack, p.RepoURL,
		p.Summary, p.CoverMediaID, p.PDFMediaID, p.SortOrder, p.IsPublished,
	).Scan(&p.UpdatedAt))
}

func (r *appRepository) DeletePortfolio(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM app.portfolios WHERE id = $1`, id)
	if err != nil {
		return mapDBError(err)
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

var Module = fx.Module("repository", fx.Provide(NewAppRepository))