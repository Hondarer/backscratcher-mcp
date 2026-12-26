<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-25 15:21:19 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53RvKPTnm897B22P7KU
稼働 OS: Windows
上流文書: `261224-comment-inventory-overview.md`、`261224-comment-inventory-discussion.md`、`261224-comment-inventory-lightadr.md` (削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261224 文書とコメントの棚卸 最終仕様

## 目的

文書とコメントを、いまのコードの動作と一致させます。文書が約束する動作をコードが満たしていない箇所と、結果を誤解させる動作は、コードを直します。

基準とする版は `main` の `23ec44d` です。行番号と指摘 ID は、[調査の記録](261224-comment-inventory-validation.md) のものを使います。

## 対象

調査の指摘 330 件 (日英の重複を除く) のうち、照合で妥当または一部妥当とした 309 件をすべて直します。採用しないとした 21 件は直しません。

Table: 指摘があるファイル

| 区分 | ファイル数 | 指摘の件数 |
| --- | --- | --- |
| `docs/ja/` | 15 | 105 |
| `docs/en/` | 15 | 99 |
| そのほかの Markdown (`SKILL.md`、`README.md`、ヘルプなど) | 9 | 21 |
| Go (テスト以外) | 77 | 117 |
| Go のテスト | 24 | 33 |
| スクリプト、ワークフローなど | 24 | 33 |

件数は日英を別に数えています。このほか、「指摘の外で直す箇所」のファイルも変更します。

## 文章の直し方

- **根拠**: 各指摘の「照合」に従います。`agy` の「提案」と違う場合は「照合」を優先します。直す直前に、もう一度コードと照らします。
- **一部妥当の指摘**: 「照合」で事実とした部分だけを直します。
- **日英**: `docs/ja/` を先に直し、同じ変更を `docs/en/` に入れます。片方の言語だけへの指摘でも、もう一方に同じ問題があれば直します。
- **書き方**: 直す範囲は、指摘された記述とその前後に限ります。コメントは英語で、いまの動作だけを書きます。過去の設計書の項目番号や、変更の経緯は残しません。
- **ツールの説明文**: スキーマの説明とヘルプはエージェントが読むため、文書と同じ内容にそろえます。

## 製品の動作の変更

### ファイルの操作

- **`fs_copy` の権限** (`internal/tools/fsops.go`): Unix では、コピーするファイルと新しく作るディレクトリに、コピー元の権限 (`rwx` の 9 ビット) を `umask` によらず設定します。ディレクトリには、コピーに必要な所有者の権限 (`0700`) を加えます。すでにあるディレクトリと、`make_dirs` で作る親ディレクトリの権限は変えません。権限を設定できないファイル システムでは、更新日時と同じく、コピーを失敗にしません。同じ処理を使う、ファイル システムをまたぐ `fs_move` にも適用します。
- **`archive_read` の続きの位置** (`internal/tools/archive.go`): 展開の上限が行の途中に来た場合は、途中までの行を返し、`next_line_start` をその行の番号にします。`grep` でその行が選ばれなかった場合も同じです。上限が行の終わりの改行の直後に来た場合は、いまと同じく次の行の番号にします。
- **`fs_diff` の `hunks`** (`internal/tools/diff.go`): 差分の行を 1 行も返せなかったハンクは数えず、見出しの行 (`@@`) も返しません。ファイル名の 2 行は `max_bytes` を超えても返し、そのことを文書に書きます。

> [!IMPORTANT]
> `fs_copy` では、利用者が厳しい `umask` を設定していても、コピー元で許可していれば、ほかのユーザーが読めるファイルとディレクトリができます。このことを文書に書きます。

### サービスとコンテナー

- **Windows の `svc_control` の `restart`** (`internal/tools/admin_windows.go`): 停止が `wait_sec` までに終わらず、開始を指示しなかった場合は、エラーを返します。エラーの文で、開始を指示していないことと、`svc_status` で停止を確かめてから `start` を実行することを伝えます。停止と開始の待ち時間は、合計で `wait_sec` までにします。開始を指示した後に時間切れになった場合は、いまと同じく `in_progress: true` を返します。
- **`svc_list` の `state`** (`internal/tools/admin.go`): `running`、`stopped`、`failed`、`starting`、`stopping`、`paused`、`all` だけを受け付けます。省略時は `all` です。それ以外はエラーにし、使える値を示します。受け付ける値は OS によらず同じです。
- **`container_logs`** (`internal/tools/container.go`): エンジンの応答が 64 MiB を超えた場合は、エラーを返し、`tail_lines` を減らすか `since` で範囲を絞るよう案内します。

### ネットワークの情報

- **Windows の `net_get_config`** (`internal/tools/net_config_windows.go`): DNS サーバーと検索ドメインを、`ipconfig` ではなく Windows の API (`GetAdaptersAddresses`) から取得します。
    - 動作中のアダプターだけを対象にし、API が返す順に並べ、重複を除きます。
    - 検索ドメインは、アダプターの検索リストと接続ごとの DNS サフィックスから作ります。
    - Windows が DNS サーバーの設定のないアダプターに付ける仮のアドレス (`fec0:0:0:ffff::1`〜`::3`) は除きます。
    - API が失敗した場合は、`note` に理由を入れます。
- **Windows の `net_list_listeners` と `net_list_connections`** (`internal/tools/listen_windows.go`): プロセス名を、`proc_list` と同じ Windows の API (Toolhelp) で取得し、`tasklist` を起動しません。取得に失敗した場合は、`note` に理由を入れます。
- **Linux の `net_get_config`** (`internal/tools/net_config_linux.go`): IPv4 の拒否経路にも `!` を付けます。判定の値を、カーネルの定義と同じ `0x200` にします。
- **宛先の規則** (`internal/policy/hosts.go`): `unix:` の規則を含めて、制御文字をすべて拒否します。
- **`Policy.DialContext`** (`internal/policy/policy.go`): 宛先が `ホスト:数値のポート` の形でなければ、接続せずにエラーを返します。

### remote-dns

- **アダプターを使えないときの通知** (`internal/bridge/`): エージェントが通知の水準をはじめて設定した時点で、`bridge` が、接続ごとに 1 回、`warning` の通知を送ります。内容は `dns_status` の `notice` と同じです。アダプターを使える場合は送りません。
- **アダプターの記録** (`internal/remotedns/assets/preload.c`): `BACKSCRATCHER_DNS_TRACE` が空文字列なら記録しません。`0` は、いまと同じく記録します。問い合わせの前に記録するようにし、時間切れや中継の失敗で終わった問い合わせも残します。
- **アダプターの版**: 動作が変わるため、印を `backscratcher_dns_adapter_v3` に上げ、Go 側の検査、エラーの文、テスト、文書を合わせます。

> [!IMPORTANT]
> 新しい `backscratcher` は、以前の版のアダプター (`v2`) を読み込みません。以前のアダプターを `--remote-dns-library` で指定したまま本体だけを更新すると、アダプターなしで続行します (`--remote-dns-require` を指定した場合は起動時にエラー)。本体とアダプターは、同じリリースのものを使います。これは、いまの文書の説明と同じです。

### コマンドと内部の処理

- **`backscratcher call --json`** (`internal/cli/args.go`): 内容が JSON の `null` のときも「JSON オブジェクトではない」というエラーにします。引数なしは `{}` で表します。
- **行ごとの文字コード** (`internal/textenc/decode.go`): 既定の文字コードが UTF-8 の場合は、壊れた UTF-8 を含む行に `charset` を付けません。壊れた部分は、いまと同じく置換文字で表示します。
- **`bridge` のツールの一覧** (`internal/bridge/bridge.go`): 最初の一覧を取得してから記録するまで、更新の通知の処理を待たせます。古い一覧を最新として扱う可能性をなくす予防の変更です。
- **`abortive`** (`internal/channel/relay.go`): `context.Canceled` を、`EndReason` と同じく、この側での終了として扱います。実際の動作が変わる経路は見つかっていません。
- **`deploy.sh` の表示**: glibc がない接続先では、アダプターは使えないが `--remote-dns-listen` を使えば中継できる、と表示します。
- **ツールのグループの説明** (`src08-10`、`src08-11`): どこにも表示しない説明の文字列を削り、名前だけの一覧にします。

## テストの変更

「製品の動作の変更」の各項目に、変更前のコードでは失敗するテストを加えます。例外は、予防の変更である `bridge` のツールの一覧、表示だけの変更、文字列の削除です。Windows のサービスの再起動は、停止と開始を差し替えられる関数に分け、実際のサービスを使わずに確かめます。

既存のテストは、次のように直します。

- `TestAllowedProgramThroughLink`: テストの中でリンクを作り、必ずリンクを経由させます。
- `docsync_test.go`: ツール名の接頭辞に `data`、`sqlite`、`container`、`sched`、`batch`、`dns` を加えます。新しく見つかる文書の誤りも直します。
- `TestBridgeProfileStartsTargetWithOptions`: 接続先のオプションの `--allow-path` が反映されたことを確かめます。
- 末尾の読み取り (`tst02-10`): 複数の読み取り単位にまたがる末尾の開始位置を、直接確かめるテストを加えます。
- `tst03-05`、`tst03-08`、`scr01-12`: コメントが述べる条件を実際に確かめるようにします。

## 説明だけを直す動作

次の動作は変えず、文書、ツールの説明、コメントを実際の動作に合わせます。

- `search_grep` の続きの読み取りでは、`group_by_file` を変えてもエラーになりません。
- `fs_copy` は、ディレクトリの更新日時を保持しません。
- Linux の `net_list_connections` は、複数のプロセスが共有するソケットで、そのうちの 1 つを返します。PID が最小とは限りません。
- `cgroup_memory_limit_bytes` は、`/sys/fs/cgroup` の最上位の上限です。プロセスの cgroup の上限は `cgroup.memory_max_bytes` で確認します。
- VS Code のスキルの `cleanup.sh` が停止の対象とするターミナルのシェルは、`bash --init-file` の形で起動したものだけです。
- code-server のスキルの `start.sh` は、グループが書き込めるディレクトリをすべて拒否します。

## 検証の記載の直し方

- **Grok の照合欄** (`doc08-11`): SHA-256 を記録したという記述を削り、公式のハッシュが公開されていないため配布元との照合はしていない、と書きます。
- **code-server の arm64 の配布物** (`doc08-20`): この PC で、スキルのスクリプトによる arm64 の配布物の取得、照合、選択をやり直し、方法と環境を書きます。取得先は一時ディレクトリです。確かめられなければ `未検証` に改めます。

## 指摘の外で直す箇所

照合で見つかった、同じ誤りのある箇所です。このほか、各指摘の「照合」に挙げた関連の箇所も直します。

- `internal/ownerdir/ownerdir.go` の `OpenTrusted` と `OpenPrivate` の用途の説明
- `internal/forward/deny_test.go` の、CIDR の拒否規則を検査する側の説明
- `internal/server/prompts_test.go` の、削除済みの `--read-only` を使う失敗時の文
- `docs/ja/tools.md` の `skipped` の理由、`cursor` の位置、上限を超える最初の文字列の説明 (英語版も同じ)
- `backscratcher-code-server` の `SKILL.md` の、既定の設定と拡張機能を入れる時期の説明
- `docs/ja/development.md` (英語版も同じ) と `.github/workflows/ci.yml` の、`make check` の範囲の説明

## 残課題の対策

[残課題一覧](261224-comment-inventory-backlog.md) の 6 件のうち、この環境で進められるものを対策します ([LADR-018](261224-comment-inventory-lightadr.md#ladr-018-残課題の対策))。文書は、日本語版と英語版の両方を直します。

### BL-001 Windows の log_query の検査

Windows の `log_query` が起動する `wevtutil` を、`--allow-command` と `--deny-command` の検査の対象にします。Linux の `log_query` (`journalctl`) と同じ扱いです。`docs/ja/reference.md` の「検査の対象外です」という説明を改めます。

> [!IMPORTANT]
> Windows の接続先で `--allow-command` を使っている場合、更新後は `wevtutil` を許可しないと `log_query` がエラーになります。

### BL-002 bash 以外のターミナルのシェル

`backscratcher-vscode-remote-ssh` の `cleanup.sh`、`start.sh`、`status.sh` は、スキルの VS Code Server が開いたターミナルのシェルを、シェルの種類によらず検出します。次のすべてに当てはまるプロセスを、ターミナルのシェルとみなします。

- スキルの印 `BACKSCRATCHER_VSCODE_SKILL=1` と、VS Code がターミナルに設定する `TERM_PROGRAM=vscode` が環境変数にある
- 制御端末を持つセッションの先頭のプロセスである
- `tmux` と `screen` の中のシェルではない (`TMUX` と `STY` が環境変数にない)

スキルの sshd にログインしただけのシェル、`tmux` と `screen` の中のシェル、普段の接続のターミナルは止めません。`docs/ja/vscode-remote-ssh.md`、`docs/ja/development.md`、`common.sh` のコメントの説明を合わせます。

### BL-003 make check の検査の追加

`Makefile` に、`check-engine-range` (`engine-range.test.py`) と `check-completion` (`scripts/check-completion.sh`) を加え、`make check` に含めます。python3 または bash がない環境では、ほかの検査と同じく、省いた旨を出力して続けます (CI では失敗)。zsh と fish は、入っている場合だけ確かめます。CI の Linux と macOS のジョブは、このターゲットを呼び出します。`docs/ja/development.md` の説明を合わせます。

### BL-004 転送の割合の計測

`scripts/measure-forward-share.sh` は、転送が終わった直後にカウンターを読み、転送の後の 1 秒を数えません。カウンターの更新は、0.5 秒と 0.2 秒ごとから、どちらも 0.05 秒ごとに変えます。

計測の方法が変わるため、`docs/ja/client.md` の「計測の結果」と `docs/ja/port-forward.md` の「検証済みの範囲」の値を、新しい方法で測った値に直します。

### BL-005 実機での確認

- **64 MiB を超える実際のコンテナーのログ**: WSL の Podman で確かめた結果を、`docs/ja/tools.md` に `検証済` と書きます。
- **`tasklist` が拒否される接続でのプロセス名**: CI の `ssh-windows-space.test.sh` に、管理者でないユーザーの SSH 接続で `net_list_listeners` がプロセス名を返すことの確認を加えます。CI の環境で `tasklist` が拒否されたときだけ `検証済` とし、そうでなければ `未検証` のまま残課題に残します。
- **停止に時間のかかる既存の Windows のサービスの再起動**: 対象にできるサービスがないため確かめず、残課題に残します。

### BL-006 環境に左右されるテスト

- **プロファイルのテスト** (`cmd/backscratcher`、`internal/profile`): 本人だけが使えるディレクトリを `ownerdir.Ensure` で作って使います。
- **`TestNetAndJobListsFitOutputLimit`**: 同時に実行できるジョブの数を、テストの中では無制限にします。確かめるのは出力の上限で、ジョブの数の上限ではないためです。

## 知見の反映先

残す知見は、すべて正本の文書とコードのコメントに書きます。動作の変更は `docs/ja/tools.md`、`docs/ja/reference.md`、`docs/ja/remote-dns.md`、`docs/ja/cli-without-mcp.md` のうち該当する箇所と英語版に、内部の設計は `docs/ja/development.md` と該当するコードのコメントに反映します。「検証済みの範囲」は、実際に確かめた結果に合わせて更新します。

## 進め方

1. 製品の動作の変更とテストを、claude code が直します。
2. 文章だけの修正は、同じファイルを同時に触らないようにファイルの組に分け、effort を low にした Claude Opus 5.6 のエージェントが直します。claude code が差分をすべて確かめます。
3. 作業ブランチ `docs/comment-inventory` に、内容ごとに分けてコミットします。
4. ブランチを GitHub に push し、`main` への PR を作って CI を実行します。
5. 残課題の対策を、同じブランチに残課題ごとのコミットとして加え、push して CI をもう一度実行します。
6. 成果物の承認を求めます。`main` へのマージは、承認の後に行います。

## 受入条件

- 309 件のそれぞれについて、直したことを、調査の記録に指摘 ID ごとに記録している。直す必要がないと分かった指摘は、その理由を記録している。
- 「製品の動作の変更」のすべての項目が、この仕様のとおりに動く。
- `go vet ./...` と `go test ./...` が、Windows と Linux で成功する。`make check` に含まれるそのほかの検査も成功する。
- 日本語の Windows 11 の実機で、`net_get_config` が DNS サーバーを返し、`net_list_listeners` がプロセス名を返す。
- 変更した日本語文書を `text_style_jp.py --dry-run` で検査し、指摘を確認している。
- 日英の文書の内容が一致している。
- 「残課題の対策」のとおりに動く。BL-001 と BL-002 に加えたテストは、変更前のコードで失敗する。BL-006 のプロファイルのテストは、ほかの SID の書き込み権限がある一時ディレクトリでも成功する。
- PR の CI が、残課題の対策を加えた後もすべて成功する。

停止に時間のかかる既存の Windows のサービスの再起動は、この案件では実機で確かめません。該当する文書では `未検証` とします。

## 範囲外

- `docs/prompts/past/` の記録
- `make check` に、カバレッジの計測と、コンテナーや `sudo` を使うテストを加えること
