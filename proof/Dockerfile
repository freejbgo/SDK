FROM golang:1.23.12-alpine AS build

WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
RUN CGO_ENABLED=0 go build -o /out/origin ./cmd/origin && \
    CGO_ENABLED=0 go build -o /out/honeypot ./cmd/honeypot

FROM alpine:3.20

RUN apk add --no-cache ca-certificates

COPY --from=build /out/origin /out/honeypot /usr/local/bin/

CMD ["origin"]
