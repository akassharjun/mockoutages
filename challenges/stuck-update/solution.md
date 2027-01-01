Another session updated the row and never finished its transaction.

```sql
select pid, application_name, state, pg_blocking_pids(pid), query from pg_stat_activity;
select pg_terminate_backend(<blocking pid>);
```

**Why:** an update locks the row until its transaction commits or rolls back. The blocker was "idle in
transaction": it did its work, then left the transaction open. Terminating it rolls its change back.
Prevent it by keeping transactions short, not calling other services inside one, and setting
`idle_in_transaction_session_timeout`. Plain reads were never blocked. The term for that is *MVCC*.
