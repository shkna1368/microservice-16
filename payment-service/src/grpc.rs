use tonic::{Request, Response, Status};

pub mod pb {
    tonic::include_proto!("payment");
}

use pb::payment_service_server::{PaymentService, PaymentServiceServer};
use pb::{PaymentRequest, PaymentResponse};

#[derive(Default)]
pub struct PaymentGrpc;

#[tonic::async_trait]
impl PaymentService for PaymentGrpc {
    async fn process_payment(&self, request: Request<PaymentRequest>) -> Result<Response<PaymentResponse>, Status> {
        let req = request.into_inner();
        tracing::info!(order_id = %req.order_id, amount = %req.amount, "Processing payment");
        Ok(Response::new(PaymentResponse {
            id: uuid_simple(),
            status: "completed".to_string(),
        }))
    }
}

pub fn service() -> PaymentServiceServer<PaymentGrpc> {
    PaymentServiceServer::new(PaymentGrpc)
}

fn uuid_simple() -> String {
    format!("{:x}", std::time::SystemTime::now().duration_since(std::time::UNIX_EPOCH).unwrap().as_nanos())
}
