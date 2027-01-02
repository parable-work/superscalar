//! Auth.OtpCode: numeric one-time verification code (6 to 8 ASCII digits).
//!
//! Trims surrounding whitespace and strips internal spaces and hyphens so
//! formatted codes like `123 456` or `123-456` normalize to `123456`.

use crate::error::{ErrorKind, ScalarError};
use crate::registry::{Registry, Scalar};

fn canonical(input: &str) -> Result<String, ScalarError> {
    let trimmed = input.trim();
    if trimmed.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "OTP code must not be empty",
        ));
    }
    let mut digits = String::with_capacity(trimmed.len());
    for ch in trimmed.chars() {
        match ch {
            '0'..='9' => digits.push(ch),
            ' ' | '-' => {}
            _ => {
                return Err(ScalarError::new(
                    ErrorKind::Pattern,
                    "OTP code must contain only ASCII digits, spaces, or hyphens",
                ));
            }
        }
    }
    if !(6..=8).contains(&digits.len()) {
        return Err(ScalarError::new(
            ErrorKind::Length,
            format!("OTP code must contain 6 to 8 digits, got {}", digits.len()),
        ));
    }
    Ok(digits)
}

pub struct AuthOtpCode;

impl Scalar for AuthOtpCode {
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
    use super::AuthOtpCode;
    use crate::error::ErrorKind;
    use crate::registry::{Registry, Scalar};

    #[test]
    fn parses_and_normalizes_otp_codes() {
        let reg = Registry::builtin();
        assert_eq!(AuthOtpCode.parse(reg, "123456").unwrap(), "123456");
        assert_eq!(AuthOtpCode.parse(reg, " 123 456 ").unwrap(), "123456");
        assert_eq!(AuthOtpCode.parse(reg, "123-456").unwrap(), "123456");
        assert_eq!(AuthOtpCode.parse(reg, "12345678").unwrap(), "12345678");
    }

    #[test]
    fn rejects_invalid_otp_codes() {
        let reg = Registry::builtin();
        assert_eq!(
            AuthOtpCode.validate(reg, "").unwrap_err().kind,
            ErrorKind::Empty
        );
        assert_eq!(
            AuthOtpCode.validate(reg, "12345").unwrap_err().kind,
            ErrorKind::Length
        );
        assert_eq!(
            AuthOtpCode.validate(reg, "123456789").unwrap_err().kind,
            ErrorKind::Length
        );
        assert_eq!(
            AuthOtpCode.validate(reg, "12345a").unwrap_err().kind,
            ErrorKind::Pattern
        );
    }
}
