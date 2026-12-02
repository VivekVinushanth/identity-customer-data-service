# Unify anonymous and registered profiles

> **Outline.** Content follows the platform page of the same name, with the
> [on-premises differences](index.md#on-premises-differences-for-all-use-cases).
> Final text after the release.

## Sections

- The flow: anonymous activity, sign-up, merge by `user_id`
- Configure: the profile attributes, and their merge strategy
- Implement
  1. Get an access token
  2. Create a temporary profile
  3. Capture activity against the profile
  4. Pass the tracker into sign-in
  5. Profiles merge automatically

## On premises

- **To confirm:** the sign-in parameter that carries `anonymous_profile_tracker`.
