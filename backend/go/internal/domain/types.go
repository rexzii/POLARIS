package domain

import (
	"context"
	"time"
)

// Signal represents an inbound event from any source
type Signal struct {
	ID            string                 `json:"id"`
	Type          string                 `json:"type"`           // user_action, system_metric, business_event, external_feed
	Source        string                 `json:"source"`         // mobile, api, kafka-topic, sensor
	Tenant        string                 `json:"tenant"`         // multi-tenant isolation
	Timestamp     time.Time              `json:"timestamp"`      // when signal occurred
	ReceivedAt    time.Time              `json:"received_at"`    // when ingested
	Data          map[string]interface{} `json:"data"`           // signal payload
	Metadata      map[string]string      `json:"metadata"`       // correlation IDs, trace IDs
	IsLate        bool                   `json:"is_late"`        // late arrival detection
	IsOutOfOrder  bool                   `json:"is_out_of_order"` // ordering analysis
	Schema        string                 `json:"schema"`         // schema versioning
	Version       int                    `json:"version"`        // signal version
}

// SystemState captures the current global state
type SystemState struct {
	StateID         string                 `json:"state_id"`
	Timestamp       time.Time              `json:"timestamp"`
	GlobalMetrics   map[string]interface{} `json:"global_metrics"`   // CPU, latency, error rates
	UserStates      map[string]*UserState  `json:"user_states"`      // per-user session state
	EntityStates    map[string]*EntityState `json:"entity_states"`   // business entity states
	GeoContext      *GeoContext            `json:"geo_context"`      // geographic/environment info
	DependencyGraph *DependencyGraph       `json:"dependency_graph"` // service/resource deps
	DataLineage     *DataLineage           `json:"data_lineage"`     // track data provenance
}

// UserState tracks user/session context
type UserState struct {
	UserID            string                 `json:"user_id"`
	SessionID         string                 `json:"session_id"`
	LastActivity      time.Time              `json:"last_activity"`
	Location          string                 `json:"location"`
	Device            string                 `json:"device"`
	TrustScore        float64                `json:"trust_score"`     // 0-1
	BehaviorProfile   map[string]interface{} `json:"behavior_profile"`
	RiskLevel         string                 `json:"risk_level"` // low, medium, high, critical
	HistoricalActions []string               `json:"historical_actions"`
	Preferences       map[string]interface{} `json:"preferences"`
}

// EntityState represents business entity state (orders, accounts, resources)
type EntityState struct {
	EntityID     string                 `json:"entity_id"`
	EntityType   string                 `json:"entity_type"` // order, account, resource
	Status       string                 `json:"status"`
	Value        float64                `json:"value"`
	Metadata     map[string]interface{} `json:"metadata"`
	LastModified time.Time              `json:"last_modified"`
	Version      int                    `json:"version"`
}

// GeoContext provides geographic and environment awareness
type GeoContext struct {
	Region         string    `json:"region"`
	Country        string    `json:"country"`
	Timezone       string    `json:"timezone"`
	DataCenter     string    `json:"data_center"`
	EnvironmentTag string    `json:"environment_tag"` // prod, staging, canary
	Latitude       float64   `json:"latitude"`
	Longitude      float64   `json:"longitude"`
	Latency        int64     `json:"latency_ms"`      // network latency to origin
	Availability   float64   `json:"availability"`    // SLA % for region
}

// DependencyGraph tracks system dependencies
type DependencyGraph struct {
	Services       map[string]*ServiceDependency `json:"services"`
	Resources      map[string]*ResourceStatus    `json:"resources"`
	FailureChains  [][]string                    `json:"failure_chains"` // cascading failure paths
}

// ServiceDependency represents a dependency on external service
type ServiceDependency struct {
	ServiceName string  `json:"service_name"`
	IsHealthy   bool    `json:"is_healthy"`
	Latency     int64   `json:"latency_ms"`
	ErrorRate   float64 `json:"error_rate"` // 0-1
	Capacity    float64 `json:"capacity"`
}

