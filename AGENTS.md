# Instructions for coding agents

SuperScalar is a library of named scalar types such as `Contact.Email`. Each
scalar's rules are written once, in Rust, and the Go, Python and TypeScript
bindings call that code. The canonical name, `Namespace.Name`, is a scalar's
only identity.

The first section is for using the library in another project. The second is
for changing this repository.

## Use the library in a project

Do not write a validator, a normalizer or a regular expression for a value
that has a scalar. Emails, phone numbers, IDs, dates, durations, money, URLs,
colors and many other values have one.

1. Install the `superscalar` command, once per machine:

   ```
   cargo install --locked --git https://github.com/parable-work/superscalar superscalar-codegen
   ```

2. Find the scalar. The first command lists every name with what it is for.
   The second prints one scalar's examples, bounds and type in each language.
   Do not read the whole dump; it is well over 100 KB.

   ```
   superscalar registry dump | jq -r '.scalars[] | "\(.canonical): \(.description)"'
   superscalar registry dump | jq '.scalars[] | select(.canonical == "Contact.Email")'
   ```

   `conformance/core-scalars.v2.json` in this repository has inputs that each
   scalar accepts and rejects.

3. Parse the value where it enters the program. Store and compare what `parse`
   returns, which is the canonical form, and not the input.

   | Language | Call | Rejected input |
   | --- | --- | --- |
   | Rust | `registry.scalar(names::CONTACT_EMAIL)`, then `.parse(registry, input)`, where `registry` is `Registry::builtin()` | `Err(ScalarError)` |
   | Go | `superscalar.ParseContactEmail(input)` | an `error` |
   | Python | `superscalar.parse_contact_email(input)` | raises `ValueError` |
   | TypeScript | `parseContactEmail(input)` | `null`; `parseContactEmailStrict` throws |

   Every scalar has `validate` and `normalize` functions too. In TypeScript,
   get a branded type from `parse`, never from a cast.

4. After each edit, run `superscalar check <file>` and fix the names it
   reports; it lists the right ones. Run `superscalar check` over the whole
   project before a commit.

If no scalar fits, do not make up a name and do not validate the value inline.
Add a scalar to the project's extension crate; see
`docs/src/content/docs/guides/build-an-extension.md`. If the project has no
extension crate, tell the user which value has no scalar and let them decide.

The `superscalar` command knows only the built-in scalars. A project with an
extension checks its names from its own build tool; see
`docs/src/content/docs/guides/check-scalar-names.md`.

No version is released yet. The `superscalar` packages on npm, PyPI and
crates.io are empty placeholders (0.0.0), so do not install them. In a Rust
project, run
`cargo add superscalar --git https://github.com/parable-work/superscalar`. For
the other languages, build the binding from source; see CONTRIBUTING.md.

## Change this repository

| Path | Contents |
| --- | --- |
| `crates/core/src/catalog.rs` | The name and definition of every scalar |
| `crates/core/src/scalars` | The hand-written rules of the scalars that need them |
| `crates/codegen` | The `superscalar` command: code generation, registry dump, reference pages, name check |
| `crates/ffi`, `crates/napi`, `crates/python`, `crates/wasm` | The native layer under each binding |
| `go`, `bindings/python`, `bindings/typescript` | The packages people import |
| `conformance/core-scalars.v2.json` | Inputs each scalar accepts and rejects; every binding runs them |
| `examples/acme-scalars` | A complete extension, in its own Cargo workspace |
| `docs/src/content/docs` | The docs site's pages; `docs/README.md` has the writing rules |

### Commands

`make setup` installs the pinned Rust tools and names any other tool that is
missing. While you work, run the row that matches the change. Before a pull
request, run `make bindings`, which runs all of these checks except the docs
build.

| Change | Run |
| --- | --- |
| Rust code | `make test lint` |
| A definition in `catalog.rs` | `make codegen`, then `python3 conformance/gen_core_scalars_metadata.py`, then `make test lint docs-check` |
| A code generator in `crates/codegen` | `make codegen`, then `make test lint` |
| The C ABI in `crates/ffi` | `make header c-smoke` |
| Anything a binding calls | `make go`, `make python`, `make ts` |
| The extension API | `make acme` |
| Docs | `cargo run -q -p superscalar-codegen -- check`, then `npm install && npm run build` in `docs` |

Two mistakes are easy to miss:

- `gofmt` must be on the `PATH`. Without it, `make codegen` writes the Go file
  unformatted and `make codegen-check` skips that file, so only CI fails.
- CI does not build the docs site for a pull request. Without `npm run build`,
  a broken link shows only when a release publishes the site.

### Rules

- Do not edit generated files. Change the definition or the generator, run
  `make codegen` and commit the result. The generated files are
  `go/generated.go`, `bindings/python/superscalar/_generated.py`,
  `bindings/typescript/src/generated.ts` and
  `crates/core/src/scalar_metadata.rs`, plus the `metadata` section of the
  conformance file. The C header and its copy in `go/include` come from
  `crates/ffi/scripts/check_header.sh --write`, which needs nightly Rust.
- Do not rename, reuse or delete a canonical name.
- Do not edit a conformance vector, or change which inputs a scalar accepts,
  to make a test pass. Both are versioned behaviour that needs agreement first;
  see "Behaviour freeze" in CONTRIBUTING.md.
- To add a built-in scalar, follow every step of
  `docs/src/content/docs/guides/add-a-builtin-scalar.md`. A scalar that
  belongs to one project goes in an extension instead.
- `make test` fails if a file here names a scalar that does not exist. List a
  deliberate wrong name, or the test file that holds it, under `[check]` in
  `superscalar.toml`.
- Use plain ASCII in source, docs and commit messages: no em dashes, arrows or
  curly quotes. Keep comments and docs short and concrete.
- Set tool versions only in `tools.env` and `rust-toolchain.toml`. Set the
  package version only with `scripts/bump_version.py`.
- Sign off every commit (`git commit -s`); CI rejects a pull request without
  it.
- Title a pull request as a conventional commit, such as
  `feat(codegen): add a name check`, with `!` before the colon for a breaking
  change. The title and description become the commit on `main`.
