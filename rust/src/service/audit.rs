//! AuditService: fire-and-forget inserts into audit_logs.
use crate::app::Inner;

pub fn log(app: &Inner, user_id: &str, action: &str, metadata: Option<serde_json::Value>) {
    let Some(db) = app.db.clone() else { return };
    let (uid, action) = (user_id.to_string(), action.to_string());
    // json.Marshal(nil map) is "null".
    let meta = metadata.map(|m| m.to_string()).unwrap_or_else(|| "null".into());
    tokio::spawn(async move {
        if let Err(e) = sqlx::query("INSERT INTO audit_logs (user_id, action, metadata, created_at) VALUES ($1, $2, $3::jsonb, NOW())").bind(&uid).bind(&action).bind(&meta).execute(&db).await {
            crate::log::error("Failed to write audit log", &[("user_id", &uid), ("action", &action), ("error", &e.to_string())]);
        }
    });
}
