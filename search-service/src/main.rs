mod db;
mod grpc;
mod kafka;
mod models;

use axum::{routing::get, Json, Router};
use tracing_appender::rolling;
use tracing_subscriber::layer::SubscriberExt;
use tracing_subscriber::util::SubscriberInitExt;

async fn health() -> Json<serde_json::Value> {
    Json(serde_json::json!({"status": "up"}))
}

#[tokio::main]
async fn main() {
    let file_appender = rolling::never("/app/logs", "search-service.log");
    let (non_blocking, _guard) = tracing_appender::non_blocking(file_appender);
    tracing_subscriber::registry()
        .with(tracing_subscriber::fmt::layer().with_writer(non_blocking))
        .init();

    let _pool = db::connect().await;

    // Spawn Kafka consumer
    tokio::spawn(kafka::consume_product_updates());

    // Spawn gRPC server
    tokio::spawn(async {
        let addr = "0.0.0.0:50055".parse().unwrap();
        tracing::info!("gRPC server on {}", addr);
        tonic::transport::Server::builder()
            .add_service(grpc::service())
            .serve(addr)
            .await
            .unwrap();
    });

    let app = Router::new().route("/health", get(health));
    let listener = tokio::net::TcpListener::bind("0.0.0.0:8011").await.unwrap();
    tracing::info!("HTTP server on 0.0.0.0:8011");
    axum::serve(listener, app).await.unwrap();
}
