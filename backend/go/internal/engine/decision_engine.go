package engine

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	ctx_engine "github.com/polaris/decision-engine/internal/context"
	"github.com/polaris/decision-engine/internal/domain"
	"github.com/polaris/decision-engine/internal/execution"
	"github.com/polaris/decision-engine/internal/explain"
	"github.com/polaris/decision-engine/internal/ingestion"
	"github.com/polaris/decision-engine/internal/policy"
)

// DecisionEngineImpl is the core decision making engine
type DecisionEngineImpl struct {
	SignalIngester    ingestion.SignalIngester
	ContextEngine     ctx_engine.ContextEngine
	TruthEngine       ctx_engine.TruthEngine
	PolicyEngine      policy.PolicyEngine
	SafetyGuard       policy.SafetyGuard
	ExecutionEngine   execution.ExecutionEngine
	ExplanationEngine explain.ExplanationEngine
	DecisionStore     domain.DecisionStore
	Logger            *log.Logger
	Config            *EngineConfig
}

// EngineConfig holds engine configuration
type EngineConfig struct {
	// Decision making
	DefaultConfidenceThreshold float64
	DefaultRiskThreshold       float64
	SimulationEnabled          bool

	// Timeouts
	DecisionTimeout  time.Duration
	ExecutionTimeout time.Duration
	RollbackTimeout  time.Duration

	// Safety
	FailSafeMode                  bool // reject if anything unusual
	RequireHumanApprovalAboveRisk float64

	// Debugging
	EnableDetailedLogging bool
	EnableTracing         bool
	TracingRatio          float64 // % of decisions to trace
}

// MakeDecision is the primary entry point
func (e *DecisionEngineImpl) MakeDecision(ctx context.Context, req *domain.DecisionRequest) (*domain.Decision, error) {
	// Set timeout
	ctxWithTimeout, cancel := context.WithTimeout(ctx, e.Config.DecisionTimeout)
	defer cancel()

	// 1. Validate request
	if err := e.validateRequest(req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// 2. Retrieve signal
	signal, err := e.getSignalForDecision(ctxWithTimeout, req.SignalID)
	if err != nil {
		return nil, fmt.Errorf("failed to get signal: %w", err)
	}

	// 3. Build decision context
	decisionCtx, err := e.ContextEngine.BuildDecisionContext(
		ctxWithTimeout,
		req.TenantID,
		e.extractUserIDFromSignal(signal),
		[]*domain.Signal{signal},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to build context: %w", err)
	}

	// 4. Get system state for policy evaluation
	systemState, err := e.ContextEngine.GetSystemState(ctxWithTimeout, req.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get system state: %w", err)
	}

	// 5. Generate potential actions (ML models, rules, heuristics)
	actions, err := e.generateActions(ctxWithTimeout, req, signal, decisionCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to generate actions: %w", err)
	}

	// 6. Evaluate policies
	policyResult, err := e.PolicyEngine.EvaluatePolicies(ctxWithTimeout, &domain.Decision{
		DecisionType:   req.DecisionType,
		Recommendation: actions[0], // will refine
		Context:        decisionCtx,
	}, systemState)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate policies: %w", err)
	}

	// 7. Select best action considering policies
	bestAction, confidence := e.selectBestAction(actions, policyResult)
	if bestAction == nil {
		return nil, domain.NewDecisionError(domain.ErrPolicyViolation,
			"all actions blocked by policy", nil)
	}

	// 8. Simulate if requested
	var simulationResults *domain.SimulationResults
	if req.Simulate {
		simulationResults, err = e.simulateDecision(ctxWithTimeout, bestAction, decisionCtx)
		if err != nil {
			return nil, fmt.Errorf("simulation failed: %w", err)
		}
	}

	// 9. Create decision object
	decision := &domain.Decision{
		ID:                uuid.New().String(),
		DecisionType:      req.DecisionType,
		Tenant:            req.TenantID,
		RequestID:         req.SignalID,
		Timestamp:         time.Now(),
		Context:           decisionCtx,
		Recommendation:    bestAction,
		Confidence:        confidence,
		RiskScore:         e.computeRiskScore(bestAction, decisionCtx),
		PoliciesApplied:   e.extractPolicyIDs(policyResult.AllowedPolicies),
		PoliciesBlocked:   e.extractPolicyIDs(policyResult.BlockedPolicies),
		SimulationResults: simulationResults,
		Status:            domain.DecisionStatusPending,
		TTL:               1 * time.Hour, // decisions valid for 1 hour
		IsReverTible:      true,
	}

	// 10. Generate explanation
	explanation, err := e.ExplanationEngine.GenerateExplanation(decision)
	if err == nil {
		decision.Explanation = explanation
	}

	// 11. Create execution plan
	executionPlan, err := e.createExecutionPlan(ctxWithTimeout, decision)
	if err != nil {
		return nil, fmt.Errorf("failed to create execution plan: %w", err)
	}
	decision.ExecutionPlan = executionPlan

	// 12. Check if human approval needed
	if decision.RiskScore > e.Config.RequireHumanApprovalAboveRisk {
		decision.Status = domain.DecisionStatusDeferred
		e.Logger.Printf("Decision %s requires human approval (risk: %.2f)\n", decision.ID, decision.RiskScore)
	} else if !req.Urgent {
		decision.Status = domain.DecisionStatusApproved
	}

	// 13. Persist decision
	if err := e.DecisionStore.SaveDecision(ctxWithTimeout, decision); err != nil {
		return nil, fmt.Errorf("failed to save decision: %w", err)
	}

	// 14. Execute if approved and not urgent
	if decision.Status == domain.DecisionStatusApproved {
		_, err := e.ExecutionEngine.ExecuteDecision(ctxWithTimeout, decision)
		if err != nil {
			e.Logger.Printf("Warning: decision execution failed: %v\n", err)
			decision.Status = domain.DecisionStatusFailed
		} else {
			decision.Status = domain.DecisionStatusExecuted
			decision.ExecutedAt = ptrTime(time.Now())
		}
	}

	return decision, nil
}

