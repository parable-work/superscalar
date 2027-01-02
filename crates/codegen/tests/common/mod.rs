//! Shared fixtures: the checked-in `superscalar.toml`, a `Context` over the
//! built-in registry, rendering by emitter name, and an extension's defs.

#![allow(dead_code)]

use std::path::{Path, PathBuf};
use superscalar::{PrimitiveKind, Registry, ScalarDef, ScalarHooks, ScalarTag};
use superscalar_codegen::{builtin_emitters, Config, Context, Emitter};

pub fn config_path() -> PathBuf {
    Path::new(env!("CARGO_MANIFEST_DIR"))
        .parent()
        .and_then(Path::parent)
        .expect("workspace root")
        .join("superscalar.toml")
}

pub fn config() -> Config {
    Config::load(&config_path()).expect("load superscalar.toml")
}

pub fn context(config: &Config) -> Context<'_> {
    Context::new(Registry::builtin(), config)
}

pub fn all_emitters() -> Vec<Box<dyn Emitter>> {
    builtin_emitters()
}

pub fn emitter(name: &str) -> Box<dyn Emitter> {
    all_emitters()
        .into_iter()
        .find(|emitter| emitter.name() == name)
        .unwrap_or_else(|| panic!("no emitter named {name}"))
}

/// The rendered (not postprocessed) text of one emitter.
pub fn rendered(ctx: &Context, name: &str) -> String {
    emitter(name)
        .render(ctx)
        .unwrap_or_else(|err| panic!("render {name}: {err}"))
}

const fn acme_def(canonical: &'static str, description: &'static str) -> ScalarDef {
    ScalarDef {
        namespace: "Acme",
        canonical,
        primitive: PrimitiveKind::String,
        sql_type: "TEXT",
        metadata_primitive: "String",
        json_schema_type: "string",
        tag: ScalarTag::PatternOnly,
        pattern: Some("^[a-z]+$"),
        min_length: None,
        max_length: None,
        minimum: None,
        maximum: None,
        case_insensitive: false,
        reserved_words: &[],
        examples: &["widget"],
        description,
        type_mappings: &[
            ("typescript", "string"),
            ("python", "str"),
            ("go", "string"),
        ],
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
    }
}

pub static ACME_DEFS: [ScalarDef; 2] = [
    acme_def("Acme.Widget", "A widget name"),
    acme_def("Acme.Undescribed", ""),
];
