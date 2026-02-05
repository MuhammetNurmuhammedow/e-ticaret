# E-Commerce Platform - Complete Directory Structure

## Backend (Go + Fiber + MongoDB)

```
backend/
├── cmd/
│   └── api/
│       └── main.go                          # Application entry point
│
├── internal/
│   ├── config/
│   │   └── config.go                        # Configuration management (Viper)
│   │
│   ├── domain/                              # Core business logic layer
│   │   ├── user.go                          # User repository interface
│   │   ├── product.go                       # Product repository interface
│   │   └── order.go                         # Order repository interface
│   │
│   ├── models/                              # MongoDB document structures
│   │   ├── user_model.go                    # User document with embedded addresses
│   │   ├── product_model.go                 # Product with Decimal128 price
│   │   └── order_model.go                   # Order with denormalized items
│   │
│   ├── repository/                          # Data access layer
│   │   ├── user_repository.go               # User CRUD operations
│   │   ├── product_repository.go            # Product CRUD + stock management
│   │   └── order_repository.go              # Order ops with transactions
│   │
│   ├── service/                             # Business logic orchestration
│   │   ├── user_service.go                  # Auth, registration logic
│   │   ├── product_service.go               # Product management logic
│   │   └── order_service.go                 # Checkout orchestration
│   │
│   ├── handler/                             # HTTP request handlers
│   │   ├── user_handler.go                  # User endpoints
│   │   ├── product_handler.go               # Product endpoints
│   │   └── order_handler.go                 # Order endpoints
│   │
│   └── middleware/
│       ├── auth_middleware.go               # JWT validation
│       ├── error_middleware.go              # Centralized error handling
│       └── rate_limit_middleware.go         # Redis-based rate limiting
│
├── pkg/
│   └── utils/
│       ├── jwt.go                           # JWT generation/validation
│       ├── password.go                      # Bcrypt hashing
│       ├── errors.go                        # Custom error types
│       └── response.go                      # Standardized API responses
│
├── go.mod                                   # Go module definition
├── go.sum                                   # Dependency checksums
└── .env.example                             # Environment variables template
```

## Frontend (Next.js 14 + TypeScript)

```
frontend/
├── src/
│   ├── app/                                 # Next.js App Router
│   │   ├── layout.tsx                       # Root layout
│   │   ├── page.tsx                         # Homepage
│   │   ├── products/
│   │   │   ├── page.tsx                     # Product listing (Server Component)
│   │   │   └── [id]/
│   │   │       └── page.tsx                 # Product detail page
│   │   ├── checkout/
│   │   │   └── page.tsx                     # Checkout flow
│   │   ├── orders/
│   │   │   └── page.tsx                     # Order history
│   │   └── login/
│   │       └── page.tsx                     # Login page
│   │
│   ├── components/                          # React components
│   │   ├── ui/                              # Shadcn/UI components
│   │   │   ├── button.tsx
│   │   │   ├── card.tsx
│   │   │   ├── input.tsx
│   │   │   └── ...
│   │   ├── ProductCard.tsx                  # Product display component
│   │   ├── CartSheet.tsx                    # Cart sidebar
│   │   └── Navbar.tsx                       # Navigation component
│   │
│   ├── lib/
│   │   ├── api.ts                           # Axios API client
│   │   └── utils.ts                         # Utility functions
│   │
│   ├── store/
│   │   └── cartStore.ts                     # Zustand cart store
│   │
│   └── types/
│       └── api.ts                           # TypeScript types matching backend
│
├── public/                                  # Static assets
│   └── images/
│
├── package.json                             # Dependencies
├── tsconfig.json                            # TypeScript configuration
├── tailwind.config.ts                       # Tailwind + Shadcn config
├── next.config.js                           # Next.js configuration
└── .env.local                               # Local environment variables
```

## Key Architectural Decisions

### Backend
1. **Clean Architecture**: Strict separation between domain, repository, service, and handler layers
2. **Dependency Injection**: All dependencies injected through constructors in main.go
3. **Decimal128 for Prices**: Financial precision using MongoDB's Decimal128 type
4. **Transactions**: Atomic checkout using MongoDB sessions
5. **Data Duplication**: Order items contain product snapshots for historical accuracy

### Frontend
1. **Server Components**: Product listings use Next.js Server Components for SEO
2. **Client Components**: Interactive features like cart use client components
3. **Type Safety**: TypeScript interfaces match backend exactly
4. **Optimistic UI**: Cart updates show immediately, sync in background
5. **Persistent State**: Cart data persisted to localStorage via Zustand

## API Routes Summary

### Authentication
- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/login` - User login (returns JWT)

### Users (Protected)
- `GET /api/v1/users/profile` - Get user profile
- `POST /api/v1/users/addresses` - Add shipping address

### Products
- `GET /api/v1/products` - List products (with filtering/pagination)
- `GET /api/v1/products/:id` - Get product details
- `POST /api/v1/products` - Create product (admin only)
- `PUT /api/v1/products/:id` - Update product (admin only)
- `DELETE /api/v1/products/:id` - Delete product (admin only)

### Orders (Protected)
- `POST /api/v1/orders/checkout` - Create order (atomic transaction)
- `GET /api/v1/orders` - Get user's orders
- `GET /api/v1/orders/:id` - Get order details
- `PATCH /api/v1/orders/:id/status` - Update order status (admin only)
