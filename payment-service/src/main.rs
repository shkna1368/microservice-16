mod db;
mod grpc;
mod kafka;
mod models;

use actix_web::{web, App, HttpServer, HttpResponse};
use tracing_appender::rolling;
use tracing_subscriber::layer::SubscriberExt;
use tracing_subscriber::util::SubscriberInitExt;

#[actix_web::get("/health")]
async fn health() -> HttpResponse {
    HttpResponse::Ok().json(serde_json::json!({"status": "up"}))
}

#[tokio::main]
async fn main() -> std::io::Result<()> {
    let file_appender = rolling::never("/app/logs", "payment-service.log");
    let (non_blocking, _guard) = tracing_appender::non_blocking(file_appender);
    tracing_subscriber::registry()
        .with(tracing_subscriber::fmt::layer().with_writer(non_blocking))
        .init();

    let _pool = db::connect().await;
    let _producer = kafka::create_producer();

    // Spawn gRPC server
    tokio::spawn(async {
        let addr = "0.0.0.0:50054".parse().unwrap();
        tracing::info!("gRPC server on {}", addr);
        tonic::transport::Server::builder()
            .add_service(grpc::service())
            .serve(addr)
            .await
            .unwrap();
    });

    tracing::info!("HTTP server on 0.0.0.0:8006");
    HttpServer::new(|| App::new().service(health))
        .bind("0.0.0.0:8006")?
        .run()
        .await
}
