This fails for every customer:

```
curl -X POST localhost:8084/mia/lamp
```

**Goal:** it answers `added lamp`, and keeps working as more product pages are visited. Nobody may lose
what is already in their basket.

| | |
| --- | --- |
| Baskets | `/srv/basket` |
| Product pages | `curl localhost:8085/1`, code in `/srv/pages` |
| Restart the product pages | `/srv/pages/restart.sh` |
| Redis | `redis-cli`, settings in `/srv/redis/redis.conf` |

This Redis has all the memory it is going to get.
