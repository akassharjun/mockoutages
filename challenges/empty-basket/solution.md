Redis was full. The product pages were cached with no expiry, so they piled up until there was no room
for a basket.

```
tail /srv/basket/basket.log     # OOM command not allowed when used memory > 'maxmemory'
redis-cli info memory           # used_memory has reached maxmemory, the policy is noeviction
redis-cli --bigkeys             # the big ones are all page:...
redis-cli ttl page:1            # -1 means that it never expires
nano /srv/pages/pages.ini       # ttl = 300
/srv/pages/restart.sh
redis-cli --scan --pattern 'page:*' | xargs redis-cli del
```

**Why:** a cache entry without an expiry is a memory leak. At the limit, `noeviction` makes Redis refuse
writes, for everyone who shares it. The quick fixes are traps here: `FLUSHALL` deletes the baskets, more
memory fills up again, and `allkeys-lru` may throw away a basket to make room for a page. With
`volatile-lru`, Redis only evicts keys that have an expiry, so it is a good second safety net. Better
still, do not keep a cache and data you cannot lose in the same Redis.
