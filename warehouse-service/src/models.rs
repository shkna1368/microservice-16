use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize, sqlx::FromRow)]
pub struct Warehouse {
    pub id: String,
    pub name: String,
    pub location: String,
    pub capacity: i32,
}
