# Multi-stage build. Build context is the repository ROOT so the Go workspace
# (go.work) and the shared pkg module are available.
#
#   docker build -f services/auth/Dockerfile -t gocrm/auth .

FROM golang:1.24 AS build
WORKDIR /src

# Copy the workspace and both modules. (Kept simple and robust; for finer layer
# caching, pre-copy only the go.mod/go.sum files once they are committed.)
COPY go.work ./
COPY pkg/ pkg/
COPY services/auth/ services/auth/

# Resolve dependencies, then build a static, stripped binary (no cgo).
ENV CGO_ENABLED=0 GOOS=linux
RUN cd services/auth && go mod download
RUN cd services/auth && go build -trimpath -ldflags="-s -w" -o /out/auth ./cmd/server

FROM gcr.io/distroless/static:nonroot
WORKDIR /
COPY --from=build /out/auth /auth
# Ship migrations alongside the binary for init jobs.
COPY --from=build /src/services/auth/migrations /migrations
EXPOSE 8081 9091
USER nonroot:nonroot
ENTRYPOINT ["/auth"]
