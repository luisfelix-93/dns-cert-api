package analysis

import (
	"context"

	"github.com/google/uuid"
)

type Service interface {
	Analyze(ctx context.Context, target string) (*AnalysisResult, error)
	GetHistory(ctx context.Context, target string) ([]*AnalysisResult, error)
	GetById(ctx context.Context, id uuid.UUID) (*AnalysisResult, error)
}


type Repository interface {
	Create(ctx context.Context, result *AnalysisResult) error
	FindByTarget(ctx context.Context, target string) ([]*AnalysisResult, error)
	FindById(ctx context.Context, id uuid.UUID) (*AnalysisResult, error)
}