// @generated; do not edit

package superscalar

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ScalarMetadata describes a single scalar type's identity and validation surface.
type ScalarMetadata struct {
	CanonicalName      string
	Symbol             string
	Primitive          string
	Description        string
	TypeScriptType     string
	PythonType         string
	RustType           string
	GoType             string
	SQLType            string
	JSONSchemaType     string
	Format             string
	MaxLength          int
	MinLength          int
	Maximum            *int64
	Minimum            *int64
	Pattern            string
	HasCustomNormalize bool
	HasCustomParse     bool
	HasCustomValidate  bool
	HasValidator       bool
	Examples           []string
	// Comparability equivalence class, empty when the scalar has none.
	// Field equality is NOT the comparability relation: absent is encoded
	// here as the empty string, which is also the zero value a failed map
	// lookup returns, so comparing two fields answers true for every pair
	// of unclassed scalars and for every pair of names that do not exist.
	// The relation is ComparableWith below, mirroring the Rust core's
	// Registry::comparable_with.
	ComparabilityClass string
	IsSortable         bool
	// CaseInsensitive is the def's case_insensitive flag.
	CaseInsensitive bool
	// ReservedWords are the values the def reserves, empty when it has none.
	ReservedWords []string
	// ReservedWordsCaseInsensitive and ReservedWordsMatchPartial are the def's
	// reserved_words_case_insensitive and reserved_words_match_partial flags.
	ReservedWordsCaseInsensitive bool
	ReservedWordsMatchPartial    bool
	// LargeText is the def's large_text flag: a value of this scalar is
	// likely large, the way SQL TEXT differs from VARCHAR(n).
	LargeText bool
}

func scalarInt64Ptr(value int64) *int64 {
	return &value
}

type ScalarPattern string

func (p ScalarPattern) String() string {
	return string(p)
}

func (p ScalarPattern) MatchString(value string) bool {
	matched, err := regexp.MatchString(string(p), value)
	return err == nil && matched
}

// Canonical scalar names, one constant per registry entry. A scalar's name is
// its identity: every call into the core passes it.
const (
	scalarNameAITokenCount                 = "AI.TokenCount"
	scalarNameAgentSkillName               = "AgentSkill.Name"
	scalarNameAuthJWT                      = "Auth.JWT"
	scalarNameAuthOtpCode                  = "Auth.OtpCode"
	scalarNameAuthPassword                 = "Auth.Password"
	scalarNameAuthTotpSecret               = "Auth.TotpSecret"
	scalarNameContactEmail                 = "Contact.Email"
	scalarNameContactEmailMailbox          = "Contact.EmailMailbox"
	scalarNameContactPhoneNumber           = "Contact.PhoneNumber"
	scalarNameCryptoBase64                 = "Crypto.Base64"
	scalarNameCryptoEd25519SignatureBase64 = "Crypto.Ed25519SignatureBase64"
	scalarNameCryptoPrefixedSHA256         = "Crypto.PrefixedSHA256"
	scalarNameCryptoRSAPrivateKey          = "Crypto.RSAPrivateKey"
	scalarNameCryptoRSAPublicKey           = "Crypto.RSAPublicKey"
	scalarNameCryptoSHA256                 = "Crypto.SHA256"
	scalarNameDesignColor                  = "Design.Color"
	scalarNameEmbeddingVector              = "Embedding.Vector"
	scalarNameFileMediaType                = "File.MediaType"
	scalarNameFileName                     = "File.Name"
	scalarNameFileRelativePath             = "File.RelativePath"
	scalarNameFileSizeBytes                = "File.SizeBytes"
	scalarNameFinanceCurrency              = "Finance.Currency"
	scalarNameFinanceExchangeRate          = "Finance.ExchangeRate"
	scalarNameFinanceMicroUSD              = "Finance.MicroUSD"
	scalarNameFinanceMoney                 = "Finance.Money"
	scalarNameFinancePercentage            = "Finance.Percentage"
	scalarNameFinanceSignedMoney           = "Finance.SignedMoney"
	scalarNameFinanceSignedPercentage      = "Finance.SignedPercentage"
	scalarNameGenericBoolean               = "Generic.Boolean"
	scalarNameGenericCount                 = "Generic.Count"
	scalarNameGenericDecimal               = "Generic.Decimal"
	scalarNameGenericFloat64               = "Generic.Float64"
	scalarNameGenericFraction              = "Generic.Fraction"
	scalarNameGenericInt64                 = "Generic.Int64"
	scalarNameGenericJSON                  = "Generic.JSON"
	scalarNameGenericProbability           = "Generic.Probability"
	scalarNameGenericStringMap             = "Generic.StringMap"
	scalarNameGenericText                  = "Generic.Text"
	scalarNameGeoCountryCode               = "Geo.CountryCode"
	scalarNameGeoLocation                  = "Geo.Location"
	scalarNameGeoPostalCode                = "Geo.PostalCode"
	scalarNameGeoSubdivisionCode           = "Geo.SubdivisionCode"
	scalarNameGitObjectID                  = "Git.ObjectID"
	scalarNameGitPathPattern               = "Git.PathPattern"
	scalarNameIdentityName                 = "Identity.Name"
	scalarNameIdentitySlug                 = "Identity.Slug"
	scalarNameIdentityUUID                 = "Identity.UUID"
	scalarNameIdentityUserID               = "Identity.UserID"
	scalarNameLocalizationLocale           = "Localization.Locale"
	scalarNameNetworkDnsLabel              = "Network.DnsLabel"
	scalarNameNetworkDomainName            = "Network.DomainName"
	scalarNameNetworkHost                  = "Network.Host"
	scalarNameNetworkIpAddress             = "Network.IpAddress"
	scalarNameNetworkOrigin                = "Network.Origin"
	scalarNameNetworkPort                  = "Network.Port"
	scalarNameNetworkUri                   = "Network.Uri"
	scalarNameNetworkUrl                   = "Network.Url"
	scalarNameOrderingRank                 = "Ordering.Rank"
	scalarNamePaginationLimit              = "Pagination.Limit"
	scalarNamePaginationOffset             = "Pagination.Offset"
	scalarNamePaymentCardCvv               = "Payment.CardCvv"
	scalarNamePaymentCardLast4             = "Payment.CardLast4"
	scalarNamePaymentCardNetwork           = "Payment.CardNetwork"
	scalarNamePaymentCardNumber            = "Payment.CardNumber"
	scalarNameTemporalCronExpression       = "Temporal.CronExpression"
	scalarNameTemporalDate                 = "Temporal.Date"
	scalarNameTemporalDateTime             = "Temporal.DateTime"
	scalarNameTemporalDayOfMonth           = "Temporal.DayOfMonth"
	scalarNameTemporalDays                 = "Temporal.Days"
	scalarNameTemporalDuration             = "Temporal.Duration"
	scalarNameTemporalFractionalSeconds    = "Temporal.FractionalSeconds"
	scalarNameTemporalHours                = "Temporal.Hours"
	scalarNameTemporalLocalDateTime        = "Temporal.LocalDateTime"
	scalarNameTemporalMilliseconds         = "Temporal.Milliseconds"
	scalarNameTemporalMinutes              = "Temporal.Minutes"
	scalarNameTemporalMonth                = "Temporal.Month"
	scalarNameTemporalMonthDay             = "Temporal.MonthDay"
	scalarNameTemporalMonths               = "Temporal.Months"
	scalarNameTemporalPeriod               = "Temporal.Period"
	scalarNameTemporalQuarter              = "Temporal.Quarter"
	scalarNameTemporalQuarterYear          = "Temporal.QuarterYear"
	scalarNameTemporalRecurrenceRule       = "Temporal.RecurrenceRule"
	scalarNameTemporalSeconds              = "Temporal.Seconds"
	scalarNameTemporalSignedPeriod         = "Temporal.SignedPeriod"
	scalarNameTemporalTime                 = "Temporal.Time"
	scalarNameTemporalTimeZone             = "Temporal.TimeZone"
	scalarNameTemporalYear                 = "Temporal.Year"
	scalarNameTemporalYearMonth            = "Temporal.YearMonth"
	scalarNameTemporalYears                = "Temporal.Years"
	scalarNameTextMarkdown                 = "Text.Markdown"
	scalarNameTextRegex                    = "Text.Regex"
	scalarNameTextSql                      = "Text.Sql"
	scalarNameTextUtf16Offset              = "Text.Utf16Offset"
	scalarNameTextUtf8ByteOffset           = "Text.Utf8ByteOffset"
	scalarNameVersionMSIX                  = "Version.MSIX"
	scalarNameVersionRevision              = "Version.Revision"
	scalarNameVersionSemVer                = "Version.SemVer"
)

// VALID_SCALARS lists every canonical scalar name in the registry, sorted.
var VALID_SCALARS = []string{
	string("AI.TokenCount"),
	string("AgentSkill.Name"),
	string("Auth.JWT"),
	string("Auth.OtpCode"),
	string("Auth.Password"),
	string("Auth.TotpSecret"),
	string("Contact.Email"),
	string("Contact.EmailMailbox"),
	string("Contact.PhoneNumber"),
	string("Crypto.Base64"),
	string("Crypto.Ed25519SignatureBase64"),
	string("Crypto.PrefixedSHA256"),
	string("Crypto.RSAPrivateKey"),
	string("Crypto.RSAPublicKey"),
	string("Crypto.SHA256"),
	string("Design.Color"),
	string("Embedding.Vector"),
	string("File.MediaType"),
	string("File.Name"),
	string("File.RelativePath"),
	string("File.SizeBytes"),
	string("Finance.Currency"),
	string("Finance.ExchangeRate"),
	string("Finance.MicroUSD"),
	string("Finance.Money"),
	string("Finance.Percentage"),
	string("Finance.SignedMoney"),
	string("Finance.SignedPercentage"),
	string("Generic.Boolean"),
	string("Generic.Count"),
	string("Generic.Decimal"),
	string("Generic.Float64"),
	string("Generic.Fraction"),
	string("Generic.Int64"),
	string("Generic.JSON"),
	string("Generic.Probability"),
	string("Generic.StringMap"),
	string("Generic.Text"),
	string("Geo.CountryCode"),
	string("Geo.Location"),
	string("Geo.PostalCode"),
	string("Geo.SubdivisionCode"),
	string("Git.ObjectID"),
	string("Git.PathPattern"),
	string("Identity.Name"),
	string("Identity.Slug"),
	string("Identity.UUID"),
	string("Identity.UserID"),
	string("Localization.Locale"),
	string("Network.DnsLabel"),
	string("Network.DomainName"),
	string("Network.Host"),
	string("Network.IpAddress"),
	string("Network.Origin"),
	string("Network.Port"),
	string("Network.Uri"),
	string("Network.Url"),
	string("Ordering.Rank"),
	string("Pagination.Limit"),
	string("Pagination.Offset"),
	string("Payment.CardCvv"),
	string("Payment.CardLast4"),
	string("Payment.CardNetwork"),
	string("Payment.CardNumber"),
	string("Temporal.CronExpression"),
	string("Temporal.Date"),
	string("Temporal.DateTime"),
	string("Temporal.DayOfMonth"),
	string("Temporal.Days"),
	string("Temporal.Duration"),
	string("Temporal.FractionalSeconds"),
	string("Temporal.Hours"),
	string("Temporal.LocalDateTime"),
	string("Temporal.Milliseconds"),
	string("Temporal.Minutes"),
	string("Temporal.Month"),
	string("Temporal.MonthDay"),
	string("Temporal.Months"),
	string("Temporal.Period"),
	string("Temporal.Quarter"),
	string("Temporal.QuarterYear"),
	string("Temporal.RecurrenceRule"),
	string("Temporal.Seconds"),
	string("Temporal.SignedPeriod"),
	string("Temporal.Time"),
	string("Temporal.TimeZone"),
	string("Temporal.Year"),
	string("Temporal.YearMonth"),
	string("Temporal.Years"),
	string("Text.Markdown"),
	string("Text.Regex"),
	string("Text.Sql"),
	string("Text.Utf16Offset"),
	string("Text.Utf8ByteOffset"),
	string("Version.MSIX"),
	string("Version.Revision"),
	string("Version.SemVer"),
}

var validScalarsMap = func() map[string]struct{} {
	m := make(map[string]struct{}, len(VALID_SCALARS))
	for _, scalar := range VALID_SCALARS {
		m[scalar] = struct{}{}
	}
	return m
}()

// AI.TokenCount - "Number of tokens processed by a model"
type AITokenCount int64

// AgentSkill.Name - "Portable Agent Skills directory and frontmatter name"
type AgentSkillName string

// Auth.JWT - "JSON Web Token string"
type AuthJWT string

// Auth.OtpCode - "Numeric one-time verification code (6 to 8 ASCII digits)"
type AuthOtpCode string

// Auth.Password - "User password (minimum 8 characters)"
type AuthPassword string

// Auth.TotpSecret - "RFC 4648 Base32 TOTP shared secret or otpauth://totp/ URI"
type AuthTotpSecret string

// Contact.Email - "An email address"
type ContactEmail string

// Contact.EmailMailbox - "RFC 5322 email mailbox with optional display name (e.g., Ada Lovelace <ada@example.com>)"
type ContactEmailMailbox string

// Contact.PhoneNumber - "Phone number in E.164 format"
type ContactPhoneNumber string

// Crypto.Base64 - "Canonical RFC 4648 standard Base64 encoding of non-empty bytes"
type CryptoBase64 string

// Crypto.Ed25519SignatureBase64 - "Ed25519 signature in padded standard Base64"
type CryptoEd25519SignatureBase64 string

// Crypto.PrefixedSHA256 - "Algorithm-prefixed SHA-256 digest"
type CryptoPrefixedSHA256 string

// Crypto.RSAPrivateKey - "RSA private key in PEM format"
type CryptoRSAPrivateKey string

// Crypto.RSAPublicKey - "RSA public key in PEM format"
type CryptoRSAPublicKey string

// Crypto.SHA256 - "Lowercase hexadecimal SHA-256 digest"
type CryptoSHA256 string

// Design.Color - "CSS color value normalized to 8-digit RGBA hex format (#RRGGBBAA)"
type DesignColor string

// Embedding.Vector - "Fixed-dimensional float32 vector"
type EmbeddingVector []float32

// File.MediaType - "IANA media type (MIME type): type/subtype with optional parameters, normalized to lowercase (e.g., image/png, text/csv;charset=utf-8)"
type FileMediaType string

// File.Name - "Safe single filename (basename) without path separators, control characters, or bidi overrides"
type FileName string

// File.RelativePath - "Normalized POSIX relative file path without traversal segments or backslashes"
type FileRelativePath string

// File.SizeBytes - "File size in bytes (non-negative, BIGINT-backed)"
type FileSizeBytes int64

// Finance.Currency - "ISO 4217 alphabetic currency code active on List One (e.g., USD, EUR, JPY)"
type FinanceCurrency string

// Finance.ExchangeRate - "Strictly positive exact decimal currency exchange rate carried as text"
type FinanceExchangeRate string

// Finance.MicroUSD - "Signed amount in millionths of a US dollar"
type FinanceMicroUSD int64

// Finance.Money - "Monetary amount in smallest currency unit (e.g., cents for USD)"
type FinanceMoney int64

// Finance.Percentage - "Non-negative exact decimal percentage carried as text (e.g., 6.375 for 6.375%)"
type FinancePercentage string

// Finance.SignedMoney - "Signed monetary amount in smallest currency unit (e.g., cents for USD)"
type FinanceSignedMoney int64

// Finance.SignedPercentage - "Signed exact decimal percentage carried as text (e.g., -2.5 for -2.5%)"
type FinanceSignedPercentage string

// Generic.Boolean - "True or false"
type GenericBoolean bool

// Generic.Count - "Nonnegative count of items"
type GenericCount int64

// Generic.Decimal - "Exact decimal number in plain notation, carried as a string"
type GenericDecimal string

// Generic.Float64 - "A finite 64-bit floating-point number"
type GenericFloat64 float64

// Generic.Fraction - "Fraction of a whole from zero to one inclusive"
type GenericFraction float64

// Generic.Int64 - "Signed 64-bit integer; range bounded by JavaScript's safe-integer ceiling."
type GenericInt64 int64

// Generic.JSON - "Any valid JSON value: object, array, primitive, or null"
type GenericJSON json.RawMessage

// Generic.Probability - "Probability value from 0.0 to 1.0 inclusive"
type GenericProbability float64

// Generic.StringMap - "A string-to-string map stored as JSON"
type GenericStringMap map[string]string

// Generic.Text - "Text with no further shape"
type GenericText string

// Geo.CountryCode - "Officially assigned ISO 3166-1 alpha-2 country code (e.g., US, DE, JP)"
type GeoCountryCode string

// Geo.Location - "Geographic location with latitude and longitude"
type GeoLocation struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// Geo.PostalCode - "International postal or ZIP code normalized to uppercase ASCII"
type GeoPostalCode string

// Geo.SubdivisionCode - "ISO 3166-2 principal subdivision code (e.g., US-NY, CA-ON, GB-ENG)"
type GeoSubdivisionCode string

// Git.ObjectID - "Full hexadecimal Git object identifier"
type GitObjectID string

// Git.PathPattern - "Repository-rooted, case-sensitive gitignore-style path pattern"
type GitPathPattern string

// Identity.Name - "An objects name"
type IdentityName string

// Identity.Slug - "A URL friendly version of a string"
type IdentitySlug string

// Identity.UUID - "UUID with a compact, case-sensitive base62 representation"
type IdentityUUID = UUID

// Identity.UserID - "User UUID in compact base62"
type IdentityUserID = UUID

// Localization.Locale - "BCP 47 language tag (e.g., en-US, fr-FR)"
type LocalizationLocale string

// Network.DnsLabel - "Single DNS label (RFC 1035): one hostname segment, no dots"
type NetworkDnsLabel string

// Network.DomainName - "DNS name without a trailing dot, up to 253 ASCII characters (RFC 1035)"
type NetworkDomainName string

// Network.Host - "Bare network host (domain name, IP address, or localhost) without scheme, port, or path"
type NetworkHost string

// Network.IpAddress - "IPv4 or IPv6 address"
type NetworkIpAddress string

// Network.Origin - "HTTP or HTTPS web origin (scheme://host[:port]) without path, query, or fragment"
type NetworkOrigin string

// Network.Port - "TCP or UDP port number, 1 through 65535"
type NetworkPort int64

// Network.Uri - "RFC 3986 URI for connection strings and non-HTTP resources"
type NetworkUri string

// Network.Url - "Valid HTTP/HTTPS URL"
type NetworkUrl string

// Ordering.Rank - "Positive JavaScript-safe ordering rank"
type OrderingRank int64

// Pagination.Limit - "Positive page size"
type PaginationLimit int64

// Pagination.Offset - "Zero-based pagination offset"
type PaginationOffset int64

// Payment.CardCvv - "Payment card security code (3 or 4 ASCII digits)"
type PaymentCardCvv string

// Payment.CardLast4 - "Masked last 4 ASCII digits of a payment card or financial account"
type PaymentCardLast4 string

// Payment.CardNetwork - "Canonical lowercase payment card network identifier"
type PaymentCardNetwork string

// Payment.CardNumber - "ISO/IEC 7812 payment card primary account number (12 to 19 digits, Luhn verified)"
type PaymentCardNumber string

// Temporal.CronExpression - "Standard 5-field cron expression for scheduling"
type TemporalCronExpression string

// Temporal.Date - "Calendar date, normalized to ISO 'YYYY-MM-DD'. Accepts ISO ('2025-01-01'), slash-separated ('2025/01/15', '01/15/2025'), named-month ('January 15, 2025', 'Jan 15, 2025'), and full RFC3339 datetime (the time portion is dropped)."
type TemporalDate string

// Temporal.DateTime - "ISO8601 datetime string. Epoch wire values keep this scalar and declare x-temporal-format (unix, unix_millis, unix_micros, unix_nanos) on the property; the unit is never guessed from digit count."
type TemporalDateTime time.Time

// Temporal.DayOfMonth - "Calendar day of month, 1 through 31"
type TemporalDayOfMonth int64

// Temporal.Days - "Signed integer count of days: an amount of elapsed time, never a point in time or a calendar date."
type TemporalDays int64

// Temporal.Duration - "Duration for timeouts and intervals"
type TemporalDuration time.Duration

// Temporal.FractionalSeconds - "Finite elapsed seconds with optional fractional precision"
type TemporalFractionalSeconds float64

// Temporal.Hours - "Signed integer count of hours: an amount of elapsed time, never a point in time."
type TemporalHours int64

// Temporal.LocalDateTime - "Date and time of day with no zone or offset (a wall-clock reading), normalized to 'YYYY-MM-DDTHH:MM:SS'. Accepts 'T', 't' or a space between the date and the time, and a time without seconds. Refuses a value that carries a zone or an offset."
type TemporalLocalDateTime string

// Temporal.Milliseconds - "Signed integer count of milliseconds: an amount of elapsed time, never a point in time. An epoch timestamp is Temporal.DateTime with x-temporal-format: unix_millis."
type TemporalMilliseconds int64

// Temporal.Minutes - "Signed integer count of minutes: an amount of elapsed time, never a point in time."
type TemporalMinutes int64

