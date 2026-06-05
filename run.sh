#!/usr/bin/env bash
set -e

mkdir -p logs

echo "🚀 Starting infrastructure..."
docker-compose up -d postgres-db oracle-db mysql-db redis kafka

echo "⏳ Waiting for databases to be healthy..."
until docker-compose exec -T postgres-db pg_isready -U postgres > /dev/null 2>&1; do sleep 2; done
until docker-compose exec -T mysql-db mysqladmin ping -uroot -proot --silent > /dev/null 2>&1; do sleep 2; done
echo "✅ Databases ready"

echo "📦 Creating databases and users..."
docker-compose exec -T postgres-db psql -U postgres -c "CREATE DATABASE IF NOT EXISTS payments;" 2>/dev/null || true
docker-compose exec -T postgres-db psql -U postgres -c "CREATE DATABASE payments;" 2>/dev/null || true
docker-compose exec -T postgres-db psql -U postgres -c "CREATE DATABASE warehouse;" 2>/dev/null || true

docker-compose exec -T mysql-db mysql -uroot -proot -e "
CREATE DATABASE IF NOT EXISTS reviewdb;
CREATE DATABASE IF NOT EXISTS search;
CREATE DATABASE IF NOT EXISTS shipping;
CREATE DATABASE IF NOT EXISTS notifications;
CREATE DATABASE IF NOT EXISTS analytics;
CREATE DATABASE IF NOT EXISTS cart;
CREATE USER IF NOT EXISTS 'review_user'@'%' IDENTIFIED BY 'review_pass';
GRANT ALL ON reviewdb.* TO 'review_user'@'%';
FLUSH PRIVILEGES;" 2>/dev/null

docker-compose exec -T mysql-db mysql -uroot -proot analytics -e "CREATE TABLE IF NOT EXISTS events (id INT AUTO_INCREMENT PRIMARY KEY, event_type VARCHAR(100), payload JSON, created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP);" 2>/dev/null

# Wait for Oracle (takes longer)
echo "⏳ Waiting for Oracle..."
until docker-compose exec -T oracle-db bash -c "echo 'SELECT 1 FROM DUAL;' | sqlplus -s system/oracle@//localhost:1521/FREEPDB1" 2>/dev/null | grep -q "1"; do sleep 5; done
docker-compose exec -T oracle-db bash -c "echo \"
CREATE USER coupon_user IDENTIFIED BY coupon_pass;
GRANT CONNECT, RESOURCE, UNLIMITED TABLESPACE TO coupon_user;
CREATE TABLE coupon_user.coupons (id NUMBER GENERATED ALWAYS AS IDENTITY PRIMARY KEY, code VARCHAR2(50), discount_percent NUMBER(5,2), is_active NUMBER(1) DEFAULT 1, expires_at TIMESTAMP);
\" | sqlplus -s system/oracle@//localhost:1521/FREEPDB1" 2>/dev/null || true
echo "✅ All databases initialized"

echo "🔨 Building and starting all microservices..."
docker-compose up --build -d

echo "⏳ Waiting for services to stabilize..."
sleep 15

# Run Django migrations
docker-compose exec -T review-service python manage.py migrate --run-syncdb 2>/dev/null || true

echo ""
echo "=== ✅ Service Status ==="
docker-compose ps
echo ""
echo "=== 🧪 Test checkout API ==="
echo "curl -X POST http://localhost:8000/api/checkout -H 'Content-Type: application/json' -d '{\"user_id\":1,\"cart_id\":\"abc-123\",\"coupon_code\":\"SAVE20\",\"shipping_address\":\"123 Main St\"}'"
