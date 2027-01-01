package service

import (
	"context"
	"strings"
	"time"

	"raqimetry-app/internal/repository"
	"raqimetry-app/internal/utils"
	"raqimetry-app/model/constant"
	"raqimetry-app/model/dto"

	"github.com/google/uuid"
)



type BlogService struct {
	blogRepo repository.BlogRepository
}

func FnBlogService(blogRepo repository.BlogRepository) *BlogService {
	return &BlogService{
		blogRepo: blogRepo,
	}
}

// --- Posts ---


func (s *BlogService) ListPosts(ctx context.Context, onlyPublished bool, categorySlug, tagSlug string) ([]dto.Post, error) {
	return s.blogRepo.ListPosts(ctx, onlyPublished, utils.Slugify(categorySlug), utils.Slugify(tagSlug))
}

func (s *BlogService) GetPostBySlug(ctx context.Context, slug string, onlyPublished bool) (*dto.Post, error) {
	return s.blogRepo.GetPostBySlug(ctx, strings.TrimSpace(strings.ToLower(slug)), onlyPublished)
}

func (s *BlogService) GetPostByID(ctx context.Context, id string) (*dto.Post, error) {
	return s.blogRepo.GetPostByID(ctx, id)
}

func (s *BlogService) CreatePost(ctx context.Context, p *dto.Post, authorID string) (*dto.Post, error) {
	p.Title = strings.TrimSpace(p.Title)
	if p.Title == "" {
		return nil, constant.ErrInvalidInput
	}
	if strings.TrimSpace(p.Slug) == "" {
		p.Slug = utils.Slugify(p.Title)
	} else {
		p.Slug = utils.Slugify(p.Slug)
	}
	if p.Slug == "" {
		return nil, constant.ErrInvalidInput
	}

	p.ID = uuid.NewString()
	p.AuthorID = &authorID
	p.CoverMediaID = utils.NormalizeOptionalString(p.CoverMediaID)
	p.CategoryID = utils.NormalizeOptionalString(p.CategoryID)

	if p.Status == "" {
		p.Status = constant.POST_STATUS_DRAFT
	}
	if p.Status != constant.POST_STATUS_DRAFT && p.Status != constant.POST_STATUS_PUBLISHED {
		return nil, constant.ErrInvalidInput
	}
	if p.Status == constant.POST_STATUS_PUBLISHED && p.PublishedAt == nil {
		now := time.Now()
		p.PublishedAt = &now
	}

	tagIDs, _ := utils.ExtractTagIDs(p)
	if err := s.blogRepo.CreatePost(ctx, p, tagIDs); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *BlogService) UpdatePost(ctx context.Context, id string, p *dto.Post) (*dto.Post, error) {
	existing, err := s.blogRepo.GetPostByID(ctx, id)
	if err != nil {
		return nil, err
	}

	p.ID = id
	p.AuthorID = existing.AuthorID
	p.Title = strings.TrimSpace(p.Title)
	if p.Title == "" {
		return nil, constant.ErrInvalidInput
	}
	if strings.TrimSpace(p.Slug) == "" {
		p.Slug = utils.Slugify(p.Title)
	} else {
		p.Slug = utils.Slugify(p.Slug)
	}
	if p.Slug == "" {
		return nil, constant.ErrInvalidInput
	}

	p.CoverMediaID = utils.NormalizeOptionalString(p.CoverMediaID)
	p.CategoryID = utils.NormalizeOptionalString(p.CategoryID)

	if p.Status == "" {
		p.Status = existing.Status
	}
	if p.Status != constant.POST_STATUS_DRAFT && p.Status != constant.POST_STATUS_PUBLISHED {
		return nil, constant.ErrInvalidInput
	}
	if p.Status == constant.POST_STATUS_PUBLISHED && p.PublishedAt == nil {
		if existing.PublishedAt != nil {
			p.PublishedAt = existing.PublishedAt
		} else {
			now := time.Now()
			p.PublishedAt = &now
		}
	}

	tagIDs, syncTags := utils.ExtractTagIDs(p)
	if err := s.blogRepo.UpdatePost(ctx, p, tagIDs, syncTags); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *BlogService) DeletePost(ctx context.Context, id string) error {
	return s.blogRepo.DeletePost(ctx, id)
}

// var Module = fx.Module("service", fx.Provide(NewAppService))