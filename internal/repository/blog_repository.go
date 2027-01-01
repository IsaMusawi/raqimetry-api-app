package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"raqimetry-app/internal/utils"
	"raqimetry-app/model/constant"
	"raqimetry-app/model/dto"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)


type BlogRepository interface {
	ListPosts(ctx context.Context, onlyPublished bool, categorySlug, tagSlug string) ([]dto.Post, error)
	GetPostBySlug(ctx context.Context, slug string, onlyPublished bool) (*dto.Post, error)
	GetPostByID(ctx context.Context, id string) (*dto.Post, error)
	CreatePost(ctx context.Context, p *dto.Post, tagIDs []string) error
	UpdatePost(ctx context.Context, p *dto.Post, tagIDs []string, syncTags bool) error
	DeletePost(ctx context.Context, id string) error
}

type blogRepository struct {
	pool *pgxpool.Pool
}

func FnBlogRepository(pool *pgxpool.Pool) BlogRepository {
	return &blogRepository{pool: pool}
}

func (r *blogRepository) loadTagsForPosts(ctx context.Context, postIDs []string) (map[string][]dto.Tag, error) {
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
		return nil, utils.MapDBError(err)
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

func (r *blogRepository) scanPostWithCategory(row pgx.Row) (dto.Post, error) {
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

func (r *blogRepository) ListPosts(ctx context.Context, onlyPublished bool, categorySlug, tagSlug string) ([]dto.Post, error) {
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
		p, err := r.scanPostWithCategory(rows)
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

func (r *blogRepository) GetPostBySlug(ctx context.Context, slug string, onlyPublished bool) (*dto.Post, error) {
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

	p, err := r.scanPostWithCategory(r.pool.QueryRow(ctx, query, slug))
	if err != nil {
		return nil, utils.MapDBError(err)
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

func (r *blogRepository) GetPostByID(ctx context.Context, id string) (*dto.Post, error) {
	query := `
		SELECT p.id, p.title, p.slug, p.excerpt, p.content, p.cover_media_id,
		       p.category_id, p.author_id, p.status, p.published_at, p.created_at, p.updated_at,
		       c.id, c.name, c.slug, c.description, c.created_at
		FROM app.posts p
		LEFT JOIN app.categories c ON c.id = p.category_id
		WHERE p.id = $1
	`
	p, err := r.scanPostWithCategory(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		return nil, utils.MapDBError(err)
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

func (r *blogRepository) CreatePost(ctx context.Context, p *dto.Post, tagIDs []string) error {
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
		return utils.MapDBError(err)
	}

	for _, tagID := range tagIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO app.post_tags (post_id, tag_id)
			VALUES ($1, $2)
			ON CONFLICT DO NOTHING
		`, p.ID, tagID); err != nil {
			return utils.MapDBError(err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return utils.MapDBError(err)
	}

	hydrated, err := r.GetPostByID(ctx, p.ID)
	if err != nil {
		return err
	}
	*p = *hydrated
	return nil
}

func (r *blogRepository) UpdatePost(ctx context.Context, p *dto.Post, tagIDs []string, syncTags bool) error {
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
		return utils.MapDBError(err)
	}

	if syncTags {
		if _, err := tx.Exec(ctx, `DELETE FROM app.post_tags WHERE post_id = $1`, p.ID); err != nil {
			return utils.MapDBError(err)
		}
		for _, tagID := range tagIDs {
			if _, err := tx.Exec(ctx, `
				INSERT INTO app.post_tags (post_id, tag_id)
				VALUES ($1, $2)
				ON CONFLICT DO NOTHING
			`, p.ID, tagID); err != nil {
				return utils.MapDBError(err)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return utils.MapDBError(err)
	}

	hydrated, err := r.GetPostByID(ctx, p.ID)
	if err != nil {
		return err
	}
	*p = *hydrated
	return nil
}

func (r *blogRepository) DeletePost(ctx context.Context, id string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM app.posts WHERE id = $1`, id)
	if err != nil {
		return utils.MapDBError(err)
	}
	if cmd.RowsAffected() == 0 {
		return constant.ErrNotFound
	}
	return nil
}