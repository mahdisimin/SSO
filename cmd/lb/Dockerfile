csFROM golang:1.26-alpine3.24 AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/sso-lb ./cmd/lb

FROM alpine:3.24
WORKDIR /app
RUN addgroup -S app && adduser -S -G app app
COPY --from=builder /out/sso-lb ./sso-lb
USER app
EXPOSE 8080
ENTRYPOINT ["./sso-lb"]