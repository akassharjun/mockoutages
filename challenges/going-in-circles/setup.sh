set -e
openssl req -x509 -newkey rsa:2048 -nodes -days 365 -subj "/CN=localhost" -addext "subjectAltName=DNS:localhost" \
  -keyout /srv/edge/edge.key -out /srv/edge/edge.crt 2>/dev/null
nginx -c /srv/site/nginx.conf
nginx -c /srv/edge/nginx.conf
