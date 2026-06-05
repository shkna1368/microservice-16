use rdkafka::producer::{FutureProducer, FutureRecord};
use rdkafka::ClientConfig;
use std::time::Duration;

pub fn create_producer() -> FutureProducer {
    ClientConfig::new()
        .set("bootstrap.servers", "kafka:9092")
        .set("message.timeout.ms", "5000")
        .create()
        .expect("Failed to create Kafka producer")
}

pub async fn produce_payment_completed(producer: &FutureProducer, payment_id: &str) {
    let payload = format!(r#"{{"payment_id":"{}","event":"payment.completed"}}"#, payment_id);
    let _ = producer
        .send(
            FutureRecord::to("payment.completed")
                .key(payment_id)
                .payload(&payload),
            Duration::from_secs(5),
        )
        .await;
}
