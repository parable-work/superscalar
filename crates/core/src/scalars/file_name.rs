//! File.Name: safe single filename (basename), without directory separators,
//! control characters, dot-only traversal names, or Unicode bidi overrides.

use crate::error::{ErrorKind, ScalarError};
use crate::registry::{Registry, Scalar};

fn is_bidi_control(ch: char) -> bool {
    matches!(ch, '\u{202A}'..='\u{202E}' | '\u{2066}'..='\u{2069}')
}

fn validate_file_name(input: &str) -> Result<String, ScalarError> {
    let trimmed = input.trim();
    if trimmed.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "file name must not be empty",
        ));
    }
    if trimmed.len() > 255 {
        return Err(ScalarError::new(
            ErrorKind::Length,
            format!("file name exceeds 255 UTF-8 bytes (got {})", trimmed.len()),
        ));
    }
    if trimmed == "." || trimmed == ".." {
        return Err(ScalarError::new(
            ErrorKind::Pattern,
            "dot names '.' and '..' are not valid file names",
        ));
    }
    for ch in trimmed.chars() {
        if matches!(ch, '/' | '\\') {
            return Err(ScalarError::new(
                ErrorKind::Pattern,
                "file name must not contain path separators",
            ));
        }
        if ch.is_control() || is_bidi_control(ch) {
            return Err(ScalarError::new(
                ErrorKind::Pattern,
                "file name must not contain control or bidi override characters",
            ));
        }
    }
    Ok(trimmed.to_string())
}

pub struct FileName;

impl Scalar for FileName {
    fn parse(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        validate_file_name(input)
    }

    fn normalize(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        Ok(validate_file_name(input).unwrap_or_else(|_| input.to_string()))
    }

    fn validate(&self, _registry: &Registry, input: &str) -> Result<(), ScalarError> {
        validate_file_name(input).map(|_| ())
    }
}

#[cfg(test)]
mod tests {
    use super::FileName;
    use crate::error::ErrorKind;
    use crate::registry::{Registry, Scalar};

    #[test]
    fn accepts_safe_file_names() {
        let reg = Registry::builtin();
        assert_eq!(
            FileName.parse(reg, "report-2026.pdf").unwrap(),
            "report-2026.pdf"
        );
        assert_eq!(
            FileName.parse(reg, "  invoice 01.png ").unwrap(),
            "invoice 01.png"
        );
        assert_eq!(FileName.parse(reg, ".gitignore").unwrap(), ".gitignore");
    }

    #[test]
    fn rejects_unsafe_file_names() {
        let reg = Registry::builtin();
        assert_eq!(
            FileName.validate(reg, "").unwrap_err().kind,
            ErrorKind::Empty
        );
        assert_eq!(
            FileName.validate(reg, ".").unwrap_err().kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            FileName.validate(reg, "..").unwrap_err().kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            FileName.validate(reg, "dir/file.txt").unwrap_err().kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            FileName.validate(reg, "dir\\file.txt").unwrap_err().kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            FileName.validate(reg, "gpj.\u{202E}exe").unwrap_err().kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            FileName.validate(reg, &"a".repeat(256)).unwrap_err().kind,
            ErrorKind::Length
        );
    }
}
