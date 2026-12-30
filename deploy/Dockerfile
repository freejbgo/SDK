FROM golang:1.26.12-alpine AS build

WORKDIR /src
# go.mod replaces shield/testwait => ../testwait, so the sibling module must be present before download.
COPY testwait/ ./testwait/
COPY control/go.mod control/go.sum ./control/
WORKDIR /src/control
RUN go mod download
COPY control/ ./
RUN CGO_ENABLED=0 go build -o /out/control ./cmd/control

FROM alpine:3.20

RUN apk add --no-cache ca-certificates postgresql-client docker-cli

COPY --from=build /out/control /usr/local/bin/control
# Full shield-sdk.zip is supplied at install time (CI Release → deploy/sdk mount). No embedded stub.

ENV SDK_PACKAGE_PATH=/usr/share/shield/sdk/shield-sdk.zip

ENTRYPOINT ["/usr/local/bin/control"]
CMD ["serve"]
