# Message queue

CDD unifies profiles, and synchronizes each organization's profile schema with
the Identity Server, through two queues.

| `message_queue.type` | Behaviour | Use for |
|---|---|---|
| `memory`, the default | a buffer inside the process. Queued work is lost when the process stops, and new work is dropped while the buffer is full. | evaluation; one instance where a missed unification can wait for the profile's next update |
| `activemq` | durable queues on an ActiveMQ Classic broker, over STOMP | production; always with more than one instance |

## Use ActiveMQ

```yaml
message_queue:
  type: "activemq"
  broker:
    addr: "mq.example.com:61613"
    username: "cds"
    password: "${BROKER_PASSWORD}"
    profile_queue_name: "/queue/cds-profile-unification"
    schema_sync_queue_name: "/queue/cds-schema-sync"
```

Enable the STOMP connector on the broker (port 61613 by default). Every CDD
instance uses the same broker and queue names. CDD reconnects with backoff when
the connection drops.

> **To complete:** broker high availability, and TLS to the broker.

Other brokers can be added as queue providers; see
[Extending queue providers](../../../guides/extending-queue-providers.md).
