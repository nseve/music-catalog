FROM golang:1.26.0-bookworm AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/music-catalog ./cmd/app

FROM alpine:3.25
WORKDIR /app
COPY --from=builder /out/music-catalog /app/music-catalog
ENTRYPOINT [ "/app/music-catalog" ]