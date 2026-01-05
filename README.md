# PH Tour Management API

A RESTful API built with Go and the Gin web framework for managing tour packages. This application provides CRUD operations for tour management with a clean, intuitive interface.

## Table of Contents

- [Project Overview](#project-overview)
- [Features](#features)
- [Architecture](#architecture)
- [Tech Stack](#tech-stack)
- [Prerequisites](#prerequisites)
- [Setup Instructions](#setup-instructions)
- [API Documentation](#api-documentation)
- [Code Structure](#code-structure)
- [Configuration](#configuration)
- [Dependencies](#dependencies)
- [Testing](#testing)
- [Deployment](#deployment)
- [Troubleshooting](#troubleshooting)
- [Contributing](#contributing)
- [Version History](#version-history)

---

## Project Overview

The PH Tour Management API is a lightweight backend service designed to manage tour packages efficiently. It provides a RESTful interface for creating, reading, updating, and deleting tour information. The API uses in-memory storage for simplicity and rapid prototyping, making it ideal for development and testing purposes.

### Key Objectives

- Provide a simple, intuitive API for tour management
- Demonstrate best practices in Go web development
- Enable rapid development with minimal setup
- Serve as a foundation for production-ready applications

---

## Features

- ✅ **Full CRUD Operations**: Create, read, update, and delete tours
- 🏠 **Welcome Endpoint**: API overview with available routes
- 🔍 **Search by ID**: Retrieve specific tours by their unique identifier
- ✅ **Input Validation**: Automatic validation of required fields
- 📊 **JSON Responses**: Consistent JSON response format
- 🚀 **Fast Performance**: Built on Gin framework for high performance
- 🧪 **In-Memory Storage**: Quick prototyping without database setup

---

## Architecture

### System Architecture

```
┌─────────────────────────────────────────────────────────┐
│                     Client Application                   │
└────────────────────┬────────────────────────────────────┘
                     │ HTTP/JSON
                     ▼
┌─────────────────────────────────────────────────────────┐
│                   Gin HTTP Router                        │
│  ┌──────────┬──────────┬──────────┬──────────┬────────┐ │
│  │    GET   │   POST   │   GET    │   PUT    │ DELETE │ │
│  │    /     │  /tours  │ /tours   │ /tours   │/tours  │ │
│  │          │          │  /:id    │  /:id    │ /:id   │ │
│  └────┬─────┴─────┬────┴─────┬────┴─────┬────┴───┬────┘ │
└───────┼─────────────┼─────────┼─────────┼────────┼──────┘
        │             │         │         │        │
        ▼             ▼         ▼         ▼        ▼
┌─────────────────────────────────────────────────────────┐
│              Business Logic Handlers                     │
│  ┌──────────┬──────────┬──────────┬──────────┬────────┐ │
│  │homePage  │getTours  │getTourBy│updateTour│delete  │ │
│  │          │          │ID       │         │Tour    │ │
│  └──────────┴──────────┴──────────┴──────────┴────────┘ │
└────────────────────┬────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────┐
│               In-Memory Data Store                       │
│              ┌────────────────────────┐                  │
│              │ []Tour (Tour Slice)    │                  │
│              │ - Sundarbans Tour      │                  │
│              │ - Bandarban Trek       │                  │
│              └────────────────────────┘                  │
└─────────────────────────────────────────────────────────┘
```

### Data Flow

1. **Request**: Client sends HTTP request to API endpoint
2. **Routing**: Gin router routes request to appropriate handler
3. **Validation**: Input data is validated (if required)
4. **Processing**: Handler processes request and interacts with data store
5. **Response**: HTTP response with appropriate status code and data

---

## Tech Stack

| Component | Technology | Version |
|-----------|-----------|---------|
| **Language** | Go | 1.25.5 |
| **Web Framework** | Gin | 1.11.0 |
| **JSON Library** | Sonic | 1.14.0 |
| **Validation** | go-playground/validator | 10.27.0 |

### Why This Stack?

- **Go**: High performance, excellent concurrency, strong typing
- **Gin**: Minimalist, fast HTTP router with middleware support
- **Sonic**: High-performance JSON serialization
- **Validator**: Industry-standard input validation

---

## Prerequisites

### Required Software

- **Go**: Version 1.25.5 or higher
  - Download: https://golang.org/dl/
  - Verify installation: `go version`

### System Requirements

- **OS**: Windows, Linux, or macOS
- **Memory**: Minimum 512 MB RAM
- **Disk Space**: 100 MB free space
- **Network**: Port 8080 must be available

---

## Setup Instructions

### 1. Clone or Download the Project

```bash
# If using git
git clone <repository-url>
cd hello-go
```

### 2. Install Dependencies

The project uses Go modules for dependency management. Dependencies will be automatically downloaded when you build or run the project.

```bash
# Download dependencies
go mod download

# Verify dependencies
go mod verify
```

### 3. Run the Application

```bash
# Run the server
go run main.go
```

The server will start on `http://localhost:8080`

### 4. Verify Installation

Open your browser or use curl to test:

```bash
curl http://localhost:8080/
```

Expected response:
```json
{
  "message": "🏝️ Welcome to PH Tour Management API!",
  "status": "success",
  "routes": {
    "get_all_tours": "GET    /tours",
    "get_tour_by_id": "GET    /tours/:id",
    "create_tour": "POST   /tours",
    "update_tour": "PUT    /tours/:id",
    "delete_tour": "DELETE /tours/:id"
  }
}
```

---

## API Documentation

### Base URL

```
http://localhost:8080
```

### Response Format

All API responses follow this structure:

**Success Response:**
```json
{
  "field": "value"
}
```

**Error Response:**
```json
{
  "error": "Error message description"
}
```

---

### Endpoints

#### 1. Get API Overview

Get information about available endpoints.

**Endpoint:** `GET /`

**Response Codes:**
- `200 OK`: Successful

**Example Request:**
```bash
curl -X GET http://localhost:8080/
```

**Example Response:**
```json
{
  "message": "🏝️ Welcome to PH Tour Management API!",
  "status": "success",
  "routes": {
    "get_all_tours": "GET    /tours",
    "get_tour_by_id": "GET    /tours/:id",
    "create_tour": "POST   /tours",
    "update_tour": "PUT    /tours/:id",
    "delete_tour": "DELETE /tours/:id"
  }
}
```

---

#### 2. Get All Tours

Retrieve a list of all available tours.

**Endpoint:** `GET /tours`

**Response Codes:**
- `200 OK`: Successful

**Example Request:**
```bash
curl -X GET http://localhost:8080/tours
```

**Example Response:**
```json
[
  {
    "id": 1,
    "title": "Sundarbans Tour",
    "location": "Khulna",
    "price": 7000,
    "description": "Mangrove forest adventure"
  },
  {
    "id": 2,
    "title": "Bandarban Trek",
    "location": "Bandarban",
    "price": 6000,
    "description": "Hill track journey"
  }
]
```

---

#### 3. Get Tour by ID

Retrieve a specific tour by its ID.

**Endpoint:** `GET /tours/:id`

**URL Parameters:**
- `id` (required): Tour ID (integer)

**Response Codes:**
- `200 OK`: Tour found
- `400 Bad Request`: Invalid ID format
- `404 Not Found`: Tour not found

**Example Request:**
```bash
curl -X GET http://localhost:8080/tours/1
```

**Success Response (200 OK):**
```json
{
  "id": 1,
  "title": "Sundarbans Tour",
  "location": "Khulna",
  "price": 7000,
  "description": "Mangrove forest adventure"
}
```

**Error Response (400 Bad Request):**
```json
{
  "error": "Invalid ID"
}
```

**Error Response (404 Not Found):**
```json
{
  "error": "Tour not found"
}
```

---

#### 4. Create Tour

Create a new tour package.

**Endpoint:** `POST /tours`

**Request Body:**
```json
{
  "title": "string (required)",
  "location": "string (required)",
  "price": "number (required)",
  "description": "string (optional)"
}
```

**Field Descriptions:**
- `title`: Tour name (required, string)
- `location`: Tour destination (required, string)
- `price`: Tour price in local currency (required, integer)
- `description`: Tour details (optional, string)

**Response Codes:**
- `201 Created`: Tour created successfully
- `400 Bad Request`: Invalid input or validation error

**Example Request:**
```bash
curl -X POST http://localhost:8080/tours \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Cox's Bazar Beach Tour",
    "location": "Cox's Bazar",
    "price": 8500,
    "description": "World's longest sea beach experience"
  }'
```

**Success Response (201 Created):**
```json
{
  "id": 3,
  "title": "Cox's Bazar Beach Tour",
  "location": "Cox's Bazar",
  "price": 8500,
  "description": "World's longest sea beach experience"
}
```

**Error Response (400 Bad Request):**
```json
{
  "error": "Key: 'Tour.Title' Error:Field validation for 'Title' failed on the 'required' tag"
}
```

---

#### 5. Update Tour

Update an existing tour by ID.

**Endpoint:** `PUT /tours/:id`

**URL Parameters:**
- `id` (required): Tour ID (integer)

**Request Body:**
```json
{
  "title": "string (required)",
  "location": "string (required)",
  "price": "number (required)",
  "description": "string (optional)"
}
```

**Response Codes:**
- `200 OK`: Tour updated successfully
- `400 Bad Request`: Invalid input or validation error
- `404 Not Found`: Tour not found

**Example Request:**
```bash
curl -X PUT http://localhost:8080/tours/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Sundarbans Adventure Tour",
    "location": "Khulna",
    "price": 8000,
    "description": "Enhanced mangrove forest experience"
  }'
```

**Success Response (200 OK):**
```json
{
  "id": 1,
  "title": "Sundarbans Adventure Tour",
  "location": "Khulna",
  "price": 8000,
  "description": "Enhanced mangrove forest experience"
}
```

**Error Response (404 Not Found):**
```json
{
  "error": "Tour not found"
}
```

---

#### 6. Delete Tour

Delete a tour by ID.

**Endpoint:** `DELETE /tours/:id`

**URL Parameters:**
- `id` (required): Tour ID (integer)

**Response Codes:**
- `200 OK`: Tour deleted successfully
- `400 Bad Request`: Invalid ID format
- `404 Not Found`: Tour not found

**Example Request:**
```bash
curl -X DELETE http://localhost:8080/tours/3
```

**Success Response (200 OK):**
```json
{
  "message": "Tour deleted successfully"
}
```

**Error Response (404 Not Found):**
```json
{
  "error": "Tour not found"
}
```

---

## Code Structure

### Project Layout

```
hello-go/
├── main.go          # Main application entry point
├── go.mod           # Go module definition
├── go.sum           # Dependency checksums
└── README.md        # This documentation file
```

### File Descriptions

#### `main.go`

The main application file containing:
- **Data Model**: `Tour` struct definition
- **In-Memory Storage**: `tours` slice and `currentID` counter
- **Handler Functions**: All endpoint handlers
- **Main Function**: Router setup and server initialization

**Key Components:**

```go
// Tour Model (Lines 11-17)
type Tour struct {
    ID          int    `json:"id"`
    Title       string `json:"title" binding:"required"`
    Location    string `json:"location" binding:"required"`
    Price       int    `json:"price" binding:"required"`
    Description string `json:"description"`
}
```

**Struct Tags Explained:**
- `json:"field"`: Maps struct field to JSON key
- `binding:"required"`: Enforces validation on the field

**Handler Functions:**
- `homePage()` (Lines 46-58): Returns API overview
- `getTours()` (Lines 61-63): Returns all tours
- `createTour()` (Lines 66-79): Creates new tour
- `getTourByID()` (Lines 82-98): Returns specific tour
- `updateTour()` (Lines 101-125): Updates existing tour
- `deleteTour()` (Lines 128-145): Deletes tour

#### `go.mod`

Defines module dependencies and Go version:

```go
module hello-go

go 1.25.5

require (
    github.com/gin-gonic/gin v1.11.0
    // ... other dependencies
)
```

#### `go.sum`

Contains cryptographic checksums for dependency verification.

---

## Configuration

### Environment Variables

Currently, the application uses hardcoded configuration. Future versions may support environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | 8080 | Server port |
| `GIN_MODE` | debug | Gin mode (debug/release) |

### Port Configuration

To change the default port (8080), modify line 42 in `main.go`:

```go
r.Run(":3000")  // Change port to 3000
```

---

## Dependencies

### Direct Dependencies

| Package | Version | Purpose |
|---------|---------|---------|
| `github.com/gin-gonic/gin` | v1.11.0 | HTTP web framework |
| `github.com/go-playground/validator/v10` | v10.27.0 | Input validation |

### Indirect Dependencies

The project includes several indirect dependencies for:
- JSON serialization (sonic, json-iterator)
- Cryptographic functions (golang.org/x/crypto)
- Network utilities (golang.org/x/net)
- Testing utilities (go.uber.org/mock)

**Note:** All dependencies are automatically managed by Go modules.

---

## Testing

### Manual Testing

Use the provided curl examples in the API documentation section to test each endpoint.

### Testing Checklist

- [ ] Root endpoint returns API overview
- [ ] Get all tours returns array of tours
- [ ] Get specific tour by ID returns correct tour
- [ ] Get non-existent tour returns 404
- [ ] Create tour with valid data returns 201
- [ ] Create tour without required fields returns 400
- [ ] Update existing tour returns 200
- [ ] Update non-existent tour returns 404
- [ ] Delete existing tour returns 200
- [ ] Delete non-existent tour returns 404

### Automated Testing (Future Enhancement)

To add automated testing, create a `main_test.go` file:

```go
package main

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestHomePage(t *testing.T) {
    req, _ := http.NewRequest("GET", "/", nil)
    w := httptest.NewRecorder()
    r := setupRouter()
    r.ServeHTTP(w, req)

    if w.Code != http.StatusOK {
        t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
    }
}
```

---

## Deployment

### Local Deployment

```bash
# Build executable
go build -o tour-api main.go

# Run executable
./tour-api
```

### Production Considerations

Before deploying to production, consider:

1. **Database Integration**: Replace in-memory storage with PostgreSQL, MySQL, or MongoDB
2. **Authentication**: Add JWT or OAuth2 authentication
3. **Logging**: Implement structured logging (e.g., logrus, zap)
4. **Configuration Management**: Use environment variables or config files
5. **Error Handling**: Implement proper error handling middleware
6. **Rate Limiting**: Add rate limiting to prevent abuse
7. **CORS**: Configure CORS for cross-origin requests
8. **HTTPS**: Enable TLS/SSL for secure communication

### Docker Deployment

Create a `Dockerfile`:

```dockerfile
FROM golang:1.25.5-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o tour-api main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/tour-api .
EXPOSE 8080
CMD ["./tour-api"]
```

Build and run:
```bash
docker build -t tour-api .
docker run -p 8080:8080 tour-api
```

### Cloud Deployment

Deploy to cloud platforms like:
- **Google Cloud Run**: Container-based deployment
- **AWS ECS/EC2**: Container or VM deployment
- **Heroku**: Platform-as-a-Service
- **DigitalOcean App Platform**: Managed deployment

---

## Troubleshooting

### Common Issues

#### 1. Port Already in Use

**Error:** `bind: address already in use`

**Solution:**
- Change the port in `main.go` line 42
- Or kill the process using port 8080:
  ```bash
  # Windows
  netstat -ano | findstr :8080
  taskkill /PID <PID> /F

  # Linux/Mac
  lsof -i :8080
  kill -9 <PID>
  ```

#### 2. Module Dependency Issues

**Error:** `go: cannot find main module`

**Solution:**
```bash
go mod init hello-go
go mod tidy
```

#### 3. Connection Refused

**Error:** `Connection refused` when making API calls

**Solution:**
- Verify the server is running: `go run main.go`
- Check the correct port: `http://localhost:8080`
- Ensure firewall allows connections

#### 4. JSON Validation Errors

**Error:** `"error": "Key: 'Tour.Title' Error:Field validation..."`

**Solution:**
- Ensure all required fields (`title`, `location`, `price`) are included
- Check field names are properly capitalized in JSON
- Verify Content-Type header is `application/json`

#### 5. Invalid ID Format

**Error:** `"error": "Invalid ID"`

**Solution:**
- Ensure ID is a number, not a string
- Use correct endpoint format: `/tours/1` not `/tours/one`

---

## Contributing

### Contribution Guidelines

We welcome contributions! Please follow these guidelines:

#### 1. Code Style

- Follow Go's standard formatting: `gofmt -s -w .`
- Use meaningful variable and function names
- Add comments for complex logic
- Keep functions small and focused

#### 2. Commit Messages

Use conventional commits:

```
feat: add user authentication
fix: resolve ID parsing error
docs: update API documentation
refactor: improve error handling
test: add unit tests for tour handlers
```

#### 3. Pull Request Process

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/amazing-feature`
3. Make your changes
4. Write/update tests
5. Commit your changes
6. Push to the branch: `git push origin feature/amazing-feature`
7. Open a pull request

#### 4. Code Review

- All code must be reviewed before merging
- Address all review comments
- Ensure CI/CD checks pass

---

## Version History

### Changelog

All notable changes will be documented in this section.

#### [Unreleased]

### [1.0.0] - 2026-01-05

#### Added
- ✅ Initial project setup with Go modules
- ✅ Tour data model with validation
- ✅ CRUD API endpoints
  - GET `/` - API overview
  - GET `/tours` - Get all tours
  - GET `/tours/:id` - Get tour by ID
  - POST `/tours` - Create new tour
  - PUT `/tours/:id` - Update tour
  - DELETE `/tours/:id` - Delete tour
- ✅ In-memory data storage with sample tours
- ✅ Input validation using struct tags
- ✅ JSON request/response handling
- ✅ Comprehensive documentation

#### Technical Details
- Go version: 1.25.5
- Gin framework: v1.11.0
- Server port: 8080
- Sample data: 2 pre-loaded tours

---

## License

This project is provided as-is for educational and development purposes.

---

## Support

For issues, questions, or suggestions:

1. Check the [Troubleshooting](#troubleshooting) section
2. Review the [API Documentation](#api-documentation)
3. Open an issue in the repository

---

## Future Enhancements

Planned features for future versions:

- 🔄 **Database Integration**: PostgreSQL/MySQL support
- 🔐 **Authentication**: JWT token-based auth
- 📝 **Advanced Filtering**: Search and filter tours
- 📊 **Pagination**: Large dataset handling
- 📈 **Rate Limiting**: API abuse prevention
- 🧪 **Unit Tests**: Comprehensive test coverage
- 📝 **Swagger/OpenAPI**: Interactive API documentation
- 🚀 **CI/CD Pipeline**: Automated testing and deployment

---

## Acknowledgments

- Built with [Gin](https://gin-gonic.com/) web framework
- Inspired by modern REST API design principles
- Developed for learning and demonstration purposes

---

**Last Updated:** January 5, 2026
**Version:** 1.0.0
