# AGENTS.md

Instructions for coding agents working in this repository. The design rules in [docs/en/development.md](docs/en/development.md#design-rules) also apply (the [Japanese version](docs/ja/development.md) is authoritative).

## File encoding

The repository is cross-platform. Write every text file as UTF-8 without a BOM, with LF line endings, even on Windows. Do not use the ANSI code page (CP932) or UTF-16. Exceptions are files whose format requires otherwise, such as `.cmd` and `.bat` files, which use CRLF. `.gitattributes` normalizes line endings, and CI fails on CR, a BOM, or non-ASCII characters in skill scripts (see [docs/en/development.md](docs/en/development.md#ci)).

On Windows PowerShell 5.1, `Get-Content`, `Set-Content`, `Out-File`, and `>` default to ANSI or UTF-16. Pass `-Encoding UTF8` when reading, and write with `[System.IO.File]::WriteAllText(path, text, [System.Text.UTF8Encoding]::new($false))`. A console that shows mojibake does not mean the file is broken; check the bytes before rewriting it.

## Build outputs

To check that the code compiles, run `go build ./...` or `go vet ./...`; they write no binary. `go build` with a pattern that matches a single main package (`./cmd/backscratcher`, `./cmd/...`) writes the binary into the current directory, so do not run it at the repository root. Build binaries with `make build` (to `dist/`) or with `-o` pointing outside the repository.

## Documentation policy

Documents describe the current, final specification. History belongs in `docs/prompts/` (see [Updating](#updating)).

This applies to `docs/ja/`, `docs/en/`, `README.md`, `docs/README.md`, and every `SKILL.md`.

### What documents contain

- **Use cases**: what the feature is for and when to use it.
- **Procedures**: the steps, options, and commands to use it now.
- **Verified scope**: what has been verified, with the method (automated test, CI, container, real machine) and the environment (OS, CPU, libc, product versions). List unverified items explicitly. Write the status as 検証済 / 未検証 (Verified / Unverified), not 成功 or Passed.
- **Limitations**: what is out of scope and known constraints.

### Section template

Each feature document includes `## 検証済みの範囲` (`## Verified scope`) and `## 制限` (`## Limitations`) sections instead of scattering verification notes across the body. Do not create a repository-wide summary table across documents.

- **Verified scope**: use a three-column table (`対象 | 状態 | 方法と環境` in Japanese; `Target | Status | Method and environment` in English). Write only `検証済` / `未検証` (`Verified` / `Unverified`) in the status column; put conditions, environments, and details in the other columns or surrounding text.
- **Limitations**: use a bulleted list of out-of-scope items and known constraints.
- **Captions**: place `Table: <caption text>` on the line before a table, separated by a blank line. Place `Figure: <caption text>` on the line after a Mermaid code block, separated by a blank line. When a code block needs a caption, place `CodeBlock: <caption text>` on the line after it, separated by a blank line, and write file paths in the caption as inline code. A code fence holds only the name of the language.

```markdown
## Verified scope

Table: Verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Feature or scenario | Verified | Automated test / CI / container / real machine (OS, CPU, libc, product versions) |
| Unverified item | Unverified | None (or scope not yet checked) |

## Limitations

- Out-of-scope item or known constraint.
```

### Style

Japanese text follows the rules of [Hondarer/pub_markdown](https://github.com/Hondarer/pub_markdown) (docsfw), which are maintained there: [writing](https://github.com/Hondarer/pub_markdown/blob/main/docs/japanese-technical-writing-guideline.md), [notation](https://github.com/Hondarer/pub_markdown/blob/main/docs/text_style_jp.md), [table captions](https://github.com/Hondarer/pub_markdown/blob/main/docs/table-caption.md), and [captions of figures and code blocks](https://github.com/Hondarer/pub_markdown/blob/main/docs/codeblock-caption.md). Where they differ from the rules of this repository, the rules of this repository take precedence: for example, the `検証済みの範囲` and `制限` headings, and the numbered step headings in `SKILL.md`.

If you have a copy of that repository, run `python bin/text_style_jp.py --dry-run FILE` in it on each Japanese document that you changed, and review what it reports before you apply it with `--in-place`. When SudachiPy is missing, the tool tries to install it for the current user on its first run. CI does not run this tool.

### What documents do not contain

- Dates of work, who confirmed what ("the user confirmed", "observed in a screenshot"), or chronological narratives ("then", "subsequently").
- Log excerpts, timestamps, and investigation steps.
- Corrections of earlier text ("an earlier note was wrong") or descriptions of superseded behavior.

Dates and numbers that are part of the specification stay: supported versions, measured values with their environment, and example values.

### Updating

- When a result changes, rewrite the specification in place. Do not append a dated section.
- Record the history of a task (overviews, discussions, decision records, designs, backlogs, validation records) in `docs/prompts/current/yymmdd-<topic>-<kind>.md`, in Japanese only. `<kind>` is `overview`, `discussion`, `lightadr`, `design`, `backlog`, or `validation`. Documents do not link to records in `docs/prompts/`; records may link to documents.
- Move the records of a task from `docs/prompts/current/` to `docs/prompts/past/` when every item of its backlog has been resolved or carried over to another backlog. Approval of the deliverables alone is not the condition.
- Records in `docs/prompts/past/` are snapshots. Do not update them to match the current state. The only exception is fixing a link that the link check (`internal/doclinks`, run by `go test`) reports: point it to the current file when the target was renamed or moved (including records moved from `current/` to `past/`), fix the anchor when the heading can be identified, and only when the target cannot be found, turn the link into inline code. Change nothing else.
- Records in `docs/prompts/` are not the source of truth. `current/` holds records of tasks in progress and `past/` holds records of completed tasks; both may differ from the current code and documents. When you look up a specification or rule, prefer the documents and treat `docs/prompts/` as history.
- Edit the Japanese version (`docs/ja/`) first and reflect the same change in `docs/en/` in the same commit.