// Temporal.Month - "Calendar month, normalized to two-digit numeric (01-12). Accepts '2', '02', 'Feb', 'February' (case-insensitive)."
type TemporalMonth string

// Temporal.MonthDay - "ISO 8601 recurring calendar month and day normalized to '--MM-DD'"
type TemporalMonthDay string

// Temporal.Months - "Signed integer count of calendar months: an amount of calendar time, never a month of the year"
type TemporalMonths int64

// Temporal.Period - "ISO 8601 duration: an amount of calendar time in years, months, weeks, days, hours, minutes and seconds (e.g., P2D, P1M, PT30M)"
type TemporalPeriod string

// Temporal.Quarter - "Calendar quarter (Q1-Q4)"
type TemporalQuarter string

// Temporal.QuarterYear - "Quarter and year, normalized to 'YYYY-Q#'. Accepts '2025-Q1', 'Q1/2025', 'Q1-2025', 'Q1-25' (2-digit years interpreted as 20XX)."
type TemporalQuarterYear string

// Temporal.RecurrenceRule - "RFC 5545 recurrence rule, without DTSTART"
type TemporalRecurrenceRule string

// Temporal.Seconds - "Signed integer count of seconds: an amount of elapsed time, never a point in time. An epoch timestamp is Temporal.DateTime with x-temporal-format: unix."
type TemporalSeconds int64

// Temporal.SignedPeriod - "Signed ISO 8601 calendar duration (e.g., -P60D, P30D, P1M)"
type TemporalSignedPeriod string

// Temporal.Time - "Time of day, normalized to 24-hour 'HH:MM:SS'. Accepts 24-hour 'HH:MM' or 'HH:MM:SS' (hours 00-23), or 12-hour 'H:MM'/'HH:MM' with optional ':SS' and a required AM/PM suffix in any case (hours 1-12), so '1:05pm' and '1:05 PM' are both '13:05:00'. Seconds and the space before AM/PM are optional."
type TemporalTime string

// Temporal.TimeZone - "IANA tz database name: UTC, GMT, or two or more '/'-separated segments of ASCII letters, digits, '_', '-', and '+', each starting with a letter (e.g., America/New_York, America/Port-au-Prince, Etc/GMT+5). Checks the name's shape, not that a tz release lists it."
type TemporalTimeZone string

// Temporal.Year - "Calendar year as a 4-digit string (e.g., 2025)"
type TemporalYear string

// Temporal.YearMonth - "ISO 8601 year and month normalized to 'YYYY-MM'"
type TemporalYearMonth string

// Temporal.Years - "Signed integer count of calendar years: an amount of calendar time, never a calendar year"
type TemporalYears int64

// Text.Markdown - "Markdown text"
type TextMarkdown string

// Text.Regex - "Non-empty linear-time regular expression pattern"
type TextRegex string

// Text.Sql - "SQL text"
type TextSql string

// Text.Utf16Offset - "Zero-based UTF-16 code unit offset"
type TextUtf16Offset int64

// Text.Utf8ByteOffset - "Zero-based UTF-8 byte offset"
type TextUtf8ByteOffset int64

// Version.MSIX - "Four-component MSIX package version"
type VersionMSIX string

// Version.Revision - "Nonnegative revision number"
type VersionRevision int64

// Version.SemVer - "Canonical Semantic Versioning 2.0.0 value"
type VersionSemVer string

