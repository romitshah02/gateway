# API Gateway

A dynamic API Gateway built with Go and Gin framework that supports database-driven route management and real-time proxy routing.

## Features

- **Dynamic Route Management**: Create, update, and delete routes via REST API
- **Database-Driven Configuration**: Routes stored in PostgreSQL with GORM
- **Real-time Route Reloading**: Automatic route cache refresh every 5 seconds
- **Reverse Proxy**: Forward requests to upstream services based on configured routes
- **Route Enable/Disable**: Toggle routes without deletion
- **Admin API**: Full CRUD operations for route management


## Prerequisites

- Go 1.23+
- Docker & Docker Compose
- PostgreSQL 14 (via Docker)

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd gateway
```

2. Install dependencies:
```bash
go mod download
```


3. Start PostgreSQL:
```bash
docker-compose up -d
```

4. Run the gateway:
```bash
go run cmd/gateway/main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Admin Routes (Route Management)

#### List all routes
```bash
GET /admin/routes
```

#### Get a specific route
```bash
GET /admin/routes/:id
```

#### Create a new route
```bash
POST /admin/routes
Content-Type: application/json

{
  "name": "User Service",
  "method": "GET",
  "path": "/users",
  "enabled": true,
  "upstream_url": "http://localhost:3000/api/users"
}
```

#### Update a route
```bash
PUT /admin/routes/:id
Content-Type: application/json

{
  "name": "Updated User Service",
  "method": "GET",
  "path": "/users",
  "enabled": true,
  "upstream_url": "http://localhost:3001/api/users"
}
```

#### Delete a route
```bash
DELETE /admin/routes/:id
```

### Proxy Routes

All requests to `/proxy/*` will be matched against configured routes and proxied to the upstream service.

```bash
# If you have a route: GET /users -> http://localhost:3000/api/users
# Then this request:
GET /proxy/users

# Will be proxied to:
GET http://localhost:3000/api/users
```

## Project Structure

```
gateway/
├── cmd/
│   └── gateway/
│       └── main.go           # Application entry point
├── internal/
│   ├── db/
│   │   └── db.go            # Database connection & initialization
│   ├── models/
│   │   └── models.go        # Route model definition
│   ├── routes/
│   │   ├── handlers.go      # Admin API handlers
│   │   └── repository.go    # Database operations
│   └── gateway/
│       ├── proxy.go         # Reverse proxy handler
│       └── loader.go        # Route cache & watcher
├── docker-compose.yml        # PostgreSQL configuration
├── go.mod                    # Go dependencies
└── .env                      # Environment variables
```

## Database Schema

### Routes Table

| Column       | Type      | Description                    |
|--------------|-----------|--------------------------------|
| id           | bigserial | Primary key                    |
| created_at   | timestamp | Creation timestamp             |
| updated_at   | timestamp | Last update timestamp          |
| deleted_at   | timestamp | Soft delete timestamp          |
| name         | text      | Route name/description         |
| method       | text      | HTTP method (GET, POST, etc.)  |
| path         | text      | Request path to match          |
| enabled      | boolean   | Route active status (default: true) |
| upstream_url | text      | Target upstream service URL    |

## Configuration

### Environment Variables

| Variable           | Description              | Default |
|-------------------|--------------------------|---------|
| DB_HOST           | PostgreSQL host          | localhost |
| DB_PORT           | PostgreSQL port          | 5433 |
| POSTGRES_USER     | Database user            | admin |
| POSTGRES_PASSWORD | Database password        | admin_password |
| POSTGRES_DB       | Database name            | db |

### Docker Compose

The `docker-compose.yml` runs PostgreSQL 14 Alpine:
- Exposed on port 5433 (to avoid conflicts with local PostgreSQL)
- Data persisted in `~/apps/postgres`
- Auto-creates database with configured credentials

## How It Works

1. **Route Storage**: Routes are stored in PostgreSQL with their upstream URLs
2. **Cache Loading**: On startup, all enabled routes are loaded into memory
3. **Auto-Refresh**: Every 5 seconds, the route cache is refreshed from the database
4. **Request Matching**: Incoming requests to `/proxy/*` are matched by method + path
5. **Proxying**: Matched requests are forwarded to the configured upstream URL

## Example Usage

### 1. Create a route to proxy to JSONPlaceholder API

```bash
curl -X POST http://localhost:8080/admin/routes \
  -H "Content-Type: application/json" \
  -d '{
    "name": "JSONPlaceholder Posts",
    "method": "GET",
    "path": "/posts",
    "enabled": true,
    "upstream_url": "https://jsonplaceholder.typicode.com/posts"
  }'
```

### 2. Use the proxied route

```bash
curl http://localhost:8080/proxy/posts
```

This will fetch data from `https://jsonplaceholder.typicode.com/posts`

### 3. List all configured routes

```bash
curl http://localhost:8080/admin/routes
```

### 4. Disable a route

```bash
curl -X PUT http://localhost:8080/admin/routes/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "JSONPlaceholder Posts",
    "method": "GET",
    "path": "/posts",
    "enabled": false,
    "upstream_url": "https://jsonplaceholder.typicode.com/posts"
  }'
```

## Development

### Running in Development

```bash
go run cmd/gateway/main.go
```

## Technologies Used

- **Go** - Programming language
- **Gin** - Web framework
- **GORM** - ORM for database operations
- **PostgreSQL** - Route storage database
- **Docker** - Container orchestration
- **httputil.ReverseProxy** - Built-in Go reverse proxy

## License

MIT

## Contributing

1. Fork the repository
2. Create your feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request
