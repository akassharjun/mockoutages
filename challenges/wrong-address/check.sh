[ "$(curl -sm4 --noproxy '*' http://payments.lab:9100)" = "payments ok" ] || { echo "http://payments.lab:9100 still does not answer"; exit 1; }
