//! Auth.TotpSecret: RFC 4648 Base32 TOTP shared secret or `otpauth://totp/...` URI.
//!
//! Raw Base32 secrets are normalized to uppercase with whitespace and hyphens
//! removed, and must decode to at least one non-empty byte. An `otpauth://totp/`
//! URI is validated for a valid Base32 `secret` query parameter along with
//! optional `digits` (`6` or `8`), `period` (`1..=300`), and `algorithm`
//! (`SHA1`, `SHA256`, or `SHA512`).

use crate::error::{ErrorKind, ScalarError};
use crate::registry::{Registry, Scalar};

fn base32_val(b: u8) -> Option<u8> {
    match b {
        b'A'..=b'Z' => Some(b - b'A'),
        b'2'..=b'7' => Some(b - b'2' + 26),
        _ => None,
    }
}

/// Validates and normalizes an RFC 4648 Base32 secret (ignoring spaces/hyphens
/// and optional trailing `=` padding) to uppercase unpadded Base32.
fn normalize_base32(raw: &str) -> Result<String, ScalarError> {
    let cleaned: String = raw
        .chars()
        .filter(|ch| !matches!(ch, ' ' | '\t' | '\r' | '\n' | '-'))
        .map(|ch| ch.to_ascii_uppercase())
        .collect();
    if cleaned.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "TOTP secret must not be empty",
        ));
    }
    let unpadded = cleaned.trim_end_matches('=');
    if unpadded.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Parse,
            "TOTP secret contains only padding",
        ));
    }
    // Reject non-trailing '=' or non-Base32 characters.
    let mut bits: u32 = 0;
    let mut bit_count: u32 = 0;
    let mut decoded_bytes: usize = 0;
    for byte in unpadded.bytes() {
        let Some(val) = base32_val(byte) else {
            return Err(ScalarError::new(
                ErrorKind::Pattern,
                format!(
                    "invalid Base32 character in TOTP secret: {:?}",
                    byte as char
                ),
            ));
        };
        bits = (bits << 5) | u32::from(val);
        bit_count += 5;
        if bit_count >= 8 {
            bit_count -= 8;
            decoded_bytes += 1;
        }
    }
    if decoded_bytes == 0 {
        return Err(ScalarError::new(
            ErrorKind::Length,
            "TOTP secret must decode to at least 1 byte",
        ));
    }
    // Unpadded length mod 8 cannot be 1, 3, or 6 in valid Base32.
    if matches!(unpadded.len() % 8, 1 | 3 | 6) {
        return Err(ScalarError::new(
            ErrorKind::Parse,
            "invalid Base32 length in TOTP secret",
        ));
    }
    Ok(unpadded.to_string())
}

fn validate_otpauth_uri(trimmed: &str) -> Result<String, ScalarError> {
    let rest = trimmed
        .get(..15)
        .filter(|prefix| prefix.eq_ignore_ascii_case("otpauth://totp/"))
        .map(|_| &trimmed[15..])
        .ok_or_else(|| {
            ScalarError::new(
                ErrorKind::Pattern,
                "otpauth URI must use scheme otpauth://totp/",
            )
        })?;

    if trimmed.chars().any(|c| c.is_control() || c.is_whitespace()) {
        return Err(ScalarError::new(
            ErrorKind::Pattern,
            "otpauth URI must not contain whitespace or control characters",
        ));
    }

    let (label, query) = rest.split_once('?').ok_or_else(|| {
        ScalarError::new(
            ErrorKind::Parse,
            "otpauth URI must include query parameters",
        )
    })?;
    if label.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Parse,
            "otpauth URI must include a non-empty label",
        ));
    }

    let mut found_secret = false;
    for pair in query.split('&') {
        if pair.is_empty() {
            continue;
        }
        let Some((key, value)) = pair.split_once('=') else {
            return Err(ScalarError::new(
                ErrorKind::Parse,
                "malformed query parameter in otpauth URI",
            ));
        };
        match key {
            "secret" => {
                normalize_base32(value)?;
                found_secret = true;
            }
            "digits" => {
                if !matches!(value, "6" | "8") {
                    return Err(ScalarError::new(
                        ErrorKind::Range,
                        format!("otpauth digits must be 6 or 8, got {value}"),
                    ));
                }
            }
            "period" => {
                let period: u32 = value.parse().map_err(|_| {
                    ScalarError::new(ErrorKind::Parse, format!("invalid otpauth period: {value}"))
                })?;
                if !(1..=300).contains(&period) {
                    return Err(ScalarError::new(
                        ErrorKind::Range,
                        format!("otpauth period must be between 1 and 300, got {period}"),
                    ));
                }
            }
            "algorithm" => {
                let upper = value.to_ascii_uppercase();
                if !matches!(upper.as_str(), "SHA1" | "SHA256" | "SHA512") {
                    return Err(ScalarError::new(
                        ErrorKind::Enum,
                        format!("unsupported otpauth algorithm: {value}"),
                    ));
                }
            }
            _ => {}
        }
    }

    if !found_secret {
        return Err(ScalarError::new(
            ErrorKind::Parse,
            "otpauth URI is missing required secret parameter",
        ));
    }
    Ok(trimmed.to_string())
}

