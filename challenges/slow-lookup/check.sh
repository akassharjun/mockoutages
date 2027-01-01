psql -qAtd shop -c "explain select * from orders where customer_id = 4242" | grep -q Index || { echo "The plan is still a sequential scan"; exit 1; }
