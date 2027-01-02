//! Text.Regex: a non-empty regular expression pattern accepted by Rust's
//! linear-time `regex` engine (guaranteeing syntax validity and rejecting
//! catastrophic backtracking constructs such as backreferences and lookaround).

use crate::error::{ErrorKind, ScalarError};
use crate::registry::{Registry, Scalar};
use regex::Regex;

fn validate_regex(input: &str) -> Result<(), ScalarError> {
    if input.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "regular expression must not be empty",
        ));
    }
    if input.len() > 2048 {
        return Err(ScalarError::new(
            ErrorKind::Length,
            format!(
                "regular expression exceeds 2048 bytes (got {})",
                input.len()
            ),
        ));
    }
    Regex::new(input).map_err(|err| {
        ScalarError::new(
            ErrorKind::Parse,
            format!("invalid regular expression: {err}"),
        )
    })?;
    Ok(())
}

pub struct TextRegex;

impl Scalar for TextRegex {
    fn parse(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        validate_regex(input)?;
        Ok(input.to_string())
    }

    fn normalize(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        Ok(input.to_string())
    }

    fn validate(&self, _registry: &Registry, input: &str) -> Result<(), ScalarError> {
        validate_regex(input)
    }
}

#[cfg(test)]
mod tests {
    use super::TextRegex;
    use crate::error::ErrorKind;
    use crate::registry::{Registry, Scalar};

    #[test]
    fn validates_regex_syntax() {
        let reg = Registry::builtin();
        assert_eq!(TextRegex.parse(reg, "^[a-z]+$").unwrap(), "^[a-z]+$");
        assert_eq!(
            TextRegex.parse(reg, "(?i)receipt|invoice").unwrap(),
            "(?i)receipt|invoice"
        );
        assert_eq!(
            TextRegex.validate(reg, "").unwrap_err().kind,
            ErrorKind::Empty
        );
        assert_eq!(
            TextRegex.validate(reg, "[unclosed").unwrap_err().kind,
            ErrorKind::Parse
        );
        assert_eq!(
            TextRegex.validate(reg, "(a)\\1").unwrap_err().kind,
            ErrorKind::Parse
        );
    }
}
