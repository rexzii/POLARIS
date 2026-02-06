package policy

import (
	"context"

	"github.com/polaris/decision-engine/internal/domain"
)

// PolicyEngine interface
type PolicyEngine interface {
	// EvaluatePolicies checks if decision violates policies
	EvaluatePolicies(ctx context.Context, decision *domain.Decision, state *domain.SystemState) (*PolicyEvaluationResult, error)
	
	// GetApplicablePolicies returns policies relevant to a decision type
	GetApplicablePolicies(ctx context.Context, tenantID, decisionType string) ([]*domain.Policy, error)
	
	// EnforcePolicy applies policy constraints
	EnforcePolicy(ctx context.Context, policy *domain.Policy, action *domain.ActionRecommendation) (*domain.ActionRecommendation, error)
}

// PolicyEvaluationResult represents outcome of policy evaluation
type PolicyEvaluationResult struct {
	Allowed           bool                     `json:"allowed"`
	BlockedPolicies   []*domain.Policy        `json:"blocked_policies"`
	AllowedPolicies   []*domain.Policy        `json:"allowed_policies"`
	WarningPolicies   []*domain.Policy        `json:"warning_policies"`
	Recommendation    string                  `json:"recommendation"` // proceed, defer, escalate
	Explanation       string                  `json:"explanation"`
	ApplicableRegions []string                `json:"applicable_regions"`
}

// SafetyGuard provides hard safety rules
type SafetyGuard interface {
	// CheckHardSafetyRules ensures decision never violates fundamental safety rules
	CheckHardSafetyRules(ctx context.Context, decision *domain.Decision, userState *domain.UserState) error
	
	// RegisterSafetyRule registers a new immutable rule
	RegisterSafetyRule(ctx context.Context, rule *SafetyRule) error
}

// SafetyRule is an immutable rule that can never be violated
type SafetyRule struct {
	ID              string
	Name            string
	Description     string
	RuleExpression  string // condition that must never be true
	Severity        string // critical, high, medium
	IsCompliance    bool   // regulatory rule?
	IsVerified      bool   // cryptographically signed?
	VerificationToken string
}

// BusinessPolicyEngine enforces business-logic policies
type BusinessPolicyEngine interface {
	EvaluateBusinessPolicies(ctx context.Context, decision *domain.Decision) (*PolicyEvaluationResult, error)
}

// CompliancePolicyEngine enforces legal/regulatory compliance
type CompliancePolicyEngine interface {
	EvaluateCompliance(ctx context.Context, decision *domain.Decision, region string) (*ComplianceCheckResult, error)
}

// ComplianceCheckResult represents compliance evaluation
type ComplianceCheckResult struct {
	IsCompliant     bool
	ViolatedRules   []string
	Explanation     string
	RequiredActions []string // actions needed to comply
	ExemptionPossible bool
}

// FairnessEngine enforces fairness and prevents bias
type FairnessEngine interface {
	// CheckFairness ensures decision doesn't discriminate
	CheckFairness(ctx context.Context, decision *domain.Decision, userState *domain.UserState) (*FairnessCheckResult, error)
	
	// GetFairnessMetrics returns fairness metrics
	GetFairnessMetrics(ctx context.Context, tenantID string) (*FairnessMetrics, error)
}

// FairnessCheckResult shows fairness evaluation
type FairnessCheckResult struct {
	IsFair            bool
	BiasDetected      []BiasIndicator
	FairnessScore     float64 // 0-1
	DemographicParity map[string]float64 // fairness by demographic
	Recommendation    string
}

// BiasIndicator shows potential bias
type BiasIndicator struct {
	Type      string  // gender, age, location, socioeconomic
	Severity  string  // low, medium, high
	Evidence  string
	Confidence float64
}

// FairnessMetrics tracks systemwide fairness
type FairnessMetrics struct {
	AverageFairnessScore    float64
	DecisionsAuditedForBias int
	BiasIncidentsDetected   int
	DecisionsModified       int // changed due to fairness
}

// PolicyRegistry manages policy lifecycle
type PolicyRegistry interface {
	// RegisterPolicy adds new policy
	RegisterPolicy(ctx context.Context, policy *domain.Policy) error
	
	// UpdatePolicy updates existing policy
	UpdatePolicy(ctx context.Context, policy *domain.Policy) error
	
	// DeprecatePolicy marks policy as deprecated
	DeprecatePolicy(ctx context.Context, policyID string) error
	
	// GetPolicy retrieves policy details
	GetPolicy(ctx context.Context, policyID string) (*domain.Policy, error)
	
	// ListPolicies returns policies matching criteria
	ListPolicies(ctx context.Context, tenantID, policyType string, enabled bool) ([]*domain.Policy, error)
}

// PolicyValidator validates policy correctness
type PolicyValidator interface {
	ValidatePolicy(ctx context.Context, policy *domain.Policy) error
	CheckForConflicts(ctx context.Context, policy *domain.Policy) ([]string, error) // conflicts with other policies
	TestPolicy(ctx context.Context, policy *domain.Policy, testCases []*PolicyTestCase) (*PolicyTestResult, error)
}

// PolicyTestCase for testing policies
type PolicyTestCase struct {
	Name            string
	Input           map[string]interface{}
	ExpectedMatched bool
	ExpectedAction  string
}

// PolicyTestResult shows test outcome
type PolicyTestResult struct {
	Passed        int
	Failed        int
	Results       []*TestCaseResult
	Coverage      float64 // % of code paths tested
	Recommendation string
}

// TestCaseResult shows individual test
type TestCaseResult struct {
	TestName  string
	Passed    bool
	Expected  interface{}
	Actual    interface{}
	Error     string
}
