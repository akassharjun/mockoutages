The billing app stops right after every restart.

**Goal:** `http://localhost:8081` answers `billing ok`.

| | |
| --- | --- |
| Restart it | `/srv/billing/restart.sh` |
| Its log | `/srv/billing/billing.log` |

It must keep running as the user `app`, and its secret config must not be readable by every user on
the machine.
