//! `superscalar check`: finds scalar names in a project's files that the
//! registry does not have. Inside a string a wrong name such as
//! `"Text.Slug"` passes every compiler and type checker, and fails at run
//! time or not at all.
//!
//! A name is a registered namespace, a dot and a capitalized word. It counts
//! when it is a whole quoted string, in any text file, and as a bare word in
//! YAML and Markdown, where scalars are written without quotes. Bare words in
//! code are left to the compiler. A namespace the registry does not have is
//! never looked at, so `"System.SemVer"` goes unreported.

use crate::config::CheckConfig;
use aho_corasick::{AhoCorasick, MatchKind};
use ignore::gitignore::{Gitignore, GitignoreBuilder};
use ignore::{DirEntry, WalkBuilder, WalkState};
use std::collections::BTreeMap;
use std::fmt;
use std::fs::File;
use std::io::{self, Read};
use std::path::{Path, PathBuf};
use std::sync::Mutex;
use superscalar::Definitions;

#[derive(Debug)]
pub enum CheckError {
    Read { path: PathBuf, source: io::Error },
    Walk { message: String },
    Exclude { pattern: String, message: String },
}

impl fmt::Display for CheckError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            CheckError::Read { path, source } => {
                write!(f, "could not read {}: {source}", path.display())
            }
            CheckError::Walk { message } => f.write_str(message),
            CheckError::Exclude { pattern, message } => {
                write!(f, "bad exclude pattern {pattern:?}: {message}")
            }
        }
    }
}

impl std::error::Error for CheckError {}

/// One unknown name. Its `Display` is a whole report line: the place, the
/// name, and the registered names to choose from.
#[derive(Debug, Clone, PartialEq, Eq, PartialOrd, Ord)]
pub struct Finding {
    /// Relative to the working directory when inside it, else absolute.
    pub path: PathBuf,
    pub line: usize,
    pub name: String,
    pub hint: String,
}

impl fmt::Display for Finding {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(
            f,
            "{}:{}: unknown scalar {}; {}",
            self.path.display(),
            self.line,
            self.name,
            self.hint
        )
    }
}

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct Report {
    /// Text files read.
    pub files: usize,
    /// Sorted by path and line.
    pub findings: Vec<Finding>,
}

/// Check every text file under `paths` (the working directory when empty).
/// Files that `.gitignore` or `config.exclude` match are skipped, except that
/// a file named in `paths` is read even when `.gitignore` matches it.
pub fn run(
    definitions: &Definitions,
    config: &CheckConfig,
    paths: &[PathBuf],
) -> Result<Report, CheckError> {
    let names = Names::new(definitions, &config.allow);
    let exclude = Exclude::new(config)?;
    let working_dir = canonical(Path::new("."))?;

    let mut roots = Vec::new();
    for path in paths {
        roots.push(canonical(path)?);
    }
    if paths.is_empty() {
        roots.push(working_dir.clone());
    }
    roots.retain(|root| !exclude.matches(root, root.is_dir()));
    let Some((first, rest)) = roots.split_first() else {
        return Ok(Report::default());
    };

    let mut walk = WalkBuilder::new(first);
    for root in rest {
        walk.add(root);
    }
    // Most of the time goes to opening files, where more threads only wait for
    // each other: on macOS, 12 took three times as long as 4.
    let cores = std::thread::available_parallelism().map_or(1, |cores| cores.get());
    walk.threads(cores.min(4));
    // Hidden files count: agent instructions live in folders like `.claude`.
    walk.hidden(false).ignore(false).filter_entry(move |entry| {
        let is_dir = entry.file_type().is_some_and(|kind| kind.is_dir());
        entry.file_name() != ".git" && !exclude.matches(entry.path(), is_dir)
    });

    let report = Mutex::new(Report::default());
    let error = Mutex::new(None);
    walk.build_parallel().run(|| {
        let mut text = Vec::new();
        let (names, working_dir, report, error) = (&names, &working_dir, &report, &error);
        Box::new(
            move |entry| match check_entry(names, entry, working_dir, &mut text) {
                Ok(None) => WalkState::Continue,
                Ok(Some(findings)) => {
                    let mut report = report.lock().expect("no worker panicked");
                    report.files += 1;
                    report.findings.extend(findings);
                    WalkState::Continue
                }
                Err(err) => {
                    *error.lock().expect("no worker panicked") = Some(err);
                    WalkState::Quit
                }
            },
        )
    });
    if let Some(err) = error.into_inner().expect("no worker panicked") {
        return Err(err);
    }

    let mut report = report.into_inner().expect("no worker panicked");
    report.findings.sort();
    report.findings.dedup();
    Ok(report)
}

