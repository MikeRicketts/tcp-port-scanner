# Build stage
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/portscan ./cmd/portscan

# Runtime stage: minimal, non-root
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/portscan /usr/local/bin/portscan
EXPOSE 8080
# Bind to all interfaces inside the container; publish with -p on the host.
ENTRYPOINT ["/usr/local/bin/portscan"]
CMD ["-web", "-addr", "0.0.0.0:8080"]
