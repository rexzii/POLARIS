# Polaris Decision Intelligence API Documentation

## Base URL
```
http://localhost:8080/api/v1
```

## Authentication
All requests should include tenant ID:
```
X-Tenant-ID: your-tenant-id
X-Request-ID: your-request-id (optional, generated if not provided)
```

## Endpoints

### Make a Decision
**POST** `/decisions`

Creates a new decision based on an incoming signal.

**Request:**
```json
{
  "signal_id": "sig_12345",
  "decision_type": "pricing|fraud|routing|scaling|moderation|access_control|optimization",
  "urgent": false,
  "simulate": false,
  "constraints": {
    "max_cost": 10.0,
    "min_confidence": 0.7
  },
  "objectives": [
    "maximize_revenue",
    "minimize_latency"
  ],
  "metadata": {
    "user_id": "user_123",
    "session_id": "session_456",
    "correlation_id": "corr_789"
  },
  "timeout": 5000
}
```

**Response (201 Created):**
```json
{
  "id": "dec_abc123",
  "decision_type": "pricing",
  "tenant_id": "tenant_1",
  "status": "executed|pending|deferred|rolled_back|failed",
  "timestamp": "2026-02-05T10:30:00Z",
  "recommendation": {
    "action": "apply_discount",
    "priority": "immediate|high|normal|low",
    "parameters": {
      "discount_percentage": 15,
      "max_discount": 50.00
    }
  },
  "confidence": 0.87,
  "risk_score": 0.23,
  "policies_applied": ["policy_price_floor", "policy_user_segment"],
  "policies_blocked": [],
  "simulation_results": {
    "success_probability": 0.95,
    "expected_metrics": {
      "revenue_impact": 120.50,
      "conversion_lift": 0.18
    }
  },
  "explanation": {
    "summary": "Applied 15% discount to high-value user during peak hour to maximize conversion",
    "signal_contribution": {
      "user_segment": 0.4,
      "time_of_day": 0.25,
      "user_behavior": 0.2,
      "system_load": 0.15
    },
    "context_factors": [
      "user_is_high_value",
      "peak_shopping_hour",
      "low_recent_engagement"
    ],
    "policy_impact": [
      "policy_price_floor: discount capped at 20%",
      "policy_user_segment: eligible for discount"
    ],
    "alternatives_rejected": [
      {
        "alternative": "apply_free_shipping",
        "reason": "lower conversion impact based on models",
        "confidence": 0.78
      }
    ],
    "confidence_explanation": "High confidence due to similar historical patterns",
    "data_quality": "high",
    "model_used": "pricing_ml_v3"
  },
  "execution_plan": {
    "steps": [
      {
        "step_id": "step_1",
        "order": 1,
        "service": "pricing-service",
        "action": "apply_discount",
        "parameters": {
          "user_id": "user_123",
          "discount": 15
        },
        "timeout_ms": 1000,
        "retry_policy": {
          "max_attempts": 3,
          "initial_backoff_ms": 100
        }
      }
    ],
    "rollback": {
      "strategy": "automatic",
      "steps": [
        {
          "step_id": "rollback_1",
          "order": 1,
          "service": "pricing-service",
          "action": "cancel_discount"
        }
      ],
      "time_to_rollback_ms": 5000
    }
  },
  "executed_at": "2026-02-05T10:30:01Z"
}
```

**Errors:**
- `400 Bad Request`: Missing required fields
- `401 Unauthorized`: Invalid tenant ID
- `409 Conflict`: Policy violation
- `503 Service Unavailable`: Decision engine offline

---

### Get Decision Details
**GET** `/decisions/{decision_id}`

Retrieves details of a previously made decision.

**Response:**
```json
{
  "id": "dec_abc123",
  "decision_type": "pricing",
  "status": "executed",
  "timestamp": "2026-02-05T10:30:00Z",
  "recommendation": {...},
  "confidence": 0.87,
  "risk_score": 0.23,
  "outcome": {
    "execution_id": "exec_123",
    "actual_metrics": {
      "conversion": 0.22,
      "revenue": 150.00
    },
    "success": true,
    "time_to_complete_ms": 1250,
    "cost_actual": 12.50,
    "reward": 0.18,
    "learning_signal": {}
  }
}
```

---

### Get Decision Explanation
**GET** `/decisions/{decision_id}/explanation`

Gets detailed explanation of why a decision was made.

**Response:**
```json
{
  "decision_id": "dec_abc123",
  "summary": "Applied 15% discount to high-value user...",
  "signal_contribution": {
    "user_segment": 0.4,
    "time_of_day": 0.25,
    "user_behavior": 0.2
  },
  "context_factors": [
    "user_is_high_value",
    "peak_shopping_hour"
  ],
  "policy_impact": [
    "policy_price_floor applied",
    "policy_user_segment allowed"
  ],
  "alternatives_rejected": [
    {
      "alternative": "apply_free_shipping",
      "reason": "lower conversion impact",
      "confidence": 0.78
    }
  ],
  "confidence_explanation": "High confidence based on similar patterns",
  "data_quality": "high",
  "model_used": "pricing_ml_v3"
}
```

---

### Rollback Decision
**POST** `/decisions/{decision_id}/rollback`

Reverts a previously executed decision.

**Request:**
```json
{
  "reason": "manual_override|failed_health_check|user_complaint",
  "explanation": "User complained about discount"
}
```

**Response:**
```json
{
  "decision_id": "dec_abc123",
  "status": "rolled_back",
  "rollback_start_time": "2026-02-05T10:35:00Z",
  "rollback_end_time": "2026-02-05T10:35:02Z",
  "success": true,
  "state_restored": true
}
```

