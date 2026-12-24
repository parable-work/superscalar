//! The ABI tests, run against the built-in expansion of `export_c_abi!`.
//! The macro body is the only unsafe code a downstream expands, so proving it
//! here (and under miri in CI) proves it for every expansion.

use super::*;
use std::ffi::{CStr, CString};
use std::os::raw::c_char;
use std::ptr;
use std::slice;
use superscalar::{names, scalar_for, Registry};

fn cstr(s: &str) -> CString {
    CString::new(s).expect("test input has no interior NUL")
}

#[test]
fn uuid_conversions_check_pointers_and_lengths_and_free_each_result() {
    let bytes = [255u8; 16];
    let compact = unsafe { scalar_uuid_from_bytes(bytes.as_ptr(), bytes.len()) };
    assert!(compact.ok);
    let hex = unsafe { scalar_uuid_to_hyphenated(compact.value.str_ptr) };
    unsafe { scalar_result_free(compact) };
    assert!(hex.ok);
    assert_eq!(
        unsafe { CStr::from_ptr(hex.value.str_ptr) }.to_bytes(),
        b"ffffffff-ffff-ffff-ffff-ffffffffffff"
    );
    unsafe { scalar_result_free(hex) };

    for result in unsafe {
        [
            scalar_uuid_to_hyphenated(ptr::null()),
            scalar_uuid_to_hyphenated(cstr("invalid-uuid").as_ptr()),
            scalar_uuid_from_bytes(ptr::null(), 16),
        ]
    } {
        assert!(!result.ok);
        assert_eq!(result.error_category, ErrorCategory::Parse);
        unsafe { scalar_result_free(result) };
    }
    for len in [0, 15, 17, usize::MAX] {
        let result = unsafe { scalar_uuid_from_bytes(bytes.as_ptr(), len) };
        assert!(!result.ok);
        assert_eq!(result.error_category, ErrorCategory::Length);
        unsafe { scalar_result_free(result) };
    }
}

#[test]
fn parse_valid_email_matches_core_and_frees() {
    let id = cstr(names::CONTACT_EMAIL);
    let expected = scalar_for(names::CONTACT_EMAIL)
        .parse(Registry::builtin(), "Foo@Bar.com")
        .expect("valid email parses in core");
    let input = cstr("Foo@Bar.com");
    let result = unsafe { scalar_parse(id.as_ptr(), input.as_ptr()) };
    assert!(result.ok);
    assert_eq!(result.value.kind, ValueKind::Str);
    assert!(result.error.is_null());
    let got = unsafe { CStr::from_ptr(result.value.str_ptr) }
        .to_str()
        .expect("canonical value is UTF-8");
    assert_eq!(got, expected);
    assert_eq!(result.value.str_len, expected.len());
    unsafe { scalar_result_free(result) };
}

fn error_message(result: &ScalarResult) -> String {
    assert!(!result.error.is_null());
    unsafe { CStr::from_ptr(result.error) }
        .to_str()
        .expect("error is UTF-8")
        .to_owned()
}

#[test]
fn parse_invalid_email_reports_the_scalar_error() {
    let result = unsafe {
        scalar_parse(
            cstr(names::CONTACT_EMAIL).as_ptr(),
            cstr("not-an-email").as_ptr(),
        )
    };
    assert!(!result.ok);
    assert_eq!(result.error_category, ErrorCategory::Parse);
    assert!(result.value.str_ptr.is_null());
    assert!(error_message(&result).starts_with("parse: invalid email address"));
    unsafe { scalar_result_free(result) };
}

#[test]
fn unknown_scalar_name_is_clean_error() {
    // Names are exact and case-sensitive: a lowercased built-in is unknown.
    for unknown in ["No.Such", "contact.email", ""] {
        let result = unsafe { scalar_parse(cstr(unknown).as_ptr(), cstr("anything").as_ptr()) };
        assert!(!result.ok);
        assert_eq!(result.error_category, ErrorCategory::Parse);
        assert_eq!(
            error_message(&result),
            format!("parse: unknown scalar {unknown:?}")
        );
        unsafe { scalar_result_free(result) };
    }
}

