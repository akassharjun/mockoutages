[ "$(curl -sm3 --cacert /srv/checkout/ca.crt https://localhost:8443)" = "checkout ok" ] && exit 0
echo "curl still fails: $(curl -sSm3 --cacert /srv/checkout/ca.crt https://localhost:8443 2>&1 | head -1)"
exit 1
