//! `check` finds scalar names the registry does not have: which text counts
//! as a name, what a finding says, which files are read, that an extension's
//! own names are checked like the built-in ones, and the command around it.

mod common;

use std::fs;
use std::path::PathBuf;
use std::process::Command;
use superscalar::Definitions;
use superscalar_codegen::{check, CheckConfig};

/// The built-in names plus `Acme.Undescribed` and `Acme.Widget`. The tests
/// misspell Acme names, so a new built-in scalar changes no expected text.
fn definitions() -> Definitions {
    Definitions::assemble(&[("acme", &common::ACME_DEFS)])
}

/// A project in a temporary folder, removed when dropped.
struct Project(PathBuf);

impl Project {
    fn new(name: &str) -> Project {
        let dir = std::env::temp_dir().join(format!("scalar-check-{name}-{}", std::process::id()));
        fs::create_dir_all(&dir).expect("create project");
        Project(dir.canonicalize().expect("canonical project path"))
    }

    fn write(&self, path: &str, text: impl AsRef<[u8]>) {
        let path = self.0.join(path);
        fs::create_dir_all(path.parent().expect("parent")).expect("create folder");
        fs::write(path, text).expect("write file");
    }

    fn config(&self) -> CheckConfig {
        CheckConfig::find(&self.0).expect("config")
    }

    fn check(&self, paths: &[&str]) -> check::Report {
        let paths: Vec<PathBuf> = paths.iter().map(|path| self.0.join(path)).collect();
        check::run(&definitions(), &self.config(), &paths).expect("check")
    }

    /// The report lines for the whole project, paths relative to it.
    fn findings(&self) -> Vec<String> {
        let root = format!("{}/", self.0.display());
        let report = self.check(&[""]);
        let lines = report.findings.iter().map(ToString::to_string);
        lines.map(|line| line.replace(&root, "")).collect()
    }
}

impl Drop for Project {
    fn drop(&mut self) {
        let _ = fs::remove_dir_all(&self.0);
    }
}

/// Whether a file called `path` that holds `text` has the one unknown name
/// every case below uses.
fn is_found(project: &Project, path: &str, text: &str) -> bool {
    project.write(path, text);
    let findings = project.findings();
    fs::remove_file(project.0.join(path)).expect("remove file");
    assert!(findings.len() <= 1, "{findings:?}");
    findings.iter().any(|line| line.contains(" Acme.Gadget;"))
}

#[test]
fn a_finding_names_the_place_and_the_registered_choices() {
    let project = Project::new("finding");
    project.write(
        "src/seed.ts",
        "const a = \"Acme.Widget\";\nconst b = [\"Acme.Gadget\",\n  'Acme.Email'];\n",
    );
    assert_eq!(
        project.findings(),
        [
            "src/seed.ts:2: unknown scalar Acme.Gadget; Acme has Undescribed, Widget",
            "src/seed.ts:3: unknown scalar Acme.Email; \
             Acme has Undescribed, Widget; see also Contact.Email",
        ]
    );
}

#[test]
fn a_whole_quoted_string_counts_in_any_file() {
    let project = Project::new("quoted");
    for path in ["a.rs", "a.sql", "Makefile", "a.md"] {
        for text in [
            "\"Acme.Gadget\"",
            "'Acme.Gadget'",
            "`Acme.Gadget`",
            r#""{\"scalar\": \"Acme.Gadget\"}""#,
        ] {
            assert!(is_found(&project, path, text), "{path}: {text}");
        }
    }
    for text in [
        "Acme.Gadget",
        "\"Acme.Gadget[]\"",
        "\"a Acme.Gadget\"",
        "\"Acme.Gadget.Max\"",
        "\"Acme.gadget\"",
        "\"RichAcme.Gadget\"",
        "\"System.Gadget\"",
        "\"Acme.Gadget'",
        "\"Acme.Gadget",
    ] {
        assert!(!is_found(&project, "a.rs", text), "{text}");
    }
}

#[test]
fn a_bare_word_counts_in_yaml_and_markdown() {
    let project = Project::new("bare");
    for path in ["a.yaml", "a.yml", "a.md", "a.mdx"] {
        for text in [
            "Acme.Gadget",
            "type: Acme.Gadget\n",
            "typeRef: { name: Acme.Gadget, isArray: true }",
            "Acme.Gadget:\n",
            "| Acme.Gadget | a gadget |",
            "Use a Acme.Gadget.\n",
            "`Acme.Gadget[]`",
        ] {
            assert!(is_found(&project, path, text), "{path}: {text}");
        }
        for text in [
            "scalars/Acme.Gadget",
            "Acme.Gadget.md",
            "Acme.Gadget(value)",
            "my.Acme.Gadget",
            "Acme.Gadget-like",
            "Acme.Gadget_max",
        ] {
            assert!(!is_found(&project, path, text), "{path}: {text}");
        }
    }
}

#[test]
fn a_namespace_the_registry_does_not_have_is_left_alone() {
    let project = Project::new("namespace");
    project.write("a.go", "\"Acme.Gadget\" \"Contact.Email\"");
    assert_eq!(project.findings().len(), 1);

    let paths = std::slice::from_ref(&project.0);
    let report = check::run(Definitions::builtin(), &project.config(), paths).expect("check");
    assert_eq!((report.files, report.findings), (1, vec![]));
}

