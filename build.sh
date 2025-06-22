#!/bin/bash

# Build script for MicroServiceNGINX project

set -e

echo "Building MicroServiceNGINX project..."

# Build all services
echo "Building user service..."
docker-compose build user1 user2 user3

echo "Building auth service..."
docker-compose build auth1 auth2 auth3

echo "Building geo service..."
docker-compose build geo1 geo2 geo3

echo "Build completed successfully!"
echo "To start services, run: docker-compose up -d"
