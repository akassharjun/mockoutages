psql -qAtd shop -c "select pg_terminate_backend(pid) from pg_stat_activity where application_name = 'nightly_import'"