/// The unknown names in one entry of the walk, or `None` when it is not a
/// text file or was deleted since its folder was listed.
fn check_entry(
    names: &Names,
    entry: Result<DirEntry, ignore::Error>,
    working_dir: &Path,
    text: &mut Vec<u8>,
) -> Result<Option<Vec<Finding>>, CheckError> {
    let entry = match entry {
        Ok(entry) => entry,
        Err(err) if is_not_found(err.io_error()) => return Ok(None),
        Err(err) => {
            return Err(CheckError::Walk {
                message: err.to_string(),
            })
        }
    };
    if !entry.file_type().is_some_and(|kind| kind.is_file()) {
        return Ok(None);
    }
    let path = entry.path();
    match read_text(path, text) {
        Ok(true) => {}
        Ok(false) => return Ok(None),
        Err(err) if is_not_found(Some(&err)) => return Ok(None),
        Err(source) => {
            return Err(CheckError::Read {
                path: path.to_path_buf(),
                source,
            })
        }
    }

    let extension = path.extension().and_then(|extension| extension.to_str());
    let bare_words = matches!(extension, Some("yaml" | "yml" | "md" | "mdx"));
    let mut line = 1;
    let mut counted = 0;
    let findings = names.unknown(text, bare_words).map(|(start, name)| {
        line += text[counted..start].iter().filter(|b| **b == b'\n').count();
        counted = start;
        Finding {
            path: path.strip_prefix(working_dir).unwrap_or(path).to_path_buf(),
            line,
            name: name.to_string(),
            hint: names.hint(name),
        }
    });
    Ok(Some(findings.collect()))
}

/// Read `path` into `text`. False for a binary file, told the way git does:
/// a zero byte near the start.
fn read_text(path: &Path, text: &mut Vec<u8>) -> io::Result<bool> {
    const START: u64 = 8000;
    text.clear();
    let mut file = File::open(path)?;
    file.by_ref().take(START).read_to_end(text)?;
    if text.contains(&0) {
        return Ok(false);
    }
    if text.len() as u64 == START {
        file.read_to_end(text)?;
    }
    Ok(true)
}

fn is_not_found(err: Option<&io::Error>) -> bool {
    err.is_some_and(|err| err.kind() == io::ErrorKind::NotFound)
}

fn canonical(path: &Path) -> Result<PathBuf, CheckError> {
    path.canonicalize().map_err(|source| CheckError::Read {
        path: path.to_path_buf(),
        source,
    })
}

/// `[check].exclude`, compiled.
struct Exclude {
    root: PathBuf,
    patterns: Gitignore,
}

impl Exclude {
    fn new(config: &CheckConfig) -> Result<Exclude, CheckError> {
        // An empty root means the working directory.
        let root = canonical(&Path::new(".").join(&config.root))?;
        let mut builder = GitignoreBuilder::new(&root);
        for pattern in &config.exclude {
            let bad = |err: ignore::Error| CheckError::Exclude {
                pattern: pattern.clone(),
                message: err.to_string(),
            };
            builder.add_line(None, pattern).map_err(bad)?;
        }
        let patterns = builder.build().map_err(|err| CheckError::Exclude {
            pattern: config.exclude.join(", "),
            message: err.to_string(),
        })?;
        Ok(Exclude { root, patterns })
    }

