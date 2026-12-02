# Stitch user profiles across websites

> **Outline.** Content follows the platform page of the same name, with the
> [on-premises differences](index.md#on-premises-differences-for-all-use-cases).
> Final text after the release.

## Sections

- The flow: anonymous profiles in each application, merged by a unification
  rule on a shared identifier
- Configure: the shared identifier as an attribute, and a unification rule on it
- Implement
  1. Get an access token
  2. Create a temporary profile at each touch point
  3. Write the shared identifier and activity
  4. The unification rule stitches the profiles
  5. Surface the unified profile at sign-in

## On premises

- Each application's domain lists its origin for CORS, in the organization's
  CDD configuration.
