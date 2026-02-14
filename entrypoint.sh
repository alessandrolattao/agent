#!/bin/sh
set -e

# Seed database if it doesn't exist
if [ ! -f "data/agent.db" ]; then
    echo "Database not found, seeding..."
    ./seed
fi

# Start server
exec ./server
