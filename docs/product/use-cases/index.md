# Use cases

> **Outline.** Content follows the platform page *Use cases*, with the
> differences below. Final text after the release.

| Use case | Use it when |
|---|---|
| [Unify anonymous and registered profiles](self-registration.md) | a visitor interacts anonymously, then signs up |
| [Accumulate data across multiple devices](cross-device.md) | a user interacts anonymously on several devices, then signs in |
| [Stitch user profiles across websites](lead-stitching.md) | a visitor interacts anonymously across applications or domains, matched by a shared identifier |

## Before you begin

- CDD is set up and enabled for your organization; see
  [Connect to the Identity Server](../setup/configure/connect-identity-server.md).
- An application in the Identity Server can call CDD: JWT access tokens with
  the `iam-cds` audience, and the CDD profile scopes.
- The profile attributes your activity maps to are defined.
- For lead stitching, the unification rules are defined.

## On-premises differences, for all use cases

| | Platform | On premises |
|---|---|---|
| Token endpoint | the platform's | `https://<is-host>:9443/oauth2/token` |
| CDD API base | the platform's API host | `https://<cds-host>:8900/t/<org-handle>/cds/api/v1` |
| Application | a machine-to-machine application | the same, configured in the Identity Server Console |
| Profile cookie | handled by the platform | needs CDD and the sign-in host under one parent domain; see [The profile cookie](../setup/configure/hostnames-cookies-cors.md#the-profile-cookie) |
