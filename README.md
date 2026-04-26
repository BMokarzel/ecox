# ecox

Graph modeling system for representing real-world ecosystems — software architecture, infrastructure, teams, products, and their relationships — stored as a property graph in Neo4j.

---

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Project Structure](#project-structure)
- [Getting Started](#getting-started)
- [Configuration](#configuration)
- [API Reference](#api-reference)
- [Node Types](#node-types)
- [Edge Types](#edge-types)
- [System Types](#system-types)
- [Job System](#job-system)
- [Testing](#testing)

---

## Overview

ecox models an ecosystem as a directed graph:

- **Nodes** represent entities (endpoints, functions, databases, teams, services, cloud resources, etc.)
- **Edges** represent relationships between nodes (calls, depends, manages, routes through, etc.)
- **Systems** group nodes by domain (backend, frontend, infra, people, etc.)

---

## Architecture

```
HTTP Request
    │
    ▼
Controller (chi router)
    │  DTOs, request/response serialization
    ▼
Service (business logic, UUID/timestamp generation)
    │  interfaces
    ▼
Repository (Neo4j Cypher queries)
    │
    ▼
Neo4j
```

Async operations go through a channel-based job dispatcher — the HTTP handler enqueues a job and returns immediately.

**Packages:**

| Path | Responsibility |
|---|---|
| `cmd/` | Entry point, dependency wiring |
| `config/` | Viper-based config loading |
| `internal/controller/` | HTTP handlers, routing |
| `internal/controller/dto/` | Request/response types, properties decoder |
| `internal/entity/node/` | Node base type + 61 typed properties structs |
| `internal/entity/edge/` | Edge base type + 34 relationship types |
| `internal/entity/system/` | System entity + 12 type constants |
| `internal/service/` | Business logic interfaces + implementations |
| `internal/repository/` | Neo4j persistence interfaces + implementations |
| `internal/job/` | Job interface, dispatcher, extract job |
| `pkg/apperror/` | Typed HTTP error package |
| `pkg/logger/` | `log/slog` wrapper with Logger interface |
| `pkg/http/` | Server interface + graceful shutdown |

---

## Project Structure

```
ecox/
├── cmd/
│   └── main.go
├── config/
│   └── config.go
├── internal/
│   ├── controller/
│   │   ├── controller.go
│   │   ├── node_controller.go
│   │   ├── system_controller.go
│   │   └── dto/
│   ├── entity/
│   │   ├── node/          # 61 node type files
│   │   ├── edge/          # 34 edge type files
│   │   └── system/
│   ├── job/
│   │   ├── job.go
│   │   ├── dispatcher.go
│   │   └── extract.go
│   ├── repository/
│   │   ├── repository.go
│   │   └── system_repository.go
│   ├── service/
│   │   ├── node_service.go
│   │   └── system_service.go
│   └── testutil/
│       └── mocks.go
├── pkg/
│   ├── apperror/
│   ├── http/
│   └── logger/
├── test/
│   └── e2e/
├── Dockerfile
├── docker-compose.yml
└── go.mod
```

---

## Getting Started

### Prerequisites

- Go 1.23+
- Docker + Docker Compose

### Run with Docker Compose

```bash
docker compose up --build
```

This starts:
- **Neo4j** on ports `7474` (browser) and `7687` (bolt)
- **ecox server** on port `8080`

Neo4j browser: http://localhost:7474  
Default credentials: `neo4j` / `neo4jpassword`

### Run locally

```bash
# Start Neo4j separately
docker run -p 7474:7474 -p 7687:7687 \
  -e NEO4J_AUTH=neo4j/neo4jpassword \
  neo4j:5

# Run the server
go run ./cmd/main.go
```

### Build binary

```bash
go build -o ecox ./cmd/main.go
./ecox
```

---

## Configuration

Configuration is loaded from `config.yaml` (optional) and environment variables. Environment variables take precedence and use the prefix `ECOX_`.

| Env Var | Default | Description |
|---|---|---|
| `ECOX_APP_ENV` | `dev` | Environment (`dev`, `staging`, `production`) |
| `ECOX_SERVER_HOST` | `0.0.0.0` | Server bind address |
| `ECOX_SERVER_PORT` | `8080` | Server port |
| `ECOX_NEO4J_URI` | `bolt://localhost:7687` | Neo4j connection URI |
| `ECOX_NEO4J_USER` | `neo4j` | Neo4j username |
| `ECOX_NEO4J_PASSWORD` | `neo4j` | Neo4j password |
| `ECOX_LOG_LEVEL` | `info` | Log level (`debug`, `info`, `warn`, `error`) |
| `ECOX_LOG_FORMAT` | `text` | Log format (`text`, `json`) |

Example `config.yaml`:

```yaml
app:
  env: production
server:
  port: 9090
neo4j:
  uri: bolt://neo4j:7687
  user: neo4j
  password: secret
log:
  level: info
  format: json
```

---

## API Reference

Base URL: `http://localhost:8080`

All request and response bodies are JSON. Errors return `{"error": "message"}` with the appropriate HTTP status code.

---

### Nodes

#### `GET /nodes`

List nodes by system.

**Query params:**

| Param | Type | Description |
|---|---|---|
| `systemId` | string | Filter nodes by system ID |

**Response `200`:**
```json
[
  {
    "id": "uuid",
    "name": "UserService",
    "type": "service",
    "systemId": "uuid",
    "properties": { ... },
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-01T00:00:00Z"
  }
]
```

---

#### `POST /nodes`

Create a node.

**Request body:**
```json
{
  "name": "UserService",
  "type": "service",
  "systemId": "uuid",
  "properties": { ... }
}
```

**Response `201`:** Node object.

---

#### `GET /nodes/{id}`

Get a node by ID.

**Response `200`:** Node object.  
**Response `404`:** Node not found.

---

#### `PUT /nodes/{id}`

Update a node's name and properties.

**Request body:**
```json
{
  "name": "UserServiceV2",
  "type": "service",
  "properties": { ... }
}
```

**Response `200`:** Updated node object.  
**Response `404`:** Node not found.

---

#### `DELETE /nodes/{id}`

Delete a node and its relationships.

**Response `204`:** No content.

---

#### `POST /nodes/extract`

Enqueue an async extraction job. Returns immediately — the job runs in the background.

**Request body:**
```json
{
  "source": "https://github.com/org/repo"
}
```

`source` can be a repository URL or a local file path.

**Response `200`:** Job enqueued.  
**Response `400`:** Missing or invalid `source`.

---

### Systems

#### `GET /systems`

List systems by type.

**Query params:**

| Param | Type | Description |
|---|---|---|
| `type` | string | Filter by system type (see [System Types](#system-types)) |

**Response `200`:**
```json
[
  {
    "id": "uuid",
    "name": "Core API",
    "type": "backend",
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-01T00:00:00Z"
  }
]
```

---

#### `POST /systems`

Create a system.

**Request body:**
```json
{
  "name": "Core API",
  "type": "backend"
}
```

**Response `201`:** System object.

---

#### `GET /systems/{id}`

Get a system by ID.

**Response `200`:** System object.  
**Response `404`:** System not found.

---

#### `PUT /systems/{id}`

Update a system's name.

**Request body:**
```json
{
  "name": "Core API v2"
}
```

**Response `200`:** Updated system object.  
**Response `404`:** System not found.

---

#### `DELETE /systems/{id}`

Delete a system and its relationships.

**Response `204`:** No content.

---

## Node Types

Each node type has its own `Properties` struct. Pass properties as a JSON object in the `properties` field.

### Backend System

| Type | Properties |
|---|---|
| `backend` | `language`, `framework`, `repository` |
| `endpoint` | `location`, `method`, `path`, `request` (params/headers/body), `response` (statusCode/body) |
| `function` | `location`, `params[]`, `returns[]` |
| `job` | `location`, `schedule` |
| `module` | `location`, `description` |
| `service` | `location`, `protocol`, `port` |
| `use_case` | `location`, `actor`, `description` |

### Business System

| Type | Properties |
|---|---|
| `company` | `mission`, `values[]`, `okrs[]` |
| `business_unit` | `mission`, `okrs[]` |
| `product` | `description`, `metrics[]` |
| `feature` | `description`, `status` |
| `capability` | `description` |

### Client System

| Type | Properties |
|---|---|
| `client` | `language`, `framework`, `platform` |
| `app` | `platform`, `store_url` |
| `platform` | `type`, `url` |
| `screen` | `location`, `route`, `layout` |
| `component` | `location`, `component_type`, `triggers[]` |
| `ui_event` | `location`, `event`, `payload` |
| `state` | `location`, `state_manager`, `possibilities[]` |

### Control System

| Type | Properties |
|---|---|
| `config` | `key`, `default_value`, `description` |
| `secret` | `key`, `provider` |
| `toggle` | `key`, `default_value`, `description` |
| `env_var` | `key`, `description` |

### Data System

| Type | Properties |
|---|---|
| `database` | `engine`, `host`, `port` |
| `table` | `schema_name`, `description` |
| `column` | `data_type`, `nullable`, `description` |
| `schema` | `description` |
| `entity` | `location`, `description`, `fields[]` |
| `data` | `type`, `node_ref`, `description` |
| `dto` | `location`, `description`, `fields[]`, `data_ref` |

### Flow System

| Type | Properties |
|---|---|
| `flow` | `location`, `condition`, `branches[]` |
| `call` | `location`, `target`, `params[]`, `returns[]` |
| `event` | `name`, `payload[]` |
| `queue` | `broker`, `topic` |
| `flow_control` | `location`, `control_type`, `condition` |
| `data_transform` | `location`, `input[]`, `output[]` |

### Infra System

| Type | Properties |
|---|---|
| `cloud_provider` | `name`, `regions[]` |
| `cloud_account` | `account_id`, `provider` |
| `cloud_region` | `provider`, `region_code` |
| `cloud_env` | `environment`, `region` |
| `namespace` | `cluster`, `environment` |
| `vm` | `instance_type`, `os`, `region` |
| `cluster` | `provider`, `version`, `region` |

### Network System

| Type | Properties |
|---|---|
| `network` | `cidr`, `region` |
| `subnet` | `cidr`, `availability_zone` |
| `gateway` | `gateway_type`, `public_ip` |
| `load_balancer` | `lb_type`, `dns_name` |
| `vpn` | `vpn_type`, `endpoint` |
| `firewall` | `rule_count`, `provider` |
| `dns` | `domain`, `provider` |

### Observability System

| Type | Properties |
|---|---|
| `trace` | `service`, `operation` |
| `log` | `service`, `level`, `message` |
| `metric` | `name`, `unit`, `aggregation` |
| `span` | `trace_id`, `operation`, `duration_ms` |
| `alert` | `name`, `condition`, `severity` |

### People System

| Type | Properties |
|---|---|
| `crew` | `mission`, `members[]` |
| `team` | `mission`, `members[]` |
| `squad` | `mission`, `members[]` |
| `person` | `role`, `email`, `teams[]` |

### Hardware System

| Type | Properties |
|---|---|
| `hardware` | `model`, `specs`, `location` |
| `device` | `device_type`, `os`, `serial` |
| `server` | `hostname`, `ip`, `specs` |

---

## Edge Types

Edges represent directed relationships between nodes (`From → To`).

| Type | Description | Extra properties |
|---|---|---|
| `owns` | Entity owns another entity | — |
| `manages` | Entity manages another | — |
| `contains` | Entity contains another | — |
| `enables` | Entity enables functionality | — |
| `owns_service` | Entity owns a service | — |
| `part_of` | Entity is part of another | — |
| `exposes` | Entity exposes an interface | — |
| `triggers` | Entity triggers another | `condition` |
| `uses` | Entity uses another | — |
| `calls` | Entity calls another | — |
| `invokes` | Entity invokes another | — |
| `depends` | Entity depends on another | — |
| `next` | Sequential flow step | `order` |
| `branches` | Conditional branch | `condition` |
| `loops` | Loop back | `condition` |
| `async` | Async relationship | — |
| `dispatches` | Entity dispatches a job | — |
| `consumes` | Entity consumes a queue/event | — |
| `emits` | Entity emits an event | — |
| `transforms` | Entity transforms data | — |
| `persists` | Entity persists data | — |
| `reads` | Entity reads from a store | — |
| `writes` | Entity writes to a store | — |
| `maps_to` | Entity maps to another | — |
| `measures` | Entity measures another | — |
| `runs_on` | Entity runs on infrastructure | — |
| `deployed_in` | Entity is deployed in an environment | — |
| `located_in` | Entity is located in a region/zone | — |
| `connected_to` | Entity is connected to another | — |
| `routes_through` | Traffic routes through entity | — |
| `secured_by` | Entity is secured by another | — |
| `configures` | Entity configures another | — |
| `controls` | Entity controls another | — |
| `uses_secret` | Entity uses a secret | — |

---

## System Types

Systems group related nodes by domain:

| Type | Description |
|---|---|
| `backend` | Server-side services, APIs, functions |
| `business` | Companies, products, teams, capabilities |
| `client` | Frontend apps, screens, components |
| `control` | Configuration, secrets, feature flags |
| `data` | Databases, tables, schemas, entities |
| `flow` | Events, queues, transformations, flows |
| `frontend` | Web frontend specific resources |
| `hardware` | Physical devices, servers, hardware |
| `infra` | Cloud providers, clusters, VMs |
| `network` | Subnets, gateways, load balancers, firewalls |
| `observability` | Traces, logs, metrics, alerts |
| `people` | Crews, squads, teams, persons |

---

## Job System

The job system executes work asynchronously via a buffered channel and goroutine worker.

**Flow:**
1. HTTP handler calls `dispatcher.Dispatch(job)` and returns `200` immediately
2. `ChannelDispatcher` sends the job to a buffered channel (capacity: 100)
3. Background goroutine reads from the channel and calls `job.Run(ctx)` in a new goroutine
4. If the channel is full, the job is dropped and a warning is logged

**Implementing a new job:**

```go
type MyJob struct {
    Payload string
    log     logger.Logger
}

func (j *MyJob) Run(ctx context.Context) error {
    // do work
    return nil
}
```

---

## Testing

```bash
# Run all tests
go test ./...

# Unit tests only
go test ./internal/... ./pkg/...

# E2E tests (HTTP layer, no real DB required)
go test ./test/e2e/...

# With coverage
go test -cover ./...

# Verbose
go test -v ./...
```

Test layers:

| Package | Type | Description |
|---|---|---|
| `pkg/apperror` | Unit | Error construction, Is(), checkers |
| `internal/job` | Unit | Dispatcher channel, context cancel, extract job |
| `internal/service` | Unit | Business logic with mock repositories |
| `internal/controller` | Unit | HTTP handlers with mock services |
| `test/e2e` | E2E | Full HTTP cycle via `httptest.Server` |
# ecox
