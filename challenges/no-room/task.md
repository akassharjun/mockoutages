Every login fails:

```
curl localhost:8087/login
```

The app saves one small file per login in `/logs/sessions`. It says that there is no space left, but
`df -h /logs` shows plenty.

**Goal:** logins work again, with room for at least 1,000 more.

Customers with a session from the last 24 hours are still logged in. Do not log them out. Older
sessions have expired.
