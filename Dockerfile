FROM golang:1.26-alpine3.24 as builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /out/sso .


FROM alpine:3.24
WORKDIR /app

RUN addgroup -S app && adduser -S -G app app

COPY --from=builder /out/sso ./sso

COPY --from=builder /src/web ./web

RUN mkdir secrets && chown app:app secrets

USER app
EXPOSE 8080
ENTRYPOINT ["./sso"]