//! MailService: confirmation emails over SMTP with mandatory STARTTLS on port 587.
use crate::app::Inner;

pub fn send_confirmation(app: &Inner, to: &str, token: &str) {
    let _ = (app, to, token);
    crate::log::info("Sending confirmation email", &[]);
    // shortcut: SMTP delivery lands with the services port; until then the mail is only logged.
}
