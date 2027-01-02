//! Contact.EmailMailbox: RFC 5322 email mailbox (`Display Name <user@example.com>`
//! or bare `user@example.com`).
//!
//! The embedded address is validated and normalized with `Contact.Email`. When
//! a display name is present, surrounding whitespace is trimmed and the
//! canonical form is `Display Name <canonical@example.com>`. A bare address
//! canonicalizes to `canonical@example.com`.

use crate::error::{ErrorKind, ScalarError};
use crate::registry::{Registry, Scalar};

fn canonical(registry: &Registry, input: &str) -> Result<String, ScalarError> {
    let trimmed = input.trim();
    if trimmed.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "email mailbox must not be empty",
        ));
    }
    if trimmed.chars().any(|c| matches!(c, '\r' | '\n' | '\0')) {
        return Err(ScalarError::new(
            ErrorKind::Pattern,
            "email mailbox must not contain control characters or line breaks",
        ));
    }

    let email_scalar = registry
        .scalar(crate::catalog::names::CONTACT_EMAIL)
        .expect("Contact.Email is a built-in scalar");

    if let Some(lt) = trimmed.find('<') {
        if !trimmed.ends_with('>') || trimmed.rfind('<') != Some(lt) {
            return Err(ScalarError::new(
                ErrorKind::Parse,
                format!("malformed angle-addr in email mailbox: {trimmed}"),
            ));
        }
        let display = trimmed[..lt].trim();
        let addr_raw = trimmed[lt + 1..trimmed.len() - 1].trim();
        if addr_raw.contains('<') || addr_raw.contains('>') {
            return Err(ScalarError::new(
                ErrorKind::Parse,
                format!("malformed angle-addr in email mailbox: {trimmed}"),
            ));
        }
        let email = email_scalar.parse(registry, addr_raw)?;
        if display.is_empty() {
            return Ok(email);
        }
        Ok(format!("{display} <{email}>"))
    } else if trimmed.contains('>') {
        Err(ScalarError::new(
            ErrorKind::Parse,
            format!("unmatched '>' in email mailbox: {trimmed}"),
        ))
    } else {
        email_scalar.parse(registry, trimmed)
    }
}

pub struct ContactEmailMailbox;

impl Scalar for ContactEmailMailbox {
    fn parse(&self, registry: &Registry, input: &str) -> Result<String, ScalarError> {
        canonical(registry, input)
    }

    fn normalize(&self, registry: &Registry, input: &str) -> Result<String, ScalarError> {
        Ok(canonical(registry, input).unwrap_or_else(|_| input.to_string()))
    }

    fn validate(&self, registry: &Registry, input: &str) -> Result<(), ScalarError> {
        canonical(registry, input).map(|_| ())
    }
}

#[cfg(test)]
mod tests {
    use super::ContactEmailMailbox;
    use crate::error::ErrorKind;
    use crate::registry::{Registry, Scalar};

    #[test]
    fn parses_bare_and_named_mailboxes() {
        let reg = Registry::builtin();
        assert_eq!(
            ContactEmailMailbox
                .parse(reg, "Ada Lovelace <Ada@Example.COM>")
                .unwrap(),
            "Ada Lovelace <ada@example.com>"
        );
        assert_eq!(
            ContactEmailMailbox.parse(reg, "<Ada@Example.COM>").unwrap(),
            "ada@example.com"
        );
        assert_eq!(
            ContactEmailMailbox.parse(reg, " Ada@Example.COM ").unwrap(),
            "ada@example.com"
        );
    }

    #[test]
    fn rejects_invalid_mailboxes() {
        let reg = Registry::builtin();
        assert_eq!(
            ContactEmailMailbox.validate(reg, "").unwrap_err().kind,
            ErrorKind::Empty
        );
        assert_eq!(
            ContactEmailMailbox
                .validate(reg, "Ada <not-an-email>")
                .unwrap_err()
                .kind,
            ErrorKind::Parse
        );
        assert_eq!(
            ContactEmailMailbox
                .validate(reg, "Ada <ada@example.com> extra")
                .unwrap_err()
                .kind,
            ErrorKind::Parse
        );
        assert_eq!(
            ContactEmailMailbox
                .validate(reg, "Ada\r\nBcc: evil@example.com <ada@example.com>")
                .unwrap_err()
                .kind,
            ErrorKind::Pattern
        );
    }
}
