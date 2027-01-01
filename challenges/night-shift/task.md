cron should write the sales report every night at 03:00. It has not done so since the job was set up.
When you run the same script yourself, it works.

**Goal:** the job in root's crontab writes `/srv/sales/total.txt` at 03:00.

| | |
| --- | --- |
| The job | `crontab -l` |
| The script | `/srv/sales/nightly.sh` |
| Log of the nightly run | `/srv/sales/nightly.log` |

You do not have to wait until 3 am. **Check** runs the job the way cron would. Keep the job at 03:00.
