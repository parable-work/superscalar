//! Payment card scalars:
//!
//! - `Payment.CardNumber`: ISO/IEC 7812 primary account number (12 to 19 ASCII
//!   digits passing the Luhn checksum; spaces and hyphens are stripped).
//! - `Payment.CardCvv`: 3- or 4-digit card security code (CVV/CVC/CID).
//! - `Payment.CardNetwork`: canonical lowercase payment card network slug
//!   (`visa`, `mastercard`, `amex`, `discover`, `diners`, `jcb`, `unionpay`,
//!   `other`), normalizing common display names and abbreviations.

use crate::error::{ErrorKind, ScalarError};
use crate::registry::{Registry, Scalar};

fn passes_luhn(digits: &str) -> bool {
    let mut sum: u32 = 0;
    let mut double = false;
    for b in digits.bytes().rev() {
        let mut n = u32::from(b - b'0');
        if double {
            n *= 2;
            if n > 9 {
                n -= 9;
            }
        }
        sum += n;
        double = !double;
    }
    sum.is_multiple_of(10)
}

fn canonical_card_number(input: &str) -> Result<String, ScalarError> {
    let trimmed = input.trim();
    if trimmed.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "card number must not be empty",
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
                    "card number must contain only ASCII digits, spaces, or hyphens",
                ));
            }
        }
    }
    if !(12..=19).contains(&digits.len()) {
        return Err(ScalarError::new(
            ErrorKind::Length,
            format!(
                "card number must have 12 to 19 digits, got {}",
                digits.len()
            ),
        ));
    }
    if !passes_luhn(&digits) {
        return Err(ScalarError::new(
            ErrorKind::Custom,
            "card number failed Luhn checksum validation",
        ));
    }
    Ok(digits)
}

fn canonical_card_cvv(input: &str) -> Result<String, ScalarError> {
    let trimmed = input.trim();
    if trimmed.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "card security code must not be empty",
        ));
    }
    if !trimmed.bytes().all(|b| b.is_ascii_digit()) {
        return Err(ScalarError::new(
            ErrorKind::Pattern,
            "card security code must contain only ASCII digits",
        ));
    }
    if !(3..=4).contains(&trimmed.len()) {
        return Err(ScalarError::new(
            ErrorKind::Length,
            format!(
                "card security code must be 3 or 4 digits, got {}",
                trimmed.len()
            ),
        ));
    }
    Ok(trimmed.to_string())
}

fn canonical_card_network(input: &str) -> Result<String, ScalarError> {
    let trimmed = input.trim();
    if trimmed.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "card network must not be empty",
        ));
    }
    let key: String = trimmed
        .chars()
        .filter(|ch| ch.is_ascii_alphanumeric())
        .map(|ch| ch.to_ascii_lowercase())
        .collect();
    let canonical = match key.as_str() {
        "visa" => "visa",
        "mastercard" | "mc" => "mastercard",
        "amex" | "americanexpress" => "amex",
        "discover" => "discover",
        "diners" | "dinersclub" => "diners",
        "jcb" => "jcb",
        "unionpay" | "chinaunionpay" => "unionpay",
        "other" => "other",
        _ => {
            return Err(ScalarError::new(
                ErrorKind::Enum,
                format!("unknown payment card network: {trimmed}"),
            ));
        }
    };
    Ok(canonical.to_string())
}

pub struct PaymentCardNumber;

impl Scalar for PaymentCardNumber {
    fn parse(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        canonical_card_number(input)
    }

    fn normalize(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        Ok(canonical_card_number(input).unwrap_or_else(|_| input.to_string()))
    }

    fn validate(&self, _registry: &Registry, input: &str) -> Result<(), ScalarError> {
        canonical_card_number(input).map(|_| ())
    }
}

pub struct PaymentCardCvv;

impl Scalar for PaymentCardCvv {
    fn parse(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        canonical_card_cvv(input)
    }

    fn normalize(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        Ok(canonical_card_cvv(input).unwrap_or_else(|_| input.to_string()))
    }

    fn validate(&self, _registry: &Registry, input: &str) -> Result<(), ScalarError> {
        canonical_card_cvv(input).map(|_| ())
    }
}

pub struct PaymentCardNetwork;

impl Scalar for PaymentCardNetwork {
    fn parse(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        canonical_card_network(input)
    }

    fn normalize(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        Ok(canonical_card_network(input).unwrap_or_else(|_| input.to_string()))
    }

    fn validate(&self, _registry: &Registry, input: &str) -> Result<(), ScalarError> {
        canonical_card_network(input).map(|_| ())
    }
}

#[cfg(test)]
mod tests {
    use super::{PaymentCardCvv, PaymentCardNetwork, PaymentCardNumber};
    use crate::error::ErrorKind;
    use crate::registry::{Registry, Scalar};

    #[test]
    fn card_number_validates_luhn_and_strips_separators() {
        let reg = Registry::builtin();
        assert_eq!(
            PaymentCardNumber.parse(reg, "4111-1111-1111-1111").unwrap(),
            "4111111111111111"
        );
        assert_eq!(
            PaymentCardNumber.parse(reg, "3782 822463 10005").unwrap(),
            "378282246310005"
        );
        assert_eq!(
            PaymentCardNumber
                .validate(reg, "4111111111111112")
                .unwrap_err()
                .kind,
            ErrorKind::Custom
        );
        assert_eq!(
            PaymentCardNumber.validate(reg, "123456").unwrap_err().kind,
            ErrorKind::Length
        );
    }

    #[test]
    fn card_cvv_and_network() {
        let reg = Registry::builtin();
        assert_eq!(PaymentCardCvv.parse(reg, " 123 ").unwrap(), "123");
        assert_eq!(PaymentCardCvv.parse(reg, "1234").unwrap(), "1234");
        assert_eq!(
            PaymentCardCvv.validate(reg, "12").unwrap_err().kind,
            ErrorKind::Length
        );

        assert_eq!(
            PaymentCardNetwork.parse(reg, "American Express").unwrap(),
            "amex"
        );
        assert_eq!(PaymentCardNetwork.parse(reg, "MC").unwrap(), "mastercard");
        assert_eq!(PaymentCardNetwork.parse(reg, "VISA").unwrap(), "visa");
        assert_eq!(
            PaymentCardNetwork
                .validate(reg, "unknown")
                .unwrap_err()
                .kind,
            ErrorKind::Enum
        );
    }
}
