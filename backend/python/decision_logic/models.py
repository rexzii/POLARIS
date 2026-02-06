"""
Python ML Decision Logic Module

This module provides machine learning-based decision making for Polaris.
Integrates with the Go decision engine for production execution.
"""

import numpy as np
from typing import Dict, List, Tuple, Optional, Any
from dataclasses import dataclass
from datetime import datetime
import joblib
import json


@dataclass
class Signal:
    """Represents an incoming signal"""
    id: str
    type: str
    source: str
    tenant: str
    timestamp: datetime
    data: Dict[str, Any]
    metadata: Dict[str, str]


@dataclass
class DecisionContext:
    """Context for decision making"""
    user_state: Dict[str, Any]
    system_state: Dict[str, Any]
    temporal: Dict[str, Any]
    signals_considered: List[str]


class PricingDecisionModel:
    """ML model for pricing decisions"""
    
    def __init__(self, model_path: str = None):
        """Initialize pricing model"""
        self.model_path = model_path
        self.model = None
        self.scaler = None
        self.feature_importance = {}
        
    def load_model(self, path: str):
        """Load trained model from disk"""
        self.model = joblib.load(f"{path}/pricing_model.joblib")
        self.scaler = joblib.load(f"{path}/pricing_scaler.joblib")
        
    def extract_features(self, signal: Signal, context: DecisionContext) -> np.ndarray:
        """Extract features for model input"""
        features = []
        
        # User features
        user_state = context['user_state']
        features.append(user_state.get('trust_score', 0.5))
        features.append(1.0 if user_state.get('is_high_value') else 0.0)
        features.append(user_state.get('engagement_score', 0.5))
        features.append(len(user_state.get('historical_actions', [])))
        
        # Temporal features
        temporal = context['temporal']
        features.append(1.0 if temporal.get('is_peak_hour') else 0.0)
        features.append(temporal.get('day_of_week', 0) / 7.0)
        features.append(temporal.get('seasonal_factor', 1.0))
        
        # System features
        system_state = context['system_state']
        features.append(system_state.get('system_load', 0.5))
        features.append(system_state.get('inventory_level', 0.5))
        features.append(system_state.get('conversion_rate', 0.05))
        
        # Signal features
        features.append(signal.data.get('product_price', 100.0) / 1000.0)  # normalize
        features.append(signal.data.get('quantity', 1) / 10.0)  # normalize
        
        return np.array(features).reshape(1, -1)
    
    def predict(self, signal: Signal, context: DecisionContext) -> Tuple[str, float, Dict]:
        """Predict pricing action"""
        if self.model is None:
            # Fallback to simple heuristic if model not loaded
            return self._heuristic_pricing(signal, context)
        
        # Extract and scale features
        features = self.extract_features(signal, context)
        features_scaled = self.scaler.transform(features)
        
        # Predict
        prediction = self.model.predict(features_scaled)[0]
        probability = self.model.predict_proba(features_scaled)[0].max()
        
        # Decode prediction
        actions = ['no_action', 'apply_10_discount', 'apply_20_discount', 'apply_free_shipping']
        action = actions[int(prediction)]
        
        # Extract feature importance
        feature_names = [
            'trust_score', 'is_high_value', 'engagement', 'history_length',
            'is_peak_hour', 'day_of_week', 'seasonal_factor', 'system_load',
            'inventory_level', 'conversion_rate', 'product_price', 'quantity'
        ]
        
        importance = self._compute_feature_importance(features_scaled)
        
        return action, float(probability), {
            'features': dict(zip(feature_names, features[0])),
            'importance': importance
        }
    
    def _heuristic_pricing(self, signal: Signal, context: DecisionContext) -> Tuple[str, float, Dict]:
        """Fallback heuristic pricing"""
        user_trust = context['user_state'].get('trust_score', 0.5)
        is_peak = context['temporal'].get('is_peak_hour', False)
        is_high_value = context['user_state'].get('is_high_value', False)
        
        confidence = 0.6
        
        if is_high_value and not is_peak:
            # High value users outside peak: offer discount
            action = 'apply_20_discount'
            confidence = 0.8
        elif user_trust > 0.8 and is_peak:
            # High trust during peak: subtle incentive
            action = 'apply_10_discount'
            confidence = 0.7
        else:
            action = 'no_action'
            confidence = 0.9
        
        return action, confidence, {'method': 'heuristic'}
    
    def _compute_feature_importance(self, features: np.ndarray) -> Dict[str, float]:
        """Compute feature importance for explanation"""
        # Placeholder - would use actual model explainability
        return {
            'trust_score': 0.25,
            'is_peak_hour': 0.20,
            'engagement': 0.15,
            'system_load': 0.15,
            'product_price': 0.10,
            'other': 0.15,
        }


