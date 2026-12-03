FROM golang:1.22-alpine AS builder
WORKDIR /usr/src/app
COPY . .
RUN go mod download
RUN go build -o product-catalog ./

FROM golang:1.22-alpine AS runner
WORKDIR /usr/src/app
COPY ./products ./products
COPY --from=builder  /usr/src/app/product-catalog ./

ENV PRODUCT_CATALOG_PORT 8088
ENTRYPOINT ["./product-catalog"]