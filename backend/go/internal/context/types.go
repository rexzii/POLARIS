package context

import (
	"context"
	"time"

	"github.com/polaris/decision-engine/internal/domain"
)

// ContextEngine builds and maintains system state
type ContextEngine interface {
	// GetSystemState returns current global state
	GetSystemState(ctx context.Context, tenantID string) (*domain.SystemState, error)
	
	// UpdateSystemState updates state with new information
	UpdateSystemState(ctx context.Context, tenantID string, updates map[string]interface{}) error
	
	// GetUserState returns user/session context
	GetUserState(ctx context.Context, tenantID, userID string) (*domain.UserState, error)
	
	// UpdateUserState updates user state
	UpdateUserState(ctx context.Context, tenantID, userID string, state *domain.UserState) error
	
	// GetEntityState returns business entity state
	GetEntityState(ctx context.Context, tenantID, entityID string) (*domain.EntityState, error)
	
	// BuildDecisionContext builds complete context for a decision
	BuildDecisionContext(ctx context.Context, tenantID, userID string, signals []*domain.Signal) (*domain.DecisionContext, error)
}

// StateStore interface for persisting state
type StateStore interface {
	SaveSystemState(ctx context.Context, state *domain.SystemState) error
	GetSystemState(ctx context.Context, tenantID string) (*domain.SystemState, error)
	SaveUserState(ctx context.Context, tenantID string, state *domain.UserState) error
	GetUserState(ctx context.Context, tenantID, userID string) (*domain.UserState, error)
	SaveEntityState(ctx context.Context, tenantID string, state *domain.EntityState) error
	GetEntityState(ctx context.Context, tenantID, entityID string) (*domain.EntityState, error)
}

// TemporalAnalyzer performs time-based context analysis
type TemporalAnalyzer interface {
	GetTemporalContext(ctx context.Context, t time.Time, timezone string) (*domain.TemporalInfo, error)
	IsPeakHours(t time.Time, timezone string) bool
	IsHoliday(t time.Time, region string) bool
	GetTrend(ctx context.Context, metric string, windowSize time.Duration) (direction string, factor float64, err error)
	GetSeasonalFactor(t time.Time, metric string) (float64, error)
}

// GeoAwarenessEngine handles geo-location context
type GeoAwarenessEngine interface {
	GetGeoContext(ctx context.Context, userID string) (*domain.GeoContext, error)
	UpdateGeoContext(ctx context.Context, userID string, lat, lon float64) error
	GetLatency(ctx context.Context, from, to string) (int64, error)
	GetRegionAvailability(ctx context.Context, region string) (float64, error)
}

// DependencyAnalyzer analyzes service/resource dependencies
type DependencyAnalyzer interface {
	GetDependencyGraph(ctx context.Context, tenantID string) (*domain.DependencyGraph, error)
	UpdateServiceHealth(ctx context.Context, tenantID, serviceName string, isHealthy bool, latency int64) error
	GetFailureChains(ctx context.Context, tenantID string) ([][]string, error)
	IsCriticalPathHealthy(ctx context.Context, tenantID string, path []string) (bool, error)
}

// DataLineageTracker tracks data provenance
type DataLineageTracker interface {
	TrackDataSource(ctx context.Context, sourceID string, trustScore float64) error
	TrackTransformation(ctx context.Context, inputSources []string, outputID string) error
	GetDataLineage(ctx context.Context, dataID string) (*domain.DataLineage, error)
	ComputeConfidence(ctx context.Context, dataID string) (float64, error)
}

// TruthEngine resolves conflicts and assigns confidence
type TruthEngine interface {
	// GetTruth returns the most trusted version of a fact
	GetTruth(ctx context.Context, factID string) (interface{}, float64, error) // value, confidence, error
	
	// ResolveConflict when multiple sources disagree
	ResolveConflict(ctx context.Context, sources map[string]interface{}, trustScores map[string]float64) (interface{}, float64, error)
	
	// CompareDataSources compares multiple data sources
	CompareDataSources(ctx context.Context, sources []string) (*DataComparison, error)
	
	// GetVersionedTruth returns truth with version tracking
	GetVersionedTruth(ctx context.Context, factID string, version int) (interface{}, float64, error)
	
	// GetAuditTrail returns lineage of fact
	GetAuditTrail(ctx context.Context, factID string) ([]*AuditEntry, error)
}

// DataComparison shows differences between sources
type DataComparison struct {
	FactID           string                      `json:"fact_id"`
	Sources          map[string]interface{}     `json:"sources"`
	Conflicts        []string                   `json:"conflicts"`
	Resolution       interface{}                `json:"resolution"`
	TrustScores      map[string]float64        `json:"trust_scores"`
	ConfidenceInResolution float64              `json:"confidence_in_resolution"`
	ExplanationOfConflict string                `json:"explanation_of_conflict"`
}

// AuditEntry tracks fact changes
type AuditEntry struct {
	Timestamp     time.Time               `json:"timestamp"`
	FactID        string                  `json:"fact_id"`
	Version       int                     `json:"version"`
	Value         interface{}             `json:"value"`
	Source        string                  `json:"source"`
	TrustScore    float64                 `json:"trust_score"`
	ChangedReason string                  `json:"changed_reason"`
}