#[test]
fn null_scalar_name_is_clean_error() {
    let result = unsafe { scalar_parse(ptr::null(), cstr("anything").as_ptr()) };
    assert!(!result.ok);
    assert_eq!(result.error_category, ErrorCategory::Parse);
    assert_eq!(error_message(&result), "parse: null scalar name pointer");
    unsafe { scalar_result_free(result) };
}

#[test]
fn non_utf8_scalar_name_is_clean_error() {
    let bad = CString::new(vec![0xff_u8, 0xfe]).expect("no interior NUL");
    let result = unsafe { scalar_validate(bad.as_ptr(), cstr("anything").as_ptr()) };
    assert!(!result.ok);
    assert_eq!(result.error_category, ErrorCategory::Parse);
    assert_eq!(
        error_message(&result),
        "parse: scalar name was not valid UTF-8"
    );
    unsafe { scalar_result_free(result) };
}

#[test]
fn null_input_is_clean_error() {
    let result = unsafe { scalar_parse(cstr(names::CONTACT_EMAIL).as_ptr(), ptr::null()) };
    assert!(!result.ok);
    assert_eq!(error_message(&result), "parse: null input pointer");
    unsafe { scalar_result_free(result) };
}

#[test]
fn non_utf8_input_is_clean_error() {
    let bad = CString::new(vec![0xff_u8, 0xfe]).expect("no interior NUL");
    let result = unsafe { scalar_parse(cstr(names::CONTACT_EMAIL).as_ptr(), bad.as_ptr()) };
    assert!(!result.ok);
    assert_eq!(error_message(&result), "parse: input was not valid UTF-8");
    unsafe { scalar_result_free(result) };
}

#[test]
fn normalize_matches_core() {
    for input in ["Foo@Bar.com", "  MixedCase@Example.COM  "] {
        let expected = scalar_for(names::CONTACT_EMAIL)
            .normalize(Registry::builtin(), input)
            .expect("normalizes");
        let result =
            unsafe { scalar_normalize(cstr(names::CONTACT_EMAIL).as_ptr(), cstr(input).as_ptr()) };
        assert!(result.ok);
        let got = unsafe { CStr::from_ptr(result.value.str_ptr) }
            .to_str()
            .unwrap();
        assert_eq!(got, expected);
        unsafe { scalar_result_free(result) };
    }
}

#[test]
fn validate_reports_ok_without_a_value() {
    let ok = unsafe {
        scalar_validate(
            cstr(names::CONTACT_EMAIL).as_ptr(),
            cstr("foo@bar.com").as_ptr(),
        )
    };
    assert!(ok.ok);
    assert!(ok.value.str_ptr.is_null());
    unsafe { scalar_result_free(ok) };

    let bad =
        unsafe { scalar_validate(cstr(names::CONTACT_EMAIL).as_ptr(), cstr("nope").as_ptr()) };
    assert!(!bad.ok);
    unsafe { scalar_result_free(bad) };
}

#[test]
fn guard_converts_panic_to_error() {
    let prev = std::panic::take_hook();
    std::panic::set_hook(Box::new(|_| {}));
    let result = guard(|| panic!("boom"));
    std::panic::set_hook(prev);
    assert!(!result.ok);
    assert_eq!(result.error_category, ErrorCategory::Panic);
    assert!(error_message(&result).starts_with("panic:"));
    unsafe { scalar_result_free(result) };
}

#[test]
fn dispatch_conforms_to_core_across_scalars() {
    let accepts = [
        (names::CONTACT_EMAIL, "Alice@Example.com"),
        (names::IDENTITY_UUID, "550e8400-e29b-41d4-a716-446655440000"),
        (names::DESIGN_COLOR, "#ff0000"),
    ];
    for (id, input) in accepts {
        let expected = scalar_for(id)
            .parse(Registry::builtin(), input)
            .expect("core accepts sample");
        let result = unsafe { scalar_parse(cstr(id).as_ptr(), cstr(input).as_ptr()) };
        assert!(result.ok, "{input} should parse for {id:?}");
        let got = unsafe { CStr::from_ptr(result.value.str_ptr) }
            .to_str()
            .unwrap();
        assert_eq!(got, expected, "{id:?}");
        unsafe { scalar_result_free(result) };
    }

    let rejects = [
        (names::IDENTITY_UUID, "not-a-uuid"),
        (names::CONTACT_EMAIL, ""),
    ];
    for (id, input) in rejects {
        assert!(
            scalar_for(id).parse(Registry::builtin(), input).is_err(),
            "core rejects {input} for {id:?}"
        );
        let result = unsafe { scalar_parse(cstr(id).as_ptr(), cstr(input).as_ptr()) };
        assert!(!result.ok, "{input} should reject for {id:?}");
        unsafe { scalar_result_free(result) };
    }
}

