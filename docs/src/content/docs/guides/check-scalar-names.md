---
title: Check scalar names
description: Find scalar names the registry does not have, in any file, fast enough to run after every edit.
sidebar:
  order: 4
---

Compilers and type checkers do not look inside strings. Code that says
`"Finance.CurrencyCode"` builds, and then fails when it runs or falls through
to a default case, because the scalar is `Finance.Currency`.
`superscalar check` reads your files and reports each scalar name the
registry does not have:

```
$ superscalar check
src/seed.ts:238: unknown scalar Finance.CurrencyCode; Finance has Currency, ExchangeRate, MicroUSD, Money, Percentage, SignedMoney, SignedPercentage
src/seed.ts:241: unknown scalar Text.Slug; Text has Markdown, Regex, Sql, Utf16Offset, Utf8ByteOffset; see also Identity.Slug
```

The command exits 1 if it reports anything. Each line lists the names to
choose from, so a coding agent can fix the mistake without looking anything
up.

## Run it

Install the CLI from the repository; nothing is on crates.io yet:

```
cargo install --locked --git https://github.com/parable-work/superscalar superscalar-codegen
```

The CLI knows the names of the version it was built from. If your project
uses an older version of the library, add `--rev` or `--tag` to install that
one; a newer CLI accepts names your version does not have.

`superscalar check` reads every text file under the working directory that
`.gitignore` does not match. Name files or folders to read only those:

```
superscalar check src/seed.ts
```

One file takes about 10 ms, so run it after every edit and the agent sees a
wrong name at once. In Claude Code that is a hook in `.claude/settings.json`;
exit code 2 is what shows the report to the agent:

```json
{
  "hooks": {
    "PostToolUse": [
      {
        "matcher": "Edit|Write",
        "hooks": [
          {
            "type": "command",
            "command": "file=$(jq -r .tool_input.file_path) && superscalar check \"$file\" || exit 2"
          }
        ]
      }
    ]
  }
}
```

Run it over the whole project before a commit and in CI. A repository of
40,000 files takes about half a second.

The check corrects a wrong name. To have an agent reach for a scalar in the
first place, add the lines in
[telling an agent to use it](/superscalar/concepts/data-components/#telling-an-agent-to-use-it)
to your project's `AGENTS.md`.

## What counts as a name

A name is a registered namespace, a dot and a capitalized word. The check
looks at it in two places:

- In any file, when it fills a quoted string: `"Contact.Email"`, with single
  or double quotes or backticks.
- In YAML and Markdown, also as a word without quotes: `type: Contact.Email`.

In code it does not report a name inside a longer string, such as
`"Contact.EmailAddress[]"`. It never reports a name whose namespace is not
registered, such as `"System.SemVer"`.

## Allow a name or skip a path

The `[check]` section of `superscalar.toml` lists what to leave alone:

```toml
[check]
# Not scalars: the JavaScript Temporal API uses the same namespace.
allow = ["Temporal.Instant", "Temporal.PlainDate"]
# Files that make names up, in .gitignore syntax, relative to this file.
exclude = ["testdata/"]
```

The check uses the nearest `superscalar.toml` that has this section, from the
working directory upward. If you do not run codegen, the file needs no other
section.

## Check an extension's names

The CLI knows only the built-in scalars, so in a project with an
[extension](/superscalar/guides/build-an-extension/) it would report the
names you added to a built-in namespace and miss mistakes in your own. Call
the library from your xtask instead, with your definitions:

```rust
use std::path::PathBuf;
use std::process::ExitCode;
use superscalar_codegen::{check, CheckConfig};

fn check_names(paths: &[PathBuf]) -> ExitCode {
    let dir = std::env::current_dir().expect("a working directory");
    let config = CheckConfig::find(&dir).expect("superscalar.toml loads");
    let report = check::run(acme_scalars::definitions(), &config, paths).expect("check runs");
    for finding in &report.findings {
        eprintln!("{finding}");
    }
    if report.findings.is_empty() { ExitCode::SUCCESS } else { ExitCode::FAILURE }
}
```
