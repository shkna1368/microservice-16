use rdkafka::consumer::{Consumer, StreamConsumer};
use rdkafka::message::Message;
use rdkafka::ClientConfig;
use tokio_stream::StreamExt;

pub async fn consume_product_updates() {
    let consumer: StreamConsumer = ClientConfig::new()
        .set("bootstrap.servers", "kafka:9092")
        .set("group.id", "search-service")
        .set("auto.offset.reset", "earliest")
        .create()
        .expect("Failed to create Kafka consumer");

    consumer.subscribe(&["product.updated"]).expect("Failed to subscribe");

    let mut stream = consumer.stream();
    while let Some(Ok(msg)) = stream.next().await {
        if let Some(payload) = msg.payload_view::<str>().and_then(|r| r.ok()) {
            tracing::info!(payload = %payload, "Indexing product update");
        }
    }
}
