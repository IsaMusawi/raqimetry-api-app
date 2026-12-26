package service

import (
	"context"
	"strings"
	"time"

	"raqimetry-app/internal/repository"
	"raqimetry-app/model/constant"
	"raqimetry-app/model/dto"

	"github.com/google/uuid"
	"go.uber.org/fx"
)

type AppService struct {
	repo repository.AppRepository
}

func NewAppService(repo repository.AppRepository) *AppService {
	return &AppService{repo: repo}
}

func (s *AppService) GetProfile(ctx context.Context) (*dto.Profile, error) {
	return s.repo.GetProfile(ctx)
}

func (s *AppService) ListCategories(ctx context.Context) ([]dto.Category, error) {
	return s.repo.ListCategories(ctx)
}

func (s *AppService) ListTags(ctx context.Context) ([]dto.Tag, error) {
	return s.repo.ListTags(ctx)
}

func (s *AppService) ListPosts(ctx context.Context, onlyPublished bool) ([]dto.Post, error) {
	return s.repo.ListPosts(ctx, onlyPublished)
}

func (s *AppService) GetPostBySlug(ctx context.Context, slug string) (*dto.Post, error) {
	return s.repo.GetPostBySlug(ctx, slug)
}

func (s *AppService) CreatePost(ctx context.Context, p *dto.Post, authorID string) (*dto.Post, error) {
	p.ID = uuid.NewString()
	p.AuthorID = &authorID
	if p.Status == "" {
		p.Status = constant.POST_STATUS_DRAFT
	}
	if p.Status == constant.POST_STATUS_PUBLISHED && p.PublishedAt == nil {
		now := time.Now()
		p.PublishedAt = &now
	}
	p.Slug = strings.TrimSpace(strings.ToLower(p.Slug))
	if err := s.repo.CreatePost(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *AppService) UpdatePost(ctx context.Context, id string, p *dto.Post) (*dto.Post, error) {
	p.ID = id
	if p.Status == constant.POST_STATUS_PUBLISHED && p.PublishedAt == nil {
		now := time.Now()
		p.PublishedAt = &now
	}
	if err := s.repo.UpdatePost(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *AppService) DeletePost(ctx context.Context, id string) error {
	return s.repo.DeletePost(ctx, id)
}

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

var Module = fx.Module("service", fx.Provide(NewAppService))