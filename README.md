# Device Management API (devicemgr)

A high-availability device management API layer that provides unified access to device configuration, status monitoring, command execution, firmware management, and event subscriptions. This service abstracts multiple backend services (xconfadmin, talaria, tr1d1um, argus) behind a consistent REST API with built-in clustering, failover, and resilience features.

## Features

### Core Capabilities
- **Device Management**: List, query, and monitor connected devices
- **Command Execution**: Execute commands on devices with exactly-once semantics
- **Firmware Management**: Configure and manage firmware updates and rules
- **Telemetry**: Manage telemetry profiles and data collection (V1 & V2)
- **Webhooks**: Subscribe to device events and notifications
- **RFC Features**: Remote Feature Control management
- **DCM**: Device Configuration Management including log upload settings
- **Lists Management**: MAC address lists and IP address groups

### High Availability Features
- **Clustered Deployment**: Run multiple instances with automatic coordination
- **Redis-backed State**: Shared cluster state and health monitoring
- **Quorum-based Operations**: Majority-based decision making
- **Automatic Failover**: Seamless instance recovery
- **Health Monitoring**: Continuous instance health checks

### Resilience & Observability
- **Circuit Breakers**: Protect against cascade failures
- **Retry Logic**: Automatic retry with exponential backoff
- **Timeouts**: Configurable request timeouts
- **Prometheus Metrics**: Comprehensive operational metrics
- **Structured Logging**: JSON-formatted logs with context
- **Rate Limiting**: Request throttling and quota management

## Architecture

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│  devicemgr  │────▶│  devicemgr  │────▶│  devicemgr  │
│  instance 1 │     │  instance 2 │     │  instance 3 │
└──────┬──────┘     └──────┬──────┘     └──────┬──────┘
       │                   │                   │
       └───────────────────┴───────────────────┘
                           │
                    ┌──────▼──────┐
                    │    Redis    │
                    │  (Cluster   │
                    │   State)    │
                    └─────────────┘
                           │
       ┌───────────────────┼───────────────────┐
       │                   │                   │
┌──────▼──────┐    ┌──────▼──────┐    ┌──────▼──────┐
│  Talaria    │    │  XConfAdmin │    │  Tr1d1um    │
│  (Device    │    │  (Config    │    │  (Commands) │
│   Status)   │    │   Mgmt)     │    │             │
└─────────────┘    └─────────────┘    └─────────────┘
       │                   │                   │
       └───────────────────┴───────────────────┘
                           │
                    ┌──────▼──────┐
                    │   Devices   │
                    └─────────────┘
```

## Getting Started

### Prerequisites

- Go 1.23.5 or later
- Redis (for cluster state management)
- Access to backend services:
  - Talaria (device connectivity)
  - XConfAdmin (configuration management)
  - Tr1d1um (command execution)
  - Argus (webhook storage, optional)

### Installation

1. Clone the repository:
```bash
git clone https://github.com/stepherg/devicemgr.git
cd devicemgr
```

2. Install dependencies:
```bash
go mod download
```

3. Build the application:
```bash
go build -o devicemgr ./cmd/devicemgr
```

### Configuration

Configure the service using environment variables or command-line flags:

#### Environment Variables

```bash
# API Server
export API_PORT=8090
export METRICS_PORT=9090

# Cluster State
export REDIS_ADDR=redis:6379

# Backend Services
export TALARIA_URL=http://talaria:6200
export TALARIA_HEALTH_URL=http://talaria:6201
export TR1D1UM_URL=http://tr1d1um:6300
export XCONF_URL=http://xconfadmin:9000
export ARGUS_URL=http://argus:6600

# Authentication
export BACKEND_AUTH_TOKEN=your_backend_token
export API_KEYS_FILE=/path/to/api-keys.json

# Logging
export LOG_LEVEL=info
```

#### Command-Line Flags

```bash
./devicemgr \
  -api-port 8090 \
  -metrics-port 9090 \
  -redis-addr redis:6379 \
  -log-level info \
  -api-keys /path/to/api-keys.json \
  -shutdown-timeout 30s
