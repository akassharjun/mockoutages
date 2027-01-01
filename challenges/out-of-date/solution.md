The certificate was renewed on disk, but nginx still sent the old one from memory.

```
openssl s_client -connect localhost:8443 </dev/null | openssl x509 -noout -dates    # expired
openssl x509 -noout -dates -in /srv/checkout/checkout.crt                           # valid
nginx -c /srv/checkout/nginx.conf -s reload
```

**Why:** most servers read their certificate and configuration once, at startup. Changing the file does
not change the running process. Whatever renews a certificate must also reload the server, for example
with certbot's `--deploy-hook`. Monitor the certificate that the server really sends, and not the file.