var SCALAR_METADATA = []ScalarMetadata{
	{
		CanonicalName:                "AI.TokenCount",
		Symbol:                       "AITokenCount",
		Primitive:                    "Int",
		Description:                  "Number of tokens processed by a model",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(0),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"0", "42"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "AgentSkill.Name",
		Symbol:                       "AgentSkillName",
		Primitive:                    "String",
		Description:                  "Portable Agent Skills directory and frontmatter name",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "CITEXT",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    64,
		MinLength:                    1,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[a-z0-9]+(?:-[a-z0-9]+)*$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"data-analysis", "careful-refactors"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              true,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: true,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Auth.JWT",
		Symbol:                       "AuthJWT",
		Primitive:                    "String",
		Description:                  "JSON Web Token string",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "TEXT",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[A-Za-z0-9-_]+\\.[A-Za-z0-9-_]+\\.[A-Za-z0-9-_]+$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Auth.OtpCode",
		Symbol:                       "AuthOtpCode",
		Primitive:                    "String",
		Description:                  "Numeric one-time verification code (6 to 8 ASCII digits)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(8)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"123456", "12345678"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Auth.Password",
		Symbol:                       "AuthPassword",
		Primitive:                    "String",
		Description:                  "User password (minimum 8 characters)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(128)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    128,
		MinLength:                    8,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Auth.TotpSecret",
		Symbol:                       "AuthTotpSecret",
		Primitive:                    "String",
		Description:                  "RFC 4648 Base32 TOTP shared secret or otpauth://totp/ URI",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "TEXT",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"JBSWY3DPEHPK3PXP", "otpauth://totp/Example:alice@example.com?secret=JBSWY3DPEHPK3PXP&issuer=Example"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Contact.Email",
		Symbol:                       "ContactEmail",
		Primitive:                    "String",
		Description:                  "An email address",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "CITEXT",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    255,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               false,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"test@example.com"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              true,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Contact.EmailMailbox",
		Symbol:                       "ContactEmailMailbox",
		Primitive:                    "String",
		Description:                  "RFC 5322 email mailbox with optional display name (e.g., Ada Lovelace <ada@example.com>)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "TEXT",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"Ada Lovelace <ada@example.com>", "ada@example.com"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Contact.PhoneNumber",
		Symbol:                       "ContactPhoneNumber",
		Primitive:                    "String",
		Description:                  "Phone number in E.164 format",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(16)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    16,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^\\+[1-9]\\d{1,14}$",
		HasCustomNormalize:           true,
		HasCustomParse:               false,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"+14155552671"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Crypto.Base64",
		Symbol:                       "CryptoBase64",
		Primitive:                    "String",
		Description:                  "Canonical RFC 4648 standard Base64 encoding of non-empty bytes",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "TEXT",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"AQ==", "aGVsbG8gd29ybGQ="},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Crypto.Ed25519SignatureBase64",
		Symbol:                       "CryptoEd25519SignatureBase64",
		Primitive:                    "String",
		Description:                  "Ed25519 signature in padded standard Base64",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(88)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    88,
		MinLength:                    88,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[A-Za-z0-9+/]{85}[AQgw]==$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8gISIjJCUmJygpKissLS4vMDEyMzQ1Njc4OTo7PD0+Pw==", "/////////////////////////////////////////////////////////////////////////////////////w=="},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Crypto.PrefixedSHA256",
		Symbol:                       "CryptoPrefixedSHA256",
		Primitive:                    "String",
		Description:                  "Algorithm-prefixed SHA-256 digest",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(71)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    71,
		MinLength:                    71,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^sha256:[0-9a-f]{64}$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Crypto.RSAPrivateKey",
		Symbol:                       "CryptoRSAPrivateKey",
		Primitive:                    "String",
		Description:                  "RSA private key in PEM format",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "TEXT",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^-----BEGIN (RSA )?PRIVATE KEY-----[\\s\\S]*-----END (RSA )?PRIVATE KEY-----\\s*$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"-----BEGIN RSA PRIVATE KEY----------END RSA PRIVATE KEY-----"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Crypto.RSAPublicKey",
		Symbol:                       "CryptoRSAPublicKey",
		Primitive:                    "String",
		Description:                  "RSA public key in PEM format",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "TEXT",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^-----BEGIN PUBLIC KEY-----[\\s\\S]*-----END PUBLIC KEY-----\\s*$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"-----BEGIN PUBLIC KEY----------END PUBLIC KEY-----"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Crypto.SHA256",
		Symbol:                       "CryptoSHA256",
		Primitive:                    "String",
		Description:                  "Lowercase hexadecimal SHA-256 digest",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(64)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    64,
		MinLength:                    64,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[0-9a-f]{64}$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Design.Color",
		Symbol:                       "DesignColor",
		Primitive:                    "String",
		Description:                  "CSS color value normalized to 8-digit RGBA hex format (#RRGGBBAA)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(9)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    9,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^#[0-9A-Fa-f]{8}$",
		HasCustomNormalize:           true,
		HasCustomParse:               false,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"#FF5733FF"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Embedding.Vector",
		Symbol:                       "EmbeddingVector",
		Primitive:                    "String",
		Description:                  "Fixed-dimensional float32 vector",
		TypeScriptType:               "number[]",
		PythonType:                   "list[float]",
		RustType:                     "Vec<f32>",
		GoType:                       "[]float32",
		SQLType:                      "",
		JSONSchemaType:               "array",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{},
		ComparabilityClass:           "",
		IsSortable:                   false,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "File.MediaType",
		Symbol:                       "FileMediaType",
		Primitive:                    "String",
		Description:                  "IANA media type (MIME type): type/subtype with optional parameters, normalized to lowercase (e.g., image/png, text/csv;charset=utf-8)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(255)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    255,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"image/png", "application/json", "text/csv;charset=utf-8"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "File.Name",
		Symbol:                       "FileName",
		Primitive:                    "String",
		Description:                  "Safe single filename (basename) without path separators, control characters, or bidi overrides",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(255)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"report-2026.pdf", "invoice.png"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "File.RelativePath",
		Symbol:                       "FileRelativePath",
		Primitive:                    "String",
		Description:                  "Normalized POSIX relative file path without traversal segments or backslashes",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(1024)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"scripts/run.ts", "docs/readme.md"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "File.SizeBytes",
		Symbol:                       "FileSizeBytes",
		Primitive:                    "Int",
		Description:                  "File size in bytes (non-negative, BIGINT-backed)",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(0),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"204800"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Finance.Currency",
		Symbol:                       "FinanceCurrency",
		Primitive:                    "String",
		Description:                  "ISO 4217 alphabetic currency code active on List One (e.g., USD, EUR, JPY)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(3)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    3,
		MinLength:                    3,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[A-Z]{3}$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"USD", "EUR", "JPY"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Finance.ExchangeRate",
		Symbol:                       "FinanceExchangeRate",
		Primitive:                    "String",
		Description:                  "Strictly positive exact decimal currency exchange rate carried as text",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "NUMERIC",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"1.3542", "0.006712345"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Finance.MicroUSD",
		Symbol:                       "FinanceMicroUSD",
		Primitive:                    "Int",
		Description:                  "Signed amount in millionths of a US dollar",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(-9007199254740991),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"-9007199254740991", "42"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Finance.Money",
		Symbol:                       "FinanceMoney",
		Primitive:                    "Int",
		Description:                  "Monetary amount in smallest currency unit (e.g., cents for USD)",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(0),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               true,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"1000"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Finance.Percentage",
		Symbol:                       "FinancePercentage",
		Primitive:                    "String",
		Description:                  "Non-negative exact decimal percentage carried as text (e.g., 6.375 for 6.375%)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "NUMERIC",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"6.375", "100", "0"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Finance.SignedMoney",
		Symbol:                       "FinanceSignedMoney",
		Primitive:                    "Int",
		Description:                  "Signed monetary amount in smallest currency unit (e.g., cents for USD)",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(-9007199254740991),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               true,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"-1250", "1000"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Finance.SignedPercentage",
		Symbol:                       "FinanceSignedPercentage",
		Primitive:                    "String",
		Description:                  "Signed exact decimal percentage carried as text (e.g., -2.5 for -2.5%)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "NUMERIC",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"-2.5", "3.25", "0"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Generic.Boolean",
		Symbol:                       "GenericBoolean",
		Primitive:                    "Bool",
		Description:                  "True or false",
		TypeScriptType:               "boolean",
		PythonType:                   "bool",
		RustType:                     "bool",
		GoType:                       "bool",
		SQLType:                      "BOOLEAN",
		JSONSchemaType:               "boolean",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"true", "false"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Generic.Count",
		Symbol:                       "GenericCount",
		Primitive:                    "Int",
		Description:                  "Nonnegative count of items",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(0),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"0", "42"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Generic.Decimal",
		Symbol:                       "GenericDecimal",
		Primitive:                    "String",
		Description:                  "Exact decimal number in plain notation, carried as a string",
		TypeScriptType:               "string",
		PythonType:                   "decimal.Decimal",
		RustType:                     "superscalar::Decimal",
		GoType:                       "string",
		SQLType:                      "NUMERIC",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[+-]?[0-9]+(\\.[0-9]+)?$",
		HasCustomNormalize:           false,
		HasCustomParse:               true,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"19.99", "-0.0425", "1000"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Generic.Float64",
		Symbol:                       "GenericFloat64",
		Primitive:                    "Float",
		Description:                  "A finite 64-bit floating-point number",
		TypeScriptType:               "number",
		PythonType:                   "float",
		RustType:                     "f64",
		GoType:                       "float64",
		SQLType:                      "DOUBLE PRECISION",
		JSONSchemaType:               "number",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"3.5", "-0.25"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Generic.Fraction",
		Symbol:                       "GenericFraction",
		Primitive:                    "Float",
		Description:                  "Fraction of a whole from zero to one inclusive",
		TypeScriptType:               "number",
		PythonType:                   "float",
		RustType:                     "f64",
		GoType:                       "float64",
		SQLType:                      "DOUBLE PRECISION",
		JSONSchemaType:               "number",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(1),
		Minimum:                      scalarInt64Ptr(0),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"0.25", "0"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Generic.Int64",
		Symbol:                       "GenericInt64",
		Primitive:                    "Int",
		Description:                  "Signed 64-bit integer; range bounded by JavaScript's safe-integer ceiling.",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(-9007199254740991),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               true,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"1000"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Generic.JSON",
		Symbol:                       "GenericJSON",
		Primitive:                    "String",
		Description:                  "Any valid JSON value: object, array, primitive, or null",
		TypeScriptType:               "JSONValue",
		PythonType:                   "Any",
		RustType:                     "serde_json::Value",
		GoType:                       "json.RawMessage",
		SQLType:                      "JSONB",
		JSONSchemaType:               "any",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"{\"k\":1}", "[1,2]", "\"text\"", "42", "true", "null"},
		ComparabilityClass:           "",
		IsSortable:                   false,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Generic.Probability",
		Symbol:                       "GenericProbability",
		Primitive:                    "Float",
		Description:                  "Probability value from 0.0 to 1.0 inclusive",
		TypeScriptType:               "number",
		PythonType:                   "float",
		RustType:                     "f64",
		GoType:                       "float64",
		SQLType:                      "DOUBLE PRECISION",
		JSONSchemaType:               "number",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(1),
		Minimum:                      scalarInt64Ptr(0),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"0.75"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Generic.StringMap",
		Symbol:                       "GenericStringMap",
		Primitive:                    "String",
		Description:                  "A string-to-string map stored as JSON",
		TypeScriptType:               "Record<string, string>",
		PythonType:                   "Dict[str, str]",
		RustType:                     "std::collections::HashMap<String, String>",
		GoType:                       "map[string]string",
		SQLType:                      "JSONB",
		JSONSchemaType:               "object",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               true,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{},
		ComparabilityClass:           "",
		IsSortable:                   false,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Generic.Text",
		Symbol:                       "GenericText",
		Primitive:                    "String",
		Description:                  "Text with no further shape",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "TEXT",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"Platform Engineering", ""},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Geo.CountryCode",
		Symbol:                       "GeoCountryCode",
		Primitive:                    "String",
		Description:                  "Officially assigned ISO 3166-1 alpha-2 country code (e.g., US, DE, JP)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(2)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    2,
		MinLength:                    2,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[A-Z]{2}$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"US", "DE", "JP"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Geo.Location",
		Symbol:                       "GeoLocation",
		Primitive:                    "String",
		Description:                  "Geographic location with latitude and longitude",
		TypeScriptType:               "{ lat: number; lon: number }",
		PythonType:                   "superscalar.GeoLocation",
		RustType:                     "superscalar::metadata::geo_location::Location",
		GoType:                       "struct{ Lat float64 `json:\"lat\"`; Lon float64 `json:\"lon\"` }",
		SQLType:                      "POINT",
		JSONSchemaType:               "object",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               true,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"{\"lat\":37.7749,\"lon\":-122.4194}"},
		ComparabilityClass:           "",
		IsSortable:                   false,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Geo.PostalCode",
		Symbol:                       "GeoPostalCode",
		Primitive:                    "String",
		Description:                  "International postal or ZIP code normalized to uppercase ASCII",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(16)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"10001", "10001-1234", "M5V 2T6", "SW1A 1AA"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Geo.SubdivisionCode",
		Symbol:                       "GeoSubdivisionCode",
		Primitive:                    "String",
		Description:                  "ISO 3166-2 principal subdivision code (e.g., US-NY, CA-ON, GB-ENG)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(6)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    6,
		MinLength:                    4,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[A-Z]{2}-[A-Z0-9]{1,3}$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"US-NY", "CA-ON", "GB-ENG", "JP-13"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Git.ObjectID",
		Symbol:                       "GitObjectID",
		Primitive:                    "String",
		Description:                  "Full hexadecimal Git object identifier",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(64)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    64,
		MinLength:                    40,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[0-9a-f]{40}([0-9a-f]{24})?$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"0123456789abcdef0123456789abcdef01234567", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Git.PathPattern",
		Symbol:                       "GitPathPattern",
		Primitive:                    "String",
		Description:                  "Repository-rooted, case-sensitive gitignore-style path pattern",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(1024)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    1024,
		MinLength:                    2,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^!?/[^\\x00\\r\\n]+$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"/skills/**", "!/skills/shared/**", "/assets/"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Identity.Name",
		Symbol:                       "IdentityName",
		Primitive:                    "String",
		Description:                  "An objects name",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(80)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    80,
		MinLength:                    2,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"A Name"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Identity.Slug",
		Symbol:                       "IdentitySlug",
		Primitive:                    "String",
		Description:                  "A URL friendly version of a string",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "CITEXT",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    255,
		MinLength:                    1,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[a-z0-9]+(?:[-_][a-z0-9]+)*$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"acme-corp"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              true,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Identity.UUID",
		Symbol:                       "IdentityUUID",
		Primitive:                    "String",
		Description:                  "UUID v4 with automatic base62 encoding for client-facing APIs",
		TypeScriptType:               "string",
		PythonType:                   "uuid.UUID",
		RustType:                     "uuid::Uuid",
		GoType:                       "UUID",
		SQLType:                      "UUID",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^([0-9A-Za-z]{1,22}|[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})$",
		HasCustomNormalize:           false,
		HasCustomParse:               true,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"YQJpYwUwvbaLOwTUr4thA"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Identity.UserID",
		Symbol:                       "IdentityUserID",
		Primitive:                    "String",
		Description:                  "UUID v4 string as base62",
		TypeScriptType:               "string",
		PythonType:                   "uuid.UUID",
		RustType:                     "uuid::Uuid",
		GoType:                       "UUID",
		SQLType:                      "UUID",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[0-9A-Za-z]{1,22}$",
		HasCustomNormalize:           false,
		HasCustomParse:               true,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"YQJpYwUwvbaLOwTUr4thA"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Localization.Locale",
		Symbol:                       "LocalizationLocale",
		Primitive:                    "String",
		Description:                  "BCP 47 language tag (e.g., en-US, fr-FR)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(35)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    35,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[a-z]{2,3}(-[A-Z][a-z]{3})?(-[A-Z]{2})?$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"en-US"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Network.DnsLabel",
		Symbol:                       "NetworkDnsLabel",
		Primitive:                    "String",
		Description:                  "Single DNS label (RFC 1035): one hostname segment, no dots",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "CITEXT",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    63,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"mycompany"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              true,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Network.DomainName",
		Symbol:                       "NetworkDomainName",
		Primitive:                    "String",
		Description:                  "DNS name without a trailing dot, up to 253 ASCII characters (RFC 1035)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "CITEXT",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    253,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[a-zA-Z0-9]([a-zA-Z0-9\\-]{0,61}[a-zA-Z0-9])?(\\.[a-zA-Z0-9]([a-zA-Z0-9\\-]{0,61}[a-zA-Z0-9])?)*$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"example.com"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              true,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Network.Host",
		Symbol:                       "NetworkHost",
		Primitive:                    "String",
		Description:                  "Bare network host (domain name, IP address, or localhost) without scheme, port, or path",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(253)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"example.com", "localhost", "127.0.0.1", "2001:db8::1"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              true,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Network.IpAddress",
		Symbol:                       "NetworkIpAddress",
		Primitive:                    "String",
		Description:                  "IPv4 or IPv6 address",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "INET",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    45,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^(((25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\\.){3}(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)|([0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:))$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"192.168.1.1"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Network.Origin",
		Symbol:                       "NetworkOrigin",
		Primitive:                    "String",
		Description:                  "HTTP or HTTPS web origin (scheme://host[:port]) without path, query, or fragment",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(270)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"https://example.com", "http://localhost:8080", "http://[::1]:3000"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Network.Port",
		Symbol:                       "NetworkPort",
		Primitive:                    "Int",
		Description:                  "TCP or UDP port number, 1 through 65535",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "INTEGER",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(65535),
		Minimum:                      scalarInt64Ptr(1),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"443", "8080"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Network.Uri",
		Symbol:                       "NetworkUri",
		Primitive:                    "String",
		Description:                  "RFC 3986 URI for connection strings and non-HTTP resources",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "TEXT",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    4096,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[a-zA-Z][a-zA-Z0-9+.-]*://[^\\s]+$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"postgres://user:pass@localhost:5432/dbname"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Network.Url",
		Symbol:                       "NetworkUrl",
		Primitive:                    "String",
		Description:                  "Valid HTTP/HTTPS URL",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "varchar(4096)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    2048,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^https?://[\\w\\-\\{\\}]+(\\.[\\w\\-\\{\\}]+)+([:/?#][\\w\\-\\._~:/?#\\[\\]@!\\$&'\\(\\)\\*\\+,;=\\{\\}%]*)?$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"https://www.example.com/example/path"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Ordering.Rank",
		Symbol:                       "OrderingRank",
		Primitive:                    "Int",
		Description:                  "Positive JavaScript-safe ordering rank",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(1),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"1", "1000"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Pagination.Limit",
		Symbol:                       "PaginationLimit",
		Primitive:                    "Int",
		Description:                  "Positive page size",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(1),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"1", "42"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Pagination.Offset",
		Symbol:                       "PaginationOffset",
		Primitive:                    "Int",
		Description:                  "Zero-based pagination offset",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(0),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"0", "42"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Payment.CardCvv",
		Symbol:                       "PaymentCardCvv",
		Primitive:                    "String",
		Description:                  "Payment card security code (3 or 4 ASCII digits)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(4)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"123", "1234"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Payment.CardLast4",
		Symbol:                       "PaymentCardLast4",
		Primitive:                    "String",
		Description:                  "Masked last 4 ASCII digits of a payment card or financial account",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "CHAR(4)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    4,
		MinLength:                    4,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[0-9]{4}$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"4242", "0005"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Payment.CardNetwork",
		Symbol:                       "PaymentCardNetwork",
		Primitive:                    "String",
		Description:                  "Canonical lowercase payment card network identifier",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(16)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"visa", "mastercard", "amex", "discover"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              true,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Payment.CardNumber",
		Symbol:                       "PaymentCardNumber",
		Primitive:                    "String",
		Description:                  "ISO/IEC 7812 payment card primary account number (12 to 19 digits, Luhn verified)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(19)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"4111111111111111", "378282246310005"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.CronExpression",
		Symbol:                       "TemporalCronExpression",
		Primitive:                    "String",
		Description:                  "Standard 5-field cron expression for scheduling",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(100)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    100,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[0-9*,\\-\\/]+\\s+[0-9*,\\-\\/]+\\s+[0-9*,\\-\\/?]+\\s+[0-9*,\\-\\/A-Za-z]+\\s+[0-9*,\\-\\/A-Za-z]+$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"0 9 * * MON-FRI"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.Date",
		Symbol:                       "TemporalDate",
		Primitive:                    "String",
		Description:                  "Calendar date, normalized to ISO 'YYYY-MM-DD'. Accepts ISO ('2025-01-01'), slash-separated ('2025/01/15', '01/15/2025'), named-month ('January 15, 2025', 'Jan 15, 2025'), and full RFC3339 datetime (the time portion is dropped).",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "DATE",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    40,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"2025-01-01"},
		ComparabilityClass:           "temporal_instant",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.DateTime",
		Symbol:                       "TemporalDateTime",
		Primitive:                    "String",
		Description:                  "ISO8601 datetime string. Epoch wire values keep this scalar and declare x-temporal-format (unix, unix_millis, unix_micros, unix_nanos) on the property; the unit is never guessed from digit count.",
		TypeScriptType:               "JSDate",
		PythonType:                   "datetime.datetime",
		RustType:                     "chrono::DateTime<chrono::Utc>",
		GoType:                       "time.Time",
		SQLType:                      "TIMESTAMPTZ",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               true,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"2025-01-01T12:00:00Z"},
		ComparabilityClass:           "temporal_instant",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.DayOfMonth",
		Symbol:                       "TemporalDayOfMonth",
		Primitive:                    "Int",
		Description:                  "Calendar day of month, 1 through 31",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "SMALLINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(31),
		Minimum:                      scalarInt64Ptr(1),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"1", "15", "31"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.Days",
		Symbol:                       "TemporalDays",
		Primitive:                    "Int",
		Description:                  "Signed integer count of days: an amount of elapsed time, never a point in time or a calendar date.",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(-9007199254740991),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               true,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"7"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.Duration",
		Symbol:                       "TemporalDuration",
		Primitive:                    "String",
		Description:                  "Duration for timeouts and intervals",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "time.Duration",
		SQLType:                      "INTERVAL",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    32,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^(\\d+(\\.\\d+)?(ns|us|µs|ms|s|m|h))+$",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"30s"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.FractionalSeconds",
		Symbol:                       "TemporalFractionalSeconds",
		Primitive:                    "Float",
		Description:                  "Finite elapsed seconds with optional fractional precision",
		TypeScriptType:               "number",
		PythonType:                   "float",
		RustType:                     "f64",
		GoType:                       "float64",
		SQLType:                      "DOUBLE PRECISION",
		JSONSchemaType:               "number",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"0.001", "431.2"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.Hours",
		Symbol:                       "TemporalHours",
		Primitive:                    "Int",
		Description:                  "Signed integer count of hours: an amount of elapsed time, never a point in time.",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(-9007199254740991),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               true,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"2"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.LocalDateTime",
		Symbol:                       "TemporalLocalDateTime",
		Primitive:                    "String",
		Description:                  "Date and time of day with no zone or offset (a wall-clock reading), normalized to 'YYYY-MM-DDTHH:MM:SS'. Accepts 'T', 't' or a space between the date and the time, and a time without seconds. Refuses a value that carries a zone or an offset.",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "TIMESTAMP",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    40,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"2026-10-31T09:00:00"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.Milliseconds",
		Symbol:                       "TemporalMilliseconds",
		Primitive:                    "Int",
		Description:                  "Signed integer count of milliseconds: an amount of elapsed time, never a point in time. An epoch timestamp is Temporal.DateTime with x-temporal-format: unix_millis.",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(-9007199254740991),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               true,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"1000"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.Minutes",
		Symbol:                       "TemporalMinutes",
		Primitive:                    "Int",
		Description:                  "Signed integer count of minutes: an amount of elapsed time, never a point in time.",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(-9007199254740991),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               true,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"5"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.Month",
		Symbol:                       "TemporalMonth",
		Primitive:                    "String",
		Description:                  "Calendar month, normalized to two-digit numeric (01-12). Accepts '2', '02', 'Feb', 'February' (case-insensitive).",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(2)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    9,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"02"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.MonthDay",
		Symbol:                       "TemporalMonthDay",
		Primitive:                    "String",
		Description:                  "ISO 8601 recurring calendar month and day normalized to '--MM-DD'",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "CHAR(7)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"--12-31", "--02-29", "--04-15"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.Months",
		Symbol:                       "TemporalMonths",
		Primitive:                    "Int",
		Description:                  "Signed integer count of calendar months: an amount of calendar time, never a month of the year",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(-9007199254740991),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"12", "360", "0"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.Period",
		Symbol:                       "TemporalPeriod",
		Primitive:                    "String",
		Description:                  "ISO 8601 duration: an amount of calendar time in years, months, weeks, days, hours, minutes and seconds (e.g., P2D, P1M, PT30M)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(64)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    64,
		MinLength:                    3,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^P(?:[0-9]{1,9}Y)?(?:[0-9]{1,9}M)?(?:[0-9]{1,9}W)?(?:[0-9]{1,9}D)?(?:T(?:[0-9]{1,9}H)?(?:[0-9]{1,9}M)?(?:[0-9]{1,9}(?:\\.[0-9]{1,9})?S)?)?$",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"P2D", "P1M", "PT30M", "P1Y6M"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.Quarter",
		Symbol:                       "TemporalQuarter",
		Primitive:                    "String",
		Description:                  "Calendar quarter (Q1-Q4)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(2)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    2,
		MinLength:                    2,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[Qq][1-4]$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"Q1"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              true,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.QuarterYear",
		Symbol:                       "TemporalQuarterYear",
		Primitive:                    "String",
		Description:                  "Quarter and year, normalized to 'YYYY-Q#'. Accepts '2025-Q1', 'Q1/2025', 'Q1-2025', 'Q1-25' (2-digit years interpreted as 20XX).",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(7)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    8,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"2025-Q1"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.RecurrenceRule",
		Symbol:                       "TemporalRecurrenceRule",
		Primitive:                    "String",
		Description:                  "RFC 5545 recurrence rule, without DTSTART",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(512)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    512,
		MinLength:                    6,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"FREQ=WEEKLY;BYMINUTE=0;BYHOUR=9;BYDAY=MO,WE,FR"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.Seconds",
		Symbol:                       "TemporalSeconds",
		Primitive:                    "Int",
		Description:                  "Signed integer count of seconds: an amount of elapsed time, never a point in time. An epoch timestamp is Temporal.DateTime with x-temporal-format: unix.",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(-9007199254740991),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               true,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"60"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.SignedPeriod",
		Symbol:                       "TemporalSignedPeriod",
		Primitive:                    "String",
		Description:                  "Signed ISO 8601 calendar duration (e.g., -P60D, P30D, P1M)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(65)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"-P60D", "P30D", "P1Y6M", "PT0S"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.Time",
		Symbol:                       "TemporalTime",
		Primitive:                    "String",
		Description:                  "Time of day, normalized to 24-hour 'HH:MM:SS'. Accepts 24-hour 'HH:MM' or 'HH:MM:SS' (hours 00-23), or 12-hour 'H:MM'/'HH:MM' with optional ':SS' and a required AM/PM suffix in any case (hours 1-12), so '1:05pm' and '1:05 PM' are both '13:05:00'. Seconds and the space before AM/PM are optional.",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "TIME",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^(?:(?:[01][0-9]|2[0-3]):[0-5][0-9](?::[0-5][0-9])?|(?:0?[1-9]|1[0-2]):[0-5][0-9](?::[0-5][0-9])?\\s?[AaPp][Mm])$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"12:25:00"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.TimeZone",
		Symbol:                       "TemporalTimeZone",
		Primitive:                    "String",
		Description:                  "IANA tz database name: UTC, GMT, or two or more '/'-separated segments of ASCII letters, digits, '_', '-', and '+', each starting with a letter (e.g., America/New_York, America/Port-au-Prince, Etc/GMT+5). Checks the name's shape, not that a tz release lists it.",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(100)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    100,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^(?:UTC|GMT|[A-Za-z][A-Za-z0-9_+-]*(?:/[A-Za-z][A-Za-z0-9_+-]*)+)$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"America/New_York", "UTC", "Etc/UTC"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.Year",
		Symbol:                       "TemporalYear",
		Primitive:                    "String",
		Description:                  "Calendar year as a 4-digit string (e.g., 2025)",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(4)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    4,
		MinLength:                    4,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[1-9]\\d{3}$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"2025"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.YearMonth",
		Symbol:                       "TemporalYearMonth",
		Primitive:                    "String",
		Description:                  "ISO 8601 year and month normalized to 'YYYY-MM'",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "CHAR(7)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           true,
		HasCustomParse:               true,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"2029-08", "2026-01"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Temporal.Years",
		Symbol:                       "TemporalYears",
		Primitive:                    "Int",
		Description:                  "Signed integer count of calendar years: an amount of calendar time, never a calendar year",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(-9007199254740991),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"5", "30", "0"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Text.Markdown",
		Symbol:                       "TextMarkdown",
		Primitive:                    "String",
		Description:                  "Markdown text",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "TEXT",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[\\s\\S]*$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"## Hello, World!"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    true,
	},
	{
		CanonicalName:                "Text.Regex",
		Symbol:                       "TextRegex",
		Primitive:                    "String",
		Description:                  "Non-empty linear-time regular expression pattern",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "TEXT",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            true,
		HasValidator:                 true,
		Examples:                     []string{"^[a-z]+$", "(?i)receipt|invoice"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Text.Sql",
		Symbol:                       "TextSql",
		Primitive:                    "String",
		Description:                  "SQL text",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "TEXT",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    1,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^[\\s\\S]*$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"SELECT 1"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    true,
	},
	{
		CanonicalName:                "Text.Utf16Offset",
		Symbol:                       "TextUtf16Offset",
		Primitive:                    "Int",
		Description:                  "Zero-based UTF-16 code unit offset",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(0),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"0", "42"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Text.Utf8ByteOffset",
		Symbol:                       "TextUtf8ByteOffset",
		Primitive:                    "Int",
		Description:                  "Zero-based UTF-8 byte offset",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(0),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"0", "42"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Version.MSIX",
		Symbol:                       "VersionMSIX",
		Primitive:                    "String",
		Description:                  "Four-component MSIX package version",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(23)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    23,
		MinLength:                    7,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^(0|[1-9][0-9]{0,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-5])([.](0|[1-9][0-9]{0,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-5])){3}$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"0.0.0.0", "65535.0.0.0"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Version.Revision",
		Symbol:                       "VersionRevision",
		Primitive:                    "Int",
		Description:                  "Nonnegative revision number",
		TypeScriptType:               "number",
		PythonType:                   "int",
		RustType:                     "i64",
		GoType:                       "int64",
		SQLType:                      "BIGINT",
		JSONSchemaType:               "integer",
		Format:                       "",
		MaxLength:                    0,
		MinLength:                    0,
		Maximum:                      scalarInt64Ptr(9007199254740991),
		Minimum:                      scalarInt64Ptr(0),
		Pattern:                      "",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"0", "42"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
	{
		CanonicalName:                "Version.SemVer",
		Symbol:                       "VersionSemVer",
		Primitive:                    "String",
		Description:                  "Canonical Semantic Versioning 2.0.0 value",
		TypeScriptType:               "string",
		PythonType:                   "str",
		RustType:                     "String",
		GoType:                       "string",
		SQLType:                      "VARCHAR(255)",
		JSONSchemaType:               "string",
		Format:                       "",
		MaxLength:                    255,
		MinLength:                    5,
		Maximum:                      nil,
		Minimum:                      nil,
		Pattern:                      "^(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)(?:-((?:0|[1-9][0-9]*|[0-9A-Za-z-]*[A-Za-z-][0-9A-Za-z-]*)(?:\\.(?:0|[1-9][0-9]*|[0-9A-Za-z-]*[A-Za-z-][0-9A-Za-z-]*))*))?(?:\\+([0-9A-Za-z-]+(?:\\.[0-9A-Za-z-]+)*))?$",
		HasCustomNormalize:           false,
		HasCustomParse:               false,
		HasCustomValidate:            false,
		HasValidator:                 true,
		Examples:                     []string{"1.0.0", "2.4.1-rc.1+build.9"},
		ComparabilityClass:           "",
		IsSortable:                   true,
		CaseInsensitive:              false,
		ReservedWords:                []string{},
		ReservedWordsCaseInsensitive: false,
		ReservedWordsMatchPartial:    false,
		LargeText:                    false,
	},
}

var ScalarMetadataByCanonical = func() map[string]*ScalarMetadata {
	m := make(map[string]*ScalarMetadata, len(SCALAR_METADATA))
	for i := range SCALAR_METADATA {
		m[SCALAR_METADATA[i].CanonicalName] = &SCALAR_METADATA[i]
	}
	return m
}()

// PrimitiveKindNames is one PrimitiveKind of the Rust core and both of the
// spellings it is written in.
//
// The two differ, and the difference is not cosmetic. A primitive named as a
// `typeRef` inside a schema IR -- a derived output schema, for example -- reads
// `Boolean` and `JSON`; the same primitive in the schema DSL reads `Bool` and
// `Type`. Emitting the pair keeps a Go reader from restating the mapping and
// becoming a mirror of the core that drifts.
type PrimitiveKindNames struct {
	// Name is the Rust member name, carried so a failure can say which
	// primitive it was about.
	Name string
	// TypeRefName is the schema-IR `typeRef` spelling.
	TypeRefName string
	// DSLName is the schema DSL spelling, which is also what a schema field's
	// primitive carries on the wire.
	DSLName string
}

// PRIMITIVE_KINDS is every primitive the Rust core knows, in declaration order.
var PRIMITIVE_KINDS = []PrimitiveKindNames{
	{Name: "String", TypeRefName: "String", DSLName: "String"},
	{Name: "Int", TypeRefName: "Int", DSLName: "Int"},
	{Name: "Float", TypeRefName: "Float", DSLName: "Float"},
	{Name: "Bool", TypeRefName: "Boolean", DSLName: "Bool"},
	{Name: "Object", TypeRefName: "JSON", DSLName: "Type"},
}

// PrimitiveDSLNameByTypeRefName turns a schema-IR type-ref name into the DSL
// primitive name. Absent for a `scalars/{canonical}` reference, which names a
// scalar rather than a bare primitive and is resolved through
// ScalarMetadataByCanonical instead.
var PrimitiveDSLNameByTypeRefName = func() map[string]string {
	m := make(map[string]string, len(PRIMITIVE_KINDS))
	for _, primitive := range PRIMITIVE_KINDS {
		m[primitive.TypeRefName] = primitive.DSLName
	}
	return m
}()

// scalarAliasTargets maps an alias scalar's canonical name to its target's.
// `alias_of` means one implementation under two ids, so the TARGET owns the
// comparability class and the alias inherits it. ComparableWith resolves through
// this map before it reads a class; reading the alias row's own class instead
// breaks transitivity one hop out (the alias pair itself still answers true
// because identity fires first, so the inconsistency hides where it was made).
var scalarAliasTargets = map[string]string{
	"Identity.UserID": "Identity.UUID",
}

// ComparableWith reports whether comparing or joining values of the two named
// scalars is meaningful. It mirrors ScalarDef::comparable_with in the Rust core:
// aliases resolve first, a scalar is always comparable with itself, and two
// distinct scalars are comparable only when both declare the same named class.
//
// Do NOT reimplement this as ComparabilityClass equality. Almost every scalar
// carries the empty class, so field equality makes
// the entire catalog mutually comparable, Contact.Email against
// Contact.PhoneNumber included, which is the exact comparison the relation
// exists to reject. The empty string is also what a ScalarMetadataByCanonical
// miss yields, so field equality cannot tell "no class" from "no such scalar".
//
// Fails closed on a name with no metadata row: an unknown scalar, and a
// scalar whose def sets metadata_omit and so has no comparability answer in
// this binding, both report false even against themselves. That matches the
// is_sortable allowlist, which answers "no" to a shape nobody declared.
func ComparableWith(a, b string) bool {
	if target, ok := scalarAliasTargets[a]; ok {
		a = target
	}
	if target, ok := scalarAliasTargets[b]; ok {
		b = target
	}
	metaA, metaB := ScalarMetadataByCanonical[a], ScalarMetadataByCanonical[b]
	if metaA == nil || metaB == nil {
		return false
	}
	if a == b {
		return true
	}
	return metaA.ComparabilityClass != "" && metaA.ComparabilityClass == metaB.ComparabilityClass
}

func patternForCanonical(canonical string) string {
	meta := ScalarMetadataByCanonical[canonical]
	if meta == nil {
		return ""
	}
	return meta.Pattern
}

var AgentSkillNamePattern = ScalarPattern(patternForCanonical("AgentSkill.Name"))
var AuthJWTPattern = ScalarPattern(patternForCanonical("Auth.JWT"))
var ContactPhoneNumberPattern = ScalarPattern(patternForCanonical("Contact.PhoneNumber"))
var CryptoEd25519SignatureBase64Pattern = ScalarPattern(patternForCanonical("Crypto.Ed25519SignatureBase64"))
var CryptoPrefixedSHA256Pattern = ScalarPattern(patternForCanonical("Crypto.PrefixedSHA256"))
var CryptoRSAPrivateKeyPattern = ScalarPattern(patternForCanonical("Crypto.RSAPrivateKey"))
var CryptoRSAPublicKeyPattern = ScalarPattern(patternForCanonical("Crypto.RSAPublicKey"))
var CryptoSHA256Pattern = ScalarPattern(patternForCanonical("Crypto.SHA256"))
var DesignColorPattern = ScalarPattern(patternForCanonical("Design.Color"))
var FinanceCurrencyPattern = ScalarPattern(patternForCanonical("Finance.Currency"))
var GenericDecimalPattern = ScalarPattern(patternForCanonical("Generic.Decimal"))
var GeoCountryCodePattern = ScalarPattern(patternForCanonical("Geo.CountryCode"))
var GeoSubdivisionCodePattern = ScalarPattern(patternForCanonical("Geo.SubdivisionCode"))
var GitObjectIDPattern = ScalarPattern(patternForCanonical("Git.ObjectID"))
var GitPathPatternPattern = ScalarPattern(patternForCanonical("Git.PathPattern"))
var IdentitySlugPattern = ScalarPattern(patternForCanonical("Identity.Slug"))
var IdentityUUIDPattern = ScalarPattern(patternForCanonical("Identity.UUID"))
var IdentityUserIDPattern = ScalarPattern(patternForCanonical("Identity.UserID"))
var LocalizationLocalePattern = ScalarPattern(patternForCanonical("Localization.Locale"))
var NetworkDnsLabelPattern = ScalarPattern(patternForCanonical("Network.DnsLabel"))
var NetworkDomainNamePattern = ScalarPattern(patternForCanonical("Network.DomainName"))
var NetworkIpAddressPattern = ScalarPattern(patternForCanonical("Network.IpAddress"))
var NetworkUriPattern = ScalarPattern(patternForCanonical("Network.Uri"))
var NetworkUrlPattern = ScalarPattern(patternForCanonical("Network.Url"))
var PaymentCardLast4Pattern = ScalarPattern(patternForCanonical("Payment.CardLast4"))
var TemporalCronExpressionPattern = ScalarPattern(patternForCanonical("Temporal.CronExpression"))
var TemporalDurationPattern = ScalarPattern(patternForCanonical("Temporal.Duration"))
var TemporalPeriodPattern = ScalarPattern(patternForCanonical("Temporal.Period"))
var TemporalQuarterPattern = ScalarPattern(patternForCanonical("Temporal.Quarter"))
var TemporalTimePattern = ScalarPattern(patternForCanonical("Temporal.Time"))
var TemporalTimeZonePattern = ScalarPattern(patternForCanonical("Temporal.TimeZone"))
var TemporalYearPattern = ScalarPattern(patternForCanonical("Temporal.Year"))
var TextMarkdownPattern = ScalarPattern(patternForCanonical("Text.Markdown"))
var TextSqlPattern = ScalarPattern(patternForCanonical("Text.Sql"))
var VersionMSIXPattern = ScalarPattern(patternForCanonical("Version.MSIX"))
var VersionSemVerPattern = ScalarPattern(patternForCanonical("Version.SemVer"))

func validationErrorsFromError(err error) []ValidationError {
	if err == nil {
		return nil
	}
	message := err.Error()
	validator := "scalar"
	if strings.Contains(message, "reserved") {
		validator = "reservedWord"
	} else if strings.HasPrefix(message, "pattern:") {
		validator = "pattern"
	} else if strings.HasPrefix(message, "length:") {
		validator = "length"
	} else if strings.HasPrefix(message, "range:") {
		validator = "range"
	} else if strings.HasPrefix(message, "enum:") {
		validator = "enum"
	} else if strings.HasPrefix(message, "empty:") {
		validator = "required"
	} else if strings.HasPrefix(message, "custom:") {
		validator = "custom"
	} else if strings.HasPrefix(message, "parse:") {
		validator = "parse"
	}
	return []ValidationError{{Validator: validator, Message: message}}
}

func validateScalarValue(canonical string, value string) (bool, []ValidationError) {
	if err := callScalarValidate(canonical, value); err != nil {
		return false, validationErrorsFromError(err)
	}
	return true, nil
}

// scalarRequiredValueMissing reports whether a required scalar carries no value.
// Numeric and boolean kinds are exempt: 0 and false are legitimate values that
// Go cannot distinguish from an absent JSON key, so treating them as missing
// rejects valid payloads. The Python (`is None`) and TypeScript (`=== null`)
// bindings already accept them; this keeps Go in parity. GeoLocation is exempt
// for the same reason: its zero value is the point {"lat":0,"lon":0}.
func scalarRequiredValueMissing(value any) bool {
	if _, ok := value.(GeoLocation); ok {
		return false
	}
	rv := reflect.ValueOf(value)
	if !rv.IsValid() {
		return true
	}
	switch rv.Kind() {
	case reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return false
	}
	return rv.IsZero()
}

func scalarStringValue(value any) string {
	switch v := value.(type) {
	case EmbeddingVector:
		encoded, err := json.Marshal([]float32(v))
		if err == nil {
			return string(encoded)
		}
	case GenericJSON:
		return string(v)
	case GenericStringMap:
		encoded, err := json.Marshal(map[string]string(v))
		if err == nil {
			return string(encoded)
		}
	case GeoLocation:
		encoded, err := json.Marshal(v)
		if err == nil {
			return string(encoded)
		}
	case TemporalDateTime:
		return time.Time(v).Format(time.RFC3339Nano)
	case TemporalDuration:
		return time.Duration(v).String()
	}
	// Format via the underlying kind: fmt.Sprint on a scalar type whose
	// String() delegates back here would recurse infinitely.
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.String:
		return rv.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(rv.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(rv.Uint(), 10)
	case reflect.Float32:
		return strconv.FormatFloat(rv.Float(), 'g', -1, 32)
	case reflect.Float64:
		return strconv.FormatFloat(rv.Float(), 'g', -1, 64)
	case reflect.Bool:
		return strconv.FormatBool(rv.Bool())
	}
	return fmt.Sprint(value)
}

func ValidatorFor(canonical string) func(string) error {
	switch canonical {
	case "AI.TokenCount":
		return func(value string) error { return callScalarValidate(scalarNameAITokenCount, value) }
	case "AgentSkill.Name":
		return func(value string) error { return callScalarValidate(scalarNameAgentSkillName, value) }
	case "Auth.JWT":
		return func(value string) error { return callScalarValidate(scalarNameAuthJWT, value) }
	case "Auth.OtpCode":
		return func(value string) error { return callScalarValidate(scalarNameAuthOtpCode, value) }
	case "Auth.Password":
		return func(value string) error { return callScalarValidate(scalarNameAuthPassword, value) }
	case "Auth.TotpSecret":
		return func(value string) error { return callScalarValidate(scalarNameAuthTotpSecret, value) }
	case "Contact.Email":
		return func(value string) error { return callScalarValidate(scalarNameContactEmail, value) }
	case "Contact.EmailMailbox":
		return func(value string) error { return callScalarValidate(scalarNameContactEmailMailbox, value) }
	case "Contact.PhoneNumber":
		return func(value string) error { return callScalarValidate(scalarNameContactPhoneNumber, value) }
	case "Crypto.Base64":
		return func(value string) error { return callScalarValidate(scalarNameCryptoBase64, value) }
	case "Crypto.Ed25519SignatureBase64":
		return func(value string) error { return callScalarValidate(scalarNameCryptoEd25519SignatureBase64, value) }
	case "Crypto.PrefixedSHA256":
		return func(value string) error { return callScalarValidate(scalarNameCryptoPrefixedSHA256, value) }
	case "Crypto.RSAPrivateKey":
		return func(value string) error { return callScalarValidate(scalarNameCryptoRSAPrivateKey, value) }
	case "Crypto.RSAPublicKey":
		return func(value string) error { return callScalarValidate(scalarNameCryptoRSAPublicKey, value) }
	case "Crypto.SHA256":
		return func(value string) error { return callScalarValidate(scalarNameCryptoSHA256, value) }
	case "Design.Color":
		return func(value string) error { return callScalarValidate(scalarNameDesignColor, value) }
	case "Embedding.Vector":
		return func(value string) error { return callScalarValidate(scalarNameEmbeddingVector, value) }
	case "File.MediaType":
		return func(value string) error { return callScalarValidate(scalarNameFileMediaType, value) }
	case "File.Name":
		return func(value string) error { return callScalarValidate(scalarNameFileName, value) }
	case "File.RelativePath":
		return func(value string) error { return callScalarValidate(scalarNameFileRelativePath, value) }
	case "File.SizeBytes":
		return func(value string) error { return callScalarValidate(scalarNameFileSizeBytes, value) }
	case "Finance.Currency":
		return func(value string) error { return callScalarValidate(scalarNameFinanceCurrency, value) }
	case "Finance.ExchangeRate":
		return func(value string) error { return callScalarValidate(scalarNameFinanceExchangeRate, value) }
	case "Finance.MicroUSD":
		return func(value string) error { return callScalarValidate(scalarNameFinanceMicroUSD, value) }
	case "Finance.Money":
		return func(value string) error { return callScalarValidate(scalarNameFinanceMoney, value) }
	case "Finance.Percentage":
		return func(value string) error { return callScalarValidate(scalarNameFinancePercentage, value) }
	case "Finance.SignedMoney":
		return func(value string) error { return callScalarValidate(scalarNameFinanceSignedMoney, value) }
	case "Finance.SignedPercentage":
		return func(value string) error { return callScalarValidate(scalarNameFinanceSignedPercentage, value) }
	case "Generic.Boolean":
		return func(value string) error { return callScalarValidate(scalarNameGenericBoolean, value) }
	case "Generic.Count":
		return func(value string) error { return callScalarValidate(scalarNameGenericCount, value) }
	case "Generic.Decimal":
		return func(value string) error { return callScalarValidate(scalarNameGenericDecimal, value) }
	case "Generic.Float64":
		return func(value string) error { return callScalarValidate(scalarNameGenericFloat64, value) }
	case "Generic.Fraction":
		return func(value string) error { return callScalarValidate(scalarNameGenericFraction, value) }
	case "Generic.Int64":
		return func(value string) error { return callScalarValidate(scalarNameGenericInt64, value) }
	case "Generic.JSON":
		return func(value string) error { return callScalarValidate(scalarNameGenericJSON, value) }
	case "Generic.Probability":
		return func(value string) error { return callScalarValidate(scalarNameGenericProbability, value) }
	case "Generic.StringMap":
		return func(value string) error { return callScalarValidate(scalarNameGenericStringMap, value) }
	case "Generic.Text":
		return func(value string) error { return callScalarValidate(scalarNameGenericText, value) }
	case "Geo.CountryCode":
		return func(value string) error { return callScalarValidate(scalarNameGeoCountryCode, value) }
	case "Geo.Location":
		return func(value string) error { return callScalarValidate(scalarNameGeoLocation, value) }
	case "Geo.PostalCode":
		return func(value string) error { return callScalarValidate(scalarNameGeoPostalCode, value) }
	case "Geo.SubdivisionCode":
		return func(value string) error { return callScalarValidate(scalarNameGeoSubdivisionCode, value) }
	case "Git.ObjectID":
		return func(value string) error { return callScalarValidate(scalarNameGitObjectID, value) }
	case "Git.PathPattern":
		return func(value string) error { return callScalarValidate(scalarNameGitPathPattern, value) }
	case "Identity.Name":
		return func(value string) error { return callScalarValidate(scalarNameIdentityName, value) }
	case "Identity.Slug":
		return func(value string) error { return callScalarValidate(scalarNameIdentitySlug, value) }
	case "Identity.UUID":
		return func(value string) error { return callScalarValidate(scalarNameIdentityUUID, value) }
	case "Identity.UserID":
		return func(value string) error { return callScalarValidate(scalarNameIdentityUserID, value) }
	case "Localization.Locale":
		return func(value string) error { return callScalarValidate(scalarNameLocalizationLocale, value) }
	case "Network.DnsLabel":
		return func(value string) error { return callScalarValidate(scalarNameNetworkDnsLabel, value) }
	case "Network.DomainName":
		return func(value string) error { return callScalarValidate(scalarNameNetworkDomainName, value) }
	case "Network.Host":
		return func(value string) error { return callScalarValidate(scalarNameNetworkHost, value) }
	case "Network.IpAddress":
		return func(value string) error { return callScalarValidate(scalarNameNetworkIpAddress, value) }
	case "Network.Origin":
		return func(value string) error { return callScalarValidate(scalarNameNetworkOrigin, value) }
	case "Network.Port":
		return func(value string) error { return callScalarValidate(scalarNameNetworkPort, value) }
	case "Network.Uri":
		return func(value string) error { return callScalarValidate(scalarNameNetworkUri, value) }
	case "Network.Url":
		return func(value string) error { return callScalarValidate(scalarNameNetworkUrl, value) }
	case "Ordering.Rank":
		return func(value string) error { return callScalarValidate(scalarNameOrderingRank, value) }
	case "Pagination.Limit":
		return func(value string) error { return callScalarValidate(scalarNamePaginationLimit, value) }
	case "Pagination.Offset":
		return func(value string) error { return callScalarValidate(scalarNamePaginationOffset, value) }
	case "Payment.CardCvv":
		return func(value string) error { return callScalarValidate(scalarNamePaymentCardCvv, value) }
	case "Payment.CardLast4":
		return func(value string) error { return callScalarValidate(scalarNamePaymentCardLast4, value) }
	case "Payment.CardNetwork":
		return func(value string) error { return callScalarValidate(scalarNamePaymentCardNetwork, value) }
	case "Payment.CardNumber":
		return func(value string) error { return callScalarValidate(scalarNamePaymentCardNumber, value) }
	case "Temporal.CronExpression":
		return func(value string) error { return callScalarValidate(scalarNameTemporalCronExpression, value) }
	case "Temporal.Date":
		return func(value string) error { return callScalarValidate(scalarNameTemporalDate, value) }
	case "Temporal.DateTime":
		return func(value string) error { return callScalarValidate(scalarNameTemporalDateTime, value) }
	case "Temporal.DayOfMonth":
		return func(value string) error { return callScalarValidate(scalarNameTemporalDayOfMonth, value) }
	case "Temporal.Days":
		return func(value string) error { return callScalarValidate(scalarNameTemporalDays, value) }
	case "Temporal.Duration":
		return func(value string) error { return callScalarValidate(scalarNameTemporalDuration, value) }
	case "Temporal.FractionalSeconds":
		return func(value string) error { return callScalarValidate(scalarNameTemporalFractionalSeconds, value) }
	case "Temporal.Hours":
		return func(value string) error { return callScalarValidate(scalarNameTemporalHours, value) }
	case "Temporal.LocalDateTime":
		return func(value string) error { return callScalarValidate(scalarNameTemporalLocalDateTime, value) }
	case "Temporal.Milliseconds":
		return func(value string) error { return callScalarValidate(scalarNameTemporalMilliseconds, value) }
	case "Temporal.Minutes":
		return func(value string) error { return callScalarValidate(scalarNameTemporalMinutes, value) }
	case "Temporal.Month":
		return func(value string) error { return callScalarValidate(scalarNameTemporalMonth, value) }
	case "Temporal.MonthDay":
		return func(value string) error { return callScalarValidate(scalarNameTemporalMonthDay, value) }
	case "Temporal.Months":
		return func(value string) error { return callScalarValidate(scalarNameTemporalMonths, value) }
	case "Temporal.Period":
		return func(value string) error { return callScalarValidate(scalarNameTemporalPeriod, value) }
	case "Temporal.Quarter":
		return func(value string) error { return callScalarValidate(scalarNameTemporalQuarter, value) }
	case "Temporal.QuarterYear":
		return func(value string) error { return callScalarValidate(scalarNameTemporalQuarterYear, value) }
	case "Temporal.RecurrenceRule":
		return func(value string) error { return callScalarValidate(scalarNameTemporalRecurrenceRule, value) }
	case "Temporal.Seconds":
		return func(value string) error { return callScalarValidate(scalarNameTemporalSeconds, value) }
	case "Temporal.SignedPeriod":
		return func(value string) error { return callScalarValidate(scalarNameTemporalSignedPeriod, value) }
	case "Temporal.Time":
		return func(value string) error { return callScalarValidate(scalarNameTemporalTime, value) }
	case "Temporal.TimeZone":
		return func(value string) error { return callScalarValidate(scalarNameTemporalTimeZone, value) }
	case "Temporal.Year":
		return func(value string) error { return callScalarValidate(scalarNameTemporalYear, value) }
	case "Temporal.YearMonth":
		return func(value string) error { return callScalarValidate(scalarNameTemporalYearMonth, value) }
	case "Temporal.Years":
		return func(value string) error { return callScalarValidate(scalarNameTemporalYears, value) }
	case "Text.Markdown":
		return func(value string) error { return callScalarValidate(scalarNameTextMarkdown, value) }
	case "Text.Regex":
		return func(value string) error { return callScalarValidate(scalarNameTextRegex, value) }
	case "Text.Sql":
		return func(value string) error { return callScalarValidate(scalarNameTextSql, value) }
	case "Text.Utf16Offset":
		return func(value string) error { return callScalarValidate(scalarNameTextUtf16Offset, value) }
	case "Text.Utf8ByteOffset":
		return func(value string) error { return callScalarValidate(scalarNameTextUtf8ByteOffset, value) }
	case "Version.MSIX":
		return func(value string) error { return callScalarValidate(scalarNameVersionMSIX, value) }
	case "Version.Revision":
		return func(value string) error { return callScalarValidate(scalarNameVersionRevision, value) }
	case "Version.SemVer":
		return func(value string) error { return callScalarValidate(scalarNameVersionSemVer, value) }
	default:
		return nil
	}
}

// ParseAITokenCount validates and returns the canonical form of a AI.TokenCount value.
func ParseAITokenCount(value string) (string, error) {
	return callScalarParse(scalarNameAITokenCount, value)
}

// NormalizeAITokenCount returns the canonical form of a AI.TokenCount value without enforcing shape.
func NormalizeAITokenCount(value string) (string, error) {
	return callScalarNormalize(scalarNameAITokenCount, value)
}

// ValidateAITokenCount enforces the shape of a AI.TokenCount value.
func ValidateAITokenCount(value string) error {
	return callScalarValidate(scalarNameAITokenCount, value)
}

func (v AITokenCount) String() string {
	return scalarStringValue(v)
}

// Validate validates AITokenCount and returns whether validation passed along with any errors.
func (v AITokenCount) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameAITokenCount, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v AITokenCount) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseAgentSkillName validates and returns the canonical form of a AgentSkill.Name value.
func ParseAgentSkillName(value string) (string, error) {
	return callScalarParse(scalarNameAgentSkillName, value)
}

