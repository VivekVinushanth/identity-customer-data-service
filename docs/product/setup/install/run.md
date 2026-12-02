# Run CDD

## Start

```bash
cd <CDD_HOME>
bin/start.sh            # or bin/cdd start; bin\start.bat on Windows
bin/start.sh --debug    # with logging at DEBUG
```

CDD runs in the foreground and logs to standard output. It refuses to start if
its address is already taken, rather than failing inside the server's startup.

To run it in the background, as a service, see
[Install as a Linux service](install.md#install-as-a-linux-service).

## Stop

Ctrl+C in the foreground, or SIGTERM from a service manager. CDD stops taking
requests, then finishes the requests and queue work in flight within
`shutdown.grace_period_seconds` (25 by default).

There is no `stop` or `status` command: whatever runs CDD stops it and reports
on it.

## Check that it works

At start, CDD warns about each secret in `repository/conf/secrets.env` that is
still empty. The health endpoints answer without a token:

```bash
curl -k https://localhost:8900/cds/api/v1/health   # the process is serving
curl -k https://localhost:8900/cds/api/v1/ready    # and its datastore answers
```

## Then

[Connect CDD to the Identity Server](../configure/connect-identity-server.md)
and enable it for an organization.
