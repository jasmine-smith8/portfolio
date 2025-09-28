package usecase

import "portfolio/internal/domain"

type EvidenceUseCase struct {
	Repo domain.EvidenceRepository
}

func (uc *EvidenceUseCase) ListEvidence() ([]domain.Evidence, error) {
	return uc.Repo.GetAll()
}

func (uc *EvidenceUseCase) SubmitEvidence(evidence domain.Evidence) error {
	return uc.Repo.Save(evidence)
}
