The script calls `sales-total`, which is in `/opt/sales/bin`. Your shell searches that folder. cron does
not.

```
crontab -l                     # 03:00, and where the output goes
cat /srv/sales/nightly.log     # sales-total: command not found
command -v sales-total         # /opt/sales/bin/sales-total
grep PATH ~/.bashrc            # only interactive shells read this file
nano /srv/sales/nightly.sh     # call /opt/sales/bin/sales-total
```

Setting `PATH=/usr/bin:/bin:/opt/sales/bin` at the top of the crontab works too. cron does not expand
`$PATH` there, so write it out.

You can try a script with an environment like cron's, without waiting for the night:

```
env -i HOME=/root SHELL=/bin/sh PATH=/usr/bin:/bin /srv/sales/nightly.sh
```

**Why:** a program inherits its environment from whatever starts it. Your shell builds one from files
such as `.bashrc`. cron starts jobs with a very small one. "It works by hand" often means that
the two environments differ: the PATH, the working directory, the user or the language.
