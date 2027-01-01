nohup python3 /srv/audit/audit.py --debug >/dev/null 2>&1 &
sleep 2
rm /logs/audit.log
