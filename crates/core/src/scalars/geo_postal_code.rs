//! Geo.PostalCode: international postal or ZIP code.
//!
//! Trims surrounding whitespace, collapses internal whitespace runs to a single
//! ASCII space, uppercases ASCII letters, and validates 2 to 16 characters of
//! `[A-Z0-9 -]` with at least one ASCII alphanumeric and no leading or trailing
//! hyphen.

use crate::error::{ErrorKind, ScalarError};
use crate::registry::{Registry, Scalar};

fn canonical(input: &str) -> Result<String, ScalarError> {
    let trimmed = input.trim();
    if trimmed.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "postal code must not be empty",
        ));
    }

    let mut out = String::with_capacity(trimmed.len());
    let mut prev_space = false;
    let mut has_alnum = false;
    for ch in trimmed.chars() {
        if ch.is_ascii_alphanumeric() {
            out.push(ch.to_ascii_uppercase());
            prev_space = false;
            has_alnum = true;
        } else if ch == '-' {
            out.push('-');
            prev_space = false;
        } else if ch == ' ' || ch == '\t' {
            if !prev_space {
                out.push(' ');
                prev_space = true;
            }
        } else {
            return Err(ScalarError::new(
                ErrorKind::Pattern,
                format!("postal code contains invalid character: {ch:?}"),
            ));
        }
    }

    if !(2..=16).contains(&out.len()) {
        return Err(ScalarError::new(
            ErrorKind::Length,
            format!("postal code length {} outside 2..=16", out.len()),
        ));
    }
    if !has_alnum || out.starts_with('-') || out.ends_with('-') || out.contains("--") {
        return Err(ScalarError::new(
            ErrorKind::Pattern,
            format!("invalid postal code shape: {out}"),
        ));
    }
    Ok(out)
}

pub struct GeoPostalCode;

impl Scalar for GeoPostalCode {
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
    use super::GeoPostalCode;
    use crate::error::ErrorKind;
    use crate::registry::{Registry, Scalar};

    #[test]
    fn normalizes_international_postal_codes() {
        let reg = Registry::builtin();
        assert_eq!(GeoPostalCode.parse(reg, "10001").unwrap(), "10001");
        assert_eq!(
            GeoPostalCode.parse(reg, "10001-1234").unwrap(),
            "10001-1234"
        );
        assert_eq!(GeoPostalCode.parse(reg, " m5v   2t6 ").unwrap(), "M5V 2T6");
        assert_eq!(GeoPostalCode.parse(reg, "sw1a 1aa").unwrap(), "SW1A 1AA");
    }

    #[test]
    fn rejects_invalid_postal_codes() {
        let reg = Registry::builtin();
        assert_eq!(
            GeoPostalCode.validate(reg, "").unwrap_err().kind,
            ErrorKind::Empty
        );
        assert_eq!(
            GeoPostalCode.validate(reg, "1").unwrap_err().kind,
            ErrorKind::Length
        );
        assert_eq!(
            GeoPostalCode.validate(reg, "-10001").unwrap_err().kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            GeoPostalCode.validate(reg, "10001!").unwrap_err().kind,
            ErrorKind::Pattern
        );
    }
}