// Every ValueKind round-trips through its marshaling helper and frees
// cleanly (run under miri/ASAN in CI for the no-leak proof).
#[test]
fn every_value_kind_round_trips_and_frees() {
    let str_val = ScalarValue::from_string("canonical".to_owned()).expect("no interior NUL");
    assert_eq!(str_val.kind, ValueKind::Str);
    assert_eq!(str_val.str_len, "canonical".len());
    let got = unsafe { CStr::from_ptr(str_val.str_ptr) }.to_str().unwrap();
    assert_eq!(got, "canonical");
    unsafe { str_val.free() };

    let int_val = ScalarValue::from_int(-42);
    assert_eq!(int_val.kind, ValueKind::Int);
    assert_eq!(int_val.int_val, -42);
    unsafe { int_val.free() };

    let float_val = ScalarValue::from_float(2.5);
    assert_eq!(float_val.kind, ValueKind::Float);
    assert_eq!(float_val.float_val, 2.5);
    unsafe { float_val.free() };

    let bool_val = ScalarValue::from_bool(true);
    assert_eq!(bool_val.kind, ValueKind::Bool);
    assert!(bool_val.bool_val);
    unsafe { bool_val.free() };

    let bytes_val = ScalarValue::from_bytes(vec![1, 2, 3, 0, 255]);
    assert_eq!(bytes_val.kind, ValueKind::Bytes);
    assert_eq!(bytes_val.bytes_len, 5);
    let bytes = unsafe { slice::from_raw_parts(bytes_val.bytes_ptr, bytes_val.bytes_len) };
    assert_eq!(bytes, &[1, 2, 3, 0, 255]);
    unsafe { bytes_val.free() };
}

// Free-discipline smoke: parse+free cycles guard against use-after-free /
// double-free; the no-leak assertion runs under miri/ASAN in CI.
#[test]
fn repeated_parse_and_free_is_stable() {
    let id = cstr(names::CONTACT_EMAIL);
    let iterations = if cfg!(miri) { 16 } else { 10_000 };
    for i in 0..iterations {
        let input = if i % 2 == 0 {
            cstr("ok@example.com")
        } else {
            cstr("bad")
        };
        let result = unsafe { scalar_parse(id.as_ptr(), input.as_ptr()) };
        unsafe { scalar_result_free(result) };
    }
}

fn snapshot(result: &ScalarResult) -> (bool, ErrorCategory, Option<String>) {
    if result.ok && !result.value.str_ptr.is_null() {
        let value = unsafe { CStr::from_ptr(result.value.str_ptr) }
            .to_str()
            .unwrap()
            .to_owned();
        (true, result.error_category, Some(value))
    } else if result.ok {
        (true, result.error_category, None)
    } else {
        (false, result.error_category, Some(error_message(result)))
    }
}

#[test]
fn parse_batch_equals_n_singles() {
    let id = cstr(names::CONTACT_EMAIL);
    let inputs = ["Foo@Bar.com", "not-an-email", "X@Y.io", ""];
    let owned: Vec<CString> = inputs.iter().map(|s| cstr(s)).collect();
    let ptrs: Vec<*const c_char> = owned.iter().map(|c| c.as_ptr()).collect();

    let array = unsafe { scalar_parse_batch(id.as_ptr(), ptrs.as_ptr(), ptrs.len()) };
    assert_eq!(array.len, inputs.len());
    let batch = unsafe { slice::from_raw_parts(array.ptr, array.len) };

    for (i, input) in inputs.iter().enumerate() {
        let single = unsafe { scalar_parse(id.as_ptr(), cstr(input).as_ptr()) };
        assert_eq!(
            snapshot(&batch[i]),
            snapshot(&single),
            "element {i} ({input})"
        );
        unsafe { scalar_result_free(single) };
    }
    unsafe { scalar_result_array_free(array) };
}

