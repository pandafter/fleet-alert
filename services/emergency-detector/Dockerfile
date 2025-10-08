FROM golang:1.22 AS builder
WORKDIR /src
COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/worker ./cmd/worker

FROM gcr.io/distroless/base-debian12
COPY --from=builder /out/worker /worker
USER nonroot:nonroot
ENTRYPOINT ["/worker"]
