FROM golang:1.26.10-alpine AS build

WORKDIR /src
# go.mod replaces shield/testwait => ../testwait, so the sibling module must be present before download.
COPY testwait/ ./testwait/
COPY control/go.mod control/go.sum ./control/
WORKDIR /src/control
RUN go mod download
COPY control/ ./
RUN CGO_ENABLED=0 go build -o /out/control ./cmd/control

FROM alpine:3.20

RUN apk add --no-cache ca-certificates

COPY --from=build /out/control /usr/local/bin/control

ENTRYPOINT ["/usr/local/bin/control"]
CMD ["serve"]
