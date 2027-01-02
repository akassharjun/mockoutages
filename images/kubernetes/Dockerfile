# The image for incidents with the topic kubernetes. It adds a real Kubernetes control plane to the
# base image. KWOK plays the nodes: pods get a status and an address, but no program runs in them.
FROM mockoutages-base
ARG TARGETARCH
ARG KUBERNETES=v1.38.0 ETCD=v3.7.5 KWOK=v0.8.0
COPY checksums /tmp/
RUN set -eu; cd /tmp; \
    apt-get update; apt-get install -y --no-install-recommends ca-certificates; \
    for name in kube-apiserver kube-controller-manager kube-scheduler kubectl; do \
      curl -fsSLo "$name-$TARGETARCH" "https://dl.k8s.io/release/$KUBERNETES/bin/linux/$TARGETARCH/$name" & done; \
    curl -fsSLo "kwok-$TARGETARCH" "https://github.com/kubernetes-sigs/kwok/releases/download/$KWOK/kwok-linux-$TARGETARCH" & \
    curl -fsSLo "etcd-$TARGETARCH" "https://github.com/etcd-io/etcd/releases/download/$ETCD/etcd-$ETCD-linux-$TARGETARCH.tar.gz" & \
    wait; \
    grep -- "-$TARGETARCH\$" checksums | sha256sum -c; \
    tar xzf "etcd-$TARGETARCH" --strip-components=1 --no-same-owner --wildcards '*/etcd'; mv etcd /usr/local/bin/; \
    for name in kube-apiserver kube-controller-manager kube-scheduler kubectl kwok; do \
      install -m 755 "$name-$TARGETARCH" "/usr/local/bin/$name"; done; \
    rm -rf /tmp/* /var/lib/apt/lists/*; \
    kubectl completion bash > /usr/share/bash-completion/completions/kubectl; \
    echo '. /usr/share/bash-completion/bash_completion' >> /root/.bashrc
COPY stages.yaml /usr/local/share/kwok-stages.yaml
COPY start-kubernetes /usr/local/bin/
