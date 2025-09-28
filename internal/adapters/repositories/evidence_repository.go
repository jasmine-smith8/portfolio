package repository

import "portfolio/internal/domain"

type InMemoryEvidenceRepository struct {
	data []domain.Evidence
}

func NewInMemoryEvidenceRepository() *InMemoryEvidenceRepository {
	return &InMemoryEvidenceRepository{data: []domain.Evidence{}}
}

func (r *InMemoryEvidenceRepository) GetAll() ([]domain.Evidence, error) {
	return r.data, nil
}

func (r *InMemoryEvidenceRepository) Save(evidence domain.Evidence) error {
	r.data = append(r.data, evidence)
	return nil
}
