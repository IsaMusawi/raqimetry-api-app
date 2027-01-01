package service

import (
	"context"
	"strings"

	"raqimetry-app/internal/repository"
	"raqimetry-app/internal/utils"
	"raqimetry-app/model/constant"
	"raqimetry-app/model/dto"

	"github.com/google/uuid"
)

type AppService struct {
	repo repository.AppRepository
}

func FnAppService(repo repository.AppRepository) *AppService {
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
		return nil, constant.ErrInvalidInput
	}
	if strings.TrimSpace(c.Slug) == "" {
		c.Slug = utils.Slugify(c.Name)
	} else {
		c.Slug = utils.Slugify(c.Slug)
	}
	if c.Slug == "" {
		return nil, constant.ErrInvalidInput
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
		return nil, constant.ErrInvalidInput
	}
	if strings.TrimSpace(c.Slug) == "" {
		c.Slug = utils.Slugify(c.Name)
	} else {
		c.Slug = utils.Slugify(c.Slug)
	}
	if c.Slug == "" {
		return nil, constant.ErrInvalidInput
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
		return nil, constant.ErrInvalidInput
	}
	if strings.TrimSpace(t.Slug) == "" {
		t.Slug = utils.Slugify(t.Name)
	} else {
		t.Slug = utils.Slugify(t.Slug)
	}
	if t.Slug == "" {
		return nil, constant.ErrInvalidInput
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
		return nil, constant.ErrInvalidInput
	}
	if strings.TrimSpace(t.Slug) == "" {
		t.Slug = utils.Slugify(t.Name)
	} else {
		t.Slug = utils.Slugify(t.Slug)
	}
	if t.Slug == "" {
		return nil, constant.ErrInvalidInput
	}
	if err := s.repo.UpdateTag(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *AppService) DeleteTag(ctx context.Context, id string) error {
	return s.repo.DeleteTag(ctx, id)
}


// var Module = fx.Module("service", fx.Provide(NewAppService))