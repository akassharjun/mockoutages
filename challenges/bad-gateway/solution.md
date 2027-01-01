nginx forwarded to port 3001, but the app listens on 3000.

```
curl -i localhost:8088             # 502, sent by nginx
tail /srv/gateway/error.log        # connect() failed ... 127.0.0.1:3001
ss -ltnp                           # the app is on 3000
curl localhost:3000                # shop ok, so the app is fine
nano /srv/gateway/nginx.conf       # proxy_pass http://127.0.0.1:3000;
nginx -t -c /srv/gateway/nginx.conf
nginx -c /srv/gateway/nginx.conf -s reload
```

**Why:** 502 means the proxy could not get a valid reply from the server behind it. 504 means it
waited too long. 503 means temporarily unavailable. Always work out which hop produced the error
before you change anything.
