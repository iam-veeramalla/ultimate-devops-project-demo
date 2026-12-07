FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY . .
RUN go mod download

RUN go build -o product-catalog ./

#stage2
FROM alpine AS deploy
COPY ./products ./products
COPY --from=builder /app/product-catalog ./
ENV PRODUCT_CATALOG_PORT=8080
ENTRYPOINT ["./product-catalog"]

