Customers reach the website through an nginx called the edge, which handles HTTPS. Behind it, a second
nginx serves the site. Nobody gets through:

```
curl -L --cacert /srv/edge/edge.crt https://localhost:8444
```

**Goal:** that command answers `site ok`, and plain `http://localhost:8089` still redirects to
`https://localhost:8444`.

| | |
| --- | --- |
| Edge config | `/srv/edge/nginx.conf`, ports 8444 (HTTPS) and 8089 (HTTP) |
| Site config | `/srv/site/nginx.conf`, port 8090 |
| Reload the edge | `nginx -c /srv/edge/nginx.conf -s reload` |
| Reload the site | `nginx -c /srv/site/nginx.conf -s reload` |
