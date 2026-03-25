# Ad Server Microservice (ABS-Server)

A high-performance Ad Redirect and Auction Microservice built with **Go 1.24**. This service handles real-time advertisement selection based on geographical location (GeoIP) and browser targeting (User-Agent), performs a second-price style auction, and provides deep observability.

## 🚀 Key Features

- **Real-time Auction Engine**: Selects the best campaign using a price-based auction logic.
- **Targeting System**: 
    - **Geo-location**: Automated ISO country detection via MaxMind GeoIP2.
    - **Browser Analysis**: User-Agent parsing for precise targeting.
- **Persistence Layer**: 
    - **PostgreSQL**: For persistent campaign management and storage.
    - **Redis**: High-speed storage for click tracking and real-time statistics.
- **Observability (Full Stack)**:
    - **Prometheus**: Custom business and technical metrics.
    - **Grafana**: Pre-configured dashboards for logs and metrics.
    - **Loki & Promtail**: Centralized log management.
- **API & Documentation**:
    - **Swagger/OpenAPI**: Interactive API documentation.
    - **Admin API**: Secured endpoints for dynamic campaign management.
- **Infrastructure**:
    - **Dockerized**: Multi-stage builds for minimal image size.
    - **Docker Compose**: One-command setup for the entire infrastructure (App, DB, Redis, Monitoring).

## 🛠 Tech Stack

- **Language**: Go 1.24
- **Web Framework**: [Gofiber](https://gofiber.io/) (fasthttp-based)
- **Database**: PostgreSQL (via sqlx), Redis (via go-redis/v9)
- **Migrations**: golang-migrate
- **Observability**: Prometheus, Grafana, Loki, Promtail
- **Logging**: Structured JSON logging with `log/slog`
- **Documentation**: Swag (Swagger/OpenAPI 3.0)

## 🏗 Architecture

The project follows **Clean Architecture** principles:
- **Domain**: Core entities (Campaign, User) and repository interfaces.
- **UseCase**: Business logic (Auction, Targeting, Metrics calculation).
- **Infrastructure**: Database implementations (Postgres/Redis), GeoIP, and UA parsers.
- **Controller**: Fiber HTTP handlers and middleware.

## 🚦 API Endpoints

- `GET /r`: **Main Redirect Endpoint**. Processes targeting and redirects to the winning campaign.
- `GET /stats`: Real-time JSON statistics.
- `GET /metrics`: Prometheus metrics.
- `GET /swagger/*`: Interactive API documentation.
- **Admin API** (Protected by `X-Admin-Key`):
    - `POST /campaigns`: Create a new campaign.
    - `DELETE /campaigns/:id`: Remove a campaign.

## 🏁 Quick Start

1.  **Requirements**: Docker & Docker Compose.
2.  **Run everything**:
    ```bash
    make build && make up
    ```
3.  **Access points**:
    - **App**: `http://localhost:3000`
    - **Swagger**: `http://localhost:3000/swagger/index.html`
    - **Grafana**: `http://localhost:3000/grafana` (if proxied) or direct port.
    - **Prometheus**: `http://localhost:9090`

## 📊 Monitoring & Dashboards

The project includes a pre-configured observability stack located in `./deploy`. 
Dashboards provide insights into:
- Request latency and throughput.
- Campaign performance (Impressions/Redirects).
- System health and logs.
