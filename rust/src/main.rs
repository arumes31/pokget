mod app;
mod auth;
mod config;
mod handlers;
mod service;
mod csrf;
mod gotmpl;
mod securecookie;
mod log;
mod models;
mod web;
mod db;
mod routes;
mod session;
mod catalog;
mod catalog_workers;

use std::time::UNIX_EPOCH;

/// Same rule as the Go app: the tailwind.css mtime, else "1".
fn build_version(static_dir: &str) -> String {
    std::fs::metadata(format!("{static_dir}/css/tailwind.css"))
        .and_then(|m| m.modified())
        .ok()
        .and_then(|t| t.duration_since(UNIX_EPOCH).ok())
        .map(|d| d.as_secs().to_string())
        .unwrap_or_else(|| "1".into())
}

#[tokio::main]
async fn main() {
    let cfg = config::Config::load().unwrap_or_else(|e| {
        eprintln!("{e}");
        std::process::exit(1)
    });
    log::init(&cfg.log_format, cfg.debug);
    let db = db::pool(&cfg).unwrap_or_else(|e| {
        eprintln!("{e}");
        std::process::exit(1)
    });
    let templates = gotmpl::Templates::load_dir("templates").unwrap_or_else(|e| {
        log::error("Failed to parse templates", &[("error", &e.to_string())]);
        std::process::exit(1)
    });
    let state = std::sync::Arc::new(app::Inner::new(cfg.clone(), Some(db), templates, build_version("static"), "static".into()));
    let listener = tokio::net::TcpListener::bind(format!("0.0.0.0:{}", cfg.app_port)).await.expect("bind");
    log::log(log::Level::Info, "Server starting", &[("port", &cfg.app_port)]);
    axum::serve(listener, routes::router(state).into_make_service_with_connect_info::<std::net::SocketAddr>()).await.expect("serve");
}

#[cfg(test)]
mod tests;