```

### Running the Service

#### Standalone Mode
```bash
./devicemgr
```

#### Clustered Mode
Run multiple instances pointing to the same Redis instance:

```bash
# Instance 1
./devicemgr -api-port 8090 -redis-addr redis:6379

# Instance 2
./devicemgr -api-port 8091 -redis-addr redis:6379

# Instance 3
./devicemgr -api-port 8092 -redis-addr redis:6379
```

#### Docker Deployment
```bash
docker build -t devicemgr:latest .
docker run -p 8090:8090 -p 9090:9090 \
  -e REDIS_ADDR=redis:6379 \
  -e TALARIA_URL=http://talaria:6200 \
  devicemgr:latest
```

## API Documentation

### Base URL
```
http://localhost:8090/api/v1
```

### Authentication

API requests require authentication via API key in the `X-API-Key` header:

```bash
curl -H "X-API-Key: your-api-key" \
  http://localhost:8090/api/v1/devices
```

### Key Endpoints

#### Health & Status
- `GET /api/v1/health` - Service health check
- `GET /api/v1/ready` - Readiness probe
- `GET /api/v1/metrics` - Prometheus metrics

#### Devices
- `GET /api/v1/devices` - List devices (paginated, filterable)
- `GET /api/v1/devices/{deviceId}` - Get device information
- `GET /api/v1/devices/{deviceId}/status` - Get device status

#### Commands
- `POST /api/v1/devices/{deviceId}/commands` - Execute command on device
- `GET /api/v1/devices/{deviceId}/commands` - List device commands
- `GET /api/v1/commands/{commandID}` - Get command status

#### Firmware
- `GET /api/v1/firmware/configs` - List firmware configurations
- `POST /api/v1/firmware/configs` - Create firmware configuration
- `GET /api/v1/firmware/rules` - List firmware rules
- `POST /api/v1/firmware/rules` - Create firmware rule

#### Webhooks
- `GET /api/v1/webhooks` - List webhook subscriptions
- `POST /api/v1/webhooks` - Create webhook subscription
- `DELETE /api/v1/webhooks/{id}` - Delete webhook

#### Telemetry
- `GET /api/v1/telemetry/profiles` - List telemetry profiles (V1)
- `GET /api/v2/telemetry/profiles` - List telemetry profiles (V2)
- `POST /api/v2/telemetry/profiles` - Create telemetry profile

#### Models & Environments
- `GET /api/v1/models` - List device models
- `GET /api/v1/environments` - List environments

### Complete API Specification

See [api/openapi.yaml](api/openapi.yaml) for the complete OpenAPI 3.0 specification.

## Development

### Project Structure

```
devicemgr/
├── cmd/
│   └── devicemgr/           # Main application entry point
│       └── main.go
├── internal/
│   ├── api/                 # HTTP API layer
│   │   ├── router.go        # Route configuration
│   │   ├── handlers/        # Request handlers
│   │   └── middleware/      # HTTP middleware
│   ├── backend/             # Backend service clients
│   │   ├── talaria/         # Talaria client
│   │   ├── tr1d1um/         # Tr1d1um client
│   │   ├── xconfadmin/      # XConfAdmin client
│   │   └── argus/           # Argus client
│   ├── cluster/             # Cluster coordination
│   │   ├── coordinator.go   # Cluster coordinator
│   │   ├── health.go        # Health monitoring
│   │   └── state.go         # State management
│   ├── device/              # Device registry
│   ├── domain/              # Domain models
│   ├── observability/       # Logging, metrics, tracing
│   └── resilience/          # Circuit breakers, retries
├── api/
│   └── openapi.yaml         # OpenAPI specification
└── go.mod
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests for specific package
go test ./internal/api/handlers/...

# Run with verbose output
go test -v ./...
```

### Building

```bash
# Build for current platform
go build -o devicemgr ./cmd/devicemgr

# Build with optimizations
go build -ldflags="-s -w" -o devicemgr ./cmd/devicemgr

