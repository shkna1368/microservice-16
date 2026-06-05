use sqlx::mysql::MySqlPoolOptions;
use sqlx::MySqlPool;

pub async fn connect() -> MySqlPool {
    MySqlPoolOptions::new()
        .max_connections(5)
        .connect("mysql://root:root@mysql-db:3306/search")
        .await
        .expect("Failed to connect to MySQL")
}
