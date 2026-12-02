# Monitor CDD

## Health

| Endpoint | Answers 200 when | Use for |
|---|---|---|
| `GET /cds/api/v1/health` | the process is serving | liveness |
| `GET /cds/api/v1/ready` | the datastore answers as well | readiness; load balancer health checks |

Neither needs a token.

After every configuration change, check `/cds/api/v1/ready`, and read the
warnings CDD logs at start, such as an empty secret.

## Logs

CDD logs to standard output, at `log.log_level`. Collect them with the service
manager (`journalctl -u cds`) or the container runtime.

> **To complete:** the log format, audit logs, and what to alert on in them.

## Metrics and alerts

> **To complete:** the metrics CDD exposes, dashboards, and alerts. Candidates:
> readiness failures; unification queue backlog; database latency and pool
> saturation; failed calls to the Identity Server (token, introspection);
> certificate expiry.
