from fastapi import FastAPI, HTTPException, Header
from jose import jwt, JWTError
from passlib.hash import pbkdf2_sha256
from app.models import TokenRequest, TokenResponse
from app.logger import logger
from app.database import get_connection

app = FastAPI(title="Auth Service")
SECRET_KEY = "secret-key-change-in-production"
ALGORITHM = "HS256"

@app.post("/auth/token", response_model=TokenResponse)
def generate_token(request: TokenRequest):
    logger.info(f"Token request for user: {request.username}")
    token = jwt.encode({"sub": request.username}, SECRET_KEY, algorithm=ALGORITHM)
    return TokenResponse(access_token=token)

@app.get("/auth/validate")
def validate_token(authorization: str = Header()):
    try:
        token = authorization.replace("Bearer ", "")
        payload = jwt.decode(token, SECRET_KEY, algorithms=[ALGORITHM])
        logger.info(f"Token validated for: {payload['sub']}")
        return {"valid": True, "username": payload["sub"]}
    except JWTError:
        raise HTTPException(status_code=401, detail="Invalid token")
