Every request opened the avatar file and never closed it, until the process reached its limit of 64 open
files.

```
tail /srv/avatars/avatars.log               # [Errno 24] Too many open files
ls -l /proc/$(pgrep -of avatars.py)/fd      # the same file, dozens of times
grep "open files" /proc/$(pgrep -of avatars.py)/limits
```

```python
def load(path):
    with open(path, "rb") as f:
        return f.read()
```

Restart the service after the change.

**Why:** the kernel gives a process a *file descriptor* for each file, socket and pipe it has open, and
limits how many it may hold. A restart returns them all, which is why it seems to help. Raising the
limit with `ulimit -n` only delays the failure. To tell a leak from a limit that is too low, watch the
count: a leak keeps growing with the traffic, while a busy service levels off.