// ResourceStatus tracks resource availability
type ResourceStatus struct {
	ResourceID string  `json:"resource_id"`
	Available  bool    `json:"available"`
	Usage      float64 `json:"usage"` // 0-1
	Quota      int64   `json:"quota"`
	Reserved   int64   `json:"reserved"`
}

// DataLineage tracks data provenance
type DataLineage struct {
	Sources       []string           `json:"sources"`       // original data sources
	Transformers  []string           `json:"transformers"`  // processing steps
	Confidence    float64            `json:"confidence"`    // overall confidence in data
	Freshness     time.Time          `json:"freshness"`     // when data was last updated
	SourceTrust   map[string]float64 `json:"source_trust"`  // per-source trust scores
}



// Policy defines hard rules and constraints
type Policy struct {
	ID              string              `json:"id"`
	Name            string              `json:"name"`
	Type            string              `json:"type"`           // safety, business, compliance, fairness
	Priority        int                 `json:"priority"`       // higher = checked first
	Enabled         bool                `json:"enabled"`
	Tenant          string              `json:"tenant"`
	Conditions      []*PolicyCondition  `json:"conditions"`
	Actions         []*PolicyAction     `json:"actions"`        // what to do if matched
	Exceptions      []string            `json:"exceptions"`     // allowed exceptions
	AuditLog        bool                `json:"audit_log"`      // always log if triggered
	Version         int                 `json:"version"`
	LastUpdated     time.Time           `json:"last_updated"`
	CreatedBy       string              `json:"created_by"`
	ApprovalStatus  string              `json:"approval_status"` // draft, approved, retired
	RegionSpecific  map[string]bool     `json:"region_specific"` // which regions apply to
}

// PolicyCondition specifies when a policy applies
type PolicyCondition struct {
	Field    string        `json:"field"`    // path to field (e.g., "user_state.risk_level")
	Operator string        `json:"operator"` // eq, gt, lt, in, regex, contains
	Value    interface{}   `json:"value"`
	Logic    string        `json:"logic"` // and, or
}

// PolicyAction specifies what happens when policy matches
type PolicyAction struct {
	Type       string                 `json:"type"`        // block, allow, defer, log, escalate
	Parameters map[string]interface{} `json:"parameters"`  // action-specific params
	Feedback   string                 `json:"feedback"`    // user-facing message (if block)
}

// Decision is the core output of the decision engine
type Decision struct {
	ID                    string                   `json:"id"`
	DecisionType          string                   `json:"decision_type"`         // pricing, fraud, routing, scaling
	Tenant                string                   `json:"tenant"`
	RequestID             string                   `json:"request_id"`            // correlation to input signal
	Timestamp             time.Time                `json:"timestamp"`
	Context               *DecisionContext         `json:"context"`               // structured context at decision time
	Recommendation        *ActionRecommendation    `json:"recommendation"`        // the actual decision
	Confidence            float64                  `json:"confidence"`            // 0-1 confidence in decision
	RiskScore             float64                  `json:"risk_score"`            // 0-1 risk assessment
	PoliciesApplied       []string                 `json:"policies_applied"`      // which policies affected this decision
	PoliciesBlocked       []string                 `json:"policies_blocked"`      // which policies blocked actions
	SimulationResults     *SimulationResults       `json:"simulation_results"`    // if simulated before execution
	Explanation           *DecisionExplanation     `json:"explanation"`           // why this decision was made
	ExecutionPlan         *ExecutionPlan           `json:"execution_plan"`        // how to execute
	Status                string                   `json:"status"`                // pending, approved, executed, rolled_back
	ExecutedAt            *time.Time               `json:"executed_at"`
	RolledBackAt          *time.Time               `json:"rolled_back_at"`
	Outcome               *DecisionOutcome         `json:"outcome"`               // measured after execution
	TTL                   time.Duration            `json:"ttl"`                   // decision validity window
	IsReverTible          bool                     `json:"is_revertible"`         // can be rolled back
	ApprovalTrace         []*ApprovalStep          `json:"approval_trace"`        // approval history
}

