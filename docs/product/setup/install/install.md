# Install CDD

## Prerequisites

### System requirements

These are for CDD alone. The Identity Server, the database and the message
broker have their own; see the
[Identity Server requirements](https://is.docs.wso2.com/en/latest/deploy/get-started/install/#prerequisites).

| | Evaluation | Production, per instance |
|---|---|---|
| CPU | **To complete** | **To complete** |
| Memory | **To complete** | **To complete** |
| Disk | 100 MB for the pack, plus the inbuilt database | 100 MB for the pack; data lives in PostgreSQL |

The pack is about 20 MB. CDD logs to standard output, so log storage is wherever
the service manager or container runtime keeps it.

> **To complete:** production figures from performance tests, per load profile
> (profiles held, events and API requests per second).

### Environment compatibility

| | Supported |
|---|---|
| Operating system | Linux (`amd64`, `arm64`), macOS (`arm64`, `amd64`), Windows (`amd64`) |
| Identity Server | 7.3.0, at an update level that carries the CDD integration |
| Datastore | the inbuilt database (SQLite, in the pack), for evaluation; PostgreSQL, MySQL, SQL Server or Oracle, for production |
| Message broker | ActiveMQ Classic over STOMP, for more than one instance |
| Java | none |

Versions are in [Product compatibility](../deploy/product-compatibility.md).

### Required applications

CDD is a single statically linked binary. It needs no Java runtime, no C
library and no other software to run.

| Application | Needed for |
|---|---|
| `unzip` | extracting the pack |
| `openssl`, and `keytool` from the Identity Server's JDK | generating the encryption key, replacing certificates and adding them to trust stores |

## Install the pack

Extracting the pack is the installation. Nothing has to run to complete it.

```bash
unzip choreo-cdd-linux-amd64-<version>.zip -d /opt
cd /opt/choreo-cdd-<version>
less LICENSE.txt
```

Pick the pack for the machine: `choreo-cdd-<os>-<arch>-<version>.zip`, where
`<os>` is `linux`, `darwin` or `windows` and `<arch>` is `amd64` or `arm64`.
Every pack extracts to `choreo-cdd-<version>/`, whatever its platform. Get them
from the [releases page](https://github.com/wso2/identity-customer-data-service/releases).

On macOS, if the zip was downloaded with a browser and extracted in Finder,
clear the quarantine flag once: `xattr -dr com.apple.quarantine <CDD_HOME>`.

### What a pack holds

```
<CDD_HOME>/
├── bin/
│   ├── cdd                         the runtime: `cdd start`
│   └── start.sh                    runs it in the foreground (start.bat on Windows)
├── repository/
│   ├── conf/
│   │   ├── deployment.yaml         the configuration
│   │   └── secrets.env             the secrets, shipped empty for you to fill in
│   ├── database/                   the inbuilt database, when it is used
│   ├── dbscripts/                  the schema for each supported database
│   └── resources/security/         the TLS material, and a README on replacing it
├── updates/
│   └── product.txt                 identifies the pack to the update service
├── version.txt
├── LICENSE.txt
└── README.md
```

## Install as a Linux service

CDD runs in the foreground and stops on SIGTERM, which is what systemd expects.
Run it as its own user, never as root:

```bash
sudo useradd --system --home-dir /opt/cds --shell /usr/sbin/nologin cds
sudo chown -R cds:cds /opt/cds
```

`/etc/systemd/system/cds.service`:

```ini
[Unit]
Description=Customer Data Directory
After=network-online.target
Wants=network-online.target

[Service]
User=cds
Group=cds
WorkingDirectory=/opt/cds
ExecStart=/opt/cds/bin/cdd start
Restart=on-failure
TimeoutStopSec=40
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now cds
journalctl -u cds -f
```

Keep `TimeoutStopSec` above `shutdown.grace_period_seconds` (25 by default), so
CDD can finish its work before systemd kills it.

Secrets come from `repository/conf/secrets.env` or from the unit's environment
(`EnvironmentFile=`); see [Secrets](../secure/secrets.md).

## Uninstall

1. Turn CDD off for each organization in the Identity Server, and remove the
   `[customer_data_service]` block from its `deployment.toml`.
2. Stop CDD, and remove its service unit if there is one.
3. Delete `<CDD_HOME>`. With PostgreSQL, drop the CDD database if its data is no
   longer needed.
