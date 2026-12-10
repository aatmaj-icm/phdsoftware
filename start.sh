#!/bin/sh
cd "$(dirname "$0")" || exit 1
echo "Starting the PhD registry. The first start can take several minutes."
echo "When the text slows down, open http://localhost:3000 in your browser."
echo "Sign in with admin@phd.local and password Admin@123"
echo "To stop the app, press Ctrl+C in this window."
exec docker compose up --build
