# Polaris UI - Decision Intelligence Dashboard

## Overview

The Polaris UI provides a comprehensive web interface for the Decision Intelligence Engine, featuring real-time monitoring, decision management, and system control capabilities.

## Implemented Features

### 🖥️ 1. Signal Ingestion & Observation UI (Signal Control Center)
- **Live signal streams** with real-time updates
- **Signal heatmap** by geographic region
- **Signal categories** (User, System, Business, External)
- **Rate spikes visualization** and schema version display
- **Late/dropped event indicators**
- **Stream controls** (pause/resume, rewind)
- **Filtering** by region and category

### 🌐 2. Context & State Intelligence UI (Global Context Map)
- **Global system state timeline** showing decision lifecycle
- **User/session context inspector** with trust scores and metrics
- **Geo-aware context layers** with regional performance data
- **Dependency graph visualization** (mock implementation)
- **Time travel controls** for historical and predicted states

### 🎯 4. Decision Intelligence Core UI (Decision Command Center) - MOST IMPORTANT
- **Decision Timeline View**: Draft → Evaluated → Simulated → Executed → Learned
- **Decision Cards** with comprehensive information:
  - Decision goal and context summary
  - AI recommendation with confidence score
  - Risk level, cost, latency, and safety metrics
  - Trade-off analysis (cost/latency/safety)
  - Collapsible alternatives rejected view
- **Action buttons**: Approve, Modify, Simulate, Escalate to Human, Rollback

## Running the UI

### Prerequisites
- Node.js 14+ installed
- Dependencies installed via `npm install`

### Starting the Server
```bash
cd ui
npm start
# or
npm run demo
```

The UI will be available at `http://localhost:3000`

### API Integration
The UI connects to:
- **TypeScript API**: `http://localhost:8081` (decision endpoints)
- **Go Backend**: `http://localhost:8080` (health checks)

## Architecture

### Frontend Structure
```
ui/
├── index.html          # Main dashboard with all UI components
├── server.js           # Express server for static files
├── package.json        # Node.js dependencies
└── # Code Citations.md # Implementation notes
```

### Key Components

#### Signal Control Center
- Real-time signal streaming with WebSocket-like updates
- Regional heatmap with color-coded intensity
- Filtering and control capabilities
- Health monitoring for event processing

#### Decision Command Center
- Timeline-based decision lifecycle visualization
- Rich decision cards with all relevant metrics
- Action-oriented interface for decision management
- Expandable alternatives view for transparency

#### Global Context Map
- Multi-dimensional context visualization
- Geographic awareness with latency metrics
- Time travel functionality for historical analysis
- Dependency relationship mapping

## Development Notes

### Mock Data
Currently uses mock data for demonstration. In production, would connect to:
- Real-time signal ingestion APIs
- Decision engine APIs
- Context state services
- Monitoring and telemetry systems

### Future Enhancements
Based on the specification, additional features to implement:
- Truth Resolution Workspace
- Policy Studio
- Execution Orchestrator
- Learning Intelligence Dashboard
- Human Review Console
- Simulation Lab
- Security & Trust Console

### UI/UX Principles
- **Trading Terminal Feel**: Real-time updates, dense information display
- **Power User Focus**: Keyboard shortcuts, advanced filtering
- **Enterprise Grade**: Comprehensive metrics, audit trails
- **Mobile Responsive**: Adaptive layouts for different screen sizes

## API Endpoints Used

### TypeScript API (`/api/v1`)
- `POST /decisions` - Create new decisions
- `GET /decisions/:id` - Get decision details
- `GET /decisions/:id/explanation` - Get decision explanations
- `POST /decisions/:id/rollback` - Rollback decisions
- `GET /state/:tenant_id` - Get system state
- `POST /decisions/simulate` - Simulate decisions
- `GET /policies` - List policies

## Browser Support
- Chrome 90+
- Firefox 88+
- Safari 14+
- Edge 90+

## Contributing
This UI implements the core features from the Polaris specification. Additional features can be added following the established patterns and design principles.</content>
<parameter name="filePath">c:\Users\HP\Desktop\PROJECTS\Polaris\ui\UI_README.md