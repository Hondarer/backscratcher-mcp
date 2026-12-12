<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-12 12:19:43 JST
最終更新エージェント: claude code (session_01KJc53T4iC8qNguacpVdfYs)
稼働 OS: Linux (WSL)
上流文書: 261211-backlog-iteration8-overview.md (全体管理文書)、261211-backlog-iteration8-discussion.md (検討用 Markdown)、261211-backlog-iteration8-lightadr.md (簡易 ADR)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認し、決定事項を簡易 ADR で、判断の経緯を検討用 Markdown の Q&A で確認します。存在しない場合は、この文書を単体の最終仕様として扱います。
-->

# 261211 残課題対策 8 最終仕様

ファイル名: `261211-backlog-iteration8-design.md`

この文書は、残課題 BL-179 (転送のシンボリック リンクと、転送先にだけある項目の削除)、BL-180 の M-02 と M-03、BL-181、BL-182、BL-183 の対策と、リリースの最終仕様です。第 1 章は共通の進め方、第 2 章から第 8 章は課題ごとの仕様、第 9 章はリリース、第 10 章は知見の反映計画、第 11 章は残課題一覧の扱いです。

確認で決まっていない細部のうち、既存の実装や規約から選べるものは、この文書が選んだ内容を「設計の選択」と書き、第 12 章に一覧にしています。行番号とコードの引用は `main` の `4106a5f` のものです。作業の時点の行は、内容で探します。

## 1. 共通の進め方

### 1.1. 役割と委譲

作業の立案、管理、レビュー、マージは、まとめ役の claude code が行います。実装と調査は、codex を優先して委譲します (ユーザーの指示「ここからの作業はcodexを優先使用すること。」)。codex の利用の上限に達した場合は、claude code (まとめ役、またはそのサブエージェント) が引き継ぎます。

| 区分 | 担当 |
| --- | --- |
| PR の実装 (PR-01〜PR-09)、BL-182 の調査 (第 6 章)、M-02 の条件の調査 (7.2 節) | codex (`codex exec`)。モデルと推論の度合いは、次の「codex の利用基準」の表による。まとめ役がレビューする |
| CI での調査 (INV-01)、リリース (REL-01)、CI の失敗の手直し、commit と push | まとめ役の claude code |
| 手元の VS Code の操作 (OPS-01) | ユーザー。まとめ役が手順を示し、接続先の確認を行う |
| test-bed の中での操作 (OPS-02) | test-bed の中の Claude Code のセッション (`test-bed-admin`)、またはユーザー。まとめ役が、セッション間の通信で依頼する |
| test-bed のチェックポイントの作成、復元、削除 (OPS-02) | Hyper-V のホストの側の Claude Code のセッション `back-sub-win`。まとめ役が依頼する。`back-sub-win` は、実行の前に、そのセッションのユーザーに確認を取る |

Table: 担当

codex の利用基準 (2026-12-12 の時点の公開の評価と、手元の codex で使えるモデルから決めた。設計の選択 11):

| 区分 | 該当する作業 | モデル | 推論の度合い (`-c model_reasoning_effort=`) |
| --- | --- | --- | --- |
| 難 | PR-01〜PR-03 (転送の安全の検査と削除)、PR-05〜PR-08 (競合の調査と修正)、INV-01 の結果の分析 | `gpt-6.3-astra` | `high`。競合の筋道の調査 (第 6 章の 1) は `xhigh` |
| 中 | PR-04 (CI の再試行)、PR-09 (文書の反映)、M-02 の条件の調査 (7.2 節) | `gpt-6.2-sol` | `medium` |
| レビューの補助 | PR-03 (削除) の差分の、まとめ役のレビューの前の点検 | `gpt-6.3-astra` | `medium` (ユーザーの指示「レビュー補助であれば6.3 astra のmediumで充分では」による) |

Table: codex の利用基準

- 根拠:
    - `gpt-6.3-astra` は、Artificial Analysis の Coding Agent Index (Codex の環境) で 55 (`gpt-6.2-astra` は 53)、Terminal-Bench 4.1 で 63.6% (同じ評価者。OpenAI の自己申告は 67.3%) と、`gpt-6.2-astra` より高く報告されています。トークンの単価は `gpt-6.2-astra` と同じ (入力 27.2 万トークンまで) です。手元の `codex exec -m gpt-6.3-astra` で応答が返ることを確かめました。
    - `gpt-6.2-astra` は、複数のファイルにまたがる不具合の修正、リポジトリについての質問 (59 対 46)、コードレビューの不具合の検出 (96% 対 84%) で `gpt-6.2-sol` より良いと報告されており、astra の系統を難の作業に当てます。
    - `gpt-6.2-sol` は、トークンあたりの費用が astra のおよそ 4 分の 1 で速く、日常の作業に向くとされています。
- 難の作業で、`gpt-6.3-astra` が 2 回の手直しでも受入条件を満たせない場合は、1.1 節のとおり、まとめ役 (claude code) に切り替えます。
- 費用の目安を超えそう (codex の 5 時間の上限の 8 割) な場合は、難の作業を優先し、中の作業を claude code に回します。

- codex は `codex exec --dangerously-bypass-approvals-and-sandbox` で、PR ごとの作業ツリーの中で動かします。commit と push は、まとめ役が行います。
- codex への指示には、課題 ID、この文書の該当の節、受入条件、`AGENTS.md` の規約 (UTF-8 / LF、日本語版を先に編集して英語版へ同じコミットで反映、`go build` の出力の扱い、文書の規約)、`docs/ja/development.md` の設計上の約束を含めます。
- 実装は、PR ごとに `git worktree` で分けた作業ツリー (`/home/user/backscratcher-mcp-wt/bl-NNN-<短い名前>`) とブランチで行います。ブランチ名は、機能の追加が `feat/bl-NNN-<短い名前>`、修正が `fix/bl-NNN-<短い名前>`、テストと CI だけが `test/bl-NNN-<短い名前>` または `ci/bl-NNN-<短い名前>`、文書だけが `docs/bl-NNN-<短い名前>` です。
- 委譲先が、同じ PR で 2 回の手直しを依頼しても受入条件を満たせない場合は、まとめ役が実装または仕上げを行います。切り替えは全体管理文書に記録します。
- この文書にない仕様の判断が必要になった場合は、作業を止め、検討用 Markdown に新しい Q を追加してユーザーに確認します。この文書が「Q で確認する」と書いた場合も同じです。
- 全体管理文書の作業 WBS、経緯、反映と検証の記録と、残課題一覧 (対策元とこの案件) は、PR の作成、マージ、確認のたびに、まとめ役が更新します。

### 1.2. Pull Request とマージ