# Cross-compile for Linux
GOOS=linux GOARCH=amd64 go build -o devicemgr-linux ./cmd/devicemgr
```

### Code Quality

```bash
# Format code
go fmt ./...

# Run linter (requires golangci-lint)
golangci-lint run

# Check for vulnerabilities
go list -json -m all | nancy sleuth
```

## Monitoring

### Prometheus Metrics

Metrics are exposed on the metrics port (default: 9090) at `/metrics`:

```bash
curl http://localhost:9090/metrics
```

#### Key Metrics

**HTTP Metrics:**
- `http_requests_total` - Total HTTP requests
- `http_request_duration_seconds` - Request duration histogram
- `http_requests_in_flight` - Currently processing requests

**Cluster Metrics:**
- `cluster_instances_total` - Total cluster instances
- `cluster_instances_healthy` - Healthy instances count
- `cluster_has_quorum` - Quorum status (0/1)

**Backend Metrics:**
- `backend_requests_total` - Backend API calls
- `backend_request_duration_seconds` - Backend call latency
- `backend_errors_total` - Backend errors

**Circuit Breaker Metrics:**
- `circuit_breaker_state` - Circuit breaker state (open/closed/half-open)
- `circuit_breaker_failures_total` - Total failures

### Logging

Structured JSON logs are written to stdout:

```json
{
  "time": "2025-10-15T10:30:00Z",
  "level": "info",
  "msg": "request completed",
  "method": "GET",
  "path": "/api/v1/devices",
  "status": 200,
  "duration_ms": 45
}
```

Log levels: `debug`, `info`, `warn`, `error`

## Deployment

### Kubernetes

Example deployment with 3 replicas:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: devicemgr
spec:
  replicas: 3
  selector:
    matchLabels:
      app: devicemgr
  template:
    metadata:
      labels:
        app: devicemgr
    spec:
      containers:
      - name: devicemgr
        image: devicemgr:latest
        ports:
        - containerPort: 8090
          name: http
        - containerPort: 9090
          name: metrics
        env:
        - name: REDIS_ADDR
          value: redis-service:6379
        - name: LOG_LEVEL
          value: info
        livenessProbe:
          httpGet:
            path: /api/v1/health
            port: 8090
          initialDelaySeconds: 10
          periodSeconds: 30
        readinessProbe:
          httpGet:
            path: /api/v1/ready
            port: 8090
          initialDelaySeconds: 5
          periodSeconds: 10
```

### Docker Compose

```yaml
version: '3.8'
services:
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
  
  devicemgr:
    build: .
    ports:
      - "8090:8090"
      - "9090:9090"
    environment:
      - REDIS_ADDR=redis:6379
      - TALARIA_URL=http://talaria:6200
      - XCONF_URL=http://xconfadmin:9000
    depends_on:
      - redis
    deploy:
      replicas: 3
```

## Troubleshooting

### Common Issues

**Cannot connect to Redis:**
```bash
# Check Redis connectivity
redis-cli -h redis -p 6379 ping
```

**Backend service errors:**
```bash
# Check backend service health
curl http://talaria:6201/health
curl http://xconfadmin:9000/health
```

**Cluster not forming quorum:**
- Ensure all instances can reach Redis
- Verify instances are reporting healthy
- Check `cluster_has_quorum` metric

**High error rates:**
- Check circuit breaker states
- Review backend service health
- Check rate limit configurations

## Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/my-feature`
3. Make your changes and add tests
4. Run tests: `go test ./...`
5. Commit changes: `git commit -am 'Add new feature'`
6. Push to branch: `git push origin feature/my-feature`
7. Submit a pull request

## License

Apache License 2.0 - See LICENSE file for details

## Contact

- Repository: https://github.com/stepherg/devicemgr
- Issues: https://github.com/stepherg/devicemgr/issues

## Acknowledgments

Built with:
- [Go](https://golang.org/)
- [Redis](https://redis.io/)
- [Prometheus](https://prometheus.io/)
- [Comcast WebPA](https://github.com/xmidt-org) ecosystem
