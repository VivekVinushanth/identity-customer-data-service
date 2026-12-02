# Deployment patterns

## Components

| Component | | Needed |
|---|---|---|
| WSO2 Identity Server | signs users in, issues the tokens CDD accepts, sends CDD events, serves the Console | always |
| CDD | one process per instance | one or more instances |
| Datastore | the inbuilt database, or PostgreSQL | always |
| ActiveMQ | durable queues | for more than one instance |
| Load balancer | in front of the CDD instances | for more than one instance |

## Pattern 1: evaluation on one host

One CDD on the Identity Server's host, with the inbuilt database, the in-memory
queue and the pack's default certificates. This is a pack as extracted.

Not for real traffic: the default private key is public, the in-memory queue
loses queued work on a restart, and the inbuilt database cannot be shared or
scaled.

## Pattern 2: one instance

```mermaid
flowchart LR
  clients([Browsers, app backends]) --> cds[CDD]
  is[Identity Server] <--> cds
  cds --> db[(PostgreSQL)]
```

One CDD on PostgreSQL, with certificates for the deployment's names, run as a
service. CDD is unavailable while it restarts.

Add ActiveMQ if unification work must survive a restart.

## Pattern 3: highly available

```mermaid
flowchart LR
  clients([Browsers, app backends]) --> lb[Load balancer]
  is[Identity Server] --> lb
  lb --> cds1[CDD 1] & cds2[CDD 2]
  cds1 & cds2 --> is
  cds1 & cds2 --> db[(PostgreSQL)]
  cds1 & cds2 <--> mq[[ActiveMQ]]
```

Two or more CDD instances behind a load balancer, sharing:

- the same `deployment.yaml`
- the same secrets, `SERVICE_CREDENTIALS_ENCRYPTION_KEY` above all
- one PostgreSQL database
- one ActiveMQ broker

Instances share nothing else, so any instance can serve any request and the
load balancer needs no session affinity. Check instances with
`/cds/api/v1/ready`.

For the database and broker to match, make them highly available as well.

> **To complete:** a multi-data-center pattern.

## Network flows

| From | To | Port | Authentication | For |
|---|---|---|---|---|
| Identity Server | CDD | 8901, the sync port | Basic, the sync credential | events; enabling an organization; the organization's service credentials |
| CDD | Identity Server | 9443 | the organization's client credentials | tokens, token introspection, claims, applications, users, organizations |
| App backends | CDD | 8900 | Bearer token with the `iam-cds` audience | the CDD APIs |
| Browsers | CDD | 8900 | token, or the profile cookie | the Console's **Customer Data** pages; anonymous profiles |
| CDD | PostgreSQL | 5432 | user and password | the datastore |
| CDD | ActiveMQ | 61613 | user and password | the queues |

Open only these, in these directions.
