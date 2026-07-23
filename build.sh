#!/usr/bin/env bash
# build.sh — Build and push the phone book container image (P6b).
#
# Two-phase approach:
#   1. BuildKit pod (in-cluster) builds the image and exports as docker tar.
#   2. crane (on workspace) pushes the tar to Harbor via kubectl port-forward.
#
# This split is needed because BuildKit's token fetch ignores insecure registry
# config for Harbor's HTTP-only token service, but crane handles it correctly.
#
# Usage: ./build.sh <kubeconfig-path>
#
# Design decisions:
#   - D13: K8s deploy via user-provided kubeconfig.
#   - D9:  fail-fast on any error (set -euo pipefail).
#   - D10: kept under 500 lines.
set -euo pipefail

# --- Arguments ---
KUBECONFIG_PATH="${1:-}"
if [ -z "${KUBECONFIG_PATH}" ]; then
    echo "Usage: $0 <kubeconfig-path>" >&2
    exit 1
fi

# --- Config ---
IMAGE_NAME="library/phone-book"
IMAGE_TAG="latest"
INT_REG="harbor-core.hyperplane-harbor.svc.cluster.local"
FULL_IMAGE="${INT_REG}/${IMAGE_NAME}:${IMAGE_TAG}"
BUILD_NS="hyperplane-core"
BUILDKIT_POD="buildkit-pb-$(date +%s)"
LOCAL_PORT="18080"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
CONTEXT_DIR="${SCRIPT_DIR}/go"

# Kubectl wrapper with explicit kubeconfig + context.
KC="kubectl --kubeconfig ${KUBECONFIG_PATH} --context kubernetes-admin@kubernetes"

echo "=== Building ${FULL_IMAGE} ==="

# --- Step 1: Create build context tarball ---
CTX="/tmp/build-ctx-pb-$(date +%s)"
mkdir -p "${CTX}"
cp -r "${CONTEXT_DIR}/"* "${CTX}/"
tar -czf "${CTX}.tar.gz" -C "${CTX}" .
echo "Context tarball: ${CTX}.tar.gz ($(du -h "${CTX}.tar.gz" | cut -f1))"

# --- Step 2: Deploy BuildKit pod ---
echo "=== Deploying BuildKit pod: ${BUILDKIT_POD} ==="
${KC} apply -f - <<EOF
apiVersion: v1
kind: Pod
metadata:
  name: ${BUILDKIT_POD}
  namespace: ${BUILD_NS}
spec:
  restartPolicy: Never
  nodeSelector:
    hyperplane.dev/nodeType: hyperplane-system-pool
  containers:
  - name: buildkit
    image: moby/buildkit:v0.28.0
    command: ["/bin/sh", "-c", "sleep 7200"]
    securityContext:
      privileged: true
    resources:
      requests: { cpu: "2", memory: "8Gi" }
      limits: { cpu: "4", memory: "12Gi" }
    volumeMounts:
    - name: workspace
      mountPath: /workspace
  volumes:
  - name: workspace
    emptyDir: {}
EOF

trap '${KC} delete pod ${BUILDKIT_POD} -n ${BUILD_NS} --ignore-not-found 2>/dev/null; rm -rf ${CTX} ${CTX}.tar.gz /tmp/phone-book-image.tar' EXIT

${KC} wait -n ${BUILD_NS} --for=condition=Ready "pod/${BUILDKIT_POD}" --timeout=180s
echo "BuildKit pod ready."

# --- Step 3: Upload context and build ---
${KC} cp "${CTX}.tar.gz" "${BUILD_NS}/${BUILDKIT_POD}:/workspace/context.tar.gz"
${KC} exec -n ${BUILD_NS} "${BUILDKIT_POD}" -- tar -xzf /workspace/context.tar.gz -C /workspace
echo "Context uploaded."

echo "=== Building image (export as docker tar) ==="
${KC} exec -n ${BUILD_NS} "${BUILDKIT_POD}" -- sh -c '
    buildkitd --addr unix:///run/buildkit/buildkitd.sock >/dev/null 2>&1 &
    sleep 3
    buildctl --addr unix:///run/buildkit/buildkitd.sock build \
        --frontend dockerfile.v0 \
        --local context=/workspace \
        --local dockerfile=/workspace \
        --output type=docker,name="'"${FULL_IMAGE}"'",dest=/workspace/image.tar
'
echo "Build complete."

# --- Step 4: Download image tar ---
${KC} cp "${BUILD_NS}/${BUILDKIT_POD}:/workspace/image.tar" /tmp/phone-book-image.tar
echo "Image tar downloaded: $(du -h /tmp/phone-book-image.tar | cut -f1)"