class FraudDetectionModel:
    """ML model for fraud detection"""
    
    def __init__(self, model_path: str = None):
        """Initialize fraud detection model"""
        self.model = None
        self.threshold = 0.5
        
    def predict(self, signal: Signal, context: DecisionContext) -> Tuple[str, float]:
        """Predict if transaction is fraudulent"""
        risk_score = self._compute_risk_score(signal, context)
        
        action = 'block' if risk_score > self.threshold else 'allow'
        confidence = max(risk_score, 1.0 - risk_score)
        
        return action, confidence
    
    def _compute_risk_score(self, signal: Signal, context: DecisionContext) -> float:
        """Compute fraud risk score"""
        score = 0.0
        
        # Velocity checks
        recent_transactions = context['user_state'].get('recent_transaction_count', 0)
        if recent_transactions > 5:
            score += 0.2
        
        # Geographic anomaly
        previous_location = context['user_state'].get('previous_location', '')
        current_location = signal.data.get('location', '')
        if previous_location and previous_location != current_location:
            score += 0.15
        
        # Amount anomaly
        amount = signal.data.get('amount', 0)
        user_avg = context['user_state'].get('average_transaction', 100)
        if amount > user_avg * 5:
            score += 0.2
        
        # Device fingerprint
        known_devices = context['user_state'].get('known_devices', [])
        device = signal.data.get('device_id', '')
        if device not in known_devices:
            score += 0.15
        
        # Account age
        account_age_days = context['user_state'].get('account_age_days', 365)
        if account_age_days < 30:
            score += 0.15
        
        # Behavioral anomaly
        trust_score = context['user_state'].get('trust_score', 0.5)
        if trust_score < 0.3:
            score += 0.15
        
        return min(score, 1.0)


class RoutingDecisionModel:
    """ML model for routing/dispatching decisions"""
    
    def predict(self, signal: Signal, context: DecisionContext) -> Tuple[Dict, float]:
        """Predict optimal routing"""
        user_location = signal.data.get('location', 'unknown')
        request_type = signal.data.get('request_type', 'standard')
        
        # Simple routing logic
        routing_decision = {
            'primary_endpoint': self._select_endpoint(user_location, context),
            'backup_endpoint': self._select_backup(user_location, context),
            'priority': self._compute_priority(request_type),
            'timeout_ms': 5000,
        }
        
        confidence = 0.85
        
        return routing_decision, confidence
    
    def _select_endpoint(self, location: str, context: Dict) -> str:
        """Select primary endpoint"""
        availability = context['system_state'].get('endpoint_availability', {})
        
        if location == 'us-west':
            return 'us-west-2a' if availability.get('us-west-2a', False) else 'us-west-2b'
        elif location == 'us-east':
            return 'us-east-1a' if availability.get('us-east-1a', False) else 'us-east-1b'
        else:
            return 'eu-central-1a'
    
    def _select_backup(self, location: str, context: Dict) -> str:
        """Select backup endpoint"""
        if location == 'us-west':
            return 'us-east-1a'
        else:
            return 'us-west-2a'
    
    def _compute_priority(self, request_type: str) -> str:
        """Compute request priority"""
        if request_type == 'payment':
            return 'immediate'
        elif request_type == 'signup':
            return 'high'
        else:
            return 'normal'


class DecisionModelsEnsemble:
    """Ensemble of decision models"""
    
    def __init__(self):
        """Initialize ensemble"""
        self.pricing_model = PricingDecisionModel()
        self.fraud_model = FraudDetectionModel()
        self.routing_model = RoutingDecisionModel()
        self.models = {
            'pricing': self.pricing_model,
            'fraud': self.fraud_model,
            'routing': self.routing_model,
        }
    
    def predict(self, decision_type: str, signal: Signal, context: DecisionContext) -> Dict:
        """Make prediction using appropriate model"""
        if decision_type not in self.models:
            return self._default_decision(signal, context)
        
        model = self.models[decision_type]
        
        if decision_type == 'pricing':
            action, confidence, details = model.predict(signal, context)
            return {
                'action': action,
                'confidence': confidence,
                'details': details,
            }
        elif decision_type == 'fraud':
            action, confidence = model.predict(signal, context)
            return {
                'action': action,
                'confidence': confidence,
            }
        elif decision_type == 'routing':
            routing_decision, confidence = model.predict(signal, context)
            return {
                'action': 'route',
                'routing': routing_decision,
                'confidence': confidence,
            }
        else:
            return self._default_decision(signal, context)
    
    def _default_decision(self, signal: Signal, context: DecisionContext) -> Dict:
        """Default safe decision"""
        return {
            'action': 'defer_to_human',
            'confidence': 0.0,
            'reason': 'Unknown decision type',
        }


# Module initialization
ensemble = DecisionModelsEnsemble()


def make_decision(decision_type: str, signal: Signal, context: DecisionContext) -> Dict:
    """Main entry point for ML decision making"""
    prediction = ensemble.predict(decision_type, signal, context)
    return prediction
