package explain

import (
	"github.com/polaris/decision-engine/internal/domain"
)

// ExplanationEngine generates decision explanations
type ExplanationEngine interface {
	// GenerateExplanation creates human-readable explanation
	GenerateExplanation(decision *domain.Decision) (*domain.DecisionExplanation, error)
	
	// ExplainSignalContribution shows which signals mattered
	ExplainSignalContribution(decision *domain.Decision) (map[string]float64, error)
	
	// ExplainPolicyImpact shows how policies affected decision
	ExplainPolicyImpact(decision *domain.Decision) ([]string, error)
	
	// GenerateDecisionSummary creates concise summary
	GenerateDecisionSummary(decision *domain.Decision) (string, error)
}

// ContrastiveExplainer explains via comparison
type ContrastiveExplainer interface {
	// ExplainWhy shows why this decision was chosen
	ExplainWhy(decision *domain.Decision) string
	
	// ExplainWhyNot shows alternatives rejected and why
	ExplainWhyNot(decision *domain.Decision, alternative *domain.ActionRecommendation) string
}

// DecisionTracer provides decision tracing
type DecisionTracer interface {
	// TraceDecision reconstructs decision path
	TraceDecision(decisionID string) (*DecisionTrace, error)
	
	// GetDecisionLineage shows data sources used
	GetDecisionLineage(decisionID string) (*DecisionLineage, error)
}

// DecisionTrace shows complete decision path
type DecisionTrace struct {
	DecisionID        string
	SignalsConsidered []*domain.Signal
	ContextSnapshot   *domain.DecisionContext
	PoliciesEvaluated []*domain.Policy
	AlternativesGenerated []*domain.ActionRecommendation
	FinalRecommendation *domain.ActionRecommendation
	Explanation       string
	TraceShowsReasoning bool
}

// DecisionLineage shows data provenance
type DecisionLineage struct {
	DecisionID     string
	RootSignals    []*domain.Signal
	DerivedFacts   []string
	TrustScores    map[string]float64
	DataSources    []string
	Transformations []string
}

// FeatureImportance shows which features mattered
type FeatureImportance struct {
	FeatureName string
	Importance  float64 // 0-1
	Direction   string  // positive (increased score), negative (decreased)
	Value       interface{}
}

// ModelExplainer provides ML model interpretability
type ModelExplainer interface {
	// ExplainPrediction explains a single prediction
	ExplainPrediction(decision *domain.Decision) ([]*FeatureImportance, error)
	
	// ExplainModelBehavior explains overall model behavior
	ExplainModelBehavior(modelID string) (*ModelBehaviorExplanation, error)
}

// ModelBehaviorExplanation explains how model works
type ModelBehaviorExplanation struct {
	ModelID        string
	ModelType      string
	TopFeatures    []*FeatureImportance
	DecisionBoundary string // how does model decide
	BiasAnalysis   map[string]float64 // bias by demographic
	Fairness       float64
}

// AuditableDecisionLog provides audit trail
type AuditableDecisionLog interface {
	// LogDecision records decision with full context
	LogDecision(decision *domain.Decision) error
	
	// GetAuditTrail retrieves complete audit trail
	GetAuditTrail(decisionID string) ([]*AuditLogEntry, error)
}

// AuditLogEntry records decision event
type AuditLogEntry struct {
	Timestamp     int64  // unix nano
	EventType     string // created, modified, executed, rolled_back, reviewed
	ActorID       string
	ActorType     string // system, user, audit
	Change        string // what changed
	Before        interface{}
	After         interface{}
	Reason        string
	ApprovalID    string // if approved
	ComplianceTag string // which rule/policy
}

// InteractiveExplainer supports user questioning
type InteractiveExplainer interface {
	// AskWhy answers "why did you make this decision?"
	AskWhy(decision *domain.Decision, question string) (string, error)
	
	// AskWhatIf shows what would change with different inputs
	AskWhatIf(decision *domain.Decision, hypothetical map[string]interface{}) (*domain.Decision, error)
	
	// AskAlternatives shows other options considered
	AskAlternatives(decision *domain.Decision) ([]*domain.ActionRecommendation, error)
}
