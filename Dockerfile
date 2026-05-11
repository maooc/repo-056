FROM postgres:15-bookworm

ENV DEBIAN_FRONTEND=noninteractive
ENV GOPATH=/go
ENV PATH=$PATH:/usr/local/go/bin:$GOPATH/bin
ENV GOLANG_VERSION=1.23.1

RUN apt-get update && apt-get install -y --no-install-recommends \
    wget \
    git \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

RUN wget -q https://go.dev/dl/go${GOLANG_VERSION}.linux-amd64.tar.gz \
    && tar -C /usr/local -xzf go${GOLANG_VERSION}.linux-amd64.tar.gz \
    && rm go${GOLANG_VERSION}.linux-amd64.tar.gz

RUN go version

ENV PGUSER=postgres
ENV PGDATA=/var/lib/postgresql/15/main
ENV POSTGRES_USER=postgres
ENV POSTGRES_PASSWORD=postgres
ENV POSTGRES_DB=config_center

ENV PORT=8080
ENV DB_HOST=localhost
ENV DB_PORT=5432
ENV DB_USER=postgres
ENV DB_PASSWORD=postgres
ENV DB_NAME=config_center
ENV JWT_SECRET=your-super-secret-jwt-key-change-in-production
ENV RUN_MIGRATIONS=true
ENV RUN_SEED=true

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

RUN git init && \
    git config user.email "docker@example.com" && \
    git config user.name "Docker" && \
    git add -A && \
    git commit -m "Initial baseline"

RUN echo '#!/bin/bash' > /start.sh && \
    echo 'set -e' >> /start.sh && \
    echo '' >> /start.sh && \
    echo 'PGDATA=/var/lib/postgresql/15/main' >> /start.sh && \
    echo 'PGUSER=postgres' >> /start.sh && \
    echo '' >> /start.sh && \
    echo 'if [ ! -d "$PGDATA/base" ]; then' >> /start.sh && \
    echo '    echo "Initializing PostgreSQL data directory..."' >> /start.sh && \
    echo '    mkdir -p "$PGDATA"' >> /start.sh && \
    echo '    chown -R postgres:postgres "$PGDATA"' >> /start.sh && \
    echo '    chmod 700 "$PGDATA"' >> /start.sh && \
    echo '    su - postgres -c "/usr/lib/postgresql/15/bin/initdb -D $PGDATA"' >> /start.sh && \
    echo '' >> /start.sh && \
    echo '    echo "Configuring PostgreSQL..."' >> /start.sh && \
    echo '    echo "host all all 0.0.0.0/0 trust" >> $PGDATA/pg_hba.conf' >> /start.sh && \
    echo '    echo "local all all trust" >> $PGDATA/pg_hba.conf' >> /start.sh && \
    echo '    echo "listen_addresses = '\''*'\''" >> $PGDATA/postgresql.conf' >> /start.sh && \
    echo 'fi' >> /start.sh && \
    echo '' >> /start.sh && \
    echo 'mkdir -p /var/log/postgresql' >> /start.sh && \
    echo 'chown postgres:postgres /var/log/postgresql' >> /start.sh && \
    echo '' >> /start.sh && \
    echo 'echo "Starting PostgreSQL..."' >> /start.sh && \
    echo 'su - postgres -c "/usr/lib/postgresql/15/bin/pg_ctl -D $PGDATA -l /var/log/postgresql/postgresql.log start"' >> /start.sh && \
    echo '' >> /start.sh && \
    echo 'for i in {1..30}; do' >> /start.sh && \
    echo '    if su - postgres -c "/usr/lib/postgresql/15/bin/pg_isready -h localhost -p 5432" > /dev/null 2>&1; then' >> /start.sh && \
    echo '        echo "PostgreSQL is ready"' >> /start.sh && \
    echo '        break' >> /start.sh && \
    echo '    fi' >> /start.sh && \
    echo '    echo "Waiting for PostgreSQL... $i/30"' >> /start.sh && \
    echo '    sleep 1' >> /start.sh && \
    echo 'done' >> /start.sh && \
    echo '' >> /start.sh && \
    echo 'echo "Creating database config_center if not exists..."' >> /start.sh && \
    echo 'su - postgres -c "psql -c \"SELECT 1 FROM pg_database WHERE datname = '\''config_center'\''\"" | grep -q 1 || su - postgres -c "psql -c \"CREATE DATABASE config_center;\""' >> /start.sh && \
    echo '' >> /start.sh && \
    echo 'echo "Setting postgres password..."' >> /start.sh && \
    echo 'su - postgres -c "psql -c \"ALTER USER postgres WITH PASSWORD '\''postgres'\'';\""' >> /start.sh && \
    echo '' >> /start.sh && \
    echo 'cd /app' >> /start.sh && \
    echo './main' >> /start.sh && \
    chmod +x /start.sh

EXPOSE 8080

CMD ["/start.sh"]
