package academic

import (
	"context"

	"vaultech/internal/httpapi"
)

type UniversityRepository interface {
	ListUniversities(context.Context, httpapi.Page) ([]University, int, error)
}

type Service struct {
	universityRepository UniversityRepository
}

func NewService(universityRepository UniversityRepository) *Service {
	return &Service{universityRepository: universityRepository}
}

func (s *Service) ListUniversities(ctx context.Context, page httpapi.Page) ([]University, int, error) {
	return s.universityRepository.ListUniversities(ctx, page)
}
