# Secrets

Credentials never go into `deployment.yaml`. The configuration names them as
`${NAME}`, and CDD reads each from the environment when it starts.

## The secrets

| Variable | What it is | Needed |
|---|---|---|
| `AUTH_SERVER_ADMIN_PASSWORD` | the sync credential's password; the same as `[customer_data_service] admin_password` in the Identity Server | always |
| `SERVICE_CREDENTIALS_ENCRYPTION_KEY` | seals the per-organization service credentials | always in production |
| `AUTH_SERVER_CLIENT_SECRET` | the secret of `auth_server.client_id` | **To complete** |
| `INTROSPECTION_CLIENT_SECRET` | the secret of `auth_server.introspection_client_id` | **To complete** |
| `DB_PASSWORD` | the PostgreSQL user's password | with PostgreSQL |
| `BROKER_PASSWORD` | the ActiveMQ user's password | with ActiveMQ |

## Supplying them

Set them in the environment, or keep them in
`<CDD_HOME>/repository/conf/secrets.env`, one `KEY=VALUE` per line:

```bash
install -m 600 -o cds -g cds /dev/null /opt/cds/repository/conf/secrets.env
```

`cdd start` reads the file. A variable already set in the environment wins over
it, so a deployment with a secret manager, or a Kubernetes Secret, supplies them
as environment variables and needs no file.

## The sync credential

The Identity Server presents the sync credential on CDD's sync endpoints: for
events, for enabling an organization, and for sending its service credentials.
It is a shared secret between the two, not an Identity Server account. Use a
long random value:

```bash
openssl rand -base64 32
```

To rotate it, change it on both sides and restart both.

## The encryption key

When CDD is enabled for an organization, the Identity Server sends CDD the
credentials of that organization's "Customer Data Service" application. CDD
seals their secrets with `SERVICE_CREDENTIALS_ENCRYPTION_KEY` (AES-256-GCM)
before storing them.

```bash
openssl rand -base64 32
```

- Give every instance the same key.
- Back it up apart from the database. Without it, the stored credentials cannot
  be read, and CDD cannot call the Identity Server for those organizations.
- Without a key, CDD uses `auth_server.client_id` for every organization.
- A key that is set but not usable stops CDD at start.

> **To complete:** recovering from a lost key (turning CDD off and on for each
> organization issues new credentials), and rotating the key.
