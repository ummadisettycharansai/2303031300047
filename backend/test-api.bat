@echo off
REM Affordmed Backend API Testing Script for Windows
REM This script tests all API endpoints

setlocal enabledelayedexpansion

set "BASE_URL=http://localhost:8080"
set "TIMEOUT=10"

echo ==================================================
echo Affordmed Backend API - Integration Test Suite
echo ==================================================
echo.

echo Testing: GET /health
curl -s -X GET "%BASE_URL%/health" -H "Content-Type: application/json" | findstr /r ".*"
echo.
echo.

echo Testing: GET /health/live
curl -s -X GET "%BASE_URL%/health/live" -H "Content-Type: application/json" | findstr /r ".*"
echo.
echo.

echo Testing: GET /health/ready
curl -s -X GET "%BASE_URL%/health/ready" -H "Content-Type: application/json" | findstr /r ".*"
echo.
echo.

echo Testing: GET /api/info/version
curl -s -X GET "%BASE_URL%/api/info/version" -H "Content-Type: application/json" | findstr /r ".*"
echo.
echo.

echo Testing: POST /api/v1/auth/register
curl -s -X POST "%BASE_URL%/api/v1/auth/register" ^
    -H "Content-Type: application/json" ^
    -d "{\"email\":\"2303031300047@paruluniversity.ac.in\",\"name\":\"Ummadisetty Charan Sai\",\"roll_no\":\"2303031300047\",\"github\":\"ummadisettycharansai\",\"access_code\":\"cJqaEB\"}" | findstr /r ".*"
echo.
echo.

echo ==================================================
echo Test Suite Complete
echo ==================================================
echo.
echo Note: For full testing with authentication, see test-api.sh or use Postman/Thunder Client
