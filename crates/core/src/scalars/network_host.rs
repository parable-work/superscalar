//! Network.Host and Network.Origin.
//!
//! - `Network.Host`: a bare network host without scheme, port, or path
//!   (`localhost`, an RFC 1035 domain name, or an IPv4/IPv6 address),
//!   normalized to lowercase with any trailing root dot stripped.
//! - `Network.Origin`: an HTTP or HTTPS web origin (`scheme://host[:port]`)
//!   with no path, query, or fragment; scheme and host are normalized to
//!   lowercase and bracketed IPv6 literals are preserved.

use crate::error::{ErrorKind, ScalarError};
use crate::registry::{Registry, Scalar};
use std::net::IpAddr;

fn is_valid_dns_label(label: &str) -> bool {
    let bytes = label.as_bytes();
    if bytes.is_empty() || bytes.len() > 63 {
        return false;
    }
    if bytes[0] == b'-' || bytes[bytes.len() - 1] == b'-' {
        return false;
    }
    bytes
        .iter()
        .all(|b| b.is_ascii_alphanumeric() || *b == b'-')
}

fn is_valid_domain_or_localhost(host: &str) -> bool {
    if host == "localhost" {
        return true;
    }
    if host.is_empty() || host.len() > 253 || !host.contains('.') {
        return false;
    }
    let labels: Vec<&str> = host.split('.').collect();
    if labels.iter().any(|label| !is_valid_dns_label(label)) {
        return false;
    }
    // Reject all-numeric top-level labels (which look like malformed IPv4).
    let last = labels[labels.len() - 1];
    !last.bytes().all(|b| b.is_ascii_digit())
}

fn canonical_host(input: &str) -> Result<String, ScalarError> {
    let trimmed = input.trim();
    if trimmed.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "network host must not be empty",
        ));
    }
    if trimmed.contains("://") || trimmed.contains('/') || trimmed.chars().any(char::is_whitespace)
    {
        return Err(ScalarError::new(
            ErrorKind::Pattern,
            format!("network host must not contain scheme, path, or whitespace: {trimmed}"),
        ));
    }

    // Bare IPv4 or IPv6 literal.
    if let Ok(ip) = trimmed.parse::<IpAddr>() {
        return Ok(ip.to_string());
    }

    // Strip a single optional DNS root dot and normalize ASCII lowercase.
    let lower = trimmed.to_ascii_lowercase();
    let without_dot = lower.strip_suffix('.').unwrap_or(&lower);
    if is_valid_domain_or_localhost(without_dot) {
        return Ok(without_dot.to_string());
    }

    Err(ScalarError::new(
        ErrorKind::Pattern,
        format!("invalid network host: {trimmed}"),
    ))
}

fn canonical_origin(input: &str) -> Result<String, ScalarError> {
    let trimmed = input.trim();
    if trimmed.is_empty() {
        return Err(ScalarError::new(
            ErrorKind::Empty,
            "network origin must not be empty",
        ));
    }
    if trimmed.chars().any(|c| c.is_whitespace() || c.is_control()) {
        return Err(ScalarError::new(
            ErrorKind::Pattern,
            "network origin must not contain whitespace or control characters",
        ));
    }
    let Some((scheme_raw, authority)) = trimmed.split_once("://") else {
        return Err(ScalarError::new(
            ErrorKind::Pattern,
            format!("network origin must start with http:// or https://: {trimmed}"),
        ));
    };
    let scheme = scheme_raw.to_ascii_lowercase();
    if scheme != "http" && scheme != "https" {
        return Err(ScalarError::new(
            ErrorKind::Pattern,
            format!("network origin scheme must be http or https, got {scheme_raw}"),
        ));
    }
    if authority.is_empty()
        || authority.contains('/')
        || authority.contains('?')
        || authority.contains('#')
        || authority.contains('@')
    {
        return Err(ScalarError::new(
            ErrorKind::Pattern,
            format!(
                "network origin must not include userinfo, path, query, or fragment: {trimmed}"
            ),
        ));
    }

    let (host_out, port_opt) = if let Some(rest) = authority.strip_prefix('[') {
        let Some((ip_raw, after_bracket)) = rest.split_once(']') else {
            return Err(ScalarError::new(
                ErrorKind::Parse,
                format!("unclosed IPv6 literal in origin: {trimmed}"),
            ));
        };
        let ip: std::net::Ipv6Addr = ip_raw.parse().map_err(|_| {
            ScalarError::new(
                ErrorKind::Pattern,
                format!("invalid IPv6 host in origin: {ip_raw}"),
            )
        })?;
        let port = if after_bracket.is_empty() {
            None
        } else if let Some(port_raw) = after_bracket.strip_prefix(':') {
            Some(parse_port(port_raw)?)
        } else {
            return Err(ScalarError::new(
                ErrorKind::Pattern,
                format!("unexpected suffix after IPv6 literal: {after_bracket}"),
            ));
        };
        (format!("[{ip}]"), port)
    } else if let Some((host_raw, port_raw)) = authority.rsplit_once(':') {
        let host = canonical_host(host_raw)?;
        if host.contains(':') {
            return Err(ScalarError::new(
                ErrorKind::Pattern,
                "IPv6 host in origin must be enclosed in brackets",
            ));
        }
        (host, Some(parse_port(port_raw)?))
    } else {
        let host = canonical_host(authority)?;
        if host.contains(':') {
            return Err(ScalarError::new(
                ErrorKind::Pattern,
                "IPv6 host in origin must be enclosed in brackets",
            ));
        }
        (host, None)
    };

    match port_opt {
        Some(port) => Ok(format!("{scheme}://{host_out}:{port}")),
        None => Ok(format!("{scheme}://{host_out}")),
    }
}

