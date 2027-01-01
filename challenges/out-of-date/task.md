The checkout page is served over HTTPS, and clients refuse to connect:

```
curl --cacert /srv/checkout/ca.crt https://localhost:8443
```

**Goal:** that exact command answers `checkout ok`.

| | |
| --- | --- |
| nginx config | `/srv/checkout/nginx.conf` |
| Certificate | `/srv/checkout/checkout.crt`, renewed automatically |
| Reload nginx | `nginx -c /srv/checkout/nginx.conf -s reload` |

`curl -k` turns the check off. That hides the problem from you, and not from your customers.
