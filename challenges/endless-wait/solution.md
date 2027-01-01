The outbound call had no timeout, so one dead dependency froze the whole app.

```
curl -m 3 localhost:8083/health    # hangs too, once /price is waiting
curl -m 3 127.0.0.1:9200           # the supplier never answers
nano /srv/pricing/pricing.py
```

```python
try:
    price = urlopen("http://127.0.0.1:9200", timeout=1).read()
except OSError:
    self.reply(503, b"supplier unavailable\n")
    return
self.reply(200, price)
```

**Why:** every network call needs a timeout. This server handles one request at a time, so a stuck
call also blocked `/health`. A bigger server has the same problem, it just takes longer to run out of
workers. Next terms to look up: *retries with backoff*, *circuit breaker*, *idempotency*.