// NormalizeAgentSkillName returns the canonical form of a AgentSkill.Name value without enforcing shape.
func NormalizeAgentSkillName(value string) (string, error) {
	return callScalarNormalize(scalarNameAgentSkillName, value)
}

// ValidateAgentSkillName enforces the shape of a AgentSkill.Name value.
func ValidateAgentSkillName(value string) error {
	return callScalarValidate(scalarNameAgentSkillName, value)
}

func (v AgentSkillName) String() string {
	return string(v)
}

func (v AgentSkillName) ToLower() string {
	return strings.ToLower(string(v))
}

func (v AgentSkillName) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v AgentSkillName) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates AgentSkillName and returns whether validation passed along with any errors.
func (v AgentSkillName) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameAgentSkillName, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v AgentSkillName) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseAuthJWT validates and returns the canonical form of a Auth.JWT value.
func ParseAuthJWT(value string) (string, error) { return callScalarParse(scalarNameAuthJWT, value) }

// NormalizeAuthJWT returns the canonical form of a Auth.JWT value without enforcing shape.
func NormalizeAuthJWT(value string) (string, error) {
	return callScalarNormalize(scalarNameAuthJWT, value)
}

// ValidateAuthJWT enforces the shape of a Auth.JWT value.
func ValidateAuthJWT(value string) error { return callScalarValidate(scalarNameAuthJWT, value) }

func (v AuthJWT) String() string {
	return string(v)
}

func (v AuthJWT) ToLower() string {
	return strings.ToLower(string(v))
}

func (v AuthJWT) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v AuthJWT) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates AuthJWT and returns whether validation passed along with any errors.
func (v AuthJWT) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameAuthJWT, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v AuthJWT) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseAuthOtpCode validates and returns the canonical form of a Auth.OtpCode value.
func ParseAuthOtpCode(value string) (string, error) {
	return callScalarParse(scalarNameAuthOtpCode, value)
}

// NormalizeAuthOtpCode returns the canonical form of a Auth.OtpCode value without enforcing shape.
func NormalizeAuthOtpCode(value string) (string, error) {
	return callScalarNormalize(scalarNameAuthOtpCode, value)
}

// ValidateAuthOtpCode enforces the shape of a Auth.OtpCode value.
func ValidateAuthOtpCode(value string) error { return callScalarValidate(scalarNameAuthOtpCode, value) }

func (v AuthOtpCode) String() string {
	return string(v)
}

func (v AuthOtpCode) ToLower() string {
	return strings.ToLower(string(v))
}

func (v AuthOtpCode) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v AuthOtpCode) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates AuthOtpCode and returns whether validation passed along with any errors.
func (v AuthOtpCode) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameAuthOtpCode, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v AuthOtpCode) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseAuthPassword validates and returns the canonical form of a Auth.Password value.
func ParseAuthPassword(value string) (string, error) {
	return callScalarParse(scalarNameAuthPassword, value)
}

// NormalizeAuthPassword returns the canonical form of a Auth.Password value without enforcing shape.
func NormalizeAuthPassword(value string) (string, error) {
	return callScalarNormalize(scalarNameAuthPassword, value)
}

// ValidateAuthPassword enforces the shape of a Auth.Password value.
func ValidateAuthPassword(value string) error {
	return callScalarValidate(scalarNameAuthPassword, value)
}

func (v AuthPassword) String() string {
	return string(v)
}

func (v AuthPassword) ToLower() string {
	return strings.ToLower(string(v))
}

func (v AuthPassword) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v AuthPassword) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates AuthPassword and returns whether validation passed along with any errors.
func (v AuthPassword) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameAuthPassword, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v AuthPassword) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseAuthTotpSecret validates and returns the canonical form of a Auth.TotpSecret value.
func ParseAuthTotpSecret(value string) (string, error) {
	return callScalarParse(scalarNameAuthTotpSecret, value)
}

// NormalizeAuthTotpSecret returns the canonical form of a Auth.TotpSecret value without enforcing shape.
func NormalizeAuthTotpSecret(value string) (string, error) {
	return callScalarNormalize(scalarNameAuthTotpSecret, value)
}