    fn matches(&self, path: &Path, is_dir: bool) -> bool {
        // The matcher panics on a path outside its root.
        path.starts_with(&self.root)
            && self
                .patterns
                .matched_path_or_any_parents(path, is_dir)
                .is_ignore()
    }
}

struct Names<'a> {
    definitions: &'a Definitions,
    allow: &'a [String],
    /// Registered names by namespace, both sorted.
    registered: BTreeMap<&'static str, Vec<&'static str>>,
    /// Finds `Contact.` for every registered namespace.
    namespaces: AhoCorasick,
}

impl<'a> Names<'a> {
    fn new(definitions: &'a Definitions, allow: &'a [String]) -> Names<'a> {
        let mut registered: BTreeMap<&str, Vec<&str>> = BTreeMap::new();
        for (namespace, word) in definitions.names().filter_map(|name| name.split_once('.')) {
            registered.entry(namespace).or_default().push(word);
        }
        let prefixes = registered.keys().map(|namespace| format!("{namespace}."));
        Names {
            definitions,
            allow,
            namespaces: AhoCorasick::builder()
                // The kind its vectorized search supports.
                .match_kind(MatchKind::LeftmostFirst)
                .build(prefixes)
                .expect("a registry's namespaces fit one automaton"),
            registered,
        }
    }

    /// Every unknown name in `text` with the offset it starts at.
    fn unknown<'t>(
        &'t self,
        text: &'t [u8],
        bare_words: bool,
    ) -> impl Iterator<Item = (usize, &'t str)> + 't {
        self.namespaces.find_iter(text).filter_map(move |found| {
            let word = &text[found.end()..];
            if !word.first()?.is_ascii_uppercase() {
                return None;
            }
            let word_len = word
                .iter()
                .take_while(|b| b.is_ascii_alphanumeric())
                .count();
            let before = text[..found.start()].last().copied();
            let after = &word[word_len..];
            if !is_quoted(before, after) && !(bare_words && is_bare_word(before, after)) {
                return None;
            }
            let name = std::str::from_utf8(&text[found.start()..found.end() + word_len]).ok()?;
            (!self.is_known(name)).then_some((found.start(), name))
        })
    }

    fn is_known(&self, name: &str) -> bool {
        self.definitions.def(name).is_some() || self.allow.iter().any(|allowed| allowed == name)
    }

    /// The names of the unknown name's namespace, then any other namespace
    /// that has the same word: `Text.Slug` is `Identity.Slug`.
    fn hint(&self, name: &str) -> String {
        let (namespace, word) = name.split_once('.').unwrap_or((name, ""));
        let mut hint = format!("{namespace} has {}", self.registered[namespace].join(", "));
        let elsewhere: Vec<String> = self
            .registered
            .iter()
            .filter(|(other, _)| **other != namespace)
            .flat_map(|(other, words)| words.iter().map(move |w| (other, w)))
            .filter(|(_, other_word)| other_word.eq_ignore_ascii_case(word))
            .map(|(other, other_word)| format!("{other}.{other_word}"))
            .collect();
        if !elsewhere.is_empty() {
            hint.push_str("; see also ");
            hint.push_str(&elsewhere.join(", "));
        }
        hint
    }
}

/// The name fills a quoted string: `"Contact.Email"`, or the same string
/// escaped inside another one.
fn is_quoted(before: Option<u8>, after: &[u8]) -> bool {
    let close = after.iter().find(|b| **b != b'\\').copied();
    matches!(before, Some(b'"' | b'\'' | b'`')) && close == before
}

/// The name is not part of a path, a longer dotted name or a call.
fn is_bare_word(before: Option<u8>, after: &[u8]) -> bool {
    let joins = |b: &u8| b.is_ascii_alphanumeric() || matches!(b, b'_' | b'-' | b'/');
    let starts = before.is_none_or(|b| !joins(&b) && !matches!(b, b'.' | b'$' | b'@' | b'#'));
    let ends = match after {
        [b'.', next, ..] => !joins(next),
        [next, ..] => !joins(next) && *next != b'(',
        [] => true,
    };
    starts && ends
}
