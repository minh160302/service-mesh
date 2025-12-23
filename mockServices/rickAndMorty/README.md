# Rick and Morty Mock Service

A simple mock service that mimics the [Rick and Morty API](https://rickandmortyapi.com/documentation/) structure and endpoints. This service provides fake REST API data for testing purposes and runs on port 8084.

## Quick Start

### Build and Run Locally

```bash
# Build and run directly
go run main.go

# Or build binary first
go build -o rickandmorty-service
./rickandmorty-service
```

### Docker

```bash
docker build -t meshctl/mocks/rickandmorty .
docker run -p 8084:8084 meshctl/mocks/rickandmorty
```