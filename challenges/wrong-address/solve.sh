sed "s/^10.255.255.1 /127.0.0.1 /" /etc/hosts > /tmp/hosts
cat /tmp/hosts > /etc/hosts
