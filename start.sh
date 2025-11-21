#!/bin/bash

echo "Starting RabbitMQ..."
pkill -9 beam.smp 2>/dev/null
pkill -9 epmd 2>/dev/null
sleep 2

export RABBITMQ_NODE_PORT=5672
export RABBITMQ_NODENAME=rabbit
export RABBITMQ_LOG_BASE=/tmp/rabbitmq
export RABBITMQ_MNESIA_BASE=/tmp/rabbitmq-mnesia
mkdir -p /tmp/rabbitmq /tmp/rabbitmq-mnesia

rabbitmq-server -detached 2>&1 | tee /tmp/rabbitmq-start.log &

echo "Waiting for RabbitMQ to start..."
RABBITMQ_READY=false
for i in {1..60}; do
    if rabbitmqctl status >/dev/null 2>&1; then
        echo "RabbitMQ is running!"
        RABBITMQ_READY=true
        break
    fi
    echo "Waiting... ($i/60)"
    sleep 2
done

if [ "$RABBITMQ_READY" = false ]; then
    echo "WARNING: RabbitMQ may not be fully ready, but continuing anyway..."
    echo "The application will retry connecting to RabbitMQ..."
fi

export RABBITMQ_URL="amqp://guest:guest@localhost:5672/"
export PORT=5000

echo "Building application..."
go build -o bin/server ./cmd/server

echo "Starting DelayedNotifier server..."
./bin/server
