package repository

import (
	"context"
	"fmt"

	"raqimetry-app/internal/utils"
	"raqimetry-app/model/constant"
	"raqimetry-app/model/dto"

	"github.com/jackc/pgx/v5/pgxpool"
)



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
}

type appRepository struct {
	pool *pgxpool.Pool
}

func FnAppRepository(pool *pgxpool.Pool) AppRepository {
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
		return nil, utils.MapDBError(err)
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
	return utils.MapDBError(err)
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
		return nil, utils.MapDBError(err)
	}
	return &c, nil
}

func (r *appRepository) CreateCategory(ctx context.Context, c *dto.Category) error {
	err := r.pool.QueryRow(ctx, `
		INSERT INTO app.categories (id, name, slug, description)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at
	`, c.ID, c.Name, c.Slug, c.Description).Scan(&c.CreatedAt)
	return utils.MapDBError(err)
}

func (r *appRepository) UpdateCategory(ctx context.Context, c *dto.Category) error {
	err := r.pool.QueryRow(ctx, `
		UPDATE app.categories
		SET name = $2, slug = $3, description = $4
		WHERE id = $1
		RETURNING created_at
	`, c.ID, c.Name, c.Slug, c.Description).Scan(&c.CreatedAt)
	return utils.MapDBError(err)
}

func (r *appRepository) DeleteCategory(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM app.categories WHERE id = $1`, id)
	if err != nil {
		return utils.MapDBError(err)
	}
	if cmd.RowsAffected() == 0 {
		return constant.ErrNotFound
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
		return nil, utils.MapDBError(err)
	}
	return &t, nil
}

func (r *appRepository) CreateTag(ctx context.Context, t *dto.Tag) error {
	err := r.pool.QueryRow(ctx, `
		INSERT INTO app.tags (id, name, slug)
		VALUES ($1, $2, $3)
		RETURNING created_at
	`, t.ID, t.Name, t.Slug).Scan(&t.CreatedAt)
	return utils.MapDBError(err)
}

func (r *appRepository) UpdateTag(ctx context.Context, t *dto.Tag) error {
	err := r.pool.QueryRow(ctx, `
		UPDATE app.tags
		SET name = $2, slug = $3
		WHERE id = $1
		RETURNING created_at
	`, t.ID, t.Name, t.Slug).Scan(&t.CreatedAt)
	return utils.MapDBError(err)
}

func (r *appRepository) DeleteTag(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM app.tags WHERE id = $1`, id)
	if err != nil {
		return utils.MapDBError(err)
	}
	if cmd.RowsAffected() == 0 {
		return constant.ErrNotFound
	}
	return nil
}