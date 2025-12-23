# Sidecar Proxy Stack Deployment

This directory contains deployment configurations for the sidecar proxy stack using **Docker Compose** or **Kubernetes**, with MySQL database integration for centralized logging.

---

## Overview

The sidecar proxy stack includes:

- **Main Application**: Mock service (DummyJSON API) on port 8080
- **Sidecar Proxy**: HTTP proxy with logging and metrics on port 8888
- **MySQL Database**: Centralized log storage (query logs without entering pods)
- **Prometheus**: Metrics collection and querying
- **Grafana**: Visualization dashboards

---

## Directory Structure

```
setup/
├── README.md                    # This file
├── test-requests.sh             # Load testing script
├── docker/                      # Docker Compose setup
│   ├── .env                     # Database credentials (gitignored)
│   ├── .env.example             # Template for credentials
│   ├── docker-compose.yml       # Full stack definition
│   └── prometheus.yml           # Prometheus configuration
└── kubernetes/
    └── simple/
        ├── sidecar-demo.yml     # Kubernetes manifests
        ├── deploy.sh            # Deployment script
        ├── secret-values.env    # Database credentials (gitignored)
        └── secret-values.env.example  # Template
```

---

## Prerequisites

### For Docker Compose
- Docker Desktop installed and running
- Docker Hub account (for building custom images)

### For Kubernetes
- Kubernetes cluster (Minikube, kind, or cloud provider)
- `kubectl` configured to access your cluster
- Minikube installed: `brew install minikube`
- Docker Hub account (for multi-arch image builds)

---

## Building the Sidecar Image

### Prerequisites

1. Create a Docker Hub account at https://hub.docker.com
2. Login to Docker:
```bash
docker login
```

### Multi-Architecture Build (Required for Kubernetes)

Build for both AMD64 (Intel/AMD) and ARM64 (Apple Silicon) architectures:

```bash
cd sidecar

# Build and push multi-arch image
docker buildx build --platform linux/amd64,linux/arm64 \
  -t emelina/meshctl-sidecar:latest \
  --push .
```

**Replace `emelina` or  with your Docker Hub username.**

### Update Image References

After building with your Docker Hub account, update the image name in:
- `docker/docker-compose.yml` (line with `sidecar:`)
- `kubernetes/simple/sidecar-demo.yml` (line with `- name: sidecar`)


---

## Quick Start

### Option 1: Docker Compose

#### 1. Configure Database Credentials

Create `docker/.env`:
```bash
cd docker
cp .env.example .env
# Edit .env with your credentials
```

Your `.env` should contain:
```
MYSQL_ROOT_PASSWORD=your_password
MYSQL_DATABASE=meshlogs
```

#### 2. Start the Stack

```bash
docker-compose up -d
```

#### 3. Wait for Services

```bash
# Check status (wait for "healthy")
docker-compose ps
```

#### 4. Test the Deployment

```bash
cd ..
./test-requests.sh
```

#### 5. Verify Database Logs

```bash
docker exec -it mysql-db mysql -uroot -p<your_password> meshlogs -e "SELECT COUNT(*) FROM mesh_logs;"
```

**Service Endpoints:**
- Sidecar Proxy: http://localhost:8888/api/*
- Metrics: http://localhost:8888/metrics
- Prometheus: http://localhost:9090
- Grafana: http://localhost:3000 (admin/admin)

#### 6. Stop the Stack

```bash
cd docker
docker-compose down -v  # -v removes volumes
```

---

### Option 2: Kubernetes

#### 1. Start Minikube

```bash
minikube start
```

#### 2. Configure Database Credentials

Create `kubernetes/simple/secret-values.env`:
```bash
cd kubernetes/simple
cp secret-values.env.example secret-values.env
# Edit secret-values.env with your credentials
```

Your `secret-values.env` should contain:
```
root-password=your_password
database=meshlogs
```

#### 3. Deploy the Stack

```bash
./deploy.sh
```

This will:
- Create Kubernetes secret from `secret-values.env`
- Deploy MySQL, sidecar, Prometheus, and Grafana
- Wait for all deployments to be ready (2-5 minutes)

#### 4. Start Minikube Tunnel

**In a separate terminal**, run:
```bash
minikube tunnel
```

Keep this running.

