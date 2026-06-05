import redis
import mysql.connector

def get_redis():
    return redis.Redis(host="redis", port=6379, decode_responses=True)

def get_mysql():
    return mysql.connector.connect(
        host="mysql-db",
        port=3306,
        user="cart_user",
        password="cart_pass",
        database="cartdb"
    )
