import express, { Express, Request, Response, NextFunction } from 'express';
import cors from 'cors';
import helmet from 'helmet';
import { v4 as uuidv4 } from 'uuid';
import winston from 'winston';

interface DecisionRequest {
  id: string;
  tenantId: string;
  signalId: string;
  decisionType: string;
  urgent?: boolean;
  simulate?: boolean;
  constraints?: Record<string, any>;
  objectives?: string[];
  metadata?: Record<string, string>;
  timeout?: number;
}

interface DecisionResponse {
  id: string;
  decisionType: string;
  status: string;
  recommendation: {
    action: string;
    priority: string;
    parameters: Record<string, any>;
  };
  confidence: number;
  riskScore: number;
  explanation?: {
    summary: string;
    signalContribution: Record<string, number>;
    policyImpact: string[];
  };
  executedAt?: string;
  timestamp: string;
}

// Logger
const logger = winston.createLogger({
  level: 'info',
  format: winston.format.json(),
  transports: [
    new winston.transports.Console({
      format: winston.format.simple(),
    }),
  ],
});

class PolarisAPI {
  private app: Express;

  constructor(_port: number = 8081, _decisionEngineUrl: string = 'http://localhost:8080') {
    this.app = express();
    this.setupMiddleware();
    this.setupRoutes();
  }

  private setupMiddleware(): void {
    // Security
    this.app.use(helmet());

    // CORS
    this.app.use(cors({
      origin: process.env.CORS_ORIGIN || '*',
      methods: ['GET', 'POST', 'PUT', 'DELETE'],
      allowedHeaders: ['Content-Type', 'Authorization'],
    }));

    // JSON parsing
    this.app.use(express.json({ limit: '10mb' }));
    this.app.use(express.urlencoded({ limit: '10mb', extended: true }));

    // Request logging
    this.app.use((req: Request, res: Response, next: NextFunction) => {
      const start = Date.now();
      res.on('finish', () => {
        const duration = Date.now() - start;
        logger.info(`${req.method} ${req.path} - ${res.statusCode} (${duration}ms)`);
      });
      next();
    });

    // Request ID injection
    this.app.use((req: Request, res: Response, next: NextFunction) => {
      (req as any).id = req.headers['x-request-id'] || uuidv4();
      res.setHeader('X-Request-ID', (req as any).id);
      next();
    });
  }

  private setupRoutes(): void {
    // Health check
    this.app.get('/health', (_req: Request, res: Response) => {
      res.json({ status: 'healthy', timestamp: new Date().toISOString() });
    });

    // Make decision
    // @ts-ignore
    this.app.post('/api/v1/decisions', async (req: Request, res: Response) => {
      try {
        const decisionReq: DecisionRequest = {
          id: uuidv4(),
          tenantId: req.headers['x-tenant-id'] as string || 'default',
          signalId: req.body.signal_id,
          decisionType: req.body.decision_type,
          urgent: req.body.urgent || false,
          simulate: req.body.simulate || false,
          constraints: req.body.constraints,
          objectives: req.body.objectives,
          metadata: {
            ...req.body.metadata,
            request_id: (req as any).id,
            client_ip: req.ip || '',
          },
          timeout: req.body.timeout || 5000,
        };

        // Validate request
        if (!decisionReq.signalId) {
          return res.status(400).json({ error: 'signal_id required' });
        }
        if (!decisionReq.decisionType) {
          return res.status(400).json({ error: 'decision_type required' });
        }

        // Call decision engine
        const decision = await this.callDecisionEngine(decisionReq);

        res.status(201).json(decision);
      } catch (error: any) {
        logger.error('Decision creation error', { error: error.message });
        res.status(500).json({ error: error.message });
      }
    });

    // Get decision
    this.app.get('/api/v1/decisions/:id', async (req: Request, res: Response) => {
      try {
        const decisionId = req.params.id;
        // TODO: Call decision engine to get decision
        res.json({ id: decisionId, status: 'pending' });
      } catch (error: any) {
        res.status(500).json({ error: error.message });
      }
    });

    // Get decision explanation
    this.app.get('/api/v1/decisions/:id/explanation', async (req: Request, res: Response) => {
      try {
        const decisionId = req.params.id;
        // TODO: Get explanation from engine
        res.json({
          decision_id: decisionId,
          summary: 'Decision summary',
          signal_contribution: {},
          policy_impact: [],
        });
      } catch (error: any) {
        res.status(500).json({ error: error.message });
      }
    });

    // Rollback decision
    this.app.post('/api/v1/decisions/:id/rollback', async (req: Request, res: Response) => {
      try {
        const decisionId = req.params.id;
        // TODO: Call engine to rollback
        res.json({ decision_id: decisionId, status: 'rolled_back' });
      } catch (error: any) {
        res.status(500).json({ error: error.message });
      }
    });

    // Get system state
    this.app.get('/api/v1/state/:tenant_id', async (req: Request, res: Response) => {
      try {
        const tenantId = req.params.tenant_id;
        // TODO: Get system state
        res.json({
          tenant_id: tenantId,
          global_metrics: {},
          user_states: {},
          timestamp: new Date().toISOString(),
        });
      } catch (error: any) {
        res.status(500).json({ error: error.message });
      }
    });

    // Simulate decision
    this.app.post('/api/v1/decisions/simulate', async (req: Request, res: Response) => {
      try {
        // Create decision with simulate flag
        const decisionReq = { ...req.body, simulate: true };
        const result = await this.callDecisionEngine(decisionReq);
        res.json(result);
      } catch (error: any) {
        res.status(500).json({ error: error.message });
      }
    });

    // List policies
    this.app.get('/api/v1/policies', async (req: Request, res: Response) => {
      try {
        const tenantId = req.headers['x-tenant-id'] as string || 'default';
        // TODO: List policies from engine
        res.json({ policies: [], tenant_id: tenantId });
      } catch (error: any) {
        res.status(500).json({ error: error.message });
      }
    });

    // Error handler
    this.app.use((err: any, _req: Request, res: Response, _next: NextFunction) => {
      logger.error('Unhandled error', { error: err });
      res.status(500).json({ error: 'Internal server error' });
    });
  }

  private async callDecisionEngine(req: DecisionRequest): Promise<DecisionResponse> {
    // TODO: Implement gRPC or HTTP call to Go decision engine
    return {
      id: uuidv4(),
      decisionType: req.decisionType,
      status: 'pending',
      recommendation: {
        action: 'allow',
        priority: 'normal',
        parameters: {},
      },
      confidence: 0.85,
      riskScore: 0.2,
      explanation: {
        summary: 'Recommended action: allow',
        signalContribution: {},
        policyImpact: [],
      },
      timestamp: new Date().toISOString(),
    };
  }

  public start(port: number = 8081): void {
    this.app.listen(port, () => {
      logger.info(`Polaris API listening on port ${port}`);
    });
  }
}

// Start server
const api = new PolarisAPI(parseInt(process.env.PORT || '8081'));
api.start();

export default PolarisAPI;
