# Backup and recovery

## What to back up

| What | How |
|---|---|
| PostgreSQL | its own backups: `pg_dump`, or continuous archiving for point-in-time recovery |
| The inbuilt database | `repository/database/cds.db`, with CDD stopped or with `sqlite3 .backup` |
| `SERVICE_CREDENTIALS_ENCRYPTION_KEY` | in the secret manager, apart from the database backups |
| `deployment.yaml` and the TLS material | with the rest of the deployment's configuration |

The pack itself can be downloaded again, and holds nothing else of yours.

## Restore

1. Restore the database, and the same encryption key.
2. Restore the configuration and the TLS material.
3. Start CDD and check `/cds/api/v1/ready`.

The Identity Server remains the source of users and claims: a restored CDD
reconciles each organization's profile schema with the Identity Server at its
next synchronization. Profile activity written after the backup is lost.

> **To complete:** recovery point and recovery time objectives, and a restore
> drill.