// ValidateAuthTotpSecret enforces the shape of a Auth.TotpSecret value.
func ValidateAuthTotpSecret(value string) error {
	return callScalarValidate(scalarNameAuthTotpSecret, value)
}

func (v AuthTotpSecret) String() string {
	return string(v)
}

func (v AuthTotpSecret) ToLower() string {
	return strings.ToLower(string(v))
}

func (v AuthTotpSecret) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v AuthTotpSecret) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates AuthTotpSecret and returns whether validation passed along with any errors.
func (v AuthTotpSecret) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameAuthTotpSecret, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v AuthTotpSecret) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseContactEmail validates and returns the canonical form of a Contact.Email value.
func ParseContactEmail(value string) (string, error) {
	return callScalarParse(scalarNameContactEmail, value)
}

// NormalizeContactEmail returns the canonical form of a Contact.Email value without enforcing shape.
func NormalizeContactEmail(value string) (string, error) {
	return callScalarNormalize(scalarNameContactEmail, value)
}

// ValidateContactEmail enforces the shape of a Contact.Email value.
func ValidateContactEmail(value string) error {
	return callScalarValidate(scalarNameContactEmail, value)
}

func (v ContactEmail) String() string {
	return string(v)
}

func (v ContactEmail) ToLower() string {
	return strings.ToLower(string(v))
}

func (v ContactEmail) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v ContactEmail) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates ContactEmail and returns whether validation passed along with any errors.
func (v ContactEmail) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameContactEmail, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v ContactEmail) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseContactEmailMailbox validates and returns the canonical form of a Contact.EmailMailbox value.
func ParseContactEmailMailbox(value string) (string, error) {
	return callScalarParse(scalarNameContactEmailMailbox, value)
}

// NormalizeContactEmailMailbox returns the canonical form of a Contact.EmailMailbox value without enforcing shape.
func NormalizeContactEmailMailbox(value string) (string, error) {
	return callScalarNormalize(scalarNameContactEmailMailbox, value)
}

// ValidateContactEmailMailbox enforces the shape of a Contact.EmailMailbox value.
func ValidateContactEmailMailbox(value string) error {
	return callScalarValidate(scalarNameContactEmailMailbox, value)
}

func (v ContactEmailMailbox) String() string {
	return string(v)
}

func (v ContactEmailMailbox) ToLower() string {
	return strings.ToLower(string(v))
}

func (v ContactEmailMailbox) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v ContactEmailMailbox) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates ContactEmailMailbox and returns whether validation passed along with any errors.
func (v ContactEmailMailbox) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameContactEmailMailbox, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v ContactEmailMailbox) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseContactPhoneNumber validates and returns the canonical form of a Contact.PhoneNumber value.
func ParseContactPhoneNumber(value string) (string, error) {
	return callScalarParse(scalarNameContactPhoneNumber, value)
}

// NormalizeContactPhoneNumber returns the canonical form of a Contact.PhoneNumber value without enforcing shape.
func NormalizeContactPhoneNumber(value string) (string, error) {
	return callScalarNormalize(scalarNameContactPhoneNumber, value)
}

// ValidateContactPhoneNumber enforces the shape of a Contact.PhoneNumber value.
func ValidateContactPhoneNumber(value string) error {
	return callScalarValidate(scalarNameContactPhoneNumber, value)
}

func (v ContactPhoneNumber) String() string {
	return string(v)
}

func (v ContactPhoneNumber) ToLower() string {
	return strings.ToLower(string(v))
}

func (v ContactPhoneNumber) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v ContactPhoneNumber) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates ContactPhoneNumber and returns whether validation passed along with any errors.
func (v ContactPhoneNumber) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameContactPhoneNumber, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v ContactPhoneNumber) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseCryptoBase64 validates and returns the canonical form of a Crypto.Base64 value.
func ParseCryptoBase64(value string) (string, error) {
	return callScalarParse(scalarNameCryptoBase64, value)
}

// NormalizeCryptoBase64 returns the canonical form of a Crypto.Base64 value without enforcing shape.
func NormalizeCryptoBase64(value string) (string, error) {
	return callScalarNormalize(scalarNameCryptoBase64, value)
}

// ValidateCryptoBase64 enforces the shape of a Crypto.Base64 value.
func ValidateCryptoBase64(value string) error {
	return callScalarValidate(scalarNameCryptoBase64, value)
}

func (v CryptoBase64) String() string {
	return string(v)
}

func (v CryptoBase64) ToLower() string {
	return strings.ToLower(string(v))
}

func (v CryptoBase64) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v CryptoBase64) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates CryptoBase64 and returns whether validation passed along with any errors.
func (v CryptoBase64) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameCryptoBase64, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v CryptoBase64) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseCryptoEd25519SignatureBase64 validates and returns the canonical form of a Crypto.Ed25519SignatureBase64 value.
func ParseCryptoEd25519SignatureBase64(value string) (string, error) {
	return callScalarParse(scalarNameCryptoEd25519SignatureBase64, value)
}

// NormalizeCryptoEd25519SignatureBase64 returns the canonical form of a Crypto.Ed25519SignatureBase64 value without enforcing shape.
func NormalizeCryptoEd25519SignatureBase64(value string) (string, error) {
	return callScalarNormalize(scalarNameCryptoEd25519SignatureBase64, value)
}

// ValidateCryptoEd25519SignatureBase64 enforces the shape of a Crypto.Ed25519SignatureBase64 value.
func ValidateCryptoEd25519SignatureBase64(value string) error {
	return callScalarValidate(scalarNameCryptoEd25519SignatureBase64, value)
}

func (v CryptoEd25519SignatureBase64) String() string {
	return string(v)
}

func (v CryptoEd25519SignatureBase64) ToLower() string {
	return strings.ToLower(string(v))
}

func (v CryptoEd25519SignatureBase64) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v CryptoEd25519SignatureBase64) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates CryptoEd25519SignatureBase64 and returns whether validation passed along with any errors.
func (v CryptoEd25519SignatureBase64) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameCryptoEd25519SignatureBase64, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v CryptoEd25519SignatureBase64) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseCryptoPrefixedSHA256 validates and returns the canonical form of a Crypto.PrefixedSHA256 value.
func ParseCryptoPrefixedSHA256(value string) (string, error) {
	return callScalarParse(scalarNameCryptoPrefixedSHA256, value)
}

// NormalizeCryptoPrefixedSHA256 returns the canonical form of a Crypto.PrefixedSHA256 value without enforcing shape.
func NormalizeCryptoPrefixedSHA256(value string) (string, error) {
	return callScalarNormalize(scalarNameCryptoPrefixedSHA256, value)
}

// ValidateCryptoPrefixedSHA256 enforces the shape of a Crypto.PrefixedSHA256 value.
func ValidateCryptoPrefixedSHA256(value string) error {
	return callScalarValidate(scalarNameCryptoPrefixedSHA256, value)
}

func (v CryptoPrefixedSHA256) String() string {
	return string(v)
}

func (v CryptoPrefixedSHA256) ToLower() string {
	return strings.ToLower(string(v))
}

func (v CryptoPrefixedSHA256) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v CryptoPrefixedSHA256) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates CryptoPrefixedSHA256 and returns whether validation passed along with any errors.
func (v CryptoPrefixedSHA256) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameCryptoPrefixedSHA256, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v CryptoPrefixedSHA256) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseCryptoRSAPrivateKey validates and returns the canonical form of a Crypto.RSAPrivateKey value.
func ParseCryptoRSAPrivateKey(value string) (string, error) {
	return callScalarParse(scalarNameCryptoRSAPrivateKey, value)
}

// NormalizeCryptoRSAPrivateKey returns the canonical form of a Crypto.RSAPrivateKey value without enforcing shape.
func NormalizeCryptoRSAPrivateKey(value string) (string, error) {
	return callScalarNormalize(scalarNameCryptoRSAPrivateKey, value)
}

// ValidateCryptoRSAPrivateKey enforces the shape of a Crypto.RSAPrivateKey value.
func ValidateCryptoRSAPrivateKey(value string) error {
	return callScalarValidate(scalarNameCryptoRSAPrivateKey, value)
}

func (v CryptoRSAPrivateKey) String() string {
	return string(v)
}

func (v CryptoRSAPrivateKey) ToLower() string {
	return strings.ToLower(string(v))
}

func (v CryptoRSAPrivateKey) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v CryptoRSAPrivateKey) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates CryptoRSAPrivateKey and returns whether validation passed along with any errors.
func (v CryptoRSAPrivateKey) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameCryptoRSAPrivateKey, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v CryptoRSAPrivateKey) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseCryptoRSAPublicKey validates and returns the canonical form of a Crypto.RSAPublicKey value.
func ParseCryptoRSAPublicKey(value string) (string, error) {
	return callScalarParse(scalarNameCryptoRSAPublicKey, value)
}

// NormalizeCryptoRSAPublicKey returns the canonical form of a Crypto.RSAPublicKey value without enforcing shape.
func NormalizeCryptoRSAPublicKey(value string) (string, error) {
	return callScalarNormalize(scalarNameCryptoRSAPublicKey, value)
}

// ValidateCryptoRSAPublicKey enforces the shape of a Crypto.RSAPublicKey value.
func ValidateCryptoRSAPublicKey(value string) error {
	return callScalarValidate(scalarNameCryptoRSAPublicKey, value)
}

func (v CryptoRSAPublicKey) String() string {
	return string(v)
}

func (v CryptoRSAPublicKey) ToLower() string {
	return strings.ToLower(string(v))
}

func (v CryptoRSAPublicKey) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v CryptoRSAPublicKey) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates CryptoRSAPublicKey and returns whether validation passed along with any errors.
func (v CryptoRSAPublicKey) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameCryptoRSAPublicKey, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v CryptoRSAPublicKey) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseCryptoSHA256 validates and returns the canonical form of a Crypto.SHA256 value.
func ParseCryptoSHA256(value string) (string, error) {
	return callScalarParse(scalarNameCryptoSHA256, value)
}

// NormalizeCryptoSHA256 returns the canonical form of a Crypto.SHA256 value without enforcing shape.
func NormalizeCryptoSHA256(value string) (string, error) {
	return callScalarNormalize(scalarNameCryptoSHA256, value)
}

// ValidateCryptoSHA256 enforces the shape of a Crypto.SHA256 value.
func ValidateCryptoSHA256(value string) error {
	return callScalarValidate(scalarNameCryptoSHA256, value)
}

func (v CryptoSHA256) String() string {
	return string(v)
}

func (v CryptoSHA256) ToLower() string {
	return strings.ToLower(string(v))
}

func (v CryptoSHA256) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v CryptoSHA256) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates CryptoSHA256 and returns whether validation passed along with any errors.
func (v CryptoSHA256) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameCryptoSHA256, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v CryptoSHA256) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseDesignColor validates and returns the canonical form of a Design.Color value.
func ParseDesignColor(value string) (string, error) {
	return callScalarParse(scalarNameDesignColor, value)
}

// NormalizeDesignColor returns the canonical form of a Design.Color value without enforcing shape.
func NormalizeDesignColor(value string) (string, error) {
	return callScalarNormalize(scalarNameDesignColor, value)
}

// ValidateDesignColor enforces the shape of a Design.Color value.
func ValidateDesignColor(value string) error { return callScalarValidate(scalarNameDesignColor, value) }

func (v DesignColor) String() string {
	return string(v)
}

func (v DesignColor) ToLower() string {
	return strings.ToLower(string(v))
}

func (v DesignColor) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v DesignColor) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates DesignColor and returns whether validation passed along with any errors.
func (v DesignColor) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameDesignColor, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v DesignColor) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseEmbeddingVector validates and returns the canonical form of a Embedding.Vector value.
func ParseEmbeddingVector(value string) (string, error) {
	return callScalarParse(scalarNameEmbeddingVector, value)
}

// NormalizeEmbeddingVector returns the canonical form of a Embedding.Vector value without enforcing shape.
func NormalizeEmbeddingVector(value string) (string, error) {
	return callScalarNormalize(scalarNameEmbeddingVector, value)
}

// ValidateEmbeddingVector enforces the shape of a Embedding.Vector value.
func ValidateEmbeddingVector(value string) error {
	return callScalarValidate(scalarNameEmbeddingVector, value)
}

func (v EmbeddingVector) String() string {
	return scalarStringValue(v)
}

// Validate validates EmbeddingVector and returns whether validation passed along with any errors.
func (v EmbeddingVector) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameEmbeddingVector, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v EmbeddingVector) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseFileMediaType validates and returns the canonical form of a File.MediaType value.
func ParseFileMediaType(value string) (string, error) {
	return callScalarParse(scalarNameFileMediaType, value)
}

// NormalizeFileMediaType returns the canonical form of a File.MediaType value without enforcing shape.
func NormalizeFileMediaType(value string) (string, error) {
	return callScalarNormalize(scalarNameFileMediaType, value)
}

// ValidateFileMediaType enforces the shape of a File.MediaType value.
func ValidateFileMediaType(value string) error {
	return callScalarValidate(scalarNameFileMediaType, value)
}

func (v FileMediaType) String() string {
	return string(v)
}

func (v FileMediaType) ToLower() string {
	return strings.ToLower(string(v))
}

func (v FileMediaType) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v FileMediaType) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates FileMediaType and returns whether validation passed along with any errors.
func (v FileMediaType) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameFileMediaType, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v FileMediaType) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseFileName validates and returns the canonical form of a File.Name value.
func ParseFileName(value string) (string, error) { return callScalarParse(scalarNameFileName, value) }

// NormalizeFileName returns the canonical form of a File.Name value without enforcing shape.
func NormalizeFileName(value string) (string, error) {
	return callScalarNormalize(scalarNameFileName, value)
}

// ValidateFileName enforces the shape of a File.Name value.
func ValidateFileName(value string) error { return callScalarValidate(scalarNameFileName, value) }

func (v FileName) String() string {
	return string(v)
}

func (v FileName) ToLower() string {
	return strings.ToLower(string(v))
}

func (v FileName) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v FileName) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates FileName and returns whether validation passed along with any errors.
func (v FileName) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameFileName, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v FileName) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseFileRelativePath validates and returns the canonical form of a File.RelativePath value.
func ParseFileRelativePath(value string) (string, error) {
	return callScalarParse(scalarNameFileRelativePath, value)
}

// NormalizeFileRelativePath returns the canonical form of a File.RelativePath value without enforcing shape.
func NormalizeFileRelativePath(value string) (string, error) {
	return callScalarNormalize(scalarNameFileRelativePath, value)
}

// ValidateFileRelativePath enforces the shape of a File.RelativePath value.
func ValidateFileRelativePath(value string) error {
	return callScalarValidate(scalarNameFileRelativePath, value)
}

func (v FileRelativePath) String() string {
	return string(v)
}

func (v FileRelativePath) ToLower() string {
	return strings.ToLower(string(v))
}

func (v FileRelativePath) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v FileRelativePath) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates FileRelativePath and returns whether validation passed along with any errors.
func (v FileRelativePath) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameFileRelativePath, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v FileRelativePath) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseFileSizeBytes validates and returns the canonical form of a File.SizeBytes value.
func ParseFileSizeBytes(value string) (string, error) {
	return callScalarParse(scalarNameFileSizeBytes, value)
}

// NormalizeFileSizeBytes returns the canonical form of a File.SizeBytes value without enforcing shape.
func NormalizeFileSizeBytes(value string) (string, error) {
	return callScalarNormalize(scalarNameFileSizeBytes, value)
}

// ValidateFileSizeBytes enforces the shape of a File.SizeBytes value.
func ValidateFileSizeBytes(value string) error {
	return callScalarValidate(scalarNameFileSizeBytes, value)
}

func (v FileSizeBytes) String() string {
	return scalarStringValue(v)
}

// Validate validates FileSizeBytes and returns whether validation passed along with any errors.
func (v FileSizeBytes) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameFileSizeBytes, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v FileSizeBytes) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseFinanceCurrency validates and returns the canonical form of a Finance.Currency value.
func ParseFinanceCurrency(value string) (string, error) {
	return callScalarParse(scalarNameFinanceCurrency, value)
}

// NormalizeFinanceCurrency returns the canonical form of a Finance.Currency value without enforcing shape.
func NormalizeFinanceCurrency(value string) (string, error) {
	return callScalarNormalize(scalarNameFinanceCurrency, value)
}

// ValidateFinanceCurrency enforces the shape of a Finance.Currency value.
func ValidateFinanceCurrency(value string) error {
	return callScalarValidate(scalarNameFinanceCurrency, value)
}

func (v FinanceCurrency) String() string {
	return string(v)
}

func (v FinanceCurrency) ToLower() string {
	return strings.ToLower(string(v))
}

func (v FinanceCurrency) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v FinanceCurrency) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates FinanceCurrency and returns whether validation passed along with any errors.
func (v FinanceCurrency) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameFinanceCurrency, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v FinanceCurrency) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseFinanceExchangeRate validates and returns the canonical form of a Finance.ExchangeRate value.
func ParseFinanceExchangeRate(value string) (string, error) {
	return callScalarParse(scalarNameFinanceExchangeRate, value)
}

// NormalizeFinanceExchangeRate returns the canonical form of a Finance.ExchangeRate value without enforcing shape.
func NormalizeFinanceExchangeRate(value string) (string, error) {
	return callScalarNormalize(scalarNameFinanceExchangeRate, value)
}

// ValidateFinanceExchangeRate enforces the shape of a Finance.ExchangeRate value.
func ValidateFinanceExchangeRate(value string) error {
	return callScalarValidate(scalarNameFinanceExchangeRate, value)
}

func (v FinanceExchangeRate) String() string {
	return string(v)
}

func (v FinanceExchangeRate) ToLower() string {
	return strings.ToLower(string(v))
}

func (v FinanceExchangeRate) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v FinanceExchangeRate) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates FinanceExchangeRate and returns whether validation passed along with any errors.
func (v FinanceExchangeRate) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameFinanceExchangeRate, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v FinanceExchangeRate) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseFinanceMicroUSD validates and returns the canonical form of a Finance.MicroUSD value.
func ParseFinanceMicroUSD(value string) (string, error) {
	return callScalarParse(scalarNameFinanceMicroUSD, value)
}

// NormalizeFinanceMicroUSD returns the canonical form of a Finance.MicroUSD value without enforcing shape.
func NormalizeFinanceMicroUSD(value string) (string, error) {
	return callScalarNormalize(scalarNameFinanceMicroUSD, value)
}

// ValidateFinanceMicroUSD enforces the shape of a Finance.MicroUSD value.
func ValidateFinanceMicroUSD(value string) error {
	return callScalarValidate(scalarNameFinanceMicroUSD, value)
}

func (v FinanceMicroUSD) String() string {
	return scalarStringValue(v)
}

// Validate validates FinanceMicroUSD and returns whether validation passed along with any errors.
func (v FinanceMicroUSD) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameFinanceMicroUSD, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v FinanceMicroUSD) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseFinanceMoney validates and returns the canonical form of a Finance.Money value.
func ParseFinanceMoney(value string) (string, error) {
	return callScalarParse(scalarNameFinanceMoney, value)
}

// NormalizeFinanceMoney returns the canonical form of a Finance.Money value without enforcing shape.
func NormalizeFinanceMoney(value string) (string, error) {
	return callScalarNormalize(scalarNameFinanceMoney, value)
}

// ValidateFinanceMoney enforces the shape of a Finance.Money value.
func ValidateFinanceMoney(value string) error {
	return callScalarValidate(scalarNameFinanceMoney, value)
}

func (v FinanceMoney) String() string {
	return scalarStringValue(v)
}

// Validate validates FinanceMoney and returns whether validation passed along with any errors.
func (v FinanceMoney) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameFinanceMoney, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v FinanceMoney) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseFinancePercentage validates and returns the canonical form of a Finance.Percentage value.
func ParseFinancePercentage(value string) (string, error) {
	return callScalarParse(scalarNameFinancePercentage, value)
}

// NormalizeFinancePercentage returns the canonical form of a Finance.Percentage value without enforcing shape.
func NormalizeFinancePercentage(value string) (string, error) {
	return callScalarNormalize(scalarNameFinancePercentage, value)
}

// ValidateFinancePercentage enforces the shape of a Finance.Percentage value.
func ValidateFinancePercentage(value string) error {
	return callScalarValidate(scalarNameFinancePercentage, value)
}

func (v FinancePercentage) String() string {
	return string(v)
}

func (v FinancePercentage) ToLower() string {
	return strings.ToLower(string(v))
}

func (v FinancePercentage) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v FinancePercentage) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates FinancePercentage and returns whether validation passed along with any errors.
func (v FinancePercentage) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameFinancePercentage, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v FinancePercentage) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseFinanceSignedMoney validates and returns the canonical form of a Finance.SignedMoney value.
func ParseFinanceSignedMoney(value string) (string, error) {
	return callScalarParse(scalarNameFinanceSignedMoney, value)
}

// NormalizeFinanceSignedMoney returns the canonical form of a Finance.SignedMoney value without enforcing shape.
func NormalizeFinanceSignedMoney(value string) (string, error) {
	return callScalarNormalize(scalarNameFinanceSignedMoney, value)
}

