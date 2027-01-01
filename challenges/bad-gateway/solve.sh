sed -i 's/127.0.0.1:3001/127.0.0.1:3000/' /srv/gateway/nginx.conf
nginx -c /srv/gateway/nginx.conf -s reload
sleep 1
