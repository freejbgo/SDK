FROM golang:1.23.11-alpine AS build

WORKDIR /src
COPY control/go.mod control/go.sum ./
RUN go mod download
COPY control/ ./
RUN CGO_ENABLED=0 go build -o /out/control ./cmd/control

FROM alpine:3.20

RUN apk add --no-cache ca-certificates

COPY --from=build /out/control /usr/local/bin/control

ENTRYPOINT ["/usr/local/bin/control"]
CMD ["serve"]
