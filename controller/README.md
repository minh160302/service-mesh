# MeshCTL Controller

This service is responsible for serving log-sampling configuration to sidecar proxies. The configuration is specified in a YAML file and is loaded at startup. The service provides a simple HTTP API to retrieve the configuration.

We can configure log sampling at three levels:
- Global default: applies to all services and routes that don't have explicit overrides
- Service-level: applies to all routes within a service that don't have explicit overrides
- Route-level: applies to a specific path and method within a service