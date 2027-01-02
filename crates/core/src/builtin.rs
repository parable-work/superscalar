//! The built-in contribution to every assembly: the hand-written impls behind
//! the catalog defs. Defs with no entry in `impls` are served by
//! `DirectiveScalar`; assembly checks that against each def's tag. The
//! built-ins declare no legacy aliases; an extension that needs flat
//! pre-namespace names supplies them through `Extension::aliases`.

use crate::catalog::names;
use crate::metadata;
use crate::registry::Scalar;
use crate::scalars;

/// Owner name the built-ins report in errors and the dump. No extension may
/// take it. Shared with `Definitions` assembly, which reports the same owner.
pub(crate) const NAME: &str = crate::definitions::BUILTIN_OWNER;

pub(crate) fn impls() -> Vec<(&'static str, Box<dyn Scalar>)> {
    vec![
        (
            names::GEO_LOCATION,
            Box::new(metadata::geo_location::GeoLocation),
        ),
        (names::CONTACT_EMAIL, Box::new(scalars::email::Email)),
        (
            names::CONTACT_PHONE_NUMBER,
            Box::new(scalars::phone_number::PhoneNumberScalar),
        ),
        (names::DESIGN_COLOR, Box::new(scalars::color::Color)),
        (
            names::EMBEDDING_VECTOR,
            Box::new(scalars::embedding_vector::EmbeddingVector),
        ),
        (
            names::FILE_MEDIA_TYPE,
            Box::new(scalars::file_media_type::FileMediaType),
        ),
        (
            names::GEO_COUNTRY_CODE,
            Box::new(scalars::geo_country_code::GeoCountryCode),
        ),
        (
            names::TEMPORAL_LOCAL_DATE_TIME,
            Box::new(scalars::temporal_local_date_time::TemporalLocalDateTime),
        ),
        (
            names::TEMPORAL_PERIOD,
            Box::new(scalars::temporal_period::TemporalPeriod),
        ),
        (
            names::FINANCE_CURRENCY,
            Box::new(scalars::finance_currency::FinanceCurrency),
        ),
        (
            names::GENERIC_DECIMAL,
            Box::new(scalars::generic_decimal::GenericDecimal),
        ),
        (names::GENERIC_JSON, Box::new(scalars::json_scalar::Json)),
        (
            names::GENERIC_STRING_MAP,
            Box::new(scalars::generic_string_map::GenericStringMap),
        ),
        (
            names::GIT_PATH_PATTERN,
            Box::new(scalars::git_path_pattern::GitPathPatternScalar),
        ),
        (
            names::NETWORK_DNS_LABEL,
            Box::new(scalars::network_dns_label::NetworkDnsLabelScalar),
        ),
        (
            names::NETWORK_URL,
            Box::new(scalars::network_url::NetworkUrlScalar),
        ),
        (
            names::IDENTITY_UUID,
            Box::new(scalars::uuid_scalar::IdentityUuid),
        ),
        (
            names::TEMPORAL_RECURRENCE_RULE,
            Box::new(scalars::recurrence_rule::TemporalRecurrenceRule),
        ),
        (
            names::TEMPORAL_DATE,
            Box::new(scalars::temporal_date::TemporalDate),
        ),
        (
            names::TEMPORAL_DATE_TIME,
            Box::new(scalars::datetime::DateTimeScalar),
        ),
        (
            names::TEMPORAL_DURATION,
            Box::new(scalars::duration::Duration),
        ),
        (
            names::TEMPORAL_MONTH,
            Box::new(scalars::temporal_month::TemporalMonth),
        ),
        (
            names::TEMPORAL_QUARTER_YEAR,
            Box::new(scalars::temporal_quarter_year::TemporalQuarterYear),
        ),
        (
            names::TEMPORAL_TIME,
            Box::new(scalars::temporal_time::TemporalTime),
        ),
        (
            names::AUTH_OTP_CODE,
            Box::new(scalars::auth_otp_code::AuthOtpCode),
        ),
        (
            names::AUTH_TOTP_SECRET,
            Box::new(scalars::auth_totp_secret::AuthTotpSecret),
        ),
        (
            names::CONTACT_EMAIL_MAILBOX,
            Box::new(scalars::contact_email_mailbox::ContactEmailMailbox),
        ),
        (
            names::CRYPTO_BASE64,
            Box::new(scalars::crypto_base64::CryptoBase64),
        ),
        (names::FILE_NAME, Box::new(scalars::file_name::FileName)),
        (
            names::FILE_RELATIVE_PATH,
            Box::new(scalars::file_relative_path::FileRelativePath),
        ),
        (
            names::FINANCE_EXCHANGE_RATE,
            Box::new(scalars::finance_rates::FinanceExchangeRate),
        ),
        (
            names::FINANCE_PERCENTAGE,
            Box::new(scalars::finance_rates::FinancePercentage),
        ),
        (
            names::FINANCE_SIGNED_PERCENTAGE,
            Box::new(scalars::finance_rates::FinanceSignedPercentage),
        ),
        (
            names::GEO_POSTAL_CODE,
            Box::new(scalars::geo_postal_code::GeoPostalCode),
        ),
        (
            names::GEO_SUBDIVISION_CODE,
            Box::new(scalars::geo_subdivision_code::GeoSubdivisionCode),
        ),
        (
            names::NETWORK_HOST,
            Box::new(scalars::network_host::NetworkHost),
        ),
        (
            names::NETWORK_ORIGIN,
            Box::new(scalars::network_host::NetworkOrigin),
        ),
        (
            names::PAYMENT_CARD_CVV,
            Box::new(scalars::payment_card::PaymentCardCvv),
        ),
        (
            names::PAYMENT_CARD_NETWORK,
            Box::new(scalars::payment_card::PaymentCardNetwork),
        ),
        (
            names::PAYMENT_CARD_NUMBER,
            Box::new(scalars::payment_card::PaymentCardNumber),
        ),
        (
            names::TEMPORAL_MONTH_DAY,
            Box::new(scalars::temporal_calendar::TemporalMonthDay),
        ),
        (
            names::TEMPORAL_SIGNED_PERIOD,
            Box::new(scalars::temporal_calendar::TemporalSignedPeriod),
        ),
        (
            names::TEMPORAL_YEAR_MONTH,
            Box::new(scalars::temporal_calendar::TemporalYearMonth),
        ),
        (names::TEXT_REGEX, Box::new(scalars::text_regex::TextRegex)),
    ]
}