- コミットと PR の題名は、既存の形 (`feat(<範囲>): ... (BL-NNN)`、`fix(<範囲>): ...`、`test(<範囲>): ...`、`ci: ...`、`docs(<範囲>): ...`) に合わせます。PR の説明には、課題 ID、変更の要約、受入条件ごとの確認の結果を記載します。
- まとめ役は、自身のレビューで指摘が残っていないことと、CI の全ジョブの成功を確かめてから、PR をマージします。CI の失敗が変更と無関係に見える場合も、失敗したテストの名前と出力を全体管理文書に記録してから、失敗したジョブを 1 回だけ再実行します。再び失敗した場合は、マージせずに原因を調べます。再実行で成功した失敗は、BL-182 の対象のテストなら第 6 章の調査に加え、ほかはこの案件の残課題一覧に追記します。
- 文書を変える PR は、プッシュの前に `go test ./cmd/backscratcher ./internal/doclinks` と `make check-encoding check-modes` を実行します。
- ツールの引数と出力を変える PR、ツールを加える PR は、スキーマの説明 (`jsonschema` のタグ)、ツールの説明、`help_get` の該当のトピック (`internal/tools/help/*.md`)、日英の文書を、同じ PR で更新します。ツールの追加と変更の手順 (`docs/ja/development.md` の「ツールの追加」) のテストも通します。
- 文書には、変更の前の動作と、作業の経緯を書きません。日本語版 (`docs/ja/`) を先に編集し、同じコミットで英語版 (`docs/en/`) へ反映します。
- 互換性に関わる変更は、2.7 節 (接続先と手元の版、`fs_manifest` の件数の数え方、転送の結果の変化) に挙げたものだけです。ほかに必要だと分かった場合は、作業を止めて Q を追加します。

### 1.3. 検証の環境

| 環境 | 用途 |
| --- | --- |
| WSL2 (Linux 6.18.58.1-microsoft-standard-WSL2、amd64、Oracle Linux 8.10、論理 CPU 72) | `go vet`、`go test`、`make check-encoding check-modes`、文書のリンクの検査、BL-182 の負荷をかけた繰り返し。Go は `go.mod` の `toolchain` の版 (go1.27.5) |
| GitHub Actions | PR の CI。Windows は `windows-latest`、macOS は `macos-latest` と `macos-26-intel`、arm64 の Linux は `ubuntu-24.04-arm`。INV-01 と、Windows のテストの繰り返し |
| ユーザーの Windows 11 の VS Code 1.150.0 と、WSL の Podman のコンテナー (Oracle Linux 9) | OPS-01 (第 7 章) |
| test-bed (Hyper-V の仮想マシン。名前は `test-bed`、Windows 11 Enterprise) | OPS-02 (第 8 章) |

Table: 検証の環境

- バイナリーが必要な検証では、`make build` (`dist/`)、または `-o` でリポジトリの外を指定した `go build` を使います。
- Windows でのシンボリック リンクの作成は、CI の `windows-latest` で確かめます。手元の Windows (WSL のホスト) の設定は変えません。

### 1.4. 作業の順序

「先行」の列が空の項目は、ほかの項目と並行して準備できます。同じファイルを変える PR は、先の PR のマージ後の `main` から、後の PR のブランチを作るか、リベースします。

| 順 | 番号 | 課題 | 内容 | 確認の方法 | 先行 |
| --- | --- | --- | --- | --- | --- |
| 1 | PR-01 | BL-179 | 接続先のツール: `fs_symlink` の追加と、`fs_manifest` の出力 `links` (2.2、2.3 節) | 自動テスト、CI | |
| 2 | PR-02 | BL-179 | `bridge` の転送: シンボリック リンクの送信と取得 (2.4〜2.6 節) | 自動テスト、CI (`windows-latest` を含む) | PR-01 |
| 3 | PR-03 | BL-179 | `bridge` の転送: 引数 `delete` (第 3 章) | 自動テスト、CI | PR-02 |
| 4 | PR-04 | BL-183 | CI の PSScriptAnalyzer の取得の再試行 (第 4 章) | 失敗の経路の手元の確認、CI | |
| 5 | INV-01 | BL-181 | 負荷の下の `TestConPTY` の繰り返しを、出力を残して 1 回 (第 5 章) | CI の `windows-latest` | |
| 6 | PR-05〜PR-08 | BL-182 | 4 件のテストの調査と、原因に応じた修正 (第 6 章) | 負荷をかけた繰り返し (手元、CI) | |
| 7 | OPS-01 | BL-180 M-02 | agent host の supervisor の条件の調査と確認 (第 7 章) | ユーザーの VS Code の操作、`status.sh` | |
| 8 | OPS-02 | BL-180 M-03 | test-bed での、取得済みの更新の確認 (第 8 章) | test-bed での操作 | |
| 9 | PR-09 | BL-180 | OPS-01 と OPS-02 の結果の文書への反映 (7.5、8.7 節) | 文書のリンクの検査、CI | OPS-01、OPS-02 |
| 9a | OPS-03 | BL-186 | supervisor の版のずれの警告の、コンテナーでの確認 (7.6 節。Q-032) | `status.sh` の警告と終了コード | |
| 9b | PR-13 | BL-187 | `session stop` がセッションのプロセスの終了まで待つ (6.5 節。Q-033) | 自動テスト、CI | PR-10 |
| 9c | PR-14 | BL-188 | `KillTree` の PID の再利用 (6.7 節。Q-040) | 自動テスト、CI | |
| 10 | REL-01 | リリース | この案件の変更を含むリリース (第 9 章) | アーカイブ、チェックサム、署名、版の報告 | PR-01〜PR-14、OPS-03 |

Table: 作業の順序

