<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-16 12:20:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261216-backlog-iteration23-overview.md`、`261216-backlog-iteration23-discussion.md`、`261216-backlog-iteration23-lightadr.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261216 残課題対策 23 最終仕様

ファイル名: `261216-backlog-iteration23-design.md`

## 概要

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の remote-dns の適用外の環境と CI の改善の課題を、2 つのフェーズで対処します ([LADR-002](261216-backlog-iteration23-lightadr.md#ladr-002-本案件の対象範囲とフェーズ))。

| フェーズ | 課題 | 内容 | 主な変更対象 |
| --- | --- | --- | --- |
| 1 | `BL-016` | remote-dns が効かない Linux の環境への対策 | `internal/remotedns/`、`internal/server/` (オプション)、`internal/tools/` (`sys_get_info`) |
| 2 | `BL-058` | `internal/term` の Windows の単体テスト | `internal/term/` |
| 2 | `BL-059` | テストのカバレッジの計測 | `Makefile`、`.github/workflows/ci.yml` |
| 2 | `BL-060` | Python のスクリプトの静的検査 | `Makefile`、`.github/workflows/ci.yml` |
| 2 | `BL-061` | 上流のツールの版の固定 | `go.mod`、`Makefile`、`.github/workflows/ci.yml`、`docs/ja/development.md`・`docs/en/` |

Table: 対象課題

決定の根拠は [LADR-005](261216-backlog-iteration23-lightadr.md#ladr-005-bl-016-remote-dns-が効かない-linux-の環境への対策)〜[LADR-008](261216-backlog-iteration23-lightadr.md#ladr-008-bl-061-上流のツールの版の固定と更新の方法) です。`BL-058` は確認項目を作らず、この仕様で定めます。

アダプターを用意できない Linux の接続先で `--remote-dns` を指定した場合に起動を続けることを除き、既定の動作は変えません。CI のジョブの数 (14) は変えず、既存のジョブにステップを加えます。

## フェーズ 1: remote-dns が効かない Linux の環境への対策 (BL-016)

### アダプターを用意できない場合

- Linux の接続先で、アダプターを作れない (`cc` や glibc のヘッダーがない、musl の環境など) か、`--remote-dns-library` の検査に通らない場合、起動を止めずにアダプターなしで続けます。理由を標準エラーと接続先の操作ログに 1 回記録し、`sys_get_info` (`remote_dns_adapter_error`) と bridge の `dns_status` に出します。
- `--remote-dns-listen` も指定していない場合は、remote-dns が働かないことを同じ場所に示します (`exec_run`・`job_start` に remote-dns の環境変数を設定しません)。
- 新しいオプション `--remote-dns-require` を指定すると、今と同じくアダプターを用意できない場合に起動時にエラーで止まります。
- bridge 側の `--remote-dns` の検査 (`bridge must enable --remote-dns`) は変えません。

### Go のプログラムの補助

- アダプターが働く場合、`exec_run`・`job_start` の環境に `GODEBUG=netdns=cgo` を加えます。既存の `GODEBUG` があれば `,netdns=cgo` を末尾に加えます。利用者の `GODEBUG` (セッション環境、呼び出しの `env`) にすでに `netdns` がある場合は加えません。
- これで、cgo を使って作った Go のプログラムは `getaddrinfo` を通り、アダプターが中継します。`CGO_ENABLED=0` で作ったプログラムには効かないため、DNS サーバー (下記) で対処します。

### Linux での DNS サーバーの単独の利用

- `--remote-dns-listen` は、Linux の接続先でもアダプターの有無によらず使えます (ループバックだけで待ち受け、A と AAAA を手元へ中継。Windows と同じ実装)。
- `--remote-dns-configure` を Linux の接続先でも使えるようにします。条件は、実効ユーザーが root で、`--remote-dns-listen` の待ち受けがポート 53 であることです。満たさない場合は起動時にエラーで止まります。
- 設定の内容: `/etc/resolv.conf` の中身を、`nameserver <待ち受けのアドレス>` と、元のファイルの `search`・`options` の行で書き換えます。ファイルは置き換えずに中身を書き換えます (コンテナーでバインド マウントされたファイルでも動くため)。シンボリック リンクの場合はリンク先を書き換えます。元の中身は、`/run/backscratcher/` (なければ一時ディレクトリ) に、プロセス ID と書き換えた後の中身の要約を添えて保存します。
- 元へ戻す処理: 切断時に元の中身へ戻します。戻す前に、ファイルが自分の書いた中身のままかを確かめ、ほかから変えられていれば戻さずに標準エラーと操作ログに記録します。
- 強制終了で残った変更: Windows と同じく、次に `--remote-dns-configure` で起動したときと、`backscratcher remote-dns cleanup` で、保存したプロセスが動いていない変更を戻します。Linux では見張りのプロセスは置きません。
- `sys_get_info` の `remote_dns_configured` に変更の内容を出します (Windows と同じ項目)。
- 文書には、Windows と同じく、接続先全体の名前解決が手元を通ることと、利用者の承諾を得てから指定することを書きます。

### 対象外のプログラムの案内

- 文書に、remote-dns の経路ごとの結果の表 (glibc の動的リンク、cgo を使う Go、`CGO_ENABLED=0` の Go、musl、静的リンク、Node.js の `dns.lookup` と `dns.resolve*`、setuid) を設け、アダプター、`GODEBUG`、DNS サーバーと `/etc/resolv.conf` のどれで中継できるかを示します。root でない場合の回避 (プログラムごとに DNS サーバーを指定する方法、例えば Node.js の `dns.setServers`) も書きます。
- musl 向けのアダプターは作りません。

## フェーズ 2: CI の改善

### internal/term の Windows の単体テスト (BL-058)

- `internal/term/term_windows_test.go` を加えます。CI の `test (windows-latest)` で動きます。
- 確かめること: コンソールでないハンドル (パイプ、ファイル) で `IsTerminalHandle` が偽を返すこと、`FlushInput` が失敗しないこと、標準エラーがコンソールでない場合に `PromptLine` が問い合わせずに `("", false, nil)` を返すこと。
- ConPTY (`CreatePseudoConsole`) でテストのバイナリ自身を子プロセスとして起動し、`PromptPassword` が入力を読み、エコーを切ってコンソールのモードを元へ戻すことと、Ctrl+C で `ErrInterrupted` を返すことを確かめます。CI のランナーで ConPTY を作れない場合は、理由を出してそのテストを飛ばします (CI のログで飛ばされていないことを確かめます)。

### テストのカバレッジの計測 (BL-059)

- `make cover` を加えます。`go test -coverprofile` で計測し、`go tool cover -func` の結果からパッケージごとの率と全体の率を表にします。出力は `dist/` などリポジトリの外、または `.gitignore` 済みの場所に置きます。
- CI の `test (ubuntu-latest)` で `make cover` を実行し、表をジョブの要約 (`$GITHUB_STEP_SUMMARY`) に出します。率の下限は設けず、外部のサービスへは送りません。ほかの OS のジョブは変えません。

### Python のスクリプトの静的検査 (BL-060)

- `make check-python` を加え、`make check` に含めます。`git ls-files '*.py'` のファイルに `python3 -m py_compile` と `ruff check` (既定の規則) を実行します。手元に `ruff` (や `python3`) がなければ、ほかの検査と同じく理由を出して飛ばし、CI (`CI` が設定されている) では必須にします。
- CI の `skills` ジョブ (Linux) で、版を固定した `ruff` を入れて `make check-python` を実行します。
- 今のスクリプトが検査に通らない場合は、振る舞いを変えずに直します。

### 上流のツールの版の固定 (BL-061)

- `go.mod` に `tool golang.org/x/vuln/cmd/govulncheck` を加え、`make check-vulncheck` と CI は `go tool govulncheck ./...` を使います。Dependabot の `gomod` の更新に含まれます。配布するバイナリには含まれません。
- `PSScriptAnalyzer` は `Install-Module -RequiredVersion X.Y.Z`、`ruff` は `pip install ruff==X.Y.Z` で、ワークフローに版を書きます。版は実装の時点の最新の安定版にします。
- `docs/ja/development.md`・`docs/en/development.md` に、固定している版の場所と更新の手順 (`govulncheck` は Dependabot、`PSScriptAnalyzer` と `ruff` は手で版を上げて CI を通す) を書きます。

## ドキュメントの更新

日本語版 (`docs/ja/`) を先に更新し、同じコミットで英語版 (`docs/en/`) に反映します。

| 文書 | 内容 |
| --- | --- |
| `remote-dns.md` | アダプターを用意できない場合の動作、`--remote-dns-require`、`GODEBUG`、Linux での `--remote-dns-listen` と `--remote-dns-configure`、経路ごとの結果の表、検証済みの範囲と制限 |
| `reference.md`、`security.md` (該当する場合) | 新しいオプションと、`/etc/resolv.conf` の書き換えの影響 |
| `development.md` | `make cover`、`make check-python`、固定している版と更新の手順 |
| `internal/tools/help/`、使い方の表示、関係する `SKILL.md` | 該当する説明 |

Table: ドキュメントの更新

## テスト

| 対象 | テスト |
| --- | --- |
| `BL-016` | アダプターを用意できない場合の続行と `--remote-dns-require` での停止、`sys_get_info` と `dns_status` の表示、`GODEBUG` の追加と利用者の `netdns` の尊重、Linux での DNS サーバーの単独の利用、`/etc/resolv.conf` の書き換えと復元 (一時ファイルを対象にしたテスト)、ほかから変えられた場合に戻さないこと、残った変更の片付け、root でない場合のエラー。CI のコンテナー (Alpine の接続先、`CGO_ENABLED=0` の Go のプログラム、Node.js の `dns.resolve4`) で、root の `--remote-dns-configure` により名前が手元で解決されることを確かめる |
| `BL-058` | 上記の Windows のテスト (`test (windows-latest)`) |
| `BL-059` | `make cover` の実行と、CI のジョブの要約への出力 |
| `BL-060` | `make check-python` の通過と、ツールがない場合に飛ばすこと |
| `BL-061` | `go tool govulncheck` による `make check` の通過、CI での固定した版の導入 |

Table: テスト

## 受入条件

1. 追加・変更した仕様に対応する単体テストが追加され通過すること
2. ローカルの `make check` が通過すること
3. 各フェーズの PR 上の GitHub Actions CI 全 14 ジョブが通過すること。CI のログで、Alpine などのコンテナーでの remote-dns の確認、Windows の ConPTY のテスト、カバレッジの要約、Python の検査が飛ばされずに動いたことを確かめること
4. 日本語版 (`docs/ja/`)・英語版 (`docs/en/`)・埋め込みヘルプ・`SKILL.md` が最終仕様と一致し、`AGENTS.md` の文書規約に適合していること。CI で確認できない環境の項目 (setuid のプログラム、CI にない Linux の配布物、systemd-resolved が管理する `/etc/resolv.conf` など) は「未検証」と記載すること
5. 外部のモジュールを加える場合 (`golang.org/x/vuln` の `tool` の指定) は、`govulncheck` の通過とライセンスの確認を行うこと
6. 問題がなければ両フェーズの完了後に GitHub Release を発行する (最終実行は第 3 ゲートで判断)

## 作業の進め方

- 計画文書 (この最終仕様を含む) を PR で `main` へ反映します。
- フェーズ 1、フェーズ 2 は、それぞれ実装用のブランチ (別の worktree) で課題ごとにコミットし、別の PR にします。並行して実装し、先に CI を通ったものから順にマージし、後のものはマージの前に `main` へ取り込み直します。
- 作業は `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲し、推進役がレビュー、ローカル検証、git 操作を行います。
- 各 PR は CI 全 14 ジョブの通過を確認してから `main` へマージします。

## 永続的知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| remote-dns の経路ごとの中継の可否 (アダプター、`GODEBUG`、DNS サーバー) | `docs/ja/remote-dns.md` (英語版も) |
| `/etc/resolv.conf` を置き換えずに中身を書き換える理由 (バインド マウント) | コード コメント |
| 固定している上流のツールの版と更新の手順 | `docs/ja/development.md` (英語版も) |

Table: 永続的知見の反映計画
