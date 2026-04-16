#!/bin/bash
set -euo pipefail

DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-deployiq}"
DB_PASSWORD="${DB_PASSWORD:-deployiq}"
DB_NAME="${DB_NAME:-deployiq}"

export PGPASSWORD="$DB_PASSWORD"

echo "Seeding sample incidents into pgvector..."

psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" <<'EOF'
-- Seed 20 realistic past incidents for RAG retrieval
INSERT INTO incidents (deployment, namespace, severity, summary, diagnosis, root_cause, resolution) VALUES
('api-server', 'production', 'critical',
 'Complete service outage after deploy v2.3.1',
 'Service went offline immediately after deployment. All pods entered CrashLoopBackOff within 60 seconds.',
 'Missing required environment variable DATABASE_URL in new deployment config. Application panicked on startup.',
 'Added missing DATABASE_URL to Kubernetes secret and redeployed. Rollback to v2.3.0 restored service within 5 minutes.'),

('payment-service', 'production', 'critical',
 'High error rate (45%) after migrating to new database schema',
 'Error rate spiked to 45% post-deploy. Logs show SQL errors: column ''user_id'' does not exist.',
 'Schema migration ran but was not backward compatible. New code expected column that migration renamed.',
 'Rolled back application to previous version. Forward-ported migration to maintain backward compatibility.'),

('api-server', 'production', 'warning',
 'P99 latency increased from 120ms to 2.4s after deploy',
 'Latency spike correlates exactly with deploy timestamp. Database queries taking 10x longer.',
 'New ORM version introduced N+1 query problem in user lookup. Each request spawning 50+ DB queries.',
 'Identified via query logging. Added eager loading to user associations. Deployed hotfix.'),

('worker-service', 'production', 'critical',
 'OOM kill loop: pods killed every 5 minutes',
 'Pods consuming 4x expected memory within minutes of startup. Memory grows linearly with uptime.',
 'Memory leak in goroutine pool. Goroutines not being properly cleaned up after task completion.',
 'Rolled back to v1.8.2. Fixed goroutine lifecycle management. Deployed v1.8.3 with fix.'),

('auth-service', 'staging', 'warning',
 'Certificate expiry causing intermittent 503 errors',
 'TLS handshake failures on 15% of requests. Certificate expired 2 days ago.',
 'TLS certificate for internal service mesh expired. Renewal cron job had been disabled during infrastructure migration.',
 'Renewed certificate via cert-manager. Re-enabled certificate renewal automation.'),

('api-server', 'production', 'critical',
 'Database connection pool exhausted under load',
 'Max connection limit reached. New requests timing out waiting for connections.',
 'Connection pool size set to 5 (default). Concurrent users exceeded pool capacity after traffic spike.',
 'Emergency: increased pool size to 50 via config hot-reload. Added connection pool monitoring alert.'),

('recommendation-engine', 'production', 'warning',
 'CPU throttling causing slow recommendations',
 'CPU usage at 95% for 30+ minutes. Recommendations taking 8s vs expected 200ms.',
 'ML model inference not batched efficiently. Each request running full model pass. CPU limits too low.',
 'Increased CPU limits from 500m to 2000m. Added request batching. Long-term: optimize model serving.'),

('notification-service', 'production', 'critical',
 'Kafka consumer group lag growing unbounded',
 'Consumer group lag increased from 0 to 500k messages in 2 hours. Notifications not being sent.',
 'Consumer crashed due to malformed message in topic. Dead letter queue not configured. Consumer stuck.',
 'Added dead letter queue. Restarted consumer. Processed backlog over 4 hours. Added malformed message handling.'),

('api-server', 'production', 'warning',
 'Gradual memory increase over 6 hours post-deploy',
 'Heap size growing 50MB/hour. No OOM kill yet but trend points to exhaustion in 8 hours.',
 'In-memory cache unbounded. New feature added cache without expiry policy.',
 'Added TTL to cache entries (1 hour). Memory stabilized after cache entries expired.'),

('web-frontend', 'production', 'warning',
 'Image pull failure causing pod startup delays',
 'New pods taking 15+ minutes to start. ImagePullBackOff in pod events.',
 'Docker image tag v3.2.0 pushed to wrong registry. Deployment referencing GHCR but image is on Docker Hub.',
 'Re-tagged and pushed image to GHCR. Updated deployment image reference.'),

