#!/bin/bash

set -e

echo "Initializing MySQL..."

mkdir -p /run/mysqld /var/lib/mysql
chown -R mysql:mysql /run/mysqld /var/lib/mysql /var/log/mysql

if [ ! -d "/var/lib/mysql/mysql" ]; then
    echo "Initializing MySQL data directory..."
    chown -R mysql:mysql /var/lib/mysql
    mysql_install_db --user=mysql --datadir=/var/lib/mysql --basedir=/usr
fi

echo "Starting MySQL (temporary)..."
mysqld --user=mysql --datadir=/var/lib/mysql --skip-grant-tables &
MYSQL_PID=$!

echo "Waiting for MySQL to be ready..."
for i in {1..30}; do
    if mysqladmin ping -h localhost --silent 2>/dev/null; then
        echo "MySQL is ready"
        break
    fi
    sleep 1
done

echo "Setting up root password and database..."
mysql -u root <<EOF
FLUSH PRIVILEGES;
ALTER USER 'root'@'localhost' IDENTIFIED WITH mysql_native_password BY 'root';
CREATE DATABASE IF NOT EXISTS errands;
GRANT ALL PRIVILEGES ON errands.* TO 'root'@'localhost';
FLUSH PRIVILEGES;
EOF

echo "MySQL setup complete"
kill $MYSQL_PID
wait $MYSQL_PID

echo "Starting services..."

mysqld --user=mysql --datadir=/var/lib/mysql --bind-address=127.0.0.1 &
for i in {1..10}; do
    if mysqladmin ping -h 127.0.0.1 -P 3306 --silent 2>/dev/null; then
        echo "MySQL is ready"
        break
    fi
    sleep 1
done
echo "MySQL started"

redis-server --daemonize yes
echo "Redis started"

nginx -g 'daemon off;' &
echo "Nginx started"

sleep 3

echo "Starting Go application..."
exec /app/server