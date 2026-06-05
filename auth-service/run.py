import asyncio
import uvicorn
from app.grpc_server import serve as grpc_serve

async def start_rest():
    config = uvicorn.Config("app.main:app", host="0.0.0.0", port=8004, log_level="info")
    server = uvicorn.Server(config)
    await server.serve()

async def main():
    await asyncio.gather(start_rest(), grpc_serve())

if __name__ == "__main__":
    asyncio.run(main())
