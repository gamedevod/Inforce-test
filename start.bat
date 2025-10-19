@echo off
echo 🚀 Starting Activity Tracker...

if not exist .env (
    copy .env.example .env
    echo ✅ .env file created
)

echo 🐳 Starting Docker services...
docker-compose up -d

echo ⏳ Waiting for services...
timeout /t 15 /nobreak >nul

echo 📊 Service status:
docker-compose ps

echo 🌐 Ready!
echo   • API: http://localhost:8081
echo   • Web: http://localhost:3000

pause