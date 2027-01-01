[ "$(curl -sLm5 --cacert /srv/edge/edge.crt https://localhost:8444)" = "site ok" ] || { echo 'https://localhost:8444 does not answer "site ok"'; exit 1; }
case "$(curl -sm3 -o /dev/null -w '%{http_code} %{redirect_url}' http://localhost:8089/cart)" in
  30[1278]" https://localhost:8444/"*) ;;
  *) echo "HTTPS works, but http://localhost:8089 no longer redirects customers to https://localhost:8444"; exit 1 ;;
esac
