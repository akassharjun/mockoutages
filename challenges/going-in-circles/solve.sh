# shellcheck disable=SC2016  # these are nginx variables
sed -i 's/($scheme = http)/($http_x_forwarded_proto = http)/' /srv/site/nginx.conf
nginx -c /srv/site/nginx.conf -s reload
sleep 1
