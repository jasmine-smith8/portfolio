package http

import (
	"net/http"
	"portfolio/internal/domain"
	"portfolio/internal/usecases"

	"github.com/gin-gonic/gin"
)

type EvidenceHandler struct {
	UseCase *usecase.EvidenceUseCase
}

func (h *EvidenceHandler) ListEvidence(c *gin.Context) {
	evidence, err := h.UseCase.ListEvidence()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, evidence)
}

func (h *EvidenceHandler) SubmitEvidence(c *gin.Context) {
	var evidence domain.Evidence
	if err := c.ShouldBindJSON(&evidence); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.UseCase.SubmitEvidence(evidence); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Evidence submitted successfully"})
}
