# Event Registration & Ticketing API

## Tech Stack
- Go
- Gin
- PostgreSQL
- GORM

## Features
- Create events
- Register users
- Prevent overbooking
- Transaction-safe booking

## Run Project

```bash
go mod tidy
go run cmd/main.go

API Endpoints

POST /events
GET /events
POST /events/:id/register

Concurrency Handling

Uses PostgreSQL row-level locking (SELECT FOR UPDATE)
inside a transaction to prevent race conditions.


---
