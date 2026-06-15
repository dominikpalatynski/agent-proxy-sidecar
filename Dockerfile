FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY *.go ./

RUN go build -o agent-proxy-sidecar .

# ---

FROM scratch

COPY --from=builder /app/agent-proxy-sidecar /agent-proxy-sidecar

ENTRYPOINT ["/agent-proxy-sidecar"]
