//! Postgres pool; mirrors internal/db Connect (sslmode check, 5 s connect timeout, application_name).
use crate::config::Config;
use sqlx::postgres::{PgConnectOptions, PgPool, PgPoolOptions, PgSslMode};
use std::time::Duration;

pub fn ssl_mode(mode: &str) -> Result<PgSslMode, String> {
    mode.parse().map_err(|_| format!("unsupported DB_SSLMODE {mode:?}"))
}

pub fn pool(cfg: &Config) -> Result<PgPool, String> {
    let port = cfg.db_port.parse().map_err(|_| format!("invalid DB_PORT {:?}", cfg.db_port))?;
    let opts = PgConnectOptions::new()
        .host(&cfg.db_host)
        .port(port)
        .username(&cfg.db_user)
        .password(&cfg.db_password)
        .database(&cfg.db_name)
        .ssl_mode(ssl_mode(&cfg.db_sslmode)?)
        .application_name("rcard");
    // Same limits as internal/db; acquire may wait up to the 10 s readiness ping.
    Ok(PgPoolOptions::new()
        .max_connections(40)
        .min_connections(0)
        .max_lifetime(Duration::from_secs(30 * 60))
        .idle_timeout(Duration::from_secs(5 * 60))
        .acquire_timeout(Duration::from_secs(10))
        .connect_lazy_with(opts))
}
