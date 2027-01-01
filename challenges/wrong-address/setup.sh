nohup python3 /srv/payments/payments.py 9100 "payments ok" >/dev/null 2>&1 &
echo "10.255.255.1 payments.lab" >> /etc/hosts
sleep 1
