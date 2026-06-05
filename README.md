# Template All Microservice

E-Commerce platform with 16 microservices, each built with a different framework, communicating via REST, gRPC, GraphQL, and Kafka.

## Prerequisites

- Docker Engine 24+
- Docker Compose 5+ (or `docker compose` plugin)
- 16GB RAM minimum (recommended for all 21 containers)
- 20GB free disk space (for Docker images)

## Quick Start

```bash
./run.sh
```

## Test

```bash
curl -X POST http://localhost:8000/api/checkout \
  -H "Content-Type: application/json" \
  -d '{"user_id":1,"cart_id":"abc-123","coupon_code":"SAVE20","shipping_address":"123 Main St"}'
```

## Architecture

```
POST /api/checkout → Gateway (Fiber) → All 16 services
```

## Services

| Service | Framework | Port | DB | Protocol |
|---------|-----------|------|----|----------|
| gateway-service | Go Fiber 3.3 | 8000 | Redis | REST + GraphQL |
| user-service | Spring Boot 4.0 | 8001 | PostgreSQL | REST + Kafka |
| product-service | Quarkus 3.36 | 8002 | PostgreSQL | REST + Kafka |
| order-service | ASP.NET Core 10 | 8003 | PostgreSQL | REST |
| auth-service | FastAPI 0.136 | 8004 | Oracle | REST + gRPC |
| inventory-service | Go Gin 1.12 | 8005 | PostgreSQL | REST + gRPC + Kafka |
| payment-service | Actix-web 4.13 | 8006 | PostgreSQL | REST + gRPC + Kafka |
| shipping-service | Go Echo 5.1 | 8007 | MySQL | REST + gRPC + Kafka |
| warehouse-service | Rocket 0.6 | 8008 | PostgreSQL | REST + gRPC + Kafka |
| notification-service | NestJS 11 | 8009 | — | REST + Kafka consumer |
| review-service | Django 6.0 | 8010 | MySQL | REST |
| search-service | Axum 0.8 | 8011 | MySQL | REST + gRPC + Kafka |
| analytics-service | Express 4.22 | 8012 | MySQL | REST + Kafka consumer |
| cart-service | Flask 3.1.3 | 8013 | Redis + MySQL | REST |
| coupon-service | C# Minimal API 10 | 8014 | Oracle | REST |
| report-service | Go Fiber 3.3 | 8015 | Oracle | REST + GraphQL + Kafka |

## Infrastructure

```
┌─────────────────────────────────────────────────────────────────────┐
│                        DATABASE TOPOLOGY                              │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  ┌─────────────────┐     ┌──────────────────┐     ┌──────────────┐  │
│  │  PostgreSQL 17   │     │    Oracle 23      │     │   MySQL 9    │  │
│  │  (Alpine)        │     │    (Free Slim)    │     │              │  │
│  │  :5432           │     │    :1521          │     │   :3306      │  │
│  ├─────────────────┤     ├──────────────────┤     ├──────────────┤  │
│  │ • user-service   │     │ • auth-service    │     │ • review     │  │
│  │ • product-service│     │ • coupon-service  │     │ • search     │  │
│  │ • order-service  │     │ • report-service  │     │ • shipping   │  │
│  │ • inventory      │     │                   │     │ • analytics  │  │
│  │ • payment        │     │                   │     │ • cart (data)│  │
│  │ • warehouse      │     │                   │     │ • notificat. │  │
│  └─────────────────┘     └──────────────────┘     └──────────────┘  │
│                                                                      │
│  ┌─────────────────┐     ┌──────────────────┐                       │
│  │   Redis 7        │     │  Kafka 3.9.0     │                       │
│  │   (Alpine)       │     │  (KRaft mode)    │                       │
│  │   :6379          │     │  :9092           │                       │
│  ├─────────────────┤     ├──────────────────┤                       │
│  │ • gateway (cache)│     │ • user.created   │                       │
│  │ • cart (session) │     │ • product.updated│                       │
│  │ • auth (tokens)  │     │ • order.placed   │                       │
│  │                   │     │ • stock.reserved │                       │
│  │                   │     │ • payment.done   │                       │
│  │                   │     │ • shipment.done  │                       │
│  └─────────────────┘     └──────────────────┘                       │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

| Service | Image | Internal Port | External Port |
|---------|-------|---------------|---------------|
| PostgreSQL | postgres:17-alpine | 5432 | 5433 |
| Oracle | gvenzl/oracle-free:23-slim | 1521 | 1521 |
| MySQL | mysql:9 | 3306 | 3306 |
| Redis | redis:7-alpine | 6379 | 6380 |
| Kafka | apache/kafka:3.9.0 (KRaft) | 9092 | 9094 |

## Logs

All service logs are mounted to `./logs/` directory on the host.

## Checkout Flow (engages all 16 services)

```
POST /api/checkout → Gateway (Fiber) → All 16 services
```

### Communication Protocols Between Services

```
────── REST          ═══════ gRPC          ~~~~~~ Kafka (async)

