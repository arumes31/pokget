# Harness image: rust-anything + the Go reference app + psql.
# The Go binary is static (CGO_ENABLED=0), so it runs on Debian unchanged.
FROM rcard-go-ref:main AS goref
FROM rust:1
ENV PATH=/usr/local/cargo/bin:$PATH
RUN apt-get update -qq && apt-get install -y -qq postgresql-client curl >/dev/null && rm -rf /var/lib/apt/lists/*
RUN cargo install --quiet --locked rust-anything --version 6.3.0
COPY --from=goref /app /goapp
COPY run-go.sh run-rust.sh replay.sh reset.sh dump.sh record.sh seed.sql inputs.jsonl /harness/
RUN chmod +x /harness/*.sh
