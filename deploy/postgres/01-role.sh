#!/bin/sh
set -eu
# The migration role owns its database but cannot administer the server.
export KHOOJ_DB_PASSWORD="$(cat /run/secrets/database_password)"
psql -X -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname postgres <<'SQL'
\getenv db_password KHOOJ_DB_PASSWORD
CREATE ROLE khooj LOGIN PASSWORD :'db_password' NOSUPERUSER NOCREATEDB NOCREATEROLE;
CREATE DATABASE khooj OWNER khooj;
REVOKE ALL ON DATABASE khooj FROM PUBLIC;
SQL
unset KHOOJ_DB_PASSWORD
