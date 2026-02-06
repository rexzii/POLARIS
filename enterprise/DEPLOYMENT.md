# Polaris Enterprise Deployment Guide

## 🎯 Deployment Overview

This guide covers production deployment of Polaris Decision Intelligence Engine in enterprise environments.

### Supported Platforms
- **Kubernetes**: 1.24+ (Recommended for production)
- **Docker**: 20.10+ (Development/Staging)
- **Cloud Managed**: AWS EKS, Azure AKS, Google GKE
- **On-Premises**: RHEL/CentOS 8+, Ubuntu 20.04+

### Architecture Components
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   API Gateway   │    │ Decision Engine │    │ Intelligence    │
│   (TypeScript)  │◄──►│     (Go)       │◄──►│   Layer (Python)│
│                 │    │                 │    │                 │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   PostgreSQL    │    │     Redis       │    │     Kafka       │
│   (State)       │    │   (Cache)       │    │   (Signals)     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## 🚀 Quick Start Deployment

### Prerequisites
```bash
# Install required tools
curl -LO "https://dl.k8s.io/release/$(curl -L -s https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl"
curl https://get.helm.sh/helm-v3.12.0-linux-amd64.tar.gz | tar -xz
sudo mv linux-amd64/helm /usr/local/bin/

# Verify installations
kubectl version --client
helm version
```

### 1. Create Namespace
```bash
kubectl create namespace polaris
kubectl config set-context --current --namespace=polaris
```

### 2. Add Helm Repository
```bash
helm repo add polaris https://charts.polaris.ai
helm repo update
```

### 3. Install Dependencies
```bash
# PostgreSQL
helm install postgres bitnami/postgresql \
  --set auth.postgresPassword="change-me-in-production" \
  --set auth.username="polaris" \
  --set auth.password="change-me-in-production" \
  --set auth.database="polaris"

# Redis
helm install redis bitnami/redis \
  --set auth.password="change-me-in-production"

# Kafka
helm install kafka bitnami/kafka \
  --set replicas=3 \
  --set persistence.enabled=true \
  --set persistence.size=100Gi
```

### 4. Create Secrets
```bash
# Database secret
kubectl create secret generic polaris-database-secret \
  --from-literal=url="postgresql://polaris:change-me-in-production@postgres:5432/polaris"

# Redis secret
kubectl create secret generic polaris-redis-secret \
  --from-literal=url="redis:6379"

# Kafka secret
kubectl create secret generic polaris-kafka-secret \
  --from-literal=brokers="kafka:9092"

# License secret (for enterprise)
kubectl create secret generic polaris-license \
  --from-literal=license-key="your-license-key-here"
```

### 5. Deploy Polaris
```bash
helm install polaris polaris/polaris \
  --values custom-values.yaml \
  --wait
```

## ⚙️ Configuration

### Custom Values File
```yaml
# custom-values.yaml
global:
  enterprise:
    enabled: true
    licenseKey: "your-license-key"
    auditLogging: true
    complianceMode: "gdpr"

decisionEngine:
  replicaCount: 5
  resources:
    limits:
      cpu: 4000m
      memory: 8Gi
    requests:
      cpu: 2000m
      memory: 4Gi

apiGateway:
  replicaCount: 3
  ingress:
    enabled: true
    hosts:
      - host: polaris.yourcompany.com
        paths:
          - path: /
            pathType: Prefix

monitoring:
  enabled: true
  grafana:
    adminPassword: "secure-admin-password"

backup:
  enabled: true
  schedule: "0 2 * * *"
```

## 🔒 Security Setup

### TLS Configuration
```yaml
# Create TLS secret
kubectl create secret tls polaris-tls \
  --cert=path/to/tls.crt \
  --key=path/to/tls.key

# Update ingress
apiGateway:
  ingress:
    tls:
      - secretName: polaris-tls
        hosts:
          - polaris.yourcompany.com
```

### Network Policies
```yaml
# Enable network policies
security:
  networkPolicy:
    enabled: true
```

### RBAC Setup
```yaml
# Create service account
kubectl create serviceaccount polaris-admin

# Create cluster role binding
kubectl create clusterrolebinding polaris-admin-binding \
  --clusterrole=cluster-admin \
  --serviceaccount=polaris:polaris-admin
```

## 📊 Monitoring Setup

### Prometheus & Grafana
```yaml
monitoring:
  enabled: true
  prometheus:
    enabled: true
  grafana:
    enabled: true
    adminPassword: "secure-password"
```

### Access Grafana
```bash
# Port forward Grafana
kubectl port-forward svc/polaris-grafana 3000:80

# Access at http://localhost:3000
# Default credentials: admin / secure-password
```

