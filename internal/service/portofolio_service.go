package service

import (
	"context"

	"raqimetry-app/internal/repository"
	"raqimetry-app/model/dto"

	"github.com/google/uuid"
)

type PortofolioService struct {
	portofolioRepo repository.PortofolioRepository
}

func FnPortofolioService(portofolioRepo repository.PortofolioRepository) *PortofolioService {
	return &PortofolioService{
		portofolioRepo: portofolioRepo,
	}
}

// --- Portfolios ---

func (s *PortofolioService) ListPortfolios(ctx context.Context, onlyPublished bool) ([]dto.Portfolio, error) {
	return s.portofolioRepo.ListPortfolios(ctx, onlyPublished)
}

func (s *PortofolioService) GetPortfolioByID(ctx context.Context, id string) (*dto.Portfolio, error) {
	return s.portofolioRepo.GetPortfolioByID(ctx, id)
}

func (s *PortofolioService) CreatePortfolio(ctx context.Context, p *dto.Portfolio) (*dto.Portfolio, error) {
	p.ID = uuid.NewString()
	if p.TechStack == nil {
		p.TechStack = []string{}
	}
	if err := s.portofolioRepo.CreatePortfolio(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *PortofolioService) UpdatePortfolio(ctx context.Context, id string, p *dto.Portfolio) (*dto.Portfolio, error) {
	p.ID = id
	if p.TechStack == nil {
		p.TechStack = []string{}
	}
	if err := s.portofolioRepo.UpdatePortfolio(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *PortofolioService) DeletePortfolio(ctx context.Context, id string) error {
	return s.portofolioRepo.DeletePortfolio(ctx, id)
}

// var Module = fx.Module("service", fx.Provide(NewPortofolioService))