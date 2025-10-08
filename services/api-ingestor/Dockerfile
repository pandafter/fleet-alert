# Build
FROM golang:1.22-alpine AS builder
WORKDIR /src
RUN apk add --no-cache ca-certificates tzdata
COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/api ./cmd/server


FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata curl
ENV PORT=8080
EXPOSE 8080
WORKDIR /
COPY --from=builder /out/api /api
USER nobody
ENTRYPOINT ["/api"]
