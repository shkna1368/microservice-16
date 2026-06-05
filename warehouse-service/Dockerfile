FROM rust:1-slim AS builder
WORKDIR /app
RUN apt-get update && apt-get install -y pkg-config libssl-dev libcurl4-openssl-dev cmake build-essential protobuf-compiler && rm -rf /var/lib/apt/lists/*
COPY Cargo.toml build.rs ./
COPY proto ./proto
COPY src ./src
RUN cargo build --release

FROM debian:trixie-slim
RUN apt-get update && apt-get install -y ca-certificates libssl3 libcurl4 && rm -rf /var/lib/apt/lists/*
RUN mkdir -p /app/logs
WORKDIR /app
COPY --from=builder /app/target/release/warehouse-service /app/app
EXPOSE 8008
CMD ["./app"]
