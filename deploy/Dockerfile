FROM golang:1.26.12-alpine AS build

WORKDIR /src
# go.mod replaces shield/testwait => ../testwait, so the sibling module must be present before download.
COPY testwait/ ./testwait/
COPY control/go.mod control/go.sum ./control/
WORKDIR /src/control
RUN go mod download
COPY control/ ./
RUN CGO_ENABLED=0 go build -o /out/control ./cmd/control

FROM golang:1.26.12-alpine AS sdkpack

ARG SHIELD_SDK_SESSION_URL=
ENV SHIELD_SDK_SESSION_URL=${SHIELD_SDK_SESSION_URL}

WORKDIR /src
RUN apk add --no-cache zip build-base mingw-w64-gcc
COPY testwait/ ./testwait/
COPY sdk-core/go.mod sdk-core/go.sum ./sdk-core/
WORKDIR /src/sdk-core
RUN go mod download
WORKDIR /src
COPY sdk-core/ ./sdk-core/
COPY sdk-release/ ./sdk-release/
COPY scripts/build-sdk-release-binaries.sh scripts/stage-sdk-engine-bindings.sh scripts/pack-sdk.sh ./scripts/
COPY docs/sdk-integration-guide.md docs/platform-integration.md docs/mobile-unity-uniapp.md ./docs/
COPY docs/sdk-core-v2-clink.md ./docs/sdk-core-v2-clink.md
COPY demo/flutter/shield_clink ./demo/flutter/shield_clink
COPY demo/unity ./demo/unity
COPY demo/harmonyos ./demo/harmonyos
COPY demo/cocos ./demo/cocos
RUN chmod +x ./scripts/build-sdk-release-binaries.sh ./scripts/stage-sdk-engine-bindings.sh ./scripts/pack-sdk.sh \
  && ./scripts/pack-sdk.sh

FROM alpine:3.20

RUN apk add --no-cache ca-certificates

COPY --from=build /out/control /usr/local/bin/control
# Builtin copy: compose may bind-mount deploy/sdk over /usr/share/shield/sdk; entrypoint seeds empty mounts from here.
COPY --from=sdkpack /src/deploy/sdk/ /usr/share/shield/sdk-builtin/

ENV SDK_PACKAGE_PATH=/usr/share/shield/sdk/shield-sdk.zip

ENTRYPOINT ["/usr/local/bin/control"]
CMD ["serve"]
