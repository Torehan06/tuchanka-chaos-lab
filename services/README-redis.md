# Redis Service Configuration

No custom code is required for the Redis component. 

The service should run using the standard community container image:
- **Image**: `redis:7-alpine`
- **Default Port**: `6379`
- **Kubernetes Service Name**: `redis-service` (allowing the backend service to locate it at `redis-service:6379`)
