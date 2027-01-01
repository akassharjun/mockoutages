nohup python3 /srv/shop/shop.py 3000 "shop ok" >/dev/null 2>&1 &
nginx -c /srv/gateway/nginx.conf
sleep 1
