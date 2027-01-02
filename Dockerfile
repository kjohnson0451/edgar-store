# Stage 1: Build
FROM golang:1.27 AS builder
WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app .

# Stage 2: Runtime (non-root, includes CA certs)
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /app /app
USER 65532:65532
EXPOSE 8000
ENTRYPOINT ["/app"]
