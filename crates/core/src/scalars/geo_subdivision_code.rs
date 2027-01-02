//! Geo.SubdivisionCode: ISO 3166-2 principal subdivision code (`CC-XXX`).
//!
//! Shape (`^[A-Z]{2}-[A-Z0-9]{1,3}$`) is checked via `DirectiveScalar`, and
//! the two-letter country prefix must be an officially assigned ISO 3166-1
//! alpha-2 code from `geo_country_code::COUNTRY_CODES`. Input is canonical as
//! given: lowercase and surrounding whitespace are refused.

use crate::directive::DirectiveScalar;
use crate::error::{ErrorKind, ScalarError};
use crate::registry::{Registry, Scalar};
use crate::scalars::geo_country_code;
use once_cell::sync::Lazy;

static ENGINE: Lazy<DirectiveScalar> = Lazy::new(|| {
    DirectiveScalar::from_def(crate::registry::scalar_def(
        crate::catalog::names::GEO_SUBDIVISION_CODE,
    ))
});

pub struct GeoSubdivisionCode;

impl Scalar for GeoSubdivisionCode {
    fn validate(&self, registry: &Registry, input: &str) -> Result<(), ScalarError> {
        ENGINE.validate(registry, input)?;
        let country = &input[..2];
        if !geo_country_code::is_assigned(country) {
            return Err(ScalarError::new(
                ErrorKind::Enum,
                format!("unknown ISO 3166-1 country prefix in subdivision code: {country}"),
            ));
        }
        Ok(())
    }

    fn normalize(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
        Ok(input.to_string())
    }

    fn parse(&self, registry: &Registry, input: &str) -> Result<String, ScalarError> {
        self.validate(registry, input)?;
        Ok(input.to_string())
    }
}

#[cfg(test)]
mod tests {
    use super::GeoSubdivisionCode;
    use crate::error::ErrorKind;
    use crate::registry::{Registry, Scalar};

    #[test]
    fn validates_iso_3166_2_subdivision_codes() {
        let reg = Registry::builtin();
        assert_eq!(GeoSubdivisionCode.parse(reg, "US-NY").unwrap(), "US-NY");
        assert_eq!(GeoSubdivisionCode.parse(reg, "CA-ON").unwrap(), "CA-ON");
        assert_eq!(GeoSubdivisionCode.parse(reg, "GB-ENG").unwrap(), "GB-ENG");
        assert_eq!(GeoSubdivisionCode.parse(reg, "JP-13").unwrap(), "JP-13");
        assert_eq!(GeoSubdivisionCode.parse(reg, "FR-75C").unwrap(), "FR-75C");
    }

    #[test]
    fn rejects_invalid_subdivision_codes() {
        let reg = Registry::builtin();
        assert_eq!(
            GeoSubdivisionCode.validate(reg, "XX-01").unwrap_err().kind,
            ErrorKind::Enum
        );
        assert_eq!(
            GeoSubdivisionCode.validate(reg, "us-ny").unwrap_err().kind,
            ErrorKind::Pattern
        );
        assert_eq!(
            GeoSubdivisionCode
                .validate(reg, "US-ABCD")
                .unwrap_err()
                .kind,
            ErrorKind::Length
        );
        assert_eq!(
            GeoSubdivisionCode.validate(reg, "NY").unwrap_err().kind,
            ErrorKind::Length
        );
    }
}
