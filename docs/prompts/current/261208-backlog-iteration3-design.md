<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-08 08:23:53 JST
最終更新エージェント: claude code (back-wsl、session_01KJc53TTm23iHoEaZWZ8FUL。最終仕様の作成は副エージェント Fable 5.2)
稼働 OS: Linux (WSL)
上流文書: 261208-backlog-iteration3-overview.md (全体管理文書)、261208-backlog-iteration3-discussion.md (検討用 Markdown、合意版 2)、261208-backlog-iteration3-lightadr.md (簡易 ADR)、261207-multi-agent-iteration2-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: 261208-backlog-iteration3-backlog.md (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。全体管理文書の再開手順に従ってください。この文書は承認された章 (群) の範囲でだけ、対象成果物の変更の根拠になります。各章の承認の状態は全体管理文書の「対象成果物と合意版」で確認してください。
-->

# 261208 残課題対策 3 最終仕様

ファイル名: `261208-backlog-iteration3-design.md`

この文書は、対策元の残課題一覧の 16 件 (群 J、K、M、N) の対策の最終仕様です。第 1 章は 4 つの群に共通する進め方、第 2 章から第 5 章は群ごとの仕様で、承認は第 2 章から第 5 章の章ごとに受け付けます (LADR-004)。第 1 章、第 6 章、第 7 章は、最初に承認された章とあわせて有効になります。

Q で決まっていない細部のうち、慣例から選べるものは、この文書が選んだ内容を「設計の選択」と書き、理由を添えています。一覧は [8. 設計の選択と確認事項](#8-設計の選択と確認事項) にあります。

## 1. 共通の進め方

### 1.1. 役割と委譲

作業の立案、管理、レビューは claude code (back-wsl) が行い、実施は次の委譲先に依頼します (LADR-003)。課題ごとの委譲先は各章の表に記載します。

| 区分 | 委譲先 | 起動の形 | 止める目安 |
| --- | --- | --- | --- |
| 実装 (最初の委譲先) | grok | `grok --always-approve` の非対話の実行 | 週間の上限の約 80% |
| 実装 (grok では能力が足りない場合) | agy (モデル gemini-4-neon-medium) | `agy --dangerously-skip-permissions --model gemini-4-neon-medium -p=<指示>` | 5 時間の上限の約 80% |
| 文章 | agy (モデル gemini-4-neon-medium) | 同上 | 同上 |

Table: 委譲先

- codex と kiro-cli は使いません。
- 「grok では能力が足りない」とは、同じ課題で 2 回の手直しを依頼しても、受入条件を満たせないか、claude code のレビューの指摘が解消しない場合です。その場合は、残った差分とレビューの指摘を付けて agy に引き継ぎます。
- grok が上限の目安に達した場合は、実装の残りを agy に委譲します。agy が 5 時間の上限の目安に達した場合は、上限が回復するまで agy への委譲を止め、grok に委譲できる作業を進めます。
- grok と agy の両方が上限の目安に達した場合、または両方で能力が足りない場合は、claude code は作業を止め、ユーザーに確認します。claude code が代わりに実装することは、ユーザーの確認なしには行いません。
- 委譲先が時間切れなどで報告を残さずに終わった場合は、claude code が残った差分をレビューして仕上げます。
- 委譲先への指示には、対象の課題 ID、この文書の該当節、受入条件、`AGENTS.md` の規約 (UTF-8 / LF、日本語版を先に編集して英語版へ同じコミットで反映、`go build` の出力の扱い、文書の規約) を含めます。
- 委譲先は、課題ごとに `git worktree` で分けた作業ツリーとブランチで作業します。作業ツリーはリポジトリの外 (`/home/user/backscratcher-mcp-wt/bl-NNN-<短い名前>`) に置きます。ブランチ名は、コードを変える課題が `fix/bl-NNN-<短い名前>` (機能の追加は `feat/bl-NNN-<短い名前>`)、文書だけの課題が `docs/bl-NNN-<短い名前>`、CI だけの課題が `ci/bl-NNN-<短い名前>` です。
- 検証だけの作業 (podman での確認、back-win への依頼、CI のログの確認) は、claude code が行います。
- 実施の途中で、この文書にない仕様の判断が必要になった場合は、作業を止め、検討用 Markdown に新しい Q を追加してユーザーに確認します。

### 1.2. Pull Request とマージ

- PR は課題ごとに作ります (LADR-004)。1 つの課題を複数の PR に分ける場合と、複数の課題を 1 つの PR にまとめる場合は、各章の表に記載します。この案件の PR は 15 個です ([1.4](#14-作業の順序))。
- コミットと PR の題名は、既存の形 (`fix(<範囲>): ... (BL-NNN)`、`feat(<範囲>): ...`、`docs: ...`、`ci: ...`) に合わせます。
- PR の説明には、課題 ID、変更の要約、受入条件ごとの確認の結果を記載します。
- claude code は、自身のレビューで指摘が残っていないことと、CI の全ジョブの成功を確かめてから、PR をマージします。CI の失敗が変更と無関係な不安定なテストによる場合は、失敗したジョブを 1 回だけ再実行し、再び失敗した場合はマージせずに原因を調べます。
- 積み重ねた PR は作りません。先の PR のマージ後に、`main` から後の課題のブランチを作ります。
- 日本語版の文書 (`docs/ja/`) を先に編集し、同じコミットで英語版 (`docs/en/`) に反映します。

### 1.3. 検証の環境

| 環境 | 用途 |
| --- | --- |
| WSL2 (Linux 6.18.58.1-microsoft-standard-WSL2、amd64) | `go test`、`go test -race`、`go vet`、`make check-encoding`、文書のリンクの検査。Go はモジュール キャッシュの Go 1.27.3 を `GOTOOLCHAIN=local` で使います |
| podman (WSL2 の rootless) | `docker.io/library/debian:11` (OpenSSH 8.4p1) での ssh-pass の確認 (BL-101)。sshd を動かすコンテナーでの、起動コマンドの固定とセッション環境の確認 (BL-096 の U-05、U-06) |
| GitHub Actions | PR の CI。ubuntu-latest (`ubuntu-26.04`、sudo-rs)、windows-latest (Windows Server 2025)、macos-latest (`macos-26-arm64`)。この案件で `ubuntu-24.04-arm` (arm64 の自動テスト) と `ubuntu-24.04` (従来の sudo) を加えます |
| Windows 11 (back-win、非昇格) | Windows での確認。依頼は claude code がセッション間のメッセージで行います |
| back-win のユーザーの手作業 | 実際のコンソールでのキーの入力 (BL-099 の Windows の確認と、BL-098 の P-07)。Windows PowerShell 5.1 と PowerShell 7.7.0 |

Table: 検証の環境

- `test-bed` (Hyper-V の仮想マシン) は、ほかのセッションが使用中のため、この案件では使いません。必要になった場合は、作業を止めてユーザーに確認します (LADR-001)。
- バイナリが必要な検証では、`make build` (`dist/`)、または `-o` でリポジトリの外を指定した `go build` を使います。リポジトリの直下で、1 つの main パッケージに対する `go build` は実行しません。
- back-win への依頼は、実行するコマンドと期待する結果を示して行います。結果は全体管理文書の「反映と検証の記録」に残します。
- CI のランナーでの実現性を最初の実行で確かめる項目 (`ubuntu-24.04` の sudo が従来の sudo であること、windows-latest でサービスを登録できること、`ubuntu-24.04-arm` で全テストが通ること) は、確かめた結果を全体管理文書に残します。実現できない場合は、作業を止めて Q を追加します (LADR-007、LADR-008)。

### 1.4. 作業の順序

PR は、次の表の順にマージします。同じファイルを変える課題を並べ、後の課題のブランチは、先の課題のマージ後の `main` から作ります。「先行」の列が空の PR は、ほかの PR と並行して準備できます。

| 順 | PR | 課題 | 主に変えるファイル | 先行 |
| --- | --- | --- | --- | --- |
| 1 | PR-01 | BL-136 | `go.mod`、`go.sum`、`internal/jobs/screen.go` | |
| 2 | PR-02 | BL-114 (BL-138、BL-139 を含む) | `docs/*/tools.md` (出力の上限)、`internal/tools/help/network.md`、`internal/tools` のテスト | |
| 3 | PR-03 | BL-096 (arm64 の CI。U-01〜U-03) | `.github/workflows/ci.yml`、`docs/*/development.md` (CI)、各文書の検証済みの範囲 | |
| 4 | PR-04 | BL-039 | `internal/jobs/jobs.go`、`internal/tools/exec.go`、`docs/*/tools.md` (ジョブ)、ヘルプ | PR-02 |
| 5 | PR-05 | BL-052 | `internal/routeproxy/routeproxy.go`、`docs/*/ssh-proxy.md` | |
| 6 | PR-06 | BL-046 | `internal/tools/files.go`、`edit.go`、`docs/*/tools.md` (ファイル)、`help/files.md`、`help/edit.md` | PR-04 |
| 7 | PR-07 | BL-124 (BL-140 を含む) | `.github/workflows/ci.yml`、`internal/server/sudo_test.go`、`docs/*/development.md` (sudo の表) | PR-03 |
| 8 | PR-08 | BL-047 (ファイル: 末尾の読み取り、`fs_chmod`) | `internal/tools/files.go`、ツールの登録、`docs/*/tools.md`、`docs/*/reference.md`、`help/files.md` | PR-06 |
| 9 | PR-09 | BL-053 | `internal/session/cmd.go`、`session.go`、`docs/*/cli-without-mcp.md`、`docs/*/client.md`、`backscratcher-cli/SKILL.md` | |
| 10 | PR-10 | BL-047 (検索: `exclude`、`details`、`exclude_dirs`) | `internal/tools/search.go`、`internal/bridge` のテスト、`docs/*/tools.md`、`help/search.md` | PR-08 |
| 11 | PR-11 | BL-099 (BL-098 の P-07 を含む) | `internal/term` のテスト、`docs/*/cli-without-mcp.md` (検証済みの範囲) | PR-09 |
| 12 | PR-12 | BL-125 | `internal/tools/admin_svc_windows_test.go`、`.github/workflows/ci.yml`、`docs/*/tools.md` (svc_control の表)、`docs/*/development.md` | PR-07、PR-10 |
| 13 | PR-13 | BL-101 | `docs/*/ssh-password.md` (検証済みの範囲) | |
| 14 | PR-14 | BL-096 (U-04 の自動テスト) | `internal/server` または `internal/tools` のテスト、`docs/*/operations.md`、`docs/*/session-env.md` | PR-03 |
| 15 | PR-15 | BL-096 (U-05、U-06、U-20)、BL-098 (P-01〜P-06) | `docs/*/operations.md`、`session-env.md`、`remote-dns.md`、`vscode-remote-ssh.md`、`user-guide.md`、`coding-agents.md` | PR-14 |

Table: PR の順序

- 検討文書 (`docs/prompts/current/` のこの案件の 5 つの文書と、対策元の残課題一覧の更新) は、PR-01 の前に 1 つの PR でマージし、以後は区切り (群の完了、第 3 ゲートの前) ごとに PR を作ります。上の 15 個には数えません。
- BL-099 の Windows の手作業の確認 ([4.2](#42-bl-099-端末の先行入力の破棄)) は、製品のコードを変えないため、第 4 章の承認の直後に依頼します。
- BL-111、BL-127、BL-097 は、PR を作りません ([4.6](#46-bl-111-と-bl-127)、[5.3](#53-bl-097-未実装と読める制限))。

### 1.5. 互換性のない変更の知らせ方

この案件の互換性のない変更は、BL-047 の `exclude_dirs` の 1 件です ([3.7](#37-bl-047-検索の小機能-pr-10))。開発ガイド (`docs/ja/development.md` の「版ごとの変更履歴」の記述) の規則のとおり、次のリリースのリリース ノートの先頭に明記します。

- PR-10 の題名は `feat(search)!: ...` とし、PR の説明の先頭に「Breaking change」の見出しで次の文を載せます。
- claude code は、PR-10 をマージした時点で、全体管理文書の「反映と検証の記録」に「次のリリースのリリース ノートの先頭に載せる文」として同じ文を残します。リリースを作る者は、この文をリリース ノートの先頭に置きます。
- リリース ノートに載せる文 (英語。リリース ノートの言語に合わせます):

```text
Breaking change: `exclude_dirs` of `search_grep`, `search_find` and `fs_manifest` now adds to the default list (`.git`, `.hg`, `.svn`) instead of replacing it. A call such as `exclude_dirs: ["node_modules"]` no longer searches inside `.git`. To skip nothing, pass `exclude_dirs: []`. To search inside one of these directories, set `path` to that directory.
```

- ツールのスキーマの説明、`help_get` の search のトピック、日英の `tools.md` は、PR-10 で新しい動作に書き換えます。文書には、変更の前の動作を書きません (`AGENTS.md` の文書の規約)。

## 2. 群 J 依存の置き換え

### 2.1. 課題と委譲先

| 課題 ID | 内容 | 難易度 | 委譲先 | PR |
| --- | --- | --- | --- | --- |
| BL-136 | 非推奨になった `charmbracelet/x/vt` の置き換え | 低 | grok | PR-01 |

Table: 群 J の課題

### 2.2. BL-136 charm.land/cvt への置き換え

1. `go get charm.land/cvt@v1.0.0` を実行し、`internal/jobs/screen.go` の import を `vt "charm.land/cvt"` に変えます。呼び出し (`vt.NewEmulator`、`Read`、`Write`、`Close`、`Resize`、`Width`、`Height`、`String`、`CursorPosition`) は変えません。
2. `go mod tidy` を実行します。`go.mod` の `go` の行と `toolchain` の行は変えません。間接の依存の更新 (`ultraviolet`、`x/ansi` など) は、`go mod tidy` の結果のとおりにします。
3. 文書とコメントに `charmbracelet/x/vt` の記載があれば、`charm.land/cvt` に直します (`git grep -n 'charmbracelet/x/vt' -- ':!docs/prompts'` で探します)。
4. dependabot の PR #158 はマージしません。PR-01 のマージの後に自動で閉じなければ、claude code が、置き換えた旨のコメントを付けて閉じます。

**変えるファイル**: `go.mod`、`go.sum`、`internal/jobs/screen.go`。

**追加するテスト**: なし (既存の `TestPTYScreen` などで確かめます)。

**受入条件**

- `git grep -n 'charmbracelet/x/vt' -- go.mod go.sum internal cmd` の結果が空であること。
- `go vet ./...`、`make vet-cross`、`make test-race`、`make check-vulncheck` が成功すること。
- CI の全ジョブ (ubuntu、windows、macos の `test` を含む) が成功すること。
- PR #158 が閉じていること (マージされていないこと)。

## 3. 群 K 小〜中の機能追加と整理

### 3.1. 課題と委譲先

| 課題 ID | 内容 | 難易度 | 委譲先 | PR |
| --- | --- | --- | --- | --- |
| BL-114 | `truncated` の意味の表とヘルプを実装に合わせる (BL-138、BL-139 を含む) | 低 | grok | PR-02 |
| BL-039 | ジョブの終了理由 (`timed_out`、`signal: "kill"`) | 中 | grok | PR-04 |
| BL-052 | 経路プロキシの 407 のエラーの文 | 低 | grok | PR-05 |
| BL-046 | SHA-256 による変更の検出 | 中 | grok | PR-06 |
| BL-047 | ファイルの小機能 (末尾の読み取り、`fs_chmod`) | 中 | grok | PR-08 |
| BL-053 | セッションのログ (`session logs` など) | 中 | grok | PR-09 |
| BL-047 | 検索の小機能 (`exclude`、`details`、`exclude_dirs`) | 高 | grok (能力が足りない場合は agy) | PR-10 |

Table: 群 K の課題

- BL-047 は、変えるファイルが分かれるため、2 つの PR (PR-08、PR-10) に分けます。対策元の BL-047 は、PR-10 のマージで「解決済み」にします。
- BL-114 の PR は、表の行を実装から書き写す作業と自動テストの追加が中心のため、文章の委譲先 (agy) ではなく grok に委譲します。
- どの課題も、ツールの引数と出力を変えた場合は、スキーマの説明 (`jsonschema` のタグ)、`help_get` の該当のトピック (`internal/tools/help/*.md`)、日英の `docs/*/tools.md` を、同じ PR で更新します。ツールとオプションの一覧の一致を確かめる既存のテスト (`internal/tools/catalog_test.go` など) が通ることを確かめます。

### 3.2. BL-114 truncated の表とヘルプ (PR-02)

コードの動作は変えません (LADR-006)。

1. `docs/ja/tools.md` の「出力の上限」の表 (英語版も) を、実装と照合して直します。
    - 表の前に、共通の意味を 1 文で書きます: `truncated` と、名前が `_truncated` で終わる項目は、結果が上限で欠けていることを示し、続きの取り方はツールごとに表のとおりです。
    - `proc_list` の行を実装に合わせます: `max_processes` (既定 500) 件で打ち切り、`truncated: true` と `total` を返します (`internal/tools/system.go` の `procList`)。
    - `svc_list` の行を加えます: 2000 件で打ち切り、`truncated: true` を返します。
    - ほかの行も、1 行ずつ実装 (スキーマの説明と、打ち切りの処理) と照合し、違いがあれば直します。照合の結果 (行、根拠のファイルと行、一致または修正) を PR の説明に表で記載します。
2. `internal/tools/help/network.md` の `body_truncated` と `body_bytes` を、実際の名前 `response_body_truncated` と `response_body_bytes` に直します。ほかのトピックにも同じ種類の違いがないかを、次のテストで確かめます。
3. 自動テストを加えます (設計の選択: 加えます。理由: BL-138 と同じ違いの再発を機械的に防げるため)。`internal/tools` に、`help/*.md` の中のバッククォートで囲まれた識別子のうち、`truncated` を含むものと `_bytes` で終わるものが、いずれかのツールの入力または出力のスキーマの項目名であることを確かめるテストを置きます。スキーマの項目名は、既存の一覧のテストと同じ手段 (登録したツールのスキーマ) から集めます。

**変えるファイル**: `docs/ja/tools.md`、`docs/en/tools.md`、`internal/tools/help/network.md` (ほかのトピックは違いがあった場合だけ)、`internal/tools` の新しいテスト。

**受入条件**

- 新しいテストが、修正の前の `network.md` では失敗し、修正の後は成功すること (PR の説明に記載)。
- 「出力の上限」の表のすべての行について、照合の結果が PR の説明にあること。
- 日本語版と英語版の表の行が一致すること。`go test ./internal/tools ./internal/doclinks` と CI の全ジョブが成功すること。
- この PR のマージで、対策元の BL-114 と、この案件の残課題一覧の BL-138、BL-139 を「解決済み」にします。

### 3.3. BL-039 ジョブの終了理由 (PR-04)

**仕様**

- ジョブの状態 (`internal/jobs/jobs.go` の `Status`。`job_start`、`job_read`、`job_list`、`job_stop` の出力に現れます) に、`timed_out` (boolean、`omitempty`) を加えます。`job_start` の `timeout_sec` の時間切れでジョブを終了させた場合だけ `true` にします。スキーマの説明は `stopped by timeout_sec` とします。
- 既定の `job_stop` (`signal` を省くか `kill` を指定) でも、状態の `signal` に `"kill"` を記録します。Windows でも同じです。
- `signal` を記録するのは、`job_stop` が動いているジョブに終了またはシグナルを送った場合です。すでに終了しているジョブへの `job_stop` は、`signal` を変えません (設計の選択。理由: スキーマの説明「`job_stop` で最後に送ったシグナル」のとおり、送っていないものは記録しないため)。
- 時間切れで終了したジョブへ後から `job_stop` を呼んでも、`timed_out` は `true` のままで、`signal` は出ません。
- `end_reason` は加えません。`exit_code` などの既存の項目の意味は変えません。

出力の例 (時間切れのジョブ、既定の `job_stop` で止めたジョブ、自然に終了したジョブ):

```json
{"id": "job-1", "running": false, "exit_code": -1, "timed_out": true}
{"id": "job-2", "running": false, "exit_code": -1, "signal": "kill"}
{"id": "job-3", "running": false, "exit_code": 0}
```

**変えるファイル**: `internal/jobs/jobs.go` (`Status`、時間切れの処理、`Stop`)、`internal/tools/exec.go` (スキーマの説明)、`docs/ja/tools.md` と `docs/en/tools.md` (ジョブの出力の表)、`internal/tools/help/jobs.md` と `commands.md` (終了理由の読み方を記載している箇所)。

**追加するテスト**: `internal/jobs` (または `internal/server`) に、次の 4 つの場合のテストを加えます。通常のジョブと `pty: true` のジョブの両方で確かめます。

| 場合 | 期待する状態 |
| --- | --- |
| `timeout_sec` の時間切れ | `running: false`、`timed_out: true`、`signal` なし |
| 既定の `job_stop` | `running: false`、`signal: "kill"`、`timed_out` なし |
| シグナルを指定した `job_stop` (Linux と macOS。例 `term`) | `signal: "term"`、`timed_out` なし |
| 自然な終了 | `timed_out` と `signal` のどちらもなし |

Table: BL-039 のテストの場合

**受入条件**

- 上の 4 つの場合のテストが、CI の ubuntu-latest、windows-latest、macos-latest で成功すること (シグナルを指定する場合は、対応する OS だけ)。
- `make test-race` と CI の全ジョブが成功すること。日英の `tools.md` の記載が一致すること。

### 3.4. BL-052 経路プロキシの 407 (PR-05)

**仕様**

- `backscratcher connect` の経路プロキシが 407 を返した場合に、応答のすべての `Proxy-Authenticate` ヘッダーから方式の名前 (各値の最初の空白までの語) を集めます。大文字と小文字を区別せずに重複を除き、提示された順を保ちます。
- 集めた方式に Basic (大文字と小文字を区別しない) が 1 つも含まれず、方式が 1 つ以上ある場合だけ、次の文にします。方式は、応答に書かれた表記のまま `, ` で区切ります。

```text
SSH route proxy proxy.example:8080 offers only Negotiate, NTLM authentication (407); backscratcher connect supports only Basic
```

- Basic が含まれる場合と、`Proxy-Authenticate` ヘッダーがない場合は、いまの 2 つの文 (`rejected the credentials of USER (407)`、`requires authentication (407); give USER@ in -H or HTTP_PROXY_USER`) のままです。
- 終了コードは変えません。新しい文の場合は、パスワードの再入力や保存済みの資格情報の再試行を促す動作をしません (既存の 407 の扱いにそのような分岐がある場合に限ります。なければ変更はありません)。
- 方式の名前は、表示の前に制御文字を取り除きます (設計の選択。理由: プロキシの応答をそのまま端末に出さないため)。

**変えるファイル**: `internal/routeproxy/routeproxy.go`、`internal/routeproxy` のテスト、`docs/ja/ssh-proxy.md` と `docs/en/ssh-proxy.md` (トラブルシューティングの表に新しい文の行を加えます。対処は「Basic に対応するプロキシを使う、または cntlm などを手元に挟む」。cntlm を挟む方法が未検証であることは、検証済みの範囲の既存の行のとおりです)。

**追加するテスト**: 試験用のプロキシが次の 4 つの応答を返す場合の、エラーの文のテスト。

| 407 の応答の `Proxy-Authenticate` | 期待する文 |
| --- | --- |
| `Basic realm="x"` だけ | いまの文 (資格情報の有無に応じた 2 つのどちらか) |
| `Basic realm="x"` と `NTLM` | いまの文 |
| `Negotiate` と `NTLM` | `offers only Negotiate, NTLM authentication (407); backscratcher connect supports only Basic` を含む文 |
| ヘッダーなし | いまの文 |

Table: BL-052 のテストの場合

**受入条件**

- 上の 4 つの場合のテストが成功すること。既存の `internal/routeproxy` のテストが変更なしで成功すること (既存の文が変わっていないことの確認)。
- 日英の `ssh-proxy.md` の表の行が一致すること。CI の全ジョブが成功すること。

### 3.5. BL-046 SHA-256 による変更の検出 (PR-06)

**仕様**

- `fs_read` の出力に `sha256` (string、`omitempty`) を加えます。1 回の呼び出しでファイル全体を読んだ場合 (先頭から読み、`eof: true` で、`truncated` でない) だけ返します。値は、ファイルのバイト列 (文字コードの変換と BOM の除去の前) の SHA-256 で、小文字の 16 進 64 文字です。テキストと base64 のどちらの読み取りでも返します。
- `fs_write` の出力に `sha256` (string、`omitempty`) を加えます。書き込んだ後のファイル全体の値です。`offset` の指定と `mode: "append"` では省きます。
- `fs_write` と `fs_edit` の入力に `expect_sha256` (string、任意) を加えます。
    - 指定した場合は、書き込む前に、現在のファイル全体の SHA-256 と比べます。違う場合は、書き込まずに、エラー `file changed: sha256 is <現在の値>, expected <指定した値>` を返します。
    - ファイルがない場合は、書き込まずに、エラー `expect_sha256: file does not exist` を返します (文は設計の選択。理由: Q-005 は「ファイルがない場合もエラー」とだけ決めており、原因が引数であることを先頭で示すため)。
    - 値は 16 進 64 文字で、大文字と小文字を区別せずに比べます。形式が違う場合は、エラー `expect_sha256: must be 64 hexadecimal characters` を返します (設計の選択。理由: 誤った値を不一致として扱うと、原因が分かりにくいため)。
    - `fs_write` では、`mode` (`overwrite`、`append`、`create`) と `offset` のどの指定でも照合します。`mode: "create"` との併用は、ファイルがあれば既存の `create` のエラー、なければ上の「ファイルがない」のエラーになります。
    - `fs_edit` では、`dry_run` でも照合します。`fs_edit` は読み取った内容で照合するため、追加の読み取りはありません。
    - 照合は、`--confirm` による確認の前に行います (設計の選択。理由: 失敗する呼び出しの確認を利用者に求めないため)。
- `expect_sha256` を省いた場合の動作は、いまと同じです。
- 照合は検出の仕組みで、排他の仕組みではありません。照合と書き込みの間に起きた変更は防げません。この点を、文書の制限に書きます。
- `bridge` の転送 (`transfer_push`) は `expect_sha256` を使いません。

**変えるファイル**: `internal/tools/files.go` (`fsRead`、`fsWrite`)、`internal/tools/edit.go`、`docs/ja/tools.md` と `docs/en/tools.md` (`fs_read`、`fs_write`、`fs_edit` の引数と出力の表、使い方の説明、制限)、`internal/tools/help/files.md` と `edit.md` (読み取りの `sha256` を次の書き込みの `expect_sha256` に渡す使い方。分割して読んだ大きなファイルの値は `fs_manifest` で得られること)。

**追加するテスト**

| 場合 | 期待する結果 |
| --- | --- |
| `fs_read` で全体を読む (UTF-8、Shift_JIS、BOM 付き、base64) | `sha256` がファイルのバイト列の値と一致する |
| `fs_read` を分割して読む (`max_bytes`、`offset`、行の範囲)、または `truncated` | `sha256` を返さない |
| `fs_write` の `expect_sha256` が一致 | 書き込まれ、出力の `sha256` が新しい内容の値 |
| `fs_write` の `expect_sha256` が不一致 | エラー。ファイルの内容と更新時刻が変わらない |
| `fs_write` と `fs_edit` の `expect_sha256` でファイルがない | エラー。ファイルが作られない |
| `expect_sha256` の形式が違う | エラー |
| `fs_edit` の `expect_sha256` が一致、不一致 (`dry_run` を含む) | 一致は編集され、不一致はエラーで内容が変わらない |
| `fs_edit` の出力の `sha256` を、次の `fs_edit` の `expect_sha256` に渡す | 成功する |
| `fs_write` の `offset` の指定、`append` | 出力に `sha256` がない |

Table: BL-046 のテストの場合

**受入条件**

- 上の場合のテストが、CI の ubuntu-latest、windows-latest、macos-latest で成功すること。
- `expect_sha256` を使わない既存のテストが、変更なしで成功すること。
- 日英の `tools.md` の記載が一致し、制限に「検出であり排他ではない」ことがあること。CI の全ジョブが成功すること。

### 3.6. BL-047 ファイルの小機能 (PR-08)

**仕様 1: 末尾の読み取り (`fs_read` の負の `offset`)**

- `fs_read` の `offset` に負の値を渡すと、末尾から `-offset` バイトの位置から読みます (`job_read` の `offset` と同じ意味)。
- 絶対値がファイルの大きさより大きい場合は、先頭から読みます。
- テキストの読み取りで、位置が文字の途中の場合は、先頭の不完全な文字を飛ばします。
- `line_start` などの行の指定との併用は、エラー `offset: a negative offset cannot be combined with line_start` にします。大きさを報告しないファイル (`/proc` など。`size` が 0 で内容があるもの) は、エラー `offset: a negative offset needs a file that reports its size` にします (2 つの文は設計の選択。理由: Q-006 は「エラーにする」とだけ決めているため、既存の引数のエラーの形 `<引数>: <理由>` に合わせます)。
- 出力の `next_offset` は、先頭からの位置 (0 以上) で返します (設計の選択。理由: 続きの読み取りに、そのまま渡せるため)。
- 末尾から読んだ場合、出力の `sha256` (BL-046) は返しません (先頭から読んでいないため)。絶対値が大きさ以上で先頭から全体を読んだ場合は、返します。
- ヘルプ (`help/files.md`) の、`fs_stat` との 2 回の呼び出しの案内を、負の `offset` の案内に書き換えます。

**仕様 2: 新しいツール `fs_chmod`**

- 引数は `path` (string、必須) と `perm` (string、必須。8 進。例 `0755`) です。`perm` の書式と範囲は、`fs_write` の `perm` と同じ検査にします (設計の選択。理由: 同じ名前の引数の意味をそろえるため)。
- 既存のファイルまたはディレクトリのモードを変えます。シンボリック リンクは、リンク先を変えます。対象がない場合はエラーです。
- 出力は `path` (絶対パス) と `mode` (変更の後のモード。`fs_stat` の `mode` と同じ書式) です (設計の選択。理由: 変更の結果を、追加の `fs_stat` なしで確かめられるため)。
- `files` グループの変更系のツールとして登録します。`--read-only` では公開しません。`--confirm destructive` の対象です。`--allow-path` は書き込みとして検査します。操作ログに記録します。
- Windows では登録しません (`exec_sudo` と同じく、ツールの一覧に出ません)。
- 所有者とグループの変更、再帰的な変更、記号の書式 (`u+x`) は、対象外です (制限に書きます)。

**変えるファイル**: `internal/tools/files.go` (または新しいファイル)、ツールの登録とグループの定義 (`internal/tools/tools.go`、`policy.go`)、`docs/ja/tools.md` と `docs/en/tools.md` (`fs_read` の `offset`、`fs_chmod` の節)、`docs/ja/reference.md` と `docs/en/reference.md` (ツールの一覧、`--tools` のグループの表、`--confirm destructive` の対象)、`docs/ja/operations.md` と `docs/en/operations.md` (変更系のツールを列挙している箇所がある場合)、`internal/tools/help/files.md`、`overview.md`、`policy.md` (ツールを列挙している箇所)。

**追加するテスト**

| 場合 | 期待する結果 |
| --- | --- |
| `fs_read` の `offset: -N` (N がファイルより小さい) | 末尾の N バイトを返し、`eof: true` |
| `offset: -N` (N がファイルより大きい) | 先頭から全体を返す |
| `offset: -N` で、位置が UTF-8 と Shift_JIS の文字の途中 | 不完全な文字を飛ばした内容を返す |
| `offset: -N` と `line_start` の併用、`/proc` のファイル (Linux) | エラー |
| `fs_chmod` で `0644` のファイルを `0755` にする | モードが変わり、内容と更新時刻が変わらない。出力の `mode` が新しい値 |
| `fs_chmod` をシンボリック リンクに使う | リンク先のモードが変わる |
| `fs_chmod` の対象がない、`perm` の書式が違う | エラー |
| `--read-only`、`--tools search`、`--allow-path` の外、`--confirm destructive` | 非公開、非公開、拒否、確認の対象 |
| Windows のツールの一覧 | `fs_chmod` がない |

Table: PR-08 のテストの場合

**受入条件**

- 上の場合のテストが成功すること (`fs_chmod` は ubuntu-latest と macos-latest、Windows の一覧のテストは windows-latest)。
- ツールとオプションの一覧の一致を確かめる既存のテストが成功すること。
- 日英の `tools.md` と `reference.md` の記載が一致すること。CI の全ジョブが成功すること。

### 3.7. BL-047 検索の小機能 (PR-10)

**仕様 1: 除外の glob (`exclude`)**

- `search_grep` と `search_find` の入力に `exclude` (string の配列、任意) を加えます。
- 書式は `include` と同じ glob です。`/` を含まないパターンはベース名に、`/` を含むパターンは検索の起点からの相対パスに一致させます。
- 一致したファイルは飛ばします。一致したディレクトリは、配下ごと飛ばします。検索の起点そのものは、除外しません。
- `include` と `exclude` の両方に一致するファイルは、飛ばします (設計の選択。理由: 除外を優先するのが、`grep --exclude` や `.gitignore` の慣例のため)。
- パターンの書式が違う場合は、エラー `exclude: <理由>` を返します (`include` と同じ形)。
- `fs_manifest` には加えません (Q-006 の対象が `search_grep` と `search_find` のため)。

**仕様 2: `search_find` の `details`**

- `search_find` の入力に `details` (boolean、任意、既定 `false`) を加えます。
- `true` の場合は、出力の `entries` に、一致した項目ごとの `path`、`type`、`size`、`mode`、`mod_time` を返します。各項目の書式は `fs_list` の項目と同じで、`name` の代わりに `path` (`paths` と同じ表記) を持ちます。`paths` は空の配列にします。
- 並べ替え、件数の上限、`truncated`、`next_offset` の動作は、`details` の有無で変えません。出力のバイトの上限は、`entries` に対して適用します。
- 走査の途中で項目の情報を取得できなかった場合は、その項目を飛ばし、既存の `skipped` に数えます (設計の選択。理由: 既存の、読めない項目の扱いに合わせるため)。
- 省いた場合と `false` の場合の出力は、いまと同じです (`entries` は出力に現れません)。

**仕様 3: `exclude_dirs` を既定値への追加に変える (互換性のない変更)**

対象は `search_grep`、`search_find`、`fs_manifest` の 3 つのツールです (LADR-006)。既定値は `.git`、`.hg`、`.svn` です。

| 呼び出し | 除外するディレクトリ名 |
| --- | --- |
| `exclude_dirs` を省く | 既定値 |
| `exclude_dirs: ["node_modules"]` (空でない配列) | 既定値と、指定した名前 |
| `exclude_dirs: []` (空の配列) | なし |
| `path: ".git"`、`path: ".git/hooks"` (起点が除外の名前、またはその中) | 起点そのものは除外しません。起点より下には、上の 3 行の規則を適用します |

Table: exclude_dirs の規則

- スキーマの説明は、3 つのツールとも `directory names to skip in addition to the defaults (.git, .hg, .svn); pass [] to skip nothing` にします。
- `bridge` の `transfer_pull` の、`fs_manifest` の呼び出し (`exclude_dirs: []`) は変えません。
- 走査の処理 (`walkFiles`) の引数の意味が変わるため、3 つのツールのほかに `walkFiles` を呼ぶ箇所がないことを確かめます。
- ヘルプ (`help/search.md`) と日英の `tools.md` に、上の表の規則と、既定で除外されるディレクトリの中を検索する 2 つの方法 (`path` をそのディレクトリにする、`exclude_dirs: []` を渡す) を書きます。`help/search.md` の「`.git` を含めて渡す」という案内は消します。
- 知らせ方は [1.5](#15-互換性のない変更の知らせ方) のとおりです。

**変えるファイル**: `internal/tools/search.go`、`internal/tools/search_test.go`、`internal/bridge` のテスト、`docs/ja/tools.md` と `docs/en/tools.md` (`search_grep`、`search_find`、`fs_manifest` の引数と出力の表、走査の説明)、`internal/tools/help/search.md` (`fs_manifest` を説明するトピックにも `exclude_dirs` の記載があれば、同じ規則に直します)。

**追加するテスト**

| 場合 | 期待する結果 |
| --- | --- |
| `exclude: ["*.min.js"]` (ベース名) | 一致したファイルが結果にない |
| `exclude: ["vendor"]`、`exclude: ["src/gen/**"]` (ディレクトリ、相対パス) | 配下ごと結果にない |
| `include` と `exclude` の両方に一致 | 結果にない |
| `exclude` の書式が違う | エラー |
| `search_find` の `details: true` | `entries` の各項目が `fs_list` の同じ項目と一致し、`paths` が空の配列 |
| `search_find` の `details` を省く | `entries` が出力にない |
| `details: true` と、件数の上限、`offset` | `truncated` と `next_offset` が、`details` なしの場合と同じ |
| `exclude_dirs` の表の 4 行 (3 つのツールのそれぞれ) | 表のとおり |
| `transfer_pull` で、`.git` を含むツリーを取得する | `.git` の中のファイルが取得される |
| `transfer_pull` の `exclude: [".git"]` | `.git` の中のファイルが取得されない (既存の動作) |

Table: PR-10 のテストの場合

**受入条件**

- 上の場合のテストが、CI の ubuntu-latest、windows-latest、macos-latest で成功すること。
- `git grep -n 'replaces default' -- internal docs/ja docs/en .agents` の結果が空であること。
- PR の題名が `feat(search)!:` で始まり、説明の先頭に [1.5](#15-互換性のない変更の知らせ方) の文があること。マージの後、同じ文が全体管理文書にあること。
- 日英の `tools.md` の記載が一致し、文書に変更の前の動作の記述がないこと。CI の全ジョブが成功すること。

### 3.8. BL-053 セッションのログ (PR-09)

**仕様**

- **`session logs`**: `backscratcher session logs [--session NAME] [--previous]` を加えます。切り離したセッションのログ `NAME.log` (`--previous` では `NAME.log.1`) の内容を、標準出力へそのまま出します。セッションが動いていなくても読めます。`--session` を省いた場合の名前は、ほかの `session` のサブコマンドと同じ規則です。ログがない場合は、標準エラーに `no log of session "NAME"` (`--previous` では `no previous log of session "NAME"`) を出し、終了コード 1 で終わります (文は設計の選択。理由: Q-009 は「理由を標準エラーに出して終了コード 1」とだけ決めているため、既存の `no session "NAME" is running` の形に合わせます)。
- **直前のログの保持**: `session start --detach` は、既存の `NAME.log` があれば `NAME.log.1` へ改名してから (既存の `NAME.log.1` は置き換えます)、新しい `NAME.log` を作ります。残すのは 1 世代です。改名に失敗した場合は、開始を止めずに、いまと同じく `NAME.log` を切り詰めて続けます (設計の選択。理由: ログの保持の失敗で、接続を妨げないため)。ファイルのモードと所有者の検査は、既存の `NAME.log` と同じにします。
- **エラーの文の案内**: 動いていないセッションへの `call`、`status`、`stop` (および、同じ文を出すほかのサブコマンド) で、`NAME.log` がある場合は、いまの文の後に次を足します。終了コード 4 と、文の先頭は変えません。ログの内容は、文に含めません。

```text
no session "NAME" is running; start one with: ...; the last detached session left a log: backscratcher session logs --session NAME
```

- **状態の `log`**: `session status` と `session list` の JSON に、切り離したセッションの `log` (ログの絶対パス、`omitempty`) を加えます。前面のセッションでは出しません。
- `session stop` と、セッションの終了時のログの扱い (残すこと) は変えません。`session dir` と、応答しないソケットの報告は加えません。
- `session logs` は、ログの内容を端末にそのまま出します。追従 (`-f`) と行数の指定は、対象外です (制限に書きます)。

**変えるファイル**: `internal/session/cmd.go`、`session.go`、使い方の文 (`backscratcher session` のヘルプ)、`internal/session` のテスト、`docs/ja/cli-without-mcp.md` と `docs/en/cli-without-mcp.md` (サブコマンドの説明、トラブルシューティングの表の「`NAME.log` を見る」という案内を `session logs` に置き換え、検証済みの範囲、制限)、`docs/ja/client.md` と `docs/en/client.md` (`session` のサブコマンドの一覧)、`.agents/skills/backscratcher-cli/SKILL.md` (ログの確認の手順)。

**追加するテスト**

| 場合 | 期待する結果 |
| --- | --- |
| 切り離したセッションを開始し、終了させてから `session logs` | ログの内容が標準出力に出て、終了コード 0 |
| 同じ名前で 2 回開始してから `session logs --previous` | 1 回目のログの内容が出る。`NAME.log.1` は 1 つだけ |
| ログのない名前で `session logs`、`--previous` | 標準エラーに文が出て、終了コード 1 |
| ログのある、動いていないセッションへの `call`、`status`、`stop` | 文の末尾に案内があり、終了コード 4 |
| ログのない、動いていないセッションへの `call` | いまの文のまま、終了コード 4 |
| 切り離したセッションの `status` と `list` の JSON | `log` がログの絶対パス |
| 前面のセッションの `status` の JSON | `log` がない |

Table: BL-053 のテストの場合

**受入条件**

- 上の場合のテストが、CI の ubuntu-latest、windows-latest、macos-latest で成功すること (既存のセッションのテストが動く OS の範囲)。
- back-win で、切り離したセッションの `session logs` と `--previous` が動くこと (Windows での改名の確認。結果を全体管理文書に記録)。
- 日英の文書と `SKILL.md` の記載が一致すること。スキルのスクリプトの検査と CI の全ジョブが成功すること。

## 4. 群 M この環境で実施する検証

### 4.1. 課題と委譲先

| 課題 ID | 内容 | 難易度 | 委譲先 | PR |
| --- | --- | --- | --- | --- |
| BL-099 | 端末の先行入力の破棄 (疑似端末の自動テスト、Windows の手作業の確認) | 中 | grok (テスト)、claude code と back-win のユーザー (Windows の確認) | PR-11 |
| BL-101 | OpenSSH 8.4 での ssh-pass | 低 | claude code (検証)、agy (文書の表) | PR-13 |
| BL-124 | sudo のコマンドの終了 (従来の sudo の CI、`pty` のジョブ)。BL-140 を含む | 高 | grok (能力が足りない場合は agy) | PR-07 |
| BL-125 | `svc_control` の Windows の実際のサービスでの時間切れ | 高 | grok (能力が足りない場合は agy) | PR-12 |
| BL-111 | 遅い SSH の経路での公平な送信 | - | なし (実施しません) | なし |
| BL-127 | `GOPROXY=direct` での取得の失敗 | - | claude code (記録だけ) | なし |

Table: 群 M の課題

### 4.2. BL-099 端末の先行入力の破棄

**1. 疑似端末での自動テスト (Linux と macOS)**

- `internal/term` に、`FlushInput` のテストを加えます (`//go:build linux || darwin`)。疑似端末は、リポジトリがすでに依存している `github.com/creack/pty` で開きます。
- 手順: 疑似端末を開き、端末の側を非カノニカル モードにする (または、改行を含む入力を書く)。制御の側から `y\n` を書き、端末の側に届くまで待つ (読み取り可能になることを確かめる)。端末の側のファイルに `FlushInput` を呼ぶ。その後、制御の側から `n\n` を書き、端末の側から読んだ内容が `n\n` だけで、`y` を含まないことを確かめる。
- 待ちは、条件の成立を待つ形で書きます (固定の時間の `Sleep` に頼りません。開発ガイドのテストの規則)。

**2. Windows の実際のコンソールでの確認 (back-win のユーザーの手作業)**

claude code が、次の手順を back-win に依頼します。Windows PowerShell 5.1 と PowerShell 7.7.0 のそれぞれで行います。使う `backscratcher.exe` は、`main` からビルドしたもの (`make build` の `windows-amd64`) です。

1. 端末 1 で、前面のセッションを起動します。接続先は、同じ機械の `backscratcher.exe` を `--confirm fs_remove` で動かすものです (例: `backscratcher session start --session bl099 -- backscratcher.exe --mcp --confirm fs_remove`。正確なコマンドは、依頼の時点で claude code が `docs/ja/cli-without-mcp.md` の手順から作ります)。
2. 端末 2 で、一時ファイルを 3 つ作ります (`%TEMP%\bl099-1.txt` など)。
3. **先行入力**: 端末 1 で、確認が出ていない状態で `y` と Enter を入力します。続けて、端末 2 で `backscratcher call --session bl099 fs_remove path=...\bl099-1.txt` を実行します。期待する結果: 端末 1 に確認が表示され、入力を待つこと (承認にならないこと)。ファイルが残っていること。
4. **Enter だけでの拒否** (BL-098 の P-07): 手順 3 の確認に対して、Enter だけを入力します。期待する結果: 端末 2 の `call` が拒否のエラーと終了コード 1 で終わり、ファイルが残っていること。
5. **通常の承認**: 端末 2 で `bl099-2.txt` に対して同じ `call` を実行し、端末 1 に確認が出てから `y` と Enter を入力します。期待する結果: ファイルが削除されること。
6. 端末 1 のセッションを Ctrl+C で終了し、残った一時ファイルを消します。

- 結果 (PowerShell の版ごとの、手順 3〜5 の合否) を、全体管理文書の「反映と検証の記録」に残します。
- 手順 3 で承認になった場合 (先行入力が破棄されない場合) は、製品の不具合として、作業を止めて Q を追加します。

**3. 文書の更新**

- `docs/ja/cli-without-mcp.md` と `docs/en/cli-without-mcp.md` の検証済みの範囲に、次の行を置きます。既存の「前面のセッションの端末での確認 (承認・拒否)」の行は残します。

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| 確認の表示の前に入力された内容 (先行入力) を承認として扱わないこと (Linux、macOS) | 検証済 | 自動テスト (疑似端末)。WSL2、CI の ubuntu-latest と macos-latest |
| 同上 (Windows) と、Enter だけでの拒否 | 検証済 | Windows 11 の実際のコンソールでの対話入力 (Windows PowerShell 5.1、PowerShell 7.7.0)。ビルド番号は確認の時点のものを書きます |

Table: BL-099 で置く行

- Windows の確認を PR-11 のマージまでに実施できなかった場合は、Windows の行を「未検証」にして PR-11 をマージし、BL-099 の Windows の部分と P-07 を、この案件の残課題一覧へ転記します。

**変えるファイル**: `internal/term` の新しいテスト、`docs/ja/cli-without-mcp.md`、`docs/en/cli-without-mcp.md`。先行入力の破棄を説明するほかの文書 (`docs/*/tools.md` や `operations.md` の確認の説明) に検証の記載がある場合は、同じ内容にそろえます。

**受入条件**

- 新しいテストが、WSL2 と、CI の ubuntu-latest、macos-latest で成功すること (SKIP でないことを CI のログで確かめる)。`FlushInput` の呼び出しを外すとテストが失敗することを、手元で 1 回確かめること (PR の説明に記載)。
- Windows の手順 3〜5 の結果が、全体管理文書に記録されていること。
- 日英の文書の行が一致すること。CI の全ジョブが成功すること。

### 4.3. BL-101 OpenSSH 8.4 での ssh-pass

製品のコードは変えません。claude code が、podman の `docker.io/library/debian:11` のコンテナーで確かめます。

1. Linux の amd64 の `backscratcher` を、リポジトリの外へビルドします (`make build`、または `-o` でスクラッチのディレクトリを指定)。
2. `debian:11` のコンテナーに `openssh-client` と `openssh-server` を入れ、`ssh -V` が `OpenSSH_8.4p1` であることを確かめます。コンテナーの中で、パスワード認証だけを許す sshd と、試験用の利用者を用意します (外部への接続は、パッケージの導入だけです)。
3. 試験用の利用者のパスワードを、ssh-pass で保存します。
4. **既定**: `BACKSCRATCHER_SSH_ASKPASS_LEGACY` を設定せずに、ssh-pass を使う接続を実行します。期待する結果: 保存したパスワードが `ssh` に渡らないこと (接続がパスワードの問い合わせで失敗するか、端末での入力を求めること)。
5. **`BACKSCRATCHER_SSH_ASKPASS_LEGACY=1`**: 同じ接続を実行します。期待する結果: パスワード認証の問い合わせに答えて、接続が成功すること。
6. 手順 5 の設定のまま、既存の Oracle Linux 8.10 の行と同じ条件 (`PreferredAuthentications publickey,password` で、偽装した問い合わせにパスワードを渡さないこと) を確かめられる場合は、確かめます。試験用のサーバーを用意できない場合は、この条件を 8.4 では確かめていないことを、行に書きます。

- 手順は、既存の「OpenSSH 8.5 より前」の行 (Oracle Linux 8.10 の OpenSSH 8.0p1) を確かめた手順と同じ形にします。結果 (コマンドと要点の出力) を、全体管理文書の「反映と検証の記録」に残します。
- `docs/ja/ssh-password.md` と `docs/en/ssh-password.md` の検証済みの範囲の「OpenSSH 8.4 の実機での既定の無効と `BACKSCRATCHER_SSH_ASKPASS_LEGACY=1`」の行を、「検証済」と「podman のコンテナーの Debian 11 (OpenSSH 8.4p1、WSL2、amd64)」に書き換えます。対象の題は、「実機」を「OpenSSH 8.4 での」に直します (コンテナーでの確認のため)。
- 期待と違う結果になった場合は、製品の不具合として、作業を止めて Q を追加します。

**受入条件**

- 手順 2、4、5 の結果が、全体管理文書に記録されていること。
- 日英の文書の行が一致すること。`go test ./internal/doclinks` と CI の全ジョブが成功すること。
- 確認に使ったコンテナーとイメージが、確認の後に残っていないこと。

### 4.4. BL-124 sudo のコマンドの終了 (PR-07)

**1. 従来の sudo での CI**

- `.github/workflows/ci.yml` の `test` ジョブの「Test sudo with a password」の手順を、新しいジョブ `sudo` に移します。`sudo` ジョブは、行列 `os: [ubuntu-latest, ubuntu-24.04]` で、同じ手順を実行します (設計の選択。理由: 手順の定義を 1 か所に保ち、sudo-rs と従来の sudo の両方で同じテストを動かすため)。`build` ジョブの `needs` に `sudo` を加えます。
- 手順の先頭の `sudo --version | head -n 1` の出力で、`ubuntu-24.04` の sudo が従来の sudo (Todd Miller の sudo。`Sudo version 1.9.x`) であることを、最初の実行のログで確かめます。従来の sudo でなかった場合は、作業を止めて Q を追加します (代わりの案は、Debian 11 のコンテナーの中での実行です)。
- 従来の sudo で、既存の 4 つのテスト (`TestSudoPassword`、`TestSudoTimeoutKillsTheCommand`、`TestSudoCancelKillsTheCommand`、`TestSudoLeftRunning`) が、`use_pty` なしとありの両方で成功することを確かめます。失敗した場合は、製品の不具合の可能性があるため、作業を止めて Q を追加します。

**2. `pty` のジョブから起動した sudo の自動テスト**

- `internal/server/sudo_test.go` に、`TestSudoFromPTYJobIsStopped` を加えます。既存の sudo のテストと同じく、`BACKSCRATCHER_TEST_SUDO_PASSWORD` がある場合だけ実行します。
- 手順: `job_start` (`pty: true`) で `sudo -p 'bstest-password:' sleep 600` (目印になる引数を付けます) を起動する。`job_read` でパスワードの問い合わせを待ち、`job_write` でパスワードを送る。root の `sleep` が動いていることを確かめる。`job_stop` (既定) を呼ぶ。期待する結果: root の `sleep` のプロセスが、一定の時間の内になくなること。同じことを、`job_start` の `timeout_sec` の時間切れでも確かめます。
- CI の `sudo` ジョブの `run()` の `-test.run` に、このテストの名前を加えます。これで、`use_pty` なしとありの両方、sudo-rs と従来の sudo の両方で実行されます。
- root のコマンドが残った場合は、テストを通すための製品の変更をせずに、作業を止めて Q を追加します (残ることを制限として文書に書くか、直すかは、ユーザーの判断のため)。

**3. 文書の更新**

`docs/ja/development.md` と `docs/en/development.md` の「sudo のコマンドの終了」の表を、次のように直します。

- 表の見出しを、文書の規約のとおり `対象 | 状態 | 方法と環境` に直します (BL-140。日本語版の `検証状況` の列。英語版も `Status` であることを確かめます)。表の題 (`Table:`) は変えません。
- 「パスワードが必要な `sudo` での、タイムアウトとキャンセルの終了」と「`use_pty` を有効にした `sudo`」の行の環境に、従来の sudo (`ubuntu-24.04`、確かめた版) を加えます。「sudo-rs が `timestamp_timeout` と `use_pty` を適用したかは、個別には確かめていない」の記述は、従来の sudo で同じテストが通った場合に、従来の sudo での実行に置き換えます (Q-011 の Context)。
- 「`pty` のジョブから起動した `sudo` と `use_pty`」の行を、「検証済」と、自動テストの環境 (CI の `sudo` ジョブ、sudo-rs と従来の sudo の版) に書き換えます。
- 「パスワードが必要な `sudo` での、接続の終了時の終了」の行は、「未検証」のまま残します (Q-011 の H を実施しないため)。この項目は、この案件の残課題一覧へ転記します。
- 開発ガイドの CI の節に、`sudo` ジョブの説明を加えます。

**変えるファイル**: `.github/workflows/ci.yml`、`internal/server/sudo_test.go`、`docs/ja/development.md`、`docs/en/development.md`。

**受入条件**

- CI の `sudo` ジョブが、`ubuntu-latest` と `ubuntu-24.04` の両方で成功すること。ログで、`ubuntu-24.04` の sudo の版と、新しいテストを含む各テストが SKIP ではなく PASS であることを確かめ、全体管理文書に記録すること。
- `test` ジョブから sudo の手順がなくなり、`build` ジョブが `sudo` ジョブを待つこと。
- 日英の表の行が一致し、状態の列に「検証済」「未検証」だけがあること。CI の全ジョブが成功すること。
- この PR のマージで、対策元の BL-124 の経緯に結果を記載し (接続の終了時の終了が残るため、状態は「対応中」のまま)、この案件の残課題一覧の BL-140 を「解決済み」にします。

### 4.5. BL-125 svc_control の Windows のサービスでの時間切れ (PR-12)

**仕様 (テストだけ。製品のコードは変えません)**

- `internal/tools/admin_svc_windows_test.go` に、テスト専用のサービスを使うテスト `TestSvcControlWindowsServiceTimeout` を加えます。環境変数 `BACKSCRATCHER_TEST_WINDOWS_SERVICE=1` がある場合だけ実行し、ない場合は SKIP にします (名前は設計の選択。理由: Linux の `BACKSCRATCHER_TEST_SYSTEM_UNITS` と同じ形にするため)。
- テストのバイナリ自身を、サービスの本体として使います。`TestMain` (`internal/tools/main_test.go`) で、サービスとして起動されたことを判定し (専用の引数)、`golang.org/x/sys/windows/svc` でサービスとして動きます。サービスは、停止の要求を受けると `STOP_PENDING` を報告し、一定の時間 (10 秒) の後に停止します。
- テストの手順: 一意の名前 (`backscratcher-test-<プロセス ID>`) で、自身のバイナリを手動起動のサービスとして登録する。サービスを開始し、`RUNNING` を待つ。`svc_control` の `stop` を `wait_sec: 1` で呼ぶ。期待する結果: 出力が `in_progress` であること。その後、サービスが停止するまで待ち、`svc_control` の状態の取得で停止を確かめる。
- 後片付け: `t.Cleanup` で、サービスの停止を待ち、登録を削除します。テストの失敗と中断の後に同じ名前が残らないよう、開始の前にも、同じ接頭辞の残ったサービスを削除します。
- `.github/workflows/ci.yml` の `test` ジョブの「Test」の手順の `env` に、Windows の場合だけ `BACKSCRATCHER_TEST_WINDOWS_SERVICE: 1` を加えます (`BACKSCRATCHER_TEST_SYSTEM_UNITS` と同じ書き方)。
- windows-latest のランナーでサービスを登録できない場合 (権限、またはテストのバイナリの置き場所の制約) は、作業を止めて Q を追加します (代わりの案は、`test-bed` での手作業です)。

**文書の更新**: `docs/ja/tools.md` と `docs/en/tools.md` の「svc_control の検証状況」の表の「Windows の実際のサービスでの時間切れ (`in_progress`)」の行を、「検証済」と「自動テスト (テスト専用のサービスを登録する)。CI の windows-latest (Windows Server 2025)」に書き換えます。この表の見出しが文書の規約 (`対象 | 状態 | 方法と環境`) と違う場合は、あわせて直します。`docs/*/development.md` のテストの節に、環境変数 `BACKSCRATCHER_TEST_WINDOWS_SERVICE` の説明 (サービスを登録するため、管理者の権限が必要で、既定では実行しないこと) を加えます。

**変えるファイル**: `internal/tools/admin_svc_windows_test.go`、`internal/tools/main_test.go`、`.github/workflows/ci.yml`、`docs/ja/tools.md`、`docs/en/tools.md`、`docs/ja/development.md`、`docs/en/development.md`。

**受入条件**

- CI の windows-latest で、`TestSvcControlWindowsServiceTimeout` が SKIP ではなく PASS であること (ログで確かめ、全体管理文書に記録)。
- 環境変数のない実行 (back-win の非昇格の `go test ./internal/tools`) で、テストが SKIP になり、サービスが登録されないこと。
- テストの後、ランナーに `backscratcher-test-` で始まるサービスが残らないこと (テストの最後に確かめます)。
- `make vet-cross`、日英の文書の一致、CI の全ジョブが成功すること。

### 4.6. BL-111 と BL-127

**BL-111 (遅い SSH の経路での公平な送信)**: この案件では実施しません (Q-011 の G は選ばれませんでした)。文書の「未検証」の記載は変えません。案件の終わりに、対策元の内容のまま、この案件の残課題一覧へ転記します。

**BL-127 (`GOPROXY=direct` での取得の失敗)**: リポジトリでは対処しません (LADR-007)。コードと文書は変えず、PR も作りません。記録の置き場所は次のとおりです。

| 記録する内容 | 置き場所 |
| --- | --- |
| 原因 (Git の自動メンテナンスと、Go の浅い取得の競合と考えられること)、再現の条件 (WSL、go1.27.3、Git 2.56.0、3 回中 3 回の失敗)、回避の方法 (`GIT_CONFIG_COUNT=2`、`GIT_CONFIG_KEY_0=maintenance.auto`、`GIT_CONFIG_VALUE_0=false`、`GIT_CONFIG_KEY_1=gc.auto`、`GIT_CONFIG_VALUE_1=0` で 2 回中 2 回の成功) | 簡易 ADR の LADR-007 (記録済み) |
| 確認のコマンドと結果 | 全体管理文書の「反映と検証の記録」(記録済み) |
| 閉じた理由 (原因がリポジトリの外にあり、案内している導入の方法に影響しないこと) と、上の記録への参照 | 対策元の残課題一覧の BL-127 の「継続作業での経緯と対処」 |

Table: BL-127 の記録

- 対策元の BL-127 は、第 4 章の承認の後、検討文書の PR のマージの時点で「クローズ (対処不要)」にします。
- `docs/` と `README.md` には書きません。上流への報告は行いません。

## 5. 群 N 扱いの判断と文書への反映

### 5.1. 課題と委譲先

| 課題 ID | 内容 | 難易度 | 委譲先 | PR |
| --- | --- | --- | --- | --- |
| BL-096 | arm64 の CI と、U-01〜U-03 の文書 | 中 | grok (CI)、agy (文書の表) | PR-03 |
| BL-096 | U-04 の自動テストと文書 | 中 | grok | PR-14 |
| BL-096、BL-098 | U-05、U-06 の検証 (claude code)、U-20 の制限、P-01〜P-06 の追記 | 文章 | claude code (検証)、agy (文書) | PR-15 |
| BL-097 | 未実装と読める制限の 17 項目 | - | claude code (記録だけ) | なし |

Table: 群 N の課題

- 対策元の BL-096 は PR-15 のマージで、BL-098 は PR-15 のマージと P-07 の確認 (PR-11) の両方の完了で、「解決済み」にします。
- 項目の ID (U-、L-、P-) と、項目ごとの文書の行は、検討用 Markdown の [Q-013](261208-backlog-iteration3-discussion.md#q-013-bl-096-の未検証の項目の分類)、[Q-014](261208-backlog-iteration3-discussion.md#q-014-bl-097-の未実装の制限の分類)、[Q-015](261208-backlog-iteration3-discussion.md#q-015-bl-098-の過去の記録の項目の分類) の表にあります。行番号は `main` の `c37f407` のものです。作業の時点の行は、項目の内容で探します。

### 5.2. BL-096 未検証の項目

**項目ごとの最終の扱い**

| ID | 項目 | 扱い | 結果の置き場所 |
| --- | --- | --- | --- |
| U-01 | arm64 の Linux での主なツール | 検証 (PR-03) | 該当の文書の行を、「自動テスト (CI の `ubuntu-24.04-arm`): 検証済」と「arm64 の実機への SSH 経由の接続: 未検証」に書き分ける |
| U-02 | Windows Server | 検証 (PR-03。文書の修正だけ) | 自動テストの環境に「Windows Server 2025 (CI の windows-latest)」と明記。SSH 経由の実機と各スキルは「未検証」のまま |
| U-03 | macOS の arm64 での自動テスト | 検証 (PR-03。文書の修正だけ) | 「CI の macos-latest」の環境に arm64 と明記 |
| U-04 | `env_init` と `env_clear` を非公開にした構成での、起動時の初期化の失敗 | 検証 (PR-14) | `operations.md` と `session-env.md` の行を「検証済」に |
| U-05 | `authorized_keys` の `command=` と `ForceCommand` による起動コマンドの固定 | 検証 (PR-15) | 同上の文書の行を「検証済」に |
| U-06 | セッション環境の、SSH 経由の Linux の接続先 | 検証 (PR-15) | `session-env.md` の行を「検証済」に (コンテナーと明記) |
| U-07 | OpenSSH 8.4 での ssh-pass | 検証 ([4.3](#43-bl-101-openssh-84-での-ssh-pass)) | `ssh-password.md` |
| U-08 | `svc_control` の Windows のサービスでの時間切れ | 検証 ([4.5](#45-bl-125-svc_control-の-windows-のサービスでの時間切れ-pr-12)) | `tools.md` |
| U-09 | sudo のコマンドの終了の 2 行 | `pty` のジョブの行は検証、接続の終了時の行は未検証のまま ([4.4](#44-bl-124-sudo-のコマンドの終了-pr-07)) | `development.md`。接続の終了時の行は残課題へ |
| U-20 | ブラウザーの中の Web 拡張 | 対象外 (PR-15) | `remote-dns.md` の検証済みの範囲から行を消し、制限に書く |
| U-10、U-11 | Docker Engine、`kubectl` と Kubernetes | 維持 | 受け皿の 4 |
| U-12、U-13、U-17、U-21 | Windows の接続先と Windows の手元の残り | 維持 | 受け皿の 3 |
| U-14、U-15 | macOS の実機と `fetch.sh` の macOS | 維持 | 受け皿の 1 |
| U-16 | arm64 の実機での各スキルと、Windows の arm64 | 維持 | 受け皿の 2 |
| U-18、U-19、U-23、U-24 | Basic 以外のプロキシと cntlm、Copilot の内部の名前解決、Copilot と BYOK の残り、各エージェントの配置と認証 | 維持 | 受け皿の 4 |
| U-22、U-25 | ブラウザーの code-server と手元の VS Code、VS Code の実際のクライアントが要る項目 | 維持 | 受け皿の 5 |

Table: U-01〜U-25 の最終の扱い

**受け皿 (この案件の残課題一覧へ転記する 5 項目)**

「維持」の項目は、文書の「未検証」の行を正とし、この案件の残課題一覧には、必要な環境ごとに次の 5 項目として起票します (課題 ID は、残課題一覧の再構築の時点で採番します)。BL-098 の P-01〜P-06 で追記する行も、ここに含めます。

| 受け皿 | 必要な環境 | 含める項目 |
| --- | --- | --- |
| 1 | macOS の実機 | U-14、U-15 |
| 2 | arm64 の実機 | U-01 の実機の部分、U-16 |
| 3 | Windows の接続先の残り | U-02 の実機の部分、U-12、U-13、U-17、U-21、P-02、P-03、P-04 |
| 4 | 外部のサービスとサインイン (コンテナーの実行環境を含む) | U-10、U-11、U-18、U-19、U-23、U-24、P-05、P-06 |
| 5 | ユーザーの VS Code の操作 | U-22、U-25、P-01 |

Table: 未検証の項目の受け皿

- U-10 と U-11 を受け皿の 4 に含めるのは、設計の選択です (理由: Q-013 の 5 項目に「コンテナーの実行環境」がなく、どちらも外部の実行環境の用意が要るため)。

**PR-03: arm64 の CI と、U-01〜U-03**

- `.github/workflows/ci.yml` の `test` ジョブの行列を `os: [ubuntu-latest, ubuntu-24.04-arm, windows-latest, macos-latest]` にします。
- Linux だけの手順 (「Check skill script modes」「Check text encoding」「Vet for other OSes」「Race check」「Install govulncheck」「Vulnerability check」) の条件を、`runner.os == 'Linux'` から `matrix.os == 'ubuntu-latest'` に変えます。`ubuntu-24.04-arm` では、「Vet」と「Test」だけを実行します。「Test」の `BACKSCRATCHER_TEST_SYSTEM_UNITS` は、`ubuntu-latest` だけに設定します (設計の選択。理由: Q-016 の「Linux だけの手順は ubuntu-latest だけ」に合わせ、arm64 のジョブを配布しているバイナリの自動テストに絞るため)。
- 行列のコメントを、arm64 を含む内容に直します。`windows-11-arm` は加えません。
- `ubuntu-24.04-arm` でだけ失敗するテストが見つかった場合は、テストを飛ばす変更をせずに、作業を止めて Q を追加します。
- 文書: `docs/*/development.md` の CI の節に arm64 のジョブを加えます。U-01〜U-03 の行 (Q-013 の表の文書と行) を、上の表の「結果の置き場所」のとおりに直します。1 つの行に、状態の違う対象が混ざる場合は、行を分けます。

**受入条件 (PR-03)**

- CI の `test (ubuntu-24.04-arm)` が成功し、ログの `go env GOARCH` 相当の表示 (またはランナーの表示) で arm64 であることを確かめ、全体管理文書に記録すること。
- `test (ubuntu-latest)` で実行される手順が、変更の前と同じであること (手順の名前の一覧を比べる)。
- U-01〜U-03 の対象の文書で、日英の行が一致し、状態の列に「検証済」「未検証」だけがあること。CI の全ジョブが成功すること。

**PR-14: U-04 の自動テスト**

- 対象は、`env_init` と `env_clear` を公開しない構成 (`--read-only`、または `--tools` でこの 2 つのツールを含まない指定) で、起動時の初期化 (`--init-shell` と `--init-command`) が失敗した場合の動作です。
- 期待する動作は、`docs/ja/session-env.md` の制限のとおりです。テストは、失敗するコマンド (終了コードが 0 でないもの) を `--init-command` に指定し、次を確かめます。
    - 接続そのものは成立し、`sys_get_info` の `session_env.state` が `failed` であること。
    - `exec_run` と `job_start` が、エラーを返し続けること。
    - ツールの一覧に `env_init` と `env_clear` がなく、呼び出しても回復できないこと。
    - セッション環境に依存しないツール (`fs_read` など) は、使えること (文書に記述がある場合だけ確かめます)。
- テストは、既存の起動時の初期化のテスト (インメモリの MCP 接続) と同じ形で、同じパッケージに置きます。
- 文書の記述と実際の動作が違った場合は、どちらを直すかを決めるため、作業を止めて Q を追加します。
- `docs/*/operations.md` と `docs/*/session-env.md` の U-04 の行を、「検証済」と「自動テスト (インメモリの MCP 接続)。WSL2 と、CI のうちテストが動く OS」に書き換えます。

**受入条件 (PR-14)**

- 新しいテストが CI で SKIP ではなく PASS であること。日英の行が一致すること。CI の全ジョブが成功すること。

**PR-15 のうち U-05、U-06、U-20**

- **U-05**: claude code が、podman の sshd のコンテナー (Oracle Linux 10) で確かめます。`authorized_keys` の `command="<配置先>/backscratcher --mcp <オプション>"` と、`sshd_config` の `Match User` と `ForceCommand` のそれぞれで、文書 (`docs/ja/operations.md` の該当の手順) のとおりに設定します。期待する結果: `bridge` で接続でき、手元から別のコマンドや別のオプションを指定しても、固定したコマンドとオプションで起動すること (たとえば、手元から `--read-only` を外しても、変更系のツールが公開されないこと)。
- **U-06**: 同じコンテナーへ SSH 経由で接続し、セッション環境 (`env_init`、`exec_run` への反映、`env_clear`、接続の終了での破棄) が、文書 (`docs/ja/session-env.md`) のとおりに動くことを確かめます。環境は「podman のコンテナー (OS とその版、OpenSSH の版)、WSL2 から SSH」と書き、実機ではないことが分かるようにします。
- **U-20**: `docs/*/remote-dns.md` の検証済みの範囲から「ブラウザーの中の Web 拡張」の行を消し、制限に「ブラウザーの中で動く Web 拡張の名前解決は、接続先のプロセスではないため、対象外です」という内容の項目を加えます。
- U-05 と U-06 の結果 (コマンドと要点の出力) を、全体管理文書の「反映と検証の記録」に残します。期待と違う結果になった場合は、作業を止めて Q を追加します。

### 5.3. BL-097 未実装と読める制限

製品のコードと文書は変えません。PR も作りません。

| ID | 扱い |
| --- | --- |
| L-09 (agy と Grok の配布元を「追記します」としている) | 解決済み (該当の記述が、いまの `coding-agents.md` にありません) |
| L-01〜L-08、L-10〜L-17 (16 項目) | 制限として維持します。文書の制限の記述は変えません。実装の候補としての起票はしません |
| 対策元が「設計上の境界」とした 13 項目 | 何もしません |

Table: L-01〜L-17 の最終の扱い

- 記録の置き場所: 対策元の残課題一覧の BL-097 の「継続作業での経緯と対処」に、項目ごとの扱いは Q-014 の表と LADR-008 にあること、L-09 が解決済みであること、16 項目を制限として維持することを書きます。
- 対策元の BL-097 は、第 5 章の承認の後、検討文書の PR のマージの時点で「解決済み」にします。
- BL-052 (L-02 の誤解を生むエラーの文) と、U-04 (L-16 の失敗の動作の検証) は、それぞれの節で扱います。

### 5.4. BL-098 過去の記録の項目

**項目ごとの最終の扱い**

| ID | 項目 | 扱い | 文書と置き場所 |
| --- | --- | --- | --- |
| P-01 | Copilot CLI の `still waiting on ide` が解消するか | 「未検証」の行を追記 (PR-15) | `vscode-remote-ssh.md` の検証済みの範囲 |
| P-02 | Windows の remote-dns の、IPv6 だけの環境 | 同上 | `remote-dns.md` の Windows の検証済みの範囲の表 |
| P-03 | Windows の remote-dns の、単一ラベルの名前 | 同上 | P-02 と同じ表 |
| P-04 | Windows の管理者でない接続ユーザーの、パスワード認証でのログオン | 同上 | `user-guide.md` の Windows の接続先の「未検証」の行に加える |
| P-05 | Linux の画面の中の Copilot Chat での、補助用のモデル | 同上 | `coding-agents.md` の BYOK の検証済みの範囲の表 |
| P-06 | code-server のターミナルでの、BYOK を使う対話モードの Copilot CLI | 同上 | P-05 と同じ表 |
| P-07 | Windows の前面のセッションの確認での、Enter だけによる拒否 | 検証 ([4.2](#42-bl-099-端末の先行入力の破棄) の手順 4) | `cli-without-mcp.md` (PR-11) |
| P-08〜P-11 | 原因の探究 (P-08、P-09)、過去の作業の記録 (P-10)、`AGENTS.md` の規則の追加 (P-11) | 何もしません | なし |
| 表 1 の項目 | Q-013 と Q-014 の ID に対応する項目 | [5.2](#52-bl-096-未検証の項目) と [5.3](#53-bl-097-未実装と読める制限) の扱いのとおり | - |

Table: P-01〜P-11 の最終の扱い

**PR-15 のうち P-01〜P-06**

- 追記する行は、3 列 (`対象 | 状態 | 方法と環境`) で、状態は「未検証」、方法と環境は「なし」です。対象の題には、利用者が出会う条件を書きます (例: 「Windows: IPv6 だけの環境での名前解決」)。過去の記録への参照、日付、経緯は書きません (`AGENTS.md` の文書の規約)。
- 追記の前に、同じ内容の行がすでにないことを確かめます。ある場合は、追記しません。
- 日本語版に追記し、同じコミットで英語版に反映します。

**受入条件 (PR-15)**

- U-05 と U-06 の結果が、全体管理文書に記録されていること。確認に使ったコンテナーが、確認の後に残っていないこと。
- U-05、U-06、U-20、P-01〜P-06 のそれぞれについて、変えた文書と行を PR の説明に表で記載すること。
- 変えた表の状態の列に「検証済」「未検証」だけがあること。日英の行が一致すること。`go test ./internal/doclinks`、`make check-encoding`、CI の全ジョブが成功すること。

## 6. 知見の反映計画

この案件で得た知見のうち、将来も必要なものを、次の正本へ反映します。各課題の PR に含めます。

| 知見 | 反映先 |
| --- | --- |
| CI の `test` ジョブは arm64 の Linux でも動き、Linux だけの検査は ubuntu-latest だけで動く | 開発ガイドの CI の節 (PR-03) |
| sudo のテストは、sudo-rs と従来の sudo の両方で、専用のジョブで動く | 開発ガイドの CI の節と sudo の表 (PR-07) |
| Windows のサービスを登録するテストは、環境変数で有効にする | 開発ガイドのテストの節 (PR-12) |
| ヘルプのトピックの項目名は、スキーマと一致することをテストで確かめる | 開発ガイドの「ツールの追加」(PR-02) |
| `exclude_dirs` の規則 (空でない配列は既定値への追加、`[]` は除外なし、起点は除外しない) | `tools.md`、`help/search.md`、`walkFiles` のコメント (PR-10) |
| 読み取りの `sha256` を書き込みの `expect_sha256` に渡す使い方と、検出であり排他ではないこと | `tools.md`、`help/files.md`、`help/edit.md` (PR-06) |
| 終了したセッションの理由は `session logs` で読む | `cli-without-mcp.md`、`backscratcher-cli/SKILL.md` (PR-09) |

Table: 知見の反映先

- BL-127 の原因と回避の方法は、案内している導入の方法に影響しないため、正本には反映しません ([4.6](#46-bl-111-と-bl-127))。

## 7. 残課題一覧の更新

### 7.1. 対策元の残課題一覧

対象は `261207-multi-agent-iteration2-backlog.md` です。

- **この文書の作成の時点**: 実施の対象の課題の状態を「対応中」にし、「継続作業での経緯と対処」に、この文書の該当節と対策の方針を記載します。BL-111 は、実施しないため「検討中」のまま、方針 (未検証のまま転記) を記載します。
- **PR のマージの時点**: 該当の課題の状態を次の表のとおりにし、「継続作業での経緯と対処」に、PR の番号と結果を記載します。

| 課題 | 状態を変える時点 | 新しい状態 |
| --- | --- | --- |
| BL-136 | PR-01 のマージ | 解決済み |
| BL-114 | PR-02 のマージ | 解決済み |
| BL-039、BL-052、BL-046、BL-053 | PR-04、PR-05、PR-06、PR-09 のマージ | 解決済み |
| BL-047 | PR-10 のマージ (PR-08 のマージでは経緯だけを追記) | 解決済み |
| BL-099 | PR-11 のマージ | 解決済み (Windows の確認を実施できなかった場合は「対応中」のままにし、案件の終わりに「次フェーズへ転記」) |
| BL-101、BL-125 | PR-13、PR-12 のマージ | 解決済み |
| BL-124 | PR-07 のマージ | 「対応中」のまま経緯を追記。案件の終わりに「次フェーズへ転記」(接続の終了時の終了が未検証のまま残るため) |
| BL-127、BL-097 | 章の承認の後の、検討文書の PR のマージ | BL-127 は「クローズ (対処不要)」、BL-097 は「解決済み」 |
| BL-096 | PR-15 のマージ | 解決済み (維持の項目は受け皿へ転記) |
| BL-098 | PR-15 のマージと、P-07 の確認の完了 | 解決済み |
| BL-111 | 第 3 ゲートの前の整理 | 次フェーズへ転記 (この案件の残課題一覧へ転記) |

Table: 対策元の課題の状態の更新

- 状態の語は、これまでの残課題一覧で使われている語 (「解決済み」「クローズ (対処不要)」「次フェーズへ転記」) を使います。
- 作業を止めて Q を追加した課題は、Q の解決まで「対応中」のままにします。
- **案件の終わり (第 3 ゲートの前)**: 対象外の 8 件 (群 L の BL-045、BL-048、BL-049、BL-050、BL-051、BL-113、群 G の BL-119、BL-123) と、残りのある課題 (BL-111、BL-124 など) を、この案件の残課題一覧へ転記し、対策元の状態を「次フェーズへ転記」にして転記先を記載します。対策元の全項目が、解決または転記で片付いた時点で、対策元の案件の記録を `docs/prompts/past/` へ移します (`AGENTS.md` の規則)。

### 7.2. この案件の残課題一覧

対象は `261208-backlog-iteration3-backlog.md` です。作業中に気付いた事項を随時追記し、第 3 ゲートの前に再構築します。再構築の後に載る項目は、次のとおりです。

| 項目 | 由来 |
| --- | --- |
| 群 L の 6 件、群 G の 2 件 | 対策元からの転記 (Q-001 で対象外) |
| BL-111 | 対策元からの転記 (Q-011 の G を実施しない) |
| BL-124 の残り (パスワードが必要な sudo での、接続の終了時の終了) | 対策元からの転記 (Q-011 の H を実施しない) |
| 未検証の項目の受け皿の 5 項目 | [5.2](#52-bl-096-未検証の項目) |
| BL-141 (macOS の amd64 のバイナリに自動テストがない) | この案件の調査で摘出 (対策しない) |
| 作業中に見つかり、この案件で解決しなかった事項 | 随時追記 |

Table: 再構築の後の残課題

- BL-138 と BL-139 は PR-02 で、BL-140 は PR-07 で解決し、再構築の時点で除きます。
- BL-099 の Windows の確認を実施できなかった場合は、その部分と P-07 を加えます。

## 8. 設計の選択と確認事項

### 8.1. 設計の選択

Q で決まっていない細部について、この文書が選んだ内容です。第 2 ゲートの承認は、これらを含みます。変えたい点があれば、章の承認の際に指摘してください。

| 節 | 選んだ内容 |
| --- | --- |
| 1.1 | 「grok では能力が足りない」の判定を、2 回の手直しで解消しない場合とする |
| 1.4、3.1 | BL-047 を 2 つの PR (ファイル、検索) に分ける。BL-096 を 3 つの PR に分け、BL-098 の追記を 3 つ目に含める |
| 1.5 | PR-10 の題名を `feat(search)!:` とし、リリース ノートに載せる文を PR の説明と全体管理文書に残す |
| 3.2 | ヘルプの項目名とスキーマの一致を確かめる自動テストを加える |
| 3.3 | 終了しているジョブへの `job_stop` は `signal` を記録しない |
| 3.4 | 方式の名前から制御文字を取り除く |
| 3.5 | ファイルがない場合と形式が違う場合のエラーの文。`fs_write` のすべての `mode` と `fs_edit` の `dry_run` で照合する。照合は確認の前に行う |
| 3.6 | 負の `offset` のエラーの文。`next_offset` は先頭からの位置。`fs_chmod` の `perm` の検査は `fs_write` と同じ。出力は `path` と `mode` |
| 3.7 | `include` と `exclude` の両方に一致する場合は除外する。`details` で情報を取得できない項目は `skipped` に数える。`exclude` は `fs_manifest` に加えない |
| 3.8 | ログがない場合の文。改名に失敗した場合は、切り詰めて開始を続ける |
| 4.4 | sudo の手順を、行列を持つ `sudo` ジョブに移す。BL-140 (表の見出し) を同じ PR で直す |
| 4.5 | 環境変数の名前 `BACKSCRATCHER_TEST_WINDOWS_SERVICE` |
| 5.2 | arm64 のジョブでは「Vet」と「Test」だけを実行する。U-10 と U-11 を受け皿の 4 に含める |

Table: 設計の選択

### 8.2. 確認事項

ユーザーの判断が必要で、この文書では決められなかった事項は、ありません。

次の事項は、実施の中で結果が期待と違った場合に、作業を止めて Q を追加します (この文書では、結果を仮定していません)。

- `ubuntu-24.04` のランナーの sudo が従来の sudo でない場合 ([4.4](#44-bl-124-sudo-のコマンドの終了-pr-07))。
- `pty` のジョブから起動した root のコマンドが、`job_stop` または時間切れの後に残る場合 ([4.4](#44-bl-124-sudo-のコマンドの終了-pr-07))。
- windows-latest のランナーで、テスト専用のサービスを登録できない場合 ([4.5](#45-bl-125-svc_control-の-windows-のサービスでの時間切れ-pr-12))。
- `ubuntu-24.04-arm` でだけ失敗するテストがある場合 ([5.2](#52-bl-096-未検証の項目))。
- Windows のコンソールで、先行入力が承認として扱われる場合 ([4.2](#42-bl-099-端末の先行入力の破棄))。
- OpenSSH 8.4 での ssh-pass、起動コマンドの固定、起動時の初期化の失敗が、文書の記述と違う動作をする場合 ([4.3](#43-bl-101-openssh-84-での-ssh-pass)、[5.2](#52-bl-096-未検証の項目))。
- grok と agy の両方が上限の目安に達した場合、または両方で能力が足りない場合 ([1.1](#11-役割と委譲))。

## 9. 追加分 (第 3 ゲートの前のユーザーの指示)

ユーザーの指示「今回新しく記録したもので、追加の簡単な Q で済むものは対策してしまいましょう」により、Q-020〜Q-025 を追加しました。Q-025 の回答で、この章の内容は承認済みです。PR は課題ごとに分けます。

| 番号 | 課題 | 内容 | 委譲先 | 受入条件 |
| --- | --- | --- | --- | --- |
| PR-16 | BL-148 (Q-020) | `docs/ja/development.md` と `docs/en/development.md` の「ツールの追加」の手順に、ヘルプのトピックに書く項目名をスキーマと一致させること、`TestHelpLimitFieldsAreSchemaFields` で確かめられることを 1 文で加える | agy | 日英が一致し、`go test ./internal/doclinks` が成功する |
| PR-17 | BL-141 (Q-022) | `.github/workflows/ci.yml` の `test` ジョブの行列に `macos-26-intel` を加え、開発ガイドの CI の節と、関係する文書の検証済みの範囲の macOS の行に反映する | grok | `test (macos-26-intel)` が成功する。失敗するテストが出た場合は、止めて確認する |
| PR-18 | BL-146 の U-10 (Q-023) | CI の `skills` ジョブ (`ubuntu-latest`) に、Docker Engine でコンテナーを起動し、`docker cp` で配置して `backscratcher bridge -- docker exec -i ...` 経由で `exec_run` と `fs_read` を呼ぶ手順を加える。`container.md` の「Docker (Docker Engine)」の行を「検証済」にする | grok | 手順が CI で成功し、ログに Docker Engine の版が出る |
| PR-19 | BL-149 (Q-021) | 偽装した問い合わせを送る試験用のサーバー (リポジトリには入れない) で、Debian 11 の OpenSSH 8.4p1 から `BACKSCRATCHER_SSH_ASKPASS_LEGACY=1` と `PreferredAuthentications publickey,password` で接続し、保存したパスワードが渡らないことを確かめる。合格なら `ssh-password.md` の 8.4 の行から「未確認」を消す | サーバーは grok、実行と判定は claude code | サーバーが受け取った応答に、保存したパスワードが含まれない |
| PR-20 | BL-145 の U-12、U-13 (Q-024) | back-win が、U-12 (Windows の接続先での PowerShell 7 などのクライアント経由のプロキシ) と U-13 (Windows の手元から ssh 経由での `session` と `call`) を確かめ、claude code が結果で `client-proxy.md` と `cli-without-mcp.md` の行を書き換える | back-win、文書は claude code | 結果が記録され、行が結果どおりになる |

Table: 追加分の PR

- BL-143 (macOS の実機での未検証の項目) は、ユーザーの指示で対象外としてクローズします。文書の「未検証」の行は、正しい記述なので残します。
- 委譲の制限 (grok、agy の利用の上限) は、第 1 章と同じです。