// ValidateFinanceSignedMoney enforces the shape of a Finance.SignedMoney value.
func ValidateFinanceSignedMoney(value string) error {
	return callScalarValidate(scalarNameFinanceSignedMoney, value)
}

func (v FinanceSignedMoney) String() string {
	return scalarStringValue(v)
}

// Validate validates FinanceSignedMoney and returns whether validation passed along with any errors.
func (v FinanceSignedMoney) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameFinanceSignedMoney, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v FinanceSignedMoney) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseFinanceSignedPercentage validates and returns the canonical form of a Finance.SignedPercentage value.
func ParseFinanceSignedPercentage(value string) (string, error) {
	return callScalarParse(scalarNameFinanceSignedPercentage, value)
}

// NormalizeFinanceSignedPercentage returns the canonical form of a Finance.SignedPercentage value without enforcing shape.
func NormalizeFinanceSignedPercentage(value string) (string, error) {
	return callScalarNormalize(scalarNameFinanceSignedPercentage, value)
}

// ValidateFinanceSignedPercentage enforces the shape of a Finance.SignedPercentage value.
func ValidateFinanceSignedPercentage(value string) error {
	return callScalarValidate(scalarNameFinanceSignedPercentage, value)
}

func (v FinanceSignedPercentage) String() string {
	return string(v)
}

func (v FinanceSignedPercentage) ToLower() string {
	return strings.ToLower(string(v))
}

func (v FinanceSignedPercentage) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v FinanceSignedPercentage) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates FinanceSignedPercentage and returns whether validation passed along with any errors.
func (v FinanceSignedPercentage) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameFinanceSignedPercentage, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v FinanceSignedPercentage) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseGenericBoolean validates and returns the canonical form of a Generic.Boolean value.
func ParseGenericBoolean(value string) (string, error) {
	return callScalarParse(scalarNameGenericBoolean, value)
}

// NormalizeGenericBoolean returns the canonical form of a Generic.Boolean value without enforcing shape.
func NormalizeGenericBoolean(value string) (string, error) {
	return callScalarNormalize(scalarNameGenericBoolean, value)
}

// ValidateGenericBoolean enforces the shape of a Generic.Boolean value.
func ValidateGenericBoolean(value string) error {
	return callScalarValidate(scalarNameGenericBoolean, value)
}

func (v GenericBoolean) String() string {
	return scalarStringValue(v)
}

// Validate validates GenericBoolean and returns whether validation passed along with any errors.
func (v GenericBoolean) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameGenericBoolean, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v GenericBoolean) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseGenericCount validates and returns the canonical form of a Generic.Count value.
func ParseGenericCount(value string) (string, error) {
	return callScalarParse(scalarNameGenericCount, value)
}

// NormalizeGenericCount returns the canonical form of a Generic.Count value without enforcing shape.
func NormalizeGenericCount(value string) (string, error) {
	return callScalarNormalize(scalarNameGenericCount, value)
}

// ValidateGenericCount enforces the shape of a Generic.Count value.
func ValidateGenericCount(value string) error {
	return callScalarValidate(scalarNameGenericCount, value)
}

func (v GenericCount) String() string {
	return scalarStringValue(v)
}

// Validate validates GenericCount and returns whether validation passed along with any errors.
func (v GenericCount) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameGenericCount, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v GenericCount) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseGenericDecimal validates and returns the canonical form of a Generic.Decimal value.
func ParseGenericDecimal(value string) (string, error) {
	return callScalarParse(scalarNameGenericDecimal, value)
}

// NormalizeGenericDecimal returns the canonical form of a Generic.Decimal value without enforcing shape.
func NormalizeGenericDecimal(value string) (string, error) {
	return callScalarNormalize(scalarNameGenericDecimal, value)
}

// ValidateGenericDecimal enforces the shape of a Generic.Decimal value.
func ValidateGenericDecimal(value string) error {
	return callScalarValidate(scalarNameGenericDecimal, value)
}

func (v GenericDecimal) String() string {
	return string(v)
}

func (v GenericDecimal) ToLower() string {
	return strings.ToLower(string(v))
}

func (v GenericDecimal) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v GenericDecimal) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates GenericDecimal and returns whether validation passed along with any errors.
func (v GenericDecimal) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameGenericDecimal, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v GenericDecimal) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseGenericFloat64 validates and returns the canonical form of a Generic.Float64 value.
func ParseGenericFloat64(value string) (string, error) {
	return callScalarParse(scalarNameGenericFloat64, value)
}

// NormalizeGenericFloat64 returns the canonical form of a Generic.Float64 value without enforcing shape.
func NormalizeGenericFloat64(value string) (string, error) {
	return callScalarNormalize(scalarNameGenericFloat64, value)
}

// ValidateGenericFloat64 enforces the shape of a Generic.Float64 value.
func ValidateGenericFloat64(value string) error {
	return callScalarValidate(scalarNameGenericFloat64, value)
}

func (v GenericFloat64) String() string {
	return scalarStringValue(v)
}

// Validate validates GenericFloat64 and returns whether validation passed along with any errors.
func (v GenericFloat64) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameGenericFloat64, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v GenericFloat64) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseGenericFraction validates and returns the canonical form of a Generic.Fraction value.
func ParseGenericFraction(value string) (string, error) {
	return callScalarParse(scalarNameGenericFraction, value)
}

// NormalizeGenericFraction returns the canonical form of a Generic.Fraction value without enforcing shape.
func NormalizeGenericFraction(value string) (string, error) {
	return callScalarNormalize(scalarNameGenericFraction, value)
}

// ValidateGenericFraction enforces the shape of a Generic.Fraction value.
func ValidateGenericFraction(value string) error {
	return callScalarValidate(scalarNameGenericFraction, value)
}

func (v GenericFraction) String() string {
	return scalarStringValue(v)
}

// Validate validates GenericFraction and returns whether validation passed along with any errors.
func (v GenericFraction) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameGenericFraction, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v GenericFraction) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseGenericInt64 validates and returns the canonical form of a Generic.Int64 value.
func ParseGenericInt64(value string) (string, error) {
	return callScalarParse(scalarNameGenericInt64, value)
}

// NormalizeGenericInt64 returns the canonical form of a Generic.Int64 value without enforcing shape.
func NormalizeGenericInt64(value string) (string, error) {
	return callScalarNormalize(scalarNameGenericInt64, value)
}

// ValidateGenericInt64 enforces the shape of a Generic.Int64 value.
func ValidateGenericInt64(value string) error {
	return callScalarValidate(scalarNameGenericInt64, value)
}

func (v GenericInt64) String() string {
	return scalarStringValue(v)
}

// Validate validates GenericInt64 and returns whether validation passed along with any errors.
func (v GenericInt64) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameGenericInt64, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v GenericInt64) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseGenericJSON validates and returns the canonical form of a Generic.JSON value.
func ParseGenericJSON(value string) (string, error) {
	return callScalarParse(scalarNameGenericJSON, value)
}

// NormalizeGenericJSON returns the canonical form of a Generic.JSON value without enforcing shape.
func NormalizeGenericJSON(value string) (string, error) {
	return callScalarNormalize(scalarNameGenericJSON, value)
}

// ValidateGenericJSON enforces the shape of a Generic.JSON value.
func ValidateGenericJSON(value string) error { return callScalarValidate(scalarNameGenericJSON, value) }

func (v GenericJSON) String() string {
	return scalarStringValue(v)
}

// Validate validates GenericJSON and returns whether validation passed along with any errors.
func (v GenericJSON) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameGenericJSON, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v GenericJSON) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseGenericProbability validates and returns the canonical form of a Generic.Probability value.
func ParseGenericProbability(value string) (string, error) {
	return callScalarParse(scalarNameGenericProbability, value)
}

// NormalizeGenericProbability returns the canonical form of a Generic.Probability value without enforcing shape.
func NormalizeGenericProbability(value string) (string, error) {
	return callScalarNormalize(scalarNameGenericProbability, value)
}

// ValidateGenericProbability enforces the shape of a Generic.Probability value.
func ValidateGenericProbability(value string) error {
	return callScalarValidate(scalarNameGenericProbability, value)
}

func (v GenericProbability) String() string {
	return scalarStringValue(v)
}

// Validate validates GenericProbability and returns whether validation passed along with any errors.
func (v GenericProbability) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameGenericProbability, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v GenericProbability) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseGenericStringMap validates and returns the canonical form of a Generic.StringMap value.
func ParseGenericStringMap(value string) (string, error) {
	return callScalarParse(scalarNameGenericStringMap, value)
}

// NormalizeGenericStringMap returns the canonical form of a Generic.StringMap value without enforcing shape.
func NormalizeGenericStringMap(value string) (string, error) {
	return callScalarNormalize(scalarNameGenericStringMap, value)
}

// ValidateGenericStringMap enforces the shape of a Generic.StringMap value.
func ValidateGenericStringMap(value string) error {
	return callScalarValidate(scalarNameGenericStringMap, value)
}

func (v GenericStringMap) String() string {
	return scalarStringValue(v)
}

// Validate validates GenericStringMap and returns whether validation passed along with any errors.
func (v GenericStringMap) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameGenericStringMap, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v GenericStringMap) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseGenericText validates and returns the canonical form of a Generic.Text value.
func ParseGenericText(value string) (string, error) {
	return callScalarParse(scalarNameGenericText, value)
}

// NormalizeGenericText returns the canonical form of a Generic.Text value without enforcing shape.
func NormalizeGenericText(value string) (string, error) {
	return callScalarNormalize(scalarNameGenericText, value)
}

// ValidateGenericText enforces the shape of a Generic.Text value.
func ValidateGenericText(value string) error { return callScalarValidate(scalarNameGenericText, value) }

func (v GenericText) String() string {
	return string(v)
}

func (v GenericText) ToLower() string {
	return strings.ToLower(string(v))
}

func (v GenericText) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v GenericText) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates GenericText and returns whether validation passed along with any errors.
func (v GenericText) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameGenericText, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v GenericText) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseGeoCountryCode validates and returns the canonical form of a Geo.CountryCode value.
func ParseGeoCountryCode(value string) (string, error) {
	return callScalarParse(scalarNameGeoCountryCode, value)
}

// NormalizeGeoCountryCode returns the canonical form of a Geo.CountryCode value without enforcing shape.
func NormalizeGeoCountryCode(value string) (string, error) {
	return callScalarNormalize(scalarNameGeoCountryCode, value)
}

// ValidateGeoCountryCode enforces the shape of a Geo.CountryCode value.
func ValidateGeoCountryCode(value string) error {
	return callScalarValidate(scalarNameGeoCountryCode, value)
}

func (v GeoCountryCode) String() string {
	return string(v)
}

func (v GeoCountryCode) ToLower() string {
	return strings.ToLower(string(v))
}

func (v GeoCountryCode) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v GeoCountryCode) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates GeoCountryCode and returns whether validation passed along with any errors.
func (v GeoCountryCode) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameGeoCountryCode, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v GeoCountryCode) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseGeoLocation validates and returns the canonical form of a Geo.Location value.
func ParseGeoLocation(value string) (string, error) {
	return callScalarParse(scalarNameGeoLocation, value)
}

// NormalizeGeoLocation returns the canonical form of a Geo.Location value without enforcing shape.
func NormalizeGeoLocation(value string) (string, error) {
	return callScalarNormalize(scalarNameGeoLocation, value)
}

// ValidateGeoLocation enforces the shape of a Geo.Location value.
func ValidateGeoLocation(value string) error { return callScalarValidate(scalarNameGeoLocation, value) }

func (v GeoLocation) String() string {
	return scalarStringValue(v)
}

// Validate validates GeoLocation and returns whether validation passed along with any errors.
func (v GeoLocation) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameGeoLocation, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v GeoLocation) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseGeoPostalCode validates and returns the canonical form of a Geo.PostalCode value.
func ParseGeoPostalCode(value string) (string, error) {
	return callScalarParse(scalarNameGeoPostalCode, value)
}

// NormalizeGeoPostalCode returns the canonical form of a Geo.PostalCode value without enforcing shape.
func NormalizeGeoPostalCode(value string) (string, error) {
	return callScalarNormalize(scalarNameGeoPostalCode, value)
}

// ValidateGeoPostalCode enforces the shape of a Geo.PostalCode value.
func ValidateGeoPostalCode(value string) error {
	return callScalarValidate(scalarNameGeoPostalCode, value)
}

func (v GeoPostalCode) String() string {
	return string(v)
}

func (v GeoPostalCode) ToLower() string {
	return strings.ToLower(string(v))
}

func (v GeoPostalCode) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v GeoPostalCode) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates GeoPostalCode and returns whether validation passed along with any errors.
func (v GeoPostalCode) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameGeoPostalCode, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v GeoPostalCode) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseGeoSubdivisionCode validates and returns the canonical form of a Geo.SubdivisionCode value.
func ParseGeoSubdivisionCode(value string) (string, error) {
	return callScalarParse(scalarNameGeoSubdivisionCode, value)
}

// NormalizeGeoSubdivisionCode returns the canonical form of a Geo.SubdivisionCode value without enforcing shape.
func NormalizeGeoSubdivisionCode(value string) (string, error) {
	return callScalarNormalize(scalarNameGeoSubdivisionCode, value)
}

// ValidateGeoSubdivisionCode enforces the shape of a Geo.SubdivisionCode value.
func ValidateGeoSubdivisionCode(value string) error {
	return callScalarValidate(scalarNameGeoSubdivisionCode, value)
}

func (v GeoSubdivisionCode) String() string {
	return string(v)
}

func (v GeoSubdivisionCode) ToLower() string {
	return strings.ToLower(string(v))
}

func (v GeoSubdivisionCode) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v GeoSubdivisionCode) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates GeoSubdivisionCode and returns whether validation passed along with any errors.
func (v GeoSubdivisionCode) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameGeoSubdivisionCode, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v GeoSubdivisionCode) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseGitObjectID validates and returns the canonical form of a Git.ObjectID value.
func ParseGitObjectID(value string) (string, error) {
	return callScalarParse(scalarNameGitObjectID, value)
}

// NormalizeGitObjectID returns the canonical form of a Git.ObjectID value without enforcing shape.
func NormalizeGitObjectID(value string) (string, error) {
	return callScalarNormalize(scalarNameGitObjectID, value)
}

// ValidateGitObjectID enforces the shape of a Git.ObjectID value.
func ValidateGitObjectID(value string) error { return callScalarValidate(scalarNameGitObjectID, value) }

func (v GitObjectID) String() string {
	return string(v)
}

func (v GitObjectID) ToLower() string {
	return strings.ToLower(string(v))
}

func (v GitObjectID) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v GitObjectID) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates GitObjectID and returns whether validation passed along with any errors.
func (v GitObjectID) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameGitObjectID, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v GitObjectID) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseGitPathPattern validates and returns the canonical form of a Git.PathPattern value.
func ParseGitPathPattern(value string) (string, error) {
	return callScalarParse(scalarNameGitPathPattern, value)
}

// NormalizeGitPathPattern returns the canonical form of a Git.PathPattern value without enforcing shape.
func NormalizeGitPathPattern(value string) (string, error) {
	return callScalarNormalize(scalarNameGitPathPattern, value)
}

// ValidateGitPathPattern enforces the shape of a Git.PathPattern value.
func ValidateGitPathPattern(value string) error {
	return callScalarValidate(scalarNameGitPathPattern, value)
}

func (v GitPathPattern) String() string {
	return string(v)
}

func (v GitPathPattern) ToLower() string {
	return strings.ToLower(string(v))
}

func (v GitPathPattern) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v GitPathPattern) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates GitPathPattern and returns whether validation passed along with any errors.
func (v GitPathPattern) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameGitPathPattern, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v GitPathPattern) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseIdentityName validates and returns the canonical form of a Identity.Name value.
func ParseIdentityName(value string) (string, error) {
	return callScalarParse(scalarNameIdentityName, value)
}

// NormalizeIdentityName returns the canonical form of a Identity.Name value without enforcing shape.
func NormalizeIdentityName(value string) (string, error) {
	return callScalarNormalize(scalarNameIdentityName, value)
}

// ValidateIdentityName enforces the shape of a Identity.Name value.
func ValidateIdentityName(value string) error {
	return callScalarValidate(scalarNameIdentityName, value)
}

func (v IdentityName) String() string {
	return string(v)
}

func (v IdentityName) ToLower() string {
	return strings.ToLower(string(v))
}

func (v IdentityName) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v IdentityName) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates IdentityName and returns whether validation passed along with any errors.
func (v IdentityName) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameIdentityName, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v IdentityName) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseIdentitySlug validates and returns the canonical form of a Identity.Slug value.
func ParseIdentitySlug(value string) (string, error) {
	return callScalarParse(scalarNameIdentitySlug, value)
}

// NormalizeIdentitySlug returns the canonical form of a Identity.Slug value without enforcing shape.
func NormalizeIdentitySlug(value string) (string, error) {
	return callScalarNormalize(scalarNameIdentitySlug, value)
}

// ValidateIdentitySlug enforces the shape of a Identity.Slug value.
func ValidateIdentitySlug(value string) error {
	return callScalarValidate(scalarNameIdentitySlug, value)
}

func (v IdentitySlug) String() string {
	return string(v)
}

func (v IdentitySlug) ToLower() string {
	return strings.ToLower(string(v))
}

func (v IdentitySlug) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v IdentitySlug) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates IdentitySlug and returns whether validation passed along with any errors.
func (v IdentitySlug) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameIdentitySlug, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v IdentitySlug) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseIdentityUUID validates and returns the canonical form of a Identity.UUID value.
func ParseIdentityUUID(value string) (string, error) {
	return callScalarParse(scalarNameIdentityUUID, value)
}

// NormalizeIdentityUUID returns the canonical form of a Identity.UUID value without enforcing shape.
func NormalizeIdentityUUID(value string) (string, error) {
	return callScalarNormalize(scalarNameIdentityUUID, value)
}

// ValidateIdentityUUID enforces the shape of a Identity.UUID value.
func ValidateIdentityUUID(value string) error {
	return callScalarValidate(scalarNameIdentityUUID, value)
}

// ParseIdentityUserID validates and returns the canonical form of a Identity.UserID value.
func ParseIdentityUserID(value string) (string, error) {
	return callScalarParse(scalarNameIdentityUserID, value)
}

// NormalizeIdentityUserID returns the canonical form of a Identity.UserID value without enforcing shape.
func NormalizeIdentityUserID(value string) (string, error) {
	return callScalarNormalize(scalarNameIdentityUserID, value)
}

// ValidateIdentityUserID enforces the shape of a Identity.UserID value.
func ValidateIdentityUserID(value string) error {
	return callScalarValidate(scalarNameIdentityUserID, value)
}

// ParseLocalizationLocale validates and returns the canonical form of a Localization.Locale value.
func ParseLocalizationLocale(value string) (string, error) {
	return callScalarParse(scalarNameLocalizationLocale, value)
}

// NormalizeLocalizationLocale returns the canonical form of a Localization.Locale value without enforcing shape.
func NormalizeLocalizationLocale(value string) (string, error) {
	return callScalarNormalize(scalarNameLocalizationLocale, value)
}

// ValidateLocalizationLocale enforces the shape of a Localization.Locale value.
func ValidateLocalizationLocale(value string) error {
	return callScalarValidate(scalarNameLocalizationLocale, value)
}

func (v LocalizationLocale) String() string {
	return string(v)
}

func (v LocalizationLocale) ToLower() string {
	return strings.ToLower(string(v))
}

func (v LocalizationLocale) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v LocalizationLocale) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates LocalizationLocale and returns whether validation passed along with any errors.
func (v LocalizationLocale) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameLocalizationLocale, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v LocalizationLocale) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseNetworkDnsLabel validates and returns the canonical form of a Network.DnsLabel value.
func ParseNetworkDnsLabel(value string) (string, error) {
	return callScalarParse(scalarNameNetworkDnsLabel, value)
}

// NormalizeNetworkDnsLabel returns the canonical form of a Network.DnsLabel value without enforcing shape.
func NormalizeNetworkDnsLabel(value string) (string, error) {
	return callScalarNormalize(scalarNameNetworkDnsLabel, value)
}

// ValidateNetworkDnsLabel enforces the shape of a Network.DnsLabel value.
func ValidateNetworkDnsLabel(value string) error {
	return callScalarValidate(scalarNameNetworkDnsLabel, value)
}

func (v NetworkDnsLabel) String() string {
	return string(v)
}

func (v NetworkDnsLabel) ToLower() string {
	return strings.ToLower(string(v))
}

func (v NetworkDnsLabel) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v NetworkDnsLabel) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates NetworkDnsLabel and returns whether validation passed along with any errors.
func (v NetworkDnsLabel) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameNetworkDnsLabel, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v NetworkDnsLabel) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseNetworkDomainName validates and returns the canonical form of a Network.DomainName value.
func ParseNetworkDomainName(value string) (string, error) {
	return callScalarParse(scalarNameNetworkDomainName, value)
}

// NormalizeNetworkDomainName returns the canonical form of a Network.DomainName value without enforcing shape.
func NormalizeNetworkDomainName(value string) (string, error) {
	return callScalarNormalize(scalarNameNetworkDomainName, value)
}

