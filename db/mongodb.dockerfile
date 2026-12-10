FROM mongo:7.0

ENV MONGO_INITDB_ROOT_USERNAME=root
ENV MONGO_INITDB_ROOT_PASSWORD=admin

# Seed scripts: run once, on first start with an empty data volume
COPY db/seed/ /docker-entrypoint-initdb.d/

EXPOSE 27017

HEALTHCHECK --interval=10s --timeout=5s --start-period=5s --retries=3 \
    CMD mongosh --eval "db.adminCommand('ping')" || exit 1
