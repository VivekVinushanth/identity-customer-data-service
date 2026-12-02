# Containers

## CDD

CDD suits a container as it is: one process in the foreground, logs on
standard output, stopped with SIGTERM.

- Run `bin/cdd start` as the container's command, as a non-root user.
- Expose port 8900, with `addr.host: 0.0.0.0`, and port 8901 to the Identity
  Server only, with `sync.addr.host: 0.0.0.0`.
- Mount `deployment.yaml` over `repository/conf/deployment.yaml`.
- Mount the TLS material over `tls.cert_dir`.
- Pass secrets as environment variables.
- Probe `/cds/api/v1/health` for liveness and `/cds/api/v1/ready` for
  readiness.

> **To complete:** the official image, and its tags.

## The Identity Server

The Identity Server image needs only its own configuration changes: the
`[customer_data_service]` block in `deployment.toml` (see
[Connect to the Identity Server](../configure/connect-identity-server.md)), and
CDD's certificate in its trust store.

## Kubernetes

- Run CDD as a Deployment of two or more replicas, on PostgreSQL and ActiveMQ;
  see [Deployment patterns](deployment-patterns.md#pattern-3-highly-available).
- Use a rolling update with `maxUnavailable: 0`.
- Set `terminationGracePeriodSeconds` above `shutdown.grace_period_seconds`.
- Give the readiness probe a timeout of a few seconds: the database check runs
  within it.
- Keep secrets in a Secret, and the configuration in a ConfigMap.

> **To complete:** the supported Helm chart, its values, and resource requests
> and limits.
