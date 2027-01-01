This command fails, although the payments service is running on this very machine:

```
curl -m 5 http://payments.lab:9100
```

**Goal:** that exact command answers `payments ok`.

Do not touch the payments service.
