`/logs` is nearly full. Someone already deleted the huge log file, but the space never came back.

**Goal:** `/logs` is under 20% used, and `http://localhost:8082` answers `audit ok`.

| | |
| --- | --- |
| See it | compare `df -h /logs` with `ls -la /logs` |
| Restart the app | `/srv/audit/restart.sh` |
