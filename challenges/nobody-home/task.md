The shop runs on Kubernetes. Since this morning's deploy, customers get an error:

```
curl http://localhost:8080
```

**Goal:** that command answers `hello from shop`, every time.

`kubectl` is ready to use. The shop lives in the namespace `shop`. The nodes are simulated, so pods have
a status but no logs, and `kubectl exec` does not work.
