package domain

// Signal Types
const (
	SignalTypeUserAction    = "user_action"
	SignalTypeSystemMetric  = "system_metric"
	SignalTypeBusinessEvent = "business_event"
	SignalTypeExternalFeed  = "external_feed"
	SignalTypeHistoricalReplay = "historical_replay"
)

// Decision Types
const (
	DecisionTypePricing    = "pricing"
	DecisionTypeFraud      = "fraud"
	DecisionTypeRouting    = "routing"
	DecisionTypeScaling    = "scaling"
	DecisionTypeModeration = "moderation"
	DecisionTypeAccess     = "access_control"
	DecisionTypeOptimization = "optimization"
)

// Policy Types
const (
	PolicyTypeSafety      = "safety"
	PolicyTypeBusiness    = "business"
	PolicyTypeCompliance  = "compliance"
	PolicyTypeFairness    = "fairness"
	PolicyTypeLegal       = "legal"
)

// Decision Status
const (
	DecisionStatusPending     = "pending"
	DecisionStatusApproved    = "approved"
	DecisionStatusExecuted    = "executed"
	DecisionStatusRolledBack  = "rolled_back"
	DecisionStatusFailed      = "failed"
	DecisionStatusDeferred    = "deferred"
)

// Action Types
const (
	ActionTypeBlock          = "block"
	ActionTypeAllow          = "allow"
	ActionTypeDefer          = "defer"
	ActionTypeLog            = "log"
	ActionTypeEscalate       = "escalate"
	ActionTypeThrottle       = "throttle"
	ActionTypeApplyDiscount  = "apply_discount"
	ActionTypeScaleUp        = "scale_up"
	ActionTypeScaleDown      = "scale_down"
	ActionTypeRerouteTraffic = "reroute_traffic"
	ActionTypeFlagForReview  = "flag_for_review"
)

// Risk Levels
const (
	RiskLevelLow      = "low"
	RiskLevelMedium   = "medium"
	RiskLevelHigh     = "high"
	RiskLevelCritical = "critical"
)

// Priorities
const (
	PriorityImmediate = "immediate"
	PriorityHigh      = "high"
	PriorityNormal    = "normal"
	PriorityLow       = "low"
)

// Time of Day
const (
	TimeOfDayPeak     = "peak"
	TimeOfDayOffPeak  = "off_peak"
	TimeOfDayNight    = "night"
)

// Approval Status
const (
	ApprovalStatusDraft    = "draft"
	ApprovalStatusApproved = "approved"
	ApprovalStatusRetired  = "retired"
)

// Data Quality
const (
	DataQualityHigh   = "high"
	DataQualityMedium = "medium"
	DataQualityLow    = "low"
)
