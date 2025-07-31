# Task RESTful API

This project provides a set of RESTful APIs for performing CRUD (Create, Read, Update, Delete) operations on tasks. It is designed to help manage tasks efficiently through standard HTTP methods.

## Features
- Create new tasks
- Retrieve task details
- Update existing tasks
- Delete tasks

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