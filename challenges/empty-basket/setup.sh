# Start with more memory than the settings say. The limit drops to 20 MB once the pages have
# filled it, so Redis stays full when it frees some buffers of its own.
redis-server /srv/redis/redis.conf --maxmemory 22mb
for _ in {1..40}; do [ "$(redis-cli ping 2>/dev/null)" = PONG ] && break; sleep 0.1; done
for i in {1..200}; do echo "rpush basket:customer-$i book-$i pen"; done | redis-cli >/dev/null
redis-cli rpush basket:mia chair >/dev/null
nohup python3 /srv/basket/basket.py >/dev/null 2>&1 &
/srv/pages/restart.sh >/dev/null
curl -s "http://localhost:8085/[1-800]" >/dev/null # real visits fill the cache
redis-cli config set maxmemory 20mb >/dev/null
