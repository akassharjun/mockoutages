The avatar service answers every request with an error. A restart helps for a while, and then the errors
come back.

```
curl localhost:8084
```

**Goal:** it answers `avatar ok`, and keeps doing so however many requests arrive.

| | |
| --- | --- |
| Code | `/srv/avatars/avatars.py` |
| Restart | `/srv/avatars/restart.sh` |
| Log | `/srv/avatars/avatars.log` |
