#!/bin/bash

# Check if oha is installed
if ! command -v oha &> /dev/null; then
    echo "oha is not installed. Installing..."
    if [[ "$OSTYPE" == "darwin"* ]]; then
        brew install oha
    elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
        cargo install oha
    else
        echo "Please install oha manually from https://github.com/hatoo/oha"
        exit 1
    fi
fi

echo "Starting load test..."
echo ""

# Test /api/products
echo "Testing localhost:8888/api/products..."
oha -z 10s -q 50 http://localhost:8888/api/products

echo ""
echo "---"
echo ""

# Test /api/users
echo "Testing localhost:8888/api/users..."
oha -z 120s -q 10 http://localhost:8888/api/users


# Test /api/characters
echo "Testing localhost:8889/api/rickAndMorty/characters..."
oha -z 5s -q 5 http://localhost:8889/api/characters

# Test /api/characters
echo "Testing localhost:8889/api/rickAndMorty/episodes..."
oha -z 120s -q 10 http://localhost:8889/api/test

echo ""
echo "Load test completed!"

