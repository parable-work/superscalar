//! Calendar and signed duration scalars:
//!
//! - `Temporal.YearMonth`: ISO 8601 year-month (`YYYY-MM`), accepting `YYYY-MM`,
//!   `YYYY/MM`, `MM/YYYY`, and `MM/YY` (2-digit years interpreted as `20YY`).
//! - `Temporal.MonthDay`: ISO 8601 recurring calendar month-day (`--MM-DD`),
//!   accepting `--MM-DD` or `MM-DD` and validating real calendar days per month
//!   (allowing `--02-29`).
//! - `Temporal.SignedPeriod`: signed ISO 8601 calendar duration (`-P60D`,
//!   `P1M`, `PT0S`), delegating unsigned canonicalization to `Temporal.Period`.

use crate::error::{ErrorKind, ScalarError};
use crate::registry::{Registry, Scalar};

fn max_days_in_month(month: u32) -> Option<u32> {
    match month {
        1 | 3 | 5 | 7 | 8 | 10 | 12 => Some(31),
        4 | 6 | 9 | 11 => Some(30),
        2 => Some(29),
        _ => None,
    }
}

fn parse_two_digits(raw: &str) -> Option<u32> {
    if raw.len() != 2 || !raw.bytes().all(|b| b.is_ascii_digit()) {
        return None;
    }
    raw.parse().ok()
}

fn parse_four_digit_year(raw: &str) -> Option<u32> {
    if raw.len() != 4 || !raw.bytes().all(|b| b.is_ascii_digit()) {
        return None;
    }
    let year: u32 = raw.parse().ok()?;
    if year >= 1000 {
        Some(year)
    } else {
        None
    }
}

fn canonical_year_month(input: &str) -> Result<String, ScalarError> {
    let trimmed = input.trim();
    if trimmed.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "year-month must not be empty",
        ));
    }

    // YYYY-MM or YYYY/MM
    if let Some((y_str, m_str)) = trimmed.split_once('-').or_else(|| trimmed.split_once('/')) {
        if let (Some(year), Some(month)) = (parse_four_digit_year(y_str), parse_two_digits(m_str)) {
            if (1..=12).contains(&month) {
                return Ok(format!("{year:04}-{month:02}"));
            }
            return Err(ScalarError::new(
                ErrorKind::Range,
                format!("month out of range 01..=12: {m_str}"),
            ));
        }
    }

    // MM/YYYY or MM/YY (slash-separated only, to avoid ambiguity with YYYY-MM)
    if let Some((m_str, y_str)) = trimmed.split_once('/') {
        let m_str = m_str.trim();
        let y_str = y_str.trim();
        let month_opt: Option<u32> =
            if (1..=2).contains(&m_str.len()) && m_str.bytes().all(|b| b.is_ascii_digit()) {
                m_str.parse().ok()
            } else {
                None
            };
        let year_opt =
            parse_four_digit_year(y_str).or_else(|| parse_two_digits(y_str).map(|yy| 2000 + yy));
        if let (Some(month), Some(year)) = (month_opt, year_opt) {
            if (1..=12).contains(&month) {
                return Ok(format!("{year:04}-{month:02}"));
            }
            return Err(ScalarError::new(
                ErrorKind::Range,
                format!("month out of range 01..=12: {m_str}"),
            ));
        }
    }

    Err(ScalarError::new(
        ErrorKind::Parse,
        format!("failed to parse YearMonth: {trimmed}"),
    ))
}

fn canonical_month_day(input: &str) -> Result<String, ScalarError> {
    let trimmed = input.trim();
    if trimmed.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "month-day must not be empty",
        ));
    }
    let body = trimmed.strip_prefix("--").unwrap_or(trimmed);
    let Some((m_str, d_str)) = body.split_once('-') else {
        return Err(ScalarError::new(
            ErrorKind::Parse,
            format!("failed to parse MonthDay: {trimmed}"),
        ));
    };
    let (Some(month), Some(day)) = (parse_two_digits(m_str), parse_two_digits(d_str)) else {
        return Err(ScalarError::new(
            ErrorKind::Parse,
            format!("failed to parse MonthDay: {trimmed}"),
        ));
    };
    let Some(max_day) = max_days_in_month(month) else {
        return Err(ScalarError::new(
            ErrorKind::Range,
            format!("month out of range 01..=12: {m_str}"),
        ));
    };
    if day < 1 || day > max_day {
        return Err(ScalarError::new(
            ErrorKind::Range,
            format!("day {day:02} is invalid for month {month:02}"),
        ));
    }
    Ok(format!("--{month:02}-{day:02}"))
}

