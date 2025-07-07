#!/bin/bash

# Путь к бинарнику внутри папки vcipher
cd vchip || exit 1
go build -o vcipher || { echo "Build failed"; exit 1; }
echo "Running vcipher..."
./vcipher

