This never answers, and while it waits even `/health` stops responding:

```
curl -m 5 localhost:8083/price
```

The app calls a supplier that has stopped replying.

**Goal:** `/price` returns status 503 within 2 seconds.

| | |
| --- | --- |
| Code | `/srv/pricing/pricing.py` |
| Restart | `/srv/pricing/restart.sh` |

You cannot fix the supplier. Make the app survive it.
