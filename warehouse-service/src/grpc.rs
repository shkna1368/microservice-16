use tonic::{Request, Response, Status};

pub mod pb {
    tonic::include_proto!("warehouse");
}

use pb::warehouse_service_server::{WarehouseService, WarehouseServiceServer};
use pb::{PickRequest, PickResponse};

#[derive(Default)]
pub struct WarehouseGrpc;

#[tonic::async_trait]
impl WarehouseService for WarehouseGrpc {
    async fn pick_warehouse(&self, request: Request<PickRequest>) -> Result<Response<PickResponse>, Status> {
        let req = request.into_inner();
        tracing::info!(product_id = %req.product_id, quantity = %req.quantity, "Picking warehouse");
        Ok(Response::new(PickResponse {
            warehouse_id: "wh-001".to_string(),
            name: "Main Warehouse".to_string(),
            location: "Stockholm".to_string(),
        }))
    }
}

pub fn service() -> WarehouseServiceServer<WarehouseGrpc> {
    WarehouseServiceServer::new(WarehouseGrpc)
}