// RollbackDecision reverts a previous decision
func (e *DecisionEngineImpl) RollbackDecision(ctx context.Context, decisionID string) error {
	ctxWithTimeout, cancel := context.WithTimeout(ctx, e.Config.RollbackTimeout)
	defer cancel()

	decision, err := e.DecisionStore.GetDecision(ctxWithTimeout, decisionID)
	if err != nil {
		return fmt.Errorf("failed to get decision: %w", err)
	}

	// Check if reversible
	if !decision.IsReverTible {
		return domain.NewDecisionError(domain.ErrExecutionFailed,
			"decision is not reversible", nil)
	}

	// Execute rollback
	if err := e.ExecutionEngine.RollbackExecution(ctxWithTimeout, decisionID); err != nil {
		return fmt.Errorf("rollback failed: %w", err)
	}

	// Update decision status
	decision.Status = domain.DecisionStatusRolledBack
	decision.RolledBackAt = ptrTime(time.Now())

	if err := e.DecisionStore.SaveDecision(ctxWithTimeout, decision); err != nil {
		return fmt.Errorf("failed to update decision: %w", err)
	}

	return nil
}

// GetDecision retrieves a decision
func (e *DecisionEngineImpl) GetDecision(ctx context.Context, decisionID string) (*domain.Decision, error) {
	return e.DecisionStore.GetDecision(ctx, decisionID)
}

// GetState returns current system state
func (e *DecisionEngineImpl) GetState(ctx context.Context, tenantID string) (*domain.SystemState, error) {
	return e.ContextEngine.GetSystemState(ctx, tenantID)
}

// Private helper methods

func (e *DecisionEngineImpl) validateRequest(req *domain.DecisionRequest) error {
	if req.ID == "" {
		return fmt.Errorf("request ID required")
	}
	if req.TenantID == "" {
		return fmt.Errorf("tenant ID required")
	}
	if req.SignalID == "" {
		return fmt.Errorf("signal ID required")
	}
	if req.DecisionType == "" {
		return fmt.Errorf("decision type required")
	}
	return nil
}

func (e *DecisionEngineImpl) getSignalForDecision(ctx context.Context, signalID string) (*domain.Signal, error) {
	// Implementation depends on signal store
	// For now, return placeholder
	return &domain.Signal{
		ID: signalID,
	}, nil
}

func (e *DecisionEngineImpl) extractUserIDFromSignal(signal *domain.Signal) string {
	if userID, ok := signal.Data["user_id"]; ok {
		return userID.(string)
	}
	return "anonymous"
}

func (e *DecisionEngineImpl) generateActions(
	ctx context.Context,
	req *domain.DecisionRequest,
	signal *domain.Signal,
	decisionCtx *domain.DecisionContext,
) ([]*domain.ActionRecommendation, error) {
	// This would call ML models, rule engines, etc.
	// For now, return placeholder
	actions := []*domain.ActionRecommendation{
		{
			Action:     "allow",
			Priority:   domain.PriorityNormal,
			Parameters: map[string]interface{}{},
			Benefits:   []string{"low risk"},
			Risks:      []string{},
		},
	}
	return actions, nil
}

func (e *DecisionEngineImpl) selectBestAction(
	actions []*domain.ActionRecommendation,
	policyResult *policy.PolicyEvaluationResult,
) (*domain.ActionRecommendation, float64) {
	if !policyResult.Allowed {
		return nil, 0
	}
	if len(actions) > 0 {
		return actions[0], 0.85 // placeholder confidence
	}
	return nil, 0
}

func (e *DecisionEngineImpl) computeRiskScore(
	action *domain.ActionRecommendation,
	ctx *domain.DecisionContext,
) float64 {
	// Risk computation logic
	risk := 0.2 // base risk
	if ctx.UserState != nil {
		if ctx.UserState.RiskLevel == domain.RiskLevelHigh {
			risk += 0.3
		}
	}
	return risk
}

func (e *DecisionEngineImpl) simulateDecision(
	ctx context.Context,
	action *domain.ActionRecommendation,
	decisionCtx *domain.DecisionContext,
) (*domain.SimulationResults, error) {
	// Simulation logic
	return &domain.SimulationResults{
		SimulatedOutcome:   map[string]interface{}{},
		ExpectedMetrics:    map[string]float64{},
		SuccessProbability: 0.95,
		FailureScenarios:   []string{},
	}, nil
}

func (e *DecisionEngineImpl) extractPolicyIDs(policies []*domain.Policy) []string {
	ids := make([]string, len(policies))
	for i, p := range policies {
		ids[i] = p.ID
	}
	return ids
}

func (e *DecisionEngineImpl) createExecutionPlan(
	ctx context.Context,
	decision *domain.Decision,
) (*domain.ExecutionPlan, error) {
	// Create execution plan
	return &domain.ExecutionPlan{
		Steps:          []*domain.ExecutionStep{},
		Dependencies:   []*domain.StepDependency{},
		Timeout:        5 * time.Minute,
		MaxRetries:     3,
		IdempotencyKey: uuid.New().String(),
	}, nil
}

func ptrTime(t time.Time) *time.Time {
	return &t
}
