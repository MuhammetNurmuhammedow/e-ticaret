# README

# E-Commerce Platform - Production-Ready Implementation

A high-traffic, global-scale B2C e-commerce platform built with **Go**, **MongoDB**, and **Next.js** following Clean Architecture principles.

## 🚀 Quick Start

### Backend (Go + Fiber + MongoDB)
```bash
cd backend
go mod download
go run cmd/api/main.go
```

### Frontend (Next.js + TypeScript)
```bash
cd frontend
npm install
npm run dev
```

**See [GETTING_STARTED.md](./GETTING_STARTED.md) for detailed setup instructions.**

---

## 📋 Tech Stack

### Backend
- **Language**: Go 1.22+
- **Framework**: Fiber v2 (high-performance HTTP)
- **Database**: MongoDB with transactions
- **Cache**: Redis (rate limiting)
- **Auth**: JWT (golang-jwt/jwt)
- **Validation**: go-playground/validator
- **Logging**: Zap (structured logging)

### Frontend
- **Framework**: Next.js 14 (App Router)
- **Language**: TypeScript
- **Styling**: Tailwind CSS + Shadcn/UI
- **State**: Zustand (cart management)
- **HTTP**: Axios with interceptors

---

## 🏗️ Architecture

### Clean Architecture Layers

```
┌──────────────────────────────┐
│   HTTP Handlers (Fiber)      │  ← Controllers
├──────────────────────────────┤
│   Service Layer              │  ← Business Logic
├──────────────────────────────┤
│   Repository Layer           │  ← Data Access
├──────────────────────────────┤
│   Domain Interfaces          │  ← Core
└──────────────────────────────┘
```

**Key Principles**:
- Dependency Inversion
- Interface-based design
- Testability through mocking
- Clear separation of concerns

---

## 🔑 Key Features

### 🛒 Atomic Checkout with MongoDB Transactions

```go
// Ensures stock decrements and order creation happen atomically
func CreateWithTransaction(
    ctx context.Context,
    session mongo.Session,
    order *models.Order,
    stockUpdates []StockUpdate,
) error
```

**Benefits**:
- No overselling (ACID guarantees)
- Automatic rollback on failure
- Data consistency across collections

### 💰 Decimal128 for Financial Precision

```go
type Price struct {
    Decimal128 primitive.Decimal128 `bson:"decimal128"`
}
```

**Why not float64?**
- Avoids floating-point errors
- Maintains exact precision for currency
- MongoDB native support

### 🔐 JWT Authentication Middleware

```go
// Validates JWT and injects user context
func AuthMiddleware(jwtSecret string) fiber.Handler
```

**Features**:
- Bearer token extraction
- Signature validation
- Role-based access control (RBAC)
- User context injection

### 📦 Data Duplication Pattern

Orders contain product **snapshots** to preserve historical data:

```go
type OrderItem struct {
    ProductID   primitive.ObjectID
    SKU         string    // Copied at order time
    Name        string    // Won't change if product renamed
    Price       Price     // Price when ordered
    Quantity    int
}
```

---

## 📁 Project Structure

```
.
├── backend/
│   ├── cmd/api/main.go              # Entry point
│   ├── internal/
│   │   ├── config/                  # Viper configuration
│   │   ├── domain/                  # Repository interfaces
│   │   ├── models/                  # MongoDB schemas
│   │   ├── repository/              # Data access
│   │   ├── service/                 # Business logic
│   │   ├── handler/                 # HTTP handlers
│   │   └── middleware/              # Auth, errors, rate limit
│   └── pkg/utils/                   # JWT, passwords, errors
│
├── frontend/
│   ├── src/
│   │   ├── app/                     # Next.js App Router
│   │   ├── components/              # React components
│   │   ├── lib/                     # Utilities
│   │   ├── store/                   # Zustand state
│   │   └── types/                   # TypeScript types
│   └── package.json
│
├── PROJECT_STRUCTURE.md             # Detailed structure
├── GETTING_STARTED.md               # Setup guide
└── README.md                        # This file
```

**See [PROJECT_STRUCTURE.md](./PROJECT_STRUCTURE.md) for complete file tree.**

---

## 🌐 API Endpoints

