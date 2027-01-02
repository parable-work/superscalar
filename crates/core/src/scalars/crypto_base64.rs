//! Crypto.Base64: canonical RFC 4648 standard Base64 encoding of non-empty
//! binary data.
//!
//! Enforces the standard alphabet (`A-Z`, `a-z`, `0-9`, `+`, `/`), exact
//! 4-character quantum padding (`=` or `==` only at the end), no whitespace,
//! and zero canonical trailing bits in padded quanta.

use crate::error::{ErrorKind, ScalarError};
use crate::registry::{Registry, Scalar};

fn decode_val(b: u8) -> Option<u8> {
    match b {
        b'A'..=b'Z' => Some(b - b'A'),
        b'a'..=b'z' => Some(b - b'a' + 26),
        b'0'..=b'9' => Some(b - b'0' + 52),
        b'+' => Some(62),
        b'/' => Some(63),
        _ => None,
    }
}

fn validate_base64(input: &str) -> Result<(), ScalarError> {
    if input.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "Base64 value must not be empty",
        ));
    }
    let bytes = input.as_bytes();
    if !bytes.len().is_multiple_of(4) {
        return Err(ScalarError::new(
            ErrorKind::Length,
            "Base64 length must be a non-zero multiple of 4",
        ));
    }

    let len = bytes.len();
    for (idx, chunk) in bytes.as_chunks::<4>().0.iter().enumerate() {
        let is_last = (idx + 1) * 4 == len;
        let a = decode_val(chunk[0])
            .ok_or_else(|| ScalarError::new(ErrorKind::Pattern, "invalid Base64 character"))?;
        let b = decode_val(chunk[1])
            .ok_or_else(|| ScalarError::new(ErrorKind::Pattern, "invalid Base64 character"))?;

        if chunk[2] == b'=' {
            if !is_last || chunk[3] != b'=' {
                return Err(ScalarError::new(
                    ErrorKind::Pattern,
                    "invalid Base64 padding",
                ));
            }
            // Two '=' pads mean 1 byte decoded (8 bits); lower 4 bits of b must be 0.
            if (b & 0x0f) != 0 {
                return Err(ScalarError::new(
                    ErrorKind::Parse,
                    "non-canonical trailing bits in Base64 padding",
                ));
            }
            let _ = a;
        } else if chunk[3] == b'=' {
            if !is_last {
                return Err(ScalarError::new(
                    ErrorKind::Pattern,
                    "invalid Base64 padding",
                ));
            }
            let c = decode_val(chunk[2])
                .ok_or_else(|| ScalarError::new(ErrorKind::Pattern, "invalid Base64 character"))?;
            // One '=' pad means 2 bytes decoded (16 bits); lower 2 bits of c must be 0.
            if (c & 0x03) != 0 {
                return Err(ScalarError::new(
                    ErrorKind::Parse,
                    "non-canonical trailing bits in Base64 padding",
                ));
            }
        } else {
            if decode_val(chunk[2]).is_none() || decode_val(chunk[3]).is_none() {
                return Err(ScalarError::new(
                    ErrorKind::Pattern,
                    "invalid Base64 character",
                ));
            }
        }
    }
    Ok(())
}

pub struct CryptoBase64;

impl Scalar for CryptoBase64 {
    fn parse(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        validate_base64(input)?;
        Ok(input.to_string())
    }

    fn normalize(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        Ok(input.to_string())
    }

    fn validate(&self, _registry: &Registry, input: &str) -> Result<(), ScalarError> {
        validate_base64(input)
    }
}

#[cfg(test)]
mod tests {
    use super::CryptoBase64;
    use crate::error::ErrorKind;
    use crate::registry::{Registry, Scalar};

    #[test]
    fn accepts_canonical_base64() {
        let reg = Registry::builtin();
        assert_eq!(CryptoBase64.parse(reg, "AQ==").unwrap(), "AQ==");
        assert_eq!(CryptoBase64.parse(reg, "AQI=").unwrap(), "AQI=");
        assert_eq!(CryptoBase64.parse(reg, "AQID").unwrap(), "AQID");
        assert_eq!(
            CryptoBase64.parse(reg, "aGVsbG8gd29ybGQ=").unwrap(),
            "aGVsbG8gd29ybGQ="
        );
    }

    #[test]
    fn rejects_invalid_and_non_canonical_base64() {
        let reg = Registry::builtin();
        assert_eq!(
            CryptoBase64.validate(reg, "").unwrap_err().kind,
            ErrorKind::Empty
        );
        assert_eq!(
            CryptoBase64.validate(reg, "abc").unwrap_err().kind,
            ErrorKind::Length
        );
        assert_eq!(
            CryptoBase64.validate(reg, "AB==").unwrap_err().kind,
            ErrorKind::Parse
        );
        assert_eq!(
            CryptoBase64.validate(reg, "AAB=").unwrap_err().kind,
            ErrorKind::Parse
        );
        assert_eq!(
            CryptoBase64.validate(reg, "AQ==AQ==").unwrap_err().kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            CryptoBase64.validate(reg, "aGVs-G8=").unwrap_err().kind,
            ErrorKind::Pattern
        );
    }
}
