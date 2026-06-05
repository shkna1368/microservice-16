mod db;
mod grpc;
mod kafka;
mod models;

use rocket::serde::json::Json;
use rocket::{get, routes};
use tracing_appender::rolling;
use tracing_subscriber::layer::SubscriberExt;
use tracing_subscriber::util::SubscriberInitExt;

#[get("/health")]
fn health() -> Json<serde_json::Value> {
    Json(serde_json::json!({"status": "up"}))
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let file_appender = rolling::never("/app/logs", "warehouse-service.log");
    let (non_blocking, _guard) = tracing_appender::non_blocking(file_appender);
    tracing_subscriber::registry()
        .with(tracing_subscriber::fmt::layer().with_writer(non_blocking))
        .init();

    let _pool = db::connect().await;

    tokio::spawn(kafka::consume_stock_reserved());

    tokio::spawn(async {
        let addr = "0.0.0.0:50056".parse().unwrap();
        tracing::info!("gRPC server on {}", addr);
        tonic::transport::Server::builder()
            .add_service(grpc::service())
            .serve(addr)
            .await
            .unwrap();
    });

    tracing::info!("HTTP server on 0.0.0.0:8008");
    let figment = rocket::Config::figment()
        .merge(("port", 8008))
        .merge(("address", "0.0.0.0"));

    rocket::custom(figment)
        .mount("/", routes![health])
        .launch()
        .await?;

    Ok(())
}
