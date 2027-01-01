The config belonged to root with mode 600, so the `app` user could not read it.

```
tail /srv/billing/billing.log        # PermissionError
ls -l /srv/billing/config.ini        # -rw------- root root
chgrp app /srv/billing/config.ini
chmod 640 /srv/billing/config.ini    # owner rw, group r, others nothing
/srv/billing/restart.sh
```

**Why:** the kernel checks the process's user and groups against the file. `chmod 777` or running as
root would also "work", but both expose the secret or give the app more power than it needs. The
usual name for this is *least privilege*.