// DecisionContext captures state at decision time
type DecisionContext struct {
	UserState       *UserState     `json:"user_state"`
	SystemState     *SystemState   `json:"system_state"`
	Temporal        *TemporalInfo  `json:"temporal"`
	SignalsConsidered []string     `json:"signals_considered"` // IDs of signals that were analyzed
}

// TemporalInfo provides temporal context
type TemporalInfo struct {
	CurrentTime       time.Time `json:"current_time"`
	TimeOfDay         string    `json:"time_of_day"` // peak, off-peak, night
	DayOfWeek         string    `json:"day_of_week"`
	IsHoliday         bool      `json:"is_holiday"`
	TrendDirection    string    `json:"trend_direction"` // increasing, decreasing, stable
	SeasonalFactor    float64   `json:"seasonal_factor"`
	PreviousActivity  []string  `json:"previous_activity"` // recent user actions
}

// ActionRecommendation is what the engine decides to do
type ActionRecommendation struct {
	Action          string                 `json:"action"`               // scale_up, apply_discount, block_user, reroute_traffic
	Priority        string                 `json:"priority"`             // immediate, high, normal, low
	Parameters      map[string]interface{} `json:"parameters"`           // action-specific configuration
	CostEstimate    float64                `json:"cost_estimate"`        // financial impact
	LatencyEstimate int64                  `json:"latency_estimate_ms"` // latency impact
	Benefits        []string               `json:"benefits"`             // why this is recommended
	Risks           []string               `json:"risks"`                // potential negative outcomes
	Alternatives    []*ActionRecommendation `json:"alternatives"`        // other options considered
}

// SimulationResults shows outcome if action is taken
type SimulationResults struct {
	SimulatedOutcome map[string]interface{} `json:"simulated_outcome"`
	ExpectedMetrics  map[string]float64     `json:"expected_metrics"`
	SuccessProbability float64              `json:"success_probability"`
	FailureScenarios []string               `json:"failure_scenarios"`
}

// DecisionExplanation makes the decision interpretable
type DecisionExplanation struct {
	Summary             string                 `json:"summary"`             // 1-2 sentences
	SignalContribution  map[string]float64     `json:"signal_contribution"` // which signals mattered most
	ContextFactors      []string               `json:"context_factors"`     // relevant context
	PolicyImpact        []string               `json:"policy_impact"`       // which policies affected decision
	AlternativesRejected []RejectionReason    `json:"alternatives_rejected"`
	ConfidenceExplanation string               `json:"confidence_explanation"`
	DataQuality         string                 `json:"data_quality"` // high, medium, low
	ModelUsed           string                 `json:"model_used"`   // which model/algo was used
}

// RejectionReason explains why an alternative was not chosen
type RejectionReason struct {
	Alternative string `json:"alternative"`
	Reason      string `json:"reason"`
	Confidence  float64 `json:"confidence"`
}

// ExecutionPlan specifies how to execute the decision
type ExecutionPlan struct {
	Steps               []*ExecutionStep         `json:"steps"`
	Dependencies        []*StepDependency        `json:"dependencies"`
	Rollback            *RollbackPlan            `json:"rollback"`
	HealthCheck         *HealthCheckPlan         `json:"health_check"`
	CompensatingActions []*CompensatingAction    `json:"compensating_actions"`
	Timeout             time.Duration            `json:"timeout"`
	MaxRetries          int                      `json:"max_retries"`
	IdempotencyKey      string                   `json:"idempotency_key"`
}

// ExecutionStep is a single step in execution
type ExecutionStep struct {
	StepID       string                 `json:"step_id"`
	Order        int                    `json:"order"`
	Service      string                 `json:"service"`       // which service executes this
	Action       string                 `json:"action"`
	Parameters   map[string]interface{} `json:"parameters"`
	TimeoutMs    int64                  `json:"timeout_ms"`
	RetryPolicy  *RetryPolicy           `json:"retry_policy"`
	Expected     map[string]interface{} `json:"expected"`      // expected result
}

// StepDependency shows execution order constraints
type StepDependency struct {
	From string `json:"from"`
	To   string `json:"to"`
	Type string `json:"type"` // must_complete, must_succeed
}

