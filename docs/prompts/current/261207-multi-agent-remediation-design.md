<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-07 08:39:04 JST
最終更新エージェント: claude code (back-wsl)
稼働 OS: Linux (WSL)
上流文書: 261207-multi-agent-remediation-overview.md (全体管理文書)、261207-multi-agent-remediation-discussion.md (検討用 Markdown、合意版 3)、261207-multi-agent-remediation-lightadr.md (簡易 ADR)、261206-backscratcher-rename-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: 261207-multi-agent-remediation-backlog.md (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。全体管理文書の再開手順に従ってください。この文書は承認された章 (群) の範囲でだけ、対象成果物の変更の根拠になります。各章の承認の状態は全体管理文書の「対象成果物と合意版」で確認してください。
-->

# 261207 複数エージェント対策 最終仕様

ファイル名: `261207-multi-agent-remediation-design.md`

この文書は、対策元の残課題一覧の 22 件 (群 B〜E) の対策の最終仕様です。第 1 章は全群に共通する進め方、第 2 章〜第 5 章は群ごとの仕様で、承認は第 2 章〜第 5 章の章ごとに受け付けます。第 1 章は、最初に承認された章とあわせて有効になります。

## 1. 共通の進め方

### 1.1. 役割と委譲

作業の立案、管理、レビューは claude code (back-wsl) が行い、実施は次の委譲先に依頼します。課題ごとの委譲先は各章の表に記載します。

| 難易度 | 委譲先 | 起動の形 |
| --- | --- | --- |
| 低 | grok | `grok` の非対話の実行 (リポジトリの作業ツリーを指定) |
| 中 | kiro-cli (モデル auto) | `kiro-cli chat` の非対話の実行 |
| 高 | kiro-cli (モデル opus5.5) | `kiro-cli chat` の非対話の実行 (モデルを指定) |
| 文章 | agy (モデル neon、推論 medium) | `agy -p --model gemini-4-neon-medium` |

- 委譲先への指示には、対象の課題 ID、この文書の該当節、受入条件、`AGENTS.md` の規約 (UTF-8 / LF、日本語版を先に編集して英語版へ同時に反映、`go build` の出力の扱い、文書の規約) を含めます。
- 委譲先は、課題ごとに `git worktree` で分けた作業ツリーとブランチで作業します。ブランチ名は `fix/bl-NNN-<短い名前>` (文書は `docs/bl-NNN-<短い名前>`) とします。
- 委譲先が受入条件を満たせなかった場合、または claude code のレビューで指摘がある場合は、同じ委譲先に手直しを依頼します。2 回の手直しで解消しない場合は、1 段上の委譲先 (低 → 中 → 高) に引き継ぎます。
- 実施の途中で、この文書にない仕様の判断が必要になった場合は、作業を止め、検討用 Markdown に新しい Q を追加してユーザーに確認します。

> [!NOTE]
> 課題の記載 (行番号、ファイル名) は対策元の残課題一覧の時点のもので、改名 (`remote-hands` から `backscratcher`) の前の名前を含みます。委譲先は、作業の最初に現在のコードで事象を確かめ、すでに解消している部分は対象から外して、その旨を報告します。

### 1.2. Pull Request とマージ

- PR は課題ごとに作ります。まとめる課題は各章に明記します。
- PR の説明には、課題 ID、変更の要約、受入条件ごとの確認の結果を記載します。
- claude code は、自身のレビューで指摘が残っていないことと、CI の全ジョブの成功を確かめてから、PR をマージします。CI の失敗が変更と無関係な既知の不安定なテスト (BL-108、BL-118 など) による場合は、失敗したジョブを 1 回だけ再実行し、再び失敗した場合はマージせずに原因を調べます。
- dependabot などが作った PR はマージしません。

### 1.3. 検証の環境

| 環境 | 用途 |
| --- | --- |
| WSL2 (Linux 6.18.58.1-microsoft-standard-WSL2、amd64) | `go test`、`go test -race`、`go vet`、node・sh・python のテスト。Go はモジュール キャッシュの Go 1.27.3 を `GOTOOLCHAIN=local` で使います |
| podman のコンテナー (WSL) | スキルのスクリプトのテスト、ポート転送の検証、接続先の代わり |
| Windows 11 (back-win) | Windows での `go test`、PowerShell のスクリプトとテスト、Windows の DACL、Windows の接続先でのポート転送 |
| GitHub Actions | PR の CI (ubuntu、windows、macos)。ワークフローの変更は PR の CI で確かめます |

- back-win への依頼は、セッション間のメッセージで、実行するコマンドと期待する結果を示して行います。結果は全体管理文書の「反映と検証の記録」に残します。
- 負荷をかけた繰り返し実行は、`go test -race -count=N` を、別の端末で CPU を使い切る処理 (例: `stress-ng` がない場合は並行した `go build` の繰り返し、または `GOMAXPROCS=1`) と同時に実行する形とします。課題ごとの `N` は各章に記載します。

### 1.4. 作業の順序

同じファイルを変える課題は、次の順で進め、先の PR のマージ後に後の課題のブランチを作ります。それ以外は並行して進めます。

1. BL-091 (リファレンスの分割) → BL-089、BL-090、BL-095 (分割後の文書を変える)
2. BL-071 (共通の補助処理) → BL-068、BL-069、BL-070、BL-076 (同じスクリプトを変える)
3. BL-080 (`make check`) → BL-078、BL-079 (同じワークフローを変える)。BL-079 の SHA の固定は、BL-078 の dependabot の設定とあわせて最後に行います
4. BL-093 の環境変数の改名 (`BSCS_*`、`BSVR_*`) は、BL-068 と BL-071 のマージの後に行います

## 2. 群 B テストの追加と安定化

### 2.1. 課題と委譲先

| 課題 ID | 内容 | 難易度 | 委譲先 | PR |
| --- | --- | --- | --- | --- |
| BL-062 | 回帰テスト 8 つの追加 | 中 | kiro-cli (auto) | Go のテスト (7 つ) と Windows の DACL (1 つ) を別の PR に分けます |
| BL-106 | 時間に依存するテストの修正 | 中 | kiro-cli (auto) | 1 つ |
| BL-108 | `TestNegotiationRules` の間欠的な失敗 | 高 | kiro-cli (opus5.5) | BL-118 とまとめて 1 つ (同じ `internal/channel` の不安定なテスト) |
| BL-118 | `TestWindowUpdatesAreCoalesced` の間欠的な失敗 | 高 | kiro-cli (opus5.5) | BL-108 と同じ |
| BL-112 | remotedns のテストの待ち受けの失敗 (Windows) | 低 | grok | 1 つ |
| BL-128 | `TestLogQueryGrepScansBack` の WSL での失敗 | 低 | grok | 1 つ |

### 2.2. BL-062 回帰テストの追加

次の 8 つのテストを追加します。すでに同等のテストがあるものは、追加せず、既存のテストの名前を PR に記載します。

1. `parseFlags` が位置引数を拒否すること (`cmd/backscratcher`)
2. 先頭のプロセスの終了後に残るプロセスと孫プロセスを、`StopAll` と終了処理が止めること (`internal/jobs`、`internal/proc`)
3. 許可外のホストへのリダイレクトと、`proxy` 引数が許可の規則で拒否されること (`internal/server`)
4. `exec_sudo` の `timeout_sec` で、コマンドが終了すること (CI のパスワードなしの sudo を使い、sudo がない環境では省く)
5. `log_query` の `grep` の走査の範囲 (BL-036 の事象)
6. 2xx 以外の応答での `save_to` の扱い (BL-035 の事象)
7. チャネルと bridge の不具合の再現テスト (対策元の残課題一覧の BL-001、BL-015、BL-023〜BL-026、BL-032 のうち、テストがないもの)
8. Windows の DACL (`internal/ownerdir`、`internal/routeproxy` の本人だけの権限) の確認 (Windows でだけ実行)

**受入条件**:

- 追加したテストが、WSL の `go test -race` (1〜7) と back-win の `go test` (8) で成功します。
- 1〜7 の各テストは、対応する修正を一時的に戻すと失敗することを、claude code が確かめます (確かめた結果を PR に記載)。

### 2.3. BL-106 時間に依存するテストの修正

対象は、`internal/server/features_test.go`、`internal/server/session_env_test.go`、`internal/server/session_env_startup_test.go`、`internal/forward/forward_test.go`、`internal/routeproxy/routeproxy_test.go` のうち、経過時間の上限、固定の待機、短い期限を前提にするテストです。

- 経過時間の上限は、テストが確かめたい性質 (例: 応答が待たずに返る) を保ったまま、上限を CI の遅さに対して十分な値にするか、条件の成立を待つ形に変えます。
- 固定の待機は、状態の確認 (既存の待機の補助関数があればそれを使う) に置き換えます。
- 失敗のメッセージに、待った条件と経過時間を含めます。

**受入条件**:

- 対象のパッケージで、負荷をかけた `go test -race -count=20` が失敗しません。
- 修正の前の同じ実行で失敗が観測された場合は、その回数を PR に記載します。観測されなかった場合は、その旨を記載します。

### 2.4. BL-108、BL-118 間欠的な失敗

1. 負荷をかけた `go test -race -count=200 -run '^(TestNegotiationRules|TestWindowUpdatesAreCoalesced)$' ./internal/channel` で再現を試みます。
2. 再現した場合、または失敗を決定的に起こすテスト (遅延を差し込んで同じ失敗を起こすもの) で原因を確かめられた場合は、原因を直し、同じ実行で失敗しないことを確かめて完了とします。テストの条件を緩める修正は、条件が厳しすぎることを原因として確かめた場合に限ります。
3. 原因を確かめられない場合は、失敗時の状況 (BL-108 はどの規則の組み合わせか、BL-118 は data と window のフレームの数と時刻) をテストのログに出す変更だけを入れ、この案件の残課題一覧に残します。

> [!IMPORTANT]
> 読解だけで推定した原因の修正では、完了としません。

**受入条件**: 上の 2 または 3 のどちらで終えたかと、その根拠 (再現の手順、実行の回数と結果) を PR に記載します。

### 2.5. BL-112 remotedns のテストの待ち受け

`internal/remotedns/stub_test.go` のテストが待ち受けるアドレスを、空きポートを調べてから待ち受け直す形ではなく、ポート 0 で直接待ち受けて得たアドレスを使う形にします。同じ形の処理がテストの補助にあれば、そこも直します。

**受入条件**: WSL と back-win で `go test -count=20 ./internal/remotedns` が成功します。

### 2.6. BL-128 TestLogQueryGrepScansBack

原因は速度制限ではなく、systemd 239 の `journalctl --reverse -n N` が最新の約 `N-1` 件を返さない不具合です ([Q-038](261207-multi-agent-remediation-discussion.md#q-038-bl-128-の原因が-journald-の速度制限ではなかった場合の扱い))。`log_query` を直します (委譲先: kiro-cli auto)。

1. `logPager` の 1 ページ目の前に、同じ絞り込みの引数で `journalctl -n 1 -o json` (`--reverse` なし) を実行し、最新の行の `__CURSOR` を得ます。該当する行がなければ、結果は空です。
2. 1 ページ目は `--reverse --cursor <最新の行> -n N` で読み、カーソルの行を結果に含めます。2 ページ目からは現在の動作 (前のページの最も古い行のカーソルから、その行を落として読む) のままです。
3. `TestLogQueryGrepScansBack` は変更しません。1 ページ目に最新の行が含まれることを確かめるテストを追加します。

**受入条件**:

- WSL (systemd 239) で `go test -count=3 -run TestLogQueryGrepScansBack ./internal/server` が成功し、CI の ubuntu でも成功します。
- WSL で、`log_query` の結果の並びが、`journalctl --reverse` (`-n` なし) の先頭からの並びと一致します。`unit`、`since`、`until`、`priority`、`user` の絞り込みと `grep` の組み合わせでも一致します。
- `journalctl` の呼び出しの増加は、問い合わせごとに 1 回だけです。
- 新しい systemd (CI の ubuntu) で、既存の `log_query` のテストがすべて成功します。
- 条件を満たせない場合は作業を止め、Q-038 の B へ切り替えるかを確認します。

## 3. 群 C スキルのスクリプト

### 3.1. 課題と委譲先

| 課題 ID | 内容 | 難易度 | 委譲先 | PR |
| --- | --- | --- | --- | --- |
| BL-071 | 共通の補助処理の正本と複製の一致の検査 | 中 | kiro-cli (auto) | 1 つ |
| BL-068 | code-server の版の更新と削除 | 中 | kiro-cli (auto) | 1 つ |
| BL-069 | connect の削除と状態確認 | 中 | kiro-cli (auto) | 1 つ |
| BL-070 | Windows の取得処理を `curl.exe` にそろえる | 中 | kiro-cli (auto) | 1 つ |
| BL-076 | スキルのテストの不足の補完 | 中 | kiro-cli (auto) | 1 つ |

各課題で `SKILL.md` や開発ガイドの文面を変える場合は、委譲先がスクリプトとあわせて変えます。文面が長い場合は、claude code が agy に推敲を依頼します。

### 3.2. BL-071 共通の補助処理

- 正本を `scripts/skill-lib/posix.sh` (リポジトリのルートの `scripts/`。スキルの外) に置きます。内容は POSIX sh で書き、BusyBox と macOS でも動く処理だけにします。
- 正本に入れるのは、3 つのスキルで重複している処理 (`die`、`require_cmd`、`sha256sum` と `shasum` の切り替え、空き容量の確認など) です。`sha256sum` に `--quiet` は渡しません。
- 各スキルには、正本と同じ内容の複製を `scripts/lib/posix.sh` として置き、既存の重複した定義を複製の読み込みに置き換えます。複製の先頭には、正本の場所と「直接編集しない」旨のコメントを置きます。
- 複製が正本と一致することを確かめるテストを、`go test` (例: `internal/doclinks` と同じ形のリポジトリの検査のテスト) か node のテストで追加し、CI で実行します。
- VS Code のプロセスの検出を、`/proc` の走査へ移します (`pgrep` がない環境でも動くように)。

**受入条件**: 複製を 1 文字変えるとテストが失敗し、戻すと成功します。既存のスキルのテスト (node、sh、コンテナー) と shellcheck (CI) が成功します。

### 3.3. BL-068 code-server の版の更新と削除

- `scripts/linux/install.sh` (と Windows の対応するスクリプト) に `--prune` を追加します。指定したときだけ、導入した版以外の `code-server-*` を削除します。
- `install.sh` は、導入に成功した後に、使った配布物のアーカイブを `packages/` から削除します。
- `uninstall.sh --purge` と `SKILL.md` の削除の手順を、一時ディレクトリのソケットのフォルダー (`start.sh` が作るもの) と、クライアント側の複製まで広げます。
- `SKILL.md` に「版の更新の後」の節を追加し、新しい版の動作を確かめてから `install.sh --prune` を実行する手順を記載します。

**受入条件**: `tests/extensions.test.sh` と同じ形のスタブのテストで、`--prune` の有無で残る版、導入後のアーカイブの削除、`--purge` の削除の範囲を確かめ、Oracle Linux 8 と 10 のコンテナーで成功します。Windows のスクリプトの変更は back-win で実行して確かめます。

### 3.4. BL-069 connect の削除と状態確認

- `scripts/uninstall.sh ROUTE [PATH]` を追加します。既定では配置物 (実行ファイル、`.new`、名前解決のアダプター、`VERSION`) だけを削除し、`--purge` を指定したときだけ利用者のデータ (操作ログ、セッションの状態) も削除します。Linux と Windows の接続先に対応し、Windows へのコマンドは既存の `ps.sh` の `ps_encode` で送ります。
- 状態確認のモード (例: `deploy.sh --status ROUTE`、または `status.sh ROUTE`) を追加し、手元の bridge の版、`bin/VERSION`、接続先の `--version` の値を並べ、違いがあれば示します。
- `deploy.sh` の結果に、接続先の実際の `--version` の出力を表示します。
- `SKILL.md` の削除の説明を、スクリプトの使い方に置き換えます。

**受入条件**: 既存の `tests/deploy.test.sh` と同じ形のスタブのテストで、削除の範囲 (`--purge` の有無)、状態確認の出力、`deploy` の版の表示を確かめます。podman のコンテナーを接続先にして、`deploy` → 状態確認 → `uninstall` を実行し、配置物が残らないことを確かめます。Windows の接続先は back-win で確かめます。

### 3.5. BL-070 Windows の取得処理

- `backscratcher-code-server/scripts/windows/download.ps1` と `backscratcher-vscode-remote-ssh/scripts/client/fetch.ps1` のすべての要求を `System32\curl.exe` で行い、JSON は `ConvertFrom-Json` で解析します。
- 再試行の引数を、sh の実装 (`fetch.sh`) と同じにします。
- 使われるプロキシの設定 (`HTTPS_PROXY` などの環境変数) を、各スキルの `SKILL.md` に記載します。

**受入条件**: PSScriptAnalyzer (CI) が成功します。back-win で両方のスクリプトを実行し、取得に成功することを確かめます。プロキシのある環境での確認は、back-win でプロキシを用意できない場合は未検証として記載します。

### 3.6. BL-076 スキルのテスト

- 現状の connect スキルのテスト (`deploy.test.sh`、`detect.test.sh`、`probe.test.sh`、`remote.test.sh`) を確かめ、`remote.sh` のコマンドの組み立て (経路の解析と引用、`safe_dir`、候補の切り替え) と `deploy.sh` の Windows 向けのアップロードのコマンドのうち、テストがないものを追加します。
- 版の範囲の判定の 2 つの実装 (`resolve_extensions.py` の `satisfies`、`download.ps1` の `Test-EngineRange`) に、同じ表を使うテストを追加します。表は 1 つのファイルに置き、両方のテストから読みます。
- PowerShell のテストは、追加のモジュールを使わない形で書き、CI の `skills-windows` のジョブで実行します。
- `remote-dns.test.mjs` は、win32 では省きます。
- 開発ガイドのテストのコマンドの記載を更新します。

**受入条件**: 追加したテストが WSL と CI (ubuntu、windows) で成功し、back-win の Windows で `node --test .agents/skills/*/tests/*.test.mjs` が失敗しません (省いたものは省いたと表示されます)。

## 4. 群 D CI とビルド

### 4.1. 課題と委譲先

| 課題 ID | 内容 | 難易度 | 委譲先 | PR |
| --- | --- | --- | --- | --- |
| BL-080 | `make check`、開発ガイドの `sh` の要件、`.gitignore` | 中 | kiro-cli (auto) | 1 つ |
| BL-078 | `toolchain` の行、govulncheck、dependabot | 低 | grok | 1 つ |
| BL-079 | リリース物のチェックサムと来歴、権限の分離、`edited` の除外、SHA の固定 | 中 | kiro-cli (auto) | 1 つ |
| BL-126 | 正本から `docs/prompts/` へのリンクの検出 | 低 | grok | 1 つ |

### 4.2. BL-080 Makefile と .gitignore

- `make check` を追加し、CI の ubuntu のジョブと同じ検査を実行します: スキルのスクリプトの実行権限、文字コード (CR、BOM、スキルのスクリプトの ASCII)、`gofmt -l`、`go vet` (Linux、Windows、macOS)、`go test`、`go test -race`、スキルの node のテスト、shellcheck。shellcheck と node がない環境では、その検査を省いた旨を出力して続けます (CI では必須)。コンテナーを使うスキルのテストと sudo のテストは、`make check` に含めません。
- CI の該当する手順は、`make check` を構成する個別のターゲット (例: `make check-encoding`) を呼ぶ形にし、検査の定義を `Makefile` の 1 か所にします。
- 開発ガイド (`docs/ja/development.md`、`docs/en/development.md`) の開発環境に、Windows では `sh` (Git for Windows または MSYS2) が PATH に必要なことと、`make check` を記載します。
- `.gitignore` から使われていない `/prompts/` を削除し、`.claude/` を追加します。

**受入条件**: WSL で `make check` が成功し、検査の 1 つを故意に失敗させると `make check` が失敗します。PR の CI が成功します。

### 4.3. BL-078 ツールチェーンと依存の更新

- `go.mod` に、その時点の最新の Go 1.27 のパッチの `toolchain` の行を加えます (`go` の行は変えません)。
- CI の ubuntu のジョブに `govulncheck ./...` を加え、検出したら失敗させます。
- `.github/dependabot.yml` を追加し、`gomod` と `github-actions` を毎週確認します。
- 開発ガイドの依存の節に、Go の版の決め方と、dependabot の PR の扱いを記載します。

**受入条件**: PR の CI が成功し、`setup-go` が `toolchain` の版を使ったことをジョブのログで確かめます。WSL で `govulncheck ./...` を実行し、結果を PR に記載します。

### 4.4. BL-079 リリースのワークフロー

- `release.yml` の起動から `edited` を外します。
- ワークフローの既定の権限を `contents: read` にし、ビルドとテストのジョブは書き込みの権限を持たないようにします。アップロードは、`contents: write`、`id-token: write`、`attestations: write` を持つ別のジョブで、ビルドのジョブの成果物を受け取って行います。
- リリースのアセットに `SHA256SUMS` (すべてのアーカイブの SHA-256) を加え、`actions/attest-build-provenance` で来歴の証明を作ります。
- `ci.yml`、`release.yml`、`dns-lib.yml` のアクションを、コミットの SHA で固定し、行末に版をコメントで書きます。
- 開発ガイドのリリースの節と README に、ダウンロードしたアーカイブの検証の方法 (`sha256sum -c SHA256SUMS`、`gh attestation verify`) を記載します。

**受入条件**: ワークフローの構文を `actionlint` (取得できる場合) で確かめ、PR の CI が成功します。リリースのワークフローの実際の動作は、次のリリースで確かめるまで未検証とし、この案件の残課題一覧に記載します (リリースの作成は、この案件の範囲外です)。

### 4.5. BL-126 リンクの検査

`internal/doclinks` の検査に、正本の文書 (`docs/ja/`、`docs/en/`、`README.md`、`docs/README.md`、`.agents/skills/*/SKILL.md`) から `docs/prompts/` へのリンクを検出して失敗させる規則を加えます。開発ガイドの「文書のリンクの検査」の節に記載します。

**受入条件**: 正本の文書に `docs/prompts/` へのリンクを一時的に加えるとテストが失敗し、戻すと成功します。

## 5. 群 E 文書の整理

### 5.1. 課題と委譲先

| 課題 ID | 内容 | 難易度 | 委譲先 | PR |
| --- | --- | --- | --- | --- |
| BL-091 | リファレンスの分割と構造の修正 | 文章 | agy | 1 つ |
| BL-089 | 文書規約に合わない記述 | 文章 | agy | 1 つ |
| BL-090 | 検証済みの範囲と制限の節、ポート転送の検証 | 文章 (検証は中) | agy (検証は kiro-cli auto) | 1 つ |
| BL-095 | 記述の正本の集約と、コードと文書の一致のテスト | 中 (文書は文章) | kiro-cli (auto)、文書は agy | 1 つ |
| BL-093 | 改名をまたぐ更新の手順、環境変数の略称、`hs_status` | 中 (文書は文章) | kiro-cli (auto)、文書は agy | 1 つ |
| BL-072 | 重複した説明の段落の整理 | 文章 | agy | 1 つ |
| BL-094 | `SECURITY.md`、README のライセンスと変更履歴 | 文章 | agy | 1 つ |

すべての文書の変更は、日本語版 (`docs/ja/`) を先に編集し、英語版 (`docs/en/`) へ同じ PR で反映します。

### 5.2. BL-091 リファレンスの分割

`docs/ja/reference.md` を次のように分け、英語版も同じ構成にします。

| ファイル | 内容 |
| --- | --- |
| `docs/ja/reference.md` | 先頭にほかの分冊への案内。起動 (書式、ヘルプと終了コード、オプション、入出力と終了)、制限 (方針)、MCP サーバーとしての振る舞い、操作ログ、制限事項 |
| `docs/ja/tools.md` | 全ツール共通の仕様、文字コードと改行、ツール一覧、各ツール |
| `docs/ja/client.md` | 手元との転送 (bridge)、SSH 経路プロキシ (connect)、シェルからの利用 (session、call、tools) |
| `docs/ja/development.md` | プロセスの起動と終了 (既存の開発ガイドの節として移す) |

- 分割と同時に、構造の誤りを直します: `exec_run` の出力の表、注記、例を `exec_run` の節へ戻す。同じ注釈の見出しを持つ行の重複を直す。擬似的な見出し (太字だけの行など) を通常の見出しか本文に直す。`session-env.md` に NOTE と `Table:` のキャプションを加える。
- 正本の文書、README、`docs/README.md`、スキルの `SKILL.md`、ツールのヘルプ (`internal/tools/help/`) からのリンクとアンカーを、すべて新しい場所へ書き換えます。

**受入条件**: `go test ./internal/doclinks` が成功します。分割の前後で、本文の段落が失われていないこと (移動と見出しの変更を除いて同じ文であること) を、claude code が差分で確かめます。

### 5.3. BL-089 文書規約に合わない記述

- 検証の状態の語を「検証済」「未検証」の 2 値にし、条件 (環境、制限) は内容の列か本文に書きます (`vscode-remote-ssh.md` の「一部検証済」「検証済 (制限)」「検証済 (WSL)」、`operations.md` の「検証していません」、`coding-agents.md` の「確認していません」など)。
- 旧既定に関わる測定値と文 (`code-server.md` の「82 秒 (旧既定の拡張機能 20 件を含む測定)」と、旧既定の 20 件の転送時間の文) を削除します。
- 経緯の記述 (いつ、誰が確かめたか、以前の動作) を、検証の方法と環境の記述に書き換えます。

**受入条件**: `docs/ja/` と `docs/en/` に、状態の語として「一部検証済」「検証済 (」「Partly verified」「Verified (」が残らないことを grep で確かめます。`go test ./internal/doclinks` が成功します。

### 5.4. BL-090 検証済みの範囲と制限の節

- 機能ごとの文書に、「検証済みの範囲」と「制限」の節を設けます。検証済みの範囲は、対象、状態 (検証済・未検証)、方法と環境の 3 列の表にします。全体の一覧表は作りません。
- 本文に散らばった検証の記述 (`user-guide.md`、`client-proxy.md`、`code-server.md` など) を、その文書の節へ集めます。
- `port-forward.md` の検証済みの範囲には、自動テストの範囲と、次の実際の検証の結果を記載します。
    - podman のコンテナーを接続先にした `session start` と、`forward_open` のローカルの転送とリモートの転送 (WSL)
    - Windows の接続先での同じ転送 (back-win)
- 節の書き方を、`AGENTS.md` の「Documentation policy」と開発ガイドに、ひな形として記載します。

**受入条件**: 対象の各文書に 2 つの節があり、`port-forward.md` に検証の方法と環境が記載されていることを、claude code が確かめます。ポート転送の検証の結果を全体管理文書に記録します。`go test ./internal/doclinks` が成功します。

### 5.5. BL-095 記述の正本の集約と一致のテスト

- ツールの一覧とオプションの一覧の正本を、分割後のリファレンス (`tools.md` のツール一覧、`reference.md` と `client.md` のオプションの表) にします。ほかの文書 (`port-forward.md`、`session-env.md`、`operations.md`、`client-proxy.md`、connect の `SKILL.md` など) は、必要な行だけを残してリファレンスへリンクします。
- 次のテストを追加します。
    - コードで登録されたツールの名前の集合と、`tools.md` のツール一覧の名前の集合が一致すること (日本語版と英語版)
    - 接続先 (`--mcp`) と bridge のフラグの名前の集合と、リファレンスのオプションの表の名前の集合が一致すること (日本語版と英語版)
    - ほかの文書のツールとオプションの名前が、リファレンスにあること
- 開発ガイドの「ツールの追加」の確認の一覧に、README、`internal/tools/help/overview.md`、`operations.md`、`user-guide.md` を加えます。

**受入条件**: ツールの名前を 1 つ文書から消すと、テストが失敗し、戻すと成功します。オプションでも同じです。`go test ./...` が成功します。

### 5.6. BL-093 改名をまたぐ更新

- 運用ガイド (`operations.md`) の「更新」に、改名をまたぐ更新の手順を記載します。対象は 2 回の改名 (`host-shell` → `remote-hands` → `backscratcher`) で、旧名ごとの対応表 (実行ファイル、環境変数の接頭辞、操作ログ・セッション・SSH パスワードの保存先、スキルの配置先、MCP の登録名、チャネルのメソッドの接頭辞、スキルの環境変数の略称) と、手順 (両端の同時の更新、MCP の再登録、環境変数の読み替え、保存先の移動または再登録、古い配置物の削除) を書きます。
- スキルの環境変数の略称を、`HSCS_*` から `BSCS_*`、`HSVR_*` から `BSVR_*` に変えます (スクリプト、テスト、`SKILL.md`、開発ガイド、`options-doc.test.mjs`)。旧名の変数は読みません (後方互換なし)。上の対応表に記載します。
- `internal/proc/capture.go` の `hs_status` を `__backscratcher_status` に変えます。
- CI の sudo のテストの利用者名 (`hstest`) など、利用者に見えない旧名の略称は、この課題の範囲で `bstest` などに変えます。

**受入条件**: `git grep -n -E '\b(HSCS|HSVR)_|hs_status'` が、対応表の旧名の記載を除いて 0 件です。スキルのテスト (node、sh、コンテナー)、`go test ./internal/proc` が成功します。

> [!IMPORTANT]
> スキルの環境変数の略称の変更は、利用者が上書きしている場合に影響する互換性のない変更です。次のリリースのノートの先頭に記載します (リリースの作成は、この案件の範囲外です。記載すべき内容を、この案件の完了報告に含めます)。

### 5.7. BL-072 重複した説明の段落

- 「MCP なしでの実行」の段落の正本を `backscratcher-cli` の `SKILL.md`、プロキシの区別の段落の正本を `backscratcher-connect` の `SKILL.md` にします。
- ほかのスキルの `SKILL.md` では、段落を、参照先がなくても読める要点 1〜2 文と、正本のスキルの名前に置き換えます。

**受入条件**: 対象の段落が正本以外の `SKILL.md` に残っていないことを、claude code が確かめます。スキルの node のテスト (`options-doc.test.mjs` など) が成功します。

### 5.8. BL-094 リポジトリ単位の文書

- `SECURITY.md` を追加します。報告の手段は GitHub の非公開の脆弱性報告 (リポジトリの Security タブの「Report a vulnerability」)、修正の対象は最新のリリースだけです。
- README に、ライセンス (MIT、`LICENSE`) の節と、変更履歴は GitHub の Release のノートにあることを記載します。
- 開発ガイドのリリースの節に、互換性のない変更を Release のノートの先頭に明記する規則を加えます。
- claude code が、`SECURITY.md` の PR をマージする直前に、`gh api -X PUT repos/hondarer/backscratcher-mcp/private-vulnerability-reporting` で非公開の脆弱性報告を有効にし、有効になったことを確かめます。

**受入条件**: `gh api repos/hondarer/backscratcher-mcp/private-vulnerability-reporting` が `{"enabled":true}` を返します。`go test ./internal/doclinks` が成功します。

## 6. 知見の反映計画

この案件で得た知見のうち、将来も必要なものを次の正本へ反映します。各課題の PR に含めます。

| 知見 | 反映先 |
| --- | --- |
| スキルの共通の補助処理は、スキルの外の正本から複製し、一致をテストで確かめる | 開発ガイドの「スキルの保守」(BL-071) |
| `make check` が CI の ubuntu のジョブと同じ検査で、Windows では `sh` が必要 | 開発ガイドの開発環境とテスト (BL-080) |
| Go の版は `go.mod` の `toolchain` の行で決まり、dependabot が更新する。govulncheck が CI で失敗する場合の対応 | 開発ガイドの依存 (BL-078) |
| リリースのアーカイブの検証の方法 | README と開発ガイドのリリース (BL-079) |
| 検証済みの範囲と制限の節のひな形 | `AGENTS.md` の Documentation policy と開発ガイド (BL-090) |
| ツールとオプションの一覧の正本はリファレンスで、一致をテストで確かめる | 開発ガイドの「ツールの追加」(BL-095) |
| 改名をまたぐ更新の手順 | 運用ガイドの「更新」(BL-093) |
| 時間に依存するテストは、条件の成立を待つ形で書く | 開発ガイドのテスト (BL-106) |

## 7. 範囲外

- 対策元の残課題一覧の群 A (BL-039、BL-045〜BL-053、BL-113、BL-114)、群 F (BL-096〜BL-099、BL-101、BL-111、BL-124、BL-125、BL-127)、群 G (BL-119、BL-123)。この案件の残課題一覧へ転記します。
- リリースの作成と、リリースのワークフローの実際の実行。
- dependabot が作る PR のマージ。