#### 5. Get Service IPs

```bash
kubectl get services
```

Wait for `EXTERNAL-IP` column to show IP addresses (not `<pending>`).

#### 6. Test the Deployment

```bash
# Get sidecar URL
SIDECAR_URL="http://$(kubectl get service meshctl -o jsonpath='{.status.loadBalancer.ingress[0].ip}'):8888"

# Generate test traffic
cd ../../..
./setup/test-requests.sh
```

#### 7. Verify Database Logs

```bash
kubectl exec -it $(kubectl get pod -l app=mysql -o jsonpath='{.items[0].metadata.name}') -- \
  mysql -uroot -p<your_password> meshlogs -e "SELECT COUNT(*) FROM mesh_logs;"
```

**Service Endpoints:**
- Sidecar Proxy: `http://<meshctl-ip>:8888/api/*`
- Prometheus: `http://<prometheus-ip>:9090`
- Grafana: `http://<grafana-ip>:3000` (admin/admin)
- Metrics: `http://<meshctl-ip>:8888/metrics`

#### 8. Cleanup

```bash
kubectl delete -f sidecar-demo.yml
kubectl delete secret mysql-credentials
minikube stop
```

## Database Access

### Query Logs from MySQL

Get the MySQL pod name:
```bash
kubectl get pods -l app=mysql
```

Access MySQL:
```bash
kubectl exec -it <mysql-pod-name> -- mysql -uroot -p7580meshctl meshctlAdmin
```

Example queries:
```sql
-- View recent logs
SELECT * FROM mesh_logs ORDER BY ts DESC LIMIT 10;

-- Count errors
SELECT COUNT(*) FROM mesh_logs 
WHERE http_response_status_code >= 500;

-- Find slowest requests
SELECT url_path, event_duration_ms 
FROM mesh_logs 
ORDER BY event_duration_ms DESC 
LIMIT 10;
```

## Testing

Generate test traffic:
```bash
# From project root
SIDECAR_URL="http://<meshctl-external-ip>:8888" ./setup/test-requests.sh
```

Verify logs are being stored:
```bash
kubectl exec -it <mysql-pod-name> -- \
  mysql -uroot -p7580meshctl meshctlAdmin \
  -e "SELECT COUNT(*) FROM mesh_logs;"
```

## Configuration

### Database Schema

Location: `observability/logs/sql/init.sql`

The database contains:
- **mesh_logs** table: Stores all request/response logs
- **v_logs_flat** view: Compatibility view for easier querying

### Environment Variables (Sidecar)

- `UPSTREAM_HOST`: Main application host (default: localhost)
- `UPSTREAM_PORT`: Main application port (default: 8080)
- `DB_HOST`: MySQL hostname (default: mysql)
- `DB_PORT`: MySQL port (default: 3306)
- `DB_USER`: Database user (default: root)
- `DB_PASSWORD`: From secret
- `DB_NAME`: From secret

## Alternative: Using Environment Variables

Instead of `secret-values.env`, you can use environment variables:

```bash
export MYSQL_ROOT_PASSWORD=7580meshctl
export MYSQL_DATABASE=meshctlAdmin
./deploy.sh
```

## Cleanup

Delete all resources:
```bash
kubectl delete -f sidecar-demo.yml
kubectl delete secret mysql-credentials
```

## Troubleshooting

**Pods not starting:**
```bash
kubectl get pods
kubectl describe pod <pod-name>
kubectl logs <pod-name> -c <container-name>
```

**Database connection issues:**
```bash
# Check MySQL is running
kubectl get pod -l app=mysql

# Check sidecar logs
kubectl logs <meshctl-pod> -c sidecar
```

**Secret not found:**
```bash
# Verify secret exists
kubectl get secret mysql-credentials

# Recreate if needed
kubectl delete secret mysql-credentials
./deploy.sh
```


## Files

- `sidecar-demo.yml`: Complete Kubernetes manifests
- `deploy.sh`: Deployment script with secret creation
- `secret-values.env`: Database credentials (gitignored, create from template)
- `secret-values.env.example`: Template for credentials

## Notes

- MySQL data is stored in `emptyDir` volume (ephemeral)
- For production, use PersistentVolume for MySQL data
- Change default Grafana password after first login
- Logs are sent to both stdout and MySQL database