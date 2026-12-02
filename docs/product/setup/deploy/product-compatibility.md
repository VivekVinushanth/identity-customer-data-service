# Product compatibility

## Identity and access management

CDD works with Identity Server releases that carry the CDD integration. Those
releases turn it on with one block in `deployment.toml`; see
[Connect to the Identity Server](../configure/connect-identity-server.md).

| Identity provider | Supported |
|---|---|
| Identity Server 7.3.0, from update level **To complete** | Yes |
| Identity Server 7.3.0 at an earlier update level, and earlier Identity Server versions | No. They do not carry the integration. |
| Other identity providers | No. `idp.type` takes `wso2is` only. |

Requiring a client certificate on the sync port also needs the Identity Server
update that adds `[customer_data_service.client_certificate]`.

> **To complete:** the update level that first carries the CDD integration
> (after level 26), and the one that adds the client certificate.

## Operating systems

CDD is a single statically linked binary. It needs no Java runtime, no C
library and no other software to run.

| Operating system | Architectures | Pack |
|---|---|---|
| Linux, kernel 3.2 or later | `amd64`, `arm64` | `cdd-linux-amd64`, `cdd-linux-arm64` |
| macOS 12 or later | `arm64`, `amd64` | `cdd-darwin-arm64`, `cdd-darwin-amd64` |
| Windows 10, Windows Server 2016 or later | `amd64` | `cdd-windows-amd64` |

Tested on Ubuntu 24.04 (`amd64`) and macOS 15 (`arm64`). The minimums are those
of the Go release CDD is built with (1.26).

## Databases

CDD keeps its data in a database of its own, separate from the Identity
Server's.

| Database | Tested versions | Use |
|---|---|---|
| Inbuilt (SQLite) | ships in the pack | evaluation only; one instance |
| PostgreSQL | 15 | production |
| MySQL | 8.0 | production; 5.7 is not supported (`WITH RECURSIVE`) |
| SQL Server | 2017, 2019, 2022 | production |
| Oracle | 21c, 23ai | production; 19c is not supported (no native JSON type) |

PostgreSQL and SQLite run on every pull request; MySQL, SQL Server and Oracle
run in TestGrid.

> **To complete:** whether newer releases are claimed untested (PostgreSQL 16
> and 17, MySQL 8.4), or added to TestGrid first.

## Message brokers

| Broker | Tested versions | Use |
|---|---|---|
| In-memory | built in | one instance |
| ActiveMQ Classic, over STOMP | 5.18 | more than one instance, or unification work that must survive a restart |

## JDKs

CDD needs none. The Identity Server runs its side of the integration, so it
follows the Identity Server's JDKs: 7.3.0 needs JDK 21 or later, and is tested
with Temurin 21 and 25.

## Container runtime

> **To complete**
