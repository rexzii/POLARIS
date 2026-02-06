# Polaris Development Guide

## 🎯 Next Steps: Implementation Roadmap

This guide shows **exactly what to implement** to take Polaris from architecture to production.

---

## Phase 1: Core Infrastructure (Week 1-2)

### 1.1 PostgreSQL Storage Layer
**Where**: `backend/go/pkg/storage/postgres.go`
**What to implement**:
```go
type PostgresStore struct {
    db *sql.DB
}

func (s *PostgresStore) SaveSignal(ctx context.Context, signal *Signal) error {
    // INSERT INTO signals (id, type, source, tenant_id, data, ...)
}

func (s *PostgresStore) GetSignal(ctx context.Context, signalID string) (*Signal, error) {
    // SELECT * FROM signals WHERE id = $1
}

func (s *PostgresStore) SaveDecision(ctx context.Context, decision *Decision) error {
    // INSERT INTO decisions (id, tenant_id, recommendation, ...)
}

func (s *PostgresStore) GetDecision(ctx context.Context, decisionID string) (*Decision, error) {
    // SELECT * FROM decisions WHERE id = $1
}

func (s *PostgresStore) SavePolicy(ctx context.Context, policy *Policy) error {
    // INSERT INTO policies (...)
}

func (s *PostgresStore) GetPolicy(ctx context.Context, policyID string) (*Policy, error) {
    // SELECT * FROM policies WHERE id = $1
}
```

**Database migrations** (`infra/migrations/001_init.sql`):
```sql
CREATE TABLE signals (
    id VARCHAR PRIMARY KEY,
    type VARCHAR NOT NULL,
    source VARCHAR,
    tenant_id VARCHAR NOT NULL,
    data JSONB,
    metadata JSONB,
    timestamp TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    INDEX idx_tenant_type (tenant_id, type),
    INDEX idx_timestamp (timestamp)
);

CREATE TABLE decisions (
    id VARCHAR PRIMARY KEY,
    tenant_id VARCHAR NOT NULL,
    decision_type VARCHAR NOT NULL,
    status VARCHAR NOT NULL,
    recommendation JSONB,
    confidence FLOAT,
    risk_score FLOAT,
    explanation JSONB,
    executed_at TIMESTAMP,
    rolled_back_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    INDEX idx_tenant (tenant_id),
    INDEX idx_status (status)
);

CREATE TABLE policies (
    id VARCHAR PRIMARY KEY,
    tenant_id VARCHAR,
    name VARCHAR NOT NULL,
    type VARCHAR NOT NULL,
    enabled BOOLEAN DEFAULT TRUE,
    priority INT,
    conditions JSONB,
    actions JSONB,
    created_at TIMESTAMP DEFAULT NOW()
);
```

### 1.2 Redis Caching Layer
**Where**: `backend/go/pkg/storage/redis.go`
**What to implement**:
```go
type RedisCache struct {
    client *redis.Client
}

func (r *RedisCache) GetSystemState(ctx context.Context, tenantID string) (*SystemState, error) {
    // GET system_state:{tenantID}
    // Parse JSON
}

func (r *RedisCache) SetSystemState(ctx context.Context, state *SystemState) error {
    // SET system_state:{tenantID} (with TTL)
}

func (r *RedisCache) GetUserState(ctx context.Context, tenantID, userID string) (*UserState, error) {
    // GET user_state:{tenantID}:{userID}
}

func (r *RedisCache) SetUserState(ctx context.Context, tenantID string, state *UserState) error {
    // SET user_state:{tenantID}:{userID}
}

// Cache invalidation functions
func (r *RedisCache) InvalidateUserState(ctx context.Context, tenantID, userID string) error {
    // DEL user_state:{tenantID}:{userID}
}
```

### 1.3 Kafka Signal Ingestion
**Where**: `backend/go/pkg/kafka/consumer.go`
**What to implement**:
```go
type KafkaSignalIngester struct {
    reader *kafka.Reader
    ch     chan *Signal
}

func NewKafkaSignalIngester(brokers []string) *KafkaSignalIngester {
    // Create kafka.Reader with "signals" topic
}

func (k *KafkaSignalIngester) IngestSignal(ctx context.Context, signal *Signal) error {
    // Write to Kafka topic
}

func (k *KafkaSignalIngester) Stream(ctx context.Context) (<-chan *Signal, error) {
    // Return channel that yields signals from Kafka
    go func() {
        for {
            msg, err := k.reader.ReadMessage(ctx)
            if err != nil {
                continue
            }
            var signal Signal
            json.Unmarshal(msg.Value, &signal)
            k.ch <- &signal
        }
    }()
    return k.ch, nil
}

func (k *KafkaSignalIngester) Close() error {
    return k.reader.Close()
}
```

