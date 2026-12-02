# Profiles

A **profile** is the central entity in the Customer Data Directory (CDD). It represents
a single person's collected data — their identity attributes, behavioral traits
and per-application data — unified across all their interactions.

<!-- Image: the profile list in the Console. -->

## Temporary and permanent profiles

Profiles are either **temporary** (anonymous) or **permanent** (identified).

### Temporary profile

- Created when an anonymous user first interacts, for example by visiting a
  website
- Has no `user_id`
- Accumulates behavioral data during the anonymous session

### Permanent profile

- Has a `user_id`, set when the user signs in or is created in the Identity
  Server
- Acts as the master record for that person
- May have one or more temporary profiles merged into it over time

## How a temporary profile becomes permanent

The browser holds a temporary profile through a cookie. When the user signs up
or signs in, the Identity Server attaches that temporary profile to the user,
and it is merged into the user's permanent profile. Activity from before the
user had an account is kept.

## Profile structure

| Field | Description |
|---|---|
| `profile_id` | System-generated UUID. Immutable. |
| `user_id` | The user's ID in the Identity Server. Empty on anonymous profiles. |
| `identity_attributes` | Attributes sourced from the Identity Server's claims, for example email, phone and name. Keyed by attribute name. |
| `traits` | Behavioral or preference data, for example download count or segment tags. |
| `application_data` | Per-application data, keyed by the application's ID. |
| `meta.created_at` | When the profile was created. Read-only. |
| `meta.updated_at` | When the profile was last modified. Read-only. |
| `merged_from` | References to profiles that were unified into this one. |
| `merged_to` | Set on child profiles; points to the master profile they were merged into. |

<!-- Image: the profile structure. -->

## When a user is deleted

Deleting a user in the Identity Server marks their profile deleted, and it is
no longer listed.

## Related

- [Profile attributes](profile-attributes.md)
- [Unification rules](unification-rules.md)
