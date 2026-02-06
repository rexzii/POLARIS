package domain

import "context"

// DecisionStore interface for persisting decisions
type DecisionStore interface {
	SaveDecision(ctx context.Context, decision *Decision) error
	GetDecision(ctx context.Context, decisionID string) (*Decision, error)
	ListDecisions(ctx context.Context, tenantID string, limit int, offset int) ([]*Decision, error)
	UpdateDecisionStatus(ctx context.Context, decisionID, status string) error
}
