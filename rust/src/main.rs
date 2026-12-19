mod config;
mod db;
mod routes;
mod session;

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
    let db = db::pool(&cfg).unwrap_or_else(|e| {
        eprintln!("{e}");
        std::process::exit(1)
    });
    let state = routes::AppState { db: Some(db), build_version: build_version("static"), static_dir: "static".into() };
    let listener = tokio::net::TcpListener::bind(format!("0.0.0.0:{}", cfg.app_port)).await.expect("bind");
    axum::serve(listener, routes::router(state)).await.expect("serve");
}

#[cfg(test)]
mod tests;
