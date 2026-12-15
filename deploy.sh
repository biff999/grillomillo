#!/bin/sh
set -e

cd /opt/grillomillo
git pull
docker compose -f docker-compose.prod.yml up -d --build