---

## Phase 2: Context & State Engine (Week 2-3)

### 2.1 Context Engine Implementation
**Where**: `backend/go/internal/context/engine.go`
**What to implement**:
```go
type ContextEngineImpl struct {
    stateStore StateStore
    cache      *RedisCache
    logger     *log.Logger
}

func (e *ContextEngineImpl) BuildDecisionContext(
    ctx context.Context,
    tenantID, userID string,
    signals []*Signal,
) (*DecisionContext, error) {
    // 1. Get user state
    userState, _ := e.GetUserState(ctx, tenantID, userID)
    
    // 2. Get system state
    systemState, _ := e.GetSystemState(ctx, tenantID)
    
    // 3. Build temporal context
    temporal := e.buildTemporalContext()
    
    // 4. Add signal information
    signalIDs := make([]string, len(signals))
    for i, s := range signals {
        signalIDs[i] = s.ID
    }
    
    return &DecisionContext{
        UserState: userState,
        SystemState: systemState,
        Temporal: temporal,
        SignalsConsidered: signalIDs,
    }, nil
}

func (e *ContextEngineImpl) buildTemporalContext() *TemporalInfo {
    now := time.Now()
    return &TemporalInfo{
        CurrentTime: now,
        TimeOfDay: getTimeOfDay(now),
        DayOfWeek: now.Weekday().String(),
        IsHoliday: isHoliday(now),
        TrendDirection: "stable", // TODO: compute from metrics
        SeasonalFactor: 1.0,
    }
}
```

### 2.2 Truth Engine (Conflict Resolution)
**Where**: `backend/go/internal/context/truth_engine.go`
**What to implement**:
```go
type TruthEngineImpl struct {
    trustScores map[string]float64
    store       StateStore
}

func (t *TruthEngineImpl) GetTruth(
    ctx context.Context,
    factID string,
) (interface{}, float64, error) {
    // Get highest-confidence version of fact
    // Return: value, confidence, error
}

func (t *TruthEngineImpl) ResolveConflict(
    ctx context.Context,
    sources map[string]interface{},
    trustScores map[string]float64,
) (interface{}, float64, error) {
    // Weighted average based on trust scores
    // Return best estimate with confidence
}

func (t *TruthEngineImpl) ComputeConfidence(
    ctx context.Context,
    dataID string,
) (float64, error) {
    // Compute from:
    // - Source trust scores
    // - Data freshness
    // - Conflict levels
    // - Redundancy
}
```

---

## Phase 3: Policy Engine (Week 3-4)

### 3.1 Policy Evaluation
**Where**: `backend/go/internal/policy/engine.go`
**What to implement**:
```go
type PolicyEngineImpl struct {
    registry PolicyRegistry
    safety   SafetyGuard
    logger   *log.Logger
}

func (p *PolicyEngineImpl) EvaluatePolicies(
    ctx context.Context,
    decision *Decision,
    state *SystemState,
) (*PolicyEvaluationResult, error) {
    // 1. Get applicable policies
    policies, _ := p.registry.ListPolicies(
        ctx,
        decision.Tenant,
        "",
        true,
    )
    
    // 2. Evaluate each policy
    result := &PolicyEvaluationResult{
        Allowed: true,
    }
    
    for _, policy := range policies {
        if p.policyMatches(policy, decision, state) {
            if policy.Type == "safety" {
                result.BlockedPolicies = append(result.BlockedPolicies, policy)
                result.Allowed = false
            } else if policy.Type == "business" {
                result.AllowedPolicies = append(result.AllowedPolicies, policy)
            }
        }
    }
    
    return result, nil
}

func (p *PolicyEngineImpl) policyMatches(
    policy *Policy,
    decision *Decision,
    state *SystemState,
) bool {
    // Evaluate all conditions
    for _, condition := range policy.Conditions {
        if !p.evaluateCondition(condition, decision, state) {
            return false
        }
    }
    return true
}

func (p *PolicyEngineImpl) evaluateCondition(
    cond *PolicyCondition,
    decision *Decision,
    state *SystemState,
) bool {
    // Get value from decision/state
    // Compare using operator (eq, gt, lt, in, regex)
    // Return result
}
```

