import logging
import os

os.makedirs("/app/logs", exist_ok=True)

logger = logging.getLogger("cart-service")
logger.setLevel(logging.INFO)
handler = logging.FileHandler("/app/logs/cart-service.log")
handler.setFormatter(logging.Formatter("%(asctime)s - %(name)s - %(levelname)s - %(message)s"))
logger.addHandler(handler)
