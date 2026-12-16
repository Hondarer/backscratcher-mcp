<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-16 17:30:39 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261216-backlog-iteration25-overview.md`、`261216-backlog-iteration25-discussion.md`、`261216-backlog-iteration25-lightadr.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261216 残課題対策 25 最終仕様

ファイル名: `261216-backlog-iteration25-design.md`

## 概要

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) のうち、ユーザーの介在が要らない 6 課題を、3 つのフェーズで対処します ([LADR-002](261216-backlog-iteration25-lightadr.md#ladr-002-本案件の対象範囲とフェーズ))。

| フェーズ | 課題 | 内容 | 主な変更対象 |
| --- | --- | --- | --- |
| 1 | `BL-050` | MCP の Prompts (調査の手順 4 つ) | `internal/tools/` (新しいファイル)、`internal/server/`、`internal/bridge/` |
| 1 | `BL-051` | MCP の Resource Template `backscratcher://file/{path}` | `internal/tools/`、`internal/bridge/` |
| 1 | `BL-052` | MCP の Completions (ファイルのパス、値の決まった引数) | `internal/server/`、`internal/bridge/` |
| 1 | `BL-053` | MCP の Logging の通知 (警告と診断の事象) | `internal/tools/`、`internal/server/`、`internal/bridge/` |
| 2 | `BL-049` | `call` の複数の `--session` (読み取りのツールだけ) | `internal/cli/` |
| 3 | `BL-064` | CI でのシェルの補完の確認の追加 (zsh、fish、macOS、Git Bash) | `.github/workflows/ci.yml`、`scripts/check-completion.sh`、`internal/cli/completion/` |

Table: 対象課題

決定の根拠は [LADR-005](261216-backlog-iteration25-lightadr.md#ladr-005-bl-050-調査の手順-prompts)〜[LADR-009](261216-backlog-iteration25-lightadr.md#ladr-009-bl-049-複数ホストの横断) と [LADR-002](261216-backlog-iteration25-lightadr.md#ladr-002-本案件の対象範囲とフェーズ) です。既存のツールの振る舞いと既定の動作は変えません。

## フェーズの境界

- フェーズ 1 は接続先の MCP サーバー (`internal/server/`、`internal/tools/`) と `bridge` の中継 (`internal/bridge/`) を変えます。
- フェーズ 2 は `internal/cli/` (`call`) だけを変えます。補完 (`internal/cli/completion.go`) は、`call` の `--session` が複数指定できることに合わせて直す場合だけ触れます。
- フェーズ 3 は CI の設定と補完の確認のスクリプトを変えます。補完のスクリプトに不具合が見つかった場合は `internal/cli/completion/` を直します (フェーズ 2 とファイルが重なる場合は、後にマージする側が取り込み直します)。

## フェーズ 1: MCP の機能

### 調査の手順 (Prompts、BL-050)

接続先の `backscratcher --mcp` は、次の 4 つの Prompts を登録します。本文は英語で、どのツールをどの順で、どの引数で使うかを書きます。使うツールは読み取りのツールだけです。

| 名前 | 引数 | 手順の要点 |
| --- | --- | --- |
| `investigate_high_cpu` | `pid` (任意) | `sys_get_info` で負荷の概要、`proc_list` で CPU の使用率の高いプロセス、`proc_inspect` でそのプロセスの詳細 (`pid` があればそこから) |
| `investigate_disk_full` | `path` (任意。既定は接続先のルート) | `disk_list` で使用率、`fs_du` で大きなディレクトリー、`search_find` で大きなファイルや古いログ |
| `investigate_network` | `host` (必須)、`port` (任意) | `net_get_config` と `net_list_interfaces` で設定、`net_check` で名前解決と接続、`net_list_connections` と `net_list_listeners` で接続の状態 |
| `investigate_service_failure` | `service` (必須)、`since` (任意。値の候補は `15m`、`1h`、`24h`) | `svc_status` で状態、`log_query` で起動の前後のログ、`svc_list` で依存するサービス |

Table: Prompts

- 手順が頼るツールが 1 つでも有効でない場合 (`--tools`、`--read-only` で外れたもの、OS にないもの) は、その Prompt を登録しません。
- 手順の本文は、ツールの名前を `tools.Definitions()` の名前と照らして単体テストで確かめます (名前の変更で手順が古くならないように)。
- `bridge` は、接続先の初期化の結果に Prompts の能力がある場合だけ、`prompts/list` と `prompts/get` を中継します。再接続の中は、ヘルプの Resources と同じく再接続中のエラーを返します。

### Resource Template (BL-051)

- 接続先は `backscratcher://file/{path}` を Resource Template として登録します (`fs` のグループが有効な場合だけ)。`path` は URI のエスケープを解いた絶対パスです (Windows は `C:/...` か `C:\...`)。
- 読み取りは `fs_read` と同じ処理を通します: ポリシーの読み取りの検査、パスの検査、出力の上限、伏せ字、操作ログ (名前は `resources/read`、引数は URI)。確認を求める設定 (`--confirm`) で `fs_read` が確認の対象になる場合は、Resource の読み取りを拒否します (Resources には確認の往復がないため)。
- テキストとして読めるファイルは `text` (MIME は拡張子から推定し、既定は `text/plain`)、それ以外は `blob` (base64) で返します。上限で切れた場合は、内容の末尾に切れたことを示す行を加えずに、`_meta` に `truncated: true` を入れます。
- ディレクトリー、存在しないパス、拒否されたパスは、MCP のエラー (Resource が見つからない、または拒否) を返します。
- `bridge` は `resources/templates/list` を中継し、テンプレートに合う URI の `resources/read` を接続先へ送ります。

### Completions (BL-052)

- 接続先は `completion/complete` に答えます (サーバーの能力に `completions` を加えます)。
- `backscratcher://file/{path}` の `path`: 入力された値のディレクトリーの部分を読み、名前が残りの部分で始まる項目を返します。ディレクトリーには末尾の区切りを付けます。ポリシーで読めない項目は返しません。上限は 100 件で、超えた場合は `hasMore` を真にします。ディレクトリーを読めない場合は候補なしです。
- Prompts の引数: `investigate_service_failure` の `since` に、値の候補を返します。それ以外の引数は候補なしです。
- `bridge` は `completion/complete` を接続先へ中継します。

### Logging の通知 (BL-053)

- 接続先は Logging の能力を示し、次の事象を `notifications/message` で通知します。`logger` は `backscratcher`、`data` は事象の種類 (`event`)、ツールの名前、短い説明を持つオブジェクトです。値には伏せ字を適用します。

| 事象 | 水準 |
| --- | --- |
| ポリシーによる拒否 (ツールの呼び出し、Resource の読み取り) | `warning` |
| 出力の上限への到達 (結果が切れた) | `info` |
| 伏せ字の適用 (結果のどこかを伏せた) | `info` |
| remote-dns の不調 (アダプターを使えない、中継の問い合わせの失敗) | `warning` |
| ジョブの異常な終了 (0 以外の終了コード、シグナル、上限での停止) | `warning` |

Table: Logging の通知

- 通知はリクエストの中の事象ならそのセッションへ、ジョブの終了のようにリクエストの外の事象ならサーバーのすべてのセッションへ送ります。クライアントが `logging/setLevel` で水準を指定するまで送りません (SDK の動作)。
- 同じ事象が短い時間に続く場合 (remote-dns の失敗など) は、事象の種類ごとに 10 秒に 1 回までにします。
- `bridge` は、接続先に Logging の能力がある場合、接続と再接続の後に接続先へ `logging/setLevel` (`info`) を送ります。中継の先の手元の各セッションでは、そのセッションが指定した水準で絞ります (SDK の `ServerSession.Log` の動作)。

## フェーズ 2: 複数ホストの横断 (BL-049)

- `backscratcher call` の `--session NAME` を複数回指定できるようにします (`--session A --session B`、`--session=A,B` は受け付けない)。1 つの場合の振る舞いは変えません。
- 2 つ以上の場合:
    - 各セッションへの接続、ツールの確認、引数の変換を並列に行います。ツールがどれかのセッションにない場合と、どれかのセッションでツールの `readOnlyHint` が真でない場合は、どのセッションも呼ばずに使い方の誤り (終了コード 2) とします。
    - 結果は、セッションの名前をキーとするオブジェクトの JSON で出します。値は 1 つの場合に出す JSON と同じで、失敗したセッションは `{"error": "..."}` にします。`--pretty` は全体に効きます。`--field KEY` は各セッションの値に効かせます。
    - 終了コードは、すべて成功で 0、どれかが失敗で 1 (ツールのエラーを含む)、どれかのセッションがない場合は 4 です。
    - 同時に呼ぶ数の上限は 8 です。
- `tools` の `--session` は 1 つのままです。
- 補完は、`--session` の後にセッションの名前を出す今の動作を保ちます。複数の `--session` がある場合、ツールの名前とキーは最初のセッションから出します。

## フェーズ 3: CI でのシェルの補完の確認 (BL-064)

- `test` ジョブの Linux (`ubuntu-latest`、`ubuntu-24.04-arm`) で、補完の確認の前に `zsh` と `fish` を入れます (`sudo apt-get install -y zsh fish`)。
- macOS (`macos-latest`、`macos-26-intel`) で `scripts/check-completion.sh` を動かします。macOS の既定の bash (3.2) と zsh で確かめます。bash 3.2 で補完のスクリプトが動かない場合は、スクリプトを bash 3.2 でも動くように直します。
- `windows-latest` の Git Bash (`shell: bash`) で `scripts/check-completion.sh` を動かします (実行ファイルは `backscratcher.exe`)。
- 入れたシェルがない場合に `skip` とする動作は、ローカルでの実行のために残します。CI では、確認するシェルを環境変数 (`BACKSCRATCHER_COMPLETION_REQUIRE=bash,zsh,fish` など) で指定し、それがない場合に失敗させます。
- 通ったシェルと OS を、`cli-without-mcp.md` の検証済みの範囲で「検証済」にします。

## ドキュメントの更新

日本語版 (`docs/ja/`) を先に更新し、同じコミットで英語版 (`docs/en/`) に反映します。

| 文書 | 内容 |
| --- | --- |
| `reference.md` | Prompts、Resource Template、Completions、Logging の通知 (事象と水準)、`call` の複数の `--session` |
| `client.md` | `bridge` が中継する MCP の機能 (Prompts、Resource Templates、Completions、Logging の水準)。検証済みの範囲と制限 |
| `cli-without-mcp.md` | `call` の複数の `--session` と出力の形。補完の検証済みの範囲 |
| `development.md` | CI の補完の確認 (シェルと OS) |
| 埋め込みヘルプ (`internal/tools/help/`)、`backscratcher-cli` の `SKILL.md`、使い方の表示 | 該当する説明 |

Table: ドキュメントの更新

## テスト

| 対象 | テスト |
| --- | --- |
| `BL-050` | 有効なツールに応じた Prompts の登録と非登録、`prompts/get` の引数の検査と本文、本文のツールの名前が実在すること、`bridge` 経由の `prompts/list` と `prompts/get` |
| `BL-051` | テキストと `blob`、上限で切れた場合、ポリシーで拒否されたパス、ディレクトリーと存在しないパス、伏せ字、操作ログ、`bridge` 経由の読み取り |
| `BL-052` | パスの候補 (前方一致、ディレクトリーの区切り、ポリシーで読めない項目の除外、100 件と `hasMore`)、`since` の候補、`bridge` 経由 |
| `BL-053` | 各事象の通知と水準、`setLevel` の前は送らないこと、伏せ字、10 秒に 1 回までの抑止、`bridge` が `setLevel` を送り中継すること |
| `BL-049` | 2 つのセッションの結果の形、片方の失敗、読み取りでないツールとツールのないセッションの拒否 (どのセッションも呼ばないこと)、終了コード、`--pretty` と `--field` |
| `BL-064` | CI のログで、`ubuntu-latest`・`ubuntu-24.04-arm` の bash・zsh・fish、macOS の 2 つのランナーの bash・zsh、`windows-latest` の Git Bash の `ok   completion` の行を確かめる |

Table: テスト

## 受入条件

1. 追加・変更した仕様に対応する単体テストが追加され通過すること
2. ローカルの `make check` が通過すること
3. 各フェーズの PR 上の GitHub Actions CI 全 14 ジョブが通過すること。フェーズ 3 は、CI のログで各シェルの補完の確認が飛ばされずに動いたことを確かめること
4. 日本語版 (`docs/ja/`)・英語版 (`docs/en/`)・埋め込みヘルプ・`SKILL.md` が最終仕様と一致し、`AGENTS.md` の文書規約に適合していること。CI で確認できない項目 (各 MCP クライアントでの Prompts、Resource Templates、Completions、Logging の表示と操作) は「未検証」と記載すること
5. 問題がなければすべてのフェーズの完了後に GitHub Release を発行する (最終実行は第 3 ゲートで判断)

## 作業の進め方

- 計画文書 (この最終仕様を含む) を PR で `main` へ反映します。
- フェーズ 1〜3 は、それぞれ実装用のブランチ (別の worktree) で課題ごとにコミットし、別の PR にします。並行して実装し、先に CI を通ったものから順にマージし、後のものはマージの前に `main` へ取り込み直します。
- 作業は `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲し、推進役がレビュー、ローカル検証、git 操作を行います ([LADR-003](261216-backlog-iteration25-lightadr.md#ladr-003-推進体制と委譲順序および事前承認))。
- 各 PR は CI 全 14 ジョブの通過を確認してから `main` へマージします。

## 永続的知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| 接続先が通知する事象と水準、`bridge` の水準の扱い | `docs/ja/reference.md`、`docs/ja/client.md` (英語版も) |
| 複数のセッションの `call` を読み取りのツールに限る理由 | `docs/ja/cli-without-mcp.md` (英語版も)、コード コメント |
| CI で確かめる補完のシェルと OS | `docs/ja/development.md` (英語版も) |

Table: 永続的知見の反映計画
