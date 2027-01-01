The site redirected every request to HTTPS, because every request reached it over plain HTTP.

```
curl -i --cacert /srv/edge/edge.crt https://localhost:8444    # 301 to the same address
tail /srv/site/access.log                                     # the site itself sends the 301
nano /srv/site/nginx.conf                                     # if ($http_x_forwarded_proto = http) {
nginx -c /srv/site/nginx.conf -s reload
curl -i http://localhost:8089                                 # still redirects, as it should
```

Moving the redirect to the edge works too, because the edge knows what the customer used.

**Why:** when a proxy ends HTTPS, the server behind it sees only the proxy's plain HTTP connection. The
proxy has to pass on what the customer used, usually in `X-Forwarded-Proto`, and the server has to read
it. Trust that header only from your own proxy: anybody can send one. The term for this setup is *TLS
termination*.
