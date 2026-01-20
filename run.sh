#!/bin/bash

docker stack rm travel-journal 2>/dev/null || true
sleep 10

docker swarm init 2>/dev/null || true

docker stack deploy -c docker-stack.yml travel-journal

MYSQL_CONTAINER=""
while [ -z "$MYSQL_CONTAINER" ]; do
  MYSQL_CONTAINER=$(docker ps --filter "name=travel-journal_mysql" --filter "status=running" --format "{{.ID}}" | head -n 1)
  sleep 2
done

until docker exec -i $MYSQL_CONTAINER mysql -u user -ppassword -e "SELECT 1" >/dev/null 2>&1; do
  sleep 3
done

docker exec -i $MYSQL_CONTAINER mysql -u user -ppassword travel_journal < init.sql

docker exec -i $MYSQL_CONTAINER mysql -u user -ppassword travel_journal -e "SHOW TABLES;"
docker stack services travel-journal