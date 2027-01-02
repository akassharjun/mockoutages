sed -i 's/^ttl = .*/ttl = 300/' /srv/pages/pages.ini
/srv/pages/restart.sh
redis-cli --scan --pattern 'page:*' | xargs redis-cli del
