#!/bin/bash

set -e

echo "🚀 Setting up Laundryku Backend..."

if [ ! -f .env ]; then
    echo "📝 Creating .env file..."
    cp .env.example .env
    echo "✓ .env file created. Please update with your configuration."
fi

if [ ! -d secrets ]; then
    echo "🔐 Generating JWT keys..."
    mkdir -p secrets
    openssl genrsa -out secrets/jwt_private.pem 2048
    openssl rsa -in secrets/jwt_private.pem -pubout -out secrets/jwt_public.pem
    echo "✓ JWT keys generated"
fi

echo "📦 Installing Go dependencies..."
go mod download
go mod tidy

echo "🐳 Starting Docker containers..."
docker-compose up -d postgres

echo "⏳ Waiting for PostgreSQL to be ready..."
sleep 5

echo "🗄️  Running database migrations..."
for file in migrations/*.sql; do
    echo "  Executing $(basename $file)..."
    PGPASSWORD=laundryku_password_dev psql -h localhost -U laundryku_app -d laundryku -f "$file" 2>/dev/null || true
done

echo ""
echo "✅ Setup complete!"
echo ""
echo "To start the server:"
echo "  make run"
echo ""
echo "Or with Docker:"
echo "  docker-compose up -d"
echo ""
