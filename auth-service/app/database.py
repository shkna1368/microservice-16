import oracledb
import os

def get_connection():
    return oracledb.connect(
        user=os.getenv("ORACLE_USER", "auth_user"),
        password=os.getenv("ORACLE_PASSWORD", "auth_pass"),
        dsn=os.getenv("ORACLE_DSN", "oracle-db:1521/FREEPDB1")
    )