#[test]
fn empty_batch_is_null_and_frees() {
    let array = unsafe { scalar_parse_batch(cstr(names::CONTACT_EMAIL).as_ptr(), ptr::null(), 0) };
    assert!(array.ptr.is_null());
    assert_eq!(array.len, 0);
    unsafe { scalar_result_array_free(array) };
}

// Regression: the batch array pointer must stay valid for reads through
// `array.ptr` after `run_batch` returns (the old `as_mut_ptr` + `mem::forget`
// idiom was UB under Stacked Borrows, caught by miri).
#[test]
fn batch_pointer_is_valid_for_reads_after_return() {
    let id = cstr(names::CONTACT_EMAIL);
    let owned: Vec<CString> = ["a@b.com", "bad", "c@d.io"]
        .iter()
        .map(|s| cstr(s))
        .collect();
    let ptrs: Vec<*const c_char> = owned.iter().map(|c| c.as_ptr()).collect();

    let array = unsafe { scalar_parse_batch(id.as_ptr(), ptrs.as_ptr(), ptrs.len()) };
    assert_eq!(array.len, 3);
    assert!(!array.ptr.is_null());

    let batch = unsafe { slice::from_raw_parts(array.ptr, array.len) };
    assert!(batch[0].ok);
    let first = unsafe { CStr::from_ptr(batch[0].value.str_ptr) }
        .to_str()
        .unwrap();
    assert_eq!(first, "a@b.com");
    assert!(!batch[1].ok);
    assert!(batch[2].ok);

    unsafe { scalar_result_array_free(array) };
}

#[test]
fn coerce_lenient_trims_a_money_string_and_frees() {
    // Finance.Money is an Int scalar: a padded numeric string coerces to the
    // bare integer, encoded as a JSON document ("12345").
    let id = cstr(names::FINANCE_MONEY);
    let input = cstr("\" 12345 \"");
    let result = unsafe { scalar_coerce_lenient(id.as_ptr(), input.as_ptr()) };
    assert!(result.ok, "money string should coerce");
    assert_eq!(result.value.kind, ValueKind::Str);
    let got = unsafe { CStr::from_ptr(result.value.str_ptr) }
        .to_str()
        .unwrap();
    assert_eq!(got, "12345");
    unsafe { scalar_result_free(result) };
}

