# Upgrade

## Updates within a release

Apply WSO2 updates with the update tool; see
[Get updates](../install/get-updates.md).

## To a new CDD release

1. Check the new release supports your Identity Server, in
   [Product compatibility](product-compatibility.md).
2. Back up the database and the configuration.
3. Stop CDD.
4. Apply, in order, the scripts under `repository/dbscripts/migrations/` that
   your database does not have yet; see
   [Databases](../configure/databases.md#upgrade-an-existing-database).
5. Extract the new pack, and carry over `deployment.yaml`, `secrets.env` and the
   TLS material. Compare `deployment.yaml` with the new pack's for new
   settings.
6. Start CDD and check `/cds/api/v1/ready`.

New behaviour that would change which profiles get unified arrives switched
off. For example, tolerant matching stays off until
`identity_resolution.fuzzy_matching_enabled` is set.

> **To complete:** whether instances of two releases can run against one
> database during a rolling upgrade, or an upgrade needs all instances stopped.

## The Identity Server

Upgrade the Identity Server as its documentation describes, and keep the
`[customer_data_service]` block in its `deployment.toml`. Check that the CDD
release you run supports the new Identity Server version.
