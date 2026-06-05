use tonic::{Request, Response, Status};

pub mod pb {
    tonic::include_proto!("search");
}

use pb::search_service_server::{SearchService, SearchServiceServer};
use pb::{SearchRequest, SearchResponse, ProductResult};

#[derive(Default)]
pub struct SearchGrpc;

#[tonic::async_trait]
impl SearchService for SearchGrpc {
    async fn search_products(&self, request: Request<SearchRequest>) -> Result<Response<SearchResponse>, Status> {
        let req = request.into_inner();
        tracing::info!(query = %req.query, "Searching products");
        Ok(Response::new(SearchResponse {
            results: vec![ProductResult {
                id: "1".to_string(),
                name: "Sample Product".to_string(),
                score: 0.95,
            }],
        }))
    }
}

pub fn service() -> SearchServiceServer<SearchGrpc> {
    SearchServiceServer::new(SearchGrpc)
}
