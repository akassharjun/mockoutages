import psycopg2, time
c = psycopg2.connect("dbname=shop application_name=nightly_import")
c.cursor().execute("update accounts set balance = balance - 1 where id = 1")
time.sleep(10**8)