### Key Metrics to Monitor
- **Decision Throughput**: decisions/second
- **Latency Percentiles**: P50, P95, P99
- **Error Rates**: by decision type
- **Model Performance**: accuracy, drift detection
- **Resource Usage**: CPU, memory, disk

## 🔄 High Availability

### Multi-Zone Deployment
```yaml
ha:
  enabled: true
  zoneSpread: true

nodeSelector:
  topology.kubernetes.io/zone: us-west-2a

affinity:
  podAntiAffinity:
    requiredDuringSchedulingIgnoredDuringExecution:
    - labelSelector:
        matchLabels:
          app.kubernetes.io/name: polaris
      topologyKey: kubernetes.io/hostname
```

### Auto-Scaling
```yaml
autoscaling:
  enabled: true
  minReplicas: 3
  maxReplicas: 10
  targetCPUUtilizationPercentage: 70
  targetMemoryUtilizationPercentage: 80
```

## 💾 Backup & Recovery

### Automated Backups
```yaml
backup:
  enabled: true
  schedule: "0 2 * * *"  # Daily at 2 AM
  retention: 30  # days

  postgresql:
    enabled: true
  redis:
    enabled: true
  kafka:
    enabled: true
```

### Disaster Recovery
```bash
# Backup current state
helm backup polaris polaris-backup

# Restore from backup
helm restore polaris polaris-backup

# Failover to different region
helm install polaris-dr polaris/polaris \
  --values disaster-recovery-values.yaml
```

## 🔧 Maintenance

### Updates
```bash
# Check for updates
helm repo update
helm search repo polaris

# Update Polaris
helm upgrade polaris polaris/polaris \
  --values custom-values.yaml

# Rolling restart
kubectl rollout restart deployment/polaris-engine
```

### Scaling
```bash
# Scale decision engine
kubectl scale deployment polaris-engine --replicas=10

# Scale API gateway
kubectl scale deployment polaris-api-gateway --replicas=5
```

### Troubleshooting
```bash
# Check pod status
kubectl get pods -l app.kubernetes.io/name=polaris

# View logs
kubectl logs -f deployment/polaris-engine

# Debug pod
kubectl exec -it deployment/polaris-engine -- /bin/bash

# Check events
kubectl get events --sort-by=.metadata.creationTimestamp
```

## 🌐 Multi-Environment Setup

### Development Environment
```yaml
# dev-values.yaml
decisionEngine:
  replicaCount: 1
  config:
    environment: development
    logLevel: debug

monitoring:
  enabled: false

backup:
  enabled: false
```

### Staging Environment
```yaml
# staging-values.yaml
decisionEngine:
  replicaCount: 2
  config:
    environment: staging
    logLevel: info

monitoring:
  enabled: true

backup:
  enabled: true
  schedule: "0 */6 * * *"  # Every 6 hours
```

### Production Environment
```yaml
# prod-values.yaml
decisionEngine:
  replicaCount: 5
  config:
    environment: production
    logLevel: warn

ha:
  enabled: true

monitoring:
  enabled: true

backup:
  enabled: true
  retention: 90  # 90 days
```

## 📞 Support & Operations

### Health Checks
```bash
# API health
curl https://polaris.yourcompany.com/health

# Detailed health
curl https://polaris.yourcompany.com/health?detailed=true
```

### Log Aggregation
```bash
# View application logs
kubectl logs -f deployment/polaris-engine -c decision-engine

# View system logs
kubectl logs -f deployment/polaris-engine -c system
```

### Performance Tuning
```yaml
# Performance optimization
decisionEngine:
  resources:
    limits:
      cpu: 8000m
      memory: 16Gi
    requests:
      cpu: 4000m
      memory: 8Gi

  config:
    maxConcurrentDecisions: 50000
    decisionTimeoutMs: 3000
    executionTimeoutMs: 15000
```

## 🚨 Emergency Procedures

### System Outage
1. **Assess Impact**: Check affected components
2. **Scale Resources**: Increase replica count if needed
3. **Failover**: Switch to backup region if available
4. **Communication**: Notify stakeholders
5. **Post-Mortem**: Document root cause and prevention

### Data Loss
1. **Stop Operations**: Halt all write operations
2. **Assess Damage**: Determine scope of data loss
3. **Restore Backup**: Use latest backup for recovery
4. **Validate Integrity**: Verify data consistency
5. **Resume Operations**: Gradually bring system back online

## 📚 Additional Resources

- [API Documentation](../docs/api.md)
- [Security Guide](../docs/security.md)
- [Troubleshooting Guide](../docs/troubleshooting.md)
- [Performance Tuning](../docs/performance.md)

---

**For enterprise support, contact**: enterprise@polaris.ai
**Emergency hotline**: +1-800-POLARIS (765-2747)