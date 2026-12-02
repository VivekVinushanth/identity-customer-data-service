# Architecture

<!-- The diagrams are rendered from docs/images/architecture/src (Mermaid .mmd and context.svg) to PNG at 2x on a white background. Update the source and render it again when a flow changes. -->

CDD is one Go service beside the Identity Server. It keeps the profiles; the
Identity Server keeps the users and tells CDD when they change. This page shows
how the pieces fit and the flows between the two.

---

## System context

![System context](../images/architecture/context.png)

| | Who calls | How it is authenticated | What for |
|---|---|---|---|
| 1 | Applications → CDD public API | Bearer JWT with `aud` `iam-cds` and the organization of the path | Create, update and read profiles |
| 2 | Console → CDD public API | Opaque Identity Server token, accepted when introspection says `client_id` is `CONSOLE` | The CDD screens of the Console |
| 3 | Console → Identity Server | The Console session | `PATCH /api/server/v1/configs/cds` turns CDD on for an organization |
| 4 | Identity Server → CDD sync port | HTTP Basic with the sync admin credentials, optionally a client certificate | User, session, claim, organization and configuration events |
| 5 | CDD → Identity Server | A token of the organization, from the [service credentials](../guides/service-credentials.md) | Token, introspection, JWKS, organizations, SCIM users, claims, applications |

CDD has two listeners, both HTTPS:

- **Public** (`addr`, port 8900): every API under `/t/{org}/cds/api/v1`, or
  `/t/{root}/o/{orgId}/cds/api/v1` for a sub-organization, plus the untenanted
  `/cds/api/v1/health` and `/ready`.
- **Sync** (`sync.addr`, port 8901): the five `…/sync` routes only the Identity
  Server calls. When it is set, the public port answers those routes with 404.
  With `sync.require_client_cert` the handshake needs a client certificate from
  `sync.client_trust_store`.

---

## Inside CDD

| Layer | Parts |
|---|---|
| Edge | Listeners, then request context, access log, CORS (deployment and per-organization origins), the `/t/` organization dispatcher, the sync-route filter and audit. Each handler authenticates and authorizes itself through `internal/system/security`. |
| Domain | `profile`, `profile_schema`, `unification_rules`, `identity_resolution`, `consent`, `sharing`, `organization`, `admin_config`, `application`, `service_credentials` |
| Async | Two queues (profile unification, schema sync), in memory or ActiveMQ. Workers for unification, schema sync, cookie cleanup and temporary profile cleanup. Durable [background jobs](background-jobs.md). |
| Platform | The identity provider adapter (`idp.type`), per-node caches with a TTL, the database (SQLite, PostgreSQL, MySQL, SQL Server, Oracle), and secrets from the environment or `repository/conf/secrets.env` |

Every table carries `org_id`. Profiles stay in their organization; what an
organization shares down the tree is configuration (see
[Organizations](organizations.md)).

| Area | Tables |
|---|---|
| Profiles | `profiles`, `profile_reference`, `application_data`, `profile_cookies`, `profile_consents` |
| Definitions | `profile_schema`, `unification_rules`, `consent_categories`, `consent_category_attributes` |
| Resolution | `blocking_keys`, `review_tasks`, `rejection_pairs` |
| Tenancy | `organizations`, `cds_config`, `applications`, `org_service_credentials`, `resource_sharing_policy`, `resource_sharing_policy_target` |
| Runtime | `background_jobs` |

---

## Identity Server and CDD

The Identity Server side is a set of extension bundles:

| Bundle | Does |
|---|---|
| `event.handler` | Sends user events (add, claim update, delete), claim events and organization events |
| `auth.handler` | Copies the `cds_profile` cookie of the browser into the authentication context |
| `auth.listener` | Sends sign-in, sign-out and session expiry |
| `config.mgt` | Keeps the per-organization enable flag, and creates the service credentials |
| `client` | Posts to `[customer_data_service] sync_url` with Basic auth and, when configured, a client certificate |

A failed sync never fails the Identity Server operation; the Identity Server
logs it. User add, claim update and delete are tried twice, on network errors
or 5xx.

### Turning CDD on for an organization

![Turning CDD on](../images/architecture/enable-cdd.png)

The Identity Server stores the flag only after CDD accepts it. The first enable
also runs the initial [schema sync](../guides/schema-sync.md) and seeds the
mandatory "Identity Data" consent category. Sub-organizations take the flag of
their root, and CDD serves one only when the organization access policy of the
primary organization includes it.

### An anonymous visitor

![Anonymous visitor](../images/architecture/anonymous-visitor.png)

CDD sets `cds_profile` on `auth_server.cookieDomain`. It has to be a domain the
Identity Server shares, or the browser does not bring the cookie to sign-in and
the visitor is never linked. See [Profiles](profiles.md).

### Sign-up and sign-in

![Sign-up and sign-in](../images/architecture/sign-in-linking.png)

Only claims under `http://wso2.org/claims/` reach CDD. When CDD reads a user
from the Identity Server, it leaves out the identity claims of the account
(`http://wso2.org/claims/identity/*`). The
attributes the Identity Server owns win over what the anonymous profile held.
See [IS Sync](../guides/is-sync.md).

### A claim change, and a deleted user

![Claim change and user delete](../images/architecture/user-claims-delete.png)

### Sign-out and session expiry

![Sign-out and session expiry](../images/architecture/sign-out.png)

The Identity Server sends `SESSION_EXPIRE` when the browser comes back with an
expired session, not when the session times out.

### Schema sync

![Schema sync](../images/architecture/schema-sync.png)

Every event re-syncs the identity attributes of the organization. Deleting an
attribute starts an attribute purge; see
[Deleting an attribute](profile-schema.md#deleting-an-attribute).

### Organizations

![Organizations](../images/architecture/organizations.png)

The organization routes exist when `organization_management.enabled` is on.

### Authenticating an API call

![Authenticating an API call](../images/architecture/api-authentication.png)

The scopes of each operation are listed in `auth_server.required_scopes`; a
token needs all of them. A sub-organization path uses the `internal_org_cds_*`
scopes, and introspection with the credentials of its primary organization.

---

## Unification

![Unification](../images/architecture/unification.png)

What runs after a profile is enqueued. The thresholds come from the
configuration of the primary organization. [How Unification Works](how-unification-works.md)
covers the blocking index, scoring and merge cases in detail, and
[Reviewing Matches](../guides/reviewing-matches.md) the review queue.