// ValidateNetworkDomainName enforces the shape of a Network.DomainName value.
func ValidateNetworkDomainName(value string) error {
	return callScalarValidate(scalarNameNetworkDomainName, value)
}

func (v NetworkDomainName) String() string {
	return string(v)
}

func (v NetworkDomainName) ToLower() string {
	return strings.ToLower(string(v))
}

func (v NetworkDomainName) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v NetworkDomainName) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates NetworkDomainName and returns whether validation passed along with any errors.
func (v NetworkDomainName) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameNetworkDomainName, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v NetworkDomainName) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseNetworkHost validates and returns the canonical form of a Network.Host value.
func ParseNetworkHost(value string) (string, error) {
	return callScalarParse(scalarNameNetworkHost, value)
}

// NormalizeNetworkHost returns the canonical form of a Network.Host value without enforcing shape.
func NormalizeNetworkHost(value string) (string, error) {
	return callScalarNormalize(scalarNameNetworkHost, value)
}

// ValidateNetworkHost enforces the shape of a Network.Host value.
func ValidateNetworkHost(value string) error { return callScalarValidate(scalarNameNetworkHost, value) }

func (v NetworkHost) String() string {
	return string(v)
}

func (v NetworkHost) ToLower() string {
	return strings.ToLower(string(v))
}

func (v NetworkHost) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v NetworkHost) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates NetworkHost and returns whether validation passed along with any errors.
func (v NetworkHost) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameNetworkHost, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v NetworkHost) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseNetworkIpAddress validates and returns the canonical form of a Network.IpAddress value.
func ParseNetworkIpAddress(value string) (string, error) {
	return callScalarParse(scalarNameNetworkIpAddress, value)
}

// NormalizeNetworkIpAddress returns the canonical form of a Network.IpAddress value without enforcing shape.
func NormalizeNetworkIpAddress(value string) (string, error) {
	return callScalarNormalize(scalarNameNetworkIpAddress, value)
}

// ValidateNetworkIpAddress enforces the shape of a Network.IpAddress value.
func ValidateNetworkIpAddress(value string) error {
	return callScalarValidate(scalarNameNetworkIpAddress, value)
}

func (v NetworkIpAddress) String() string {
	return string(v)
}

func (v NetworkIpAddress) ToLower() string {
	return strings.ToLower(string(v))
}

func (v NetworkIpAddress) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v NetworkIpAddress) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates NetworkIpAddress and returns whether validation passed along with any errors.
func (v NetworkIpAddress) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameNetworkIpAddress, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v NetworkIpAddress) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseNetworkOrigin validates and returns the canonical form of a Network.Origin value.
func ParseNetworkOrigin(value string) (string, error) {
	return callScalarParse(scalarNameNetworkOrigin, value)
}

// NormalizeNetworkOrigin returns the canonical form of a Network.Origin value without enforcing shape.
func NormalizeNetworkOrigin(value string) (string, error) {
	return callScalarNormalize(scalarNameNetworkOrigin, value)
}

// ValidateNetworkOrigin enforces the shape of a Network.Origin value.
func ValidateNetworkOrigin(value string) error {
	return callScalarValidate(scalarNameNetworkOrigin, value)
}

func (v NetworkOrigin) String() string {
	return string(v)
}

func (v NetworkOrigin) ToLower() string {
	return strings.ToLower(string(v))
}

func (v NetworkOrigin) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v NetworkOrigin) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates NetworkOrigin and returns whether validation passed along with any errors.
func (v NetworkOrigin) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameNetworkOrigin, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v NetworkOrigin) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseNetworkPort validates and returns the canonical form of a Network.Port value.
func ParseNetworkPort(value string) (string, error) {
	return callScalarParse(scalarNameNetworkPort, value)
}

// NormalizeNetworkPort returns the canonical form of a Network.Port value without enforcing shape.
func NormalizeNetworkPort(value string) (string, error) {
	return callScalarNormalize(scalarNameNetworkPort, value)
}

// ValidateNetworkPort enforces the shape of a Network.Port value.
func ValidateNetworkPort(value string) error { return callScalarValidate(scalarNameNetworkPort, value) }

func (v NetworkPort) String() string {
	return scalarStringValue(v)
}

// Validate validates NetworkPort and returns whether validation passed along with any errors.
func (v NetworkPort) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameNetworkPort, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v NetworkPort) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseNetworkUri validates and returns the canonical form of a Network.Uri value.
func ParseNetworkUri(value string) (string, error) {
	return callScalarParse(scalarNameNetworkUri, value)
}

// NormalizeNetworkUri returns the canonical form of a Network.Uri value without enforcing shape.
func NormalizeNetworkUri(value string) (string, error) {
	return callScalarNormalize(scalarNameNetworkUri, value)
}

// ValidateNetworkUri enforces the shape of a Network.Uri value.
func ValidateNetworkUri(value string) error { return callScalarValidate(scalarNameNetworkUri, value) }

func (v NetworkUri) String() string {
	return string(v)
}

func (v NetworkUri) ToLower() string {
	return strings.ToLower(string(v))
}

func (v NetworkUri) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v NetworkUri) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates NetworkUri and returns whether validation passed along with any errors.
func (v NetworkUri) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameNetworkUri, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v NetworkUri) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseNetworkUrl validates and returns the canonical form of a Network.Url value.
func ParseNetworkUrl(value string) (string, error) {
	return callScalarParse(scalarNameNetworkUrl, value)
}

// NormalizeNetworkUrl returns the canonical form of a Network.Url value without enforcing shape.
func NormalizeNetworkUrl(value string) (string, error) {
	return callScalarNormalize(scalarNameNetworkUrl, value)
}

// ValidateNetworkUrl enforces the shape of a Network.Url value.
func ValidateNetworkUrl(value string) error { return callScalarValidate(scalarNameNetworkUrl, value) }

func (v NetworkUrl) String() string {
	return string(v)
}

func (v NetworkUrl) ToLower() string {
	return strings.ToLower(string(v))
}

func (v NetworkUrl) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v NetworkUrl) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates NetworkUrl and returns whether validation passed along with any errors.
func (v NetworkUrl) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameNetworkUrl, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v NetworkUrl) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseOrderingRank validates and returns the canonical form of a Ordering.Rank value.
func ParseOrderingRank(value string) (string, error) {
	return callScalarParse(scalarNameOrderingRank, value)
}

// NormalizeOrderingRank returns the canonical form of a Ordering.Rank value without enforcing shape.
func NormalizeOrderingRank(value string) (string, error) {
	return callScalarNormalize(scalarNameOrderingRank, value)
}

// ValidateOrderingRank enforces the shape of a Ordering.Rank value.
func ValidateOrderingRank(value string) error {
	return callScalarValidate(scalarNameOrderingRank, value)
}

func (v OrderingRank) String() string {
	return scalarStringValue(v)
}

// Validate validates OrderingRank and returns whether validation passed along with any errors.
func (v OrderingRank) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameOrderingRank, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v OrderingRank) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParsePaginationLimit validates and returns the canonical form of a Pagination.Limit value.
func ParsePaginationLimit(value string) (string, error) {
	return callScalarParse(scalarNamePaginationLimit, value)
}

// NormalizePaginationLimit returns the canonical form of a Pagination.Limit value without enforcing shape.
func NormalizePaginationLimit(value string) (string, error) {
	return callScalarNormalize(scalarNamePaginationLimit, value)
}

// ValidatePaginationLimit enforces the shape of a Pagination.Limit value.
func ValidatePaginationLimit(value string) error {
	return callScalarValidate(scalarNamePaginationLimit, value)
}

func (v PaginationLimit) String() string {
	return scalarStringValue(v)
}

// Validate validates PaginationLimit and returns whether validation passed along with any errors.
func (v PaginationLimit) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNamePaginationLimit, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v PaginationLimit) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParsePaginationOffset validates and returns the canonical form of a Pagination.Offset value.
func ParsePaginationOffset(value string) (string, error) {
	return callScalarParse(scalarNamePaginationOffset, value)
}

// NormalizePaginationOffset returns the canonical form of a Pagination.Offset value without enforcing shape.
func NormalizePaginationOffset(value string) (string, error) {
	return callScalarNormalize(scalarNamePaginationOffset, value)
}

// ValidatePaginationOffset enforces the shape of a Pagination.Offset value.
func ValidatePaginationOffset(value string) error {
	return callScalarValidate(scalarNamePaginationOffset, value)
}

func (v PaginationOffset) String() string {
	return scalarStringValue(v)
}

// Validate validates PaginationOffset and returns whether validation passed along with any errors.
func (v PaginationOffset) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNamePaginationOffset, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v PaginationOffset) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParsePaymentCardCvv validates and returns the canonical form of a Payment.CardCvv value.
func ParsePaymentCardCvv(value string) (string, error) {
	return callScalarParse(scalarNamePaymentCardCvv, value)
}

// NormalizePaymentCardCvv returns the canonical form of a Payment.CardCvv value without enforcing shape.
func NormalizePaymentCardCvv(value string) (string, error) {
	return callScalarNormalize(scalarNamePaymentCardCvv, value)
}

// ValidatePaymentCardCvv enforces the shape of a Payment.CardCvv value.
func ValidatePaymentCardCvv(value string) error {
	return callScalarValidate(scalarNamePaymentCardCvv, value)
}

func (v PaymentCardCvv) String() string {
	return string(v)
}

func (v PaymentCardCvv) ToLower() string {
	return strings.ToLower(string(v))
}

func (v PaymentCardCvv) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v PaymentCardCvv) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates PaymentCardCvv and returns whether validation passed along with any errors.
func (v PaymentCardCvv) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNamePaymentCardCvv, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v PaymentCardCvv) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParsePaymentCardLast4 validates and returns the canonical form of a Payment.CardLast4 value.
func ParsePaymentCardLast4(value string) (string, error) {
	return callScalarParse(scalarNamePaymentCardLast4, value)
}

// NormalizePaymentCardLast4 returns the canonical form of a Payment.CardLast4 value without enforcing shape.
func NormalizePaymentCardLast4(value string) (string, error) {
	return callScalarNormalize(scalarNamePaymentCardLast4, value)
}

// ValidatePaymentCardLast4 enforces the shape of a Payment.CardLast4 value.
func ValidatePaymentCardLast4(value string) error {
	return callScalarValidate(scalarNamePaymentCardLast4, value)
}

func (v PaymentCardLast4) String() string {
	return string(v)
}

func (v PaymentCardLast4) ToLower() string {
	return strings.ToLower(string(v))
}

func (v PaymentCardLast4) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v PaymentCardLast4) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates PaymentCardLast4 and returns whether validation passed along with any errors.
func (v PaymentCardLast4) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNamePaymentCardLast4, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v PaymentCardLast4) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParsePaymentCardNetwork validates and returns the canonical form of a Payment.CardNetwork value.
func ParsePaymentCardNetwork(value string) (string, error) {
	return callScalarParse(scalarNamePaymentCardNetwork, value)
}

// NormalizePaymentCardNetwork returns the canonical form of a Payment.CardNetwork value without enforcing shape.
func NormalizePaymentCardNetwork(value string) (string, error) {
	return callScalarNormalize(scalarNamePaymentCardNetwork, value)
}

// ValidatePaymentCardNetwork enforces the shape of a Payment.CardNetwork value.
func ValidatePaymentCardNetwork(value string) error {
	return callScalarValidate(scalarNamePaymentCardNetwork, value)
}

func (v PaymentCardNetwork) String() string {
	return string(v)
}

func (v PaymentCardNetwork) ToLower() string {
	return strings.ToLower(string(v))
}

func (v PaymentCardNetwork) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v PaymentCardNetwork) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates PaymentCardNetwork and returns whether validation passed along with any errors.
func (v PaymentCardNetwork) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNamePaymentCardNetwork, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v PaymentCardNetwork) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParsePaymentCardNumber validates and returns the canonical form of a Payment.CardNumber value.
func ParsePaymentCardNumber(value string) (string, error) {
	return callScalarParse(scalarNamePaymentCardNumber, value)
}

// NormalizePaymentCardNumber returns the canonical form of a Payment.CardNumber value without enforcing shape.
func NormalizePaymentCardNumber(value string) (string, error) {
	return callScalarNormalize(scalarNamePaymentCardNumber, value)
}

// ValidatePaymentCardNumber enforces the shape of a Payment.CardNumber value.
func ValidatePaymentCardNumber(value string) error {
	return callScalarValidate(scalarNamePaymentCardNumber, value)
}

func (v PaymentCardNumber) String() string {
	return string(v)
}

func (v PaymentCardNumber) ToLower() string {
	return strings.ToLower(string(v))
}

func (v PaymentCardNumber) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v PaymentCardNumber) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates PaymentCardNumber and returns whether validation passed along with any errors.
func (v PaymentCardNumber) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNamePaymentCardNumber, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v PaymentCardNumber) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalCronExpression validates and returns the canonical form of a Temporal.CronExpression value.
func ParseTemporalCronExpression(value string) (string, error) {
	return callScalarParse(scalarNameTemporalCronExpression, value)
}

// NormalizeTemporalCronExpression returns the canonical form of a Temporal.CronExpression value without enforcing shape.
func NormalizeTemporalCronExpression(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalCronExpression, value)
}

// ValidateTemporalCronExpression enforces the shape of a Temporal.CronExpression value.
func ValidateTemporalCronExpression(value string) error {
	return callScalarValidate(scalarNameTemporalCronExpression, value)
}

func (v TemporalCronExpression) String() string {
	return string(v)
}

func (v TemporalCronExpression) ToLower() string {
	return strings.ToLower(string(v))
}

func (v TemporalCronExpression) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v TemporalCronExpression) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates TemporalCronExpression and returns whether validation passed along with any errors.
func (v TemporalCronExpression) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalCronExpression, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalCronExpression) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalDate validates and returns the canonical form of a Temporal.Date value.
func ParseTemporalDate(value string) (string, error) {
	return callScalarParse(scalarNameTemporalDate, value)
}

// NormalizeTemporalDate returns the canonical form of a Temporal.Date value without enforcing shape.
func NormalizeTemporalDate(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalDate, value)
}

// ValidateTemporalDate enforces the shape of a Temporal.Date value.
func ValidateTemporalDate(value string) error {
	return callScalarValidate(scalarNameTemporalDate, value)
}

func (v TemporalDate) String() string {
	return string(v)
}

func (v TemporalDate) ToLower() string {
	return strings.ToLower(string(v))
}

func (v TemporalDate) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v TemporalDate) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates TemporalDate and returns whether validation passed along with any errors.
func (v TemporalDate) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalDate, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalDate) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalDateTime validates and returns the canonical form of a Temporal.DateTime value.
func ParseTemporalDateTime(value string) (string, error) {
	return callScalarParse(scalarNameTemporalDateTime, value)
}

// NormalizeTemporalDateTime returns the canonical form of a Temporal.DateTime value without enforcing shape.
func NormalizeTemporalDateTime(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalDateTime, value)
}

// ValidateTemporalDateTime enforces the shape of a Temporal.DateTime value.
func ValidateTemporalDateTime(value string) error {
	return callScalarValidate(scalarNameTemporalDateTime, value)
}

func (v TemporalDateTime) String() string {
	return scalarStringValue(v)
}

// Validate validates TemporalDateTime and returns whether validation passed along with any errors.
func (v TemporalDateTime) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalDateTime, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalDateTime) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalDayOfMonth validates and returns the canonical form of a Temporal.DayOfMonth value.
func ParseTemporalDayOfMonth(value string) (string, error) {
	return callScalarParse(scalarNameTemporalDayOfMonth, value)
}

// NormalizeTemporalDayOfMonth returns the canonical form of a Temporal.DayOfMonth value without enforcing shape.
func NormalizeTemporalDayOfMonth(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalDayOfMonth, value)
}

// ValidateTemporalDayOfMonth enforces the shape of a Temporal.DayOfMonth value.
func ValidateTemporalDayOfMonth(value string) error {
	return callScalarValidate(scalarNameTemporalDayOfMonth, value)
}

func (v TemporalDayOfMonth) String() string {
	return scalarStringValue(v)
}

// Validate validates TemporalDayOfMonth and returns whether validation passed along with any errors.
func (v TemporalDayOfMonth) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalDayOfMonth, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalDayOfMonth) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalDays validates and returns the canonical form of a Temporal.Days value.
func ParseTemporalDays(value string) (string, error) {
	return callScalarParse(scalarNameTemporalDays, value)
}

// NormalizeTemporalDays returns the canonical form of a Temporal.Days value without enforcing shape.
func NormalizeTemporalDays(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalDays, value)
}

// ValidateTemporalDays enforces the shape of a Temporal.Days value.
func ValidateTemporalDays(value string) error {
	return callScalarValidate(scalarNameTemporalDays, value)
}

func (v TemporalDays) String() string {
	return scalarStringValue(v)
}

// Validate validates TemporalDays and returns whether validation passed along with any errors.
func (v TemporalDays) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalDays, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalDays) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalDuration validates and returns the canonical form of a Temporal.Duration value.
func ParseTemporalDuration(value string) (string, error) {
	return callScalarParse(scalarNameTemporalDuration, value)
}

// NormalizeTemporalDuration returns the canonical form of a Temporal.Duration value without enforcing shape.
func NormalizeTemporalDuration(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalDuration, value)
}

// ValidateTemporalDuration enforces the shape of a Temporal.Duration value.
func ValidateTemporalDuration(value string) error {
	return callScalarValidate(scalarNameTemporalDuration, value)
}

func (v TemporalDuration) String() string {
	return scalarStringValue(v)
}

// Validate validates TemporalDuration and returns whether validation passed along with any errors.
func (v TemporalDuration) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalDuration, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalDuration) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalFractionalSeconds validates and returns the canonical form of a Temporal.FractionalSeconds value.
func ParseTemporalFractionalSeconds(value string) (string, error) {
	return callScalarParse(scalarNameTemporalFractionalSeconds, value)
}

// NormalizeTemporalFractionalSeconds returns the canonical form of a Temporal.FractionalSeconds value without enforcing shape.
func NormalizeTemporalFractionalSeconds(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalFractionalSeconds, value)
}

// ValidateTemporalFractionalSeconds enforces the shape of a Temporal.FractionalSeconds value.
func ValidateTemporalFractionalSeconds(value string) error {
	return callScalarValidate(scalarNameTemporalFractionalSeconds, value)
}

func (v TemporalFractionalSeconds) String() string {
	return scalarStringValue(v)
}

// Validate validates TemporalFractionalSeconds and returns whether validation passed along with any errors.
func (v TemporalFractionalSeconds) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalFractionalSeconds, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalFractionalSeconds) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalHours validates and returns the canonical form of a Temporal.Hours value.
func ParseTemporalHours(value string) (string, error) {
	return callScalarParse(scalarNameTemporalHours, value)
}

// NormalizeTemporalHours returns the canonical form of a Temporal.Hours value without enforcing shape.
func NormalizeTemporalHours(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalHours, value)
}

// ValidateTemporalHours enforces the shape of a Temporal.Hours value.
func ValidateTemporalHours(value string) error {
	return callScalarValidate(scalarNameTemporalHours, value)
}

func (v TemporalHours) String() string {
	return scalarStringValue(v)
}

// Validate validates TemporalHours and returns whether validation passed along with any errors.
func (v TemporalHours) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalHours, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalHours) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalLocalDateTime validates and returns the canonical form of a Temporal.LocalDateTime value.
func ParseTemporalLocalDateTime(value string) (string, error) {
	return callScalarParse(scalarNameTemporalLocalDateTime, value)
}

// NormalizeTemporalLocalDateTime returns the canonical form of a Temporal.LocalDateTime value without enforcing shape.
func NormalizeTemporalLocalDateTime(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalLocalDateTime, value)
}

// ValidateTemporalLocalDateTime enforces the shape of a Temporal.LocalDateTime value.
func ValidateTemporalLocalDateTime(value string) error {
	return callScalarValidate(scalarNameTemporalLocalDateTime, value)
}

func (v TemporalLocalDateTime) String() string {
	return string(v)
}

func (v TemporalLocalDateTime) ToLower() string {
	return strings.ToLower(string(v))
}

func (v TemporalLocalDateTime) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v TemporalLocalDateTime) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates TemporalLocalDateTime and returns whether validation passed along with any errors.
func (v TemporalLocalDateTime) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalLocalDateTime, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalLocalDateTime) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalMilliseconds validates and returns the canonical form of a Temporal.Milliseconds value.
func ParseTemporalMilliseconds(value string) (string, error) {
	return callScalarParse(scalarNameTemporalMilliseconds, value)
}

// NormalizeTemporalMilliseconds returns the canonical form of a Temporal.Milliseconds value without enforcing shape.
func NormalizeTemporalMilliseconds(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalMilliseconds, value)
}

// ValidateTemporalMilliseconds enforces the shape of a Temporal.Milliseconds value.
func ValidateTemporalMilliseconds(value string) error {
	return callScalarValidate(scalarNameTemporalMilliseconds, value)
}

func (v TemporalMilliseconds) String() string {
	return scalarStringValue(v)
}