('api-server', 'production', 'info',
 'Elevated 4xx rate after API version deprecation',
 'HTTP 404 rate increased 10% after removing deprecated v1 endpoints.',
 'Clients still calling deprecated /v1/ endpoints that were removed in this deploy.',
 'Added redirect from /v1/ to /v2/ endpoints. Notified API consumers of migration path.'),

('data-pipeline', 'production', 'critical',
 'Pipeline failing: S3 access denied after IAM role rotation',
 'All S3 write operations failing with AccessDenied. Data pipeline completely blocked.',
 'IAM role rotation during maintenance window revoked S3 permissions. New role missing required S3 policy.',
 'Attached S3 write policy to new IAM role. Resumed pipeline. Lost 2 hours of data backfilled from Kafka.'),

('search-service', 'production', 'warning',
 'Elasticsearch index out of disk space causing degraded search',
 'Search returning stale results. Elasticsearch logs show disk watermark exceeded.',
 'Elasticsearch disk usage at 95%. Old indices not being cleaned up. Log retention policy misconfigured.',
 'Deleted 30-day old indices. Reconfigured ILM policy. Added disk usage alert at 80%.'),

('api-server', 'staging', 'warning',
 'Health check failing due to slow DB connection initialization',
 'Kubernetes marking pods unhealthy during startup. Rolling deploy stuck.',
 'Health check endpoint queries DB. During cold start, DB connection pool not yet warmed up. Query times out.',
 'Added initialDelaySeconds=30 to liveness probe. DB pool now warmed before health checks begin.'),

('ml-inference', 'production', 'critical',
 'Model serving OOM after upgrading to larger model',
 'All inference pods OOMKilled within seconds of receiving first request.',
 'Model v2 requires 8GB RAM per pod. Memory limit still set to 2GB from v1 configuration.',
 'Rolled back to model v1. Updated memory limits to 10GB. Tested in staging before re-deploying v2.'),

('api-server', 'production', 'critical',
 'Deadlock in database transactions causing request timeouts',
 'P99 latency at 30s. DB shows many long-running transactions. Application logs show transaction timeout errors.',
 'New feature introduced concurrent writes to same rows without consistent lock ordering. Deadlock cycle formed.',
 'Killed long-running transactions. Deployed hotfix with consistent lock ordering. Deadlocks eliminated.'),

('event-processor', 'production', 'warning',
 'Goroutine leak causing memory growth in event processor',
 'Goroutine count growing from 100 to 50k over 24 hours. Memory following same trend.',
 'Context not properly passed to goroutines. They continue running after request context cancelled.',
 'Fixed context propagation. Added goroutine count metric. Deployed with 24h monitoring.'),

('api-server', 'production', 'warning',
 'Rate limiter misconfigured: blocking legitimate traffic',
 '30% of requests returning 429. Customers reporting service unavailable.',
 'New rate limiter config used wrong key (IP instead of user ID). Shared office IPs hitting limit immediately.',
 'Rolled back rate limiter config. Updated to use user ID as rate limit key. Gradually re-deployed.'),

('batch-processor', 'production', 'critical',
 'Schema migration failure left database in inconsistent state',
 'Migration failed halfway through. Some tables have new schema, some have old. Application crash-looping.',
 'Migration not wrapped in transaction. Network timeout mid-migration. No rollback mechanism.',
 'Manual DB repair: completed partial migration manually. Added transaction wrapper to all future migrations.'),

('api-gateway', 'production', 'warning',
 'Config change broke upstream service routing',
 'Traffic to /api/v2/users returning 502. Upstream service not receiving requests.',
 'Nginx config update had typo in upstream address. loadbalancer.internal vs load-balancer.internal.',
 'Corrected typo in nginx config. Reloaded nginx without downtime via SIGHUP.');
EOF

echo "Seeded 20 incidents successfully."
echo "Note: Embeddings are stub values. Set ANTHROPIC_API_KEY/OPENAI_API_KEY and run the embedding backfill to enable RAG search."