### 3.2 Safety Guard
**Where**: `backend/go/internal/policy/safety.go`
**What to implement**:
```go
type SafetyGuardImpl struct {
    rules []*SafetyRule
}

func (s *SafetyGuardImpl) CheckHardSafetyRules(
    ctx context.Context,
    decision *Decision,
    userState *UserState,
) error {
    // Check each safety rule
    for _, rule := range s.rules {
        if s.evaluateRule(rule, decision, userState) {
            return NewDecisionError(
                ErrPolicyViolation,
                fmt.Sprintf("Safety rule violated: %s", rule.Name),
                nil,
            )
        }
    }
    return nil
}

// Example safety rules:
// - Never allow negative prices
// - Never delete user accounts without 30-day hold
// - Never bypass fraud detection
// - Never allow >100% discount
```

---

## Phase 4: Execution Engine (Week 4-5)

### 4.1 Execution Engine
**Where**: `backend/go/internal/execution/engine.go`
**What to implement**:
```go
type ExecutionEngineImpl struct {
    logStore       ExecutionLogStore
    stepExecutor   StepExecutor
    healthChecker  HealthCheckExecutor
    rateLimiter    RateLimiter
    scheduler      PriorityScheduler
}

func (e *ExecutionEngineImpl) ExecuteDecision(
    ctx context.Context,
    decision *Decision,
) (string, error) {
    executionID := uuid.New().String()
    plan := decision.ExecutionPlan
    
    for _, step := range plan.Steps {
        // Execute each step
        result, err := e.stepExecutor.ExecuteStep(ctx, step)
        if err != nil {
            // Log error
            // Check if should rollback
            if shouldRollback(err) {
                e.RollbackExecution(ctx, executionID)
            }
            return "", err
        }
        
        // Log execution
        e.logStore.LogExecution(executionID, step.StepID, result)
    }
    
    // Run health checks
    healthResults, _ := e.healthChecker.ExecuteHealthChecks(
        ctx,
        decision,
        plan.HealthCheck,
    )
    
    if !isHealthy(healthResults) {
        e.RollbackExecution(ctx, executionID)
        return "", errors.New("health check failed")
    }
    
    return executionID, nil
}

func (e *ExecutionEngineImpl) RollbackExecution(
    ctx context.Context,
    executionID string,
) error {
    // Get execution log
    // Execute rollback steps in reverse
    // Restore previous state
}
```

### 4.2 Distributed Command Executor
**Where**: `backend/go/internal/execution/executor.go`
**What to implement**:
```go
type DistributedExecutorImpl struct {
    clients map[string]ServiceClient
}

func (d *DistributedExecutorImpl) ExecuteCommand(
    ctx context.Context,
    service string,
    step *ExecutionStep,
) (*CommandResult, error) {
    client := d.clients[service]
    
    result, err := client.Call(ctx, &grpc.ExecutionRequest{
        Action:     step.Action,
        Parameters: step.Parameters,
    })
    
    return &CommandResult{
        Service: service,
        Status:  "success",
        Output:  result,
    }, nil
}
```

---

## Phase 5: Explainability Engine (Week 5)

### 5.1 Explanation Generation
**Where**: `backend/go/internal/explain/engine.go`
**What to implement**:
```go
type ExplanationEngineImpl struct {
    tracer  DecisionTracer
    logger  *log.Logger
}

func (e *ExplanationEngineImpl) GenerateExplanation(
    decision *Decision,
) (*DecisionExplanation, error) {
    return &DecisionExplanation{
        Summary: e.generateSummary(decision),
        SignalContribution: e.computeSignalContribution(decision),
        ContextFactors: e.extractContextFactors(decision),
        PolicyImpact: extractPolicyNames(decision.PoliciesApplied),
        AlternativesRejected: e.explainAlternatives(decision),
        ConfidenceExplanation: e.explainConfidence(decision),
        DataQuality: e.assessDataQuality(decision),
        ModelUsed: "pricing_ml_v3", // TODO: from model
    }, nil
}

func (e *ExplanationEngineImpl) generateSummary(d *Decision) string {
    // Generate 1-2 sentence human-readable summary
    return fmt.Sprintf(
        "Applied %s to %s because %s",
        d.Recommendation.Action,
        d.Context.UserState.UserID,
        e.extractTopReasons(d),
    )
}

func (e *ExplanationEngineImpl) computeSignalContribution(
    d *Decision,
) map[string]float64 {
    // Based on model feature importance
    // Return: {"user_segment": 0.4, "time_of_day": 0.25, ...}
}
```

---

## Phase 6: Integration & Wiring (Week 6)

