# Deployment checklist

| Area | Check | See |
|---|---|---|
| Compatibility | The Identity Server is at a release and update level that carries the CDD integration. | [Product compatibility](product-compatibility.md) |
| Sizing | Each instance has the CPU and memory for its load. | [System requirements](../install/install.md#system-requirements) |
| Pattern | The deployment pattern fits the availability you need. | [Deployment patterns](deployment-patterns.md) |
| Database | PostgreSQL, created from `postgres.sql`, with TLS, and a pool that fits `max_connections`. | [Databases](../configure/databases.md) |
| Queue | ActiveMQ for more than one instance, or for durable queues. | [Message queue](../configure/message-queue.md) |
| Identity Server | The `[customer_data_service]` block is in place, the sync credential matches on both sides, and CDD is enabled for each organization. | [Connect to the Identity Server](../configure/connect-identity-server.md) |
| Listen address | `addr.host` is reachable by the Identity Server, application backends and browsers. | [Hostnames](../configure/hostnames-cookies-cors.md#listen-address) |
| Names | `server_url` and the Identity Server's `[customer_data_service] server_url` use the deployment's names, and its `sync_url` points at the sync port. | [Names](../configure/hostnames-cookies-cors.md#names) |
| Cookies | CDD and the Identity Server's sign-in host share a parent domain, set as `auth_server.cookieDomain`. | [The profile cookie](../configure/hostnames-cookies-cors.md#the-profile-cookie) |
| CORS | The Identity Server's origin is in `auth.cors_allowed_origins`; organizations list their own applications. | [CORS](../configure/hostnames-cookies-cors.md#cors) |
| Certificates | The default key pair is replaced, and CDD and the Identity Server trust each other. | [Certificates](../secure/certificates.md) |
| Secrets | Secrets are out of `deployment.yaml`; `SERVICE_CREDENTIALS_ENCRYPTION_KEY` is set, the same on every instance, and backed up. | [Secrets](../secure/secrets.md) |
| Hardening | The product-, OS- and network-level guidelines are applied. | [Security guidelines](../secure/security-guidelines.md) |
| Service | CDD runs as a service, as its own user, with a stop timeout above `shutdown.grace_period_seconds`. | [Install as a Linux service](../install/install.md#install-as-a-linux-service) |
| Monitoring | Health checks use `/cds/api/v1/ready`; logs are collected; alerts are set. | [Monitor](monitor.md) |
| Backups | The database, the encryption key and the configuration are backed up, and a restore has been tried. | [Backup and recovery](backup-and-recovery.md) |
