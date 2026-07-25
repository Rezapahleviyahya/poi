package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/user/poi/internal/domain"
	"github.com/user/poi/internal/repository"
)

type POIService interface {
	CreatePOI(ctx context.Context, req domain.CreatePOIRequest) (*domain.POI, error)
	GetPOIByID(ctx context.Context, id uuid.UUID) (*domain.POI, error)
	ListPOIs(ctx context.Context, category string, limit, offset int) ([]domain.POI, error)
	FindNearbyPOIs(ctx context.Context, q domain.NearbyQuery) ([]domain.NearbyPOI, error)
	FindByBoundingBox(ctx context.Context, q domain.BoundingBoxQuery) ([]domain.POI, error)
	GetGeoJSON(ctx context.Context, category string, limit int) (*domain.GeoJSONFeatureCollection, error)
	GetCategoryStats(ctx context.Context) ([]domain.CategoryStat, error)
	UpdatePOI(ctx context.Context, id uuid.UUID, req domain.UpdatePOIRequest) (*domain.POI, error)
	DeletePOI(ctx context.Context, id uuid.UUID) error
}

type poiService struct {
	repo *repository.POIRepository
}

func NewPOIService(repo *repository.POIRepository) POIService {
	return &poiService{repo: repo}
}

func (s *poiService) CreatePOI(ctx context.Context, req domain.CreatePOIRequest) (*domain.POI, error) {
	return s.repo.Create(ctx, req)
}

func (s *poiService) GetPOIByID(ctx context.Context, id uuid.UUID) (*domain.POI, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *poiService) ListPOIs(ctx context.Context, category string, limit, offset int) ([]domain.POI, error) {
	return s.repo.List(ctx, category, limit, offset)
}

func (s *poiService) FindNearbyPOIs(ctx context.Context, q domain.NearbyQuery) ([]domain.NearbyPOI, error) {
	return s.repo.FindNearby(ctx, q)
}

func (s *poiService) FindByBoundingBox(ctx context.Context, q domain.BoundingBoxQuery) ([]domain.POI, error) {
	return s.repo.FindByBoundingBox(ctx, q)
}

func (s *poiService) GetGeoJSON(ctx context.Context, category string, limit int) (*domain.GeoJSONFeatureCollection, error) {
	pois, err := s.repo.List(ctx, category, limit, 0)
	if err != nil {
		return nil, err
	}

	features := make([]domain.GeoJSONFeature, 0, len(pois))
	for _, p := range pois {
		features = append(features, domain.GeoJSONFeature{
			Type:     "Feature",
			Geometry: p.Location,
			Properties: map[string]interface{}{
				"id":          p.ID,
				"name":        p.Name,
				"category":    p.Category,
				"description": p.Description,
				"address":     p.Address,
				"metadata":    p.Metadata,
			},
		})
	}

	return &domain.GeoJSONFeatureCollection{
		Type:     "FeatureCollection",
		Features: features,
	}, nil
}

func (s *poiService) GetCategoryStats(ctx context.Context) ([]domain.CategoryStat, error) {
	return s.repo.GetCategoryStats(ctx)
}

func (s *poiService) UpdatePOI(ctx context.Context, id uuid.UUID, req domain.UpdatePOIRequest) (*domain.POI, error) {
	return s.repo.Update(ctx, id, req)
}

func (s *poiService) DeletePOI(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
