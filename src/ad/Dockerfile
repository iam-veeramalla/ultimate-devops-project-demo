FROM eclipse-temurin:21-jdk AS builder

WORKDIR /app
COPY . .

COPY gradlew* build.gradle settings.gradle ./
COPY ./gradle ./gradle

COPY ./pb ./proto

RUN ./gradlew installDist -PprotoSourceDir=./proto

#stge2

FROM eclipse-temurin:21-jre

WORKDIR /app

COPY --from=builder /app ./

ENV AD_PORT=8080
ENTRYPOINT ["./build/install/opentelemetry-demo-ad/bin/Ad"]