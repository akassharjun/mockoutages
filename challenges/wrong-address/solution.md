`/etc/hosts` sent `payments.lab` to 10.255.255.1, where nothing answers.

```
ss -ltn                        # 127.0.0.1:9100 is listening
getent hosts payments.lab      # 10.255.255.1
nano /etc/hosts                # change that line to 127.0.0.1
```

**Why:** a request first resolves the name, then connects to the IP, then speaks HTTP. Test each step
separately. `dig` asks DNS servers only and skips `/etc/hosts`, so `getent` is the better test.

On a normal network this would be a timeout: nothing replied at all. This machine has no network, so
it fails at once instead. "Connection refused" is different again: the machine
replied, but nothing listens on that port.
