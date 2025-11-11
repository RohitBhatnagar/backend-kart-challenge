# backend-kart-challenge

# 🍽️ Order API Service

A backend service built in **Golang** for managing products, orders, and coupon validations.  
It uses **PostgreSQL**, **dbmate** for migrations, and **Docker** for containerized deployment.  
The project includes JWT-based authentication, in-memory coupon validation using **Bloom filters**, and REST endpoints to manage products and orders.

---

## 🚀 Getting Started

### 1️. Prerequisites

Make sure you have installed:

- [Docker](https://docs.docker.com/get-docker/)
- [Docker Compose](https://docs.docker.com/compose/install/)
- [dbmate](https://github.com/amacneil/dbmate) (for running migrations locally, optional)
- [Postman](https://www.postman.com/) or `curl` (for API testing)

---

### 2. Environment Setup

Copy the `.env-copy` file into `.env` and adjust values as needed:

```
bash
cp .env-copy .env
```

### 3. Add Coupon Data Files

Make sure your .gz coupon base files are inside the data/ folder.

```
data/
 ├─ couponbase1.gz
 ├─ couponbase2.gz
 └─ couponbase3.gz
```

### 4. Run the Application
🐳 Using Docker Compose

Build and run:
```
docker compose up --build
```
This will:
- Start PostgreSQL
- Run dbmate migrations
- Start the Go backend at http://localhost:8086
