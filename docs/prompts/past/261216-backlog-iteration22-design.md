<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-16 08:55:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261216-backlog-iteration22-overview.md`、`261216-backlog-iteration22-discussion.md`、`261216-backlog-iteration22-lightadr.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261216 残課題対策 22 最終仕様

ファイル名: `261216-backlog-iteration22-design.md`

## 概要

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の接続の継続と証跡、クライアントの使い勝手の課題を、2 つのフェーズで対処します ([LADR-002](261216-backlog-iteration22-lightadr.md#ladr-002-本案件の対象範囲とフェーズ))。`BL-010` (SSH のパスワードの保存先) は実装せず、今の保存のまま運用します ([LADR-005](261216-backlog-iteration22-lightadr.md#ladr-005-bl-010-ssh-のパスワードの保存先))。

| フェーズ | 課題 | 内容 | 主な変更対象 |
| --- | --- | --- | --- |
| 1 | `BL-011` | 手元の操作の監査ログ | `internal/bridge/`、`internal/session/`、`internal/audit/` |
| 1 | `BL-013` | SSH の切断時の再接続 (`--reconnect`) | `internal/bridge/`、`internal/session/`、`internal/forward/`、`internal/clientproxy/` |
| 2 | `BL-036` | `fs_copy`・`log_query`・`job_read` の進捗の通知 | `internal/tools/` |
| 2 | `BL-037` | 接続先のプロファイル (`--profile`、`profile list`・`show`) | `cmd/backscratcher/`、新しい `internal/profile/` |
| 2 | `BL-038` | 登録コマンドの生成 (`register`) | `cmd/backscratcher/`、`.agents/skills/backscratcher-connect/SKILL.md` |

Table: 対象課題

決定の根拠は [LADR-006](261216-backlog-iteration22-lightadr.md#ladr-006-bl-011-クライアント側の監査ログ)〜[LADR-009](261216-backlog-iteration22-lightadr.md#ladr-009-bl-038-登録コマンドの生成) です。`BL-036` は確認項目を作らず、この仕様で定めます。

既定の動作は、`BL-011` (手元の監査ログを既定で記録する) を除き、変えません。

## フェーズの境界

- `--reconnect` と `--reconnect-timeout` は、フェーズ 1 が `bridge` と `session start` のオプションとして加えます。
- フェーズ 2 のプロファイルは、`bridge` の任意のオプション (フェーズ 1 のものを含む) を `bridge` の配列に書ける形にし、オプションの一覧を持ちません。このため、両フェーズは並行して実装できます。
- 手元の監査ログの保存先のオプション (`--log-file`、`--no-log`) は、フェーズ 1 が `bridge` と `session start` に加えます。

## フェーズ 1: 接続の継続と証跡

### 手元の監査ログ (BL-011)

`bridge` と `session` (前面と `--detach`) は、手元で処理する操作を JSON Lines で記録します。形式、日ごとの切り替え、5 日の保持、大きさの上限は、接続先の操作ログ (`internal/audit`) と同じです。

| 項目 | 内容 |
| --- | --- |
| 既定の保存先 | Linux `~/.local/state/backscratcher/bridge-audit.log`、macOS `~/Library/Logs/backscratcher/bridge-audit.log`、Windows `%LOCALAPPDATA%\backscratcher\bridge-audit.log` |
| オプション | `--log-file PATH` (保存先)、`--log-max-bytes N` (接続先と同じ意味)、`--no-log` (記録しない) |
| 記録する操作 | 接続の開始・終了・切断・再接続 (`BL-013`)、`transfer_push`・`transfer_pull`・`transfer_delete` など手元で処理する転送、ポートの転送の開始と終了、`proxy_rules_update`、remote-dns の開始と終了、確認の答え (`session approve` と前面の確認) |
| 各記録の項目 | 時刻、セッションの名前 (`bridge` は空)、接続先 (COMMAND の要約。経路のホスト名と接続先のパス)、操作、引数 (秘密の値は接続先の記録と同じ規則で伏せる)、結果 (成功・失敗と理由)、所要時間 |

Table: 手元の監査ログ

- 中継するだけのツールの呼び出しは記録しません (接続先が記録します)。
- 書き込みに失敗しても操作は失敗させず、標準エラーへの警告を 1 分に 1 回までにします (接続先と同じ)。標準出力 (MCP の通信) には書きません。
- 記録のファイルは所有者だけが読める権限で作ります。

### SSH の切断時の再接続 (BL-013)

`bridge` と `session start` に `--reconnect` と `--reconnect-timeout DURATION` (既定 `5m`) を加えます。

- `--reconnect` がない場合の振る舞い (切断で終了コード 4) は変えません。
- `--reconnect` がある場合、接続の確立の後の切断 (COMMAND の終了、チャネルの切断、キープアライブの時間切れ) で、COMMAND を起動し直します。待ち時間は 1 秒から倍にして 30 秒までとし、最初の切断から `--reconnect-timeout` を過ぎたら、今と同じく終了コード 4 で終わります。最初の接続の失敗は、再接続の対象にしません。
- 再接続の間の MCP のツールの呼び出しは、待たずに `target disconnected; reconnecting` を含むエラーを返します。`tools/list` は、切断の前の一覧を返します。
- 再接続の後、次の順に状態を再適用します。

| 順 | 状態 | 再適用 |
| --- | --- | --- |
| 1 | 版の確認とツールの一覧 | 切断の前と同じかを確かめる。違う場合は再接続を失敗として終える (終了コード 4) |
| 2 | remote-dns | 接続先の設定を送り直す |
| 3 | プロキシ | プロキシの規則 (`proxy_rules_update` の後の規則を含む) を送り直す |
| 4 | ポートの転送 | 手元の待ち受けは保ち、接続先で待ち受ける転送を開き直す。開けないものは記録して飛ばす |
| 5 | `env_init` | 成功した最後の `env_init` の呼び出しを、同じ引数でもう一度呼ぶ |

Table: 再接続の後の再適用

- 接続先で動いていたジョブ (`exec_start` など) は戻りません。再接続の後の `job_list`・`job_read` などで、そのジョブが見つからない場合のエラーの文に、接続の切断で終わった可能性を含めます。
- 再接続の開始・成功・失敗を、`session logs` (切り離したセッション) と標準エラー、手元の監査ログ (`BL-011`) に記録します。MCP のクライアントへは、`notifications/message` (警告) で知らせます。
- `session status` は、再接続の間は `reconnecting` を表示します。
- パスワードの入力が要る経路では、`backscratcher ssh` と `ssh-pass` で保存したパスワードを使う場合だけ再接続できます。端末からの入力は待ちません。

## フェーズ 2: クライアントの使い勝手

### 進捗の通知 (BL-036)

既存の進捗の仕組み (`internal/tools/progress.go`) を当てます。クライアントが `progressToken` を送った場合だけ通知します。

| ツール | 通知 |
| --- | --- |
| `fs_copy` | 複写したバイト数と全体のバイト数 (ディレクトリは事前に数えたファイルの合計)、複写中のファイルの名前 |
| `log_query` | 読んだ記録の数。全体は不明のため `total` は送らない |
| `job_read` | 待機 (`wait_ms` など) の間、経過した時間と待機の時間 |

Table: 進捗の通知

- 間隔は既存のツールと同じ規則 (最短の間隔、最後の通知) に従います。

### 接続先のプロファイル (BL-037)

| 項目 | 内容 |
| --- | --- |
| 置き場所 | `os.UserConfigDir()` の `backscratcher/profiles/NAME.json` (Linux `~/.config/`、macOS `~/Library/Application Support/`、Windows `%APPDATA%\`)。`BACKSCRATCHER_PROFILE_DIR` で変えられる |
| 名前 | 英数字と `. _ -` だけ。先頭は英数字 |
| 内容 | `{ "command": [...], "bridge": [...], "target": [...], "description": "..." }`。`command` (必須) は経路と接続先の起動 (`--mcp` まで)、`bridge` は手元の `bridge` のオプション、`target` は接続先の `backscratcher` のオプション。未知のキーはエラー |
| 使い方 | `backscratcher bridge --profile NAME [OPTIONS] [-- COMMAND]`、`backscratcher session start --profile NAME [OPTIONS]` |
| 表示 | `backscratcher profile list` (名前と `description`)、`backscratcher profile show NAME` (内容と、組み立てたコマンドライン)、`profile dir` (置き場所) |

Table: 接続先のプロファイル

- オプションは、プロファイルの `bridge` の後にコマンドラインのものを加えます。値を 1 つだけ取るオプションはコマンドラインが優先し、繰り返せるオプション (`--forward-remote-allow-port` など) は両方を使います。
- コマンドラインで `-- COMMAND` を指定した場合は、プロファイルの `command` を使いません。
- `target` のオプションは、`args encode` と同じ実装で `--args-b64` にして、`command` の末尾に加えます。
- ファイルは手元の利用者だけが書ける場所にあることを確かめます (ほかの利用者が書ける場合はエラー)。パスワードなどの秘密の値は書かない前提とし、文書に書きます。

### 登録コマンドの生成 (BL-038)

`backscratcher register` は、エージェントへの登録のコマンドや設定を標準出力に表示します。実行はしません。

```text
backscratcher register --agent AGENT --name NAME [--bridge PATH] (--profile PROFILE | [BRIDGE_OPTIONS] -- COMMAND [TARGET_OPTIONS])
```

| `--agent` | 表示 |
| --- | --- |
| `claude` | `claude mcp add NAME -- ...` |
| `codex` | `~/.codex/config.toml` の `[mcp_servers.NAME]` の断片 |
| `copilot` | Copilot CLI の `mcp-config.json` の断片 |
| `vscode` | `.vscode/mcp.json` の `servers.NAME` の断片 |
| `agy` | Antigravity の設定の断片 |
| `json` | 汎用の `{ "command", "args" }` |

Table: register の --agent

- `--bridge` を省くと、今動いている `backscratcher` の絶対パスを使います。
- `--profile` を指定すると、`bridge --profile PROFILE` を登録する形を表示します。プロファイルが存在することを確かめます。
- `COMMAND` の後の接続先のオプションのうち、空白・引用符・`$`・`\` などを含むものは `--args-b64` にします。
- シェルのコマンド (`claude`) は、手元の OS のシェル (Windows は PowerShell、それ以外は POSIX のシェル) の規則で引用します。JSON と TOML は、それぞれの規則でエスケープします。
- 各エージェントの書式は、[コーディング エージェントの利用](../../ja/coding-agents.md) とスキルの例と一致させます。書式の分からないエージェントは `json` を使います。
- `backscratcher-connect` スキルの「登録コマンドの提示」は、このサブコマンドの出力を示す手順にします。

## ドキュメントの更新

日本語版 (`docs/ja/`) を先に更新し、同じコミットで英語版 (`docs/en/`) に反映します。

| 文書 | 内容 |
| --- | --- |
| `client.md`、`cli-without-mcp.md` | 手元の監査ログ、`--reconnect`、`--profile`。検証済みの範囲と制限 |
| `operations.md` | 手元の監査ログの保存先と内容 (接続先の操作ログの節と並べる) |
| `tools.md` | `fs_copy`・`log_query`・`job_read` の進捗の通知 |
| `reference.md` | `bridge`・`session start` の新しいオプション、`profile`、`register` |
| `coding-agents.md`、`user-guide.md` | `register` による登録の手順 |
| `.agents/skills/backscratcher-connect/SKILL.md`、`backscratcher-cli` の `SKILL.md` | `register`、`--profile`、`--reconnect` |
| `internal/tools/help/`、`backscratcher` の使い方の表示 | 該当する説明 |

Table: ドキュメントの更新

## テスト

| 対象 | テスト |
| --- | --- |
| `BL-011` | 各操作の記録の項目、秘密の値の伏せ字、`--no-log`、`--log-file`、書き込みの失敗での継続、中継するだけの呼び出しを記録しないこと |
| `BL-013` | テスト用の COMMAND (切断を起こせる偽の接続先) による再接続、待ち時間の延び方、時間切れの終了コード 4、再接続の間のエラー、再適用の順と内容 (remote-dns、プロキシの規則、接続先で待ち受ける転送、`env_init`)、版の違いでの失敗、`--reconnect` なしで今と同じこと、`session status` の `reconnecting`。CI の `ssh-e2e` で sshd の接続を切って再接続する確認 (Linux) |
| `BL-036` | `progressToken` がある場合とない場合の通知、`fs_copy` の全体の大きさ、`job_read` の待機中の通知 |
| `BL-037` | 読み込み (未知のキー、名前の検査、権限の検査)、オプションの合成と優先、`-- COMMAND` の上書き、`target` の `--args-b64`、`profile list`・`show`・`dir` |
| `BL-038` | 各 `--agent` の出力 (ゴールデンのファイル)、`--profile`、空白や引用符を含む値の `--args-b64`、POSIX と PowerShell の引用、JSON・TOML のエスケープ |

Table: テスト

## 受入条件

1. 追加・変更した仕様に対応する単体テストが追加され通過すること
2. ローカルの `make check` が通過すること
3. 各フェーズの PR 上の GitHub Actions CI 全 14 ジョブが通過すること。CI のログで、`ssh-e2e` の再接続の確認が飛ばされずに動いたことを確かめること
4. 日本語版 (`docs/ja/`)・英語版 (`docs/en/`)・埋め込みヘルプ・`SKILL.md` が最終仕様と一致し、`AGENTS.md` の文書規約に適合していること。CI で確認できない環境の項目 (MFA の経路での再接続、多段の SSH の実環境、各エージェントでの登録の実際の動作など) は「未検証」と記載すること
5. 問題がなければ両フェーズの完了後に GitHub Release を発行する (最終実行は第 3 ゲートで判断)

## 作業の進め方

- 実装は、先行案件 `261216-backlog-iteration21` のマージの後に始めます。
- 計画文書 (この最終仕様を含む) を PR で `main` へ反映します。
- フェーズ 1、フェーズ 2 は、それぞれ実装用のブランチ (別の worktree) で課題ごとにコミットし、別の PR にします。並行して実装し、先に CI を通ったものから順にマージし、後のものはマージの前に `main` へ取り込み直します。
- 作業は `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲し、推進役がレビュー、ローカル検証、git 操作を行います。
- 各 PR は CI 全 14 ジョブの通過を確認してから `main` へマージします。

## 永続的知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| 手元の監査ログと接続先の操作ログの役割の分担 (中継するだけの呼び出しは接続先に残る) | `docs/ja/operations.md` (英語版も) |
| 再接続で戻る状態と戻らない状態 (ジョブ) | `docs/ja/client.md` (英語版も)、コード コメント |
| プロファイルに秘密の値を書かない前提と、ファイルの権限の検査 | `docs/ja/client.md` (英語版も) |

Table: 永続的知見の反映計画
