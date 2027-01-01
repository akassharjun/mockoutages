Every sign-up fails:

```
curl localhost:8085
```

**Goal:** it answers `signup ok`, and stays that way.

| | |
| --- | --- |
| Open the database | `psql shop` |
| Sign-up app | `/srv/signup/` |
| Reports app | `/srv/reports/`, restart it with `/srv/reports/restart.sh` |

Other teams use this database, so you cannot restart Postgres. The reports app must keep working
(`curl localhost:8086`), with up to 3 reports at the same time.