┌──────────────────────────────────────────────────────────────────────┐
│                           API GATEWAY                                 │
│                         (Go Fiber :8000)                              │
│                      REST + GraphQL to clients                        │
└─────┬────────┬────────┬────────┬────────┬────────┬────────┬─────────┘
      │REST    │REST    │REST    │REST    │REST    │REST    │REST
      ▼        ▼        ▼        ▼        ▼        ▼        ▼
┌─────────┐┌────────┐┌───────┐┌────────┐┌───────┐┌────────┐┌────────┐
│  AUTH   ││  USER  ││ CART  ││PRODUCT ││REVIEW ││COUPON  ││ ORDER  │
│(FastAPI)││(Spring)││(Flask)││(Quarkus││(Django)││(C# Min)││(ASP.NET│
│  :8004  ││ :8001  ││ :8013 ││ :8002  ││ :8010 ││ :8014  ││ :8003) │
└════╤════┘└───┬────┘└───────┘└───┬────┘└───────┘└────────┘└═══╤════┘
     ║gRPC     │                   │                            ║gRPC
     ║         │~~~Kafka~~~┐       │~~~Kafka~~~┐         ┌══════╬══════┐
     ▼         ▼           ▼       ▼           ▼         ▼      ▼      ▼
           ┌────────┐ ┌────────┐┌────────┐┌────────┐┌────────┐┌──────┐
           │INVENTOR││SEARCH  ││ANALYTIC││NOTIFIC.││PAYMENT ││SHIPP.│
           │(Go Gin)││(Axum)  ││(Express││(NestJS)││(Actix) ││(Echo)│
           │ :8005  ││ :8011  ││ :8012  ││ :8009  ││ :8006  ││:8007 │
           └═══╤════┘└════════┘└────────┘└────────┘└═══╤════┘└══╤═══┘
               ║gRPC                                    ║gRPC    ║gRPC
               ▼                                        ▼        ▼
           ┌────────┐                              ┌────────┐┌────────┐
           │WAREHSE.│                              │REPORT  ││WAREHSE.│
           │(Rocket)│                              │(Fiber) ││(Rocket)│
           │ :8008  │                              │ :8015  ││ :8008  │
           └════════┘                              └────────┘└════════┘
```

```
Protocol Usage Summary:

REST (synchronous):
  Gateway ──→ Auth, User, Cart, Product, Review, Coupon, Order,
              Inventory, Payment, Shipping, Warehouse, Search,
              Analytics, Notification, Report

gRPC (synchronous, internal):
  Auth      ═══→ User (validate user exists)
  Inventory ═══→ Warehouse (pick nearest warehouse)
  Order     ═══→ Payment (charge), Shipping (create shipment)
  Payment   ═══→ Notification (payment confirmation)
  Shipping  ═══→ Notification (shipment tracking)

Kafka (asynchronous, event-driven):
  User Service      ~~~→ user.created      ~~~→ Analytics
  Product Service   ~~~→ product.updated   ~~~→ Search, Analytics
  Order Service     ~~~→ order.placed      ~~~→ Notification, Analytics, Report
  Inventory Service ~~~→ stock.reserved    ~~~→ Warehouse, Analytics
  Payment Service   ~~~→ payment.completed ~~~→ Notification, Analytics
  Shipping Service  ~~~→ shipment.created  ~~~→ Notification, Analytics

GraphQL (client-facing):
  Gateway ──→ Clients (alternative to REST, aggregated queries)
  Report  ──→ Clients (flexible report queries)
```

### Data Flow Diagram

```
┌──────────────────────────────────────────────────────────────────────┐
│                          CLIENT REQUEST                                │
│  POST /api/checkout                                                   │
│  {"user_id":1, "cart_id":"abc-123", "coupon_code":"SAVE20",          │
│   "shipping_address":"123 Main St"}                                   │
└───────────────────────────────┬──────────────────────────────────────┘
                                │
                                ▼
┌──────────────────────────────────────────────────────────────────────┐
│  1. GATEWAY SERVICE (Go Fiber :8000)                                  │
│     Receives request, orchestrates checkout flow                      │
│     Calls all downstream services via REST                            │
└───────────────────────────────┬──────────────────────────────────────┘
                                │
        ┌───────────────────────┼───────────────────────┐
        │                       │                       │
        ▼                       ▼                       ▼
┌───────────────┐   ┌───────────────────┐   ┌──────────────────┐
│ 2. AUTH       │   │ 3. USER SERVICE   │   │ 4. CART SERVICE  │
│ (FastAPI)     │   │ (Spring Boot)     │   │ (Flask)          │
│ :8004         │   │ :8001             │   │ :8013            │
│               │   │                   │   │                  │
│ Validates JWT │   │ Fetches user      │   │ Gets cart items  │
│ token         │   │ profile           │   │ from Redis       │
│ DB: Oracle    │   │ DB: PostgreSQL    │   │ DB: Redis+MySQL  │
└───────────────┘   └───────────────────┘   └────────┬─────────┘
                                                      │
                                            ┌─────────┼─────────┐
                                            ▼                   ▼
                                ┌───────────────────┐ ┌─────────────────┐
                                │ 5. PRODUCT        │ │ 7. COUPON       │
                                │ (Quarkus)         │ │ (C# Minimal API)│
                                │ :8002             │ │ :8014           │
                                │                   │ │                 │
                                │ Gets product      │ │ Validates &     │
                                │ details & prices  │ │ applies discount│
                                │ DB: PostgreSQL    │ │ DB: Oracle      │
                                └────────┬──────────┘ └─────────────────┘
                                         │
                                         ▼
                                ┌───────────────────┐
                                │ 6. REVIEW         │
                                │ (Django)          │
                                │ :8010             │
                                │                   │
                                │ Gets average      │
                                │ product rating    │
                                │ DB: MySQL         │
                                └───────────────────┘

        ┌───────────────────────┼───────────────────────┐
        │                       │                       │
        ▼                       ▼                       ▼
┌───────────────┐   ┌───────────────────┐   ┌──────────────────┐
│ 8. SEARCH     │   │ 9. INVENTORY      │   │ 11. ORDER        │
│ (Axum)        │   │ (Go Gin)          │   │ (ASP.NET Core)   │
│ :8011         │   │ :8005             │   │ :8003            │
│               │   │                   │   │                  │
│ Logs search   │   │ Reserves stock    │   │ Creates order    │
│ conversion    │   │ for items         │   │ record           │
│ DB: MySQL     │   │ DB: PostgreSQL    │   │ DB: PostgreSQL   │
└───────────────┘   └────────┬──────────┘   └───┬─────────┬───┘
                             │                   │         │
                             ▼                   ▼         ▼
                    ┌───────────────┐   ┌──────────┐ ┌──────────────┐
                    │10. WAREHOUSE  │   │12.PAYMENT│ │13. SHIPPING  │
                    │ (Rocket)      │   │(Actix)   │ │ (Go Echo)    │
                    │ :8008         │   │ :8006    │ │ :8007        │
                    │               │   │          │ │              │
                    │ Picks nearest │   │ Charges  │ │ Creates      │
                    │ warehouse     │   │ payment  │ │ shipment     │
                    │ DB: PostgreSQL│   │DB:Postgre│ │ DB: MySQL    │
                    └───────────────┘   └──────────┘ └──────┬───────┘
                                                            │
                                               ┌────────────┼────────────┐
                                               ▼            ▼            ▼
                                   ┌────────────────┐ ┌──────────┐ ┌──────────┐
                                   │14.NOTIFICATION │ │15.ANALYT.│ │16.REPORT │
                                   │ (NestJS)       │ │(Express) │ │(Go Fiber)│
                                   │ :8009          │ │ :8012    │ │ :8015    │
                                   │                │ │          │ │          │
                                   │ Sends email/   │ │ Records  │ │ Updates  │
                                   │ SMS confirm.   │ │ checkout │ │ daily    │
                                   │ via: Kafka     │ │ event    │ │ sales    │
                                   │                │ │DB: MySQL │ │DB: Oracle│
                                   └────────────────┘ └──────────┘ └──────────┘
```

### Kafka Event Flow (Async)

```
┌─────────────────────────────────────────────────────────────────┐
│                        KAFKA TOPICS                              │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  user.created ──────────→ Analytics                              │
│  (published by User Service)                                     │
│                                                                  │
│  product.updated ───────→ Search, Analytics                      │
│  (published by Product Service)                                  │
│                                                                  │
│  order.placed ──────────→ Notification, Analytics, Report        │
│  (published by Order Service)                                    │
│                                                                  │
│  stock.reserved ────────→ Warehouse, Analytics                   │
│  (published by Inventory Service)                                │
│                                                                  │
│  payment.completed ─────→ Notification, Analytics                │
│  (published by Payment Service)                                  │
│                                                                  │
│  shipment.created ──────→ Notification, Analytics                │
│  (published by Shipping Service)                                 │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### Response

```json
{
  "status": "checkout_complete",
  "services": {
    "analytics":    "200",
    "auth":         "200",
    "cart":         "200",
    "coupon":       "200",
    "inventory":    "200",
    "notification": "200",
    "order":        "200",
    "payment":      "200",
    "product":      "200",
    "report":       "200",
    "review":       "200",
    "search":       "200",
    "shipping":     "200",
    "user":         "200",
    "warehouse":    "200"
  }
}
```

## Languages & Frameworks

- **Java 25**: Spring Boot 4.0, Quarkus 3.36
- **Python 3.14**: FastAPI 0.136, Django 6.0, Flask 3.1
- **Node.js 24**: Express 4.22, NestJS 11
- **Rust 1.96**: Actix-web 4.13, Axum 0.8, Rocket 0.6
- **Go 1.26**: Gin 1.12, Echo 5.1, Fiber 3.3
- **C# .NET 10**: ASP.NET Core, Minimal API
