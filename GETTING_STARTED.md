# E-Commerce Platform - Getting Started

## Prerequisites

- **Go**: 1.22 or higher
- **Node.js**: 18 or higher
- **MongoDB**: 6.0+ (configured as replica set for transactions)
- **Redis**: 7.0+ (for rate limiting)

## Backend Setup

### 1. Install Dependencies

```bash
cd backend
go mod download
```

### 2. Configure Environment

Create `.env` file from template:

```bash
cp .env.example .env
```

Edit `.env` with your configuration:

```env
PORT=8080
ENV=development

# MongoDB - MUST be replica set for transactions
MONGO_URI=mongodb://localhost:27017/?replicaSet=rs0
MONGO_DATABASE=ecommerce

# Redis
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0

# JWT - Change this in production!
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production
JWT_EXPIRY=24h

# Rate Limiting
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW=60s

# CORS
CORS_ORIGINS=http://localhost:3000
```

### 3. Set Up MongoDB Replica Set

For local development, initiate a single-node replica set:

```bash
# Start MongoDB with replica set
mongod --replSet rs0 --port 27017 --dbpath /path/to/data

# In MongoDB shell
mongosh
rs.initiate()
```

### 4. Run the Backend

```bash
cd backend
go run cmd/api/main.go
```

The API will be available at `http://localhost:8080`

### 5. Test the API

```bash
# Health check
curl http://localhost:8080/health

# Register a user
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

## Frontend Setup

### 1. Install Dependencies

```bash
cd frontend
npm install
```

### 2. Configure Environment

Create `.env.local`:

```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
```

### 3. Run the Development Server

```bash
npm run dev
```

The frontend will be available at `http://localhost:3000`

### 4. Build for Production

```bash
npm run build
npm start
```

## Production Deployment

### MongoDB Replica Set

For production, you MUST have a proper MongoDB replica set (minimum 3 nodes) for transaction support:

```bash
# Example replica set on different ports
mongod --replSet rs0 --port 27017 --dbpath /data/db1
mongod --replSet rs0 --port 27018 --dbpath /data/db2
mongod --replSet rs0 --port 27019 --dbpath /data/db3

# Initialize replica set
mongosh --port 27017
rs.initiate({
  _id: "rs0",
  members: [
    { _id: 0, host: "localhost:27017" },
    { _id: 1, host: "localhost:27018" },
    { _id: 2, host: "localhost:27019" }
  ]
})
```

### Security Checklist

- [ ] Change `JWT_SECRET` to a strong random value
- [ ] Enable MongoDB authentication
- [ ] Use TLS/SSL for MongoDB connections
- [ ] Set up Redis password
- [ ] Configure CORS for your production domain only
- [ ] Set ENV=production
- [ ] Use environment variables, not .env files
- [ ] Enable rate limiting
- [ ] Set up monitoring and logging

### Backend Build

```bash
cd backend
go build -o ecommerce-api cmd/api/main.go
./ecommerce-api
```

## Testing the Checkout Flow

### 1. Create an Admin User

First, manually create an admin in MongoDB:

```javascript
db.users.updateOne(
  { email: "admin@example.com" },
  { $set: { roles: ["user", "admin"] } }
)
```

### 2. Create Products (as admin)

```bash
# Get admin token first
TOKEN="your-admin-jwt-token"

curl -X POST http://localhost:8080/api/v1/products \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "sku": "LAPTOP-001",
    "name": "Gaming Laptop",
    "description": "High performance laptop",
    "price": 1299.99,
    "category": "Electronics",
    "brand": "TechBrand",
    "stock_quantity": 50,
    "images": ["https://example.com/laptop.jpg"],
    "attributes": {
      "ram": "16GB",
      "storage": "512GB SSD",
      "processor": "Intel i7"
    }
  }'
```

### 3. Add Shipping Address

```bash
# As regular user
TOKEN="your-user-jwt-token"

curl -X POST http://localhost:8080/api/v1/users/addresses \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "label": "home",
    "full_name": "John Doe",
    "phone": "+1234567890",
    "street": "123 Main St",
    "city": "New York",
    "state": "NY",
    "postal_code": "10001",
    "country": "USA",
    "is_default": true
  }'
```

### 4. Create Order (Checkout)

```bash
curl -X POST http://localhost:8080/api/v1/orders/checkout \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {
        "product_id": "product-object-id-here",
        "quantity": 2
      }
    ],
    "shipping_address_id": "address-object-id-here",
    "payment_method": "credit_card",
    "notes": "Please deliver in the morning"
  }'
```

This will:
1. Validate all products and stock availability
2. Start a MongoDB transaction
3. Decrement stock atomically
4. Create the order
5. Commit or rollback based on success

## Troubleshooting

### Transaction Error: "Transaction not supported"

MongoDB transactions require a replica set. Make sure you initialized it:

```bash
mongosh
rs.status()  # Should show replica set status
```

### Rate Limit Errors

If Redis is not available, rate limiting will fail open (allow requests). For production, ensure Redis is running.

### CORS Errors

Make sure frontend URL is in `CORS_ORIGINS`:

```env
CORS_ORIGINS=http://localhost:3000,https://yourdomain.com
```
