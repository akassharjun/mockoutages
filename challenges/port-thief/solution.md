An old report process was already listening on port 8080.

```
/srv/orders/start.sh; tail /srv/orders/orders.log    # Address already in use
ss -ltnp                                             # shows the PID on :8080
kill <PID>
/srv/orders/start.sh; curl localhost:8080
```

**Why:** a listening socket belongs to one process. A second `bind()` on the same address and port
fails with `EADDRINUSE`. Plain `kill` sends SIGTERM, which lets a process shut down cleanly.
`kill -9` cannot be caught, so keep it as a last resort.
