# Security guidelines for production

Follow these alongside the Identity Server's
[security guidelines](https://is.docs.wso2.com/en/latest/deploy/security/security-guidelines/),
which apply to the Identity Server side of the deployment.

## Product level

### Security updates

Apply WSO2 updates to CDD as they are released; see
[Get updates](../install/get-updates.md).

### Certificates

Replace the pack's default key pair. Its private key is public. See
[Certificates](certificates.md).

### Credentials

- Keep every credential out of `deployment.yaml`, in the environment, a secret
  manager or a `secrets.env` readable only by the CDD user. See
  [Secrets](secrets.md).
- Use a long random sync credential, and never an Identity Server account's
  password.
- Set `SERVICE_CREDENTIALS_ENCRYPTION_KEY`, and back it up apart from the
  database.

### Default ports

CDD listens on 8900, and on 8901 for the endpoints only the Identity Server
calls. Change `addr.port` if your policy requires it, together with
`server_url` and the Identity Server's `[customer_data_service] server_url`;
change `sync.addr.port` together with its `sync_url`.

### Browser access

- Allow only the origins that need CDD in `auth.cors_allowed_origins`, and have
  each organization list its own applications rather than adding them
  deployment-wide.
- Serve CDD over HTTPS to browsers. The profile cookie is `Secure` and
  `SameSite=None`.

### API access

- Give each application only the CDD scopes it uses.
- Keep `identity_resolution.allow_evidence_strength_override` off unless rule
  authors need it.

### Logs

CDD logs to standard output. Collect them, keep them for your audit period, and
avoid `DEBUG` in production.

## OS level

- Run CDD as its own user, with no login shell, owning `<CDD_HOME>`. Never as
  root.
- Make `repository/conf/secrets.env` and the private key readable by that user
  only.
- Install only what the deployment needs. CDD itself needs no runtime.
- Allow only the ports in [Network flows](../deploy/deployment-patterns.md#network-flows)
  through the host firewall.
- Use SSH with keys, with root login disabled.
- Keep the OS up to date. Test updates in a staging environment first.
- Back up as in [Backup and recovery](../deploy/backup-and-recovery.md).

## Network level

- Do not expose CDD to the internet beyond what browsers need. App backends and
  the Identity Server can reach it on an internal network.
- Keep the database and the broker on an internal network, reachable from CDD
  only, with TLS.
- Put two or more instances behind a load balancer for failover; see
  [Deployment patterns](../deploy/deployment-patterns.md).
- Log at the network level, for example at the load balancer, and review it.

> **To complete:** rate limiting and request-size limits at the edge.
