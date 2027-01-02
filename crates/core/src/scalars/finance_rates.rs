//! Exact financial rate and percentage scalars backed by `Generic.Decimal`
//! canonicalization:
//!
//! - `Finance.ExchangeRate`: strictly positive (`> 0`) exact decimal multiplier.
//! - `Finance.Percentage`: non-negative (`>= 0`) exact decimal percentage
//!   (e.g., `6.375` means 6.375%; optional trailing `%` is stripped).
//! - `Finance.SignedPercentage`: signed exact decimal percentage (e.g., `-2.5`,
//!   `3.25`, `0`; optional trailing `%` is stripped).

use crate::error::{ErrorKind, ScalarError};
use crate::registry::{Registry, Scalar};

fn canonical_decimal(registry: &Registry, input: &str) -> Result<String, ScalarError> {
    let decimal = registry
        .scalar(crate::catalog::names::GENERIC_DECIMAL)
        .expect("Generic.Decimal is a built-in scalar");
    decimal.parse(registry, input)
}

fn canonical_exchange_rate(registry: &Registry, input: &str) -> Result<String, ScalarError> {
    let value = canonical_decimal(registry, input)?;
    if value == "0" || value.starts_with('-') {
        return Err(ScalarError::new(
            ErrorKind::Range,
            format!("exchange rate must be strictly positive, got {value}"),
        ));
    }
    Ok(value)
}

fn strip_optional_percent(input: &str) -> Result<&str, ScalarError> {
    let trimmed = input.trim();
    if trimmed.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "percentage must not be empty",
        ));
    }
    let body = trimmed.strip_suffix('%').unwrap_or(trimmed).trim_end();
    if body.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Parse,
            "percentage must contain a number before '%'",
        ));
    }
    Ok(body)
}

fn canonical_percentage(
    registry: &Registry,
    input: &str,
    allow_negative: bool,
) -> Result<String, ScalarError> {
    let body = strip_optional_percent(input)?;
    let value = canonical_decimal(registry, body)?;
    if !allow_negative && value.starts_with('-') {
        return Err(ScalarError::new(
            ErrorKind::Range,
            format!("percentage must be non-negative, got {value}"),
        ));
    }
    Ok(value)
}

pub struct FinanceExchangeRate;

impl Scalar for FinanceExchangeRate {
    fn parse(&self, registry: &Registry, input: &str) -> Result<String, ScalarError> {
        canonical_exchange_rate(registry, input)
    }

    fn normalize(&self, registry: &Registry, input: &str) -> Result<String, ScalarError> {
        Ok(canonical_exchange_rate(registry, input).unwrap_or_else(|_| input.to_string()))
    }

    fn validate(&self, registry: &Registry, input: &str) -> Result<(), ScalarError> {
        canonical_exchange_rate(registry, input).map(|_| ())
    }
}

pub struct FinancePercentage;

impl Scalar for FinancePercentage {
    fn parse(&self, registry: &Registry, input: &str) -> Result<String, ScalarError> {
        canonical_percentage(registry, input, false)
    }

    fn normalize(&self, registry: &Registry, input: &str) -> Result<String, ScalarError> {
        Ok(canonical_percentage(registry, input, false).unwrap_or_else(|_| input.to_string()))
    }

    fn validate(&self, registry: &Registry, input: &str) -> Result<(), ScalarError> {
        canonical_percentage(registry, input, false).map(|_| ())
    }
}

pub struct FinanceSignedPercentage;

impl Scalar for FinanceSignedPercentage {
    fn parse(&self, registry: &Registry, input: &str) -> Result<String, ScalarError> {
        canonical_percentage(registry, input, true)
    }

    fn normalize(&self, registry: &Registry, input: &str) -> Result<String, ScalarError> {
        Ok(canonical_percentage(registry, input, true).unwrap_or_else(|_| input.to_string()))
    }

    fn validate(&self, registry: &Registry, input: &str) -> Result<(), ScalarError> {
        canonical_percentage(registry, input, true).map(|_| ())
    }
}

#[cfg(test)]
mod tests {
    use super::{FinanceExchangeRate, FinancePercentage, FinanceSignedPercentage};
    use crate::error::ErrorKind;
    use crate::registry::{Registry, Scalar};

    #[test]
    fn exchange_rate_requires_strictly_positive_decimal() {
        let reg = Registry::builtin();
        assert_eq!(FinanceExchangeRate.parse(reg, "1.3540").unwrap(), "1.354");
        assert_eq!(
            FinanceExchangeRate.parse(reg, " 0.0067 ").unwrap(),
            "0.0067"
        );
        assert_eq!(
            FinanceExchangeRate.validate(reg, "0").unwrap_err().kind,
            ErrorKind::Range
        );
        assert_eq!(
            FinanceExchangeRate.validate(reg, "0.000").unwrap_err().kind,
            ErrorKind::Range
        );
        assert_eq!(
            FinanceExchangeRate.validate(reg, "-1.25").unwrap_err().kind,
            ErrorKind::Range
        );
    }

    #[test]
    fn percentage_and_signed_percentage_handle_percent_suffix_and_sign() {
        let reg = Registry::builtin();
        assert_eq!(FinancePercentage.parse(reg, "6.3750%").unwrap(), "6.375");
        assert_eq!(FinancePercentage.parse(reg, "0%").unwrap(), "0");
        assert_eq!(FinancePercentage.parse(reg, "-0").unwrap(), "0");
        assert_eq!(
            FinancePercentage.validate(reg, "-1.5").unwrap_err().kind,
            ErrorKind::Range
        );

        assert_eq!(
            FinanceSignedPercentage.parse(reg, "-2.50%").unwrap(),
            "-2.5"
        );
        assert_eq!(FinanceSignedPercentage.parse(reg, "+3.0%").unwrap(), "3");
        assert_eq!(FinanceSignedPercentage.parse(reg, "-0.0%").unwrap(), "0");
    }
}
