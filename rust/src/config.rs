//! Environment configuration; same variables and defaults as internal/config (Go).
use std::{env, str::FromStr};

#[derive(Debug, Clone)]
#[allow(dead_code)] // fields are used as later milestones port their consumers
pub struct Config {
    pub app_port: String,
    pub debug: bool,
    pub log_format: String,
    pub secure_cookies: bool,
    pub write_timeout: u64,
    pub db_host: String,
    pub db_port: String,
    pub db_user: String,
    pub db_password: String,
    pub db_name: String,
    pub db_sslmode: String,
    pub migrations_path: String,
    pub session_key: String,
}

fn required(name: &str) -> Result<String, String> {
    match env::var(name) {
        Ok(v) if !v.is_empty() => Ok(v),
        _ => Err(format!("config error: {name} is required")),
    }
}

fn or<T: FromStr>(name: &str, default: T) -> Result<T, String> {
    match env::var(name) {
        Ok(v) if !v.is_empty() => v.parse().map_err(|_| format!("config error: invalid {name}={v:?}")),
        _ => Ok(default),
    }
}

impl Config {
    pub fn load() -> Result<Self, String> {
        Ok(Config {
            app_port: or("APP_PORT", "18066".to_string())?,
            debug: or("DEBUG", false)?,
            log_format: or("LOG_FORMAT", "text".to_string())?,
            secure_cookies: or("SECURE_COOKIES", true)?,
            write_timeout: or("WRITE_TIMEOUT", 120)?,
            db_host: required("DB_HOST")?,
            db_port: required("DB_PORT")?,
            db_user: required("DB_USER")?,
            db_password: required("DB_PASSWORD")?,
            db_name: required("DB_NAME")?,
            db_sslmode: or("DB_SSLMODE", "prefer".to_string())?,
            migrations_path: or("MIGRATIONS_PATH", "migrations".to_string())?,
            session_key: required("SESSION_KEY")?,
        })
    }
}
