#!/bin/bash
cd /Users/tdeshane/rabbit-player-service
git init
git config user.name "ToddLLM"
git config user.email "todd.deshane@gmail.com"
git add .
git commit -m "Player Service: Authentication in Go

- User registration with bcrypt (cost=12)
- Login with JWT access + refresh tokens
- Token validation middleware
- Profile CRUD operations
- PostgreSQL for user storage (pgx driver)
- Auto schema initialization
- Gorilla Mux router
- CORS support
- Graceful shutdown
- Docker support
- Tests

Technology choice: Go for best-in-class HTTP/REST, JWT handling,
fast PostgreSQL driver (pgx), single binary deployment, and
excellent concurrency for handling thousands of auth requests."

gh repo create toddllm/rabbit-player-service --public --description "RABBIT Player Service - Authentication and user management in Go" --source=. --remote=origin --push
