#!/bin/bash
echo "🚀 Starting Activity Tracker..."

if [ ! -f .env ]; then
    cp .env.example .env
    echo "✅ .env file created"
fi

echo "🐳 Starting Docker services..."
docker-compose up -d

echo "⏳ Waiting for services..."
sleep 15

echo "📊 Service status:"
docker-compose ps

echo "🌐 Ready!"
echo "  • API: http://localhost:8081"
echo "  • Web: http://localhost:3000"