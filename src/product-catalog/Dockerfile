FROM golang:1.26.12-alpine3.24 AS builder

WORKDIR /usr/src/app
ENV GOTOOLCHAIN=local

COPY go.mod go.sum ./

RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -mod=readonly -trimpath \
    -o /out/product-catalog .

FROM alpine:3.24.4 AS release

WORKDIR /usr/src/app

RUN apk upgrade --no-cache && \
    addgroup -g 10001 app && \
    adduser -D -H -u 10001 -G app app

COPY --from=builder /out/product-catalog ./
COPY products/ ./products/

USER 10001:10001

ENV PRODUCT_CATALOG_PORT=8088
EXPOSE 8088

ENTRYPOINT ["./product-catalog"]