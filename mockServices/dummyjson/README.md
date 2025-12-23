# DummyJSON Mock Service

_This is an AI-generated REST service for testing purposes._

A simple mock service that mimics the [DummyJSON API](https://dummyjson.com/docs) structure and endpoints. This service provides fake REST API data for testing purposes and runs on port 8083.

## Quick Start

### Build and Run Locally

```bash
# Build and run directly
go run main.go

# Or build binary first
go build -o dummyjson-service
./dummyjson-service
```

### Docker

```bash
docker build -t meshctl/mocks/dummyjson .
docker run -p 8083:8083 meshctl/mocks/dummyjson
```

## API Endpoints

### Test Endpoint
- `GET /test` - Basic connectivity test

### Products
- `GET /products` - Get all products (supports pagination)
- `GET /products/:id` - Get single product by ID
- `GET /products/search?q=query` - Search products
- `GET /products/categories` - Get all product categories
- `GET /products/category/:category` - Get products by category

### Users
- `GET /users` - Get all users (supports pagination)
- `GET /users/:id` - Get single user by ID
- `GET /users/search?q=query` - Search users

### Posts
- `GET /posts` - Get all posts (supports pagination)
- `GET /posts/:id` - Get single post by ID
- `GET /posts/search?q=query` - Search posts
- `GET /posts/user/:userId` - Get posts by user ID

### Todos
- `GET /todos` - Get all todos (supports pagination)
- `GET /todos/:id` - Get single todo by ID
- `GET /todos/random` - Get random todo
- `GET /todos/user/:userId` - Get todos by user ID

### Utility
- `GET /ip` - Get client IP address and user agent

## Query Parameters

### Pagination
All list endpoints support pagination:
- `limit` - Number of items to return (default: 30)
- `skip` - Number of items to skip (default: 0)

Example: `GET /products?limit=10&skip=5`

### Search
Search endpoints support:
- `q` - Search query string

Example: `GET /products/search?q=phone`

### Delay
All endpoints support artificial delay:
- `delay` - Delay in milliseconds (0-5000)

Example: `GET /products?delay=1000`

## Sample Data

The service includes sample data for:
- **3 Products**: iPhone 15, Samsung Galaxy S24, MacBook Pro
- **3 Users**: John Doe, Jane Smith, Bob Johnson  
- **3 Posts**: Programming tutorials and guides
- **5 Todos**: Development tasks

## Response Format

### List Responses
```json
{
  "products": [...],  // or "users", "posts", "todos"
  "total": 3,
  "skip": 0,
  "limit": 30
}
```

### Single Item Responses
```json
{
  "id": 1,
  "title": "iPhone 15",
  "description": "Latest iPhone...",
  // ... other fields
}
```

### Error Responses
```json
{
  "message": "Product not found"
}
```

## Example Usage

```bash
# Test connectivity
curl http://localhost:8083/test

# Get all products
curl http://localhost:8083/products

# Get specific product
curl http://localhost:8083/products/1

# Search products
curl "http://localhost:8083/products/search?q=phone"

# Get products with pagination
curl "http://localhost:8083/products?limit=2&skip=1"

# Get products with delay
curl "http://localhost:8083/products?delay=2000"

# Get all users
curl http://localhost:8083/users

# Get user posts
curl http://localhost:8083/posts/user/1

# Get user todos
curl http://localhost:8083/todos/user/1

# Get random todo
curl http://localhost:8083/todos/random

# Get client IP
curl http://localhost:8083/ip
```

## Testing with Sidecar

To test this service through the sidecar proxy, modify the sidecar configuration to proxy to port 8083:

```go
// In sidecar/main.go, change:
remote, err := url.Parse("http://localhost:8080")
// To:
remote, err := url.Parse("http://localhost:8083")
```

Then test through the sidecar:
```bash
# Test through sidecar (port 8081) to DummyJSON service (port 8083)
curl http://localhost:8081/products
curl http://localhost:8081/users
curl http://localhost:8081/posts
```

## Features

- **DummyJSON Compatible**: Mimics the structure and behavior of DummyJSON API
- **Pagination Support**: All list endpoints support limit/skip parameters
- **Search Functionality**: Search across products, users, and posts
- **Artificial Delays**: Test slow network conditions with delay parameter
- **CORS Enabled**: Cross-origin requests supported for browser testing
- **Comprehensive Data**: Realistic sample data across all resource types
