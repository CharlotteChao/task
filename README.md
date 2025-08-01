# Task RESTful API

This project provides a set of RESTful APIs for performing CRUD (Create, Read, Update, Delete) operations on tasks. It is designed to help manage tasks efficiently through standard HTTP methods.

## Features
- Create new tasks
- Retrieve all tasks
- Update existing tasks
- Delete tasks
- Comprehensive error handling with appropriate HTTP status codes
- Unit tests with mocked repository
- Docker support for easy deployment

## API Endpoints

### Base URL
```
http://localhost:8080/api/v1
```

### Endpoints

| Method | Endpoint | Description | Request Body | Response |
|--------|----------|-------------|--------------|----------|
| GET | `/tasks` | Get all tasks | - | Array of tasks |
| POST | `/tasks` | Create a new task | `{"name": "string", "status": 0 or 1}` | Created task |
| PUT | `/tasks/:id` | Update an existing task | `{"name": "string", "status": 0 or 1}` | Updated task |
| DELETE | `/tasks/:id` | Delete a task | - | Success message |

### Task Status
- `0`: Incomplete
- `1`: Completed

### Error Handling

The API returns appropriate HTTP status codes:

- `200 OK`: Successful operation
- `201 Created`: Task created successfully
- `400 Bad Request`: Invalid request data or task ID
- `404 Not Found`: Task not found
- `500 Internal Server Error`: Server error

## Environment Variables

The application uses the following environment variables:

### Server Configuration
- `SERVER_PORT`: Server port (default: 8080)

### Database Configuration
- `DB_HOST`: MySQL host (default: localhost)
- `DB_PORT`: MySQL port (default: 3306)
- `DB_USER`: MySQL username (required)
- `DB_PASSWORD`: MySQL password (required)
- `DB_NAME`: MySQL database name (required)

## Project Structure

```
task/
├── internal/
│   ├── config/          # Configuration management
│   ├── mysql/           # Database connection
│   ├── server/          # HTTP server setup
│   └── task/            # Task business logic
│       ├── handler.go   # HTTP handlers
│       ├── repository.go # Data access layer
│       ├── resource.go  # Request/response models
│       └── task.go      # Singleton pattern implementation
├── migrations/          # Database migrations
├── main.go             # Application entry point
└── docker-compose.yml  # Docker orchestration
```

## Development

### Prerequisites
- Go 1.22+
- MySQL 8.0+
- Docker & Docker Compose (for containerized deployment)

### Running Locally

1. **Set up environment variables:**
```bash
export DB_HOST=localhost
export DB_PORT=3306
export DB_USER=your_username
export DB_PASSWORD=your_password
export DB_NAME=task_db
export SERVER_PORT=8080
```

2. **Run the application:**
```bash
go run main.go
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run specific test suite
go test ./internal/task -v

# Run tests with coverage
go test ./internal/task -cover
```

## Running with Docker

### Using docker-compose (Recommended)
```bash
# Start all services (app + MySQL)
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

### Manual Docker Build
```bash
# Build the application
docker build -t task-api .

# Run with MySQL
docker run -p 8080:8080 --env-file .env task-api
```

## API Examples

### Create a Task
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"name": "Complete project", "status": 0}'
```

### Get All Tasks
```bash
curl -X GET http://localhost:8080/api/v1/tasks
```

### Update a Task
```bash
curl -X PUT http://localhost:8080/api/v1/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Updated task name", "status": 1}'
```

### Delete a Task
```bash
curl -X DELETE http://localhost:8080/api/v1/tasks/1
```

## Testing

The project includes comprehensive unit tests:

- **Handler Tests**: Test HTTP handlers with mocked repository
- **Repository Tests**: Test data access layer with SQL mock
- **Suite Pattern**: Uses testify suite for better test organization

### Test Structure
- Mock repository for isolated testing
- HTTP status code validation
- Error handling verification
- Request/response validation

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass
6. Submit a pull request