#[test]
fn allowed_names_and_excluded_paths_are_not_reported() {
    let project = Project::new("config");
    project.write(
        "superscalar.toml",
        "[check]\nallow = [\"Acme.Gizmo\"]\nexclude = [\"testdata/\", \"/old.md\"]\n",
    );
    for path in ["a.ts", "pkg/testdata/a.ts", "old.md", "docs/old.md"] {
        project.write(path, "\"Acme.Gizmo\" \"Acme.Gadget\"");
    }
    let hint = "unknown scalar Acme.Gadget; Acme has Undescribed, Widget";
    assert_eq!(
        project.findings(),
        [format!("a.ts:1: {hint}"), format!("docs/old.md:1: {hint}")]
    );

    // A hook names one file at a time, so an excluded one stays excluded.
    let report = project.check(&["pkg/testdata/a.ts"]);
    assert_eq!(report, check::Report::default());
}

#[test]
fn the_files_git_would_see_are_read() {
    let project = Project::new("walk");
    let unknown = "\"Acme.Gadget\"";
    project.write(".git/HEAD", unknown);
    project.write(".gitignore", "dist/\n.claude/worktrees/**\n");
    project.write("dist/a.js", unknown);
    project.write(".claude/skills/a.md", unknown);
    project.write("image.png", format!("\0{unknown}"));
    // Longer than the part read to tell text from binary.
    project.write("long.ts", format!("{}{unknown}", "\n".repeat(9000)));

    let report = project.check(&[""]);
    let found = report.findings.iter().map(|finding| {
        let path = finding.path.strip_prefix(&project.0).expect("in project");
        (path.to_str().expect("utf-8 path"), finding.line)
    });
    assert_eq!(
        found.collect::<Vec<_>>(),
        [(".claude/skills/a.md", 1), ("long.ts", 9001)]
    );
    assert_eq!(report.files, 3, ".gitignore and the two above");

    // A file named on purpose is read even when git ignores it, and so is a
    // checkout of its own inside an ignored folder.
    project.write(".claude/worktrees/one/.git", "gitdir: elsewhere");
    project.write(".claude/worktrees/one/src/a.ts", unknown);
    for path in ["dist/a.js", ".claude/worktrees/one"] {
        assert_eq!(project.check(&[path]).findings.len(), 1, "{path}");
    }
}

#[test]
fn a_path_or_pattern_that_cannot_be_used_is_an_error() {
    let project = Project::new("errors");
    let missing = [project.0.join("missing.ts")];
    let err = check::run(&definitions(), &project.config(), &missing).expect_err("missing");
    assert!(err.to_string().starts_with("could not read "), "{err}");

    let config = CheckConfig {
        exclude: vec!["a/{b".to_string()],
        ..project.config()
    };
    let err = check::run(&definitions(), &config, &[]).expect_err("bad pattern");
    assert!(err.to_string().contains("a/{b"), "{err}");
}

#[test]
fn the_nearest_check_section_applies() {
    let project = Project::new("nearest");
    let nested = project.0.join("libs/scalars");
    project.write("superscalar.toml", "[check]\nallow = [\"Acme.Gadget\"]\n");
    // Another tool's config: no [check] section, so the search goes on.
    project.write(
        "libs/scalars/superscalar.toml",
        "[package]\nname = \"scalars\"\n",
    );
    let found = CheckConfig::find(&nested).expect("config");
    assert_eq!(found.allow, ["Acme.Gadget"]);
    assert_eq!(found.root, project.0);

    project.write("superscalar.toml", "[check]\nalow = []\n");
    let err = CheckConfig::find(&nested).expect_err("unknown key");
    assert!(err.to_string().contains("alow"), "{err}");

    // Codegen reads the same file and accepts the section.
    let config = common::config();
    assert_eq!(config.check.expect("[check]").root, config.root);
}

#[test]
fn the_command_prints_findings_and_fails() {
    let project = Project::new("command");
    let check = |args: &[&str]| {
        let output = Command::new(env!("CARGO_BIN_EXE_superscalar"))
            .arg("check")
            .args(args)
            .current_dir(&project.0)
            .output()
            .expect("run superscalar");
        let text = |bytes| String::from_utf8(bytes).expect("utf-8 output");
        (
            output.status.code(),
            text(output.stdout),
            text(output.stderr),
        )
    };

    project.write("src/a.ts", "\"Identity.Slug\"");
    let clean = "check: 1 file, no unknown scalar names\n";
    assert_eq!(check(&[]), (Some(0), clean.to_string(), String::new()));

    project.write("src/b.ts", "\"Contact.Nope\"");
    for args in [&[][..], &["src/a.ts", "src/b.ts"]] {
        let (code, stdout, stderr) = check(args);
        assert_eq!((code, stdout.as_str()), (Some(1), ""));
        let line = "src/b.ts:1: unknown scalar Contact.Nope; Contact has ";
        assert!(stderr.starts_with(line), "{stderr}");
        assert_eq!(stderr.lines().count(), 1, "{stderr}");
    }

    project.write("names.toml", "[check]\nallow = [\"Contact.Nope\"]\n");
    let (code, _, stderr) = check(&["--config", "names.toml"]);
    assert_eq!((code, stderr.as_str()), (Some(0), ""));
}
