# mockServices

This folder contains all the mock services for testing purposes with the sidecar proxy.

## Available Services

### Simple Mock Service (`./simple/`)

- **Port**: 8080
- **Description**: Basic REST API with health checks, user CRUD operations, and simple test endpoints
- **Features**:
  - Health check endpoints (`/ping`, `/health`, `/ready`)
  - User management (GET, POST, PUT, DELETE `/users`)
  - Test endpoints for delays, custom status codes, echo, and headers
- **Usage**: Perfect for basic sidecar proxy testing

### DummyJSON Mock Service (`./dummyjson/`)

- **Port**: 8083
- **Description**: Simple mock service that mimics the DummyJSON API structure and endpoints
- **Features**:
  - Products, Users, Posts, and Todos endpoints
  - Search functionality across all resources
  - Pagination support (limit/skip parameters)
  - Artificial delay simulation
  - DummyJSON-compatible response format
  - Client IP detection endpoint
- **Usage**: Perfect for testing applications that use DummyJSON-like APIs or need simple fake data

## Quick Start

### Run Simple Service

```bash
cd simple
go run main.go
# Service available at http://localhost:8080
```

### Run DummyJSON Service

```bash
cd dummyjson
go run main.go
# Service available at http://localhost:8083
```

### Run All Services

```bash
# Terminal 1
cd simple && go run main.go

# Terminal 2
cd dummyjson && go run main.go
```

## Docker Support

All services include Dockerfiles for containerized testing:

```bash
# Build simple service
cd simple
docker build -t meshctl/mocks/simple .
docker run -p 8080:8080 meshctl/mocks/simple

# Build DummyJSON service
cd dummyjson
docker build -t meshctl/mocks/dummyjson .
docker run -p 8083:8083 meshctl/mocks/dummyjson
```
