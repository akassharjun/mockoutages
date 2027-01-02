post() { curl -sm5 -X POST "localhost:8084/check/$1"; }
[ "$(post lamp)" = "added lamp" ] || { echo "Baskets still cannot be saved"; exit 1; }
redis-cli del basket:check >/dev/null
kept=$(for i in {1..200}; do echo "lindex basket:customer-$i 0"; done | redis-cli | grep -c '^book-')
[ "$kept $(redis-cli lindex basket:mia 0)" = "200 chair" ] || { echo "Some customers lost their basket. Reset the incident and try again"; exit 1; }
case "$(redis-cli config get maxmemory-policy | tail -1)" in
  allkeys-*) echo "With this policy, Redis may throw away a basket when it needs room"; exit 1 ;;
esac
curl -sm5 localhost:8085/90001 | grep -q "Product 90001" || { echo "The product pages do not answer"; exit 1; }
ttl=$(redis-cli ttl page:90001)
redis-cli del page:90001 >/dev/null
[ "$ttl" != -1 ] || { echo "It works for now, but new pages still never leave Redis, so it will fill up again"; exit 1; }