// Validate validates TemporalMilliseconds and returns whether validation passed along with any errors.
func (v TemporalMilliseconds) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalMilliseconds, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalMilliseconds) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalMinutes validates and returns the canonical form of a Temporal.Minutes value.
func ParseTemporalMinutes(value string) (string, error) {
	return callScalarParse(scalarNameTemporalMinutes, value)
}

// NormalizeTemporalMinutes returns the canonical form of a Temporal.Minutes value without enforcing shape.
func NormalizeTemporalMinutes(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalMinutes, value)
}

// ValidateTemporalMinutes enforces the shape of a Temporal.Minutes value.
func ValidateTemporalMinutes(value string) error {
	return callScalarValidate(scalarNameTemporalMinutes, value)
}

func (v TemporalMinutes) String() string {
	return scalarStringValue(v)
}

// Validate validates TemporalMinutes and returns whether validation passed along with any errors.
func (v TemporalMinutes) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalMinutes, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalMinutes) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalMonth validates and returns the canonical form of a Temporal.Month value.
func ParseTemporalMonth(value string) (string, error) {
	return callScalarParse(scalarNameTemporalMonth, value)
}

// NormalizeTemporalMonth returns the canonical form of a Temporal.Month value without enforcing shape.
func NormalizeTemporalMonth(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalMonth, value)
}

// ValidateTemporalMonth enforces the shape of a Temporal.Month value.
func ValidateTemporalMonth(value string) error {
	return callScalarValidate(scalarNameTemporalMonth, value)
}

func (v TemporalMonth) String() string {
	return string(v)
}

func (v TemporalMonth) ToLower() string {
	return strings.ToLower(string(v))
}

func (v TemporalMonth) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v TemporalMonth) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates TemporalMonth and returns whether validation passed along with any errors.
func (v TemporalMonth) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalMonth, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalMonth) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalMonthDay validates and returns the canonical form of a Temporal.MonthDay value.
func ParseTemporalMonthDay(value string) (string, error) {
	return callScalarParse(scalarNameTemporalMonthDay, value)
}

// NormalizeTemporalMonthDay returns the canonical form of a Temporal.MonthDay value without enforcing shape.
func NormalizeTemporalMonthDay(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalMonthDay, value)
}

// ValidateTemporalMonthDay enforces the shape of a Temporal.MonthDay value.
func ValidateTemporalMonthDay(value string) error {
	return callScalarValidate(scalarNameTemporalMonthDay, value)
}

func (v TemporalMonthDay) String() string {
	return string(v)
}

func (v TemporalMonthDay) ToLower() string {
	return strings.ToLower(string(v))
}

func (v TemporalMonthDay) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v TemporalMonthDay) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates TemporalMonthDay and returns whether validation passed along with any errors.
func (v TemporalMonthDay) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalMonthDay, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalMonthDay) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalMonths validates and returns the canonical form of a Temporal.Months value.
func ParseTemporalMonths(value string) (string, error) {
	return callScalarParse(scalarNameTemporalMonths, value)
}

// NormalizeTemporalMonths returns the canonical form of a Temporal.Months value without enforcing shape.
func NormalizeTemporalMonths(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalMonths, value)
}

// ValidateTemporalMonths enforces the shape of a Temporal.Months value.
func ValidateTemporalMonths(value string) error {
	return callScalarValidate(scalarNameTemporalMonths, value)
}

func (v TemporalMonths) String() string {
	return scalarStringValue(v)
}

// Validate validates TemporalMonths and returns whether validation passed along with any errors.
func (v TemporalMonths) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalMonths, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalMonths) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalPeriod validates and returns the canonical form of a Temporal.Period value.
func ParseTemporalPeriod(value string) (string, error) {
	return callScalarParse(scalarNameTemporalPeriod, value)
}

// NormalizeTemporalPeriod returns the canonical form of a Temporal.Period value without enforcing shape.
func NormalizeTemporalPeriod(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalPeriod, value)
}

// ValidateTemporalPeriod enforces the shape of a Temporal.Period value.
func ValidateTemporalPeriod(value string) error {
	return callScalarValidate(scalarNameTemporalPeriod, value)
}

func (v TemporalPeriod) String() string {
	return string(v)
}

func (v TemporalPeriod) ToLower() string {
	return strings.ToLower(string(v))
}

func (v TemporalPeriod) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v TemporalPeriod) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates TemporalPeriod and returns whether validation passed along with any errors.
func (v TemporalPeriod) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalPeriod, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalPeriod) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalQuarter validates and returns the canonical form of a Temporal.Quarter value.
func ParseTemporalQuarter(value string) (string, error) {
	return callScalarParse(scalarNameTemporalQuarter, value)
}

// NormalizeTemporalQuarter returns the canonical form of a Temporal.Quarter value without enforcing shape.
func NormalizeTemporalQuarter(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalQuarter, value)
}

// ValidateTemporalQuarter enforces the shape of a Temporal.Quarter value.
func ValidateTemporalQuarter(value string) error {
	return callScalarValidate(scalarNameTemporalQuarter, value)
}

func (v TemporalQuarter) String() string {
	return string(v)
}

func (v TemporalQuarter) ToLower() string {
	return strings.ToLower(string(v))
}

func (v TemporalQuarter) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v TemporalQuarter) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates TemporalQuarter and returns whether validation passed along with any errors.
func (v TemporalQuarter) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalQuarter, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalQuarter) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalQuarterYear validates and returns the canonical form of a Temporal.QuarterYear value.
func ParseTemporalQuarterYear(value string) (string, error) {
	return callScalarParse(scalarNameTemporalQuarterYear, value)
}

// NormalizeTemporalQuarterYear returns the canonical form of a Temporal.QuarterYear value without enforcing shape.
func NormalizeTemporalQuarterYear(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalQuarterYear, value)
}

// ValidateTemporalQuarterYear enforces the shape of a Temporal.QuarterYear value.
func ValidateTemporalQuarterYear(value string) error {
	return callScalarValidate(scalarNameTemporalQuarterYear, value)
}

func (v TemporalQuarterYear) String() string {
	return string(v)
}

func (v TemporalQuarterYear) ToLower() string {
	return strings.ToLower(string(v))
}

func (v TemporalQuarterYear) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v TemporalQuarterYear) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates TemporalQuarterYear and returns whether validation passed along with any errors.
func (v TemporalQuarterYear) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalQuarterYear, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalQuarterYear) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalRecurrenceRule validates and returns the canonical form of a Temporal.RecurrenceRule value.
func ParseTemporalRecurrenceRule(value string) (string, error) {
	return callScalarParse(scalarNameTemporalRecurrenceRule, value)
}

// NormalizeTemporalRecurrenceRule returns the canonical form of a Temporal.RecurrenceRule value without enforcing shape.
func NormalizeTemporalRecurrenceRule(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalRecurrenceRule, value)
}

// ValidateTemporalRecurrenceRule enforces the shape of a Temporal.RecurrenceRule value.
func ValidateTemporalRecurrenceRule(value string) error {
	return callScalarValidate(scalarNameTemporalRecurrenceRule, value)
}

func (v TemporalRecurrenceRule) String() string {
	return string(v)
}

func (v TemporalRecurrenceRule) ToLower() string {
	return strings.ToLower(string(v))
}

func (v TemporalRecurrenceRule) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v TemporalRecurrenceRule) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates TemporalRecurrenceRule and returns whether validation passed along with any errors.
func (v TemporalRecurrenceRule) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalRecurrenceRule, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalRecurrenceRule) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalSeconds validates and returns the canonical form of a Temporal.Seconds value.
func ParseTemporalSeconds(value string) (string, error) {
	return callScalarParse(scalarNameTemporalSeconds, value)
}

// NormalizeTemporalSeconds returns the canonical form of a Temporal.Seconds value without enforcing shape.
func NormalizeTemporalSeconds(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalSeconds, value)
}

// ValidateTemporalSeconds enforces the shape of a Temporal.Seconds value.
func ValidateTemporalSeconds(value string) error {
	return callScalarValidate(scalarNameTemporalSeconds, value)
}

func (v TemporalSeconds) String() string {
	return scalarStringValue(v)
}

// Validate validates TemporalSeconds and returns whether validation passed along with any errors.
func (v TemporalSeconds) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalSeconds, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalSeconds) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalSignedPeriod validates and returns the canonical form of a Temporal.SignedPeriod value.
func ParseTemporalSignedPeriod(value string) (string, error) {
	return callScalarParse(scalarNameTemporalSignedPeriod, value)
}

// NormalizeTemporalSignedPeriod returns the canonical form of a Temporal.SignedPeriod value without enforcing shape.
func NormalizeTemporalSignedPeriod(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalSignedPeriod, value)
}

// ValidateTemporalSignedPeriod enforces the shape of a Temporal.SignedPeriod value.
func ValidateTemporalSignedPeriod(value string) error {
	return callScalarValidate(scalarNameTemporalSignedPeriod, value)
}

func (v TemporalSignedPeriod) String() string {
	return string(v)
}

func (v TemporalSignedPeriod) ToLower() string {
	return strings.ToLower(string(v))
}

func (v TemporalSignedPeriod) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v TemporalSignedPeriod) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates TemporalSignedPeriod and returns whether validation passed along with any errors.
func (v TemporalSignedPeriod) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalSignedPeriod, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalSignedPeriod) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalTime validates and returns the canonical form of a Temporal.Time value.
func ParseTemporalTime(value string) (string, error) {
	return callScalarParse(scalarNameTemporalTime, value)
}

// NormalizeTemporalTime returns the canonical form of a Temporal.Time value without enforcing shape.
func NormalizeTemporalTime(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalTime, value)
}

// ValidateTemporalTime enforces the shape of a Temporal.Time value.
func ValidateTemporalTime(value string) error {
	return callScalarValidate(scalarNameTemporalTime, value)
}

func (v TemporalTime) String() string {
	return string(v)
}

func (v TemporalTime) ToLower() string {
	return strings.ToLower(string(v))
}

func (v TemporalTime) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v TemporalTime) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates TemporalTime and returns whether validation passed along with any errors.
func (v TemporalTime) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalTime, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalTime) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalTimeZone validates and returns the canonical form of a Temporal.TimeZone value.
func ParseTemporalTimeZone(value string) (string, error) {
	return callScalarParse(scalarNameTemporalTimeZone, value)
}

// NormalizeTemporalTimeZone returns the canonical form of a Temporal.TimeZone value without enforcing shape.
func NormalizeTemporalTimeZone(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalTimeZone, value)
}

// ValidateTemporalTimeZone enforces the shape of a Temporal.TimeZone value.
func ValidateTemporalTimeZone(value string) error {
	return callScalarValidate(scalarNameTemporalTimeZone, value)
}

func (v TemporalTimeZone) String() string {
	return string(v)
}

func (v TemporalTimeZone) ToLower() string {
	return strings.ToLower(string(v))
}

func (v TemporalTimeZone) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v TemporalTimeZone) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates TemporalTimeZone and returns whether validation passed along with any errors.
func (v TemporalTimeZone) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalTimeZone, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalTimeZone) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalYear validates and returns the canonical form of a Temporal.Year value.
func ParseTemporalYear(value string) (string, error) {
	return callScalarParse(scalarNameTemporalYear, value)
}

// NormalizeTemporalYear returns the canonical form of a Temporal.Year value without enforcing shape.
func NormalizeTemporalYear(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalYear, value)
}

// ValidateTemporalYear enforces the shape of a Temporal.Year value.
func ValidateTemporalYear(value string) error {
	return callScalarValidate(scalarNameTemporalYear, value)
}

func (v TemporalYear) String() string {
	return string(v)
}

func (v TemporalYear) ToLower() string {
	return strings.ToLower(string(v))
}

func (v TemporalYear) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v TemporalYear) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates TemporalYear and returns whether validation passed along with any errors.
func (v TemporalYear) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalYear, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalYear) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalYearMonth validates and returns the canonical form of a Temporal.YearMonth value.
func ParseTemporalYearMonth(value string) (string, error) {
	return callScalarParse(scalarNameTemporalYearMonth, value)
}

// NormalizeTemporalYearMonth returns the canonical form of a Temporal.YearMonth value without enforcing shape.
func NormalizeTemporalYearMonth(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalYearMonth, value)
}

// ValidateTemporalYearMonth enforces the shape of a Temporal.YearMonth value.
func ValidateTemporalYearMonth(value string) error {
	return callScalarValidate(scalarNameTemporalYearMonth, value)
}

func (v TemporalYearMonth) String() string {
	return string(v)
}

func (v TemporalYearMonth) ToLower() string {
	return strings.ToLower(string(v))
}

func (v TemporalYearMonth) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v TemporalYearMonth) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates TemporalYearMonth and returns whether validation passed along with any errors.
func (v TemporalYearMonth) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalYearMonth, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalYearMonth) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTemporalYears validates and returns the canonical form of a Temporal.Years value.
func ParseTemporalYears(value string) (string, error) {
	return callScalarParse(scalarNameTemporalYears, value)
}

// NormalizeTemporalYears returns the canonical form of a Temporal.Years value without enforcing shape.
func NormalizeTemporalYears(value string) (string, error) {
	return callScalarNormalize(scalarNameTemporalYears, value)
}

// ValidateTemporalYears enforces the shape of a Temporal.Years value.
func ValidateTemporalYears(value string) error {
	return callScalarValidate(scalarNameTemporalYears, value)
}

func (v TemporalYears) String() string {
	return scalarStringValue(v)
}

// Validate validates TemporalYears and returns whether validation passed along with any errors.
func (v TemporalYears) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTemporalYears, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TemporalYears) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTextMarkdown validates and returns the canonical form of a Text.Markdown value.
func ParseTextMarkdown(value string) (string, error) {
	return callScalarParse(scalarNameTextMarkdown, value)
}

// NormalizeTextMarkdown returns the canonical form of a Text.Markdown value without enforcing shape.
func NormalizeTextMarkdown(value string) (string, error) {
	return callScalarNormalize(scalarNameTextMarkdown, value)
}

// ValidateTextMarkdown enforces the shape of a Text.Markdown value.
func ValidateTextMarkdown(value string) error {
	return callScalarValidate(scalarNameTextMarkdown, value)
}

func (v TextMarkdown) String() string {
	return string(v)
}

func (v TextMarkdown) ToLower() string {
	return strings.ToLower(string(v))
}

func (v TextMarkdown) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v TextMarkdown) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates TextMarkdown and returns whether validation passed along with any errors.
func (v TextMarkdown) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTextMarkdown, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TextMarkdown) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTextRegex validates and returns the canonical form of a Text.Regex value.
func ParseTextRegex(value string) (string, error) { return callScalarParse(scalarNameTextRegex, value) }

// NormalizeTextRegex returns the canonical form of a Text.Regex value without enforcing shape.
func NormalizeTextRegex(value string) (string, error) {
	return callScalarNormalize(scalarNameTextRegex, value)
}

// ValidateTextRegex enforces the shape of a Text.Regex value.
func ValidateTextRegex(value string) error { return callScalarValidate(scalarNameTextRegex, value) }

func (v TextRegex) String() string {
	return string(v)
}

func (v TextRegex) ToLower() string {
	return strings.ToLower(string(v))
}

func (v TextRegex) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v TextRegex) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates TextRegex and returns whether validation passed along with any errors.
func (v TextRegex) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTextRegex, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TextRegex) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTextSql validates and returns the canonical form of a Text.Sql value.
func ParseTextSql(value string) (string, error) { return callScalarParse(scalarNameTextSql, value) }

// NormalizeTextSql returns the canonical form of a Text.Sql value without enforcing shape.
func NormalizeTextSql(value string) (string, error) {
	return callScalarNormalize(scalarNameTextSql, value)
}

// ValidateTextSql enforces the shape of a Text.Sql value.
func ValidateTextSql(value string) error { return callScalarValidate(scalarNameTextSql, value) }

func (v TextSql) String() string {
	return string(v)
}

func (v TextSql) ToLower() string {
	return strings.ToLower(string(v))
}

func (v TextSql) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v TextSql) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates TextSql and returns whether validation passed along with any errors.
func (v TextSql) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTextSql, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TextSql) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTextUtf16Offset validates and returns the canonical form of a Text.Utf16Offset value.
func ParseTextUtf16Offset(value string) (string, error) {
	return callScalarParse(scalarNameTextUtf16Offset, value)
}

// NormalizeTextUtf16Offset returns the canonical form of a Text.Utf16Offset value without enforcing shape.
func NormalizeTextUtf16Offset(value string) (string, error) {
	return callScalarNormalize(scalarNameTextUtf16Offset, value)
}

// ValidateTextUtf16Offset enforces the shape of a Text.Utf16Offset value.
func ValidateTextUtf16Offset(value string) error {
	return callScalarValidate(scalarNameTextUtf16Offset, value)
}

func (v TextUtf16Offset) String() string {
	return scalarStringValue(v)
}

// Validate validates TextUtf16Offset and returns whether validation passed along with any errors.
func (v TextUtf16Offset) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTextUtf16Offset, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TextUtf16Offset) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseTextUtf8ByteOffset validates and returns the canonical form of a Text.Utf8ByteOffset value.
func ParseTextUtf8ByteOffset(value string) (string, error) {
	return callScalarParse(scalarNameTextUtf8ByteOffset, value)
}

// NormalizeTextUtf8ByteOffset returns the canonical form of a Text.Utf8ByteOffset value without enforcing shape.
func NormalizeTextUtf8ByteOffset(value string) (string, error) {
	return callScalarNormalize(scalarNameTextUtf8ByteOffset, value)
}

// ValidateTextUtf8ByteOffset enforces the shape of a Text.Utf8ByteOffset value.
func ValidateTextUtf8ByteOffset(value string) error {
	return callScalarValidate(scalarNameTextUtf8ByteOffset, value)
}

func (v TextUtf8ByteOffset) String() string {
	return scalarStringValue(v)
}

// Validate validates TextUtf8ByteOffset and returns whether validation passed along with any errors.
func (v TextUtf8ByteOffset) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameTextUtf8ByteOffset, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v TextUtf8ByteOffset) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseVersionMSIX validates and returns the canonical form of a Version.MSIX value.
func ParseVersionMSIX(value string) (string, error) {
	return callScalarParse(scalarNameVersionMSIX, value)
}

// NormalizeVersionMSIX returns the canonical form of a Version.MSIX value without enforcing shape.
func NormalizeVersionMSIX(value string) (string, error) {
	return callScalarNormalize(scalarNameVersionMSIX, value)
}

// ValidateVersionMSIX enforces the shape of a Version.MSIX value.
func ValidateVersionMSIX(value string) error { return callScalarValidate(scalarNameVersionMSIX, value) }

func (v VersionMSIX) String() string {
	return string(v)
}

func (v VersionMSIX) ToLower() string {
	return strings.ToLower(string(v))
}

func (v VersionMSIX) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v VersionMSIX) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates VersionMSIX and returns whether validation passed along with any errors.
func (v VersionMSIX) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameVersionMSIX, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v VersionMSIX) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseVersionRevision validates and returns the canonical form of a Version.Revision value.
func ParseVersionRevision(value string) (string, error) {
	return callScalarParse(scalarNameVersionRevision, value)
}

// NormalizeVersionRevision returns the canonical form of a Version.Revision value without enforcing shape.
func NormalizeVersionRevision(value string) (string, error) {
	return callScalarNormalize(scalarNameVersionRevision, value)
}

// ValidateVersionRevision enforces the shape of a Version.Revision value.
func ValidateVersionRevision(value string) error {
	return callScalarValidate(scalarNameVersionRevision, value)
}

func (v VersionRevision) String() string {
	return scalarStringValue(v)
}

// Validate validates VersionRevision and returns whether validation passed along with any errors.
func (v VersionRevision) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameVersionRevision, scalarStringValue(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v VersionRevision) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}

// ParseVersionSemVer validates and returns the canonical form of a Version.SemVer value.
func ParseVersionSemVer(value string) (string, error) {
	return callScalarParse(scalarNameVersionSemVer, value)
}

// NormalizeVersionSemVer returns the canonical form of a Version.SemVer value without enforcing shape.
func NormalizeVersionSemVer(value string) (string, error) {
	return callScalarNormalize(scalarNameVersionSemVer, value)
}

// ValidateVersionSemVer enforces the shape of a Version.SemVer value.
func ValidateVersionSemVer(value string) error {
	return callScalarValidate(scalarNameVersionSemVer, value)
}

func (v VersionSemVer) String() string {
	return string(v)
}

func (v VersionSemVer) ToLower() string {
	return strings.ToLower(string(v))
}

func (v VersionSemVer) ToUpper() string {
	return strings.ToUpper(string(v))
}

func (v VersionSemVer) TrimSpace() string {
	return strings.TrimSpace(string(v))
}

// Validate validates VersionSemVer and returns whether validation passed along with any errors.
func (v VersionSemVer) Validate() (bool, []ValidationError) {
	return validateScalarValue(scalarNameVersionSemVer, string(v))
}

// ValidateRequired validates with required check and returns whether validation passed along with any errors.
func (v VersionSemVer) ValidateRequired() (bool, []ValidationError) {
	if scalarRequiredValueMissing(v) {
		return false, []ValidationError{{Validator: "required", Message: "required field"}}
	}
	return v.Validate()
}
