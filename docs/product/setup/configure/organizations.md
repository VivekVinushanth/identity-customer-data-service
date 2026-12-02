# Organizations

CDD follows the Identity Server's organizations. Every profile, rule and setting
belongs to one organization, and CDD never mixes them.

## Root organizations

A root organization (a tenant) enables CDD for itself; see
[Enabling an organization](connect-identity-server.md#enable-cdd-for-an-organization).
Each has its own profiles, profile schema, unification rules, consent
categories, review queue and settings, and its own service credentials.

Its APIs are under `/t/{org-handle}/cds/api/v1`.

## Sub organizations

With `organization_management.enabled: true`, sub organizations (B2B) use CDD
through their primary organization:

| | In a sub organization |
|---|---|
| Enabling | follows the primary organization |
| Profiles | its own; created, updated, deleted and linked in the sub organization |
| Profile schema, unification rules | shared from the primary organization, according to its sharing policies; read-only in the sub organization |
| Identity resolution settings | the primary organization's |
| Review tasks | its own, reviewed in the sub organization |
| Consent categories, configuration | read-only in the sub organization. **To confirm:** whether they are the primary organization's. |

Its APIs are under `/o/{org-id}/cds/api/v1`, with the `internal_org_cds_*`
scopes.

> **To confirm:** whether profiles unify across a primary organization and its
> sub organizations, or only within one.

## Settings: per organization and per deployment

| Per organization (the CDD configuration API) | Per deployment (`deployment.yaml`) |
|---|---|
| whether CDD is enabled | where CDD listens, its names, TLS |
| automatic unification, and its threshold | the datastore and the queue |
| the review threshold | whether tolerant matching is allowed at all |
| whether an exact-rule match unifies on its own | whether rules may carry their own evidence strengths |
| the organization's own browser origins (CORS) | browser origins for every organization |
| the applications in `system_applications` | the Identity Server connection |

A deployment setting bounds what an organization can choose: while tolerant
matching is off for the deployment, no organization can create a tolerant
rule.

## Related

- [Connect to the Identity Server](connect-identity-server.md)
- [Configuration reference](configuration-reference.md)
