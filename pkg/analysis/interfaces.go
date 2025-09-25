package analysis


import "context"

type Service interface {
	Analyze(ctx context.Context, target string) (*AnalysisResult, error)
	GetHistory(ctx context.Context, target string) ([]*AnalysisResult, error)
}


type Repository interface {
	Create(ctx context.Context, result *AnalysisResult) error
	FindByTarget(ctx context.Context, target string) ([]*AnalysisResult, error)
}