### Public
- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/login` - User login
- `GET /api/v1/products` - List products (with filters)
- `GET /api/v1/products/:id` - Product details

### Protected (Requires JWT)
- `GET /api/v1/users/profile` - Get user profile
- `POST /api/v1/users/addresses` - Add shipping address
- `POST /api/v1/orders/checkout` - Create order
- `GET /api/v1/orders` - Order history
- `GET /api/v1/orders/:id` - Order details

### Admin Only
- `POST /api/v1/products` - Create product
- `PUT /api/v1/products/:id` - Update product
- `DELETE /api/v1/products/:id` - Delete product
- `PATCH /api/v1/orders/:id/status` - Update order status

---

## 🧪 Testing

### Health Check
```bash
curl http://localhost:8080/health
```

### Register & Login
```bash
# Register
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'
```

### Checkout Flow
See [GETTING_STARTED.md](./GETTING_STARTED.md#testing-the-checkout-flow) for complete checkout test.

---

## 🔧 Configuration

### Backend (.env)
```env
PORT=8080
MONGO_URI=mongodb://localhost:27017/?replicaSet=rs0
MONGO_DATABASE=ecommerce
REDIS_ADDR=localhost:6379
JWT_SECRET=change-this-in-production
JWT_EXPIRY=24h
CORS_ORIGINS=http://localhost:3000
```

### Frontend (.env.local)
```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
```

---

## 🚢 Production Deployment

### Prerequisites
- MongoDB replica set (3+ nodes for transactions)
- Redis cluster for rate limiting
- Load balancer for horizontal scaling
- TLS certificates
- Environment variable management

### Security Checklist
- [ ] Strong JWT secret (256-bit random)
- [ ] MongoDB authentication enabled
- [ ] TLS for all connections
- [ ] CORS restricted to production domains
- [ ] Rate limiting configured
- [ ] Logging and monitoring setup

**See [GETTING_STARTED.md](./GETTING_STARTED.md#production-deployment) for deployment guide.**

---

## 📊 Performance Optimizations

### Backend
- **Fiber v2**: Zero-allocation HTTP framework
- **MongoDB Indexes**: SKU, email, text search
- **Connection Pooling**: Configured in MongoDB driver
- **Context Timeouts**: 5s for queries, 10s for complex ops
- **Redis Caching**: Session storage and rate limits

### Frontend
- **Next.js 14**: Server Components for SEO
- **Code Splitting**: Automatic route-based splitting
- **Optimistic UI**: Instant cart updates
- **Image Optimization**: Next.js Image component

---

## 🛡️ Security Features

| Feature | Implementation |
|---------|----------------|
| Password Hashing | bcrypt (cost factor 12) |
| Authentication | JWT with HS256 |
| Authorization | Role-based access control |
| Rate Limiting | Redis sliding window |
| Input Validation | go-playground/validator |
| Error Handling | No internal details exposed |
| CORS | Restricted origins |
| Logging | Structured with Zap |

---

## 📚 Documentation

- **[GETTING_STARTED.md](./GETTING_STARTED.md)** - Setup and deployment guide
- **[PROJECT_STRUCTURE.md](./PROJECT_STRUCTURE.md)** - Complete file structure
- **[Implementation Plan](./brain/.../implementation_plan.md)** - Technical design
- **[Walkthrough](./brain/.../walkthrough.md)** - Feature documentation

---

## 🤝 Contributing

This is a production-ready template. To extend:

1. **Add new feature**: Follow Clean Architecture layers
2. **New endpoint**: Handler → Service → Repository
3. **Frontend page**: Create in `src/app/` using App Router
4. **Database change**: Write migration, update indexes

---

## 📄 License

MIT License - Use freely for commercial and personal projects.

---

## 👨‍💻 Developer Notes

### Why Go + Fiber?
- **Performance**: Benchmarks show 6-8x faster than Express.js
- **Type Safety**: Compile-time checks
- **Concurrency**: Goroutines for async operations
- **Memory**: Low footprint, high throughput

### Why MongoDB?
- **Flexible Schema**: Product attributes vary by category
- **Transactions**: ACID support for checkout
- **Scaling**: Horizontal sharding built-in
- **Developer Experience**: JSON-like documents

### Why Next.js 14?
- **SEO**: Server Components for search engines
- **Performance**: Bundle optimization
- **DX**: Hot reload, TypeScript, Tailwind

---

**Built with ❤️ for production use**
