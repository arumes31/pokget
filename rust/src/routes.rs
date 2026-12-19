//! Health and static routes; ports cmd/rcard/health.go and static.go.
use axum::{
    Router,
    extract::{Request, State},
    http::{StatusCode, header},
    response::{IntoResponse, Response},
    routing::get,
};
use serde_json::Value;
use sqlx::PgPool;
use std::time::Duration;
use tower::ServiceExt;
use tower_http::services::{ServeDir, ServeFile};

#[derive(Clone)]
pub struct AppState {
    pub db: Option<PgPool>,
    pub build_version: String,
    pub static_dir: String,
}

pub fn router(state: AppState) -> Router {
    Router::new()
        .route("/health/live", get(|| async { (StatusCode::NO_CONTENT, [(header::CACHE_CONTROL, "no-store")]) }))
        .route("/health/ready", get(ready))
        .route("/sw.js", get(service_worker))
        .route("/static/manifest.json", get(manifest))
        .route("/static/{*path}", get(static_file))
        .fallback(|| async { crate::web::not_found() })
        .with_state(state)
        .layer(axum::middleware::from_fn(crate::web::security_headers))
        .layer(axum::middleware::from_fn(crate::web::request_log))
}

async fn ready(State(s): State<AppState>) -> Response {
    let no_store = [(header::CACHE_CONTROL, "no-store")];
    // Busy pools during catalog syncs made a short timeout flap; compose allows 15 s.
    let ok = match &s.db {
        Some(db) => matches!(tokio::time::timeout(Duration::from_secs(10), sqlx::query("SELECT 1").execute(db)).await, Ok(Ok(_))),
        None => false,
    };
    if ok { (StatusCode::NO_CONTENT, no_store).into_response() } else { (StatusCode::SERVICE_UNAVAILABLE, no_store, "not ready\n").into_response() }
}

async fn service_worker(State(s): State<AppState>, req: Request) -> Response {
    let mut res = ServeFile::new(format!("{}/js/sw.js", s.static_dir)).oneshot(req).await.into_response();
    let h = res.headers_mut();
    h.insert(header::CONTENT_TYPE, "application/javascript; charset=utf-8".parse().unwrap());
    h.insert(header::CACHE_CONTROL, "no-cache".parse().unwrap());
    res
}

async fn static_file(State(s): State<AppState>, req: Request) -> Response {
    // No directory listings.
    if req.uri().path().ends_with('/') {
        return crate::web::not_found();
    }
    let (mut parts, body) = req.into_parts();
    let rest = parts.uri.path_and_query().and_then(|p| p.as_str().strip_prefix("/static")).unwrap_or("/").to_string();
    parts.uri = rest.parse().unwrap_or_default();
    crate::web::go_404(ServeDir::new(&s.static_dir).oneshot(Request::from_parts(parts, body)).await.into_response())
}

async fn manifest(State(s): State<AppState>) -> Response {
    let unavailable = || (StatusCode::INTERNAL_SERVER_ERROR, "manifest unavailable\n").into_response();
    let Ok(raw) = tokio::fs::read(format!("{}/manifest.json", s.static_dir)).await else { return unavailable() };
    let Ok(mut m) = serde_json::from_slice::<Value>(&raw) else { return unavailable() };
    version_manifest_icons(&mut m, &s.build_version);
    (
        [(header::CONTENT_TYPE, "application/manifest+json; charset=utf-8"), (header::CACHE_CONTROL, "no-cache")],
        m.to_string(),
    )
        .into_response()
}

/// Appends ?v=<build> to manifest and shortcut icons so installed apps refresh artwork.
pub fn version_manifest_icons(m: &mut Value, version: &str) {
    let v: String = url::form_urlencoded::byte_serialize(version.as_bytes()).collect();
    let tag = |icons: Option<&mut Value>| {
        for icon in icons.and_then(Value::as_array_mut).into_iter().flatten() {
            if let Some(src) = icon.get("src").and_then(Value::as_str).filter(|s| !s.is_empty() && !s.contains("?v=")) {
                icon["src"] = Value::String(format!("{src}?v={v}"));
            }
        }
    };
    tag(m.get_mut("icons"));
    for sc in m.get_mut("shortcuts").and_then(Value::as_array_mut).into_iter().flatten() {
        tag(sc.get_mut("icons"));
    }
}