fn parse_port(raw: &str) -> Result<u16, ScalarError> {
    if raw.is_empty() || !raw.bytes().all(|b| b.is_ascii_digit()) {
        return Err(ScalarError::new(
            ErrorKind::Pattern,
            format!("invalid port in origin: {raw}"),
        ));
    }
    if raw.len() > 1 && raw.starts_with('0') {
        return Err(ScalarError::new(
            ErrorKind::Pattern,
            format!("port must not have leading zeros: {raw}"),
        ));
    }
    let port: u16 = raw.parse().map_err(|_| {
        ScalarError::new(
            ErrorKind::Range,
            format!("port out of range 1..=65535: {raw}"),
        )
    })?;
    if port == 0 {
        return Err(ScalarError::new(
            ErrorKind::Range,
            "port must be between 1 and 65535",
        ));
    }
    Ok(port)
}

pub struct NetworkHost;

impl Scalar for NetworkHost {
    fn parse(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        canonical_host(input)
    }

    fn normalize(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        Ok(canonical_host(input).unwrap_or_else(|_| input.to_string()))
    }

    fn validate(&self, _registry: &Registry, input: &str) -> Result<(), ScalarError> {
        canonical_host(input).map(|_| ())
    }
}

pub struct NetworkOrigin;

impl Scalar for NetworkOrigin {
    fn parse(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        canonical_origin(input)
    }

    fn normalize(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        Ok(canonical_origin(input).unwrap_or_else(|_| input.to_string()))
    }

    fn validate(&self, _registry: &Registry, input: &str) -> Result<(), ScalarError> {
        canonical_origin(input).map(|_| ())
    }
}

#[cfg(test)]
mod tests {
    use super::{NetworkHost, NetworkOrigin};
    use crate::error::ErrorKind;
    use crate::registry::{Registry, Scalar};

    #[test]
    fn host_accepts_domains_ips_and_localhost() {
        let reg = Registry::builtin();
        assert_eq!(
            NetworkHost.parse(reg, "Example.COM.").unwrap(),
            "example.com"
        );
        assert_eq!(NetworkHost.parse(reg, "localhost").unwrap(), "localhost");
        assert_eq!(NetworkHost.parse(reg, "127.0.0.1").unwrap(), "127.0.0.1");
        assert_eq!(
            NetworkHost.parse(reg, "2001:DB8::1").unwrap(),
            "2001:db8::1"
        );
        assert_eq!(
            NetworkHost
                .validate(reg, "https://example.com")
                .unwrap_err()
                .kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            NetworkHost
                .validate(reg, "example.com:443")
                .unwrap_err()
                .kind,
            ErrorKind::Pattern
        );
    }

    #[test]
    fn origin_accepts_scheme_host_and_optional_port_only() {
        let reg = Registry::builtin();
        assert_eq!(
            NetworkOrigin.parse(reg, "HTTPS://Example.COM").unwrap(),
            "https://example.com"
        );
        assert_eq!(
            NetworkOrigin.parse(reg, "http://localhost:8080").unwrap(),
            "http://localhost:8080"
        );
        assert_eq!(
            NetworkOrigin.parse(reg, "http://[::1]:3000").unwrap(),
            "http://[::1]:3000"
        );
        assert_eq!(
            NetworkOrigin
                .validate(reg, "https://example.com/")
                .unwrap_err()
                .kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            NetworkOrigin
                .validate(reg, "https://example.com/path")
                .unwrap_err()
                .kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            NetworkOrigin
                .validate(reg, "https://example.com:0")
                .unwrap_err()
                .kind,
            ErrorKind::Range
        );
    }
}
