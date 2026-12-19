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
    Ok(PgPoolOptions::new().acquire_timeout(Duration::from_secs(5)).connect_lazy_with(opts))
}
