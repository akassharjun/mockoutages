# shellcheck disable=SC2016  # $PATH belongs in the file as it is
echo 'export PATH="$PATH:/opt/sales/bin"' >> /root/.bashrc
echo '0 3 * * * /srv/sales/nightly.sh >> /srv/sales/nightly.log 2>&1' | crontab -
cron
sleep 1 # cron misses a crontab edit made in the same second as it starts
# Last night's run, with the environment cron gives a job.
env -i HOME=/root LOGNAME=root SHELL=/bin/sh PATH=/usr/bin:/bin /srv/sales/nightly.sh >> /srv/sales/nightly.log 2>&1
rm -f /srv/sales/total.new
