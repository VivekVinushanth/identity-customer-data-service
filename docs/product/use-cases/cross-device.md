# Accumulate data across multiple devices

> **Outline.** Content follows the platform page of the same name, with the
> [on-premises differences](index.md#on-premises-differences-for-all-use-cases).
> Final text after the release.

## Sections

- The flow: a temporary profile per device, merged at sign-in by `user_id`
- Configure: attributes with the `combine` merge strategy
- Implement
  1. Get an access token
  2. Create a temporary profile on each device
  3. Capture activity against that profile
  4. Pass each device's tracker into sign-in
  5. Profiles merge automatically
