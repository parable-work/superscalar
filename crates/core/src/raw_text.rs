//! The text of one JSON value, captured without interpreting it.

use std::borrow::Cow;
use std::fmt;

use serde::de::{Error, MapAccess, Unexpected, Visitor};
use serde::{Deserialize, Deserializer};

/// The name serde_json's deserializers answer with a value's text, and the one
/// key of the map they hand it over in.
const TOKEN: &str = "$serde_json::private::RawValue";

/// What `serde_json::value::RawValue` captures, without its limit on content.
///
/// Since 1.0.157 serde_json checks the text again when it builds a `RawValue`
/// and refuses any object whose first key is `RawValue`'s own marker name
/// ("unsupported nesting of RawValue"). Such an object is valid JSON, and the
/// scalars that capture text do it to keep those keys literal, so they ask for
/// the text themselves. The text deserializer has checked the grammar by the
/// time it hands the text over; `serde_json::from_value` serializes the value.
///
/// The request needs serde_json's `raw_value` feature. Without it, or with a
/// deserializer from another format, it fails as `RawValue` does.
pub(crate) struct RawText<'de>(Cow<'de, str>);

impl RawText<'_> {
    /// The value's text. Captured from JSON text, it has no whitespace around
    /// it and is never empty.
    pub(crate) fn get(&self) -> &str {
        &self.0
    }
}

impl<'de> Deserialize<'de> for RawText<'de> {
    fn deserialize<D: Deserializer<'de>>(deserializer: D) -> Result<Self, D::Error> {
        deserializer.deserialize_newtype_struct(TOKEN, RawTextVisitor)
    }
}

struct RawTextVisitor;

impl<'de> Visitor<'de> for RawTextVisitor {
    type Value = RawText<'de>;

    fn expecting(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        formatter.write_str("any valid JSON value")
    }

    fn visit_map<M: MapAccess<'de>>(self, mut entries: M) -> Result<Self::Value, M::Error> {
        if entries.next_key::<&'de str>()? != Some(TOKEN) {
            return Err(M::Error::invalid_type(Unexpected::Map, &self));
        }
        entries
            .next_value::<Text<'de>>()
            .map(|text| RawText(text.0))
    }
}

/// Borrows the text when the input allows it.
#[derive(Deserialize)]
#[serde(transparent)]
struct Text<'a>(#[serde(borrow)] Cow<'a, str>);

#[cfg(test)]
mod tests {
    use super::RawText;
    use serde::Deserialize;
    use std::borrow::Cow;

    const MARKERS: [&str; 4] = [
        r#"{"$serde_json::private::RawValue":"true"}"#,
        r#"{"\u0024serde_json::private::RawValue":"not JSON","x":[]}"#,
        r#"[{"a":{"$serde_json::private::RawValue":null}}]"#,
        r#"{"$serde_json::private::Number":"1"}"#,
    ];

    #[test]
    fn captures_the_text_as_written_and_borrows_it() {
        for text in MARKERS
            .into_iter()
            .chain([r#"{"a" : [1.50, "\u0041"]}"#, "-0", "null"])
        {
            let padded = format!(" \n{text}\t ");
            let raw: RawText = serde_json::from_str(&padded).expect(text);
            assert_eq!(raw.get(), text);
            assert!(matches!(raw.0, Cow::Borrowed(_)), "{text}");
        }
    }

    #[test]
    fn captures_a_value_as_its_text() {
        let value = serde_json::json!({"$serde_json::private::RawValue": "true"});
        let raw = RawText::deserialize(value.clone()).expect("a value");
        assert_eq!(raw.get(), value.to_string());
    }

    #[test]
    fn refuses_text_that_is_not_json() {
        for text in ["", " ", "{", "[1,]", "{\"a\"}", "01", "NaN", "1 2"] {
            assert!(serde_json::from_str::<RawText>(text).is_err(), "{text:?}");
        }
    }

    /// A deserializer that does not know the request must not pass its own
    /// data off as captured text.
    #[test]
    fn refuses_other_deserializers() {
        use serde::de::value::{Error, MapDeserializer, StrDeserializer};
        let map = MapDeserializer::<_, Error>::new([("a", "1")].into_iter());
        assert!(RawText::deserialize(map).is_err());
        assert!(RawText::deserialize(StrDeserializer::<Error>::new("1")).is_err());
    }
}
