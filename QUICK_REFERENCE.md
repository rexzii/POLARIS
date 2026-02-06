# Polaris Quick Reference Guide

## 📋 File Map - Where to Find What

### Domain Models
```
backend/go/internal/domain/
├── types.go              # All core domain types
├── errors.go             # Error definitions
├── constants.go          # Constants (SignalType, DecisionType, etc.)
└── stores.go             # Persistence interfaces
```

### Signal Ingestion
```
backend/go/internal/ingestion/
└── types.go              # Signal ingestion interfaces & types
```

### Context & State
```
backend/go/internal/context/
└── types.go              # Context engine & state tracking interfaces
```

### Policy & Safety
```
backend/go/internal/policy/
└── types.go              # Policy engine & enforcement interfaces
```

### Decision Engine (Core)
```
backend/go/internal/engine/
├── decision_engine.go    # ⭐ Main DecisionEngineImpl
└── factory.go            # Engine builder & configuration
```

### Execution
```
backend/go/internal/execution/
└── types.go              # Execution engine interfaces
```

### Explainability
```
backend/go/internal/explain/
└── types.go              # Explanation engine interfaces
```

### REST API
```
api/typescript/src/
└── index.ts              # ⭐ Express API server
```

### ML Decision Models
```
backend/python/decision_logic/
└── models.py             # ⭐ Pricing, Fraud, Routing models
```

### Infrastructure
```
infra/
├── docker/docker-compose.yml       # Full stack (dev)
├── docker/Dockerfile.engine        # Go build
└── kubernetes/decision-engine.yaml # K8s (prod)
```

### Documentation
```
docs/
├── architecture/ARCHITECTURE.md     # System design (1000+ lines)
├── api/API.md                       # API reference (800+ lines)
└── README.md                        # Project guide (1000+ lines)
```

---

## 🔄 Control Flow

### Decision Creation Flow
```
HTTP POST /api/v1/decisions
    ↓
DecisionRequest validation
    ↓
DecisionEngineImpl.MakeDecision()
    ├─ Fetch signal
    ├─ ContextEngine.BuildDecisionContext()
    ├─ PolicyEngine.EvaluatePolicies()
    ├─ Select best action
    ├─ ExplanationEngine.GenerateExplanation()
    ├─ Create ExecutionPlan
    ├─ ExecutionEngine.ExecuteDecision()
    └─ Persist Decision
    ↓
Response: Decision with recommendation + explanation
```

### Decision Execution Flow
```
Decision.Status = PENDING
    ↓
ExecutionEngine.ExecuteDecision()
    ├─ For each ExecutionStep:
    │   ├─ Execute step
    │   ├─ Verify result
    │   └─ Check health
    ├─ HealthCheckExecutor.ExecuteHealthChecks()
    └─ Return ExecutionStatus
    ↓
Decision.Status = EXECUTED
    ↓
Learning loop captures outcome
```

### Rollback Flow
```
POST /api/v1/decisions/{id}/rollback
    ↓
Check if reversible
    ↓
ExecutionEngine.RollbackExecution()
    ├─ Load previous execution steps
    ├─ Execute rollback steps in reverse
    ├─ Apply compensation actions
    └─ Health check restoration
    ↓
Decision.Status = ROLLED_BACK
```

---

## 🎯 Key Interfaces to Implement

### Signal Ingestion
```go
// TODO: Implement
type SignalIngester interface {
    IngestSignal(ctx context.Context, signal *Signal) error
    Stream(ctx context.Context) (<-chan *Signal, error)
}
```
**Location**: `internal/ingestion/types.go:25-32`
**Implementations needed**: Kafka consumer

### Context Engine
```go
// TODO: Implement
type ContextEngine interface {
    GetSystemState(ctx context.Context, tenantID string) (*SystemState, error)
    BuildDecisionContext(...) (*DecisionContext, error)
}
```
**Location**: `internal/context/types.go:10-20`
**Implementations needed**: PostgreSQL + Redis backed

### Policy Engine
```go
// TODO: Implement
type PolicyEngine interface {
    EvaluatePolicies(ctx context.Context, decision *Decision, ...) (*PolicyEvaluationResult, error)
}
```
**Location**: `internal/policy/types.go:10-15`
**Implementations needed**: Rule engine with PostgreSQL policies

### Execution Engine
```go
// TODO: Implement
type ExecutionEngine interface {
    ExecuteDecision(ctx context.Context, decision *Decision) (*ExecutionID, error)
}
```
**Location**: `internal/execution/types.go:20-30`
**Implementations needed**: Distributed command execution

---

## 🛠️ Main Components to Build

| Component | Language | Status | Priority | Lines |
|-----------|----------|--------|----------|-------|
| Signal Ingester (Kafka) | Go | ⏳ TODO | P1 | 500 |
| Context Engine (PostgreSQL) | Go | ⏳ TODO | P1 | 800 |
| Policy Engine | Go | ⏳ TODO | P1 | 600 |
| Execution Engine | Go | ⏳ TODO | P1 | 700 |
| Explanation Engine | Go | ⏳ TODO | P2 | 400 |
| ML Models | Python | ✅ DONE | P2 | 400 |
| REST API | TypeScript | ✅ DONE | P1 | 500 |
| Database Layer | Go | ⏳ TODO | P1 | 500 |
| Tests | Go | ⏳ TODO | P2 | 1000 |
| Dashboard | Angular | ⏳ TODO | P3 | 2000 |

---

## 📊 Decision Engine Main Entry Point

**File**: [backend/go/internal/engine/decision_engine.go](backend/go/internal/engine/decision_engine.go)

