# Stage 1: Development
FROM golang:1.25-alpine AS development
RUN apk add --no-cache git make curl
WORKDIR /workspace/app
COPY app/go.mod app/go.sum* ./
RUN go mod download
COPY app/ .
CMD ["go", "run", "./cmd/cli/..."]

# Stage 2: Builder
FROM golang:1.25-alpine AS builder
WORKDIR /build/app
COPY app/go.mod app/go.sum* ./
RUN go mod download
COPY app/ .
RUN mkdir -p /build/rootfs/tmp && chmod 1777 /build/rootfs/tmp
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /build/bin/emv-processor ./cmd/cli
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /build/bin/gateway ./cmd/gateway

# Stage 3: CLI (scratch)
FROM scratch AS cli
COPY --from=builder /build/bin/emv-processor /emv-processor
COPY --from=builder /build/rootfs/tmp /tmp
USER 65534:65534
ENTRYPOINT ["/emv-processor"]

# Stage 4: Gateway (scratch)
FROM scratch AS gateway
COPY --from=builder /build/bin/gateway /gateway
COPY --from=builder /build/rootfs/tmp /tmp
USER 65534:65534
EXPOSE 8583
ENTRYPOINT ["/gateway"]
