# The ingress takes turns, so ask more often than there are pods: a selector that also matches
# another app must not pass.
answers() {
  for _ in {1..10}; do
    [ "$(curl -sm5 http://localhost:8080)" = "hello from shop" ] && break
    sleep 0.5 # a fix takes a moment to reach the endpoints
  done
  for _ in {1..5}; do
    got=$(curl -sm5 http://localhost:8080)
    [ "$got" = "hello from shop" ] || return 1
  done
}
answers || { echo "http://localhost:8080 answers: ${got:-nothing}"; exit 1; }
# Labels put on the running pods by hand are gone after the next deploy.
kubectl -n shop delete pods --all --timeout=10s >/dev/null 2>&1
kubectl -n shop wait --for=condition=Available deployment --all --timeout=15s >/dev/null 2>&1
answers || { echo "It works until the pods are replaced, as the next deploy will do"; exit 1; }