### Key Method
```go
func (e *DecisionEngineImpl) MakeDecision(
    ctx context.Context, 
    req *domain.DecisionRequest,
) (*domain.Decision, error)
```

**What it does** (13 steps):
1. Validate request
2. Fetch signal
3. Build context
4. Get system state
5. Generate actions
6. Evaluate policies
7. Select best action
8. Simulate (if requested)
9. Create execution plan
10. Generate explanation
11. Check for approval
12. Persist decision
13. Execute (if approved)

---

## 🔧 Common Tasks

### Add a New Decision Type
1. Add constant: `internal/domain/constants.go`
2. Create ML model: `backend/python/decision_logic/models.py`
3. Add to ensemble: `DecisionModelsEnsemble.predict()`
4. Update docs: `docs/DECISION_TYPES.md`

### Add a New Policy
1. Define policy: Call `PolicyRegistry.RegisterPolicy()`
2. Add conditions: Define `PolicyCondition`
3. Add actions: Define `PolicyAction`
4. Test: Use `PolicyValidator.TestPolicy()`

### Add a New Explanation
1. Extend `DecisionExplanation` type
2. Implement in `ExplanationEngine`
3. Update API response

### Deploy to Kubernetes
```bash
kubectl apply -f infra/kubernetes/decision-engine.yaml
kubectl scale deployment decision-engine --replicas=5
```

---

## 📋 Testing Checklist

### Unit Tests
- [ ] Signal validation
- [ ] Policy evaluation
- [ ] Decision selection
- [ ] Explanation generation

### Integration Tests
- [ ] Signal → Decision → Execution
- [ ] Rollback flow
- [ ] Health checks
- [ ] Multi-tenant isolation

### Load Tests
- [ ] 10K decisions/second
- [ ] <100ms p99 latency
- [ ] Memory stability

---

## 🚨 Critical Safety Features

✅ **Hard Safety Rules** 
- Immutable, cannot be violated
- Cryptographically signed
- `internal/policy/types.go:SafetyRule`

✅ **Policy Enforcement**
- Blocks decisions that violate policies
- Generates explanations
- `internal/policy/types.go:PolicyEngine`

✅ **Rollback Capability**
- Every decision can be rolled back
- Automatically restores state
- `internal/execution/types.go:RollbackExecutor`

✅ **Health Checks**
- Verify decision success
- Trigger rollback if failed
- `internal/execution/types.go:HealthCheckExecutor`

✅ **Audit Trail**
- Every decision logged
- Complete traceability
- `internal/explain/types.go:AuditableDecisionLog`

---

## 🎓 Code Reading Order

**Start here:**
1. `domain/types.go` - Understand data models
2. `engine/decision_engine.go` - See main flow
3. `api/typescript/src/index.ts` - See API
4. `architecture/ARCHITECTURE.md` - Read system design

**Then dive into:**
5. Individual engines (ingestion, context, policy, execution)
6. Python ML models
7. Tests (once written)

---

## 💾 Database Schema (PostgreSQL)

```sql
-- Signals
CREATE TABLE signals (
    id VARCHAR PRIMARY KEY,
    type VARCHAR,
    source VARCHAR,
    tenant_id VARCHAR,
    timestamp TIMESTAMP,
    data JSONB,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Decisions
CREATE TABLE decisions (
    id VARCHAR PRIMARY KEY,
    tenant_id VARCHAR,
    type VARCHAR,
    status VARCHAR,
    recommendation JSONB,
    confidence FLOAT,
    risk_score FLOAT,
    explanation JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    executed_at TIMESTAMP,
    rolled_back_at TIMESTAMP
);

-- Policies
CREATE TABLE policies (
    id VARCHAR PRIMARY KEY,
    tenant_id VARCHAR,
    name VARCHAR,
    type VARCHAR,
    enabled BOOLEAN,
    conditions JSONB,
    actions JSONB,
    priority INT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- System State
CREATE TABLE system_state (
    state_id VARCHAR PRIMARY KEY,
    tenant_id VARCHAR,
    metrics JSONB,
    user_states JSONB,
    dependency_graph JSONB,
    timestamp TIMESTAMP DEFAULT NOW()
);

-- Audit Log
CREATE TABLE audit_log (
    id SERIAL PRIMARY KEY,
    decision_id VARCHAR,
    event_type VARCHAR,
    actor_id VARCHAR,
    change JSONB,
    created_at TIMESTAMP DEFAULT NOW()
);
```

---

## 🔗 API Quick Reference

```bash
# Make a decision
curl -X POST http://localhost:8081/api/v1/decisions \
  -H "X-Tenant-ID: tenant-1" \
  -H "Content-Type: application/json" \
  -d '{"signal_id": "sig_1", "decision_type": "pricing"}'

# Get decision
curl http://localhost:8081/api/v1/decisions/dec_123 \
  -H "X-Tenant-ID: tenant-1"

# Get explanation
curl http://localhost:8081/api/v1/decisions/dec_123/explanation \
  -H "X-Tenant-ID: tenant-1"

# Rollback decision
curl -X POST http://localhost:8081/api/v1/decisions/dec_123/rollback \
  -H "X-Tenant-ID: tenant-1"

# Get system state
curl http://localhost:8081/api/v1/state/tenant-1
```

---

## 📞 Support

- Architecture questions: See `docs/architecture/ARCHITECTURE.md`
- API questions: See `docs/api/API.md`
- Implementation questions: See code comments
- Design questions: See `COMPLETION_SUMMARY.md`
