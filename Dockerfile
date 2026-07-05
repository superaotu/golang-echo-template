FROM golang:1.26-alpine AS modules
WORKDIR /modules
COPY go.mod go.sum ./
RUN go mod download

FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY --from=modules /go/pkg /go/pkg
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/app ./cmd/app

FROM alpine:3.22
RUN apk --no-cache add ca-certificates
COPY --from=builder /bin/app /app
EXPOSE 8080
CMD ["/app"]
