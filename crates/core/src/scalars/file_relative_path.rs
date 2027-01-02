//! File.RelativePath: safe normalized POSIX relative file path.
//!
//! Strips optional leading `./` prefixes and rejects absolute paths, trailing
//! slashes, backslashes, control or bidi override characters, empty segments
//! (`//`), and dot-only segments (`.`, `..`, `...`).

use crate::error::{ErrorKind, ScalarError};
use crate::registry::{Registry, Scalar};

fn is_bidi_control(ch: char) -> bool {
    matches!(ch, '\u{202A}'..='\u{202E}' | '\u{2066}'..='\u{2069}')
}

fn canonical(input: &str) -> Result<String, ScalarError> {
    let mut cleaned = input.trim();
    if cleaned.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "relative path must not be empty",
        ));
    }
    if cleaned.contains('\\') {
        return Err(ScalarError::new(
            ErrorKind::Pattern,
            "relative path must use forward slashes, not backslashes",
        ));
    }
    if cleaned
        .chars()
        .any(|ch| ch.is_control() || is_bidi_control(ch))
    {
        return Err(ScalarError::new(
            ErrorKind::Pattern,
            "relative path must not contain control or bidi override characters",
        ));
    }
    while let Some(rest) = cleaned.strip_prefix("./") {
        cleaned = rest;
    }
    if cleaned.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "relative path must not be empty",
        ));
    }
    if cleaned.starts_with('/') {
        return Err(ScalarError::new(
            ErrorKind::Pattern,
            "relative path must not start with '/'",
        ));
    }
    if cleaned.ends_with('/') {
        return Err(ScalarError::new(
            ErrorKind::Pattern,
            "relative path must not end with '/'",
        ));
    }
    if cleaned.len() > 1024 {
        return Err(ScalarError::new(
            ErrorKind::Length,
            format!("relative path exceeds 1024 bytes (got {})", cleaned.len()),
        ));
    }

    for segment in cleaned.split('/') {
        if segment.is_empty() {
            return Err(ScalarError::new(
                ErrorKind::Pattern,
                "relative path must not contain empty segments",
            ));
        }
        if segment.len() > 255 {
            return Err(ScalarError::new(
                ErrorKind::Length,
                "relative path segment exceeds 255 bytes",
            ));
        }
        if segment.bytes().all(|b| b == b'.') {
            return Err(ScalarError::new(
                ErrorKind::Pattern,
                format!("relative path must not contain dot-only segment {segment:?}"),
            ));
        }
    }

    Ok(cleaned.to_string())
}

pub struct FileRelativePath;

impl Scalar for FileRelativePath {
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
    use super::FileRelativePath;
    use crate::error::ErrorKind;
    use crate::registry::{Registry, Scalar};

    #[test]
    fn accepts_and_normalizes_relative_paths() {
        let reg = Registry::builtin();
        assert_eq!(
            FileRelativePath.parse(reg, "scripts/run.ts").unwrap(),
            "scripts/run.ts"
        );
        assert_eq!(
            FileRelativePath.parse(reg, "./docs/readme.md").unwrap(),
            "docs/readme.md"
        );
        assert_eq!(
            FileRelativePath.parse(reg, "././a/b/.env.example").unwrap(),
            "a/b/.env.example"
        );
    }

    #[test]
    fn rejects_traversal_and_unsafe_paths() {
        let reg = Registry::builtin();
        assert_eq!(
            FileRelativePath.validate(reg, "").unwrap_err().kind,
            ErrorKind::Empty
        );
        assert_eq!(
            FileRelativePath
                .validate(reg, "/etc/passwd")
                .unwrap_err()
                .kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            FileRelativePath
                .validate(reg, "../secret.txt")
                .unwrap_err()
                .kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            FileRelativePath.validate(reg, "a/../b").unwrap_err().kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            FileRelativePath.validate(reg, "a//b").unwrap_err().kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            FileRelativePath.validate(reg, "dir/").unwrap_err().kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            FileRelativePath.validate(reg, "a\\b.txt").unwrap_err().kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            FileRelativePath.validate(reg, "a/.../b").unwrap_err().kind,
            ErrorKind::Pattern
        );
    }
}
