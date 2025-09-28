// File: domain/evidence.go
package domain

type Evidence struct {
	ID   int    `json:"id"`
	Type string `json:"type"`
	Data string `json:"data"`
}

// EvidenceRepository defines the interface for evidence storage
type EvidenceRepository interface {
	GetAll() ([]Evidence, error)
	Save(evidence Evidence) error
}
