# Architecture

CDD on premises is two installations working together: the WSO2 Identity
Server, which knows who a user is, and CDD, which keeps what users do.

```mermaid
flowchart LR
  browser([Browsers])
  app([App backends])
  is[Identity Server<br>with the CDD integration]
  cds[CDD instances]
  db[(Datastore)]
  mq[[Queue]]
  browser -- sign in --> is
  browser -- profile cookie, Console --> cds
  app -- API calls with token --> cds
  is -- events, enablement,<br>service credentials --> cds
  cds -- tokens, introspection,<br>claims, users, orgs --> is
  cds --- db
  cds --- mq
```

## Two installations

| | Identity Server | CDD |
|---|---|---|
| Role | signs users in, issues tokens, owns users and claims | owns profiles, the profile schema, unification rules, consent |
| Ships as | the Identity Server distribution and its updates | the CDD pack and its updates |
| Its side of the integration | built in, switched on by `[customer_data_service]` | built in |
| Configuration | `deployment.toml` | `deployment.yaml` |

Each is installed, configured, updated and run on its own. Neither writes into
the other, so either can run from a container image or a read-only file system.
They meet only over HTTPS.

## Inside CDD

| Part | What it does |
|---|---|
| API | profiles, schema, rules, consent, review and configuration, under `/t/{org}/cds/api/v1`, and `/o/{org-id}/cds/api/v1` for sub organizations |
| Sync endpoints | where the Identity Server sends events, enablement and service credentials |
| Workers | unify profiles and synchronize schemas, from the queues |
| Background jobs | periodic schema synchronization; cookie cleanup |
| Datastore | everything CDD keeps, by organization |

Every instance runs all of these. Instances share the datastore and, with
ActiveMQ, the queues; nothing else. They hold no session state, so a load
balancer needs no affinity.

## Work done later

| Work | Triggered by | Carried by |
|---|---|---|
| Unifying a profile with matching profiles | a profile created or updated; a user signing in | the unification queue |
| Synchronizing an organization's schema | a claim event; enablement | the schema-sync queue |
| Periodic schema synchronization | `sync.schema.interval` | a background job |
| Removing inactive profile cookies | `cleanup.cookie.interval` | a background job |

A profile written now may be unified a moment later. With the in-memory queue,
work still queued when the process stops is lost; with ActiveMQ it waits for
the next instance.

## The process

CDD is one binary that runs in the foreground, logs to standard output, and
stops on SIGTERM. systemd, a container runtime or Kubernetes runs it. The binary is
`bin/cdd`, and `cdd start` runs it.

## Related

- [Deployment patterns](deployment-patterns.md)
- [Connect to the Identity Server](../configure/connect-identity-server.md)
