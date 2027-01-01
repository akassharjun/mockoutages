nginx sits in front of a small shop app. Every request through it returns 502:

```
curl -i http://localhost:8088
```

**Goal:** `localhost:8088` answers `shop ok`.

| | |
| --- | --- |
| nginx config | `/srv/gateway/nginx.conf` |
| nginx errors | `/srv/gateway/error.log` |
| Reload nginx | `nginx -c /srv/gateway/nginx.conf -s reload` |

Leave the shop app alone.
