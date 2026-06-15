# agent-proxy-sidecar

A tiny HTTP reverse-proxy meant to run as a **sidecar** next to an agent
container (for example inside a Kubernetes [agent-sandbox](https://github.com/kubernetes-sigs/agent-sandbox)).

The agent talks to `localhost:<port>` in plain text, and the sidecar forwards
the request to a real upstream URL while injecting headers (API keys, auth
tokens, etc.). This way **secrets never have to live in the agent container** —
they stay in the sidecar, and the agent just points at a local port.

## Why use it in an agent-sandbox

Agents (like Claude Code) often need credentials to reach an API. Putting those
credentials directly in the agent container is risky: the agent runs untrusted
code and could read or leak them.

With this sidecar:

- The **agent container** gets no secrets. It only knows a local URL.
- The **sidecar container** holds the credentials and injects them as headers
  on every outgoing request.
- Both containers share the same network namespace in the Pod, so the agent can
  reach the sidecar over `localhost`.

## Environment variable convention

The proxy is configured entirely through environment variables. Every variable
starts with the prefix `HTTP_SIDECAR_` followed by a **name** that groups the
settings for one endpoint.

| Variable | Required | Purpose |
| --- | --- | --- |
| `HTTP_SIDECAR_<NAME>_PORT` | yes | Local port the proxy listens on |
| `HTTP_SIDECAR_<NAME>_URL` | yes | Upstream URL requests are forwarded to |
| `HTTP_SIDECAR_<NAME>_HEADER_<HEADER>_VALUE` | no | A header to inject on every request |

Rules:

- `<NAME>` is any label you choose (e.g. `ANTHROPIC`). All variables sharing the
  same `<NAME>` configure the same endpoint.
- An endpoint is only started if it has **both** a `_PORT` and a `_URL`;
  incomplete ones are skipped with a log message.
- For headers, the `<HEADER>` part is turned into the actual header name by
  lowercasing it and replacing `_` with `-`. So
  `HTTP_SIDECAR_ANTHROPIC_HEADER_X_API_KEY_VALUE` becomes the header
  `x-api-key`.
- You can define multiple endpoints (different `<NAME>`s) and multiple headers
  per endpoint.

### Example

```sh
HTTP_SIDECAR_ANTHROPIC_PORT=8080
HTTP_SIDECAR_ANTHROPIC_URL=https://api.anthropic.com
HTTP_SIDECAR_ANTHROPIC_HEADER_X_API_KEY_VALUE=sk-ant-...
HTTP_SIDECAR_ANTHROPIC_HEADER_ANTHROPIC_VERSION_VALUE=2023-06-01
```

This starts a proxy on port `8080` that forwards to `https://api.anthropic.com`
and adds the `x-api-key` and `anthropic-version` headers to every request.

## Build

```sh
go build -o agent-proxy-sidecar .
# or
docker build -t agent-proxy-sidecar .
```

## Examples

See [`examples/`](examples/) for an agent-sandbox `Sandbox` manifest that runs
a `claude-code` container alongside this proxy sidecar.
