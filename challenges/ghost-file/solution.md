The audit app still had the deleted log open.

```
lsof +L1                     # an app holds /logs/audit.log (deleted)
/srv/audit/restart.sh        # closes the file, so the kernel frees it
df -h /logs
```

**Why:** `rm` removes a name, not the data. The kernel frees the data only when no names and no open
file descriptors are left. If you cannot restart the process, you can truncate the file through
`/proc/<PID>/fd/<N>`. Proper log rotation avoids this.
