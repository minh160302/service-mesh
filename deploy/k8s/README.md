# Sidecar Proxy Stack Deployment

This directory contains Kubernetes manifests and scripts for deploying the sidecar proxy stack with MySQL database integration.

## Prerequisites

- Kubernetes cluster (Minikube, kind, or cloud provider)
- kubectl configured
- For Minikube: `minikube tunnel` running to access LoadBalancer services

## Quick Start

### 1. Configure Database Credentials

Create `secret-values.env`, and it should contain:
```
root-password=your_secure_password
database=your_database_name
```

**Important:** The `secret-values.env` file is gitignored and should never be committed.

### 2. Deploy the Stack

```bash
./deploy.sh
```

This script will:
- Create Kubernetes secret from `secret-values.env`
- Deploy MySQL, sidecar, Prometheus, and Grafana
- Wait for all deployments to be ready

### 3. Access Services

In a separate terminal, start Minikube tunnel:
```bash
minikube tunnel
```

Get external IPs:
```bash
kubectl get services
```

Access the services:
- **Sidecar Proxy**: `http://<meshctl-external-ip>:8888/api/*`
- **Prometheus**: `http://<prometheus-external-ip>:9090`
- **Grafana**: `http://<grafana-external-ip>:3000` (admin/admin)
- **Metrics**: `http://<meshctl-external-ip>:8888/metrics`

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