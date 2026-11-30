# Notes API

A Go API project for learning user authentication and note creation, using GORM for data persistence.

## Features

- User login and authentication.
- API endpoints for creating notes.
- GORM-based database access.

## Request flow

The API handles HTTP requests, authenticates users where required, and uses GORM to persist application data.

```text
HTTP request
  → Router and authentication middleware
  → Handler
  → Application logic
  → GORM
  → Configured database