// RetryPolicy controls retry behavior
type RetryPolicy struct {
	MaxAttempts      int           `json:"max_attempts"`
	InitialBackoff   time.Duration `json:"initial_backoff"`
	MaxBackoff       time.Duration `json:"max_backoff"`
	BackoffMultiplier float64      `json:"backoff_multiplier"`
}

// RollbackPlan specifies how to undo the decision
type RollbackPlan struct {
	Strategy         string               `json:"strategy"`          // automatic, manual, none
	Steps            []*ExecutionStep     `json:"steps"`
	TimeToRollback   time.Duration        `json:"time_to_rollback"`
	StatePreservation map[string]interface{} `json:"state_preservation"` // snapshots for rollback
}

// HealthCheckPlan verifies decision success
type HealthCheckPlan struct {
	Checks        []*HealthCheck `json:"checks"`
	Interval      time.Duration  `json:"interval"`
	Duration      time.Duration  `json:"duration"`
	FailThreshold float64        `json:"fail_threshold"` // % of checks that must pass
}

// HealthCheck verifies specific metric
type HealthCheck struct {
	Name      string      `json:"name"`
	Metric    string      `json:"metric"`
	Operator  string      `json:"operator"` // eq, gt, lt, in
	Expected  interface{} `json:"expected"`
	Timeout   time.Duration `json:"timeout"`
}

// CompensatingAction is taken if something goes wrong
type CompensatingAction struct {
	TriggerCondition string                 `json:"trigger_condition"` // condition that triggers compensation
	Action           string                 `json:"action"`
	Parameters       map[string]interface{} `json:"parameters"`
}

// DecisionOutcome measures results after execution
type DecisionOutcome struct {
	ExecutionID          string                 `json:"execution_id"`
	ActualMetrics        map[string]float64     `json:"actual_metrics"`
	Success              bool                   `json:"success"`
	FailureReason        string                 `json:"failure_reason"` // if failed
	CompensationApplied  bool                   `json:"compensation_applied"`
	TimeToComplete       time.Duration          `json:"time_to_complete"`
	CostActual           float64                `json:"cost_actual"`
	LatencyActual        int64                  `json:"latency_actual_ms"`
	Reward               float64                `json:"reward"`               // ML feedback signal
	Penalty              float64                `json:"penalty"`              // if negative outcome
	LearningSignal       map[string]interface{} `json:"learning_signal"`      // for continuous improvement
}

// ApprovalStep tracks human approval
type ApprovalStep struct {
	Timestamp   time.Time `json:"timestamp"`
	ApprovedBy  string    `json:"approved_by"` // user ID
	Action      string    `json:"action"`      // approved, rejected, deferred
	Reason      string    `json:"reason"`
	Comments    string    `json:"comments"`
}

// DecisionRequest is input to the decision engine
type DecisionRequest struct {
	ID             string                 `json:"id"`
	TenantID       string                 `json:"tenant_id"`
	SignalID       string                 `json:"signal_id"`           // which signal triggered this
	DecisionType   string                 `json:"decision_type"`       // pricing, fraud, routing, etc
	Urgent         bool                   `json:"urgent"`
	Simulate       bool                   `json:"simulate"`            // simulate without executing
	Constraints    map[string]interface{} `json:"constraints"`         // optimization constraints
	Objectives     []string               `json:"objectives"`          // maximize/minimize what
	Metadata       map[string]string      `json:"metadata"`            // correlation IDs, etc
	Timeout        time.Duration          `json:"timeout"`
}

// Engine interface defines contract for decision engine
type DecisionEngine interface {
	// MakeDecision takes request and returns decision
	MakeDecision(ctx context.Context, req *DecisionRequest) (*Decision, error)
	
	// GetState returns current system state
	GetState(ctx context.Context, tenantID string) (*SystemState, error)
	
	// ExecuteDecision executes a previously made decision
	ExecuteDecision(ctx context.Context, decision *Decision) error
	
	// RollbackDecision reverts a decision
	RollbackDecision(ctx context.Context, decisionID string) error
	
	// GetDecision retrieves a decision by ID
	GetDecision(ctx context.Context, decisionID string) (*Decision, error)
}