fn canonical_signed_period(registry: &Registry, input: &str) -> Result<String, ScalarError> {
    if input.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "signed period must not be empty",
        ));
    }
    let (negative, unsigned) = match input.strip_prefix('-') {
        Some(rest) => (true, rest),
        None => (false, input.strip_prefix('+').unwrap_or(input)),
    };
    let period_scalar = registry
        .scalar(crate::catalog::names::TEMPORAL_PERIOD)
        .expect("Temporal.Period is a built-in scalar");
    let canonical = period_scalar.parse(registry, unsigned)?;
    if negative && canonical != "PT0S" {
        Ok(format!("-{canonical}"))
    } else {
        Ok(canonical)
    }
}

pub struct TemporalYearMonth;

impl Scalar for TemporalYearMonth {
    fn parse(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        canonical_year_month(input)
    }

    fn normalize(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        Ok(canonical_year_month(input).unwrap_or_else(|_| input.to_string()))
    }

    fn validate(&self, _registry: &Registry, input: &str) -> Result<(), ScalarError> {
        canonical_year_month(input).map(|_| ())
    }
}

pub struct TemporalMonthDay;

impl Scalar for TemporalMonthDay {
    fn parse(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        canonical_month_day(input)
    }

    fn normalize(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        Ok(canonical_month_day(input).unwrap_or_else(|_| input.to_string()))
    }

    fn validate(&self, _registry: &Registry, input: &str) -> Result<(), ScalarError> {
        canonical_month_day(input).map(|_| ())
    }
}

pub struct TemporalSignedPeriod;

impl Scalar for TemporalSignedPeriod {
    fn parse(&self, registry: &Registry, input: &str) -> Result<String, ScalarError> {
        canonical_signed_period(registry, input)
    }

    fn normalize(&self, registry: &Registry, input: &str) -> Result<String, ScalarError> {
        Ok(canonical_signed_period(registry, input).unwrap_or_else(|_| input.to_string()))
    }

    fn validate(&self, registry: &Registry, input: &str) -> Result<(), ScalarError> {
        canonical_signed_period(registry, input).map(|_| ())
    }
}

#[cfg(test)]
mod tests {
    use super::{TemporalMonthDay, TemporalSignedPeriod, TemporalYearMonth};
    use crate::error::ErrorKind;
    use crate::registry::{Registry, Scalar};

    #[test]
    fn year_month_parses_and_validates() {
        let reg = Registry::builtin();
        assert_eq!(TemporalYearMonth.parse(reg, "2029-08").unwrap(), "2029-08");
        assert_eq!(TemporalYearMonth.parse(reg, "2029/08").unwrap(), "2029-08");
        assert_eq!(TemporalYearMonth.parse(reg, "08/29").unwrap(), "2029-08");
        assert_eq!(TemporalYearMonth.parse(reg, "8/2029").unwrap(), "2029-08");
        assert_eq!(
            TemporalYearMonth.validate(reg, "2029-13").unwrap_err().kind,
            ErrorKind::Range
        );
    }

    #[test]
    fn month_day_validates_calendar_days() {
        let reg = Registry::builtin();
        assert_eq!(TemporalMonthDay.parse(reg, "--12-31").unwrap(), "--12-31");
        assert_eq!(TemporalMonthDay.parse(reg, "02-29").unwrap(), "--02-29");
        assert_eq!(
            TemporalMonthDay.validate(reg, "--02-30").unwrap_err().kind,
            ErrorKind::Range
        );
        assert_eq!(
            TemporalMonthDay.validate(reg, "--04-31").unwrap_err().kind,
            ErrorKind::Range
        );
    }

    #[test]
    fn signed_period_handles_signs_and_zero() {
        let reg = Registry::builtin();
        assert_eq!(TemporalSignedPeriod.parse(reg, "-P60D").unwrap(), "-P60D");
        assert_eq!(TemporalSignedPeriod.parse(reg, "+P01M").unwrap(), "P1M");
        assert_eq!(TemporalSignedPeriod.parse(reg, "-P0D").unwrap(), "PT0S");
        assert_eq!(
            TemporalSignedPeriod.validate(reg, "-P").unwrap_err().kind,
            ErrorKind::Length
        );
    }
}