#[test]
fn coerce_lenient_keeps_a_generic_json_string_and_reads_object_text() {
    // The value comes back as Generic.JSON's canonical text, encoded as a
    // JSON document. A plain string stays a quoted JSON string; a string
    // holding an object's JSON text is that object.
    let id = cstr(names::GENERIC_JSON);
    for (input, expected) in [
        (r#""Draft""#, r#""\"Draft\"""#),
        (r#""{\"a\": 1}""#, r#""{\"a\":1}""#),
    ] {
        let result = unsafe { scalar_coerce_lenient(id.as_ptr(), cstr(input).as_ptr()) };
        assert!(result.ok, "{input} should coerce");
        let got = unsafe { CStr::from_ptr(result.value.str_ptr) }
            .to_str()
            .unwrap()
            .to_string();
        unsafe { scalar_result_free(result) };
        assert_eq!(got, expected, "{input}");
    }
}

#[test]
fn coerce_lenient_reports_a_bad_date_as_error() {
    let id = cstr(names::TEMPORAL_DATE);
    let input = cstr("\"not-a-date\"");
    let result = unsafe { scalar_coerce_lenient(id.as_ptr(), input.as_ptr()) };
    assert!(!result.ok, "an unparseable date should fail");
    assert!(result.value.str_ptr.is_null());
    assert!(!result.error.is_null());
    unsafe { scalar_result_free(result) };
}

#[test]
fn coerce_lenient_null_passthrough_is_a_null_value() {
    let id = cstr(names::FINANCE_MONEY);
    let input = cstr("null");
    let result = unsafe { scalar_coerce_lenient(id.as_ptr(), input.as_ptr()) };
    assert!(result.ok, "a JSON null passes through cleanly");
    let got = unsafe { CStr::from_ptr(result.value.str_ptr) }
        .to_str()
        .unwrap();
    assert_eq!(got, "null");
    unsafe { scalar_result_free(result) };
}

#[test]
fn coerce_lenient_invalid_json_is_clean_error() {
    let id = cstr(names::FINANCE_MONEY);
    let result = unsafe { scalar_coerce_lenient(id.as_ptr(), cstr("{not json").as_ptr()) };
    assert!(!result.ok);
    assert_eq!(result.error_category, ErrorCategory::Parse);
    assert_eq!(error_message(&result), "parse: invalid json");
    unsafe { scalar_result_free(result) };
}

#[test]
fn coerce_lenient_unknown_name_is_clean_error() {
    let result = unsafe { scalar_coerce_lenient(cstr("No.Such").as_ptr(), cstr("123").as_ptr()) };
    assert!(!result.ok);
    assert_eq!(error_message(&result), "parse: unknown scalar \"No.Such\"");
    unsafe { scalar_result_free(result) };
}

/// A batch over an unknown name fails every element with the single-call
/// error, and each element owns its message (freed once, by the array free).
#[test]
fn batch_over_unknown_name_fails_every_element() {
    let owned: Vec<CString> = ["a@b.com", "bad"].iter().map(|s| cstr(s)).collect();
    let ptrs: Vec<*const c_char> = owned.iter().map(|c| c.as_ptr()).collect();
    let name = cstr("No.Such");
    let array = unsafe { scalar_validate_batch(name.as_ptr(), ptrs.as_ptr(), ptrs.len()) };
    assert_eq!(array.len, 2);
    let batch = unsafe { slice::from_raw_parts(array.ptr, array.len) };
    for result in batch {
        assert!(!result.ok);
        assert_eq!(error_message(result), "parse: unknown scalar \"No.Such\"");
    }
    assert_ne!(
        batch[0].error, batch[1].error,
        "each element owns its message"
    );
    unsafe { scalar_result_array_free(array) };
}

// No built-in has a magnitude or parts: both entry points refuse a valid value
// with the core's `Custom` error, and an unknown name as every hook does.
#[test]
fn magnitude_and_parts_refuse_for_a_builtin() {
    type Entry = unsafe extern "C" fn(*const c_char, *const c_char) -> ScalarResult;
    let entries: [(Entry, &str); 2] = [
        (scalar_magnitude, "custom: the scalar has no magnitude"),
        (scalar_parts, "custom: the scalar has no parts"),
    ];
    let email = cstr(names::CONTACT_EMAIL);
    let input = cstr("a@b.co");
    for (entry, message) in entries {
        let result = unsafe { entry(email.as_ptr(), input.as_ptr()) };
        assert!(!result.ok);
        assert_eq!(result.error_category, ErrorCategory::Custom);
        assert!(result.value.str_ptr.is_null());
        assert_eq!(error_message(&result), message);
        unsafe { scalar_result_free(result) };

        let unknown = unsafe { entry(cstr("No.Such").as_ptr(), input.as_ptr()) };
        assert!(!unknown.ok);
        assert_eq!(unknown.error_category, ErrorCategory::Parse);
        assert_eq!(error_message(&unknown), "parse: unknown scalar \"No.Such\"");
        unsafe { scalar_result_free(unknown) };

        let null_input = unsafe { entry(email.as_ptr(), ptr::null()) };
        assert!(!null_input.ok);
        assert_eq!(null_input.error_category, ErrorCategory::Parse);
        unsafe { scalar_result_free(null_input) };
    }
}

/// A registry of the built-ins plus `Acme.Mass`, a scalar with a magnitude
/// and parts: digits then `g` or `kg`. No built-in has either, so the scalar
/// comes from an inline extension, as a downstream's would.
fn registry_with_a_mass_scalar() -> Registry {
    use superscalar::{
        ErrorKind, Extension, PrimitiveKind, Scalar, ScalarDef, ScalarError, ScalarHooks, ScalarTag,
    };

    static DEFS: [ScalarDef; 1] = [ScalarDef {
        namespace: "Acme",
        canonical: "Acme.Mass",
        primitive: PrimitiveKind::String,
        sql_type: "TEXT",
        metadata_primitive: "String",
        json_schema_type: "string",
        tag: ScalarTag::CustomLogic,
        pattern: None,
        min_length: None,
        max_length: None,
        minimum: None,
        maximum: None,
        case_insensitive: false,
        reserved_words: &[],
        examples: &[],
        description: "",
        type_mappings: &[],
        file_upload: None,
        image_constraints: None,
        docstring: "",
        alias_of: None,
        schema_primitive_override: None,
        schema_omit: false,
        format: None,
        reserved_words_case_insensitive: false,
        reserved_words_match_partial: false,
        comparability_class: None,
        hooks: ScalarHooks::NONE,
        metadata_omit: false,
        large_text: false,
    }];

    struct Mass;
    impl Mass {
        fn grams(input: &str) -> Result<u64, ScalarError> {
            let (digits, scale) = match input.strip_suffix("kg") {
                Some(digits) => (digits, 1000),
                None => (input.strip_suffix('g').unwrap_or(""), 1),
            };
            digits
                .parse::<u64>()
                .map(|amount| amount * scale)
                .map_err(|_| ScalarError::new(ErrorKind::Pattern, "a mass is digits then g or kg"))
        }
    }
    impl Scalar for Mass {
        fn parse(&self, registry: &Registry, input: &str) -> Result<String, ScalarError> {
            self.validate(registry, input).map(|()| input.to_string())
        }
        fn normalize(&self, registry: &Registry, input: &str) -> Result<String, ScalarError> {
            self.parse(registry, input)
        }
        fn validate(&self, _registry: &Registry, input: &str) -> Result<(), ScalarError> {
            Self::grams(input).map(|_| ())
        }
        fn magnitude(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
            Self::grams(input).map(|grams| grams.to_string())
        }
        fn parts(&self, _registry: &Registry, input: &str) -> Result<String, ScalarError> {
            Self::grams(input).map(|grams| format!("{{\"grams\":{grams}}}"))
        }
    }

    struct Acme;
    impl Extension for Acme {
        fn name(&self) -> &'static str {
            "acme"
        }
        fn defs(&self) -> &'static [ScalarDef] {
            &DEFS
        }
        fn impls(&self) -> Vec<(&'static str, Box<dyn Scalar>)> {
            vec![("Acme.Mass", Box::new(Mass))]
        }
    }
    Registry::assemble(&[&Acme])
}

