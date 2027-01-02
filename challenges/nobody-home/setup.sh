start-kubernetes
kubectl apply -f /srv/edge/shop.yaml >/dev/null
rm /srv/edge/shop.yaml
kubectl -n shop wait --for=condition=Available deployment --all --timeout=20s >/dev/null
nohup python3 /srv/edge/edge.py >/dev/null 2>&1 &
sleep 1
