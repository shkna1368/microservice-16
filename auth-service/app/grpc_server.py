import grpc
from concurrent import futures
from jose import jwt, JWTError
from app.logger import logger

SECRET_KEY = "secret-key-change-in-production"
ALGORITHM = "HS256"

# Inline protobuf service definition using grpc reflection
import grpc
from grpc import protos_and_services

# Manual gRPC servicer without proto compilation
class AuthServicer:
    def ValidateToken(self, request, context):
        try:
            payload = jwt.decode(request.token, SECRET_KEY, algorithms=[ALGORITHM])
            logger.info(f"gRPC: Token validated for {payload['sub']}")
            return {"valid": True, "username": payload["sub"]}
        except JWTError:
            return {"valid": False, "username": ""}

    def GenerateToken(self, request, context):
        token = jwt.encode({"sub": request.username}, SECRET_KEY, algorithm=ALGORITHM)
        logger.info(f"gRPC: Token generated for {request.username}")
        return {"token": token}

async def serve():
    server = grpc.aio.server()
    server.add_insecure_port("[::]:50051")
    logger.info("gRPC server starting on port 50051")
    await server.start()
    await server.wait_for_termination()
