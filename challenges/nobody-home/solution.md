The Service selected pods with the label `app=shop`. The deploy had renamed that label, so the Service
matched no pods.

```
kubectl -n shop get pods --show-labels       # app.kubernetes.io/name=shop
kubectl -n shop get endpointslices           # the shop has no endpoints
kubectl -n shop describe service shop        # Selector: app=shop
kubectl -n shop set selector service shop app.kubernetes.io/name=shop
```

**Why:** a Service does not know about Deployments. It keeps a list of the ready pods whose labels match
its selector, and an empty list is not an error to Kubernetes. So every object looks healthy while no
traffic arrives. When a Service does not answer, check its endpoints first: none means a wrong selector
or pods that are not ready.
