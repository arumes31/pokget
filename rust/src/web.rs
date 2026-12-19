//! Go net/http behaviours the parity cases depend on: http.Error, the 404 handler,
//! the security headers and the request log middleware.
use crate::log::{Level, go_duration, log};
use axum::{
    body::Body,
    extract::{ConnectInfo, Request},
    http::{HeaderValue, StatusCode, header},
    middleware::Next,
    response::{IntoResponse, Response},
};
use std::{net::SocketAddr, time::Instant};

pub const CSP: &str = "default-src 'self'; script-src 'self' 'unsafe-inline' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; connect-src 'self'; font-src 'self'; worker-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'";

/// Go's http.Error: plain text, nosniff, message plus newline.
pub fn http_error(status: StatusCode, msg: &str) -> Response {
    let mut r = (status, format!("{msg}\n")).into_response();
    let h = r.headers_mut();
    h.insert(header::CONTENT_TYPE, HeaderValue::from_static("text/plain; charset=utf-8"));
    h.insert(header::X_CONTENT_TYPE_OPTIONS, HeaderValue::from_static("nosniff"));
    r
}

pub fn not_found() -> Response {
    http_error(StatusCode::NOT_FOUND, "404 page not found")
}

pub async fn security_headers(req: Request, next: Next) -> Response {
    let https = req.headers().get("x-forwarded-proto").is_some_and(|v| v == "https");
    let mut res = next.run(req).await;
    let h = res.headers_mut();
    h.insert(header::X_CONTENT_TYPE_OPTIONS, HeaderValue::from_static("nosniff"));
    h.insert(header::X_FRAME_OPTIONS, HeaderValue::from_static("DENY"));
    h.insert(header::CONTENT_SECURITY_POLICY, HeaderValue::from_static(CSP));
    if https {
        h.insert(header::STRICT_TRANSPORT_SECURITY, HeaderValue::from_static("max-age=31536000"));
    }
    h.insert(header::REFERRER_POLICY, HeaderValue::from_static("strict-origin-when-cross-origin"));
    h.insert("permissions-policy", HeaderValue::from_static("camera=(self), microphone=(), geolocation=()"));
    res
}

pub async fn request_log(req: Request, next: Next) -> Response {
    let start = Instant::now();
    let method = req.method().to_string();
    let path = req.uri().path().to_string();
    let ip = req.extensions().get::<ConnectInfo<SocketAddr>>().map(|c| c.0.to_string()).unwrap_or_default();
    let res = next.run(req).await;
    let status = res.status().as_u16().to_string();
    log(Level::Info, "HTTP Request", &[("method", &method), ("path", &path), ("status", &status), ("duration", &go_duration(start.elapsed())), ("ip", &ip)]);
    res
}

/// Empty 404 bodies from file services become Go's "404 page not found".
pub fn go_404(res: Response) -> Response {
    if res.status() == StatusCode::NOT_FOUND { not_found() } else { res }
}

#[allow(dead_code)]
pub fn empty(status: StatusCode) -> Response {
    (status, Body::empty()).into_response()
}
