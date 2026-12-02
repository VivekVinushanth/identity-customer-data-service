# Connect CDD to the Identity Server

Identity Server releases that support CDD carry their side of the integration.
Connecting CDD takes a block in the Identity Server's configuration, the
matching settings in CDD, and enabling CDD for each organization.

## Before you begin

- An Identity Server release that supports CDD; see
  [Product compatibility](../deploy/product-compatibility.md).
- CDD installed and running; see [Install](../install/install.md).
- Each side trusts the other's certificate; see
  [Certificates](../secure/certificates.md). Packs and a default Identity Server
  already trust each other on one host.

## Switch CDD on in the Identity Server

Add to `<IS_HOME>/repository/conf/deployment.toml`, then restart the Identity
Server:

```toml
[customer_data_service]
enable = true
server_url = "https://cds.example.com:8900"
sync_url = "https://cds-sync.example.com:8901"
admin_username = "cds-sync"
admin_password = "$env{CDD_ADMIN_PASSWORD}"
```

| Key | |
|---|---|
| `enable` | turns the integration on |
| `server_url` | CDD's public port, which the Console calls |
| `sync_url` | CDD's sync port (`sync.addr` in CDD), which the Identity Server sends its events, enablement and service credentials to |
| `admin_username`, `admin_password` | the sync credential the Identity Server presents to CDD. It is not an Identity Server account. |

The pack serves the sync endpoints on a port of their own, 8901, and answers
404 for them on 8900. Without `sync_url`, the Identity Server sends them to
`server_url`, and enabling an organization fails with
`The Customer Data Directory returned status 404`. Leave `sync_url` out only
when CDD's `deployment.yaml` has no `sync` block, so CDD serves the syncs on
8900.

Keep the password out of the file: `$env{...}` reads an environment variable,
and `$secret{...}` reads the Identity Server's
[secure vault](https://is.docs.wso2.com/en/latest/deploy/security/encrypt-passwords-with-cipher-tool/).

With `enable = true`, the Identity Server also puts in place the CDD event
handlers, the CDD API resources and their scopes, the Console's **Customer
Data** pages, and the token introspection rule CDD uses. Without the block, the
Identity Server is configured as if CDD did not exist.

> **To complete:** whether the Console reaches CDD by `server_url`, or needs its
> own setting when browsers reach CDD by another name.

## Match the settings in CDD

In `<CDD_HOME>/repository/conf/deployment.yaml`:

| Setting | Value |
|---|---|
| `auth_server.host`, `auth_server.port` | the Identity Server's host and HTTPS port |
| `auth_server.admin_username` | the same as `admin_username` above |
| `AUTH_SERVER_ADMIN_PASSWORD` | the same as `admin_password` above, as a [secret](../secure/secrets.md) |
| `server_url` | CDD's public base URL |
| `sync.addr.host`, `sync.addr.port` | where `sync_url` above points |

A pack's defaults match a default Identity Server on the same host.

> **To complete:** the introspection client, once the identity provider
> configuration settles.

## Enable CDD for an organization

Each root organization turns CDD on for itself, in the Console under **Customer
Data**, or with the server configuration API, `/api/server/v1/configs/cds`.

> **To complete:** the API request body and its scope.

```mermaid
sequenceDiagram
  actor admin as Organization admin
  participant is as Identity Server
  participant cds as CDD
  admin->>is: turn on CDD
  is->>is: create the "Customer Data Service" application
  is->>cds: send its client credentials
  cds->>is: request a token with them
  cds->>cds: store them, encrypted
  is->>cds: CDD enabled
  cds->>is: read claims (first schema sync)
  cds->>cds: seed default consent categories
```

1. The Identity Server creates an application named "Customer Data Service" in
   the organization. It cannot be edited or deleted from the Console or the
   APIs.
2. It sends the application's client credentials to CDD, which verifies them
   with a token request and stores them encrypted. CDD uses them for its calls
   to the Identity Server for that organization, and never holds Identity
   Server administrator credentials.
3. It tells CDD the organization is enabled. CDD runs the first schema
   synchronization and seeds the default consent categories.

Until then, CDD refuses the organization's profile, schema and rule requests.
Turning CDD off and on again issues new credentials.

For sub organizations, see [Organizations](organizations.md).

## What the Identity Server sends CDD

| Event | CDD |
|---|---|
| A user is added | creates the user's profile, or makes the browser's anonymous profile theirs |
| A user signs in | attaches the browser's anonymous profile to the user, and unifies it with the user's profile |
| A user's claims change | updates the profile's identity attributes |
| A user is deleted | marks the profile deleted |
| A session ends | deactivates the browser's profile cookie |
| A claim is added, changed or removed | resynchronizes the organization's profile schema |
| An organization is added, changed or removed | updates its organization records |

CDD also resynchronizes each organization's schema every
`sync.schema.interval`, so a missed claim event is corrected.

## Let applications call CDD

Applications call CDD with JWT access tokens from the Identity Server. CDD
accepts a token for the organization in the path, carrying the `iam-cds`
audience and the operation's scope, that the Identity Server reports active.

> **To complete:** link to *Calling the CDD APIs*.