---

### Get System State
**GET** `/state/{tenant_id}`

Returns current global system state.

**Response:**
```json
{
  "state_id": "state_xyz",
  "timestamp": "2026-02-05T10:30:00Z",
  "global_metrics": {
    "system_load": 0.65,
    "latency_p99_ms": 45,
    "error_rate": 0.002,
    "throughput_rps": 50000
  },
  "user_states": {
    "user_123": {
      "user_id": "user_123",
      "session_id": "session_456",
      "last_activity": "2026-02-05T10:29:55Z",
      "location": "US-CA",
      "device": "mobile",
      "trust_score": 0.92,
      "risk_level": "low",
      "historical_actions": [
        "view_product",
        "add_to_cart",
        "view_checkout"
      ]
    }
  },
  "dependency_graph": {
    "services": {
      "pricing-service": {
        "is_healthy": true,
        "latency_ms": 15,
        "error_rate": 0.0
      },
      "fraud-detector": {
        "is_healthy": true,
        "latency_ms": 25,
        "error_rate": 0.001
      }
    }
  },
  "geo_context": {
    "region": "us-west-2",
    "country": "US",
    "timezone": "America/Los_Angeles",
    "availability": 0.9999
  }
}
```

---

### Simulate Decision
**POST** `/decisions/simulate`

Simulates a decision without actually executing it.

**Request:**
```json
{
  "signal_id": "sig_12345",
  "decision_type": "pricing",
  "simulate": true,
  "constraints": {...},
  "objectives": [...]
}
```

**Response:**
```json
{
  "id": "dec_sim_abc123",
  "simulation_results": {
    "simulated_outcome": {
      "conversion": 0.25,
      "revenue": 180.00,
      "user_satisfaction": 0.88
    },
    "expected_metrics": {
      "revenue_lift": "+12%",
      "user_churn": "-2%"
    },
    "success_probability": 0.92,
    "failure_scenarios": [
      "User abandons after discount shown",
      "Payment gateway timeout",
      "Inventory shortage triggered"
    ]
  },
  "recommendation": {...},
  "explanation": {...}
}
```

---

### List Policies
**GET** `/policies`

Lists all policies for the tenant.

**Query Parameters:**
- `type`: filter by policy type (safety, business, compliance, fairness)
- `enabled`: filter by enabled status (true/false)

**Response:**
```json
{
  "policies": [
    {
      "id": "policy_price_floor",
      "name": "Price Floor Policy",
      "type": "business",
      "priority": 10,
      "enabled": true,
      "conditions": [
        {
          "field": "discount_percentage",
          "operator": "gt",
          "value": 50
        }
      ],
      "actions": [
        {
          "type": "block",
          "parameters": {
            "feedback": "Discount exceeds maximum allowed (50%)"
          }
        }
      ],
      "version": 2,
      "last_updated": "2026-01-15T08:00:00Z"
    }
  ],
  "total": 5
}
```

---

### Create Policy
**POST** `/policies`

Creates a new policy (requires admin role).

**Request:**
```json
{
  "name": "New Policy",
  "type": "business|safety|compliance|fairness",
  "priority": 10,
  "conditions": [
    {
      "field": "user_state.risk_level",
      "operator": "eq",
      "value": "critical"
    }
  ],
  "actions": [
    {
      "type": "block|allow|escalate",
      "parameters": {}
    }
  ]
}
```

---

### Approve Pending Decision
**POST** `/decisions/{decision_id}/approve`

Approves a deferred decision (human-in-the-loop).

**Request:**
```json
{
  "approved_by": "admin_123",
  "reason": "Manually verified safe",
  "comments": "High-value customer"
}
```

**Response:**
```json
{
  "decision_id": "dec_abc123",
  "status": "approved",
  "approval_timestamp": "2026-02-05T10:35:00Z"
}
```

---

## Error Responses

### Policy Violation
```json
{
  "error": "POLICY_VIOLATION",
  "message": "Decision blocked by policy: price_floor",
  "policy_id": "policy_price_floor",
  "blocked_action": "apply_discount",
  "recommendation": "Escalate to human review"
}
```

### Insufficient Data
```json
{
  "error": "INSUFFICIENT_DATA",
  "message": "Cannot make confident decision with current data",
  "confidence": 0.45,
  "required_confidence": 0.70,
  "missing_signals": ["user_historical_behavior", "market_sentiment"]
}
```

### Timeout
```json
{
  "error": "TIMEOUT_EXCEEDED",
  "message": "Decision engine exceeded 5000ms timeout",
  "recommendation": "Defer to human or use fallback policy"
}
```

---

## Rate Limiting

All endpoints are rate-limited per tenant:
- Default: 10,000 requests/minute
- Limit applies per decision type
- Returns `429 Too Many Requests` when exceeded

Headers:
```
X-RateLimit-Limit: 10000
X-RateLimit-Remaining: 9950
X-RateLimit-Reset: 1675600000
```

---

## Webhook Callbacks

Register for decision outcome notifications:

**POST** `/subscriptions/decisions`

```json
{
  "webhook_url": "https://your-service.com/webhooks/decisions",
  "events": ["executed", "rolled_back", "failed"],
  "decision_types": ["pricing"]
}
```

Webhook payload:
```json
{
  "event": "executed",
  "decision_id": "dec_abc123",
  "timestamp": "2026-02-05T10:30:01Z",
  "outcome": {
    "success": true,
    "metrics": {...}
  }
}
```
