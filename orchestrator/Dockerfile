# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /orchestrator ./cmd/main.go

# Runtime stage — minimal image, no shell tools, no unnecessary attack surface
FROM gcr.io/distroless/static-debian12

COPY --from=builder /orchestrator /orchestrator

EXPOSE 8080
ENTRYPOINT ["/orchestrator"]