# --- Step 5: Push via crane + port-forward ---
echo "=== Pushing to Harbor via crane ==="
HP=$(${KC} get secret harbor-admin-user -n hyperplane-harbor -o jsonpath='{.data.HARBOR_ADMIN_PASSWORD}' | base64 -d)

# Start port-forward to Harbor
${KC} port-forward -n hyperplane-harbor svc/harbor-core ${LOCAL_PORT}:80 > /tmp/pf-harbor.log 2>&1 &
PF_PID=$!
sleep 3

# Login and push
echo "${HP}" | crane auth login 127.0.0.1:${LOCAL_PORT} -u admin --password-stdin --insecure
crane push /tmp/phone-book-image.tar 127.0.0.1:${LOCAL_PORT}/${IMAGE_NAME}:${IMAGE_TAG} --insecure

# Verify
echo "=== Verify: tags ==="
crane ls 127.0.0.1:${LOCAL_PORT}/${IMAGE_NAME} --insecure

# Cleanup port-forward
kill ${PF_PID} 2>/dev/null; wait ${PF_PID} 2>/dev/null
echo "=== Image pushed: ${FULL_IMAGE} ==="
# --- Step 6: Import image into containerd on the node ---
# The cluster's containerd can't resolve Harbor's DNS name or use HTTP,
# so we import the image directly into containerd's image store.
echo "=== Importing image into containerd ==="
IMPORTER_POD="img-import-$(date +%s)"
${KC} apply -f - <<EOF
apiVersion: v1
kind: Pod
metadata:
  name: ${IMPORTER_POD}
  namespace: ${BUILD_NS}
spec:
  restartPolicy: Never
  hostPID: true
  nodeSelector:
    hyperplane.dev/nodeType: hyperplane-system-pool
  containers:
  - name: tools
    image: alpine:3.21
    command: ["sleep", "3600"]
    securityContext:
      privileged: true
    volumeMounts:
    - name: host
      mountPath: /host
  volumes:
  - name: host
    hostPath:
      path: /
      type: Directory
EOF

${KC} wait -n ${BUILD_NS} --for=condition=Ready "pod/${IMPORTER_POD}" --timeout=120s
${KC} exec -n ${BUILD_NS} "${IMPORTER_POD}" -- apk add --no-cache util-linux >/dev/null 2>&1
${KC} cp /tmp/phone-book-image.tar "${BUILD_NS}/${IMPORTER_POD}:/tmp/image.tar"
${KC} exec -n ${BUILD_NS} "${IMPORTER_POD}" -- cp /tmp/image.tar /host/tmp/image.tar
${KC} exec -n ${BUILD_NS} "${IMPORTER_POD}" -- nsenter -t 1 -m -u -i -n -p -- ctr -n k8s.io images import /tmp/image.tar --all-platforms
${KC} delete pod -n ${BUILD_NS} "${IMPORTER_POD}" --force --grace-period=0 2>/dev/null
echo "Image imported into containerd."

# --- Step 6: Import image into containerd on the node ---
# The cluster's containerd can't resolve Harbor's DNS name or use HTTP,
# so we import the image directly into containerd's image store.
echo "=== Importing image into containerd ==="
IMPORTER_POD="img-import-$(date +%s)"
${KC} apply -f - <<EOF
apiVersion: v1
kind: Pod
metadata:
  name: ${IMPORTER_POD}
  namespace: ${BUILD_NS}
spec:
  restartPolicy: Never
  hostPID: true
  nodeSelector:
    hyperplane.dev/nodeType: hyperplane-system-pool
  containers:
  - name: tools
    image: alpine:3.21
    command: ["sleep", "3600"]
    securityContext:
      privileged: true
    volumeMounts:
    - name: host
      mountPath: /host
  volumes:
  - name: host
    hostPath:
      path: /
      type: Directory
EOF

${KC} wait -n ${BUILD_NS} --for=condition=Ready "pod/${IMPORTER_POD}" --timeout=120s
${KC} exec -n ${BUILD_NS} "${IMPORTER_POD}" -- apk add --no-cache util-linux >/dev/null 2>&1
${KC} cp /tmp/phone-book-image.tar "${BUILD_NS}/${IMPORTER_POD}:/tmp/image.tar"
${KC} exec -n ${BUILD_NS} "${IMPORTER_POD}" -- cp /tmp/image.tar /host/tmp/image.tar
${KC} exec -n ${BUILD_NS} "${IMPORTER_POD}" -- nsenter -t 1 -m -u -i -n -p -- ctr -n k8s.io images import /tmp/image.tar --all-platforms
${KC} delete pod -n ${BUILD_NS} "${IMPORTER_POD}" --force --grace-period=0 2>/dev/null
echo "Image imported into containerd."
echo "Done."