fn canonical(input: &str) -> Result<String, ScalarError> {
    let trimmed = input.trim();
    if trimmed.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "TOTP secret must not be empty",
        ));
    }
    if trimmed
        .get(..10)
        .is_some_and(|prefix| prefix.eq_ignore_ascii_case("otpauth://"))
    {
        return validate_otpauth_uri(trimmed);
    }
    normalize_base32(trimmed)
}

pub struct AuthTotpSecret;

impl Scalar for AuthTotpSecret {
    fn parse(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        canonical(input)
    }

    fn normalize(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        Ok(canonical(input).unwrap_or_else(|_| input.to_string()))
    }

    fn validate(&self, _registry: &Registry, input: &str) -> Result<(), ScalarError> {
        canonical(input).map(|_| ())
    }
}

#[cfg(test)]
mod tests {
    use super::AuthTotpSecret;
    use crate::error::ErrorKind;
    use crate::registry::{Registry, Scalar};

    #[test]
    fn parses_base32_and_otpauth_uris() {
        let reg = Registry::builtin();
        assert_eq!(
            AuthTotpSecret.parse(reg, "jbsw-y3dp-ehpk-3pxp").unwrap(),
            "JBSWY3DPEHPK3PXP"
        );
        assert_eq!(
            AuthTotpSecret.parse(reg, " JBSW Y3DP==== ").unwrap(),
            "JBSWY3DP"
        );
        let uri = "otpauth://totp/Example:alice@example.com?secret=JBSWY3DPEHPK3PXP&issuer=Example&digits=6&period=30&algorithm=SHA1";
        assert_eq!(AuthTotpSecret.parse(reg, uri).unwrap(), uri);
    }

    #[test]
    fn rejects_invalid_secrets() {
        let reg = Registry::builtin();
        assert_eq!(
            AuthTotpSecret.validate(reg, "").unwrap_err().kind,
            ErrorKind::Empty
        );
        assert_eq!(
            AuthTotpSecret.validate(reg, "0189").unwrap_err().kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            AuthTotpSecret.validate(reg, "A").unwrap_err().kind,
            ErrorKind::Length
        );
        assert_eq!(
            AuthTotpSecret
                .validate(reg, "otpauth://hotp/Example?secret=JBSWY3DP")
                .unwrap_err()
                .kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            AuthTotpSecret
                .validate(reg, "otpauth://totp/Example?issuer=Example")
                .unwrap_err()
                .kind,
            ErrorKind::Parse
        );
        assert_eq!(
            AuthTotpSecret
                .validate(reg, "otpauth://totp/Example?secret=JBSWY3DP&digits=7")
                .unwrap_err()
                .kind,
            ErrorKind::Range
        );
    }
}
