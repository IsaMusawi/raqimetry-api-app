package repository

import (
	"context"

	"raqimetry-app/internal/utils"
	"raqimetry-app/model/constant"
	"raqimetry-app/model/dto"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PortofolioRepository interface {
	ListPortfolios(ctx context.Context, onlyPublished bool) ([]dto.Portfolio, error)
	GetPortfolioByID(ctx context.Context, id string) (*dto.Portfolio, error)
	CreatePortfolio(ctx context.Context, p *dto.Portfolio) error
	UpdatePortfolio(ctx context.Context, p *dto.Portfolio) error
	DeletePortfolio(ctx context.Context, id string) error
}

type portofolioRepository struct {
	pool *pgxpool.Pool
}

func FnPortofolioRepository(pool *pgxpool.Pool) PortofolioRepository {
	return &portofolioRepository{pool: pool}
}

// --- Portfolios ---

func (r *portofolioRepository) ListPortfolios(ctx context.Context, onlyPublished bool) ([]dto.Portfolio, error) {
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

func (r *portofolioRepository) GetPortfolioByID(ctx context.Context, id string) (*dto.Portfolio, error) {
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
		return nil, utils.MapDBError(err)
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

func (r *portofolioRepository) CreatePortfolio(ctx context.Context, p *dto.Portfolio) error {
	query := `
		INSERT INTO app.portfolios (id, title, slug, role, project_type, tech_stack, repo_url, summary, cover_media_id, pdf_media_id, sort_order, is_published)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING created_at, updated_at
	`
	return utils.MapDBError(r.pool.QueryRow(ctx, query,
		p.ID, p.Title, p.Slug, p.Role, p.ProjectType, p.TechStack,
		p.RepoURL, p.Summary, p.CoverMediaID, p.PDFMediaID, p.SortOrder, p.IsPublished,
	).Scan(&p.CreatedAt, &p.UpdatedAt))
}

func (r *portofolioRepository) UpdatePortfolio(ctx context.Context, p *dto.Portfolio) error {
	query := `
		UPDATE app.portfolios
		SET title = $2, slug = $3, role = $4, project_type = $5, tech_stack = $6, repo_url = $7,
		    summary = $8, cover_media_id = $9, pdf_media_id = $10, sort_order = $11, is_published = $12, updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at
	`
	return utils.MapDBError(r.pool.QueryRow(ctx, query,
		p.ID, p.Title, p.Slug, p.Role, p.ProjectType, p.TechStack, p.RepoURL,
		p.Summary, p.CoverMediaID, p.PDFMediaID, p.SortOrder, p.IsPublished,
	).Scan(&p.UpdatedAt))
}

func (r *portofolioRepository) DeletePortfolio(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM app.portfolios WHERE id = $1`, id)
	if err != nil {
		return utils.MapDBError(err)
	}
	if cmd.RowsAffected() == 0 {
		return constant.ErrNotFound
	}
	return nil
}

// var Module = fx.Module("repository", fx.Provide(NewportofolioRepository))