# Configuration reference

All of CDD's configuration is in `<CDD_HOME>/repository/conf/deployment.yaml`.
A value written as `${NAME}` is read from the environment variable `NAME` when
CDD starts; see [Secrets](../secure/secrets.md).

Every CDD instance of one deployment needs the same configuration.

## Server

| Setting | Default | |
|---|---|---|
| `addr.host` | `127.0.0.1` | the address to listen on |
| `addr.port` | `8900` | the HTTPS port |
| `server_url` | `https://localhost:8900` | CDD's public base URL |
| `sync.addr.host`, `sync.addr.port` | `127.0.0.1`, `8901` | the port of the endpoints only the Identity Server calls, its `[customer_data_service] sync_url`. Without `sync.addr`, they are served on `addr` |
| `sync.require_client_cert` | `false` | require a client certificate on the sync port |
| `sync.client_trust_store` | `client_trust_store.pem` | the client certificates the sync port accepts |
| `log.log_level` | `${LOG_LEVEL}` | `DEBUG`, `INFO`, `WARN` or `ERROR` |
| `shutdown.grace_period_seconds` | `25` | how long a stop waits for in-flight work |

## TLS

See [Certificates](../secure/certificates.md).

| Setting | Default | |
|---|---|---|
| `tls.cert_dir` | `repository/resources/security` | where the files below are |
| `tls.server_cert`, `tls.server_key` | `server.crt`, `server.key` | CDD's certificate and private key |
| `tls.trust_store` | `trust_store.pem` | the certificates CDD trusts when it calls the Identity Server; the system's CAs when empty |
| `tls.mtls_enabled` | `true` | CDD presents its certificate as a client certificate when it calls the Identity Server |

## Identity Server

> These settings change with the identity provider configuration now in
> progress. **To complete** once it lands.

| Setting | Default | |
|---|---|---|
| `idp.type` | `wso2is` | the identity provider |
| `idp.service_credentials.encryption_key` | `${SERVICE_CREDENTIALS_ENCRYPTION_KEY}` | seals the per-organization service credentials; see [Secrets](../secure/secrets.md#the-encryption-key) |
| `auth_server.host`, `auth_server.port` | `localhost`, `9443` | the Identity Server |
| `auth_server.cookieDomain` | `localhost` | the domain of the profile cookie; see [Cookies](hostnames-cookies-cors.md#the-profile-cookie) |
| `auth_server.admin_username`, `admin_password` | `admin`, `${AUTH_SERVER_ADMIN_PASSWORD}` | the sync credential the Identity Server presents |
| `auth_server.client_id`, `client_secret` | | the client CDD uses for an organization it holds no service credentials for |
| `auth_server.introspection_client_id`, `introspection_client_secret` | | the client CDD introspects tokens with |
| `auth_server.introspectionEndpoint`, `tokenEndpoint`, `revocationEndpoint`, `claimsEndpoint` | the Identity Server's | paths on the Identity Server; leave as they are |
| `auth_server.required_scopes` | | the scope each operation needs; leave as it is |

## Organizations and browsers

| Setting | Default | |
|---|---|---|
| `organization_management.enabled` | `false` | sub organizations, and sharing with them. Needs the organization tables. |
| `auth.cors_allowed_origins` | local development origins | browser origins allowed for every organization; see [CORS](hostnames-cookies-cors.md#cors) |

## Datastore and queue

See [Databases](databases.md) and [Message queue](message-queue.md).

| Setting | Default | |
|---|---|---|
| `datasource.type` | `sqlite` in a pack | `sqlite` or `postgres` |
| `datasource.hostname`, `port`, `name`, `username`, `password`, `sslmode` | | PostgreSQL |
| `datasource.postgres.*` | | the connection pool |
| `datasource.sqlite.path` | `repository/database/cds.db` | the inbuilt database file |
| `message_queue.type` | `memory` | `memory` or `activemq` |
| `message_queue.broker.*` | | the ActiveMQ broker and queue names |

## Identity resolution

These apply to every organization.

| Setting | Default | |
|---|---|---|
| `identity_resolution.fuzzy_matching_enabled` | `false` | allows **Tolerant** unification rules. While it is off, new tolerant rules are refused and stored ones are evaluated as exact. |
| `identity_resolution.allow_evidence_strength_override` | `false` | lets a rule carry its own match and mismatch strengths |

## Background jobs

| Setting | Default | |
|---|---|---|
| `sync.schema.enabled`, `sync.schema.interval` | `true`, `3600` seconds | reconcile each organization's profile schema with the Identity Server's claims, beyond the claim events |
| `cleanup.cookie.enabled`, `interval`, `batch_size` | `true`, `86400` seconds, `500` | remove inactive profile cookies |
