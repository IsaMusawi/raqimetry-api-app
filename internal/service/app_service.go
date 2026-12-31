package service

import (
	"context"
	"regexp"
	"strings"
	"time"

	"raqimetry-app/internal/repository"
	"raqimetry-app/model/constant"
	"raqimetry-app/model/dto"

	"github.com/google/uuid"
	"go.uber.org/fx"
)

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonSlugChars.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func normalizeOptionalString(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func dedupeStrings(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		if _, exists := seen[trimmed]; exists {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}

type AppService struct {
	repo repository.AppRepository
}

func NewAppService(repo repository.AppRepository) *AppService {
	return &AppService{repo: repo}
}

// --- Profile ---

func (s *AppService) GetProfile(ctx context.Context) (*dto.Profile, error) {
	return s.repo.GetProfile(ctx)
}

func (s *AppService) UpdateProfile(ctx context.Context, req *dto.Profile) (*dto.Profile, error) {
	existing, err := s.repo.GetProfile(ctx)
	if err != nil {
		return nil, err
	}
	req.ID = existing.ID
	if req.TechStack == nil {
		req.TechStack = []string{}
	}
	if err := s.repo.UpdateProfile(ctx, req); err != nil {
		return nil, err
	}
	return req, nil
}

// --- Categories ---

func (s *AppService) ListCategories(ctx context.Context, onlyPublishedCount bool) ([]dto.Category, error) {
	return s.repo.ListCategories(ctx, onlyPublishedCount)
}

func (s *AppService) CreateCategory(ctx context.Context, c *dto.Category) (*dto.Category, error) {
	c.Name = strings.TrimSpace(c.Name)
	c.Description = strings.TrimSpace(c.Description)
	if c.Name == "" {
		return nil, repository.ErrInvalidInput
	}
	if strings.TrimSpace(c.Slug) == "" {
		c.Slug = slugify(c.Name)
	} else {
		c.Slug = slugify(c.Slug)
	}
	if c.Slug == "" {
		return nil, repository.ErrInvalidInput
	}
	c.ID = uuid.NewString()
	if err := s.repo.CreateCategory(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *AppService) UpdateCategory(ctx context.Context, id string, c *dto.Category) (*dto.Category, error) {
	if _, err := s.repo.GetCategoryByID(ctx, id); err != nil {
		return nil, err
	}
	c.ID = id
	c.Name = strings.TrimSpace(c.Name)
	c.Description = strings.TrimSpace(c.Description)
	if c.Name == "" {
		return nil, repository.ErrInvalidInput
	}
	if strings.TrimSpace(c.Slug) == "" {
		c.Slug = slugify(c.Name)
	} else {
		c.Slug = slugify(c.Slug)
	}
	if c.Slug == "" {
		return nil, repository.ErrInvalidInput
	}
	if err := s.repo.UpdateCategory(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *AppService) DeleteCategory(ctx context.Context, id string) error {
	return s.repo.DeleteCategory(ctx, id)
}

// --- Tags ---

func (s *AppService) ListTags(ctx context.Context, onlyPublishedCount bool) ([]dto.Tag, error) {
	return s.repo.ListTags(ctx, onlyPublishedCount)
}

func (s *AppService) CreateTag(ctx context.Context, t *dto.Tag) (*dto.Tag, error) {
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" {
		return nil, repository.ErrInvalidInput
	}
	if strings.TrimSpace(t.Slug) == "" {
		t.Slug = slugify(t.Name)
	} else {
		t.Slug = slugify(t.Slug)
	}
	if t.Slug == "" {
		return nil, repository.ErrInvalidInput
	}
	t.ID = uuid.NewString()
	if err := s.repo.CreateTag(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *AppService) UpdateTag(ctx context.Context, id string, t *dto.Tag) (*dto.Tag, error) {
	if _, err := s.repo.GetTagByID(ctx, id); err != nil {
		return nil, err
	}
	t.ID = id
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" {
		return nil, repository.ErrInvalidInput
	}
	if strings.TrimSpace(t.Slug) == "" {
		t.Slug = slugify(t.Name)
	} else {
		t.Slug = slugify(t.Slug)
	}
	if t.Slug == "" {
		return nil, repository.ErrInvalidInput
	}
	if err := s.repo.UpdateTag(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *AppService) DeleteTag(ctx context.Context, id string) error {
	return s.repo.DeleteTag(ctx, id)
}

// --- Posts ---

func extractTagIDs(p *dto.Post) (tagIDs []string, syncTags bool) {
	if p.TagIDs != nil {
		return dedupeStrings(p.TagIDs), true
	}
	if p.Tags != nil {
		ids := make([]string, 0, len(p.Tags))
		for _, t := range p.Tags {
			ids = append(ids, t.ID)
		}
		return dedupeStrings(ids), true
	}
	return nil, false
}

func (s *AppService) ListPosts(ctx context.Context, onlyPublished bool, categorySlug, tagSlug string) ([]dto.Post, error) {
	return s.repo.ListPosts(ctx, onlyPublished, slugify(categorySlug), slugify(tagSlug))
}

func (s *AppService) GetPostBySlug(ctx context.Context, slug string, onlyPublished bool) (*dto.Post, error) {
	return s.repo.GetPostBySlug(ctx, strings.TrimSpace(strings.ToLower(slug)), onlyPublished)
}

func (s *AppService) GetPostByID(ctx context.Context, id string) (*dto.Post, error) {
	return s.repo.GetPostByID(ctx, id)
}

func (s *AppService) CreatePost(ctx context.Context, p *dto.Post, authorID string) (*dto.Post, error) {
	p.Title = strings.TrimSpace(p.Title)
	if p.Title == "" {
		return nil, repository.ErrInvalidInput
	}
	if strings.TrimSpace(p.Slug) == "" {
		p.Slug = slugify(p.Title)
	} else {
		p.Slug = slugify(p.Slug)
	}
	if p.Slug == "" {
		return nil, repository.ErrInvalidInput
	}

	p.ID = uuid.NewString()
	p.AuthorID = &authorID
	p.CoverMediaID = normalizeOptionalString(p.CoverMediaID)
	p.CategoryID = normalizeOptionalString(p.CategoryID)

	if p.Status == "" {
		p.Status = constant.POST_STATUS_DRAFT
	}
	if p.Status != constant.POST_STATUS_DRAFT && p.Status != constant.POST_STATUS_PUBLISHED {
		return nil, repository.ErrInvalidInput
	}
	if p.Status == constant.POST_STATUS_PUBLISHED && p.PublishedAt == nil {
		now := time.Now()
		p.PublishedAt = &now
	}

	tagIDs, _ := extractTagIDs(p)
	if err := s.repo.CreatePost(ctx, p, tagIDs); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *AppService) UpdatePost(ctx context.Context, id string, p *dto.Post) (*dto.Post, error) {
	existing, err := s.repo.GetPostByID(ctx, id)
	if err != nil {
		return nil, err
	}

	p.ID = id
	p.AuthorID = existing.AuthorID
	p.Title = strings.TrimSpace(p.Title)
	if p.Title == "" {
		return nil, repository.ErrInvalidInput
	}
	if strings.TrimSpace(p.Slug) == "" {
		p.Slug = slugify(p.Title)
	} else {
		p.Slug = slugify(p.Slug)
	}
	if p.Slug == "" {
		return nil, repository.ErrInvalidInput
	}

	p.CoverMediaID = normalizeOptionalString(p.CoverMediaID)
	p.CategoryID = normalizeOptionalString(p.CategoryID)

	if p.Status == "" {
		p.Status = existing.Status
	}
	if p.Status != constant.POST_STATUS_DRAFT && p.Status != constant.POST_STATUS_PUBLISHED {
		return nil, repository.ErrInvalidInput
	}
	if p.Status == constant.POST_STATUS_PUBLISHED && p.PublishedAt == nil {
		if existing.PublishedAt != nil {
			p.PublishedAt = existing.PublishedAt
		} else {
			now := time.Now()
			p.PublishedAt = &now
		}
	}

	tagIDs, syncTags := extractTagIDs(p)
	if err := s.repo.UpdatePost(ctx, p, tagIDs, syncTags); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *AppService) DeletePost(ctx context.Context, id string) error {
	return s.repo.DeletePost(ctx, id)
}

// --- Portfolios ---

func (s *AppService) ListPortfolios(ctx context.Context, onlyPublished bool) ([]dto.Portfolio, error) {
	return s.repo.ListPortfolios(ctx, onlyPublished)
}

func (s *AppService) GetPortfolioByID(ctx context.Context, id string) (*dto.Portfolio, error) {
	return s.repo.GetPortfolioByID(ctx, id)
}

func (s *AppService) CreatePortfolio(ctx context.Context, p *dto.Portfolio) (*dto.Portfolio, error) {
	p.ID = uuid.NewString()
	if p.TechStack == nil {
		p.TechStack = []string{}
	}
	if err := s.repo.CreatePortfolio(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *AppService) UpdatePortfolio(ctx context.Context, id string, p *dto.Portfolio) (*dto.Portfolio, error) {
	p.ID = id
	if p.TechStack == nil {
		p.TechStack = []string{}
	}
	if err := s.repo.UpdatePortfolio(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *AppService) DeletePortfolio(ctx context.Context, id string) error {
	return s.repo.DeletePortfolio(ctx, id)
}

var Module = fx.Module("service", fx.Provide(NewAppService))