- PR-01〜PR-03 は、どれも `docs/*/tools.md` または `docs/*/client.md` と `internal/tools/help/` を変えます。順に、前の PR のマージの後の `main` から作ります。
- INV-01 は下書きの PR で行い、マージしません。結果は、全体管理文書に記録します。
- PR-05〜PR-08 は、テストごとに 1 つです (6.1 節の表)。同じ原因と分かったテストは、1 つの PR にまとめ、番号を詰めずに欠番にします。
- OPS-01 と OPS-02 は、ユーザー、`test-bed-admin`、`back-sub-win` の都合に合わせて、PR と並行して行います。この案件のほかの作業が終わっても終えられない場合は、状況を示して、扱い (待つ、または残課題へ転記してリリースへ進む) を Q で確認します。
- 検討文書 (この案件の文書と、対策元の残課題一覧の更新) は、ブランチ `docs/it8-start` (PR #241) に積みます。上の PR には数えません。

## 2. BL-179 転送のシンボリック リンク (PR-01、PR-02)

### 2.1. 目的と範囲

`transfer_push` と `transfer_pull` が、ディレクトリの転送で、転送元のルートの下のシンボリック リンクを、既定で、リンクとして転送先に作るようにします ([LADR-002](261211-backlog-iteration8-lightadr.md#ladr-002-転送のシンボリック-リンクの扱い))。

- 対象は、ルートの中に収まる相対パスのリンクだけです。絶対パスのリンクと、ルートの外へ出るリンクは、`skipped` の行と理由を出します。
- 転送の起点 (`local_path`、`remote_path`) がリンクの場合の扱い (たどる) は変えません。単一のファイルの転送も変えません。
- シンボリック リンクでない、通常のファイルでもないもの (FIFO、デバイス、Windows のジャンクションなど) は、いまと同じく `skipped` にします (設計の選択 1)。

### 2.2. 接続先のツール `fs_symlink` (PR-01)

`files` のグループに、新しいツール `fs_symlink` を加えます ([Q-023](261211-backlog-iteration8-discussion.md#q-023-送信の側でシンボリック-リンクを接続先に作る手段))。

| 入力 | 型 | 必須 | 内容 |
| --- | --- | --- | --- |
| `path` | string | ○ | 作るリンクのパス |
| `target` | string | ○ | リンクの文字列 (そのまま書く。`/` 区切りで渡し、Windows では `\` に変えて作る) |
| `overwrite` | boolean | | `path` にディレクトリでないもの (ファイル、リンク) がある場合に、削除して作り直す |

Table: fs_symlink の入力

| 出力 | 型 | 内容 |
| --- | --- | --- |
| `path` | string | 作ったリンクの絶対パス |
| `target` | string | 書いたリンクの文字列 |
| `replaced` | boolean | 既存のものを置き換えた場合だけ `true` |

Table: fs_symlink の出力

- `path` に、書き込みの許可規則 (`--allow-path`、`--deny-path`、`--read-only`) を、`fs_write` と同じく適用します。`target` は検査しません (リンクをたどる書き込みは、その時点の許可規則の検査で、リンクを解決して検査されるためです。`fs_copy` が作るリンクと同じです)。
- `path` の親のディレクトリは作りません (ない場合は誤り)。
- `path` にディレクトリ (ディレクトリへのリンクを除く) がある場合は、`overwrite` によらず誤りです。ほかのものがあり、`overwrite` がない場合も誤りです。
- Windows で権限がない (管理者でなく、開発者モードでもない) 場合の誤りは、OS の誤りの文に、管理者の権限か開発者モードが要ることを添えて返します。
- 注記 (`annotations`) は、`fs_copy` と同じ `destructive` にします。

### 2.3. `fs_manifest` の出力 `links` (PR-01)

- 出力に `links` (オブジェクトの配列。`path` はルートからの `/` 区切りの相対パス、`target` はリンクの文字列を `/` 区切りにしたもの) を加えます。`include` を指定した場合と、ルートがファイルの場合は空です (`dirs` と同じ)。
- 対象は、ルートの下のシンボリック リンクです (たどりません)。ジャンクションなど、シンボリック リンクでない再解析点は含めません。リンクの文字列を読めない場合は `skipped` に数えます。
- リンクは、ファイルとディレクトリと同じ並びで、`max_files`、出力の上限、`offset`、`next_offset` に数えます (`dirs` と同じ。設計の選択 2)。`exclude_dirs` は、ディレクトリだけに当たり、リンクには当たりません。
- `internal/wire/wire.go` の `FsManifestOutput` に `Links []ManifestLink` を加え、bridge と同じ型を使います。

### 2.4. `transfer_push` (PR-02)

1. 手元の一覧 (`localFiles`) で、`os.Lstat` がシンボリック リンクを示すものは、`os.Readlink` でリンクの文字列を読み、`/` 区切りにして持ちます。
2. リンクの文字列が、絶対パス (`/` か `\` で始まる、またはドライブ名を持つ) の場合と、リンクの置き場所のディレクトリに結合して字句の上で整理した結果がルートの外 (`..` で始まる) の場合は、`skipped` の行にし、`error` の欄に理由 (`link target is absolute` または `link target is outside the source root`) を書きます。
3. 接続先のマニフェストの `files`、`dirs`、`links` と、2.6 節の表で、結果を決めます。
4. リンクの作成は、すべてのファイルの転送が終わった後に、`fs_symlink` で行います (設計の選択 3)。`overwrite` の置き換えは、`fs_symlink` の `overwrite` で行います。
5. 作れなかったリンク (権限、許可規則など) は、`error` の行にし、`failed` に数えます。ほかの転送は続けます。
6. `dry_run` は、作る予定のリンクを `would-send` の行で示します。
7. リンクの親のディレクトリは、いまのディレクトリの規則で作られます (中身がリンクだけのディレクトリも作る)。

bridge の起動のときの確認 (`transferNeeds`、`transferOutputs`) に、`fs_symlink` (入力 `target`、`overwrite`) と、`fs_manifest` の出力 `links` を加えます。

### 2.5. `transfer_pull` (PR-02)

1. 接続先のマニフェストの `links` から、`exclude` に当たるものを除きます。
2. 各リンクのパスが転送先の外を指す場合 (`filepath.IsLocal` でない) は `error`、リンクの文字列が 2.4 節の 2 に当たる場合は `skipped` (理由つき) にします。接続先は信頼しないため、リンクの文字列の検査は、送信と同じ規則で手元が行います。
3. リンクのパスに、`--transfer-allow-path` の書き込みの検査 (`CheckWrite`) を行います。通らない場合は `error` です。
4. 手元の `os.Lstat` と 2.6 節の表で、結果を決めます。
5. リンクの作成 (`os.Symlink`) は、すべてのファイルの転送が終わった後に行います。ファイルの書き込みが、作ったばかりのリンクを経由しないためと、Windows でディレクトリへのリンクの種類を、リンク先のあるときに決めるためです (設計の選択 3)。
6. 作れなかったリンクは、`error` の行にし、`failed` に数えます。`dry_run` は `would-send` の行で示します。

### 2.6. 転送先に同じ名前の項目がある場合と、結果の示し方

[Q-021](261211-backlog-iteration8-discussion.md#q-021-転送先に同じ名前の項目がある場合のシンボリック-リンクの扱い) と [Q-024](261211-backlog-iteration8-discussion.md#q-024-シンボリック-リンクの転送の結果の示し方) によります。

| 転送元 | 転送先にあるもの | 結果 |
| --- | --- | --- |
| リンク | なし | `sent` (`dry_run` では `would-send`) |
| リンク | 同じリンクの文字列のリンク | `unchanged` |
| リンク | 違うリンクの文字列のリンク、または通常のファイル | `overwrite: true` なら置き換えて `sent`。`false` なら `exists` |
| リンク | ディレクトリ | `error` (ディレクトリは消さない) |
| ファイル | リンク | `overwrite: true` なら、リンクを置き換えてファイルにする (`sent`)。`false` なら `exists` (設計の選択 4) |

Table: 同じ名前の項目がある場合

- リンクの行は、`files` の行に `link_target` (リンクの文字列) を加え、`bytes` を 0 にします。数は、既存の `transferred`、`unchanged`、`failed` に数えます。
- リンクの文字列の比較は、`/` 区切りにした文字列の一致で行います。
- 出力のスキーマの説明 (`transferred` は「ファイルとリンク」) と、`result` の説明を更新します。

### 2.7. 互換性

- 手元と接続先の版: 新しい `bridge` は、`fs_symlink` と `fs_manifest` の `links` のない接続先では、起動のときに誤りで止まります (いまの `dirs` と同じ)。リリース ノートに書きます。
- `fs_manifest` を直接使う利用者には、出力に `links` が加わり、`max_files` と `next_offset` がリンクも数えるようになります (`include` を指定した呼び出しは変わりません)。リリース ノートに書きます。
- 転送の結果: これまで `skipped` だった、ルートの中の相対パスのリンクが、転送先に作られます。リリース ノートに書きます。

### 2.8. 文書

- `docs/*/tools.md`: `fs_symlink` の節 (入力、出力、許可規則、Windows の権限) と、`fs_manifest` の出力 `links`。ツールの一覧と数。
- `docs/*/client.md`: `transfer_push` と `transfer_pull` のリンクの規則 (2.4〜2.6 節)、出力の `link_target`。いまの「シンボリック リンクは送りません」の記載を置き換えます。
- Windows の権限: 転送先が Windows の場合、シンボリック リンクを作るには、接続先 (`transfer_push`) または手元 (`transfer_pull`) の利用者が管理者の権限を持つか、Windows の開発者モードが有効である必要があり、ない場合はリンクが `error` になることを、`docs/*/client.md` の転送の節と、`docs/*/tools.md` の `fs_symlink` の節に書きます ([Q-012](261211-backlog-iteration8-discussion.md#q-012-windows-でシンボリック-リンクを作れない場合の扱い) の補足)。`docs/*/user-guide.md` の「制限」に、転送の制限の項目があれば、同じ内容を加えます。
- `internal/tools/help/files.md`、`internal/tools/help/transfer.md`: 同じ内容を英語で。
- 検証済みの範囲の節がない文書 (`tools.md`、`client.md`) には、節を新しく作らず、検証は自動テストと CI で行います。

### 2.9. テスト

- `fs_symlink`: 作成、`overwrite` の有無、ディレクトリがある場合の誤り、許可規則の外の誤り、親がない場合の誤り。Windows では、権限がない場合に誤りの文に権限の案内が含まれること (CI の `windows-latest` で権限がある場合は作成の成功を確かめ、ない場合は誤りの文を確かめる)。
- `fs_manifest`: `links` の内容、`include` での空、ページングでリンクの重複と欠けがないこと。
- `transfer_push` と `transfer_pull`: ルートの中の相対リンク、絶対パスのリンク、ルートの外へ出るリンク、ディレクトリへのリンク (たどらないこと)、2.6 節の表の各行、`dry_run`、作れない場合の `error` (許可規則の外で再現する)、接続先が `links` に転送先の外のパスを返す場合の `error` (偽の接続先)。
- 起動のときの確認: `fs_symlink` または `links` のない接続先で、誤りの文にその名前が出ること。

### 2.10. 受入条件

- 2.9 節のテストが、CI の全ジョブ (`windows-latest` を含む) で成功する。
- 2.8 節の文書と help が、実装と一致する (まとめ役のレビュー)。
- ツールの追加の手順のテスト (`docs/ja/development.md` の「ツールの追加」) が通る。

## 3. BL-179 転送先にだけある項目の削除 (PR-03)

[LADR-003](261211-backlog-iteration8-lightadr.md#ladr-003-転送先にだけある項目の削除) によります。

### 3.1. 引数と出力

- `transfer_push` と `transfer_pull` に、引数 `delete` (boolean、既定は `false`) を加えます。
- 出力に `deleted` (integer。削除した数、`dry_run` では予定数。0 の場合も出力する) を加えます。
- `files` の `result` に、`deleted` (削除した) と `would-delete` (`dry_run` での予定) を加えます。
- 単一のファイルの転送では、`delete` を無視します (削除しません。設計の選択 5)。

### 3.2. 削除の対象

- 転送先のルートの下の、ファイル、ディレクトリ、シンボリック リンクのうち、次のすべてに当たるものです。
    - 転送元の一覧 (ファイル、ディレクトリ、リンク。`skipped` にしたものを含む) に、同じパスがない。
    - パスのどの要素も、`exclude` に当たらない ([Q-015](261211-backlog-iteration8-discussion.md#q-015-除外に当たる転送先のファイルの削除))。
    - 部分ファイル (`.backscratcher-part` で終わる) でない (設計の選択 6)。
- 転送先の一覧は、`transfer_push` では接続先の `fs_manifest` (いまと同じく `exclude_dirs: []`)、`transfer_pull` では手元のディレクトリの走査 (下のリンクはたどらない) で得ます。
- シンボリック リンクは、リンク自体を削除します。
- 削除は、深いものから 1 つずつ、再帰なしで行います (`transfer_push` は `fs_remove` の `recursive` なし、`transfer_pull` は `os.Remove`)。残す項目 (除外に当たるものなど) を下に持つディレクトリは、削除せず、行も出しません (設計の選択 7)。
- `transfer_pull` では、削除する各パスに `CheckWrite` を行い、通らないものは `error` の行にします。

### 3.3. 削除を行わない場合

- 削除は、ファイルとリンクの転送がすべて終わった後に行います。
- 次のどれかに当たる場合は、削除を 1 件も行わず、`files` に `path` が `.`、`result` が `skipped`、`error` が理由の行を 1 つ出します ([Q-016](261211-backlog-iteration8-discussion.md#q-016-転送の失敗があった場合の削除)、設計の選択 8)。
    - `failed` が 1 以上 (`exists` と `error`。作れなかったディレクトリとリンクを含む)。
    - 転送元または転送先の一覧が不完全 (`fs_manifest` の `truncated`、または `skipped` が 1 以上。手元の走査の誤り)。
- `dry_run` も同じ規則で、`would-delete` の行を出すかを決めます。

### 3.4. 出力の上限

- 500 件を超える場合の省略は、`unchanged`、`sent`、`would-send` の行から行い、`exists`、`error`、`skipped`、`deleted`、`would-delete` の行を残します ([Q-037](261211-backlog-iteration8-discussion.md#q-037-pr-03-500-件の省略で削除しない理由と削除の行が消えること) の C)。`delete` を使わない転送にも同じ順序を使います。
- 削除しない理由の行 (`.` の `skipped`) は、`files` の最初の行にします。

### 3.5. 文書

- `docs/*/client.md`: 引数 `delete`、削除の対象と順序、行わない場合、出力 `deleted` と `result` の値。いまの「転送先にだけあるファイルとディレクトリは削除しません」の記載を置き換えます。
- `internal/tools/help/transfer.md`: 同じ内容を英語で。`delete` を `dry_run` で先に確かめる例を加えます。

### 3.6. テスト

- 送信と取得のそれぞれで、ファイル、空でないディレクトリ、リンクの削除。`exclude` に当たる項目と、その親のディレクトリが残ること。部分ファイルが残ること。
- `failed` がある場合と、一覧が不完全な場合 (偽の接続先で `truncated` を返す) に、削除が行われず、理由の行が出ること。
- `dry_run` が何も消さず、`would-delete` と `deleted` の数を返すこと。
- `delete` なしで、いまの動作が変わらないこと。
- `transfer_pull` の削除が `--transfer-allow-path` の外を消さないこと。

### 3.7. 受入条件

- 3.6 節のテストが、CI の全ジョブで成功する。
- 3.5 節の文書と help が、実装と一致する (まとめ役のレビュー)。

### 3.7. レビューの補助による変更

- **大文字と小文字、正規化** ([Q-034](261211-backlog-iteration8-discussion.md#q-034-pr-03-大文字と小文字だけが違う名前の削除) の A): すべての OS で、転送先の項目の名前を、大文字と小文字を区別せず (Unicode の単純な大文字小文字の畳み込み)、NFC にそろえて、転送元の一覧のどれかと一致する場合は削除せず、`path` がその項目、`result` が `skipped`、`error` が理由の行を出します。下の項目も残します。
- **特殊な項目** ([Q-035](261211-backlog-iteration8-discussion.md#q-035-pr-03-接続先の-fs_manifest-が数えない特殊なファイル) の A): `fs_manifest` の出力に、読み飛ばした通常のファイル、ディレクトリ、シンボリック リンク以外の項目 (FIFO、ソケット、デバイス、Windows のジャンクション) の相対パスの一覧 `others` を加えます。数え方 (`max_files`、出力の上限、`offset`) は `links` と同じです。`transfer_pull` は、`others` を転送元の一覧に加えます。`docs/*/tools.md` と `internal/tools/help/` に書きます。
- **転送元の、ディレクトリでない項目の下**: 転送元の一覧にあるディレクトリでない項目 (ファイル、リンク、`skipped` にしたもの、`others`) と同じパスの下にある転送先の項目は、削除しません (3.2 節の「`skipped` にしたものを含む」を、その下にも当てはめます)。
- **許可の外を指すリンク** ([Q-036](261211-backlog-iteration8-discussion.md#q-036-pr-03-接続先の許可の外を指すリンクの削除-transfer_push) の C): `transfer_push` で、接続先の `--allow-path` の外を指すリンクは `fs_remove` に拒否され `error` の行になることを、`docs/*/client.md` と `internal/tools/help/transfer.md` に書きます。`fs_remove` の変更は残課題 BL-189 にします。
- **判断の要らない指摘**: 転送先のルートがリンクの場合の `transfer_pull` の走査 (`fswalk.Walk` を使う)、除外したディレクトリの下を走査しない、走査中に消えた項目を「転送先がない」と取り違えない、`dry_run` の bool の引数をやめる (開発ガイドの設計の規則)、`1 entries` の文法、`CheckWrite` を親のディレクトリで行うこと (3.2 節の「各パス」との違い) と、`truncated` の場合に転送全体を失敗にすること (3.3 節の理由の行との違い) を、この節の記録として残す。
- **テスト**: 上の各場合、`transfer_pull` の `CheckWrite` の拒否、削除の失敗 (`error` の行)、手元の走査の誤り、500 件を超える場合の省略。

## 4. BL-183 PSScriptAnalyzer の取得の再試行 (PR-04)

- `.github/workflows/ci.yml` の `skills-windows` ジョブの `PSScriptAnalyzer` の手順で、`Install-Module PSScriptAnalyzer -Scope CurrentUser -Force -ErrorAction Stop` を、最初の取得を含めて最大 3 回、失敗の後に 10 秒待って行います ([LADR-004](261211-backlog-iteration8-lightadr.md#ladr-004-再調査の規模と-ci-の再試行とリリース))。
- 各回の失敗は、回数と誤りの文をログに出します。3 回とも失敗した場合は、最後の誤りでジョブを失敗させます。
- 失敗の経路は、手元の `pwsh` (Podman のコンテナー) で、取得の呼び出しを失敗させる置き換えで、3 回の試行と待ちを確かめます。
- `docs/*/development.md` の CI の説明に、PSScriptAnalyzer の取得の記載がある場合は、再試行を加えます。
- 受入条件: 失敗の経路の確認の結果を PR の説明に書く。CI の `skills-windows` が成功する。

## 5. BL-181 負荷の下の失敗の再調査 (INV-01)

- 調査用のブランチ (`test/bl-181-load`) の下書きの PR で、前の案件の調査のコミット (`4a06ab6`。`internal/pty` を除く全パッケージの `go test -count=1` を裏で途切れなく動かしながら、`TestConPTY` を 4 ジョブ × 50 回) と同じ組み方と規模で、1 回行います。
- 前回からの変更は、出力を残すことだけです。裏の `go test` は `-v` を付け、回ごとのログを、ジョブの成果物 (`actions/upload-artifact`、`if: always()`) として残します。失敗した回のログの `--- FAIL` の行と、その前後を、ジョブのログにも出します。
- 調査用の CI の変更はマージしません。PR は、結果の記録の後に閉じます。
- 結果は、次の表で判定します。

| 結果 | 対応 |
| --- | --- |
| 裏の `go test` が失敗し、テストの名前が BL-182 の 4 件のどれか | 第 6 章のそのテストの調査に加え、BL-181 は BL-182 にまとめて閉じる |
| 裏の `go test` が失敗し、ほかのテスト | 名前と出力を記録し、第 6 章と同じ手順の調査に加える (PR を 1 つ加える) |
| 失敗しない | 結果を示して、扱いを Q で確認する |

Table: BL-181 の判定

- 受入条件: 回数、失敗の数、失敗したテストの名前と出力 (あれば) を、全体管理文書に記録する。

## 6. BL-182 記録のなかった断続的な失敗 4 件 (PR-05〜PR-08)

### 6.1. 対象

| PR | テスト | パッケージとファイル | 失敗 (run) |
| --- | --- | --- | --- |
| PR-05 | `TestRelayPassesResetToStream` | `internal/channel` (`abort_test.go`) | ubuntu、`-race`、`read "partial", <nil>; want the data and ErrAborted` (48180154912) |
| PR-06 | `TestStartupInitFailureAndRecovery/env_init` | `internal/server` (`session_env_startup_test.go`) | ubuntu、`-race`、`audit log lacks the failed startup record` (48191360967) |
| PR-07 | `TestConnectionsAndClosedEvents/remote/connection_reset` | `internal/forward` (`connections_test.go`) | ubuntu、理由が `connection reset` でなく `closed by peer` (48427860780) |
| PR-08 | `TestSessionEnvExecAndJobs` | `internal/server` (`session_env_test.go`) | windows、`job_start pty=true output = ""` (48701173655) |

Table: BL-182 の対象

### 6.2. 調査

テストごとに、次を行います。調査の範囲は、コードの読み取りと、繰り返しの実行までです。

1. 失敗したジョブのログの全体と、テストと実装のコードを読み、失敗の筋道の仮説を立てます。
2. 手元 (Linux の 3 件) で、`-race` 付きで、負荷をかけて繰り返します。負荷は、`taskset` で CPU を 2 つに絞る、`-cpu 1,2,4` を変える、裏で `go test ./...` を動かす、のいずれかまたは組み合わせです。繰り返しは、テストごとに 30 分または 1000 回までです (設計の選択 9)。
3. Windows の 1 件 (PR-08) は、調査用のブランチの下書きの PR で、CI の `windows-latest` で繰り返します (合計 200 回まで、INV-01 と同じ負荷の組み方を使ってよい)。調査用の CI の変更はマージしません。
4. 結果を、次の表で判定します。

| 結果 | 判定 | 対応 |
| --- | --- | --- |
| 再現し、テストの待ち方 (時間、順序の前提) が原因 | テストの問題 | テストを直す (6.3 節) |
| 再現し、実装の動作が文書と違う、または利用者に誤った結果が返る | 実装の問題 | 実装を直す (6.3 節)。利用者に見える動作が変わる場合は、作業を止めて Q で確認する |
| 再現しないが、コードの読み取りで、失敗の筋道を示せる (競合の順序など) | 筋道が確かな問題 | 筋道を再現するテスト (待ちの注入など) を作れれば、それで確かめて直す。作れない場合は、結果を示して Q で確認する |
| 再現せず、筋道も示せない | 原因は分からない | 結果を示して Q で確認する |

Table: BL-182 の判定

### 6.3. 修正

- テストの待ち時間を延ばすだけの修正は、待ち時間の実測 (最大値) を示せる場合に限ります。延ばした値の根拠は、テストのコメントに書きます。
- 実装の修正には、失敗の筋道を再現するテストを加えます。
- PR-08 が BL-181 と同じ原因と分かった場合は、BL-181 もその PR で閉じます。

### 6.4. 受入条件

- テストごとに、調査の結果 (回数、失敗の数、判定) を全体管理文書に記録する。
- 修正した場合は、修正の後に 6.2 節の 2 または 3 と同じ規模の繰り返しで失敗しないこと、CI の全ジョブが成功すること。
- 修正しない場合は、Q の回答に従う。

### 6.5. `session stop` の終了の待ち (PR-13)

[Q-033](261211-backlog-iteration8-discussion.md#q-033-session-stop-がセッションのプロセスの終了を待たないことの直し方) (A) により、BL-187 として実装を直します。文書は変えません。

- `stop` (`internal/session/session.go`) は、終了の要求の前に、状態 (`Status`) からセッションのプロセスの PID を取ります。
- Windows では、要求の前にそのプロセスのハンドル (`SYNCHRONIZE`) を開き、ソケットが閉じた後、同じ期限までハンドルで終了を待ちます。PID の再利用の影響を受けません。
- Unix では、ソケットが閉じた後、同じ期限まで `proc.Alive` で終了を調べます。
- 期限は、今の `stop` の時間制限です (新しい値は作りません)。期限を過ぎた場合は、今と同じ `session "NAME" did not stop within ...` で失敗します。PID が取れない場合は、今と同じくソケットだけを待ちます。
- テスト: PR-10 のテスト用の仕掛け (`BS_SESSION_TEST_EXIT_DELAY`) で終了を遅らせ、`stop` が戻った時点でプロセスが終わっていることを確かめます。PR-10 のテスト `TestSessionPreviousLogWhileStoppedSessionExits` は、`stop` の後にプロセスが残ることを前提にしているため、合わせて直します。
- PR-10 (PR #252) のマージの後の `main` から作ります。
- 状態の PID が `stop` を呼ぶプロセス自身の場合は、「PID が取れない場合」と同じに扱います ([Q-039](261211-backlog-iteration8-discussion.md#q-039-pr-13-stop-を呼ぶプロセス自身がセッションの場合) の A)。
- Unix で終了を調べる間隔は、ソケットの待ちと同じ 100 ms です (新しい値を作りません)。

### 6.6. 開かれている `NAME.log.1` への置き換え (PR-10)

[Q-038](261211-backlog-iteration8-discussion.md#q-038-pr-10-namelog1-が開かれている場合の置き換え) (A) により、Windows のログの世代の置き換えは、`SetFileInformationByHandle` の `FileRenameInfoEx` (`FILE_RENAME_FLAG_REPLACE_IF_EXISTS`、`FILE_RENAME_FLAG_POSIX_SEMANTICS`) を先に試し、使えない場合 (Windows Server 2016 など) は今の `os.Rename` にします。開かれている `NAME.log.1` を置き換えられることを、Windows のテストで確かめます。レビューの補助の細かい指摘 (`CREATE_ALWAYS` をやめて `OPEN_ALWAYS` と切り詰めにする、失敗の経路の読み取りも `openLog` を使う、待ちの値の理由をコメントに書く) も直します。

### 6.7. `KillTree` の PID の再利用 (PR-14)

[Q-040](261211-backlog-iteration8-discussion.md#q-040-killtree-の一覧の取得と開く間の-pid-の再利用) (A) により、BL-188 として直します。`killDescendants` は、子を開いた後に、開いたハンドルから親の PID を読み (`NtQueryInformationProcess`)、一覧の親と同じことを確かめてから止めます。開いたハンドルが PID を保つので、読んだ親は開いたプロセスのものです。スナップショットの取り直しは使いません (子が一覧の後に終わると取り直した一覧に出ず、その子の下をたどれなくなるため)。止めたプロセスのハンドルは、`KillTree` が戻るまで開いたままにし、その間に止めた親の PID が再利用されないようにします ([Q-042](261211-backlog-iteration8-discussion.md#q-042-pr-14-親の-pid-が再利用される場合) の A)。テストの、再利用を作り込む起動の上限は 2000 回で、届かなければ skip にします ([Q-041](261211-backlog-iteration8-discussion.md#q-041-pr-14-pid-の再利用を作り込むテストの試行の上限) の A)。テストは、PID の再利用を作り込む形 (PR-12 の調査の手段) で、無関係のプロセスを止めないことを確かめます。

## 7. BL-180 M-02 agent host の supervisor の検査 (OPS-01)

### 7.1. 目的

`status.sh` (`.agents/skills/backscratcher-vscode-remote-ssh/scripts/linux/status.sh`) の、agent host の supervisor (`code-<COMMIT> ... agent host`) がある状態での検査を確かめ、`docs/*/vscode-remote-ssh.md` の「`status.sh` の agent host の supervisor の検査 (supervisor がある状態)」の行 (未検証) に反映します。

### 7.2. 条件の調査

1. codex が、VS Code 1.150.0 の公開の情報 (リリース ノート、設定の説明、`microsoft/vscode` のソース) から、agent host の supervisor を起動する条件 (設定、機能、操作) を調べます。調べた情報の出典 (URL、ソースのパス) を記録します。
2. 条件が分かった場合は、7.3 節の手順を作ります。分からない場合は、調べた範囲を示して、扱い (先送り、閉じる) を Q で確認します。

### 7.3. 確認の手順

- 接続先は、前の確認と同じく、WSL の Podman の Oracle Linux 9 のコンテナーの sshd です。VS Code スキルの手順 (`place.sh` などで配置) で用意します。
- ユーザーが、Windows 11 の VS Code 1.150.0 で、7.2 節の条件を作る操作を行います。まとめ役は、手順を 1 つずつ示します。
- まとめ役が、接続先で `status.sh` を実行し、supervisor の行 (`agent host supervisor: code-<COMMIT> (pid ...) runs: ...`)、警告、終了コードを記録します。
- 供給元の版のずれの検査 (`agent host of code-<C> runs Stable-<A>, not its own commit`) は、起きる状態を作れる場合だけ確かめます。

### 7.4. 判定

| 結果 | 対応 |
| --- | --- |
| supervisor が起動し、`status.sh` が supervisor の行を出し、警告と終了コードが状態と合う | 文書の行を「検証済」にする (7.5 節) |
| supervisor が起動し、`status.sh` が検出しない、または誤った警告を出す | 作業を止めて、結果を示して Q で確認する (スクリプトの修正を含む) |
| supervisor が起動しない | 結果を示して、扱いを Q で確認する |

Table: M-02 の判定

### 7.5. 文書 (PR-09)

- 「検証済」にする場合は、`docs/*/vscode-remote-ssh.md` の行の「方法と環境」に、VS Code の版、接続先、supervisor を起動した操作を書きます。
- [Q-028](261211-backlog-iteration8-discussion.md#q-028-agents-ウィンドウから接続する場合の-ssh-の設定を文書に書くか) により、Agents ウィンドウからの接続の手順と制限と、検証済みの範囲の行を加えます。Agents ウィンドウは、接続先の一覧を利用者の `~/.ssh/config` から作り、中身を PATH で最初に見つかる `ssh` の `ssh -G` で解決すること (`remote.SSH.path` は使わない)、`ssh` が複数ある場合は PATH の順とその `ssh` が読む設定ファイル (`HOME`) を確かめ、必要ならその設定にも Host ブロックを、鍵と known_hosts を絶対パスで書いて置くことを書きます。機械に固有のパスは書きません。

### 7.6. 版のずれの警告の確認 (OPS-03)

[Q-032](261211-backlog-iteration8-discussion.md#q-032-m-02-の版のずれの警告をこの案件で確かめる方法) (A) により、BL-186 として、VS Code の画面を使わずにコンテナーで確かめます。

1. 接続先は、7.3 節と同じ WSL の Podman の Oracle Linux 9.8 のコンテナーです。`backscratcher session` で接続し、VS Code スキルの手順で、2 つの版 (1.150.0 `c1c08d4b…` と 1.149.0 `fd90a6de…`) を `fetch.sh` と `place.sh` で置きます。
2. 印 `BACKSCRATCHER_VSCODE_SKILL=1` と `VSCODE_CLI_INITIAL_AH_VERSION=<1.149.0 の commit>` を付けて、1.150.0 の CLI の `code-<1.150.0> agent host --port 0` を手で起動します (引数は M-02 で記録した supervisor のコマンド ラインに合わせます)。
3. supervisor の下に `Stable-<1.149.0>/server/node` が起動したことを `ps` で確かめ、`status.sh` の出力 (supervisor の行と警告 `agent host of code-<C> runs Stable-<A>, not its own commit`) と終了コード (1) を記録します。
4. `cleanup.sh` で止め、セッションを終え、コンテナーを削除します。

| 結果 | 対応 |
| --- | --- |
| ずれた状態ができ、警告が出て終了コードが 1 | 文書の行を「検証済」(方法はコンテナー) にし、PR-09 (PR #251) に加える |
| ずれた状態ができ、警告が出ない、または誤る | 作業を止めて、結果を示して Q で確認する |
| ずれた状態を作れない (CLI が変数で版を選ばないなど) | 試した範囲を示して、扱いを Q で確認する |

Table: OPS-03 の判定

## 8. BL-180 M-03 取得済みの更新の確認 (OPS-02)

### 8.1. 目的

`update.mode` を `none` にしたとき、すべてのウィンドウを閉じても、取得済みの更新が適用されないことを、test-bed で確かめ、`docs/*/vscode-remote-ssh.md` の行 (未検証) に反映します ([LADR-001](261211-backlog-iteration8-lightadr.md#ladr-001-残課題の扱いの決め方))。

### 8.2. 役割と前提

- 「D」は、test-bed の画面のセッション (`test-bed-admin` またはユーザー) での操作、「S」は、まとめ役が SSH で test-bed に入って行う読み取りです。
- test-bed は再起動しません。再起動、サインアウト、sshd の再起動など、test-bed の中の Claude Code のセッションを止めるおそれのある操作が要ると分かった場合は、作業を止めて、ユーザーに確認します。
- 行ってよい状態の変更は、VS Code 1.149.0 (ユーザーのインストーラー、x64) のインストール、VS Code の設定 (`settings.json`) の変更、VS Code の起動と終了、更新の適用 (8.5 節の 6) だけです。ほかの操作が要ると分かった場合は、作業を止めて Q で確認します。
- 作業の前に、`test-bed-admin` のセッションを用意できるかを、ユーザーに確認します。用意できない場合は、ユーザーが「D」の操作を行います。

### 8.3. チェックポイント

| 時点 | 依頼する操作 (`back-sub-win`) | 判定 |
| --- | --- | --- |
| 作成: 8.5 節の前 | `Checkpoint-VM -Name test-bed -SnapshotName before-it8-m03` | `Get-VMCheckpoint -VMName test-bed` に `before-it8-m03` があり、既存のチェックポイントが変わっていない |
| 復元: 8.5 節の結果の記録の後。ユーザーの了承を得てから | `Restore-VMCheckpoint -VMName test-bed -Name before-it8-m03 -Confirm:$false` と、仮想マシンの起動 | まとめ役が SSH で接続でき、VS Code がない (8.4 節と同じ状態) |
| 削除: 復元の確認の後 | `Remove-VMCheckpoint -VMName test-bed -Name before-it8-m03` | `before-it8-m03` がなく、既存のチェックポイントが残っている |

Table: チェックポイントの作成、復元、削除

- 削除は、名前を 1 つだけ指定します。`-IncludeAllChildCheckpoints` と、パイプでの受け渡しは使いません。
- 復元すると、test-bed の中の Claude Code のセッションは、チェックポイントの時点の状態に戻ります。復元の前に、ユーザーに伝えます。
- 作成と復元と削除の結果 (時刻、`Get-VMCheckpoint` の一覧) を、全体管理文書に記録します。

### 8.4. 読み取りだけの確認 (S)

- VS Code がないこと (ユーザーとシステムのインストール先の `Code.exe`、アンインストールの登録)。
- `update.code.visualstudio.com` へ、test-bed から直接つながること (`Invoke-WebRequest -Method Head`)。つながらない場合は、作業を止めて、扱いを Q で確認します。

### 8.5. 手順 (D)

1. VS Code 1.149.0 のユーザーのインストーラー (`https://update.code.visualstudio.com/1.149.0/win32-x64-user/stable`) を取得し、`/VERYSILENT /MERGETASKS=!runcode` で入れます。
2. VS Code を起動し、`code --version` が 1.149.0 であることを確かめます。
3. 更新の取得を待ちます。VS Code のログ (`%APPDATA%\Code\logs\<日時>\main.log`) で、更新の状態が適用の待ち (`update#setState ready` など) になったことを確かめます。30 分で取得されない場合は、作業を止めて Q で確認します。
4. `settings.json` に `"update.mode": "none"` を書き、すべてのウィンドウを閉じます。プロセス (`Code.exe`) が残っていないことを確かめます (S でも確かめる)。
5. VS Code を起動し、`code --version` が 1.149.0 のままであること、インストール先の版が変わっていないことを確かめます (確かめたい動作)。
6. 対照として、`update.mode` を既定に戻し、更新の取得を待って、すべてのウィンドウを閉じ、起動し直して、版が上がることを確かめます (設計の選択 10)。

### 8.6. 判定

| 結果 | 対応 |
| --- | --- |
| 5 で版が変わらず、6 で版が上がる | 文書の行を「検証済」にする (8.7 節) |
| 5 で版が上がる | 文書の記載 (`update.mode` を `none` にすれば適用されない) と違う。作業を止めて、結果を示して Q で確認する |
| 6 で版が上がらない | 対照が成り立たない。結果を示して Q で確認する |

Table: M-03 の判定

### 8.7. 文書 (PR-09)

- 「検証済」にする場合は、`docs/*/vscode-remote-ssh.md` の行の「方法と環境」に、test-bed の OS、VS Code の版 (1.149.0 から、更新の版)、インストーラーの種類 (ユーザー) を書きます。

## 9. リリース (REL-01)

- PR-01〜PR-09 のマージと、`main` の CI の成功の後に作ります ([LADR-004](261211-backlog-iteration8-lightadr.md#ladr-004-再調査の規模と-ci-の再試行とリリース))。
- **タグ**: 既存の形式 `vYYYYMMDD.N.N` です。日付は、リリースを作る日 (JST) です。その日付のタグがない場合は `vYYYYMMDD.0.0`、ある場合は 2 番目の数字を 1 つ上げます。
- **手順**: `gh release create <タグ> --target main --title <タグ> --notes-file <ノート>` で公開します。ワークフロー (`release.yml`) がアーカイブと `SHA256SUMS` を添付します。完了の後、アーカイブを取得し、`sha256sum -c SHA256SUMS` と `gh attestation verify` で確かめます。
- **リリース ノート**: 英語と日本語で、次を書きます。
    - 更新の注意: このリリースの `bridge` で転送を使うには、接続先の `backscratcher` も、このリリース以降にします。古い接続先では、`bridge` は起動のときに誤りで止まります (`--no-transfer` で、転送なしで起動できます)。
    - 追加: `fs_symlink`。`fs_manifest` の出力 `links` (`max_files` と `next_offset` は、リンクも数えます)。
    - 変更: `transfer_push` と `transfer_pull` が、ルートの中の相対パスのシンボリック リンクを、リンクとして転送先に作ります。Windows でリンクを作るには、管理者の権限か開発者モードが要ります。
    - 追加: `transfer_push` と `transfer_pull` の引数 `delete` と、出力 `deleted`。
    - 修正とテスト: BL-182 と BL-181 の結果による。CI の PSScriptAnalyzer の取得の再試行。
    - 文書: M-02、M-03 の結果による。
- **受入条件**: Release にアーカイブ 2 つと `SHA256SUMS` があること。`sha256sum -c` と `gh attestation verify` が成功すること (`gh attestation verify` が何も表示しない場合は、`--format json` で署名したワークフローとタグを確かめます)。Linux amd64 のバイナリーが、タグの版を報告すること。

## 10. 知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| 転送がリンクを作る規則 (ルートの中の相対パスだけ、字句の上の判定)、作成をファイルの後に行う理由 | `internal/bridge/transfer.go` のコメント、`docs/*/client.md`、`internal/tools/help/transfer.md` |
| 取得で、接続先が返すリンクのパスとリンクの文字列を、手元で検査すること | `internal/bridge/transfer.go` のコメント |
| `fs_manifest` の `links` の範囲と、件数の数え方 | `internal/wire/wire.go` の `FsManifestOutput` のコメント、`docs/*/tools.md` |
| `fs_symlink` が `target` を検査しない理由 | `internal/tools` の実装のコメント、`docs/*/tools.md` |
| Windows でリンクを作るのに要る権限 | `docs/*/client.md`、`docs/*/tools.md`、help |
| 削除を行わない条件 (失敗、不完全な一覧) と、除外と部分ファイルを残す理由 | `internal/bridge/transfer.go` のコメント、`docs/*/client.md` |
| PSScriptAnalyzer の取得の再試行の理由 | `.github/workflows/ci.yml` のコメント |
| BL-182、BL-181 の原因と、テストの待ちの根拠 | 各テストのコメント (第 6 章の結果による) |
| supervisor を起動する条件と `status.sh` の確認 | `docs/*/vscode-remote-ssh.md` (第 7 章の結果による) |
| `update.mode` が `none` のときの取得済みの更新 | `docs/*/vscode-remote-ssh.md` (第 8 章の結果による) |

Table: 知見の反映計画

コードのコメントとスキルのスクリプトのコメントは、英語で書きます。作業の経緯 (どの案件で、どの失敗から分かったか) は、コメントと文書に書きません。

## 11. 残課題一覧の扱い

- 作業中に気付いた事項は、気付いた時点で `261211-backlog-iteration8-backlog.md` に追記します。
- 対策元 `261211-backlog-iteration7-backlog.md` の状態は、課題の完了のたびに更新します。BL-179 は、PR-02 と PR-03 のマージで「対応済み」、BL-180 は、M-02 と M-03 の結果の反映で「一部対応済み (M-04、M-07 の Linux、M-19 は BL-184 へ転記。M-07 の macOS は閉じた)」、BL-181 は、第 5 章の結果で決まった扱いの完了で「対応済み」または Q の回答による状態にします。
- この案件の BL-182、BL-183 は、受入条件を満たした時点で「対応済み」にします。BL-184 は先送りのまま残します。
- 案件の終わりに、`261211-backlog-iteration8-backlog.md` を再構築します。対応済みの課題を除き、BL-184 と、この案件で対処できなかった課題を残します。
- 第 3 ゲートの承認の後、対策元の案件 `261211-backlog-iteration7` の記録を `docs/prompts/past/` へ移し、リンクの検査 (`go test ./internal/doclinks`) を通します。

## 12. 設計の選択の一覧

| 番号 | 節 | 選んだ内容 | 理由 |
| --- | --- | --- | --- |
| 1 | 2.1 | シンボリック リンクでない特殊なファイル (FIFO、デバイス、ジャンクション) は、いまと同じく `skipped` | リンクの文字列を持たず、Q の範囲 (シンボリック リンク) の外のため。ジャンクションは絶対パスを持ち、Q-011 でも作らない |
| 2 | 2.3 | `fs_manifest` のリンクは、ファイルとディレクトリと同じ並びで、`max_files`、出力の上限、`offset` に数える | `dirs` と同じ規則にし、続きの読み取りで重複と欠けをなくすため |
| 3 | 2.4、2.5 | リンクの作成は、すべてのファイルの転送の後 | 書き込みが作ったばかりのリンクを経由しないためと、Windows でリンク先の種類 (ディレクトリかファイルか) を決めるため |
| 4 | 2.6 | 転送先のリンクの位置にファイルを送る場合も、`overwrite` の規則に従う (`false` なら `exists`) | Q-021 (リンクを送る場合) と対になる規則にそろえるため。いまは、接続先のリンクを知らずに置き換えている |
| 5 | 3.1 | 単一のファイルの転送では `delete` を無視する | Q-014 の背景のとおり、削除の範囲 (ルートの下) がないため |
| 6 | 3.2 | 部分ファイル (`.backscratcher-part`) は削除しない | 中断した転送の再開に使うため |
| 7 | 3.2 | 削除は深いものから再帰なしで行い、残す項目を下に持つディレクトリは消さない | 除外に当たる項目を、親のディレクトリの再帰の削除で消さないため (`rsync --delete` と同じ結果) |
| 8 | 3.3 | 削除を行わない理由は、`path` が `.` の `skipped` の行で示す | Q-016 の背景 (理由を結果に出す) を、出力の項目を増やさずに満たすため |
| 9 | 6.2 | 手元の繰り返しは、テストごとに 30 分または 1000 回まで | 調査に上限を置くため。この文書が置いた目安 |
| 10 | 8.5 | M-03 では、対照として `update.mode` を既定に戻した場合に更新が当たることも確かめる | 確かめたい動作 (当たらない) が、設定によるものだと示すため |
| 11 | 1.1 | codex のモデルは、難の作業とレビューの補助に `gpt-6.3-astra`、中の作業に `gpt-6.2-sol` | ユーザーの指示「codexの利用基準をインターネットの評価から決めて」「モデルも決めて GPT-6.3 astra が利用できる」による。Codex の環境での独立の評価 (Coding Agent Index、Terminal-Bench) で `gpt-6.3-astra` が最も高く、単価は `gpt-6.2-astra` と同じ。中の作業は費用の低い `gpt-6.2-sol` |
| 12 | 6.5 | `stop` の終了の待ちの期限は、今の `stop` の時間制限を使う | Q-033 の A で、新しい値を作らないため |
| 13 | 7.6 | OPS-03 の結果は、PR-09 (PR #251) に加えて反映する | 同じ文書の行の組で、PR-09 がまだマージ前のため |

Table: 設計の選択
