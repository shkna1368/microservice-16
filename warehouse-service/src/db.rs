use sqlx::postgres::PgPoolOptions;
use sqlx::PgPool;

pub async fn connect() -> PgPool {
    PgPoolOptions::new()
        .max_connections(5)
        .connect("postgres://postgres:postgres@postgres-db:5432/warehouse")
        .await
        .expect("Failed to connect to PostgreSQL")
}
