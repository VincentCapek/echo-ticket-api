# Echo Support Tickets API

A simple REST API built with Go and Echo to manage support tickets.

This project demonstrates how to build a clean and flexible API with:

- Echo routing and middleware
- JSON binding
- Request validation
- Centralized error handling
- In-memory storage
- Basic filtering with query parameters

## Features

- Create a ticket
- List all tickets
- Get a ticket by ID
- Update a ticket
- Update only the ticket status
- Delete a ticket
- Filter tickets by status and priority
- Health check endpoint

## Tech Stack

- Go
- Echo
- go-playground/validator

## Project Structure

echo-ticket-api/
├── main.go
├── go.mod
└── internal/
├── handlers/
│ └── ticket_handler.go
├── models/
│ └── ticket.go
├── store/
│ └── memory_store.go
└── validator/
└── custom_validator.go

## Installation

1. Clone the repository
2. Move into the project folder
3. Install dependencies
4. Run the server

Commands:

    go mod tidy
    go run .

The API will start on:

    http://localhost:8080

## Available Endpoints

Method Endpoint Description
GET /health Check API status
GET /tickets List all tickets
GET /tickets/:id Get a ticket by ID
POST /tickets Create a new ticket
PUT /tickets/:id Update a ticket
PATCH /tickets/:id/status Update ticket status only
DELETE /tickets/:id Delete a ticket

## Query Parameters

You can filter tickets with:

- status
- priority

Examples:

    GET /tickets?status=open
    GET /tickets?priority=high
    GET /tickets?status=in_progress&priority=medium

## Ticket Model

A ticket contains:

- id
- title
- description
- status
- priority
- assignee
- created_at
- updated_at

## Validation Rules

### CreateTicketInput / UpdateTicketInput

- title: required, min 3, max 120
- description: required, min 10, max 1000
- status: required, one of open, in_progress, closed
- priority: required, one of low, medium, high
- assignee: optional, max 80

### UpdateStatusInput

- status: required, one of open, in_progress, closed

## Example Requests

### Health Check

    curl -X GET http://localhost:8080/health

### List All Tickets

    curl -X GET http://localhost:8080/tickets

### List Tickets by Status

    curl -X GET "http://localhost:8080/tickets?status=open"

### List Tickets by Priority

    curl -X GET "http://localhost:8080/tickets?priority=high"

### Get Ticket by ID

    curl -X GET http://localhost:8080/tickets/1

### Create a Ticket

    curl -X POST http://localhost:8080/tickets \
      -H "Content-Type: application/json" \
      -d '{
        "title": "Login issue on mobile",
        "description": "Users cannot sign in from the mobile app after the latest update.",
        "status": "open",
        "priority": "high",
        "assignee": "Vincent"
      }'

### Update a Ticket

    curl -X PUT http://localhost:8080/tickets/1 \
      -H "Content-Type: application/json" \
      -d '{
        "title": "Login issue on iOS",
        "description": "Users cannot sign in on iOS after version 2.4.1.",
        "status": "in_progress",
        "priority": "high",
        "assignee": "Damien"
      }'

### Update Ticket Status

    curl -X PATCH http://localhost:8080/tickets/1/status \
      -H "Content-Type: application/json" \
      -d '{
        "status": "closed"
      }'

### Delete a Ticket

    curl -X DELETE http://localhost:8080/tickets/1

## Example JSON Payload

    {
      "title": "Login issue on mobile",
      "description": "Users cannot sign in from the mobile app after the latest update.",
      "status": "open",
      "priority": "high",
      "assignee": "Vincent"
    }

## Example Validation Error Response

    {
      "error": "validation failed",
      "details": {
        "title": "this field is required",
        "status": "must be one of: open in_progress closed"
      }
    }

## Example Not Found Response

    {
      "error": "ticket not found"
    }

## Middleware Used

- RequestID
- Logger
- Recover

## Why Echo for This Project

This example highlights why Echo is a strong choice for REST APIs:

- clear and modern routing
- centralized error handling
- easy JSON binding
- pluggable validation
- flexible middleware support
- clean project structure

## Possible Improvements

- Persist data with PostgreSQL or SQLite
- Add pagination
- Add authentication
- Add sorting options
- Add unit tests
- Add Docker support
- Add structured logging

## License

This project is free to use for learning and experimentation.
