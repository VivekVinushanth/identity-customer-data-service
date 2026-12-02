# Hostnames, cookies and CORS

## Listen address

CDD listens on `addr.host`:`addr.port`, `127.0.0.1:8900` by default. Only a
client on the same host can reach that. Set `addr.host` to `0.0.0.0`, or to the
interface to listen on, as soon as the Identity Server, a load balancer or
browsers reach CDD from elsewhere.

The endpoints only the Identity Server calls listen on `sync.addr.host`:`sync.addr.port`,
`127.0.0.1:8901` by default. Make that reachable by the Identity Server only,
never by browsers or the internet.

## Names

CDD is reached by the Identity Server, by application backends and by
browsers. One name usually serves all of them:

| Setting | Where | What it is |
|---|---|---|
| `server_url` | CDD `deployment.yaml` | CDD's public base URL; it builds the `Location` of a created profile |
| `[customer_data_service] server_url` | Identity Server `deployment.toml` | CDD's public port, which the Console calls |
| `[customer_data_service] sync_url` | Identity Server `deployment.toml` | CDD's sync port, which the Identity Server sends its syncs to; it can use an internal name |

A name browsers reach needs a certificate browsers trust; see
[Certificates](../secure/certificates.md).

### Behind a load balancer or reverse proxy

CDD serves HTTPS itself, so a load balancer in front of it either passes TLS
through or re-encrypts to CDD. Point `server_url` at the load balancer's name.
CDD needs no session affinity.

## The profile cookie

Creating an anonymous profile sets a `cds_profile` cookie in the browser. The
Identity Server reads it when the user signs in, and attaches the anonymous
profile to the user. So the browser has to send the cookie to both CDD and the
Identity Server:

1. Give CDD and the Identity Server's sign-in host names under one parent
   domain, for example `cds.example.com` and `login.example.com`.
2. Set `auth_server.cookieDomain` to that parent domain: `example.com`.

The cookie is `HttpOnly`, `SameSite=None` and, except on `localhost`, `Secure`,
so it needs HTTPS end to end.

If the names do not share a parent domain, sign-in still works but anonymous
activity is not attached to the user, and nothing reports an error.

> **To complete:** the sign-in request parameter that carries the
> `anonymous_profile_tracker` when the cookie cannot be shared.

## CORS

Browsers call CDD from other origins: the Console, and your own applications.
CDD allows:

| Origins | Set in | Apply to |
|---|---|---|
| deployment-wide | `auth.cors_allowed_origins` in `deployment.yaml` | every organization's requests. List the Identity Server's origin here, for the Console and My Account. |
| per organization | `cors_allowed_origins` in the organization's CDD configuration (`PATCH /cds/api/v1/config`) | that organization's requests only. An organization lists its own applications here. |

```yaml
auth:
  cors_allowed_origins:
    - "https://login.example.com"
```
