# Get WSO2 updates

CDD receives fixes and security updates through the WSO2 update tool, like the
Identity Server.

> **To complete:** how to set up the update tool for a CDD pack, the update
> commands, and a link to the WSO2 updates documentation. The release
> candidate packs do not carry the update tool setup yet.

An update can carry database changes. Apply the scripts it adds under
`repository/dbscripts/migrations/` before starting the updated CDD; see
[Upgrade](../deploy/upgrade.md).

The Identity Server is updated on its own. The Identity Server versions
each CDD release supports are in
[Product compatibility](../deploy/product-compatibility.md).
