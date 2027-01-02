# @generated; do not edit
from . import _native

# Every canonical scalar name in the registry, sorted. The name is a scalar's
# identity: every call into the core passes it.
VALID_SCALARS = (
    "AI.TokenCount",
    "AgentSkill.Name",
    "Auth.JWT",
    "Auth.OtpCode",
    "Auth.Password",
    "Auth.TotpSecret",
    "Contact.Email",
    "Contact.EmailMailbox",
    "Contact.PhoneNumber",
    "Crypto.Base64",
    "Crypto.Ed25519SignatureBase64",
    "Crypto.PrefixedSHA256",
    "Crypto.RSAPrivateKey",
    "Crypto.RSAPublicKey",
    "Crypto.SHA256",
    "Design.Color",
    "Embedding.Vector",
    "File.MediaType",
    "File.Name",
    "File.RelativePath",
    "File.SizeBytes",
    "Finance.Currency",
    "Finance.ExchangeRate",
    "Finance.MicroUSD",
    "Finance.Money",
    "Finance.Percentage",
    "Finance.SignedMoney",
    "Finance.SignedPercentage",
    "Generic.Boolean",
    "Generic.Count",
    "Generic.Decimal",
    "Generic.Float64",
    "Generic.Fraction",
    "Generic.Int64",
    "Generic.JSON",
    "Generic.Probability",
    "Generic.StringMap",
    "Generic.Text",
    "Geo.CountryCode",
    "Geo.Location",
    "Geo.PostalCode",
    "Geo.SubdivisionCode",
    "Git.ObjectID",
    "Git.PathPattern",
    "Identity.Name",
    "Identity.Slug",
    "Identity.UUID",
    "Identity.UserID",
    "Localization.Locale",
    "Network.DnsLabel",
    "Network.DomainName",
    "Network.Host",
    "Network.IpAddress",
    "Network.Origin",
    "Network.Port",
    "Network.Uri",
    "Network.Url",
    "Ordering.Rank",
    "Pagination.Limit",
    "Pagination.Offset",
    "Payment.CardCvv",
    "Payment.CardLast4",
    "Payment.CardNetwork",
    "Payment.CardNumber",
    "Temporal.CronExpression",
    "Temporal.Date",
    "Temporal.DateTime",
    "Temporal.DayOfMonth",
    "Temporal.Days",
    "Temporal.Duration",
    "Temporal.FractionalSeconds",
    "Temporal.Hours",
    "Temporal.LocalDateTime",
    "Temporal.Milliseconds",
    "Temporal.Minutes",
    "Temporal.Month",
    "Temporal.MonthDay",
    "Temporal.Months",
    "Temporal.Period",
    "Temporal.Quarter",
    "Temporal.QuarterYear",
    "Temporal.RecurrenceRule",
    "Temporal.Seconds",
    "Temporal.SignedPeriod",
    "Temporal.Time",
    "Temporal.TimeZone",
    "Temporal.Year",
    "Temporal.YearMonth",
    "Temporal.Years",
    "Text.Markdown",
    "Text.Regex",
    "Text.Sql",
    "Text.Utf16Offset",
    "Text.Utf8ByteOffset",
    "Version.MSIX",
    "Version.Revision",
    "Version.SemVer",
)

