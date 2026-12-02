# Databases

CDD keeps profiles, the profile schema, unification rules, review tasks,
consent, organizations and the per-organization service credentials in one
datastore.

| | Inbuilt (SQLite) | PostgreSQL |
|---|---|---|
| `datasource.type` | `sqlite`, the pack default | `postgres` |
| Instances | one | any number |
| Setup | none: CDD creates the file under `repository/database/` | create the database and its schema |
| Use for | evaluation, demos | production |

The inbuilt database is a single file written by a single process. Beyond that,
profile filters scan the whole table, case-insensitive matching covers ASCII
only, and column lengths are not enforced.

## Use PostgreSQL

1. Create a database and a user that owns it:

    ```sql
    CREATE USER cds WITH PASSWORD '<password>';
    CREATE DATABASE cds_db OWNER cds;
    ```

2. Create the schema:

    ```bash
    psql -h <db-host> -U cds -d cds_db -f <CDD_HOME>/repository/dbscripts/postgres.sql
    ```

3. Point CDD at it in `repository/conf/deployment.yaml`, and give it the
   password as `DB_PASSWORD` (see [Secrets](../secure/secrets.md)):

    ```yaml
    datasource:
      type: "postgres"
      hostname: "db.example.com"
      port: 5432
      username: "cds"
      password: "${DB_PASSWORD}"
      name: "cds_db"
      sslmode: verify-full
    ```

Use `sslmode: require` or `verify-full` anywhere but a single host.

### Connection pool

Each CDD instance holds its own pool. Leave a setting out, or at zero, for the
default:

```yaml
datasource:
  postgres:
    max_open_conns: 100             # connections held, in use and idle together
    max_idle_conns: 25              # unused connections kept open
    conn_max_lifetime_seconds: 1800 # retire a connection at this age
    conn_max_idle_time_seconds: 300 # close a connection unused this long
    connect_timeout_seconds: 10     # bound one connection attempt
```

Keep instances × `max_open_conns` within PostgreSQL's `max_connections`, with
room left for administration.

> **To complete:** pool sizing per load profile.

## Upgrade an existing database

A fresh `postgres.sql` creates every table. A database created by an earlier
release gets the newer tables from `repository/dbscripts/migrations/`, applied
in order:

| Script | Adds |
|---|---|
| `001-identity-resolution-postgres.sql` | the matching index, review tasks and rejections |
| `002-organization-management-postgres.sql` | the organization tables. Apply it before setting `organization_management.enabled: true`. |
| `003-service-credentials-postgres.sql` | the per-organization service credentials |

Apply the scripts a release adds before starting it; see
[Upgrade](../deploy/upgrade.md).
