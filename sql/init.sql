CREATE DATABASE IF NOT EXISTS gomall
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_0900_ai_ci;

USE gomall;

SET SESSION time_zone="+00:00";

CREATE USER 'gomall_app'@'127.0.0.1'
IDENTIFIED BY '021023';

GRANT SELECT ON gomall.products
TO 'gomall_app'@'127.0.0.1';