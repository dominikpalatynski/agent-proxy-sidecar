# Example: claude-code + proxy sidecar

This example uses the [kubernetes-sigs/agent-sandbox](https://github.com/kubernetes-sigs/agent-sandbox)
`Sandbox` resource (`agents.x-k8s.io/v1beta1`) to run two containers in one
sandbox Pod:

1. **claude-code** — the agent. It has **no API key**. It only knows to send
   requests to `http://localhost:8080` via `ANTHROPIC_BASE_URL`.
2. **agent-proxy-sidecar** — this repo. It holds the Anthropic API key, listens
   on `localhost:8080`, and forwards requests to `https://api.anthropic.com`
   while injecting the `x-api-key` and `anthropic-version` headers.

Because both containers share the sandbox Pod's network, the agent reaches the
sidecar over `localhost`, and the secret stays out of the agent container.

## Prerequisites

The agent-sandbox controller and its CRDs must be installed in your cluster.
See the [agent-sandbox quickstart](https://github.com/kubernetes-sigs/agent-sandbox/tree/main/examples/quickstart).

## Run it

1. Create the secret with your real API key:

   ```sh
   kubectl create secret generic anthropic-api-key \
     --from-literal=api-key=sk-ant-...
   ```

2. Apply the manifest:

   ```sh
   kubectl apply -f sandbox.yaml
   ```

See [`sandbox.yaml`](sandbox.yaml) for the full setup.