### 6.1 Main Application Setup
**Where**: `backend/go/cmd/decision-engine/main.go`
**What to update**:
```go
func main() {
    // 1. Load configuration
    config := loadConfig()
    
    // 2. Initialize PostgreSQL
    pgStore := postgres.NewPostgresStore(config.DatabaseURL)
    defer pgStore.Close()
    
    // 3. Initialize Redis
    redisCache := redis.NewRedisCache(config.RedisURL)
    
    // 4. Initialize Kafka
    kafkaIngester := kafka.NewKafkaSignalIngester(config.KafkaBrokers)
    defer kafkaIngester.Close()
    
    // 5. Initialize engines
    contextEngine := context.NewContextEngine(pgStore, redisCache)
    truthEngine := context.NewTruthEngine(pgStore)
    policyEngine := policy.NewPolicyEngine(pgStore)
    safetyGuard := policy.NewSafetyGuard()
    executionEngine := execution.NewExecutionEngine(pgStore)
    explainEngine := explain.NewExplanationEngine()
    
    // 6. Create decision engine
    factory := &engine.EngineFactory{
        Config: engine.DefaultEngineConfig(),
    }
    decisionEngine, _ := factory.CreateEngine(
        kafkaIngester,
        contextEngine,
        truthEngine,
        policyEngine,
        safetyGuard,
        executionEngine,
        explainEngine,
        pgStore,
    )
    
    // 7. Start signal ingestion in background
    go func() {
        signals, _ := kafkaIngester.Stream(context.Background())
        for signal := range signals {
            // Process signal
            req := &DecisionRequest{
                SignalID: signal.ID,
                DecisionType: detectDecisionType(signal),
            }
            decisionEngine.MakeDecision(context.Background(), req)
        }
    }()
    
    // 8. Start HTTP server
    startHTTPServer(decisionEngine)
}
```

---

## 🧪 Testing Strategy

### Unit Tests (internal tests)
```go
// internal/engine/decision_engine_test.go
func TestMakeDecision_ValidRequest(t *testing.T) {
    mockSignalIngester := &MockSignalIngester{}
    mockContextEngine := &MockContextEngine{}
    // ... setup

    engine := &DecisionEngineImpl{
        SignalIngester: mockSignalIngester,
        ContextEngine: mockContextEngine,
        // ...
    }

    decision, err := engine.MakeDecision(ctx, &DecisionRequest{
        ID: "req_1",
        TenantID: "tenant_1",
        SignalID: "sig_1",
        DecisionType: "pricing",
    })

    assert.NoError(t, err)
    assert.NotNil(t, decision)
    assert.Equal(t, "pricing", decision.DecisionType)
}
```

### Integration Tests
```go
// tests/integration/e2e_test.go
func TestDecisionFlow_End2End(t *testing.T) {
    // 1. Start real services (docker-compose)
    // 2. Create signal via Kafka
    // 3. Call decision engine
    // 4. Verify decision made
    // 5. Verify execution
    // 6. Verify persistence
}
```

---

## 🚀 Deployment Steps

### 1. Build Docker Image
```bash
cd backend/go
docker build -f ../../infra/docker/Dockerfile.engine -t polaris:dev .
```

### 2. Run Locally
```bash
docker-compose -f infra/docker/docker-compose.yml up
```

### 3. Deploy to Kubernetes
```bash
kubectl apply -f infra/kubernetes/decision-engine.yaml
```

---

## 📊 Metrics to Track

```go
type Metrics struct {
    DecisionsPerSecond    float64
    DecisionLatencyMs     float64 // p50, p95, p99
    PolicyViolations      int64
    ExecutedSuccessfully  int64
    RolledBack            int64
    ErrorRate             float64
    CacheHitRate          float64
    AvgConfidenceScore    float64
}
```

---

## ✓ Verification Checklist

- [ ] All database migrations run successfully
- [ ] PostgreSQL stores and retrieves data
- [ ] Redis caching works with TTL
- [ ] Kafka producer/consumer working
- [ ] Signal ingestion pipeline running
- [ ] Context engine builds complete context
- [ ] Policy engine evaluates correctly
- [ ] Decision engine makes decisions
- [ ] Execution engine executes steps
- [ ] Rollback works for all decisions
- [ ] Explanation engine generates text
- [ ] REST API returns correct responses
- [ ] Multi-tenant isolation working
- [ ] High availability (3+ replicas)
- [ ] Auto-scaling working
- [ ] Metrics being collected

---

You now have a complete roadmap for implementing Polaris from design to production! 🚀
