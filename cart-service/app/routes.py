import json
import requests
from flask import Blueprint, request, jsonify
from app.database import get_redis, get_mysql
from app.logger import logger

cart_bp = Blueprint("cart", __name__)

PRODUCT_SERVICE_URL = "http://product-service:8002"
COUPON_SERVICE_URL = "http://coupon-service:8006"

@cart_bp.route("/cart/<int:user_id>", methods=["GET"])
def get_cart(user_id):
    r = get_redis()
    cart_data = r.get(f"cart:{user_id}")
    if not cart_data:
        return jsonify({"user_id": user_id, "items": []})
    return jsonify({"user_id": user_id, "items": json.loads(cart_data)})

@cart_bp.route("/cart/<int:user_id>", methods=["POST"])
def add_to_cart(user_id):
    data = request.get_json()
    product_id = data.get("product_id")
    quantity = data.get("quantity", 1)

    try:
        requests.get(f"{PRODUCT_SERVICE_URL}/products/{product_id}", timeout=5)
    except requests.RequestException as e:
        logger.warning(f"Product service call failed: {e}")

    r = get_redis()
    cart_data = r.get(f"cart:{user_id}")
    items = json.loads(cart_data) if cart_data else []
    items.append({"product_id": product_id, "quantity": quantity})
    r.set(f"cart:{user_id}", json.dumps(items))
    logger.info(f"Added product {product_id} to cart for user {user_id}")
    return jsonify({"message": "Item added", "items": items}), 201

@cart_bp.route("/cart/<int:user_id>", methods=["DELETE"])
def clear_cart(user_id):
    r = get_redis()
    r.delete(f"cart:{user_id}")
    logger.info(f"Cart cleared for user {user_id}")
    return jsonify({"message": "Cart cleared"})
