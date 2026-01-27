#!/bin/bash
# Setup NATS JetStream Streams für SoftServe

set -e

echo "Setting up NATS JetStream streams..."

# Warte bis NATS bereit ist
echo "Waiting for NATS to be ready..."
sleep 2

# Erstelle den catalog.events Stream
docker exec nats nats stream add catalog-events \
  --subjects="catalog.events" \
  --retention=limits \
  --max-msgs=-1 \
  --max-bytes=-1 \
  --max-age=7d \
  --storage=file \
  --replicas=1 \
  --discard=old \
  --dupe-window=2m \
  --max-msg-size=-1 \
  --allow-rollup \
  --deny-delete \
  --deny-purge=false \
  || echo "Stream 'catalog-events' already exists or failed to create"

echo "✅ NATS streams configured!"

# Zeige Stream Info
docker exec nats nats stream info catalog-events || true