// The two hooks carry a scalar's own answer and its own error across the
// boundary, over the registry a downstream assembles. Not run under miri: a
// second registry assembly compiles every declared pattern again, which
// doubles the interpreter's run, and the unsafe path here (`run`, the string
// result, `free_result`) is the one the parse tests already prove.
#[test]
#[cfg_attr(
    miri,
    ignore = "assembles a second registry; the unsafe path is covered by the parse tests"
)]
fn magnitude_and_parts_return_an_extension_scalars_answer() {
    let registry = registry_with_a_mass_scalar();
    let mass = cstr("Acme.Mass");
    for (hook, expected) in [(Hook::Magnitude, "2000"), (Hook::Parts, "{\"grams\":2000}")] {
        let result = unsafe { run(&registry, mass.as_ptr(), cstr("2kg").as_ptr(), hook) };
        assert!(result.ok);
        assert_eq!(result.value.kind, ValueKind::Str);
        let got = unsafe { CStr::from_ptr(result.value.str_ptr) }
            .to_str()
            .expect("the answer is UTF-8")
            .to_owned();
        assert_eq!(got, expected);
        assert_eq!(result.value.str_len, expected.len());
        unsafe { free_result(result) };

        let refused = unsafe { run(&registry, mass.as_ptr(), cstr("two kg").as_ptr(), hook) };
        assert!(!refused.ok);
        assert_eq!(refused.error_category, ErrorCategory::Pattern);
        unsafe { free_result(refused) };
    }
}
