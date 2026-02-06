package engine

import (
	"time"

	ctx_engine "github.com/polaris/decision-engine/internal/context"
	"github.com/polaris/decision-engine/internal/domain"
	"github.com/polaris/decision-engine/internal/execution"
	"github.com/polaris/decision-engine/internal/explain"
	"github.com/polaris/decision-engine/internal/ingestion"
	"github.com/polaris/decision-engine/internal/policy"
)

// EngineFactory creates a properly configured decision engine
type EngineFactory struct {
	Config *EngineConfig
}

// CreateEngine builds a complete decision engine with all components
func (f *EngineFactory) CreateEngine(
	signalIngester ingestion.SignalIngester,
	contextEngine ctx_engine.ContextEngine,
	truthEngine ctx_engine.TruthEngine,
	policyEngine policy.PolicyEngine,
	safetyGuard policy.SafetyGuard,
	executionEngine execution.ExecutionEngine,
	explanationEngine explain.ExplanationEngine,
	decisionStore domain.DecisionStore,
) (*DecisionEngineImpl, error) {

	if f.Config == nil {
		f.Config = DefaultEngineConfig()
	}

	engine := &DecisionEngineImpl{
		SignalIngester:    signalIngester,
		ContextEngine:     contextEngine,
		TruthEngine:       truthEngine,
		PolicyEngine:      policyEngine,
		SafetyGuard:       safetyGuard,
		ExecutionEngine:   executionEngine,
		ExplanationEngine: explanationEngine,
		DecisionStore:     decisionStore,
		Config:            f.Config,
	}

	return engine, nil
}

// DefaultEngineConfig returns sensible defaults
func DefaultEngineConfig() *EngineConfig {
	return &EngineConfig{
		DefaultConfidenceThreshold:    0.7,
		DefaultRiskThreshold:          0.5,
		SimulationEnabled:             true,
		DecisionTimeout:               5000,  // ms
		ExecutionTimeout:              30000, // ms
		RollbackTimeout:               10000, // ms
		FailSafeMode:                  false,
		RequireHumanApprovalAboveRisk: 0.8,
		EnableDetailedLogging:         false,
		EnableTracing:                 false,
		TracingRatio:                  0.1,
	}
}

// EngineBuilder provides fluent configuration
type EngineBuilder struct {
	config *EngineConfig
}

// NewEngineBuilder creates a builder
func NewEngineBuilder() *EngineBuilder {
	return &EngineBuilder{
		config: DefaultEngineConfig(),
	}
}

// WithConfidenceThreshold sets confidence threshold
func (b *EngineBuilder) WithConfidenceThreshold(threshold float64) *EngineBuilder {
	b.config.DefaultConfidenceThreshold = threshold
	return b
}

// WithRiskThreshold sets risk threshold
func (b *EngineBuilder) WithRiskThreshold(threshold float64) *EngineBuilder {
	b.config.DefaultRiskThreshold = threshold
	return b
}

// WithFailSafeMode enables fail-safe
func (b *EngineBuilder) WithFailSafeMode(enabled bool) *EngineBuilder {
	b.config.FailSafeMode = enabled
	return b
}

// WithDecisionTimeout sets decision timeout
func (b *EngineBuilder) WithDecisionTimeout(millis int64) *EngineBuilder {
	b.config.DecisionTimeout = time.Duration(millis) * time.Millisecond
	return b
}

// Build creates the configuration
func (b *EngineBuilder) Build() *EngineConfig {
	return b.config
}