# Semantic facts, one row per scalar with a metadata row.
# `comparability_class` names an equivalence class, or is None for a scalar
# that has none, meaning self-comparable only. Field equality is NOT the
# comparability relation: two Nones compare equal, so a direct comparison
# answers true for every pair of unclassed scalars. The relation is
# `comparable_with` below, mirroring the Rust core. `is_sortable` is False for the
# structural, JSON and vector scalars. A scalar with no row here has NO
# sortability answer in this binding: `SCALAR_METADATA[name]` raises KeyError,
# which is the intended behaviour, not a gap. `case_insensitive`,
# `reserved_words`, `reserved_words_case_insensitive` and
# `reserved_words_match_partial` are the def's fields of the same names;
# `reserved_words` is an empty list when the scalar reserves none. `large_text`
# is the def's flag of that name: True when a value is likely large.
#
# Deliberately ONE dict of plain dicts and not a NamedTuple and not one dict per
# field. Not a NamedTuple: this module is imported by six services and
# `pyproject.toml` declares requires-python = ">=3.9", and every dict form here
# is annotation-free, so nothing is evaluated at class-creation time on the
# floor (A33). Not one dict per field: the next metadata field would grow a
# third module-level name in a package that star-imports this module (A26,
# F11). The row shape matches the parity corpus row shape exactly.
SCALAR_METADATA = {
    "AI.TokenCount": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "AgentSkill.Name": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": True,
        "reserved_words": [],
        "reserved_words_case_insensitive": True,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Auth.JWT": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Auth.OtpCode": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Auth.Password": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Auth.TotpSecret": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Contact.Email": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": True,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Contact.EmailMailbox": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Contact.PhoneNumber": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Crypto.Base64": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Crypto.Ed25519SignatureBase64": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Crypto.PrefixedSHA256": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Crypto.RSAPrivateKey": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Crypto.RSAPublicKey": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Crypto.SHA256": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Design.Color": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Embedding.Vector": {
        "comparability_class": None,
        "is_sortable": False,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "File.MediaType": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "File.Name": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "File.RelativePath": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "File.SizeBytes": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Finance.Currency": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Finance.ExchangeRate": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Finance.MicroUSD": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Finance.Money": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Finance.Percentage": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Finance.SignedMoney": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Finance.SignedPercentage": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Generic.Boolean": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Generic.Count": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Generic.Decimal": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Generic.Float64": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Generic.Fraction": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Generic.Int64": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Generic.JSON": {
        "comparability_class": None,
        "is_sortable": False,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Generic.Probability": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Generic.StringMap": {
        "comparability_class": None,
        "is_sortable": False,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Generic.Text": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Geo.CountryCode": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Geo.Location": {
        "comparability_class": None,
        "is_sortable": False,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Geo.PostalCode": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Geo.SubdivisionCode": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Git.ObjectID": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Git.PathPattern": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Identity.Name": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Identity.Slug": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": True,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Identity.UUID": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Identity.UserID": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Localization.Locale": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Network.DnsLabel": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": True,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Network.DomainName": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": True,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Network.Host": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": True,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Network.IpAddress": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Network.Origin": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Network.Port": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Network.Uri": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Network.Url": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Ordering.Rank": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Pagination.Limit": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Pagination.Offset": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Payment.CardCvv": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Payment.CardLast4": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Payment.CardNetwork": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": True,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Payment.CardNumber": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.CronExpression": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.Date": {
        "comparability_class": "temporal_instant",
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.DateTime": {
        "comparability_class": "temporal_instant",
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.DayOfMonth": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.Days": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.Duration": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.FractionalSeconds": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.Hours": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.LocalDateTime": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.Milliseconds": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.Minutes": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.Month": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.MonthDay": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.Months": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.Period": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.Quarter": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": True,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.QuarterYear": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.RecurrenceRule": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.Seconds": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.SignedPeriod": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.Time": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.TimeZone": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.Year": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.YearMonth": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Temporal.Years": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Text.Markdown": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": True,
    },
    "Text.Regex": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Text.Sql": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": True,
    },
    "Text.Utf16Offset": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Text.Utf8ByteOffset": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Version.MSIX": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Version.Revision": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
    "Version.SemVer": {
        "comparability_class": None,
        "is_sortable": True,
        "case_insensitive": False,
        "reserved_words": [],
        "reserved_words_case_insensitive": False,
        "reserved_words_match_partial": False,
        "large_text": False,
    },
}

# Maps an alias scalar's canonical name to its target's. `alias_of` means one
# implementation under two ids, so the TARGET owns the comparability class and
# the alias inherits it. `comparable_with` resolves through this before it reads
# a class; reading the alias row's own class instead breaks transitivity one hop
# out (the alias pair itself still answers True because identity fires first, so
# the inconsistency hides where it was made). Underscore-prefixed so
# `from ._generated import *` does not grow a module-level name for it (A26,
# F11) -- the predicate is the contract, this table is its implementation.
_SCALAR_ALIAS_TARGETS = {
    "Identity.UserID": "Identity.UUID",
}


def comparable_with(a: str, b: str) -> bool:
    """Report whether comparing or joining values of two named scalars is meaningful.

    Mirrors ``ScalarDef::comparable_with`` in the Rust core: aliases resolve
    first, a scalar is always comparable with itself, and two distinct scalars
    are comparable only when both declare the same named class.

    Do NOT reimplement this as ``comparability_class`` equality. Almost every
    scalar carries ``None``, so field equality makes
    the entire catalog mutually comparable, ``Contact.Email`` against
    ``Contact.PhoneNumber`` included, which is the exact comparison the relation
    exists to reject.

    Fails closed on a name with no metadata row: an unknown scalar, and a
    scalar whose def sets ``metadata_omit`` and so has no comparability answer
    in this binding, both report False even against themselves. That matches
    the ``is_sortable`` allowlist, which answers "no" to a shape nobody declared.
    Note this differs from ``SCALAR_METADATA[name]``, which raises ``KeyError``
    -- a predicate has a fail-closed answer, a row lookup does not.

    The ``str``/``bool`` annotations are builtins, so they evaluate on the 3.9
    floor this module is checked against (``python/scripts/py39_floor_check.py``).
    """
    a = _SCALAR_ALIAS_TARGETS.get(a, a)
    b = _SCALAR_ALIAS_TARGETS.get(b, b)
    meta_a = SCALAR_METADATA.get(a)
    meta_b = SCALAR_METADATA.get(b)
    if meta_a is None or meta_b is None:
        return False
    if a == b:
        return True
    class_a = meta_a["comparability_class"]
    return class_a is not None and class_a == meta_b["comparability_class"]

def parse_ai_token_count(value: str) -> str:
    return _native.parse("AI.TokenCount", value)

def normalize_ai_token_count(value: str) -> str:
    return _native.normalize("AI.TokenCount", value)

def validate_ai_token_count(value: str) -> None:
    _native.validate("AI.TokenCount", value)

def parse_agent_skill_name(value: str) -> str:
    return _native.parse("AgentSkill.Name", value)

def normalize_agent_skill_name(value: str) -> str:
    return _native.normalize("AgentSkill.Name", value)

def validate_agent_skill_name(value: str) -> None:
    _native.validate("AgentSkill.Name", value)

def parse_auth_jwt(value: str) -> str:
    return _native.parse("Auth.JWT", value)

def normalize_auth_jwt(value: str) -> str:
    return _native.normalize("Auth.JWT", value)

def validate_auth_jwt(value: str) -> None:
    _native.validate("Auth.JWT", value)

def parse_auth_otp_code(value: str) -> str:
    return _native.parse("Auth.OtpCode", value)

def normalize_auth_otp_code(value: str) -> str:
    return _native.normalize("Auth.OtpCode", value)

def validate_auth_otp_code(value: str) -> None:
    _native.validate("Auth.OtpCode", value)

def parse_auth_password(value: str) -> str:
    return _native.parse("Auth.Password", value)

def normalize_auth_password(value: str) -> str:
    return _native.normalize("Auth.Password", value)

def validate_auth_password(value: str) -> None:
    _native.validate("Auth.Password", value)

def parse_auth_totp_secret(value: str) -> str:
    return _native.parse("Auth.TotpSecret", value)

def normalize_auth_totp_secret(value: str) -> str:
    return _native.normalize("Auth.TotpSecret", value)

def validate_auth_totp_secret(value: str) -> None:
    _native.validate("Auth.TotpSecret", value)

def parse_contact_email(value: str) -> str:
    return _native.parse("Contact.Email", value)

def normalize_contact_email(value: str) -> str:
    return _native.normalize("Contact.Email", value)

def validate_contact_email(value: str) -> None:
    _native.validate("Contact.Email", value)

def parse_contact_email_mailbox(value: str) -> str:
    return _native.parse("Contact.EmailMailbox", value)

def normalize_contact_email_mailbox(value: str) -> str:
    return _native.normalize("Contact.EmailMailbox", value)

def validate_contact_email_mailbox(value: str) -> None:
    _native.validate("Contact.EmailMailbox", value)

def parse_contact_phone_number(value: str) -> str:
    return _native.parse("Contact.PhoneNumber", value)

def normalize_contact_phone_number(value: str) -> str:
    return _native.normalize("Contact.PhoneNumber", value)

def validate_contact_phone_number(value: str) -> None:
    _native.validate("Contact.PhoneNumber", value)

def parse_crypto_base64(value: str) -> str:
    return _native.parse("Crypto.Base64", value)

def normalize_crypto_base64(value: str) -> str:
    return _native.normalize("Crypto.Base64", value)

def validate_crypto_base64(value: str) -> None:
    _native.validate("Crypto.Base64", value)

def parse_crypto_ed25519_signature_base64(value: str) -> str:
    return _native.parse("Crypto.Ed25519SignatureBase64", value)

def normalize_crypto_ed25519_signature_base64(value: str) -> str:
    return _native.normalize("Crypto.Ed25519SignatureBase64", value)

def validate_crypto_ed25519_signature_base64(value: str) -> None:
    _native.validate("Crypto.Ed25519SignatureBase64", value)

def parse_crypto_prefixed_sha256(value: str) -> str:
    return _native.parse("Crypto.PrefixedSHA256", value)

def normalize_crypto_prefixed_sha256(value: str) -> str:
    return _native.normalize("Crypto.PrefixedSHA256", value)

def validate_crypto_prefixed_sha256(value: str) -> None:
    _native.validate("Crypto.PrefixedSHA256", value)

def parse_crypto_rsa_private_key(value: str) -> str:
    return _native.parse("Crypto.RSAPrivateKey", value)

def normalize_crypto_rsa_private_key(value: str) -> str:
    return _native.normalize("Crypto.RSAPrivateKey", value)

def validate_crypto_rsa_private_key(value: str) -> None:
    _native.validate("Crypto.RSAPrivateKey", value)

def parse_crypto_rsa_public_key(value: str) -> str:
    return _native.parse("Crypto.RSAPublicKey", value)

def normalize_crypto_rsa_public_key(value: str) -> str:
    return _native.normalize("Crypto.RSAPublicKey", value)

def validate_crypto_rsa_public_key(value: str) -> None:
    _native.validate("Crypto.RSAPublicKey", value)

def parse_crypto_sha256(value: str) -> str:
    return _native.parse("Crypto.SHA256", value)

def normalize_crypto_sha256(value: str) -> str:
    return _native.normalize("Crypto.SHA256", value)

def validate_crypto_sha256(value: str) -> None:
    _native.validate("Crypto.SHA256", value)

def parse_design_color(value: str) -> str:
    return _native.parse("Design.Color", value)

def normalize_design_color(value: str) -> str:
    return _native.normalize("Design.Color", value)

def validate_design_color(value: str) -> None:
    _native.validate("Design.Color", value)

def parse_embedding_vector(value: str) -> str:
    return _native.parse("Embedding.Vector", value)

def normalize_embedding_vector(value: str) -> str:
    return _native.normalize("Embedding.Vector", value)

def validate_embedding_vector(value: str) -> None:
    _native.validate("Embedding.Vector", value)

def parse_file_media_type(value: str) -> str:
    return _native.parse("File.MediaType", value)

def normalize_file_media_type(value: str) -> str:
    return _native.normalize("File.MediaType", value)

def validate_file_media_type(value: str) -> None:
    _native.validate("File.MediaType", value)

def parse_file_name(value: str) -> str:
    return _native.parse("File.Name", value)

def normalize_file_name(value: str) -> str:
    return _native.normalize("File.Name", value)

def validate_file_name(value: str) -> None:
    _native.validate("File.Name", value)

def parse_file_relative_path(value: str) -> str:
    return _native.parse("File.RelativePath", value)

def normalize_file_relative_path(value: str) -> str:
    return _native.normalize("File.RelativePath", value)

def validate_file_relative_path(value: str) -> None:
    _native.validate("File.RelativePath", value)

def parse_file_size_bytes(value: str) -> str:
    return _native.parse("File.SizeBytes", value)

def normalize_file_size_bytes(value: str) -> str:
    return _native.normalize("File.SizeBytes", value)

def validate_file_size_bytes(value: str) -> None:
    _native.validate("File.SizeBytes", value)

def parse_finance_currency(value: str) -> str:
    return _native.parse("Finance.Currency", value)

def normalize_finance_currency(value: str) -> str:
    return _native.normalize("Finance.Currency", value)

def validate_finance_currency(value: str) -> None:
    _native.validate("Finance.Currency", value)

def parse_finance_exchange_rate(value: str) -> str:
    return _native.parse("Finance.ExchangeRate", value)

def normalize_finance_exchange_rate(value: str) -> str:
    return _native.normalize("Finance.ExchangeRate", value)

def validate_finance_exchange_rate(value: str) -> None:
    _native.validate("Finance.ExchangeRate", value)

def parse_finance_micro_usd(value: str) -> str:
    return _native.parse("Finance.MicroUSD", value)

def normalize_finance_micro_usd(value: str) -> str:
    return _native.normalize("Finance.MicroUSD", value)

def validate_finance_micro_usd(value: str) -> None:
    _native.validate("Finance.MicroUSD", value)

def parse_finance_money(value: str) -> str:
    return _native.parse("Finance.Money", value)

def normalize_finance_money(value: str) -> str:
    return _native.normalize("Finance.Money", value)

def validate_finance_money(value: str) -> None:
    _native.validate("Finance.Money", value)

def parse_finance_percentage(value: str) -> str:
    return _native.parse("Finance.Percentage", value)

def normalize_finance_percentage(value: str) -> str:
    return _native.normalize("Finance.Percentage", value)

def validate_finance_percentage(value: str) -> None:
    _native.validate("Finance.Percentage", value)

def parse_finance_signed_money(value: str) -> str:
    return _native.parse("Finance.SignedMoney", value)

def normalize_finance_signed_money(value: str) -> str:
    return _native.normalize("Finance.SignedMoney", value)

def validate_finance_signed_money(value: str) -> None:
    _native.validate("Finance.SignedMoney", value)

def parse_finance_signed_percentage(value: str) -> str:
    return _native.parse("Finance.SignedPercentage", value)

def normalize_finance_signed_percentage(value: str) -> str:
    return _native.normalize("Finance.SignedPercentage", value)

def validate_finance_signed_percentage(value: str) -> None:
    _native.validate("Finance.SignedPercentage", value)

def parse_generic_boolean(value: str) -> str:
    return _native.parse("Generic.Boolean", value)

def normalize_generic_boolean(value: str) -> str:
    return _native.normalize("Generic.Boolean", value)

def validate_generic_boolean(value: str) -> None:
    _native.validate("Generic.Boolean", value)

def parse_generic_count(value: str) -> str:
    return _native.parse("Generic.Count", value)

def normalize_generic_count(value: str) -> str:
    return _native.normalize("Generic.Count", value)

def validate_generic_count(value: str) -> None:
    _native.validate("Generic.Count", value)

def parse_generic_decimal(value: str) -> str:
    return _native.parse("Generic.Decimal", value)

def normalize_generic_decimal(value: str) -> str:
    return _native.normalize("Generic.Decimal", value)

def validate_generic_decimal(value: str) -> None:
    _native.validate("Generic.Decimal", value)

def parse_generic_float64(value: str) -> str:
    return _native.parse("Generic.Float64", value)

def normalize_generic_float64(value: str) -> str:
    return _native.normalize("Generic.Float64", value)

def validate_generic_float64(value: str) -> None:
    _native.validate("Generic.Float64", value)

def parse_generic_fraction(value: str) -> str:
    return _native.parse("Generic.Fraction", value)

def normalize_generic_fraction(value: str) -> str:
    return _native.normalize("Generic.Fraction", value)

def validate_generic_fraction(value: str) -> None:
    _native.validate("Generic.Fraction", value)

def parse_generic_int64(value: str) -> str:
    return _native.parse("Generic.Int64", value)

def normalize_generic_int64(value: str) -> str:
    return _native.normalize("Generic.Int64", value)

def validate_generic_int64(value: str) -> None:
    _native.validate("Generic.Int64", value)

def parse_generic_json(value: str) -> str:
    return _native.parse("Generic.JSON", value)

def normalize_generic_json(value: str) -> str:
    return _native.normalize("Generic.JSON", value)

def validate_generic_json(value: str) -> None:
    _native.validate("Generic.JSON", value)

def parse_generic_probability(value: str) -> str:
    return _native.parse("Generic.Probability", value)

def normalize_generic_probability(value: str) -> str:
    return _native.normalize("Generic.Probability", value)

def validate_generic_probability(value: str) -> None:
    _native.validate("Generic.Probability", value)

def parse_generic_string_map(value: str) -> str:
    return _native.parse("Generic.StringMap", value)

def normalize_generic_string_map(value: str) -> str:
    return _native.normalize("Generic.StringMap", value)

def validate_generic_string_map(value: str) -> None:
    _native.validate("Generic.StringMap", value)

def parse_generic_text(value: str) -> str:
    return _native.parse("Generic.Text", value)

def normalize_generic_text(value: str) -> str:
    return _native.normalize("Generic.Text", value)

def validate_generic_text(value: str) -> None:
    _native.validate("Generic.Text", value)

def parse_geo_country_code(value: str) -> str:
    return _native.parse("Geo.CountryCode", value)

def normalize_geo_country_code(value: str) -> str:
    return _native.normalize("Geo.CountryCode", value)

def validate_geo_country_code(value: str) -> None:
    _native.validate("Geo.CountryCode", value)

def parse_geo_location(value: str) -> str:
    return _native.parse("Geo.Location", value)

def normalize_geo_location(value: str) -> str:
    return _native.normalize("Geo.Location", value)

def validate_geo_location(value: str) -> None:
    _native.validate("Geo.Location", value)

def parse_geo_postal_code(value: str) -> str:
    return _native.parse("Geo.PostalCode", value)

def normalize_geo_postal_code(value: str) -> str:
    return _native.normalize("Geo.PostalCode", value)

def validate_geo_postal_code(value: str) -> None:
    _native.validate("Geo.PostalCode", value)

def parse_geo_subdivision_code(value: str) -> str:
    return _native.parse("Geo.SubdivisionCode", value)

def normalize_geo_subdivision_code(value: str) -> str:
    return _native.normalize("Geo.SubdivisionCode", value)

def validate_geo_subdivision_code(value: str) -> None:
    _native.validate("Geo.SubdivisionCode", value)

def parse_git_object_id(value: str) -> str:
    return _native.parse("Git.ObjectID", value)

def normalize_git_object_id(value: str) -> str:
    return _native.normalize("Git.ObjectID", value)

def validate_git_object_id(value: str) -> None:
    _native.validate("Git.ObjectID", value)

def parse_git_path_pattern(value: str) -> str:
    return _native.parse("Git.PathPattern", value)

def normalize_git_path_pattern(value: str) -> str:
    return _native.normalize("Git.PathPattern", value)

def validate_git_path_pattern(value: str) -> None:
    _native.validate("Git.PathPattern", value)

def parse_identity_name(value: str) -> str:
    return _native.parse("Identity.Name", value)

def normalize_identity_name(value: str) -> str:
    return _native.normalize("Identity.Name", value)

def validate_identity_name(value: str) -> None:
    _native.validate("Identity.Name", value)

def parse_identity_slug(value: str) -> str:
    return _native.parse("Identity.Slug", value)

def normalize_identity_slug(value: str) -> str:
    return _native.normalize("Identity.Slug", value)

def validate_identity_slug(value: str) -> None:
    _native.validate("Identity.Slug", value)

def parse_identity_uuid(value: str) -> str:
    return _native.parse("Identity.UUID", value)

def normalize_identity_uuid(value: str) -> str:
    return _native.normalize("Identity.UUID", value)

def validate_identity_uuid(value: str) -> None:
    _native.validate("Identity.UUID", value)

def parse_identity_user_id(value: str) -> str:
    return _native.parse("Identity.UserID", value)

def normalize_identity_user_id(value: str) -> str:
    return _native.normalize("Identity.UserID", value)

def validate_identity_user_id(value: str) -> None:
    _native.validate("Identity.UserID", value)

def parse_localization_locale(value: str) -> str:
    return _native.parse("Localization.Locale", value)

def normalize_localization_locale(value: str) -> str:
    return _native.normalize("Localization.Locale", value)

def validate_localization_locale(value: str) -> None:
    _native.validate("Localization.Locale", value)

def parse_network_dns_label(value: str) -> str:
    return _native.parse("Network.DnsLabel", value)

def normalize_network_dns_label(value: str) -> str:
    return _native.normalize("Network.DnsLabel", value)

def validate_network_dns_label(value: str) -> None:
    _native.validate("Network.DnsLabel", value)

def parse_network_domain_name(value: str) -> str:
    return _native.parse("Network.DomainName", value)

def normalize_network_domain_name(value: str) -> str:
    return _native.normalize("Network.DomainName", value)

def validate_network_domain_name(value: str) -> None:
    _native.validate("Network.DomainName", value)

def parse_network_host(value: str) -> str:
    return _native.parse("Network.Host", value)

def normalize_network_host(value: str) -> str:
    return _native.normalize("Network.Host", value)

def validate_network_host(value: str) -> None:
    _native.validate("Network.Host", value)

def parse_network_ip_address(value: str) -> str:
    return _native.parse("Network.IpAddress", value)

def normalize_network_ip_address(value: str) -> str:
    return _native.normalize("Network.IpAddress", value)

def validate_network_ip_address(value: str) -> None:
    _native.validate("Network.IpAddress", value)

def parse_network_origin(value: str) -> str:
    return _native.parse("Network.Origin", value)

def normalize_network_origin(value: str) -> str:
    return _native.normalize("Network.Origin", value)

def validate_network_origin(value: str) -> None:
    _native.validate("Network.Origin", value)

def parse_network_port(value: str) -> str:
    return _native.parse("Network.Port", value)

def normalize_network_port(value: str) -> str:
    return _native.normalize("Network.Port", value)

def validate_network_port(value: str) -> None:
    _native.validate("Network.Port", value)

def parse_network_uri(value: str) -> str:
    return _native.parse("Network.Uri", value)

def normalize_network_uri(value: str) -> str:
    return _native.normalize("Network.Uri", value)

def validate_network_uri(value: str) -> None:
    _native.validate("Network.Uri", value)

def parse_network_url(value: str) -> str:
    return _native.parse("Network.Url", value)

def normalize_network_url(value: str) -> str:
    return _native.normalize("Network.Url", value)

def validate_network_url(value: str) -> None:
    _native.validate("Network.Url", value)

def parse_ordering_rank(value: str) -> str:
    return _native.parse("Ordering.Rank", value)

def normalize_ordering_rank(value: str) -> str:
    return _native.normalize("Ordering.Rank", value)

def validate_ordering_rank(value: str) -> None:
    _native.validate("Ordering.Rank", value)

def parse_pagination_limit(value: str) -> str:
    return _native.parse("Pagination.Limit", value)

def normalize_pagination_limit(value: str) -> str:
    return _native.normalize("Pagination.Limit", value)

def validate_pagination_limit(value: str) -> None:
    _native.validate("Pagination.Limit", value)

def parse_pagination_offset(value: str) -> str:
    return _native.parse("Pagination.Offset", value)

def normalize_pagination_offset(value: str) -> str:
    return _native.normalize("Pagination.Offset", value)

def validate_pagination_offset(value: str) -> None:
    _native.validate("Pagination.Offset", value)

def parse_payment_card_cvv(value: str) -> str:
    return _native.parse("Payment.CardCvv", value)

def normalize_payment_card_cvv(value: str) -> str:
    return _native.normalize("Payment.CardCvv", value)

def validate_payment_card_cvv(value: str) -> None:
    _native.validate("Payment.CardCvv", value)

def parse_payment_card_last4(value: str) -> str:
    return _native.parse("Payment.CardLast4", value)

def normalize_payment_card_last4(value: str) -> str:
    return _native.normalize("Payment.CardLast4", value)

def validate_payment_card_last4(value: str) -> None:
    _native.validate("Payment.CardLast4", value)

def parse_payment_card_network(value: str) -> str:
    return _native.parse("Payment.CardNetwork", value)

def normalize_payment_card_network(value: str) -> str:
    return _native.normalize("Payment.CardNetwork", value)

def validate_payment_card_network(value: str) -> None:
    _native.validate("Payment.CardNetwork", value)

def parse_payment_card_number(value: str) -> str:
    return _native.parse("Payment.CardNumber", value)

def normalize_payment_card_number(value: str) -> str:
    return _native.normalize("Payment.CardNumber", value)

def validate_payment_card_number(value: str) -> None:
    _native.validate("Payment.CardNumber", value)

def parse_temporal_cron_expression(value: str) -> str:
    return _native.parse("Temporal.CronExpression", value)

def normalize_temporal_cron_expression(value: str) -> str:
    return _native.normalize("Temporal.CronExpression", value)

def validate_temporal_cron_expression(value: str) -> None:
    _native.validate("Temporal.CronExpression", value)

def parse_temporal_date(value: str) -> str:
    return _native.parse("Temporal.Date", value)

def normalize_temporal_date(value: str) -> str:
    return _native.normalize("Temporal.Date", value)

def validate_temporal_date(value: str) -> None:
    _native.validate("Temporal.Date", value)

def parse_temporal_date_time(value: str) -> str:
    return _native.parse("Temporal.DateTime", value)

def normalize_temporal_date_time(value: str) -> str:
    return _native.normalize("Temporal.DateTime", value)

def validate_temporal_date_time(value: str) -> None:
    _native.validate("Temporal.DateTime", value)

def parse_temporal_day_of_month(value: str) -> str:
    return _native.parse("Temporal.DayOfMonth", value)

def normalize_temporal_day_of_month(value: str) -> str:
    return _native.normalize("Temporal.DayOfMonth", value)

def validate_temporal_day_of_month(value: str) -> None:
    _native.validate("Temporal.DayOfMonth", value)

def parse_temporal_days(value: str) -> str:
    return _native.parse("Temporal.Days", value)

def normalize_temporal_days(value: str) -> str:
    return _native.normalize("Temporal.Days", value)

def validate_temporal_days(value: str) -> None:
    _native.validate("Temporal.Days", value)

def parse_temporal_duration(value: str) -> str:
    return _native.parse("Temporal.Duration", value)

def normalize_temporal_duration(value: str) -> str:
    return _native.normalize("Temporal.Duration", value)

def validate_temporal_duration(value: str) -> None:
    _native.validate("Temporal.Duration", value)

def parse_temporal_fractional_seconds(value: str) -> str:
    return _native.parse("Temporal.FractionalSeconds", value)

def normalize_temporal_fractional_seconds(value: str) -> str:
    return _native.normalize("Temporal.FractionalSeconds", value)

def validate_temporal_fractional_seconds(value: str) -> None:
    _native.validate("Temporal.FractionalSeconds", value)

def parse_temporal_hours(value: str) -> str:
    return _native.parse("Temporal.Hours", value)

def normalize_temporal_hours(value: str) -> str:
    return _native.normalize("Temporal.Hours", value)

def validate_temporal_hours(value: str) -> None:
    _native.validate("Temporal.Hours", value)

def parse_temporal_local_date_time(value: str) -> str:
    return _native.parse("Temporal.LocalDateTime", value)

def normalize_temporal_local_date_time(value: str) -> str:
    return _native.normalize("Temporal.LocalDateTime", value)

def validate_temporal_local_date_time(value: str) -> None:
    _native.validate("Temporal.LocalDateTime", value)

def parse_temporal_milliseconds(value: str) -> str:
    return _native.parse("Temporal.Milliseconds", value)

def normalize_temporal_milliseconds(value: str) -> str:
    return _native.normalize("Temporal.Milliseconds", value)

def validate_temporal_milliseconds(value: str) -> None:
    _native.validate("Temporal.Milliseconds", value)

def parse_temporal_minutes(value: str) -> str:
    return _native.parse("Temporal.Minutes", value)

def normalize_temporal_minutes(value: str) -> str:
    return _native.normalize("Temporal.Minutes", value)

def validate_temporal_minutes(value: str) -> None:
    _native.validate("Temporal.Minutes", value)

def parse_temporal_month(value: str) -> str:
    return _native.parse("Temporal.Month", value)

def normalize_temporal_month(value: str) -> str:
    return _native.normalize("Temporal.Month", value)

def validate_temporal_month(value: str) -> None:
    _native.validate("Temporal.Month", value)

def parse_temporal_month_day(value: str) -> str:
    return _native.parse("Temporal.MonthDay", value)

def normalize_temporal_month_day(value: str) -> str:
    return _native.normalize("Temporal.MonthDay", value)

def validate_temporal_month_day(value: str) -> None:
    _native.validate("Temporal.MonthDay", value)

def parse_temporal_months(value: str) -> str:
    return _native.parse("Temporal.Months", value)

def normalize_temporal_months(value: str) -> str:
    return _native.normalize("Temporal.Months", value)

def validate_temporal_months(value: str) -> None:
    _native.validate("Temporal.Months", value)

def parse_temporal_period(value: str) -> str:
    return _native.parse("Temporal.Period", value)

def normalize_temporal_period(value: str) -> str:
    return _native.normalize("Temporal.Period", value)

def validate_temporal_period(value: str) -> None:
    _native.validate("Temporal.Period", value)

def parse_temporal_quarter(value: str) -> str:
    return _native.parse("Temporal.Quarter", value)

def normalize_temporal_quarter(value: str) -> str:
    return _native.normalize("Temporal.Quarter", value)

def validate_temporal_quarter(value: str) -> None:
    _native.validate("Temporal.Quarter", value)

def parse_temporal_quarter_year(value: str) -> str:
    return _native.parse("Temporal.QuarterYear", value)

def normalize_temporal_quarter_year(value: str) -> str:
    return _native.normalize("Temporal.QuarterYear", value)

def validate_temporal_quarter_year(value: str) -> None:
    _native.validate("Temporal.QuarterYear", value)

def parse_temporal_recurrence_rule(value: str) -> str:
    return _native.parse("Temporal.RecurrenceRule", value)

def normalize_temporal_recurrence_rule(value: str) -> str:
    return _native.normalize("Temporal.RecurrenceRule", value)

def validate_temporal_recurrence_rule(value: str) -> None:
    _native.validate("Temporal.RecurrenceRule", value)

def parse_temporal_seconds(value: str) -> str:
    return _native.parse("Temporal.Seconds", value)

def normalize_temporal_seconds(value: str) -> str:
    return _native.normalize("Temporal.Seconds", value)

def validate_temporal_seconds(value: str) -> None:
    _native.validate("Temporal.Seconds", value)

def parse_temporal_signed_period(value: str) -> str:
    return _native.parse("Temporal.SignedPeriod", value)

def normalize_temporal_signed_period(value: str) -> str:
    return _native.normalize("Temporal.SignedPeriod", value)

def validate_temporal_signed_period(value: str) -> None:
    _native.validate("Temporal.SignedPeriod", value)

def parse_temporal_time(value: str) -> str:
    return _native.parse("Temporal.Time", value)

def normalize_temporal_time(value: str) -> str:
    return _native.normalize("Temporal.Time", value)

def validate_temporal_time(value: str) -> None:
    _native.validate("Temporal.Time", value)

def parse_temporal_time_zone(value: str) -> str:
    return _native.parse("Temporal.TimeZone", value)

def normalize_temporal_time_zone(value: str) -> str:
    return _native.normalize("Temporal.TimeZone", value)

def validate_temporal_time_zone(value: str) -> None:
    _native.validate("Temporal.TimeZone", value)

def parse_temporal_year(value: str) -> str:
    return _native.parse("Temporal.Year", value)

def normalize_temporal_year(value: str) -> str:
    return _native.normalize("Temporal.Year", value)

def validate_temporal_year(value: str) -> None:
    _native.validate("Temporal.Year", value)

def parse_temporal_year_month(value: str) -> str:
    return _native.parse("Temporal.YearMonth", value)

def normalize_temporal_year_month(value: str) -> str:
    return _native.normalize("Temporal.YearMonth", value)

def validate_temporal_year_month(value: str) -> None:
    _native.validate("Temporal.YearMonth", value)

def parse_temporal_years(value: str) -> str:
    return _native.parse("Temporal.Years", value)

def normalize_temporal_years(value: str) -> str:
    return _native.normalize("Temporal.Years", value)

def validate_temporal_years(value: str) -> None:
    _native.validate("Temporal.Years", value)

def parse_text_markdown(value: str) -> str:
    return _native.parse("Text.Markdown", value)

def normalize_text_markdown(value: str) -> str:
    return _native.normalize("Text.Markdown", value)

def validate_text_markdown(value: str) -> None:
    _native.validate("Text.Markdown", value)

def parse_text_regex(value: str) -> str:
    return _native.parse("Text.Regex", value)

def normalize_text_regex(value: str) -> str:
    return _native.normalize("Text.Regex", value)

def validate_text_regex(value: str) -> None:
    _native.validate("Text.Regex", value)

def parse_text_sql(value: str) -> str:
    return _native.parse("Text.Sql", value)

def normalize_text_sql(value: str) -> str:
    return _native.normalize("Text.Sql", value)

def validate_text_sql(value: str) -> None:
    _native.validate("Text.Sql", value)

def parse_text_utf16_offset(value: str) -> str:
    return _native.parse("Text.Utf16Offset", value)

def normalize_text_utf16_offset(value: str) -> str:
    return _native.normalize("Text.Utf16Offset", value)

def validate_text_utf16_offset(value: str) -> None:
    _native.validate("Text.Utf16Offset", value)

def parse_text_utf8_byte_offset(value: str) -> str:
    return _native.parse("Text.Utf8ByteOffset", value)

def normalize_text_utf8_byte_offset(value: str) -> str:
    return _native.normalize("Text.Utf8ByteOffset", value)

def validate_text_utf8_byte_offset(value: str) -> None:
    _native.validate("Text.Utf8ByteOffset", value)

def parse_version_msix(value: str) -> str:
    return _native.parse("Version.MSIX", value)

def normalize_version_msix(value: str) -> str:
    return _native.normalize("Version.MSIX", value)

def validate_version_msix(value: str) -> None:
    _native.validate("Version.MSIX", value)

def parse_version_revision(value: str) -> str:
    return _native.parse("Version.Revision", value)

def normalize_version_revision(value: str) -> str:
    return _native.normalize("Version.Revision", value)

def validate_version_revision(value: str) -> None:
    _native.validate("Version.Revision", value)

def parse_version_sem_ver(value: str) -> str:
    return _native.parse("Version.SemVer", value)

def normalize_version_sem_ver(value: str) -> str:
    return _native.normalize("Version.SemVer", value)

def validate_version_sem_ver(value: str) -> None:
    _native.validate("Version.SemVer", value)
