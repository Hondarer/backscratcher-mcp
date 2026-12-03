<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-03 12:18:50 JST
最終更新エージェント: kiro cli / セッション ID: sess_cf01d6c2-9274-4444-bedf-2d91ca8b4a9f
稼働 OS: Windows
上流文書: なし。この残課題一覧は、製品群の包括レビューの結果を直接記録したもので、全体管理文書 (overview)、検討用 Markdown (discussion)、簡易 ADR (lightadr)、最終仕様 (design) は作成していません。
下流文書: ../current/261203-review-remediation-overview.md (全体管理文書)、../current/261203-review-remediation-discussion.md (検討用 Markdown)、../current/261203-review-remediation-lightadr.md (簡易 ADR)、../current/261203-review-remediation-design.md (最終仕様)、../current/261203-review-remediation-backlog.md (継続作業の残課題一覧。未対処の 77 件を転記)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書はないため、この文書を単体の残課題一覧として扱います。このファイルの残課題を参照して新たな成果物の作成または更新を始めるときは、新しい作業として扱います。その開始には agree-before-implement を原則として使い、新しい全体管理文書と検討用 Markdown から開始してください。継続作業によってこのファイルの残課題を対策する場合は、このファイルや各項目の記載を削除することなく、継続作業の開始時 (全体管理文書と検討用 Markdown の作成時) から検討・設計・実装・整理の各段階において、このファイルのメタ情報、各項目の状態、および経緯と対処を随時更新することを原則とします。また、フェーズ分けした対策で対処できていない項目がある場合は、当該継続作業の backlog にも必ず転記し、最新作業の backlog を見れば残件が把握できるようにしてください。各課題の「確認方法」が「推定」または「読解 (未実行)」の項目は、対策の前に再現を確かめてください。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261203 製品群の包括レビュー 残課題一覧

## 案件の識別

案件名: `261203-review`  
作成日: `2026-12-03`  
整理状態: 整理済み

この文書は、リポジトリの製品群 (Go の本体、クライアント側のサブコマンド、同梱スキル、ビルドと CI、文書) を対象に、追加すべき機能と整理すべき処理を包括的に調べた結果を記録したものです。レビューは読み取りだけで行い、リポジトリのファイルは変更していません。そのため、摘出した項目はすべて未対策の残課題です。後続の継続作業でこの文書の残課題を対策する場合は、このファイルや記載を削除せず、継続作業の開始時から進行に応じて各項目の状態および経緯と対処を随時更新します。

### レビューの対象と方法

レビューの基準は、`main` ブランチのコミット `ca98221` (作業ツリーに変更なし) です。対象を次の 6 領域に分け、領域ごとに調査担当のエージェントがコードと文書を読みました。主担当は、各領域の報告のうち重要な指摘について、該当行を読み直して照合しました。

| 領域 | 対象 | 課題 ID の主な範囲 |
| --- | --- | --- |
| ファイル・検索・実行ツール | `internal/tools` (ファイル、編集、検索、実行、ヘルプ)、`internal/policy`、`internal/limit`、`internal/textenc`、`internal/audit`、`internal/bytesize` | BL-002、BL-003、BL-010〜BL-014、BL-029〜BL-034、BL-042、BL-043、BL-046、BL-047、BL-060 |
| 管理・ネットワーク・プロセス | `internal/tools` (管理、ネットワーク、レジストリ)、`internal/proc`、`internal/pty`、`internal/jobs`、`internal/sessionenv`、`internal/askpass`、`internal/server`、`internal/config`、`cmd/remote-hands/main.go` | BL-005〜BL-007、BL-013、BL-020〜BL-022、BL-035〜BL-039、BL-044、BL-048、BL-061 |
| 多重化チャネルと bridge | `internal/channel`、`internal/bridge`、`internal/forward`、`internal/clientproxy`、`internal/remotedns`、`internal/wire` | BL-001、BL-006、BL-015、BL-023〜BL-026、BL-032、BL-045、BL-049〜BL-051、BL-054、BL-055、BL-058、BL-059 |
| クライアント側 CLI | `internal/session`、`internal/cli`、`internal/sshpass`、`internal/routeproxy`、`internal/ownerdir` | BL-004、BL-008、BL-009、BL-016〜BL-019、BL-027、BL-028、BL-040、BL-041、BL-052、BL-053、BL-056、BL-057 |
| スキル、ビルド、CI | `.agents/skills/`、`Makefile`、`.github/workflows/`、`.gitignore`、`go.mod` | BL-063〜BL-080 |
| 文書 | `README.md`、`docs/ja/`、`docs/en/`、`docs/README.md`、各 `SKILL.md`、`docs/prompts/past/` | BL-081〜BL-098 |

### 確認方法の区分

各課題の「摘出契機」に、次の区分で確認方法を記載しています。

| 区分 | 意味 |
| --- | --- |
| 実行 | リポジトリの外に置いた `cmd/`、`internal/`、`go.mod` の複製に検証用のテストを加えて実行し、事象を再現したもの (Windows 11、go1.27.4) |
| 読解 | コードまたは文書を読んで確認したもの。事象そのものは実行していない |
| 読解 (未実行) | 読解のうち、Linux 固有の動作など、この開発機 (Windows、WSL は起動不可) では実行できなかったもの |
| 推定 | 根拠となるコードは確認したが、事象が起きるかどうかを確かめていないもの |
| 再読済み | 主担当が該当行を読み直して、報告の記述と一致することを確かめたもの |

検証用のテストは、セッションの一時領域 (`C:\Users\tetsuo\AppData\Local\Temp\claude\34dd66a374a89815\5ed85630-6b9d-46a6-b8d9-9480eabba47a\scratchpad\chk` と同じ階層の `walk`) に置きました。この領域は再起動や掃除で消えます。リポジトリには取り込んでいません。対応する課題は BL-001、BL-015、BL-023〜BL-026、BL-032 です。

### 基準時点の状態

- `go vet ./...` は警告なしです (Windows 11、go1.27.4)。
- `gofmt -l cmd internal` は差分なしです。
- `go test ./...` は全パッケージ成功です (Windows 11、go1.27.4)。テストのないパッケージは `internal/askpass`、`internal/config`、`internal/testutil`、`internal/version`、`internal/wire` の 5 つです。
- 直接依存の 5 つに新しい版があります。`github.com/charmbracelet/x/vt` v0.1.0 → v0.1.1、`github.com/modelcontextprotocol/go-sdk` v1.8.0 → v1.9.0、`golang.org/x/net` v0.61.0 → v0.63.0、`golang.org/x/sys` v0.49.0 → v0.50.0、`golang.org/x/text` v0.43.0 → v0.44.0 です。
- この開発機には `staticcheck`、`govulncheck`、`golangci-lint`、`shellcheck` が入っていないため、これらの検査は実行していません。
- `node --test` によるスキルのテストは、`language-packs.test.mjs` が 8 件すべて成功、`remote-dns.test.mjs` が 7 件すべて失敗でした (BL-076)。
- スキルの `.sh` 21 個は `sh -n`・`bash -n` を通り、`.ps1` 7 個は Windows PowerShell 5.1 の構文解析でエラー 0 件でした。

### 推奨する着手の順序

1. 制限の抜けと安全性 (BL-001〜BL-019、BL-063、BL-065) を、回帰テスト付きで直します。権限の境界に関わり、多くは数行で直せます。
2. 切断後の残留とセッションの安定性 (BL-020〜BL-026) を直します。README の「接続中だけリソースを占有」に関わります。
3. 改行の保証と CI の検査 (BL-064、BL-077、BL-078) を足します。以降の修正の後戻りを防げます。
4. 文書の食い違い (BL-081〜BL-095) を直し、未検証の項目 (BL-096、BL-098) の扱いを決めます。
5. 機能追加 (BL-045〜BL-054) は、BL-031 と重なる継続読み取りと、転送の再開から始めます。

### 問題なしと確認した事項

再確認の手間を省くため、調べた結果、適切に処理されていた事項を領域ごとに記録します。

ファイル・検索・実行ツールの領域では、次の事項を確認しました。

- パスまたはコマンドを持つ入力型は、すべて `PathArgs` または `CommandArgs` を実装しています (`JobStartInput` は `CommandSpec` の埋め込みで継承)。`checkPolicy` は、確認とハンドラーより前に実行されます。
- `command` と `argv` の同時指定は `proc.Command` (`internal/proc/proc.go:71`) が拒否し、`shell` は固定の名前だけを受け付けるため、検査対象と実行対象は食い違いません。
- `search_grep`、`search_find`、`fs_manifest`、`fs_copy` のコピー元、`fs_remove` の再帰は、起点より下のシンボリック リンクをたどりません (読み取り側のリンク経由の逸脱はありません)。
- `..` と名前の前方一致による逸脱は、`filepath.Abs`、`EvalSymlinks`、`Rel` による判定で防がれています (Windows は大文字と小文字を区別しません)。
- マルチバイト境界は、`fs_read` のバイト モード、`limit.Buffer` の先頭と末尾、`Ring.Read`、`clipLine`、`textenc.Writer`、確認メッセージの切り詰めのいずれも、文字の途中で切りません。
- `fs_edit` は、複数置換の全件をメモリ上で検証してから書きます。CRLF の照合、UTF-8 以外の往復検証、BOM の維持、`dry_run`、32[MiB] の上限、操作ログの置換は実装済みです。
- 複数置換、行範囲の読み取り、バイト範囲の継続読み取り、grep のバイナリ判定・前後行・複数行・出力モード、更新時刻順の並べ替えは既にあり、不足ではありません。
- `redactOutput` は、構造化出力の入れ子 (構造体、スライス、マップ、インターフェース) とテキストの両方に適用されます。gitignore の否定、ディレクトリ限定、アンカー、`**`、`info/exclude` は実装とテストがあります。

管理・ネットワーク・プロセスの領域では、次の事項を確認しました。

- リダイレクト先は `checkURL` で再検査され (`internal/tools/net_http.go:122`)、10 回で打ち切られます。`unix_socket` は `CheckUnixSocket` を通り、プロキシを無効にします。URL のユーザー情報を使った偽装は、`u.Hostname()` で実際のホストに解決されます。
- `askpass` は、パスワードを 0700 の一時ディレクトリの中の 0600 の FIFO だけに置き、引数にも環境変数にも入れません。`AuditArgs` が伏せ、後始末は遅延実行されます。ヘルパーは、環境変数と、フラグでない引数がちょうど 1 つであることを要求します。
- `sessionenv` の取り込みは、`MkdirTemp` と `ownerdir.Restrict` を使い、ファイルを `O_EXCL` の 0600 で作ります。読み取りは 8[MiB] が上限で、起動時の初期化の停止を含むすべての経路で後始末されます。返すのも記録するのも名前だけで、値は含みません。
- 子プロセスは MCP の標準入出力を継承しません。接続先側の起動はすべて `proc.Command` または `proc.Run` を通ります (BL-061 の macOS の `ps` を除く)。ConPTY の経路は、`STARTF_USESTDHANDLES` に空のハンドルを指定し、ハンドルを継承しません。`pty.Start` は `cmd.Err` を尊重します。
- Windows では、`KILL_ON_JOB_CLOSE` の Job Object を最初の起動より前に設定しています (`cmd/remote-hands/main.go:229`)。`SignalGroup` は、PID の再利用を作成時刻で確かめながら子孫をたどります。
- Linux の `PDEATHSIG` のスレッドに関する注意点について、リポジトリに `runtime.LockOSThread` の呼び出しはありません。
- ジョブは、最初の標準入力の順序の保護、上限付きの読み切り (`WaitDelay` 2[s]、PTY 3[s])、終了済みジョブの 50 件での破棄、リングの位置と欠落の計算、ジョブ終了時の最後の一致確認を含む `until`・`idle_ms` の待機が正しく実装されています。
- `net_request_http` (GET・HEAD・OPTIONS だけ、`save_to` なし) と `net_exchange` (`send` なし) の読み取り専用時の制限、`proc_kill` の 0 以下の PID の拒否、`reg_delete` のルート キーの拒否とサブキーのあるキーの非再帰削除の拒否、`config.Validate` の初期化・タイムアウト・転送ポートの組み合わせの検査は実装済みです。

多重化チャネルと bridge の領域では、次の事項を確認しました。

- ネゴシエーションは、チャネルの版 (`version = 1`) を双方の `hello` で確認します。版の不一致、未知の機能、旧プレフィックス `remote-hands/proxy/`、片側だけのプロキシや名前解決は、原因を示して失敗します (`internal/channel/hello.go:15-62`、テストあり)。製品の版は比較しません (BL-054)。
- 接続先は、許可されていないストリームを開けません。`acceptable()` と `forwards` のマップが、種別、転送 ID、宛先を制限します (`internal/channel/channel.go:309-343`、テストあり)。
- フロー制御は、双方向でクレジットを強制します。超過送信と超過付与はプロトコル エラーです。バッファはストリームごとに 64[KiB]、フレームのパラメーターは 24[KiB] が上限です。ストリーム ID は単調増加の `uint64` で偶奇を分け、閉じた ID への遅れたフレームは無視します。
- 受信側は、ストリームの利用者を待ちません (リング バッファ)。止まったストリームの読み手が、受信方向の MCP を止めることはありません。
- HTTP プロキシでは、bridge が承認済みのストリームの宛先から URL と Host を書き換えるため、Host ヘッダーや後続の要求で宛先を変えられません。セッション トークンは接続先を出る前に取り除かれ、定数時間で比較されます。URL ファイルは、本人だけに絞ったディレクトリの中の 0600 です。
- SOCKS5 の解析は、上限付きの読み取り、ハンドシェイクの期限、方式・コマンド・アドレス種別の検証、使用前のホストの検証を行い、拒否の応答を `lingerClose` で届けます。
- `preload.c` のメモリ安全性は、`sun_path` の長さの確認、253 文字のノード名の上限に対する 280[B] の要求、応答の切り詰めを失敗として扱うこと、幅を限定した `sscanf`、glibc が受け付ける `addrinfo` の連結、`pthread_once` による初期化を確認し、欠陥は見つかりませんでした。
- DNS サーバーは、不正または過大な問い合わせを捨てるか FORMERR・REFUSED を返し、TC から TCP へのフォールバックが動作し、64 枠の上限があります。転送は、送信と受信の両方で改名の前に SHA-256 を照合し、失敗またはキャンセルで部分ファイルを削除します。送信は、ツリーの中のシンボリック リンクをたどりません。

クライアント側 CLI の領域では、次の事項を確認しました。

- `call` は `--confirm` の確認に答えられません。中継がクライアントの `InputResponses` と `RequestState` を捨て (`internal/bridge/bridge.go:463-465`)、CLI のクライアントは問い合わせ (elicitation) の対応を宣言せず、切り離したセッションと端末のないセッションは拒否します (`TestConfirmRefusedWithoutTerminal`)。
- `status` と `stop` はソケットの制御行を使い、PID では終了させないため、PID の再利用は無害です。`--detach` の準備完了の判定は、`st.PID` が子プロセスの PID であることを確かめます。
- Unix のセッション ディレクトリは、`Lstat` による検査でシンボリック リンク、他人の所有、グループとその他の権限ビットを、基底と `sessions` の両方の階層で拒否します。ソケットのパスの長さも検査します。
- 異常終了で残ったソケットは、次回の開始時に削除されます (`TestStaleSocket`)。停止の順序は意図されたものです。
- OpenSSH 8.5 以降のクライアントに対する問い合わせの照合は、先頭と末尾を固定した正規表現で行います。偽装した `(bob@evil) alice@hop1's password:` は拒否されます。ホスト鍵、パスフレーズ、ワンタイム パスワード、パスワード変更の問い合わせは、次のヘルパーか端末へ回るか、失敗します。ポートを区別しないキーと、問い合わせが 2 回届く場合は、文書化された制限です。
- `connect` は、パスワードを引数に載せません (`:` を含むユーザー名は拒否)。`-d`・`-dd` は認証情報を出力しません。ヘッダーは 64[KiB] が上限で、ヘッダーの後のバイトは中継され、407 は確定の失敗として扱われ、期限は `CONNECT` の後に解除されます。
- Windows のパスワードの保存は、エントロピー付きのユーザー範囲の DPAPI、ファイルへの本人だけの保護された DACL、一時ファイルと改名による置き換えを使います。
- `KEY=VALUE` の基本は、最初の `=` での分割、`@@` のエスケープ、空文字列、文字列配列のキーの繰り返し、スカラーのキーの重複の拒否、整数・数値・真偽値の型付けが実装されています (`TestBuildArgs`)。ラッパーは、リンク経由でも `os.SameFile` で自身を飛ばします。

スキル、ビルド、CI の領域では、次の事項を確認しました。

- `.agents/skills` の `.sh` 21 個は、すべてインデックス上でモード 100755 で、CI が強制しています。
- スキルのスクリプト、`.env`、`.json`、`.txt` は、この作業ツリーでは ASCII だけ、LF、BOM なしです。
- 取得物の完全性は、code-server のアーカイブを `version.env` の固定の SHA でクライアント (改名の前) と接続先の両方で照合します。VSIX は、Open VSX のハッシュでクライアントで照合し、接続先では `resolved-extensions.txt` で照合します。VS Code の CLI とサーバーは、更新サービスの `sha256hash` でクライアントで照合し、`place.sh` の `SHA256SUMS` で照合します。VSIX と VS Code のハッシュは取得時に得るもので、リポジトリには固定していません。
- 機密の扱いは、`install.sh` と `install.ps1` が code-server のパスワードを出力しません (設定は 0600 または ACL で制限)。VS Code の `start.sh` は、プロキシの URL を umask 077 で作った `sshd_config` だけに書き、「passed to SSH sessions」と出力します。
- 空き容量は、`deploy.sh` (`df` と `DriveInfo`)、`install.sh`、`install.ps1`、`place.sh`、`patch.mjs` が、大きな書き込みの前に確認します。
- code-server の削除と再導入は、動作中であれば終了させずに拒否します。VS Code の終了の対象は、`-u <uid>` と `^$HOME/.vscode-server/` で限定しています。
- `ci.yml` と `dns-lib.yml` は `permissions: contents: read` を設定しています。CI は Linux で `go test -race` を実行し、3 つの `GOOS` で `vet` を実行します。`Makefile` は `CGO_ENABLED=0 -trimpath -ldflags "-s -w -X ...Version"` でビルドします。
- `probe.test.sh` は手動専用ではなく、`sh` のある環境では `cmd/remote-hands/probe_test.go` から `go test` が実行します。code-server のポートの競合は、文書化された `EADDRINUSE` での再試行で処理されます (`SKILL.md:118`)。

文書の領域では、次の事項を確認しました。

- `parseFlags` の接続先のオプション 31 個は、すべて `docs/ja/reference.md:61-93` に既定値が一致して載っています (`max-output` 65536、`timeout` 1m、`max-timeout` 30m、`windows-shell` powershell、`tools` all)。
- bridge のオプション 13 個 (`internal/bridge/bridge.go:74-99`) は、すべて `reference.md:1578-1589` に載っています。`session`、`call`、`tools`、`connect` (`-H`、`-w`、`-d`、`-V`、`--password-file`)、`ssh-pass` (`set [--stdin]`、`delete`、`list`、`dir`) のオプションも、各文書と一致します。
- 接続先のツール 40 個と bridge のツール 7 個は、README の両言語とリファレンスのツール表に載っています。ツール グループ、注釈の表、ヘルプの 13 トピックもコードと一致します。
- `internal/*` の 26 パッケージは、すべて `development.md` のソース構成に載っています。依存の表は `go.mod` の直接の `require` 6 個と一致し、Go 1.26 と go-sdk v1.8.0 の記述も一致します。
- 日本語版と英語版の 14 組は、見出しの並び、表の形、コード ブロックの数が一致します。README と `docs/README.md` の両言語の表の行数も一致します。
- `docs/prompts` を除く Markdown の相対リンク 773 個とアンカー 404 個は、BL-088 の 2 個を除いて解決します。`docs/prompts` へリンクする文書はありません。水平線、作業の日付、ログの抜粋も見つかりませんでした。
- 利用者向けの `REMOTE_HANDS_*` 環境変数は、コードにあるものがすべて文書化されており (`docs/ja` または `SKILL.md`)、文書だけにある変数はありません。
- `--tools` の選択子の意味 (`all`、`destructive`、`readonly`、`+`・`-` の前置)、ループバックだけの `BIND`、セッション ディレクトリの規則は、コードと一致します。

## 残課題一覧

区分の欄には、スキルの区分に続けて課題の種別を記載しています。状態は、継続案件 `261203-review-remediation` の進行に合わせて更新しています (対応済み: 21 件、次フェーズへ転記: 77 件)。

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-001 | transfer_pull が接続先の返すパスを検査しない | 作業中摘出 / 制限の抜け | 高 | 対応済み |
| BL-002 | リンク先が未作成のリンク経由で許可パスの外に書ける | 作業中摘出 / 制限の抜け | 高 | 対応済み |
| BL-003 | fs_copy の再帰上書きがコピー先のリンクをたどる | 作業中摘出 / 制限の抜け | 中 | 対応済み |
| BL-004 | OpenSSH 8.4 を新しい方式として扱う版の境界 | 作業中摘出 / 安全性 | 高 | 対応済み |
| BL-005 | net_request_http の proxy 引数が許可ホストの検査を通らない | 作業中摘出 / 制限の抜け | 高 | 対応済み |
| BL-006 | 許可ホストの CIDR 規則が検査時と接続時で別の解決結果を使う | 作業中摘出 / 制限の抜け | 中 | 対応済み |
| BL-007 | 起動オプションの後ろの余った引数を黙って無視する | 作業中摘出 / 制限の抜け | 高 | 対応済み |
| BL-008 | session の確認が質問前の入力で承認される | 作業中摘出 / 安全性 | 高 | 対応済み |
| BL-009 | Windows で既存ディレクトリの所有者を確認せず DACL を書き換える | 作業中摘出 / 制限の抜け | 高 | 対応済み |
| BL-010 | 進捗通知に伏せ字と文字コード変換が適用されない | 作業中摘出 / 制限の抜け | 高 | 対応済み |
| BL-011 | 操作ログに機密の値が平文で残る | 作業中摘出 / 制限の抜け | 中 | 対応済み |
| BL-012 | 伏せ字が base64 の読み取りと範囲分割で効かない | 作業中摘出 / 制限の抜け | 中 | 対応済み |
| BL-013 | 管理ツールの sudo 実行が許可コマンドの検査を通らない | 作業中摘出 / 制限の抜け | 中 | 対応済み |
| BL-014 | 許可コマンドのベース名照合と拒否コマンドの検査範囲 | 作業中摘出 / 制限の抜け | 中 | 対応済み |
| BL-015 | プロキシの拒否規則が同じ宛先の別表記で外れる | 作業中摘出 / 制限の抜け | 中 | 対応済み |
| BL-016 | 保存した SSH パスワードを広い権限のままで受け付ける | 作業中摘出 / 制限の抜け | 中 | 対応済み |
| BL-017 | パスワードを 1 回だけ送る制御が状態ファイルの失敗時に働かない | 作業中摘出 / 不具合 | 中 | 対応済み |
| BL-018 | 確認メッセージの切り詰めで引数の末尾が隠れる | 作業中摘出 / 制限の抜け | 低 | 対応済み |
| BL-019 | クライアント側コマンドの入力検査と自己再実行 | 作業中摘出 / 不具合 | 低 | 対応済み |
| BL-020 | Linux でプロセス グループに残ったプロセスが切断後も残る | 作業中摘出 / 不具合 | 高 | 次フェーズへ転記 |
| BL-021 | 一般ユーザーの sudo 実行をタイムアウトで止められない可能性 | 作業中摘出 / 不具合 | 中 | 次フェーズへ転記 |
| BL-022 | 切断時の後始末がシグナルで省かれうる | 作業中摘出 / 不具合 | 中 | 次フェーズへ転記 |
| BL-023 | 制御用キューの満杯でセッション全体が終了する | 作業中摘出 / 不具合 | 高 | 次フェーズへ転記 |
| BL-024 | 相手の close で書き込み待ちが解除されずストリーム枠が減る | 作業中摘出 / 不具合 | 高 | 次フェーズへ転記 |
| BL-025 | リモート転送の開始をキャンセルするとセッションが終了する | 作業中摘出 / 不具合 | 中 | 次フェーズへ転記 |
| BL-026 | ファイル転送中にストリームのデータが送られない | 作業中摘出 / 不具合 | 中 | 次フェーズへ転記 |
| BL-027 | connecting のまま止まったセッションを停止できない | 作業中摘出 / 不具合 | 中 | 次フェーズへ転記 |
| BL-028 | session start の同時実行でソケットを奪い合う | 作業中摘出 / 不具合 | 低 | 次フェーズへ転記 |
| BL-029 | fs_read がサイズ 0 の擬似ファイルで空を返す | 作業中摘出 / 不具合 | 中 | 次フェーズへ転記 |
| BL-030 | fs_read の行モードが 1 行を丸ごとメモリに読む | 作業中摘出 / 不具合 | 中 | 次フェーズへ転記 |
| BL-031 | 件数で打ち切る出力が上限を超え、続きも読めない | 作業中摘出 / 不具合 | 高 | 次フェーズへ転記 |
| BL-032 | 起点がディレクトリへのリンクだと 0 件を返す | 作業中摘出 / 不具合 | 中 | 次フェーズへ転記 |
| BL-033 | search_grep が長い行で走査を黙って打ち切る | 作業中摘出 / 不具合 | 中 | 次フェーズへ転記 |
| BL-034 | fs_copy・fs_move・fs_remove がキャンセルと空き容量確認に対応しない | 作業中摘出 / 不具合 | 中 | 次フェーズへ転記 |
| BL-035 | net_request_http の応答本文の扱い | 作業中摘出 / 不具合 | 中 | 次フェーズへ転記 |
| BL-036 | log_query の grep が新しい側の一部しか見ない | 作業中摘出 / 不具合 | 中 | 次フェーズへ転記 |
| BL-037 | Linux の管理ツールが固定のタイムアウトで失敗と報告する | 作業中摘出 / 不具合 | 中 | 次フェーズへ転記 |
| BL-038 | svc_control の status が読み取り専用で使えない | 作業中摘出 / 不具合 | 中 | 次フェーズへ転記 |
| BL-039 | ジョブの終了理由が分からない | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-040 | call の KEY=@FILE が UTF-8 でないファイルを壊す | 作業中摘出 / 不具合 | 中 | 次フェーズへ転記 |
| BL-041 | call の引数エラーの終了コードが文書と違う | 作業中摘出 / 不具合 | 低 | 次フェーズへ転記 |
| BL-042 | ジョブの until 待ちが後方の一致を見逃す | 作業中摘出 / 不具合 | 低 | 次フェーズへ転記 |
| BL-043 | atomic 書き込みの所有グループと umask の扱い | 作業中摘出 / 不具合 | 低 | 次フェーズへ転記 |
| BL-044 | proc_kill の tree が Windows で根の PID だけを返す | 作業中摘出 / 不具合 | 低 | 次フェーズへ転記 |
| BL-045 | 転送の再開と更新時刻による比較 | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-046 | 読み取り後に変更されたファイルの上書き防止 | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-047 | ファイルと検索の小機能 | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-048 | ネットワーク ツールの TLS 引数の統一と接続先の指定 | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-049 | 転送とプロキシの接続別の情報 | 作業中摘出 / 機能追加 | 低 | 次フェーズへ転記 |
| BL-050 | remote-dns の診断手段 | 作業中摘出 / 機能追加 | 低 | 次フェーズへ転記 |
| BL-051 | 名前解決アダプターの接続先リゾルバーへのフォールバック | 作業中摘出 / 機能追加 | 低 | 次フェーズへ転記 |
| BL-052 | 経路プロキシの 407 で提示された認証方式を示す | 作業中摘出 / 機能追加 | 低 | 次フェーズへ転記 |
| BL-053 | 終了したセッションの理由を CLI から確認する | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-054 | bridge と接続先の版ずれの検出と互換性の記述 | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-055 | 転送の「存在しない」判定が英語のエラー文に依存する | 作業中摘出 / 整理 | 低 | 次フェーズへ転記 |
| BL-056 | サブコマンドの振り分けとヘルプ・終了コードの統一 | 作業中摘出 / 整理 | 中 | 次フェーズへ転記 |
| BL-057 | 本人限定の権限処理と端末処理の集約 | 作業中摘出 / 整理 | 中 | 次フェーズへ転記 |
| BL-058 | 接続失敗の分類と同時接続制限の共通化 | 作業中摘出 / 整理 | 低 | 次フェーズへ転記 |
| BL-059 | bridge と接続先のオプション名の対応 | 作業中摘出 / 整理 | 低 | 次フェーズへ転記 |
| BL-060 | 復号処理と引数解釈の重複、引数名の不統一 | 作業中摘出 / 整理 | 低 | 次フェーズへ転記 |
| BL-061 | 設計規約を迂回している実装 | 作業中摘出 / 整理 | 低 | 次フェーズへ転記 |
| BL-062 | 危険度の高い処理の回帰テスト不足 | 作業中摘出 / テスト | 中 | 次フェーズへ転記 |
| BL-063 | deploy.sh が改名の後でハッシュを照合する | 作業中摘出 / 不具合 | 高 | 対応済み |
| BL-064 | .gitattributes がなく改行が保証されない | 作業中摘出 / 不具合 | 高 | 次フェーズへ転記 |
| BL-065 | pgrep のない接続先で VS Code スキルが誤判定する | 作業中摘出 / 不具合 | 高 | 対応済み |
| BL-066 | VS Code スキルが既存の VS Code Server を巻き込む | 作業中摘出 / 安全性 | 中 | 次フェーズへ転記 |
| BL-067 | 取得に失敗した拡張機能が適用済みと記録される | 作業中摘出 / 不具合 | 中 | 次フェーズへ転記 |
| BL-068 | code-server スキルの更新と削除の経路 | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-069 | connect スキルの削除と状態確認 | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-070 | Windows クライアントの取得処理のプロキシ設定と再試行 | 作業中摘出 / 不具合 | 低 | 次フェーズへ転記 |
| BL-071 | スキル間で重複したヘルパーのずれ | 作業中摘出 / 整理 | 中 | 次フェーズへ転記 |
| BL-072 | 版・ポート範囲・説明の重複 | 作業中摘出 / 整理 | 中 | 次フェーズへ転記 |
| BL-073 | authorize.sh が鍵を 1 つしか保持しない | 作業中摘出 / 不具合 | 中 | 次フェーズへ転記 |
| BL-074 | PowerShell が既定シェルの Windows と macOS 接続先の扱い | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-075 | connect スキルのスクリプトの堅牢性 | 作業中摘出 / 安全性 | 中 | 次フェーズへ転記 |
| BL-076 | スキルのテスト不足 | 作業中摘出 / テスト | 中 | 次フェーズへ転記 |
| BL-077 | CI がスキルのテストと検査を実行しない | 作業中摘出 / CI | 高 | 次フェーズへ転記 |
| BL-078 | Go ツールチェーンの固定と依存更新の仕組み | 作業中摘出 / CI | 中 | 次フェーズへ転記 |
| BL-079 | リリース物の検証手段と権限 | 作業中摘出 / CI | 中 | 次フェーズへ転記 |
| BL-080 | Makefile の前提と .gitignore | 作業中摘出 / CI | 低 | 次フェーズへ転記 |
| BL-081 | Windows のプロセス終了方法の記述 | 作業中摘出 / 文書 | 中 | 次フェーズへ転記 |
| BL-082 | 操作ログの記録種別の表 | 作業中摘出 / 文書 | 低 | 次フェーズへ転記 |
| BL-083 | session の状態 JSON のフィールド | 作業中摘出 / 文書 | 低 | 次フェーズへ転記 |
| BL-084 | help とツール グループの説明の漏れ | 作業中摘出 / 文書 | 低 | 次フェーズへ転記 |
| BL-085 | 開発ガイドとリファレンスの記述漏れ | 作業中摘出 / 文書 | 低 | 次フェーズへ転記 |
| BL-086 | 出力フィールドとサイズの記述 | 作業中摘出 / 文書 | 低 | 次フェーズへ転記 |
| BL-087 | 日本語版と英語版の差分 | 作業中摘出 / 文書 | 中 | 次フェーズへ転記 |
| BL-088 | 切れたアンカーと全角記号 | 作業中摘出 / 文書 | 低 | 次フェーズへ転記 |
| BL-089 | 文書規約に合わない記述 | 作業中摘出 / 文書 | 中 | 次フェーズへ転記 |
| BL-090 | 検証済みの範囲と制限の節 | 作業中摘出 / 文書 | 中 | 次フェーズへ転記 |
| BL-091 | リファレンスの構成と体裁 | 作業中摘出 / 文書 | 低 | 次フェーズへ転記 |
| BL-092 | SKILL.md と文書の食い違い | 作業中摘出 / 文書 | 低 | 次フェーズへ転記 |
| BL-093 | 改名に伴う更新手順と旧名の略称 | 作業中摘出 / 文書 | 中 | 次フェーズへ転記 |
| BL-094 | リポジトリ単位の文書 | 作業中摘出 / 文書 | 中 | 次フェーズへ転記 |
| BL-095 | 複数箇所で管理している記述 | 作業中摘出 / 整理 | 低 | 次フェーズへ転記 |
| BL-096 | 未検証の項目の受け皿 | 作業中摘出 / 検証 | 中 | 次フェーズへ転記 |
| BL-097 | 制限事項のうち未実装のもの | 作業中摘出 / 機能追加 | 低 | 次フェーズへ転記 |
| BL-098 | 過去の記録に残る持ち越し先のない項目 | 過去 backlog からの転記 / 検証 | 中 | 次フェーズへ転記 |

## BL-001 transfer_pull が接続先の返すパスを検査しない

### 概要と問題点

- **現状の事象**: `transfer_pull` は、接続先の `fs_manifest` が返した各ファイルの相対パスを検査せず、`filepath.Join(dest, filepath.FromSlash(e.Path))` に書き込みます (`internal/bridge/transfer.go:502`)。`--allow-local-path` の検査は転送先の根に対する `CheckWrite(dest)` だけです (`transfer.go:478`)。マニフェストの取得 (`transfer.go:671-680`) もパスを検証しません。接続先が `../../escaped.txt` を返すと、許可範囲の外に書き込み、結果は `result: sent` になります。同じくファイル単位の検査がないため、`dest` の中に既にあるシンボリック リンクのサブディレクトリ経由でも、許可範囲の外へ書き込めます。
- **本来あるべき姿**: bridge は接続先を信頼せず、マニフェストの各パスが転送先の配下に収まることを確かめ、ファイルごとに `--allow-local-path` を検査します。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は実行です。`--allow-local-path <base>/allowed`、`local_path=<base>/allowed/dest` の構成で、偽の接続先が `../../escaped.txt` を返すと `<base>/escaped.txt` が作られました。シンボリック リンクのサブディレクトリの場合は読解です。該当行は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #14 でマージ。transfer_pull は、マニフェストのパスが filepath.IsLocal を満たさない項目を error とし、ファイルごとに CheckWrite を呼ぶ。回帰テスト internal/bridge/pull_paths_test.go を追加 (Windows では `../` の再現と修正を確認。リンクのサブディレクトリのケースは Linux・macOS の CI で実行)。docs/ja・docs/en の reference.md に記載。検証済 (自動テスト、CI: ubuntu-latest・windows-latest・macos-latest)。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/transfer.go` の `transfer_pull`、bridge を動かす手元のマシンのファイル
- **放置した場合のリスク**: 侵害された接続先、または悪意のある接続先から、手元の任意の場所 (起動時に読まれる設定やスクリプトなど) へファイルを書かれます。手元を守る `--allow-local-path` が意味を持ちません。

### 推奨される対応策

- **恒久対応案**: `filepath.IsLocal(filepath.FromSlash(e.Path))` を満たさない項目を拒否し、`fetchFile` の前にファイルごとに `t.local.CheckWrite(target)` を呼びます。悪意のあるマニフェストとリンクのサブディレクトリを使う回帰テストを `internal/bridge` に追加します。
- **参考情報**: `internal/bridge/transfer.go:478`、`:502`、`:521-525`、`:671-680`。`internal/bridge/bridge_test.go:130-283` は、実サーバーを接続先にしたテストだけです。

## BL-002 リンク先が未作成のリンク経由で許可パスの外に書ける

### 概要と問題点

- **現状の事象**: 許可パスの検査に使う `resolveExisting` は、`EvalSymlinks` が失敗すると親へさかのぼり、失敗した要素の名前を「未作成の要素」として連結します (`internal/policy/policy.go:304-321`)。リンク先が存在しないシンボリック リンクは `EvalSymlinks` が失敗するため、リンクそのものの名前で許可範囲の中と判定されます。一方、`fs_write` は `os.OpenFile(in.Path, flag, perm)` を `O_CREATE` 付き、`O_EXCL` なしで呼ぶため、リンクをたどってリンク先に新規ファイルを作ります (`internal/tools/files.go:530`)。`--allow-path /work` で `/work/link -> /etc/cron.d/job` (リンク先は未作成) があると、`fs_write {path:"/work/link"}` が `/etc/cron.d/job` を作ります。`fs_write` の `overwrite` と `append`、`fs_copy` の `destination` (上書き時) が該当します。
- **本来あるべき姿**: [リファレンス](../../ja/reference.md) の許可パスの節 (`docs/ja/reference.md:180`) が述べるとおり、許可範囲の外を指すリンク経由の書き込みを拒否します。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビュー。確認方法は読解 (未実行) です。この開発機ではシンボリック リンクを作成できず (権限不足)、WSL も起動できませんでした。`policy.go:304-321` は再読済みです。`net_request_http` の `save_to` も同じ検査を使うため、影響を受ける可能性があります (未確認)。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #18 でマージ。policy.resolveExisting が、リンク先が存在しないシンボリック リンクを Lstat と Readlink で 1 段ずつ (40 段まで) たどり、書き込みが作られる場所で判定する。テスト internal/policy/dangling_test.go を追加 (CI の ubuntu-latest・windows-latest・macos-latest で実行を確認。修正前の実装での失敗は未確認)。docs/ja・docs/en の reference.md に記載。検証済 (自動テスト、CI)。

### 影響範囲とリスク

- **影響対象**: `internal/policy/policy.go` の `checkPath`・`resolveExisting`、`fs_write`、`fs_copy`、`save_to` など書き込み先を受け取るツール、bridge の `--allow-local-path` (同じ関数を使う場合)
- **放置した場合のリスク**: 許可ディレクトリにリンクを置ける利用者や処理があると、エージェントの書き込みを範囲外の新規ファイルへ向けられます。`--allow-path` による制限を回避されます。

### 推奨される対応策

- **恒久対応案**: `EvalSymlinks` の失敗時に `Lstat` し、リンクであれば `Readlink` で 1 段ずつ解決して検査するか、拒否します。`internal/policy/policy_test.go:69-73` は既存のディレクトリへのリンクだけを試しているため、リンク先が未作成のケースを追加します。Linux 実機または CI で実行して確かめます。
- **参考情報**: `internal/policy/policy.go:273-321`、`internal/tools/files.go:530`、`docs/ja/reference.md:180`

## BL-003 fs_copy の再帰上書きがコピー先のリンクをたどる

### 概要と問題点

- **現状の事象**: `copyFile` は、上書き時に `os.O_WRONLY | os.O_CREATE | os.O_TRUNC` (`O_EXCL` なし) で開くため、コピー先にある既存のシンボリック リンクをたどって書き込みます (`internal/tools/fsops.go:258-262`)。許可パスの検査は `destination` の最上位だけです (`internal/tools/policy.go:202-204`)。`/work/dst/conf -> /etc/app.conf` があり、`/work/src/conf` が通常ファイルのとき、`fs_copy {source:"/work/src", destination:"/work/dst", recursive:true, overwrite:true}` が `/etc/app.conf` を上書きします。同じパスへの `fs_write` は拒否されます。`copySymlink` (`fsops.go:286-290`) は既存の項目を先に削除しており、扱いがそろっていません。同じマージ経路では、コピー元がディレクトリでコピー先が同名のファイルのとき、`Mkdir` の `EEXIST` を成功として扱い (`fsops.go:236-240`)、後続が `ENOTDIR` で失敗します。
- **本来あるべき姿**: 再帰コピーの各書き込みも、コピー先のリンクをたどらず、許可範囲の外へ書きません。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビュー。確認方法は読解 (未実行) です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #19 でマージ。fs_copy の上書きで、コピー先のシンボリック リンクを削除してから作成し (リンク先へ書かない)、コピー先の同名の項目がファイルまたはリンクでコピー元がディレクトリの場合は、明確なエラーにする。テスト internal/tools/fsops_links_test.go を追加 (CI で実行)。docs/ja・docs/en の reference.md に記載。BL-002 の修正に、リンクの循環を 1 周で打ち切る変更を同じ PR で追加 (Windows で遅く、テストが時間切れになったため)。検証済 (自動テスト、CI: ubuntu-latest・windows-latest・macos-latest)。

### 影響範囲とリスク

- **影響対象**: `internal/tools/fsops.go` の `copyTree`・`copyFile`、`fs_copy` (再帰と上書きの組み合わせ)、ファイル システムをまたぐ `fs_move`
- **放置した場合のリスク**: 許可範囲の中に置かれたリンクを使って、範囲外の既存ファイルを上書きされます。

### 推奨される対応策

- **恒久対応案**: 上書きの前に `Lstat` し、リンクであれば削除してから作成します (または `O_NOFOLLOW` を使います)。コピー元がディレクトリでコピー先がファイルの場合は、明確なエラーにします。
- **参考情報**: `internal/tools/fsops.go:214`、`:236-240`、`:258-262`、`:286-290`、`internal/tools/policy.go:202-204`

## BL-004 OpenSSH 8.4 を新しい方式として扱う版の境界

### 概要と問題点

- **現状の事象**: `modeFor` は、OpenSSH 8.4 以降を `ModeModern` として扱います (`internal/sshpass/env.go:50`)。`ModeModern` では、`ssh` 自身が作る `USER@HOST's password:` に加えて、キーボード対話認証の `(USER@HOST) Password:` にも答えます。しかし、キーボード対話認証の問い合わせに `(user@host)` を前置する変更は 8.5 のものです ([8.5 のリリース ノート](https://www.openssh.org/txt/release-8.5) の bz#3224)。[8.4 のリリース ノート](https://www.openssh.org/txt/release-8.4) にあるのは `SSH_ASKPASS_REQUIRE` の追加だけです。8.4 のクライアントは、サーバーが送った文面を前置なしで askpass に渡します。そのため、ホスト鍵を受け入れ済みの別のサーバーが `alice@hop1's password: ` という文面を送ると `passwordRE` に一致し、`alice@hop1` の保存済みパスワードがそのサーバーへ渡ります。`internal/sshpass/askpass.go:38-40` のコメント、`internal/sshpass/sshpass_test.go:218` (`"OpenSSH_8.4p1 Debian-5" -> ModeModern`)、`docs/ja/ssh-password.md:42`、`:180`、`:188` も同じ境界を書いています。
- **本来あるべき姿**: `(user@host)` の前置がある 8.5 以降だけを新しい方式とし、8.4 には従来の規則 (パスワード認証の問い合わせだけに答える) を適用します。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビュー。確認方法は読解です。コードと両方のリリース ノートで確かめました。実機の 8.4 のクライアントでは実行していません。`env.go:50` と `askpass.go:28-56` は再読済みで、リリース ノートは主担当も取得して確認しました。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #26 でマージ。sshpass.modeFor の ModeModern を OpenSSH 8.5 以降だけにし、8.4 は 8.5 より前として扱う (既定で無効、REMOTE_HANDS_SSH_ASKPASS_LEGACY=1 で有効)。(user@host) の前置は 8.5 の変更であり、8.4 で問い合わせの文字列を従来方式の規則に切り替えても、パスワード認証の形式の偽装を防げないため、8.4 を 8.5 より前の方式にそろえた。テスト internal/sshpass TestModeFor を更新。docs/ja・docs/en の ssh-password.md、development.md、remote-hands-connect の SKILL.md を 8.5 に更新。8.4 の実機での確認は未検証 (版の判定は自動テストで検証済)。

### 影響範囲とリスク

- **影響対象**: OpenSSH 8.4 のクライアント (Debian 11 の 8.4p1 など) で `remote-hands ssh-pass` を使う利用者。`internal/sshpass/env.go`、`askpass.go`、`docs/ja/ssh-password.md`、`docs/en/ssh-password.md`
- **放置した場合のリスク**: 利用者が接続する別のサーバーの管理者が、保存済みの SSH パスワードを取得できます。文書が「8.4 より前」の危険として説明している攻撃が、8.4 で成立します。

### 推奨される対応策

- **恒久対応案**: `ModeModern` の条件を 8.5 以降に変えます。8.4 は `SSH_ASKPASS_REQUIRE` を解釈するため、`DISPLAY` や切り離しは不要で、問い合わせの規則だけを従来の方式にします。文書の境界とテストの行を直し、8.4 で前置のない問い合わせに答えないことのテストを追加します。
- **参考情報**: `internal/sshpass/env.go:40-56`、`internal/sshpass/askpass.go:26-56`、`internal/sshpass/sshpass_test.go:218`、[SSH のパスワードの保存](../../ja/ssh-password.md)

## BL-005 net_request_http の proxy 引数が許可ホストの検査を通らない

### 概要と問題点

- **現状の事象**: `net_request_http` は、`proxy` 引数の URL を解析して `http.ProxyURL(pu)` に設定しますが、プロキシのホストに `CheckHost` を呼びません (`internal/tools/net_http.go:187-197`)。`checkURL` が検査するのは、URL の `u.Hostname()` だけです (`net_http.go:231-238`)。`--allow-host api.internal:443` の構成で `net_request_http url=http://api.internal/ proxy=http://10.0.0.5:6379` を呼ぶと、検査は通りますが、TCP 接続と要求 (ヘッダー、`body_file` の内容) は `10.0.0.5:6379` へ送られます。
- **本来あるべき姿**: 実際に接続する宛先 (明示したプロキシを含む) が `--allow-host` の検査を通ります。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビュー。確認方法は読解です。該当行は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #15 でマージ。net_request_http は、明示した proxy の host:port に CheckHost を呼ぶ。回帰テスト internal/server/net_proxy_policy_test.go を追加。docs/ja・docs/en の reference.md の proxy 引数の記載を更新。検証済 (自動テスト、CI: ubuntu-latest・windows-latest・macos-latest)。

### 影響範囲とリスク

- **影響対象**: `internal/tools/net_http.go` の `httpTransport`、`--allow-host` で宛先を絞った運用
- **放置した場合のリスク**: 許可していない内部のホストとポートへ、任意の内容の TCP 接続を張れます。ファイルの内容を許可外の宛先へ送れます。

### 推奨される対応策

- **恒久対応案**: 明示した `proxy` の `host:port` に `CheckHost` を呼びます。`internal/server/features_test.go:239-294` に、`proxy` 引数、許可外へのリダイレクト、CIDR 規則のケースを追加します。BL-006 と合わせて、接続する実アドレスで検査する共通の仕組みにすることも検討します。
- **参考情報**: `internal/tools/net_http.go:176-206`、`:231-238`

## BL-006 許可ホストの CIDR 規則が検査時と接続時で別の解決結果を使う

### 概要と問題点

- **現状の事象**: `--allow-host` の CIDR 規則は、検査時に `net.LookupIP(h)` で名前を解決して判定します (`internal/policy/policy.go:472-481`)。その後、各ツールは名前のまま接続するため、もう一度名前解決が起きます。該当するのは、`net_request_http` のトランスポート、`net_exchange` (`internal/tools/net_exchange.go:83-84`)、`net_check` (`internal/tools/net_check.go:82-94`)、接続先側のポート転送 (`internal/forward/target.go:93-103` の `CheckHost(in.Host, in.Port)` と、その後の `t.dial(ctx, "tcp", JoinHostPort(in.Host, ...))`) です。`--allow-host 10.0.0.0/8` の構成で、検査時に `10.x` を返し、接続時に `169.254.169.254` や `127.0.0.1` を返す名前を使うと、検査を通って範囲外へ接続します。SOCKS5 と `forward_open` の宛先でも同じです。
- **本来あるべき姿**: 検査した IP アドレスと、実際に接続する IP アドレスが一致します。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビューと、多重化チャネルと bridge のレビューの両方。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #16 でマージ。policy.Control と policy.DialContext を追加し、CIDR 規則だけで許可された宛先は、接続する実アドレスを接続の直前に検査する。net_request_http (環境変数・クライアント経由のプロキシへの接続を除く)、net_exchange、net_check、接続先側のポート転送が使用する。テスト internal/policy/dial_test.go、internal/server/net_cidr_test.go (名前解決の食い違いを policy.LookupIP の差し替えで再現) を追加。docs/ja・docs/en の reference.md に記載。検証済 (自動テスト、CI: ubuntu-latest・windows-latest・macos-latest)。ポート転送の接続経路の専用テストは未追加 (未検証)。

### 影響範囲とリスク

- **影響対象**: `internal/policy/policy.go` の `CheckHost`、`internal/tools/net_http.go`、`net_exchange.go`、`net_check.go`、`internal/forward/target.go`。CIDR 規則を使う構成 (名前の規則だけの構成は対象外)
- **放置した場合のリスク**: DNS を制御できる攻撃者が、接続先のループバックやメタデータ サービスへの接続を通せます。

### 推奨される対応策

- **恒久対応案**: 検査が確認済みの IP アドレスを返し、それへ接続します。または、共通の `net.Dialer.Control` フックで、接続する実アドレスにポリシーを適用します。接続後の `RemoteAddr` を再検査して不一致なら閉じる方法もあります。3 つのツールとポート転送で同じ仕組みを使います。
- **参考情報**: `internal/policy/policy.go:472-481`、`internal/forward/target.go:93-103`、`internal/tools/net_exchange.go:83-84`、`internal/tools/net_check.go:82-94`

## BL-007 起動オプションの後ろの余った引数を黙って無視する

### 概要と問題点

- **現状の事象**: `parseFlags` は、`fs.Parse(args)` の後に `--version` と `--mcp` だけを確認し、`fs.NArg()` を検査しません (`cmd/remote-hands/main.go:168-176`)。Go の `flag` パッケージは、フラグでない最初の引数で解析を止めます。`remote-hands --mcp --read-only true --allow-path /srv/app --allow-command git` では、`true` が位置引数になり、`--allow-path` と `--allow-command` が解析されません。`remote-hands --mcp --allow-command git, ls --read-only --confirm destructive` (コンマの後に空白) では、`ls` で解析が止まり、`ReadOnly=false`、`Confirm=""` で起動します。`--redact true`、`--no-log true`、`--mcp true ...` も同じです。どの場合もエラーは出ません。
- **本来あるべき姿**: 余った引数がある場合は、どの引数が余ったかを示すエラーで起動を止めます。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビューと、管理・ネットワーク・プロセスのレビューの両方。確認方法は実行です (`parseFlags` を複製で実行)。`main.go:168-176` は再読済みです。`--allow-forward-local` のヘルプに「(takes no value)」とあるため、この誤用は想定されています。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #13 でマージ。parseFlags が余った引数を示すエラーで起動を止める。回帰テスト cmd/remote-hands/args_test.go を追加。docs/ja・docs/en の reference.md に記載。検証済 (自動テスト、CI: ubuntu-latest・windows-latest・macos-latest)。

### 影響範囲とリスク

- **影響対象**: `cmd/remote-hands/main.go` の `parseFlags`、`authorized_keys` の `command=` などで起動オプションを固定する運用
- **放置した場合のリスク**: 運用者が書いた制限 (読み取り専用、許可パス、許可コマンド、確認、伏せ字) が、通知なしに無効になります。設計上の約束の「明示指定のみ制限」が、指定したつもりの制限に対して成り立ちません。

### 推奨される対応策

- **恒久対応案**: `fs.NArg() > 0` のとき、`unexpected argument %q; boolean options take no value, and options after it would be ignored` のようなエラーを返します。`cmd/remote-hands` のテストに `parseFlags` のケースを追加します。
- **参考情報**: `cmd/remote-hands/main.go:130-226`

## BL-008 session の確認が質問前の入力で承認される

### 概要と問題点

- **現状の事象**: フォアグラウンドの `session` の確認は、標準入力の読み取りを最初の確認のときに始め (`p.once.Do(p.start)`)、直後に、待たない読み捨てを 1 回だけ行います (`internal/session/confirm.go:48-59`)。コメントは「質問を表示していない間に入力された行を捨てる」としていますが、読み取りの開始前に入力された行は、読み捨ての後に届きます。利用者が、最初の確認より前に `y` と Enter を入力していると (ssh のホスト鍵やパスワードの問い合わせを予想した場合など)、最初の `--confirm` の呼び出し (`fs_remove`、`exec` など) が表示と同時に承認されます。読み取りの開始後は、古い行が 2 行あると、読み捨てが 1 行を消し、2 行目が次の質問の回答になります。空行が残っていた場合は、黙って拒否になります。
- **本来あるべき姿**: 質問を表示した後に入力された行だけを回答として扱います。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビュー。確認方法は実行です。先に入力した `y` で最初の質問が `Action=accept` になり、古い行が 2 行ある場合は 50 回中 50 回、次の質問が承認されました。`confirm.go` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #30 でマージ。session の確認が、質問の表示前に端末の未読の入力を破棄し (tcflush・TIOCFLUSH・FlushConsoleInputBuffer)、各行に最初のバイトを読んだ時刻を付けて、質問の表示より前に読んだ行を捨てる。設計の「行に通し番号」は、時刻による判定にした。確認の読み取りは、ssh の問い合わせと入力を奪い合わないよう、最初の質問から開始する点を維持した。テスト internal/session/confirm_stale_test.go を追加。docs/ja・docs/en の reference.md に記載。検証済 (自動テスト、CI: ubuntu-latest・windows-latest・macos-latest)。実際の端末での先行入力の確認 (tcflush・FlushConsoleInputBuffer の動作) は未検証。

### 影響範囲とリスク

- **影響対象**: `internal/session/confirm.go`、`--confirm` を指定した接続先を `remote-hands session` で使う利用者
- **放置した場合のリスク**: 利用者が内容を見ていない破壊的な操作が承認されます。`--confirm` の目的 (呼び出しごとの人による確認) が損なわれます。

### 推奨される対応策

- **恒久対応案**: 質問を表示する前に、端末の入力を破棄します (`tcflush(TCIFLUSH)`、Windows は `FlushConsoleInputBuffer`)。読み取りは起動時から行に通し番号を付けて蓄え、質問の表示後に読んだ行だけを受け付けます。先行入力のテストを追加します。
- **参考情報**: `internal/session/confirm.go:14-75`

## BL-009 Windows で既存ディレクトリの所有者を確認せず DACL を書き換える

### 概要と問題点

- **現状の事象**: Windows の `ownerdir` の `check` は `Restrict` を呼ぶだけです (`internal/ownerdir/restrict_windows.go:28`)。`Restrict` は、ディレクトリの DACL を、現在の利用者だけにフル アクセスを与える保護された DACL に置き換えます。この処理は、利用者が指定した既存のディレクトリにも、`call`、`tools`、`session list` のたびに実行されます (`internal/session/session.go:83-85`)。次の 2 つの問題があります。1 つ目は、ソケットのパスを短くするために `REMOTE_HANDS_SESSION_DIR` に既存のフォルダーを指定すると (文書が勧める使い方)、その ACL が置き換えられ、SYSTEM、Administrators、継承された項目がすべて消えることです。Unix では、同じ状況はエラーになります。2 つ目は、複数の利用者がいるマシンで、別の利用者がそのフォルダーを先に作って所有者のままでいる場合です。DACL の書き込みは成功しますが、所有者は後から DACL を書き換えてセッションのソケットに到達できます。
- **本来あるべき姿**: DACL を設定するのは、この呼び出しが作成したディレクトリだけです。既存のディレクトリは、所有者が現在の利用者であり、DACL が他者にアクセスを与えていないことを確認し、満たさなければ Unix と同じく失敗します。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビュー。1 つ目は実行で確認しました (`icacls` の前後比較)。2 つ目は読解です。`restrict_windows.go` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #31 でマージ。ownerdir.Ensure が、末端のディレクトリを os.Mkdir で作成し、作成した場合だけ本人だけの保護された DACL を設定する (Windows)。既存のディレクトリは変更せず、所有者が本人 (または Administrators) で、DACL が本人・SYSTEM・Administrators・作成者所有者のほかにアクセスを許可していないことを確認し、満たさなければ失敗する (Unix と同じ)。ownerdir.Verify を Windows でも検査に使えるようにした。テスト internal/ownerdir/restrict_windows_test.go を追加 (Windows で実行)。session・cli のテストは EnvDir に本人だけのディレクトリを使う。docs/ja・docs/en の cli-without-mcp.md に、既存フォルダーでエラーになる動作の変更を明記した。検証済 (自動テスト、CI: windows-latest・ubuntu-latest・macos-latest)。複数ユーザーのマシンで他者が先に作成したフォルダーを拒否することの実機確認 (所有者が別のユーザー) は未検証。

### 影響範囲とリスク

- **影響対象**: `internal/ownerdir/restrict_windows.go`、`internal/session/session.go`、Windows の手元で `remote-hands session` を使う利用者。同じ関数を使うプロキシの URL ファイルのディレクトリ
- **放置した場合のリスク**: 既存フォルダーの権限を意図せず壊します。別の利用者がセッションのソケットに接続できると、その利用者が、被害者の権限で接続先のツールを呼べます。

### 推奨される対応策

- **恒久対応案**: 作成したディレクトリだけに DACL を設定します。既存のディレクトリは、`GetNamedSecurityInfo` で所有者と DACL を検査します。`internal/routeproxy/perm_windows_test.go` がパスワード ファイルに対して行っているのと同じ形で、DACL (現在の利用者の単一の ACE、保護) と所有者の検査をテストします。BL-057 の集約と合わせて行うと、修正箇所が 1 つになります。
- **参考情報**: `internal/ownerdir/restrict_windows.go:5-28`、`internal/session/session.go:83-85`、`internal/ownerdir/ownerdir_test.go:18-20` (Windows では検査の前に戻る)、`internal/session/session_test.go:209-211` (Windows では `TestDirPermissions` を省く)

## BL-010 進捗通知に伏せ字と文字コード変換が適用されない

### 概要と問題点

- **現状の事象**: 進捗通知の `last line: <出力>` は、`p.mask = d.mask` で加工されます (`internal/tools/progress.go:43`、`:115-120`)。`d.mask` (`internal/tools/policy.go:122`) が隠すのは、クライアント経由プロキシの認証情報だけで、`--redact` の `d.redact` ではありません。`--redact` の適用は最終結果だけです (`internal/tools/tools.go:205-207`)。そのため、`--redact` を指定していても、`progressToken` 付きの `exec_run` や `exec_sudo` が `API_KEY=sk-...` を出力すると、`notifications/progress` の `message` に平文で届きます。`exec_sudo` のパスワードの置換 (`internal/tools/system.go:79-83`) も最終結果だけで、出力にパスワードが現れた場合は進捗に平文で載ります。また、進捗に渡るのは文字コード変換前のバイト列 (`internal/proc/proc.go:138`) で、`strings.ToValidUTF8(string(b), "?")` で整えるため (`progress.go:127`)、Windows (CP932) では日本語の最終行が `?` の並びになります。
- **本来あるべき姿**: 進捗通知も、最終結果と同じ伏せ字と文字コード変換を通ります。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビューと、管理・ネットワーク・プロセスのレビューの両方。確認方法は読解です。`progress.go:43` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #22 でマージ。進捗通知の本文を d.redact (伏せ字とプロキシの認証情報の置換) と、exec_sudo の password の置換に通し、最終行を呼び出しの出力エンコーディングで UTF-8 に変換する (watchOutput に出力エンコーディングを渡す)。設計の「proc.Run で変換後を渡す」方式は、自動判定の先頭 64 バイトの保留で進捗が遅れるため採用せず、進捗側で同じエンコーディングを使って復号する方式にした。テスト internal/server/progress_redact_test.go を追加。docs/ja・docs/en の reference.md に記載。exec_sudo の password の進捗のテストは未追加 (sudo が必要なため、未検証)。検証済 (自動テスト、CI: ubuntu-latest・windows-latest・macos-latest)。

### 影響範囲とリスク

- **影響対象**: `internal/tools/progress.go`、`exec_run`、`exec_sudo`、`job_*` など進捗を送るツール、`--redact`・`--redact-pattern` を使う運用
- **放置した場合のリスク**: 伏せ字を前提にした運用で、機密がエージェントのコンテキストへ届きます。Windows では進捗の内容が読めません。

### 推奨される対応策

- **恒久対応案**: 進捗の加工に `d.redact` と、呼び出しごとのパスワードの置換を使います。進捗の取り出し口には、`textenc` で変換した後のバイト列を渡します。伏せ字を有効にした状態の進捗メッセージのテストを追加します。
- **参考情報**: `internal/tools/progress.go:43`、`:115-127`、`internal/tools/policy.go:122`、`internal/tools/tools.go:205-207`、`internal/tools/system.go:79-83`、`internal/proc/proc.go:138`

## BL-011 操作ログに機密の値が平文で残る

### 概要と問題点

- **現状の事象**: 操作ログの引数の置換が、次の値を対象にしていません。`exec_run` と `job_start` の `env` の値は、`CommandSpec.AuditArgs` が `Stdin` だけを置換するため、そのまま記録されます (`internal/tools/exec.go:208-211`、`Env` は `exec.go:95`)。コマンド ラインを避けて `env: {"PGPASSWORD": "..."}` で渡した値が残ります。`net_request_http` の `AuditArgs` は、`body` と固定の 4 つのヘッダー名だけを置換します (`internal/tools/net_http.go:50-62`)。`proxy="http://user:pass@proxy:3128"`、ユーザー情報やトークンのクエリを含む URL、`X-Auth-Token` や `PRIVATE-TOKEN` などのヘッダーは平文で記録されます。`internal/audit/audit.go:79-89` が隠すのは、プロキシの秘密だけです。文書側では、`docs/ja/reference.md:1837-1847` の表に `env` がなく、「機密値は stdin 等で渡す」とだけ書かれています。`internal/tools/help/limits.md:11` は「stdin are logged by byte size and SHA-256 hash only」としていますが、実際は `<N chars>` だけです (`internal/tools/args.go:33-38`。値はバイト数)。
- **本来あるべき姿**: 機密を運ぶ引数 (環境変数の値、認証情報を含む URL、認証系のヘッダー) は、操作ログでは長さや名前だけになります。ヘルプの記述は実装と一致します。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビューと、管理・ネットワーク・プロセスのレビューの両方。確認方法は読解です。`exec.go:208-211` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #23 でマージ。操作ログで、exec_run・job_start の env の値を <N chars> に、net_request_http の url と proxy のユーザー情報を *** に置換し、ヘッダーは Cookie と、名前に token・key・secret・auth を含むものを置換する。JobStartInput.AuditArgs が env を隠していなかった点も修正した。テスト internal/tools/audit_args_test.go を追加。docs/ja・docs/en の reference.md と help/limits.md に記載。URL のクエリ文字列は記録のままで、その旨を文書に明記した。検証済 (自動テスト、CI: ubuntu-latest・windows-latest・macos-latest)。

### 影響範囲とリスク

- **影響対象**: `internal/tools/exec.go`、`internal/tools/net_http.go`、`internal/audit/audit.go`、`internal/tools/help/limits.md`、`docs/ja/reference.md`・`docs/en/reference.md` の操作ログの節
- **放置した場合のリスク**: 接続先の操作ログを読める人や、ログを集める仕組みへ、パスワードやトークンが渡ります。

### 推奨される対応策

- **恒久対応案**: `CommandSpec.AuditArgs` で `env` の値を `<N chars>` に置換します (名前は残します)。`net_request_http` の `AuditArgs` で、URL と `proxy` のユーザー情報を隠し、ヘッダーは固定の一覧ではなく名前のパターン (`*token*`、`*key*`、`*secret*`、`*auth*`) で置換します。`help/limits.md` とリファレンスの表を実装に合わせます。
- **参考情報**: `internal/tools/exec.go:95`、`:208-211`、`internal/tools/net_http.go:50-62`、`internal/tools/args.go:33-38`

## BL-012 伏せ字が base64 の読み取りと範囲分割で効かない

### 概要と問題点

- **現状の事象**: `--redact` は、結果の文字列にパターンを当てるだけです (`internal/tools/tools.go:205-207`)。`fs_read` の `encoding:"base64"` は base64 を返すため (`internal/tools/files.go:394`)、`fs_read {path:".env", encoding:"base64"}` は伏せ字なしで全内容を返します。また、`fs_read` の `offset`・`length` (`files.go:347-381`) と `job_read` の `max_bytes` (`internal/tools/exec.go:367`、`:393`) は任意の位置で分割できるため、`offset` を値の直前に置くと `DB_PASSWORD=` が結果に入らず、値が平文で返ります。`docs/ja/reference.md:209-224` と `internal/tools/help/policy.md:15` に、この限界の記載はありません。
- **本来あるべき姿**: 伏せ字の有効時は、base64 での読み取りでも機密が返りません。回避できない限界は、文書とヘルプに明記されます。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #24 でマージ。--redact の有効時、fs_read の encoding: base64 は、読み取った範囲の内容が伏せ字のパターンに一致する場合に拒否する (bridge の転送を除く)。範囲を分けてパターンを分割する回避は限界として docs/ja・docs/en の reference.md と help/policy.md に明記した。テスト internal/server/redact_base64_test.go を追加。検証済 (自動テスト、CI: ubuntu-latest・windows-latest・macos-latest)。

### 影響範囲とリスク

- **影響対象**: `internal/tools/tools.go` の伏せ字処理、`fs_read`、`job_read`、`net_request_http` の base64 応答、`docs/ja/reference.md` と `help/policy.md`
- **放置した場合のリスク**: `--redact` を機密保護として信頼した運用で、エージェントが意図せず、または意図して機密を取得できます。

### 推奨される対応策

- **恒久対応案**: 伏せ字の有効時は、bridge 以外からの base64 の読み取りを、復号した内容がパターンに一致する場合に拒否します。範囲分割による回避は、限界としてリファレンスと `help/policy.md` に明記します。
- **参考情報**: `internal/tools/tools.go:205-207`、`internal/tools/files.go:347-394`、`internal/tools/exec.go:367`、`:393`

## BL-013 管理ツールの sudo 実行が許可コマンドの検査を通らない

### 概要と問題点

- **現状の事象**: `ProcKillInput`、`SvcControlInput`、`LogQueryInput` は `CommandArgs` を実装していません (`internal/tools/admin.go`。実装しているのは `CommandSpec`、`EnvInitInput`、`ExecSudoInput` だけ)。`sudo: true` のとき、`internal/tools/admin_host.go:22-25` が `sudo -n --` を前置して `systemctl`、`journalctl`、`kill` を起動します。設計上の約束 (`docs/ja/development.md:123`) は、プログラムを起動する入力型に `CommandArgs` を求めています。`docs/ja/reference.md:185-189` は、`--allow-command` の対象を `exec_run`、`job_start`、`exec_sudo`、`env_init` とし、`exec_sudo` には `sudo` の許可が要るとしています。運用者が `--allow-command git,make` (sudo もシェルもなし) で起動し、admin グループを残していると、`svc_control name=sshd action=stop sudo=true` と `proc_kill pid=1234 sudo=true` が、sudo 経由で root として実行されます。同じポリシーは、`exec_sudo` ではこの経路を止めます。また、ユニット名は `--` の区切りなしで `systemctl` に渡されるため (`internal/tools/admin_linux.go:149`、`:162`、`:183`)、`-` で始まる名前がオプションとして解釈されます。
- **本来あるべき姿**: プログラムを起動するすべての入力型が、許可コマンドの検査を通ります。または、管理ツールを対象外とすることが文書に明記されます。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビュー。確認方法は読解です。主担当は該当行を読み直していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #21 でマージ。Linux の管理ツール (svc_list、svc_control、log_query、sudo 付きの proc_kill) が CommandArgs を実装し、systemctl・journalctl・kill・sudo を --allow-command と --deny-command の検査の対象にする。ユニット名の前に -- を入れた。テスト internal/tools/admin_linux_test.go (Linux の CI で実行)、admin_host_test.go を追加。docs/ja・docs/en の reference.md と development.md に記載。検証済 (自動テスト、CI: ubuntu-latest・windows-latest・macos-latest)。

### 影響範囲とリスク

- **影響対象**: `internal/tools/admin.go`、`admin_host.go`、`admin_linux.go`、`--allow-command` で実行を絞りつつ admin グループを公開する構成
- **放置した場合のリスク**: 許可コマンドで sudo を禁じたつもりの構成で、サービスの停止やプロセスの終了を root で実行できます。

### 推奨される対応策

- **恒久対応案**: 3 つの入力型に `CommandArgs` を実装します (要求された場合の `sudo` と、`systemctl`・`journalctl`・`kill`)。採用しない場合は、`--allow-command` の節に対象外であることを明記します。ユニット名の前に `--` を入れます。
- **参考情報**: `internal/tools/admin.go`、`internal/tools/admin_host.go:22-34`、`internal/tools/admin_linux.go:149`、`:162`、`:183`、`docs/ja/development.md:123`、`docs/ja/reference.md:185-189`

## BL-014 許可コマンドのベース名照合と拒否コマンドの検査範囲

### 概要と問題点

- **現状の事象**: `--allow-command` は、プログラムのベース名だけを照合します (`internal/policy/policy.go:338` の `normalizeProgram(baseName(prog))`。`internal/policy/policy_test.go:90` は `/usr/bin/git` を許可する仕様を確認しています)。`--allow-command git` と files グループを組み合わせた構成で、`fs_write` で `/tmp/x/git` (`perm` 0755) を作り、`exec_run {argv:["/tmp/x/git"]}` を呼ぶと、任意のコードが動きます。`--deny-command` は、`Command` または `Argv` だけを検査対象の文字列にします (`internal/tools/exec.go:200-205`)。`JobWriteInput` (`exec.go:285`) は `CommandArgs` を実装していません。そのため、`--deny-command 'push\s+--force'` は、`exec_run {command:"sh", stdin:"git push --force"}` や、対話シェルへの `job_write` に適用されません。`docs/ja/reference.md:230-231` が挙げる限界は、PATH の変更だけです。
- **本来あるべき姿**: 許可コマンドは、同名の別ファイルの実行を通しません。拒否コマンドは、シェルに渡る入力にも適用されます。採用しない場合は、「制限の限界」として文書に明記されます。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビュー。確認方法は読解です。ベース名の照合は、現在の仕様どおりの動作です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。仕様の変更を伴うため、方針の合意が必要です。
- **継続作業での経緯と対処**: 対応済み。PR #20 でマージ。argv[0] にディレクトリを含む場合は、PATH で同名を解決したファイルと同一 (os.SameFile) のときだけ許可する。拒否コマンドを stdin と job_write の input に適用する部分は、採用しない方針どおり実装せず、docs/ja・docs/en の reference.md の「制限の限界」と help/policy.md に明記した。テスト internal/policy/program_path_test.go を追加。検証済 (自動テスト、CI: ubuntu-latest・windows-latest・macos-latest)。

### 影響範囲とリスク

- **影響対象**: `internal/policy/policy.go` の `CheckCommand`、`internal/tools/exec.go`、`--allow-command`・`--deny-command` を使う運用
- **放置した場合のリスク**: 書き込みと実行の両方を許す構成では、許可コマンドの制限を回避されます。拒否コマンドは、標準入力を使うだけで回避されます。

### 推奨される対応策

- **恒久対応案**: `argv[0]` がディレクトリを含む場合は、起動時の PATH で解決した同名のプログラムと一致するときだけ許可します。拒否コマンドは、`stdin` と `job_write` の `input` にも適用します。採用しない場合は、[リファレンス](../../ja/reference.md) の「制限の限界」に明記します。
- **参考情報**: `internal/policy/policy.go:334-345`、`internal/policy/policy_test.go:90`、`internal/tools/exec.go:200-205`、`:285`

## BL-015 プロキシの拒否規則が同じ宛先の別表記で外れる

### 概要と問題点

- **現状の事象**: bridge の `--proxy-deny-host` の照合は、小文字化と角括弧の除去だけを行います (`internal/policy/names.go:52-63`。利用箇所は `internal/clientproxy/gateway.go:83-86`、`:124`)。許可を `*`、拒否を `internal.example.com`、`127.0.0.1`、`169.254.169.254` とした構成で、`internal.example.com.` (末尾のドット)、`::ffff:127.0.0.1`、`::ffff:169.254.169.254` は拒否されません。検証した開発機では、Go のダイヤラーが `::ffff:127.0.0.1` と `localhost.` を `127.0.0.1` へ接続しました。`127.1` と `2130706433` も拒否されませんが、この開発機では名前解決されませんでした。許可だけを使う構成は影響を受けません。解決後の IP ではなく名前で照合することは文書化された仕様で、この課題は表記の正規化だけを対象にします。
- **本来あるべき姿**: 同じ宛先を指す別表記は、同じ規則に一致します。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は実行です。主担当は該当行を読み直していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #17 でマージ。policy.NameRules の照合で、ホストと規則の両方を正規化する (小文字、角括弧、末尾のドット 1 つ、IP アドレスの最短表記、IPv4 射影アドレスの IPv4 化)。テスト internal/policy/names_test.go を追加。docs/ja・docs/en の client-proxy.md に記載。検証済 (自動テスト、CI: ubuntu-latest・windows-latest・macos-latest)。

### 影響範囲とリスク

- **影響対象**: `internal/policy/names.go` の `Allow`、`internal/clientproxy/gateway.go`、`--proxy-deny-host` を使う bridge、同じ照合を使う `--forward-allow-*` の規則
- **放置した場合のリスク**: 接続先のプログラムが、拒否したはずの手元のループバックや内部のホストへ、プロキシ経由で到達できます。

### 推奨される対応策

- **恒久対応案**: 照合の前に、ホストと規則の両方を正規化します。末尾のドットを 1 つ取り除き、IP リテラルは `netip.ParseAddr(...).Unmap().String()` を通します。別表記のテストを規則のテストに追加します。
- **参考情報**: `internal/policy/names.go:52-63`、`internal/clientproxy/gateway.go:83-86`、`:124`、[クライアント経由 HTTP プロキシ](../../ja/client-proxy.md)

## BL-016 保存した SSH パスワードを広い権限のままで受け付ける

### 概要と問題点

- **現状の事象**: Linux と macOS では、保存したパスワードは平文です (`internal/sshpass/protect_other.go:6`)。読み取りは `routeproxy.ReadPasswordFile` を再利用しており (`internal/sshpass/store.go:123`)、その検査は `Perm()&0o022` (グループとその他の書き込み) だけを拒否します (`internal/routeproxy/perm_unix.go:33`)。`~/.config/remote-hands/ssh-passwords` がバックアップから復元されたり、`-p` なしで複写されたりして 0644 になっても、警告なしで使い続けます。`ssh` は、同じ権限の秘密鍵を拒否します。`docs/ja/ssh-password.md:184` は、保護の強さをパスフレーズなしの秘密鍵と同等と説明しています。緩い読み取りの規則は、`connect --password-file` に対しては意図されたものです (`docs/ja/ssh-proxy.md:162`)。しかし、ssh-pass はこのファイルを自分で 0600 で作るため、広い権限が正当な場面はありません。また、保存先のディレクトリは `os.MkdirAll` だけで作られ (`store.go:83`)、`ownerdir.Ensure` を使っていません。
- **本来あるべき姿**: ssh-pass の保存先は、本人だけが読める権限のときだけ使われ、そうでない場合は `chmod 600` を案内するエラーになります。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビュー。確認方法は読解です。主担当は該当行を読み直していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #27 でマージ。ssh-pass の保存先 (Linux・macOS) は、読み取り時にディレクトリが 0700、ファイルが本人所有の通常のファイルで 0600 であることを確認し (本人以外の権限があれば chmod を示すエラー)、保存時は ownerdir.Ensure でディレクトリを作成・検査する。ownerdir.Verify を追加した。Windows は DPAPI と DACL の既存の方式のまま。テスト internal/sshpass/store_perm_unix_test.go を追加し、既存のテストは本人だけが使えるディレクトリを使うよう更新。docs/ja・docs/en の ssh-password.md に記載。検証済 (自動テスト、CI: ubuntu-latest・macos-latest。Windows では Unix 固有のテストは実行しない)。

### 影響範囲とリスク

- **影響対象**: `internal/sshpass/store.go`、`internal/routeproxy/perm_unix.go`、Linux と macOS の手元で `remote-hands ssh-pass` を使う利用者
- **放置した場合のリスク**: 同じマシンの他の利用者が、平文の SSH パスワードを読める状態が検出されません。

### 推奨される対応策

- **恒久対応案**: ssh-pass の保存先に専用の検査 (所有者が現在の利用者、`Perm()&0o077 == 0`) を設け、`chmod 600` を示すエラーにします。ディレクトリは `ownerdir.Ensure` で作成・検査します。
- **参考情報**: `internal/sshpass/store.go:83`、`:123`、`internal/sshpass/protect_other.go:6`、`internal/routeproxy/perm_unix.go:33`、`docs/ja/ssh-password.md:184`、`docs/ja/ssh-proxy.md:162`

## BL-017 パスワードを 1 回だけ送る制御が状態ファイルの失敗時に働かない

### 概要と問題点

- **現状の事象**: `firstUse` は、状態ファイルの `OpenFile` が `ErrExist` 以外のエラーで失敗しても `true` を返します (`internal/sshpass/askpass.go:120-127`)。`askpass.go:160` の `dir, _ := Dir()` はエラーを無視します。パスワードのディレクトリが読み取り専用か、ディスクが満杯のとき、誤った保存済みパスワードが、接続ごとに 3 回の問い合わせすべてに送られ、拒否の印も残りません。エージェントの再接続の繰り返しで、アカウントがロックされます。これは、`docs/ja/ssh-password.md:182` が「起きない」と説明している結果です。
- **本来あるべき姿**: 状態を記録できない場合は、パスワードを送りません。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビュー。確認方法は読解です。`askpass.go:102-128` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #28 でマージ。sshpass.firstUse が、状態ファイルを作れない場合にエラーを返し、Serve はパスワードを渡さずに原因を出力して拒否の経路 (次の問い合わせ先、端末、なければ ssh の終了) へ進む。テスト internal/sshpass/firstuse_test.go を追加 (書き込めないディレクトリのテストは Unix の CI で実行)。docs/ja・docs/en の ssh-password.md に記載。検証済 (自動テスト、CI: ubuntu-latest・windows-latest・macos-latest)。

### 影響範囲とリスク

- **影響対象**: `internal/sshpass/askpass.go` の `firstUse`・`Serve`
- **放置した場合のリスク**: 保存先が書き込めない状態で、誤ったパスワードの連続送信によるアカウントのロックが起きます。

### 推奨される対応策

- **恒久対応案**: 状態ファイルのエラーを「初回ではない」として扱い、エラーを出力して拒否の経路へ進みます。少なくとも、回答しないようにします。
- **参考情報**: `internal/sshpass/askpass.go:102-128`、`:160`、`docs/ja/ssh-password.md:182`

## BL-018 確認メッセージの切り詰めで引数の末尾が隠れる

### 概要と問題点

- **現状の事象**: `--confirm` の確認メッセージに載せる引数は、1000 文字で切り詰められます (`internal/tools/policy.go:88-91`)。前を無害な内容で埋めたコマンドは、末尾の危険な部分を、承認する利用者から隠せます。
- **本来あるべき姿**: 利用者は、承認する操作の全体、または省略された部分があることとその大きさを確認できます。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビューで、範囲外の気付きとして報告されました。確認方法は読解です。ファイル・検索・実行ツールのレビューでは、この箇所の切り詰めがマルチバイト文字の途中で切らないことだけを確認しています。主担当は該当行を読み直していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #25 でマージ。確認メッセージの引数が約 1000 バイトを超える場合は、先頭と末尾を残して中間を省き、省いたバイト数を示す (文字の途中では切らない)。テスト internal/tools/confirm_clip_test.go を追加。docs/ja・docs/en の reference.md に、省略された中間は確認の画面では見えない限界を明記した。検証済 (自動テスト、CI: ubuntu-latest・windows-latest・macos-latest)。

### 影響範囲とリスク

- **影響対象**: `internal/tools/policy.go` の確認メッセージの生成、`--confirm` を使う運用
- **放置した場合のリスク**: 利用者が、見えていない部分を含むコマンドを承認します。

### 推奨される対応策

- **恒久対応案**: 切り詰める場合は、先頭と末尾の両方を残し、省略した文字数を示します。または、上限を超える引数を持つ呼び出しを確認の対象として明示し、全体を確認できる手段を用意します。
- **参考情報**: `internal/tools/policy.go:88-91`

## BL-019 クライアント側コマンドの入力検査と自己再実行

### 概要と問題点

- **現状の事象**: 次の 2 点があります。1 つ目は、`remote-hands connect` が、`CONNECT` の行を書く前に、HOST の CR・LF・空白を拒否しないことです (`internal/routeproxy/routeproxy.go:191`、`:319`)。2 つ目は、ssh のラッパーが、自身と同じファイルだけを飛ばすことです (`internal/sshpass/ssh.go:56-65`)。リンクではなく複製したラッパーが PATH の別々のディレクトリに 2 つあると、互いを実行し続けます。
- **本来あるべき姿**: `connect` は、不正な HOST を要求の送信前に拒否します。ラッパーは、別の場所にある自身の複製も実行の対象から外します。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビューで、順位付けの対象外の気付きとして報告されました。確認方法は読解です。主担当は該当行を読み直していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #29 でマージ。connect の HOST に空白と制御文字があればエラーにする。ssh・scp のラッパーは、自身かどうかを、同じファイルかどうかに加えて、内容の識別子 (コピー) でも判定し、環境変数 REMOTE_HANDS_WRAPPER_DEPTH で再帰の深さを 3 に制限する。設計の「--version の応答」による判定は、ラッパー自身が --version を転送して再帰するため採用せず、識別子の走査にした。テスト internal/routeproxy/dest_host_test.go、internal/sshpass/wrapper_self_test.go を追加。docs/ja・docs/en の ssh-proxy.md と ssh-password.md に記載。検証済 (自動テスト、CI: ubuntu-latest・windows-latest・macos-latest)。

### 影響範囲とリスク

- **影響対象**: `internal/routeproxy/routeproxy.go`、`internal/sshpass/ssh.go`
- **放置した場合のリスク**: `%h` に細工した値が入ると、プロキシへの要求に余分なヘッダーを入れられます。ラッパーの複製を 2 か所に置くと、`ssh` が終わらず、プロセスが増え続けます。

### 推奨される対応策

- **恒久対応案**: `connect` は、HOST に制御文字と空白がないことを検査します。ラッパーは、候補が remote-hands 自身かどうかを、ファイルの同一性だけでなく内容 (埋め込みの識別や `--version` の応答) でも判定し、再帰の深さを環境変数で制限します。
- **参考情報**: `internal/routeproxy/routeproxy.go:191`、`:319`、`internal/sshpass/ssh.go:56-65`

## BL-020 Linux でプロセス グループに残ったプロセスが切断後も残る

### 概要と問題点

- **現状の事象**: Linux では、子プロセスを新しいプロセス グループで起動し、グループ全体への `SIGKILL` を `cmd.Cancel` にだけ設定しています (`internal/proc/proc_unix.go:28-32`)。`os/exec` は、コマンドの終了を待っている間にコンテキストが完了した場合にだけ `Cancel` を呼びます。そのため、グループの先頭 (シェル) が先に終了すると、同じグループに残ったプロセスを終了させる経路がありません。`jobs.Stop` は `j.cancel()` と待機だけで、`cmd.Wait` が戻った後は何もしません (`internal/jobs/jobs.go:439-445`)。`StopAll` は `Stop` を呼ぶだけです (`jobs.go:285-295`)。`proc.Run` は、`WaitDelay` (2[s]) の後、グループに触れずに戻ります (`internal/proc/proc.go:99`、`:164`)。`PDEATHSIG` は直接の子だけを対象にします (`internal/proc/deathsig_linux.go:5-6`)。`exec_run command="nohup ./server >/dev/null 2>&1 &"` や `job_start command="./worker & echo started"` では、`sh` が終了した後もバックグラウンドのプロセスが残り、`job_stop` (ジョブは終了済み)、`StopAll`、`remote-hands` の終了のいずれでも終了しません。Windows は、Job Object により対象外です。
- **本来あるべき姿**: `README.md:86` と `docs/ja/user-guide.md:100` が述べるとおり、接続が切れると、起動したコマンドとジョブを子孫ごと終了します。`docs/ja/reference.md:1779` が挙げる例外は、`setsid` などで別のグループやセッションへ離脱したプロセスだけです。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビュー。確認方法は読解 (未実行) です。`proc_unix.go:28-32` と `jobs.go:285-295`、`:439-445` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/proc/proc_unix.go`、`internal/proc/proc.go`、`internal/jobs/jobs.go`、Linux の接続先での `exec_run`・`job_start`
- **放置した場合のリスク**: SSH の切断後も、接続先にプロセスが残ります。「常駐プロセスを接続先に残さない」という製品の約束と、それを前提にした運用 (閉鎖環境への持ち込みの承認など) に反します。

### 推奨される対応策

- **恒久対応案**: 起動時に `PR_SET_CHILD_SUBREAPER` を設定し、終了時に残っている子をすべて終了させます (`setsid` やデーモン化したものも捕まえられます)。または、起動したプロセス グループの ID をすべて記録し、`StopAll` でグループへ `SIGKILL` を送ります。PTY ジョブは、先頭のグループだけでなくセッション ID で終了させます。先頭の終了後に残るバックグラウンド プロセスと孫プロセスのテストを追加します (`internal/proc/exit_test.go:56` は、終了させた親の直接の子だけを確認しています)。
- **参考情報**: `internal/proc/proc_unix.go:24-33`、`internal/proc/deathsig_linux.go`、`internal/jobs/jobs.go:285-295`、`:439-445`、`docs/ja/reference.md:1779-1780`

## BL-021 一般ユーザーの sudo 実行をタイムアウトで止められない可能性

### 概要と問題点

- **現状の事象**: `exec_sudo` (`internal/tools/system.go:51-78`) と、管理ツールの `sudo: true` (`internal/tools/admin_host.go:23-34`) は、`sudo ...` を `proc.Run` で起動します。終了の手段は、権限のないサーバーからの `syscall.Kill(-pid, SIGKILL)` だけです (`internal/proc/proc_unix.go:30-32`)。sudo は自身を完全に root にするため、呼び出した利用者はシグナルを送れず、グループへの kill は `EPERM` で失敗すると考えられます。その場合、`os/exec` は `WaitDelay` の後にパイプを閉じますが、`Process.Wait` はコマンドが自分で終わるまで待ち続け、呼び出しがタイムアウトを超えて止まります。また、カーネルは setuid のバイナリの実行時に `PDEATHSIG` を解除するため、`remote-hands` が終了または切断しても、コマンドが残ると考えられます (`docs/ja/user-guide.md:100` に反します)。sudo の `use_pty` が有効だと、コマンドは別のセッションに入り、root であってもグループへの kill が届きません。
- **本来あるべき姿**: sudo で起動したコマンドも、タイムアウト、キャンセル、切断で終了します。終了できない場合は、止まらずに、その旨を結果で返します。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビュー。確認方法は推定です。Linux の環境がなく、実行していません。既存のテストは `internal/server/sudo_test.go` のパスワードのテストだけです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。先に再現の確認が必要です。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `exec_sudo`、`svc_control`・`proc_kill`・`log_query` の `sudo: true`、`internal/proc/proc_unix.go`
- **放置した場合のリスク**: 長時間の sudo コマンドで、ツールの呼び出しが戻らなくなります。切断後に root のプロセスが残ります。

### 推奨される対応策

- **恒久対応案**: CI (パスワードなしの sudo がある) で、`exec_sudo` と `timeout_sec` の組み合わせをテストします。再現した場合は、`EPERM` のときに `sudo -n kill -KILL -- -<pgid>` へ切り替え、止められない場合は待ち続けずに「終了できなかった」という結果を返し、制限を文書に記載します。
- **参考情報**: `internal/tools/system.go:51-83`、`internal/tools/admin_host.go:22-34`、`internal/proc/proc_unix.go:30-32`、`internal/proc/deathsig_linux.go`

## BL-022 切断時の後始末がシグナルで省かれうる

### 概要と問題点

- **現状の事象**: 接続先の `run` は、`signal.NotifyContext(..., os.Interrupt, syscall.SIGTERM)` だけを設定し (`cmd/remote-hands/main.go:238`)、`SIGPIPE` と `SIGHUP` を扱いません。後始末は、すべて `run` の `defer` です (`main.go:236-278`)。sshd がセッションを落とすと、標準出力と標準エラーは壊れたパイプになります。Go では、`SIGPIPE` を扱っていない状態でファイル記述子 1 または 2 への書き込みが壊れたパイプに当たると、プロセスが終了します。そのため、遅れた進捗通知、チャネルのフレーム (プロキシや転送の通信)、`log.Printf` が、`defer` の後始末 (グループの kill、プロキシの URL ファイル、remote-dns と環境取り込みのディレクトリ) を飛ばす可能性があります。その場合に残るのは、直接の子に対する `PDEATHSIG` だけです。端末付きのセッションでの `SIGHUP` も同じです。また、`StopAll` はジョブを 1 つずつ `Stop` し、キャンセルと待機を順番に行います (`internal/jobs/jobs.go:292-294`)。Windows で PTY ジョブが複数あると、1 つあたり約 3[s] の読み切りの分だけ、後ろのジョブの終了が遅れます。
- **本来あるべき姿**: どのような切断でも、後始末が実行されます。複数のジョブは、同時に終了が始まります。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビュー。ハンドラーがないことと、逐次のループは読解で確認しました。`SIGPIPE` による競合は再現しておらず、推定です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `cmd/remote-hands/main.go` の `run`、`internal/jobs/jobs.go` の `StopAll`
- **放置した場合のリスク**: 切断のタイミングにより、一時ファイル、待ち受け、子プロセスが接続先に残ります。BL-020 と重なると、残留の範囲が広がります。

### 推奨される対応策

- **恒久対応案**: Unix で `signal.Ignore(syscall.SIGPIPE)` を呼び、`NotifyContext` に `SIGHUP` を加えます。`StopAll` は、全ジョブを先にキャンセルしてから、共通の期限で 1 回だけ待ちます。
- **参考情報**: `cmd/remote-hands/main.go:228-291`、`internal/jobs/jobs.go:285-295`

## BL-023 制御用キューの満杯でセッション全体が終了する

### 概要と問題点

- **現状の事象**: チャネルの優先キュー `high` は 32 枠です (`internal/channel/channel.go:70`)。`emit` は、キューが満杯のときに待たずに `control queue full` のエラーを返します (`channel.go:225-235`)。`streamConn.Close` は、`close` の `emit` が失敗すると `mux.Close()` を呼び、セッション全体を閉じます (`internal/channel/stream.go:292-299`)。同じ形の処理が、`stream.go:69-71`、`internal/channel/listen.go:80-82`、`channel.go:341`、`:349`、`listen.go:22-31` にあります。ストリームの上限は 64 で、受信中の各ストリームは、MCP のメッセージと同じキューに `window` フレームを積みます。
- **本来あるべき姿**: `close`、`open_result`、`unlisten`、`listen_result` は、キューの混雑で失われず、混雑を理由にセッションを終了しません。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は実行です。48 本のストリームで受信し、書き込みを 1 メッセージあたり 20[ms] 遅らせた状態 (飽和した上り回線の代用) で、最初の `conn.Close()` が `control queue full` を返し、セッションが終了しました (3 回中 3 回)。`channel.go:225-235` と `stream.go:292-299` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/channel/channel.go`、`stream.go`、`listen.go`。ポート転送、SOCKS5、クライアント経由 HTTP プロキシ、remote-dns を使うセッション
- **放置した場合のリスク**: SOCKS5 越しのブラウザーが数十の接続を開く場合や、プロキシ越しの `npm install` と、アップロードやファイル転送が重なる場合に、MCP のセッションごと切断されます。code-server や VS Code の作業中に起きると、作業が中断します。

### 推奨される対応策

- **恒久対応案**: これらの制御フレームでは、キューの満杯を致命的として扱いません。書き込み側が順に送る保留リストを設けます (件数は、ストリームの上限と転送の上限の和で自然に制限されます)。または、制御フレーム用の枠を予約します。キューに負荷をかけた状態で閉じる回帰テストを追加します。
- **参考情報**: `internal/channel/channel.go:70`、`:225-235`、`:341`、`:349`、`internal/channel/stream.go:69-71`、`:292-299`、`internal/channel/listen.go:22-31`、`:80-82`

## BL-024 相手の close で書き込み待ちが解除されずストリーム枠が減る

### 概要と問題点

- **現状の事象**: `handleClose` は、`peerClosed` と `receivedEOF` を立てるだけで、`stop()` を呼びません (`internal/channel/stream.go:398-411`)。`transmit` は、もう戻らないクレジットを待ちます (`stream.go:200-207`)。`Write` が待つのは、期限、応答、クローズだけです (`stream.go:240-266`)。ポート転送の中継は、アイドルの制限も残存時間もない `Relay` です (`internal/forward/spec.go:212`)。ローカル転送で開発サーバーから大きなファイルを取得中にクライアントが中断すると、bridge は `close` を送りますが、接続先の中継はサーバーからストリームへの複写を続け、最大 64[KiB] のクレジットを使い切った後、永久に止まります。ストリームの枠、サーバー側のソケット、ゴルーチンは、セッションが終わるまで残ります。この中断が 64 回起きると、セッションの全機能が `limit` になります (ストリームの上限は共有です)。プロキシのトンネルは残存時間 5[s] で打ち切られるため、対象はローカル転送、リモート転送、SOCKS5 です。同じ原因で、中断は相手側に正常な EOF と FIN として届くため、長さを閉じることで示す転送が、途中で切れても完了したように見えます。
- **本来あるべき姿**: 相手が閉じたストリームは、受信済みのデータを読み切った後に解体され、保留中と以後の書き込みはすぐに失敗し、読み取りは EOF ではなくエラーを返します。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は実行です。中断の 5[s] 後も中継が動いており、`target.Active()==1` でした。EOF として届く点は読解です。`stream.go:398-411` は再読済みです。コメントによると、書き込み側を閉じない理由は、HTTP のトランスポートがバッファ済みの応答を読み切る前に読み取りを中止するのを避けるためです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/channel/stream.go`、`internal/channel/relay.go`、`internal/forward/spec.go`。ローカル転送、リモート転送、SOCKS5
- **放置した場合のリスク**: 長いセッションで、転送の枠が減り続け、最後にすべての機能が使えなくなります。途中で切れたダウンロードを、完了と誤認します。

### 推奨される対応策

- **恒久対応案**: `close` を受けたら、バッファのデータを読み切らせた後にストリームを解体し、保留中と以後の `Write` をすぐに失敗させ、`Read` は EOF ではなくエラーを返すようにします。検証用のテストを回帰テストとして取り込みます。
- **参考情報**: `internal/channel/stream.go:200-207`、`:240-266`、`:398-411`、`internal/forward/spec.go:212`

## BL-025 リモート転送の開始をキャンセルするとセッションが終了する

### 概要と問題点

- **現状の事象**: `Listen` は、キャンセルされると、保留中の項目を削除します (`internal/channel/listen.go:51-57`、`:67-68`)。その後に届いた `listen_result` は、保留中の項目がないため `unexpected listen result` を返し (`listen.go:102-109`)、受信側のループが終了して、セッションが閉じます。`forward_open` は、ツール呼び出しのコンテキストを渡します (`internal/forward/bridge.go:436`)。エージェントが、`forward_open {direction: remote}` を、送信から 1 往復の間にキャンセルすると発生します。接続先の待ち受けは、開いたままになります。
- **本来あるべき姿**: キャンセル後に届いた結果は、無視されます。待ち受けが成功していた場合は、閉じられます。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は実行です。ログに `client channel protocol error: unexpected listen result` が出た後、セッションが閉じました。発生するのは 1 往復の間だけで、頻度は低いものの、結果は致命的です。`listen.go:40-112` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/channel/listen.go`、`internal/forward/bridge.go`、`forward_open` のリモート転送
- **放置した場合のリスク**: エージェントのキャンセル操作 1 回で、MCP のセッションが切断されます。

### 推奨される対応策

- **恒久対応案**: キャンセルした待ち受けの印を残し、遅れて届いた結果を吸収します。結果が成功であれば、`unlisten` を送ります。キャンセルのテストを追加します。
- **参考情報**: `internal/channel/listen.go:40-112`、`internal/forward/bridge.go:436`

## BL-026 ファイル転送中にストリームのデータが送られない

### 概要と問題点

- **現状の事象**: 書き込み側は、`high` が空のときだけ `data` を送ります (`internal/channel/channel.go:134-146`)。MCP のメッセージは、すべて `high` に入ります (`channel.go:198-204`)。転送の単位は 1[MiB] で、JSON にすると約 1.4[MB] になり (`internal/wire/wire.go:16`)、既定の並列数は 4 です (`internal/bridge/transfer.go:103`)。`transfer_push` や `transfer_pull` の実行中にポート転送やプロキシを使うと、1 つの単位の書き込みに往復時間の 3 分の 1 以上かかる回線 (10[Mbit/s] で 1 単位あたり約 1[s]) では、`high` が空にならず、データ フレームが送られません。受信の転送では、接続先の書き込み側で起き、転送中の応答が止まります。別の問題として、書き込みの監視は、メッセージの大きさによらず、1 メッセージあたり 30[s] でセッションを閉じます (`channel.go:147`)。およそ 370[kbit/s] を下回る回線では、1 単位の送信が 30[s] を超え、監視がセッションを閉じると考えられます。
- **本来あるべき姿**: ファイル転送と、ポート転送やプロキシの通信が、同じセッションで共存します。遅い回線でも、進んでいる書き込みは打ち切られません。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。データが送られない点は実行で確認しました (合成の連続負荷)。アイドル時は 2[s] で 94[MB] を届けましたが、MCP の送信側 4 つがキューに積んだ状態では、2[s] で 0[B] でした。監視による切断は推定です。`channel.go:131-155` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/channel/channel.go` の `writer`、`internal/bridge/transfer.go`、`internal/wire/wire.go`
- **放置した場合のリスク**: 大きな転送の間、code-server や VS Code の画面が止まります。細い回線では、転送そのものでセッションが切れます。

### 推奨される対応策

- **恒久対応案**: 重み付きの送出 (優先パケット N 個、または K バイトごとにデータ フレームを 1 つ) にするか、大きな MCP のペイロードをデータの優先度で送ります。監視は、進捗に基づくか、メッセージの大きさに比例する形にします。MCP とデータの公平性のテストを追加します。
- **参考情報**: `internal/channel/channel.go:131-155`、`:198-204`、`internal/wire/wire.go:16`、`internal/bridge/transfer.go:103`

## BL-027 connecting のまま止まったセッションを停止できない

### 概要と問題点

- **現状の事象**: `session start` は、`s.done` を読む `select` (`internal/session/start.go:121-130`) より前に、`bridge.Open` で止まります (`start.go:100`)。MCP のクライアントは、`<-s.ready` で待ちます (`start.go:195-199`)。`internal/session/cmd.go:194-211` の待機のループには、期限がありません。COMMAND が MCP の `initialize` に応答しない場合 (`ssh target cat` のような誤ったリモートのパスや、入力待ちのログイン スクリプト)、`session start --detach` が止まります。エージェントのシェルは制限時間で `session start` を終了させますが、切り離された子は `connecting` のまま残ります。その後は、`session stop` が `did not stop within 30s` を報告し、新しい開始は「already running」になり、`call` と `tools` は何も表示せずに止まります。抜け出す方法は、PID を手で終了させることだけです。
- **本来あるべき姿**: 接続中のセッションも停止できます。接続には時間制限があり、`call` と `tools` は、接続中であることを示して終了します。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビュー。確認方法は実行です。応答しない接続先を使い、状態が `connecting` のままで、`stop` が失敗し、`serve` が動き続けることを確認しました。主担当は該当行を読み直していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/session/start.go`、`internal/session/cmd.go`、`remote-hands session`、`call`、`tools`
- **放置した場合のリスク**: MCP を使えないエージェントが、止まったセッションから自力で回復できません。エージェントのコマンドが時間切れを繰り返します。

### 推奨される対応策

- **恒久対応案**: `s.done` が発火したら、`bridge.Open` のコンテキストを取り消します。`--connect-timeout` を追加し (`--detach` には既定値を設定)、`call` と `tools` は、待たずに終了コード 3 と「session is connecting」で失敗させます。接続中の停止のテストを追加します。
- **参考情報**: `internal/session/start.go:100`、`:121-130`、`:195-199`、`internal/session/cmd.go:194-211`、[MCP を登録できないエージェントからの CLI での利用](../../ja/cli-without-mcp.md)

## BL-028 session start の同時実行でソケットを奪い合う

### 概要と問題点

- **現状の事象**: `session start` は、接続の試行、`os.Remove(sock)`、`net.Listen` を、ロックなしで順に行います (`internal/session/start.go:53-61`)。遅延実行の後始末 (`start.go:82-89`) は、パスの名前で削除します。同じ名前の `session start --detach` が 2 つ同時に動くと (エージェントの並列のツール呼び出し)、A が待ち受けた後に、B が A のソケット ファイルを削除して待ち受けます。A は到達不能になりますが、ssh の接続を保ち続けます。A が終わるときに、B のソケットと状態ファイルを削除します。
- **本来あるべき姿**: 同じ名前のセッションは、同時には 1 つだけ開始できます。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビュー。確認方法は推定です (コードからの推論で、実行していません)。発生する時間の幅は小さいです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/session/start.go`
- **放置した場合のリスク**: 到達できないセッションが ssh の接続を保ったまま残り、後から開始したセッションが、先のセッションの終了に巻き込まれます。

### 推奨される対応策

- **恒久対応案**: セッションの存続中、排他ロックのファイル (`NAME.lock`。`flock`、Windows は `LockFileEx`) を保持し、接続の試行・削除・待ち受けの前に取得します。
- **参考情報**: `internal/session/start.go:53-61`、`:82-89`

## BL-029 fs_read がサイズ 0 の擬似ファイルで空を返す

### 概要と問題点

- **現状の事象**: `fs_read` の行モードは、`io.NewSectionReader(f, skip, out.Size-skip)` で読み取り範囲を決めます (`internal/tools/files.go:286`)。`out.Size` は `f.Stat()` の値です (`files.go:236`)。Linux の `/proc` などの擬似ファイルは、サイズ 0 を返すため、`fs_read {path:"/proc/meminfo", line_start:1, line_numbers:true}` は、`content` が空、`eof` が `true`、`size` が 0 になります。初期化応答の案内 (`internal/tools/help.go:148`) は、`line_start` での読み取りを勧めています。バイト モードも、`files.go:364` と `:379` で `out.Size` と比べて EOF を決めるため、64[KiB] を超える `/proc` のファイルでは、続きがあるのに `eof:true` になります。
- **本来あるべき姿**: サイズを報告しないファイルも、実際の内容の終端まで読めます。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビュー。確認方法は読解 (未実行) です。`files.go:223-320` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/files.go` の `readLines`・`readTextBytes`・`readBase64`、Linux の接続先での `/proc`・`/sys` の調査
- **放置した場合のリスク**: 接続先の調査で使う機会の多い `/proc` のファイルが、案内どおりの呼び方で空に見えます。エージェントが、情報がないと誤って判断します。

### 推奨される対応策

- **恒久対応案**: 終端を `Stat` のサイズで決めず、`Read`・`ReadAt` が返す `io.EOF` で判定します (行モードは、上限のないリーダーを使います)。サイズ 0 を返すファイルのテストを追加します。
- **参考情報**: `internal/tools/files.go:236`、`:286`、`:364`、`:379`、`internal/tools/help.go:148`

## BL-030 fs_read の行モードが 1 行を丸ごとメモリに読む

### 概要と問題点

- **現状の事象**: 行モードは、`r.ReadBytes('\n')` で 1 行を丸ごと読みます (`internal/tools/files.go:306`)。読み飛ばす行も同じで、上限の判定は、読み込んだ後です (`files.go:316`)。改行のない数 [GiB] のファイル (ディスク イメージ、巨大な 1 行の JSON) に `fs_read {line_start:1}` を呼ぶと、全体を確保しようとして `remote-hands` が終了し、MCP の接続ごと失われます。また、`fsRead` は `IsDir` だけを確認し、通常ファイルかどうかを確認しません (`files.go:224-235`)。FIFO を指定すると、`os.Open` が書き手を待ち続け、ハンドラーがコンテキストを使わないため、キャンセルも効きません。
- **本来あるべき姿**: 1 行の長さにかかわらず、メモリの使用量は出力の上限の範囲に収まります。FIFO やデバイスは拒否されます。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビュー。確認方法は読解です。`files.go:223-320` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/files.go` の `fsRead`・`readLines`
- **放置した場合のリスク**: 1 回のツール呼び出しで、接続先のサーバーが終了し、起動していたジョブやポート転送も失われます。FIFO の指定で、ハンドラーが戻らなくなります。

### 推奨される対応策

- **恒久対応案**: `ReadSlice` を使い、1 行あたり `MaxOutputBytes` までだけ保持して、残りを捨てます (行番号は数え続けます)。FIFO とデバイスは、開く前に拒否します。
- **参考情報**: `internal/tools/files.go:224-235`、`:302-321`

## BL-031 件数で打ち切る出力が上限を超え、続きも読めない

### 概要と問題点

- **現状の事象**: 件数で打ち切るツールの既定値に、バイト数の上限がありません。`fs_list` は `orDefaultInt(in.MaxEntries, 1000)` (`internal/tools/files.go:152`)、`search_grep` は 200 (`internal/tools/search.go:207`)、`search_find` は 1000 (`search.go:513`)、`fs_manifest` は 2000 (`search.go:581`) です。いずれも引数の上限がなく、`clampMax` を使っていません (`internal/tools/admin.go:252` は `min(..., 2000)` を使っています)。`search_grep` の前後の行数も無制限です (`search.go:183-189`)。既定値でも、`fs_list` は 1000 件 × 約 110[B] で約 110[KiB] になり、`--max-output` の既定 (64[KiB]) を超えます。`search_grep` は、200 件 × 500[B] × (1 + 前後の行数) で、`max_matches` と `context` を大きくすると際限なく増えます。逆に、`truncated:true` のとき、`FsListInput`、`SearchFindInput`、`SearchGrepInput` に `offset` に相当する引数がなく、続きを読む手段がありません。`internal/tools/help/limits.md:3` は「File reads and searches stop at the limit and return continuation fields」としています。Windows の `reg_read` も、`ReadSubKeyNames(-1)` とすべての値を、件数とバイト数の上限なし、`truncated` なしで返します (`internal/tools/registry_windows.go:126-139`)。`reg_read key=HKCR` (または `HKLM\SOFTWARE\Classes`) は、数万件のサブキー名を返し、大きな `REG_BINARY` の値は、全体を base64 で返します。
- **本来あるべき姿**: 設計上の約束 (`docs/ja/development.md:113`) のとおり、ツールの出力は `--max-output` 程度に収まり、切り詰めた場合は明示され、続きを取得できます。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビューと、管理・ネットワーク・プロセスのレビュー。確認方法は読解です。`files.go:152`、`search.go:207`、`:513`、`:581`、`registry_windows.go:126` は再読済みです。`internal/server` には、検索と一覧の `truncated` を確認するテストがありません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/files.go` の `fs_list`、`internal/tools/search.go` の `search_grep`・`search_find`・`fs_manifest`、`internal/tools/registry_windows.go` の `reg_read`、`internal/tools/help/limits.md`
- **放置した場合のリスク**: 大きなディレクトリや検索で、エージェントのコンテキストを使い切ります。打ち切られた後の項目を調べる方法がなく、調査が行き詰まります。

### 推奨される対応策

- **恒久対応案**: 走査中に出力のバイト数を積算し、`MaxOutputBytes` で止めます。件数の引数には、`clampMax` で上限を設けます。`fs_list`、`search_find`、`search_grep` に `offset` と `next_offset` を追加します。`reg_read` は、サブキー、値、バイナリ データに上限を設け、`truncated` を返します。`internal/server` に、打ち切りと継続のテストを追加します。
- **参考情報**: `internal/tools/files.go:152`、`internal/tools/search.go:183-189`、`:207`、`:513`、`:581`、`internal/tools/registry_windows.go:126-139`、`internal/tools/help/limits.md:3`、`docs/ja/development.md:113`

## BL-032 起点がディレクトリへのリンクだと 0 件を返す

### 概要と問題点

- **現状の事象**: `filepath.WalkDir` は、起点を `Lstat` し、シンボリック リンクであれば中へ降りません。`search_grep`、`search_find`、`fs_manifest` は、`filepath.WalkDir(root, ...)` を使うため (`internal/tools/search.go:63`、`:218`、`:523`、`:584`)、`/var/www/current -> releases/42` に対する `search_grep {path:"/var/www/current"}` は、`files_scanned:0` を返し、エラーも出ません。`transfer_push` も同じです。`os.Stat` はリンクをたどって `IsDir` が真になりますが (`internal/bridge/transfer.go:266`)、`filepath.WalkDir(root)` は降りません (`transfer.go:364`)。`local_path` がディレクトリへのシンボリック リンク (Linux、macOS) またはジャンクション (Windows) のとき、出力は `transferred: 0, failed: 0, files: []` で、エラーはありません。転送が `fs_manifest` を使うため、接続先側の起点がリンクの場合も、一覧が空になる可能性があります (未確認)。
- **本来あるべき姿**: 起点がディレクトリへのリンクの場合は、実体をたどって処理します。返すパスは、引数を基準にします。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビュー (検索。読解、未実行) と、多重化チャネルと bridge のレビュー (転送)。転送は、`WalkDir` の動作を実行で確認しました。Windows のジャンクションを起点にすると、`Stat.IsDir=true` で、`WalkDir` が訪れた項目は 0 個でした (実ディレクトリでは 2 個)。コードの経路は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/search.go` の `walkFiles`、`internal/bridge/transfer.go` の `transfer_push`
- **放置した場合のリスク**: リンクで切り替える配置 (`current` など) で、検索が「該当なし」になり、エージェントが存在しないと判断します。転送は、何も送らずに成功を報告します。

### 推奨される対応策

- **恒久対応案**: `walkFiles` の冒頭で、起点がリンクであれば、`EvalSymlinks` で解決した実体を歩きます。ポリシーは、既に解決後のパスで検査しています。`transfer_push` は、`CheckRead` の後に、起点を `filepath.EvalSymlinks` で解決して歩きます。リンクの起点のテストを追加します。
- **参考情報**: `internal/tools/search.go:63`、`:218`、`:523`、`:584`、`internal/bridge/transfer.go:266`、`:364`

## BL-033 search_grep が長い行で走査を黙って打ち切る

### 概要と問題点

- **現状の事象**: `search_grep` のスキャナーは、1 行の上限が 1[MiB] です (`internal/tools/search.go:300` の `sc.Buffer(make([]byte, 64*1024), 1<<20)`)。上限を超える行に当たると、スキャンが終わり、`sc.Err()` を確認していないため (`search.go:328` のコメント)、そのファイルの残りは走査されません。10 行目に 2[MiB] の行 (圧縮済みの JavaScript、1 行の JSON) があるファイルで、5000 行目の語を検索すると、一致なしになり、`files_scanned` には計上され、警告も出ません。`docs/ja/reference.md:1123` には記載がありますが、`internal/tools/help/search.md` と出力には現れません。
- **本来あるべき姿**: 長い行があっても、ファイルの残りを走査します。走査できなかった部分がある場合は、出力に示されます。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビュー。確認方法は読解です。文書化された制限で、解除の候補です。`search.go:300` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/search.go` の grep の走査、`internal/tools/help/search.md`
- **放置した場合のリスク**: エージェントが、存在する文字列を「存在しない」と結論します。

### 推奨される対応策

- **恒久対応案**: 長すぎる行は、切り詰めて走査を続けます。少なくとも、打ち切ったファイルの件数を返すフィールドを追加し、`help/search.md` に記載します。
- **参考情報**: `internal/tools/search.go:300`、`:328`、`docs/ja/reference.md:1123`

## BL-034 fs_copy・fs_move・fs_remove がキャンセルと空き容量確認に対応しない

### 概要と問題点

- **現状の事象**: `fs_copy`、`fs_move`、`fs_remove` のハンドラーは、コンテキストを `_ context.Context` として受け取り、使いません (`internal/tools/fsops.go:62`、`:111`、`:153`)。`copyTree` (`fsops.go:214`) と `os.RemoveAll` に、コンテキストが渡りません。`checkSpace` の呼び出しは、`internal/tools/net_http.go:321` だけです。数十 [GiB] のツリーを `fs_copy` している間にクライアントがキャンセルしても、コピーは最後まで続きます。容量の足りない場所へのコピーや、ファイル システムをまたぐ `fs_move` は、途中まで書いてから失敗し、部分的なコピーが残ります。
- **本来あるべき姿**: 設計上の約束 (`docs/ja/development.md:124`、`:125`) のとおり、長時間の処理はキャンセルで止まり、大きなファイルの配置の前に空き容量を確認します。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/fsops.go`
- **放置した場合のリスク**: 取り消したはずの大きなコピーが、接続先のディスクと入出力を使い続けます。容量不足で、部分的なコピーが残ります。

### 推奨される対応策

- **恒久対応案**: `copyTree` にコンテキストを通し、開始の前に合計サイズを数えて `checkSpace` を呼びます (単一のファイルは、`Lstat` のサイズで足ります)。再帰の削除も、項目ごとにコンテキストを確認します。
- **参考情報**: `internal/tools/fsops.go:62`、`:111`、`:153`、`:214`、`internal/tools/net_http.go:321`

## BL-035 net_request_http の応答本文の扱い

### 概要と問題点

- **現状の事象**: 次の 3 点があります。1 つ目は、`readBody` が、上限まで読んだ後に、バイト数を数えるためだけに `io.Copy(io.Discard, resp.Body)` で残りを EOF まで読むことです (`internal/tools/net_http.go:263-270`)。`save_to` なしで数 [GB] の成果物を GET すると、ツールのタイムアウトまで、全体を受信して捨てます。2 つ目は、`io.ReadAll` がエラーを返すと、本文なしで戻ることです。SSE、Docker の `/events`、`logs?follow=1` などの流れ続ける応答は、「context deadline exceeded」で終わり、受信済みの内容をすべて失います。3 つ目は、`save_to` が、`resp.StatusCode` を見ずに `saveBody` を呼び (`net_http.go:164-165`)、`os.Create(path)` でその場で切り詰めることです (`net_http.go:324`)。エラーの経路 (`net_http.go:335`、`:345`) は、閉じるだけで、部分ファイルを削除しません。`save_to=/opt/app/tool.tar.gz` で 404 が返ると、正常なファイルがエラー ページに置き換わり、成功として報告されます。ダウンロードの途中の失敗では、切り詰められたファイルが残ります。
- **本来あるべき姿**: 上限を超える本文は、読まずに打ち切ります。タイムアウトの時点までの本文は返されます。`save_to` は、成功の応答だけを、一時ファイル経由で置き換えます。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビュー。確認方法は読解です。`net_http.go:100-350` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/net_http.go` の `readBody`・`saveBody`
- **放置した場合のリスク**: 既存の配置物を、エラーの応答で壊します。流れ続ける API の調査ができません。大きな応答で、帯域と時間を使い切ります。

### 推奨される対応策

- **恒久対応案**: `body_bytes` は `Content-Length` から得て、上限で読み取りを止めます (長さが不明な場合は、下限であることを示します)。タイムアウトの時点までの本文を、`timed_out` のフラグ付きで返します。`save_to` は、一時ファイルに書いてから改名し、2xx 以外の応答は、書き込まないか、明示します。2xx 以外の応答での `save_to` のテストを追加します。
- **参考情報**: `internal/tools/net_http.go:164-165`、`:256-270`、`:320-350`

## BL-036 log_query の grep が新しい側の一部しか見ない

### 概要と問題点

- **現状の事象**: `log_query` は、`grep` の指定時に、Linux では `count = min(in.Lines*20, 50000)` を `journalctl -n` に渡し (`internal/tools/admin_linux.go:229-233`)、Windows では `min(in.Lines*20, 20000)` を `/c:` に渡します (`internal/tools/admin_windows.go:292-296`)。照合は、その後に Go で行います。`truncated` (`internal/tools/admin.go:268-277`) が示すのは、出力の大きさによる切り詰めだけです。`log_query since=1d grep="Out of memory"` を既定の `lines=100` で呼ぶと、新しい側の 2000 件だけを走査します。ログの多いホストでは数分の範囲にしかならず、3 時間前のメモリ不足は `entries: []` になります。
- **本来あるべき姿**: `since` の範囲を対象に、`lines` 件の一致が得られるまで走査します。走査の上限で打ち切った場合は、そのことが分かります。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビュー。確認方法は読解です。主担当は該当行を読み直していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/admin_linux.go`、`admin_windows.go` の `log_query`
- **放置した場合のリスク**: エージェントが、起きた障害を「記録なし」と判断します。障害調査という主な用途で、誤った結論になります。

### 推奨される対応策

- **恒久対応案**: `lines` 件の一致が得られるか、`since` に達するまで、さかのぼって読みます (`journalctl` は `--cursor`、`wevtutil` は分割して取得します)。少なくとも、走査した件数 (`scanned`) と、走査の上限に達したことを示すフラグを返します。
- **参考情報**: `internal/tools/admin_linux.go:208-233`、`internal/tools/admin_windows.go:292-296`、`internal/tools/admin.go:268-277`

## BL-037 Linux の管理ツールが固定のタイムアウトで失敗と報告する

### 概要と問題点

- **現状の事象**: Linux の管理ツールは、固定の `Timeout: d.Cfg.DefaultTimeout` (既定は 60[s]) で動作し (`internal/tools/admin_host.go:30-34`)、変える引数がありません。`internal/tools/admin_linux.go:149-160` は、`res.ExitCode` だけを見て、`res.TimedOut` を確認しません。`wait_sec` は、Windows 専用です (`internal/tools/admin.go:188`)。`svc_control action=restart name=postgresql` で、停止に 90[s] かかる場合、`systemctl` は 60[s] で終了させられ、エージェントには、本文が空の `systemctl restart postgresql failed (exit -1): ` が返ります。systemd は、その間も処理を続けます。大きなジャーナルに対する `log_query` も、同じように失敗します。また、`svc_control` の操作は、`status`、`start`、`stop`、`restart`、`reload`、`enable`、`disable` だけです (`admin.go:205`)。`fs_write` でユニット ファイルを書いた後の `daemon-reload` がなく、`mask`、`unmask`、`reset-failed` もありません。Windows には、`pause` と `continue` がありません。エージェントは、`exec_sudo` へ切り替える必要があります。
- **本来あるべき姿**: 時間のかかる操作は、待ち時間を指定でき、時間切れは、失敗と区別して報告されます。ユニットの更新に必要な操作が、ツールの中で完結します。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビュー。確認方法は読解です。主担当は該当行を読み直していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/admin.go`、`admin_host.go`、`admin_linux.go`、`svc_control`、`log_query`
- **放置した場合のリスク**: 進行中の再起動を失敗と誤認し、エージェントが、重ねて操作します。exec グループを外した構成では、ユニットの更新を反映できません。

### 推奨される対応策

- **恒久対応案**: Linux でも `wait_sec` を受け付け (`--max-timeout` で制限)、時間切れを「N 秒後も実行中」と明示します。操作の一覧に、`daemon-reload` (および `mask`、`unmask`、`reset-failed`) を追加します。
- **参考情報**: `internal/tools/admin_host.go:22-34`、`internal/tools/admin_linux.go:149-160`、`internal/tools/admin.go:188`、`:205`

## BL-038 svc_control の status が読み取り専用で使えない

### 概要と問題点

- **現状の事象**: `docs/ja/reference.md:1440` は、「`--read-only` 指定時は `status` のみ使用可能」としています。しかし、`--read-only` で公開が続く破壊的なツールの一覧 `readOnlyCapable` には、`net_request_http` と `net_exchange` しかありません (`internal/tools/tools.go:69`)。`svc_control` は `destructive()` の注釈 (`internal/tools/admin.go:47`) で、`internal/server/features_test.go:39` は、読み取り専用で `"svc_control": false` であることを確認しています。そのため、ハンドラーの中の読み取り専用の分岐 (`admin.go:209-211`) は、到達しないコードです。読み取り専用の診断のセッションでは、サービスのユニットの属性、メインの PID、直近のログを取得できません (`svc_list` が返すのは、名前と状態だけです)。`--confirm destructive` の構成では、状態の問い合わせのたびに、利用者の承認が要ります。
- **本来あるべき姿**: サービスの状態の取得は、読み取り専用の操作として、`--read-only` でも使え、確認の対象にもなりません。文書とコードが一致します。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビュー。確認方法は読解です。`tools.go:68-69`、`:127` と `reference.md:1440` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/admin.go`、`internal/tools/tools.go`、`docs/ja/reference.md`・`docs/en/reference.md` の `svc_control` の節
- **放置した場合のリスク**: 文書を信じて読み取り専用で運用すると、サービスの調査ができません。

### 推奨される対応策

- **恒久対応案**: 読み取り専用の `svc_status` ツールを分けるか、`svc_control` を `readOnlyCapable` に加えます。そのうえで、文書を合わせ、到達しない分岐を削除するか、テストで確認します。
- **参考情報**: `internal/tools/tools.go:68-69`、`:127`、`internal/tools/admin.go:47`、`:209-211`、`internal/server/features_test.go:39`、`docs/ja/reference.md:1440`

## BL-039 ジョブの終了理由が分からない

### 概要と問題点

- **現状の事象**: ジョブの `Status` には、タイムアウトや強制終了を示すフィールドがありません (`internal/jobs/jobs.go:66-80`)。`exec_run` の `proc.Result` には、`timed_out` と `cancelled` があります。`Stop` は `j.signaled` を設定しません (`jobs.go:439-445`)。`job_stop` の既定の `kill` は `Stop` へ回り (`internal/tools/exec.go:464-465`)、他のシグナルは、名前を記録する `Signal` へ回ります (`jobs.go:430-434`)。`jobs.go:187-190` は `ExitError` を捨てるため、`error` も空です。`job_start timeout_sec=600` のビルドが時間切れで終了させられると、`running:false, exit_code:-1` (Windows は 1) になり、異常終了やメモリ不足による強制終了と区別できません。既定のシグナルで `job_stop` した後は、スキーマが「job_stop で最後に送ったシグナル」としている `signal` がありません。
- **本来あるべき姿**: ジョブの状態から、終了の理由 (時間切れ、利用者による停止、自然な終了) が分かります。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビュー。確認方法は読解です。`jobs.go:439-445` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/jobs/jobs.go`、`internal/tools/exec.go` の `job_read`・`job_list`・`job_stop`
- **放置した場合のリスク**: エージェントが、タイムアウトを延ばすべき場面で、原因の調査に時間を使います。

### 推奨される対応策

- **恒久対応案**: ジョブに終了の理由 (`timed_out`、`stopped`) を記録し、`Status` で公開します。kill の経路で、`signaled = "kill"` を設定します。
- **参考情報**: `internal/jobs/jobs.go:66-80`、`:187-190`、`:430-445`、`internal/tools/exec.go:464-465`

## BL-040 call の KEY=@FILE が UTF-8 でないファイルを壊す

### 概要と問題点

- **現状の事象**: `call` の `KEY=@FILE` は、ファイルの内容を、検査なしで文字列にして JSON にします (`internal/cli/args.go:93-98` の `raw, fromFile = string(b), true`)。`remote-hands call fs_write path=/tmp/logo.png content=@logo.png` や、Windows の CP932・UTF-16 のテキスト ファイルでは、不正なバイトがすべて U+FFFD になり、呼び出しは終了コード 0 で終わり、接続先のファイルが壊れます。`fs_write` には `encoding=base64` があり、`transfer_push` もあります。
- **本来あるべき姿**: UTF-8 として不正なファイルは、送信の前に、代わりの手段を示すエラーで拒否されます。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビュー。確認方法は実行です (バイト 0x89、0xFF、0xFE が U+FFFD になりました)。主担当は該当行を読み直していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/cli/args.go`、`remote-hands call`
- **放置した場合のリスク**: MCP を使えないエージェントが、エラーなしで、接続先のファイルを壊します。

### 推奨される対応策

- **恒久対応案**: 文字列型の `@FILE` が `utf8.Valid` を満たさない場合は、終了コード 2 と、案内 (`transfer_push` または `encoding=base64`) で拒否します。同じ箇所で、1 つの値を標準入力から読む `KEY=@-` を追加できます。
- **参考情報**: `internal/cli/args.go:93-98`

## BL-041 call の引数エラーの終了コードが文書と違う

### 概要と問題点

- **現状の事象**: `internal/cli/args.go:19` は、スキーマの `Required` を解析しますが、使っていません。`internal/cli/cli.go:115-126` は、`--json` のオブジェクトを、スキーマの検査なしで統合します。`docs/ja/cli-without-mcp.md:105` は、未知のキーと型の誤りを、ツールを呼ばずに拒否するとし、`:121` は、終了コード 2 が引数のエラーを表すとしています。実際には、`remote-hands call fs_read` (`path` なし)、`--json` での `{"path":5}`、`--json` での `{"bogus":1,...}` は、すべて終了コード 1 になり、サーバーの `validating "arguments": ...` の文面が出ます。`KEY=VALUE` での `bogus=1` は、終了コード 2 です。また、`--json` の数値は、`UseNumber` なしで復号されるため、9007199254740993 が ...992 になります。
- **本来あるべき姿**: 引数のエラーは、指定の方法によらず、ツールを呼ばずに終了コード 2 になります。大きな整数は、値を保ちます。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビュー。確認方法は実行です。主担当は該当行を読み直していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/cli/args.go`、`internal/cli/cli.go`、`docs/ja/cli-without-mcp.md`・`docs/en/cli-without-mcp.md`
- **放置した場合のリスク**: ラッパーのスクリプトが、「引数を直すべき」と「ツールが失敗した」を区別できません。

### 推奨される対応策

- **恒久対応案**: 統合後の引数のマップを、クライアント側で検査し (未知のキー、`required`、最上位の型)、終了コード 2 を返します。`--json` は、`UseNumber` で復号します。
- **参考情報**: `internal/cli/args.go:19`、`internal/cli/cli.go:24-30`、`:115-126`、`docs/ja/cli-without-mcp.md:105`、`:117-123`

## BL-042 ジョブの until 待ちが後方の一致を見逃す

### 概要と問題点

- **現状の事象**: `until` の待機は、50[ms] ごとに、`offset` から最大 1[MiB] を読み直して照合します (`internal/tools/exec.go:411-417`)。リングの大きさは、`--max-output` の 4 倍です (`internal/server/server.go:57`)。`--max-output` が 256[KiB] 以上だと、リングが 1[MiB] を超え、リングの後半にある一致を見逃します。
- **本来あるべき姿**: `until` は、リングに残っている出力の全体を対象に照合します。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビューで、軽微な点として報告されました。確認方法は読解です。主担当は該当行を読み直していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/exec.go` の `job_read`・`job_write` の `until`、`--max-output` を大きくした構成
- **放置した場合のリスク**: 出力の多いジョブで、待っている文字列が出ても、待機が終わらず、時間切れになります。

### 推奨される対応策

- **恒久対応案**: 読み直しの位置を、前回に照合した位置から進めます (一致の境界をまたぐ分だけ重ねます)。または、読み取りの上限を、リングの大きさに合わせます。
- **参考情報**: `internal/tools/exec.go:411-417`、`internal/server/server.go:57`

## BL-043 atomic 書き込みの所有グループと umask の扱い

### 概要と問題点

- **現状の事象**: 次の 2 点があります。1 つ目は、`keepOwner` が、`uid == os.Getuid() && gid == os.Getegid()` なら何もしないことです (`internal/tools/atomic_unix.go:19`)。setgid のディレクトリでは、一時ファイルがディレクトリのグループで作られるため、元のファイルのグループが、通知なしに変わる可能性があります。`Getuid` と `Getegid` を混ぜて使っている点もあります。2 つ目は、atomic での新規作成が `Chmod` を呼ぶため、umask が効かないことです (`internal/tools/atomic.go:50-54`)。atomic でない書き込みでは、umask が効きます。
- **本来あるべき姿**: atomic の書き込みは、元のファイルの所有者とグループを保ちます。新規作成のモードは、atomic の有無で変わりません。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビューで、軽微な点として報告されました。確認方法は読解です。主担当は該当行を読み直していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/atomic.go`、`atomic_unix.go`、`fs_write`・`fs_edit` の atomic の書き込み
- **放置した場合のリスク**: 共有ディレクトリで、ファイルのグループや権限が変わり、他の利用者やサービスが読めなくなります。

### 推奨される対応策

- **恒久対応案**: 一時ファイルの実際の所有者とグループを `Stat` で取得し、元のファイルと違う場合に `Chown` します。新規作成のモードは、umask を適用した値にそろえます。
- **参考情報**: `internal/tools/atomic.go:50-54`、`internal/tools/atomic_unix.go:19`

## BL-044 proc_kill の tree が Windows で根の PID だけを返す

### 概要と問題点

- **現状の事象**: `proc_kill` の `tree` は、Windows では、`signaled` に根の PID だけを返します (`internal/tools/admin_windows.go:38`)。Linux は、対象にしたすべての PID を返します。
- **本来あるべき姿**: 同じツールの出力は、OS によらず、同じ意味を持ちます。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビューで、範囲外の気付きとして報告されました。確認方法は読解です。主担当は該当行を読み直していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/admin_windows.go` の `proc_kill`
- **放置した場合のリスク**: エージェントが、Windows で子孫が終了したかどうかを、出力から確認できません。

### 推奨される対応策

- **恒久対応案**: Windows でも、終了させた子孫の PID を `signaled` に含めます。文書の `tree` の説明 (BL-081) と合わせて直します。
- **参考情報**: `internal/tools/admin_windows.go:31-38`、`internal/proc/proc_windows.go:88-118`

## BL-045 転送の再開と更新時刻による比較

### 概要と問題点

- **現状の事象**: 転送は、最初の単位を、常に `mode: overwrite` で位置 0 から送ります (`internal/bridge/transfer.go:402-408`)。エラーが起きると、部分ファイルを削除します (`transfer.go:415-417`、`:426`)。ファイルごとに、手元の全体のハッシュを計算し (`transfer.go:314`、`:504`)、`fs_manifest` は、接続先のツリーの全体のハッシュを計算します (`transfer.go:671-673`)。マニフェストに、更新時刻はありません (`internal/wire/wire.go:19-24`)。5[GB] のファイルの 95[%] で SSH が切れると、最初からやり直しになります。bridge は切断で終了するため、孤立した部分ファイルも残ります。変更のない 10[GB] のツリーを再び同期すると、20[GB] を読みます。小さなファイルは、1 つあたり少なくとも 3 回のツール呼び出しの往復がかかります。空のディレクトリとシンボリック リンクを送らないことは、文書化された制限です。更新時刻の保持と、余分なファイルの削除もありません。
- **本来あるべき姿**: 途中で切れた転送は、続きから再開できます。変更のないファイルは、内容を読まずに省略できます。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。機能追加であり、仕様の合意が必要です。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/transfer.go`、`internal/wire/wire.go`、`internal/tools/search.go` の `fs_manifest`、`fs_write` の `offset`
- **放置した場合のリスク**: 不安定な回線で、大きなファイル (code-server のアーカイブは約 225[MiB]) の転送が完了しません。同期のたびに、両端で全ファイルを読みます。

### 推奨される対応策

- **恒久対応案**: 失敗時に部分ファイルを残し、`fs_manifest` の SHA-256 が手元の先頭部分のハッシュと一致する場合に、続きから送ります (`fs_write` は、既に `offset` を受け付けます)。`ManifestEntry` に更新時刻を加えて保持し、サイズと更新時刻による簡易な比較を選べるようにします。
- **参考情報**: `internal/bridge/transfer.go:314`、`:402-426`、`:504`、`:671-673`、`internal/wire/wire.go:19-24`、[リファレンス](../../ja/reference.md) の「手元との転送 (bridge)」

## BL-046 読み取り後に変更されたファイルの上書き防止

### 概要と問題点

- **現状の事象**: `FsEditInput` (`internal/tools/edit.go:30-39`) と `FsWriteInput` (`internal/tools/files.go:410-422`) に、期待するハッシュや更新時刻の引数がありません。`FsReadOutput` (`files.go:209-221`) は、`mod_time` も `sha256` も返しません (`fs_edit` の出力には `sha256` があります。`edit.go:62`)。エージェントが `fs_read` した後に、ビルドや別のセッションがファイルを更新すると、`fs_write` の全体の書き換えは、黙って上書きします。`fs_edit` も、`old_string` が一致すれば、他の変更に気付きません。一般的なコーディング エージェントの編集と書き込みのツールは、読んだ後に変更されていれば失敗します。
- **本来あるべき姿**: 読み取りの時点から変更されたファイルへの書き込みを、呼び出し側が検出できます。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/files.go`、`internal/tools/edit.go`、[リファレンス](../../ja/reference.md) の `fs_read`・`fs_write`・`fs_edit`
- **放置した場合のリスク**: 接続先で並行して動く処理や利用者の変更を、エージェントが気付かずに消します。

### 推奨される対応策

- **恒久対応案**: `fs_read` の出力に `mod_time` を加えます (全体を読んだ場合は、`sha256` も加えます)。`fs_edit` と `fs_write` に、`expect_sha256` または `expect_mod_time` を追加し、不一致なら、書き込まずにエラーにします。
- **参考情報**: `internal/tools/edit.go:30-39`、`:62`、`internal/tools/files.go:209-221`、`:410-422`

## BL-047 ファイルと検索の小機能

### 概要と問題点

- **現状の事象**: エージェントが日常的に使う、次の小機能がありません。1 つ目は、末尾の読み取りです。`fs_read` の `f.ReadAt(buf, start)` は、負の `offset` をエラーにします (`internal/tools/files.go:359`)。`job_read` は、末尾の読み取りに対応しています (`internal/tools/exec.go:369-371`)。`internal/tools/help/files.md:15` は、`fs_stat` との 2 回の呼び出しを案内しています。2 つ目は、ファイル単位の除外です。除外の glob がなく、`exclude_dirs` は、既定値を置き換えます (`internal/tools/search.go:102-103`、`internal/tools/help/search.md:9`)。`*.min.js` を除外できず、`max_matches` を消費します。`exclude_dirs:["node_modules"]` と書くと、`.git` の中も検索されます。3 つ目は、`search_find` の詳細です。返すのは `paths` だけで、種別、サイズ、更新時刻がありません (`search.go:486-490`)。4 つ目は、既存ファイルのモードの変更です。`perm` は新規作成時だけで (`files.go:417`)、既存のファイルのモードを変える手段が、`fs_*` にありません。exec グループを外した構成では、スクリプトに実行権限を付けられません。
- **本来あるべき姿**: ログの末尾の確認、不要なファイルの除外、検索結果の属性の取得、実行権限の付与が、それぞれ 1 回の呼び出しでできます。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/files.go`、`internal/tools/search.go`、`internal/tools/help/files.md`、`help/search.md`
- **放置した場合のリスク**: 往復の回数とコンテキストの消費が増えます。exec グループを外した制限付きの構成の使い勝手が下がります。

### 推奨される対応策

- **恒久対応案**: `fs_read` に負の `offset` を、`search_grep` と `search_find` に除外の glob を、`search_find` に詳細の出力を、既存のファイルへの `perm` の適用 (または `fs_chmod`) を追加します。`exclude_dirs` を既定値への追加に変える場合は、互換性に注意します。BL-031 の `offset` と合わせて設計します。
- **参考情報**: `internal/tools/files.go:359`、`:417`、`internal/tools/search.go:102-103`、`:486-490`、`internal/tools/exec.go:369-371`

## BL-048 ネットワーク ツールの TLS 引数の統一と接続先の指定

### 概要と問題点

- **現状の事象**: TLS の指定が、3 つのネットワーク ツールで異なります。`clientTLS` (`ca_cert`、クライアント証明書) を使うのは、`net_request_http` だけです (`internal/tools/net_tls.go:27-54`)。`handshakeTLS` が受け取るのは、`insecure` と `ServerName: host` だけです (`net_tls.go:57-58`)。`net_exchange` が公開するのは、`tls` と `insecure` だけです (`internal/tools/net_exchange.go:28-29`)。`net_check` は、常に `insecure=true` を使い (`internal/tools/net_check.go:104`)、その後、システムのルート証明書だけで検証します (`net_tls.go:90-93`)。特定のバックエンドが `www.example.com` に対して返す証明書を確かめるために `net_check targets=["10.0.0.5:443"]` を呼ぶと、SNI に「10.0.0.5」を送り、既定の証明書と検証エラーを受け取ります。プライベート CA や相互 TLS のサービスには、`net_exchange` では `insecure` なしで到達できません。`net_request_http` に、接続先を上書きする指定がないため、名前の背後の 1 台への HTTPS には、`insecure` が要ります。STARTTLS (SMTP、IMAP、PostgreSQL) と、`net_check`・`net_exchange` の UDP もありません。
- **本来あるべき姿**: 3 つのツールが、同じ TLS の引数 (`insecure`、`ca_cert`、`client_cert`、`client_key`、`server_name`) を受け付けます。接続するアドレスと、検証する名前を、別々に指定できます。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/net_tls.go`、`net_http.go`、`net_exchange.go`、`net_check.go`
- **放置した場合のリスク**: 負荷分散の背後の個別のノードや、プライベート CA の環境の診断で、`insecure` を使うしかなく、証明書の問題を切り分けられません。

### 推奨される対応策

- **恒久対応案**: TLS の引数を、1 つの埋め込みの構造体にまとめ、1 つの関数で、3 つのツールの設定を作ります。`net_request_http` に `connect_to` を追加します。STARTTLS と UDP は、需要に応じて検討します。
- **参考情報**: `internal/tools/net_tls.go:27-58`、`:90-93`、`internal/tools/net_exchange.go:28-29`、`internal/tools/net_check.go:104`

## BL-049 転送とプロキシの接続別の情報

### 概要と問題点

- **現状の事象**: `forward_status` と `proxy_status` のイベントが持つのは、開始時の結果だけで、`Info` が持つのは、件数だけです (`internal/forward/bridge.go:22-40`、`internal/clientproxy/gateway.go:33-38`)。`Relay` は、`io.Copy` のバイト数を捨て、終了のイベントもありません (`internal/channel/relay.go:75`)。転送にはアイドルの時間制限がないため、枠が埋まったとき (BL-024)、利用者は、どの接続がアイドルか止まっているか、どれだけ開いているか、どれだけ運んだかを知る手段がありません。
- **本来あるべき姿**: 状態のツールで、開いている接続ごとの宛先、経過時間、転送量、終了の原因が分かります。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/channel/relay.go`、`internal/forward/bridge.go`、`internal/clientproxy/gateway.go`、`forward_status`、`proxy_status`
- **放置した場合のリスク**: 転送の枠の枯渇や遅延の原因を、利用者もエージェントも特定できません。

### 推奨される対応策

- **恒久対応案**: `Relay` が、方向ごとのバイト数と、終了の原因を返すようにします。終了のイベントを記録し、`Snapshot` に、開いている接続 (ID、宛先、経過時間、バイト数) を載せます。
- **参考情報**: `internal/channel/relay.go:75`、`internal/forward/bridge.go:22-40`、`internal/clientproxy/gateway.go:33-38`

## BL-050 remote-dns の診断手段

### 概要と問題点

- **現状の事象**: remote-dns は、チャネル上の機能のうち、どちらの端にも診断の手段がない、唯一の機能です。bridge 側のリゾルバーには、履歴、ログ、状態のいずれもありません (`internal/remotedns/resolver.go:20-37`)。接続先側の `internal/remotedns/target.go` は、操作ログを使いません (`internal/clientproxy/target.go:229-244` と `internal/forward/target.go:90-92` は使います)。bridge の初期化応答の案内は、DNS に触れません (`internal/bridge/bridge.go:405-423`)。接続先のプログラムが `EAI_AGAIN` を受け取っても、bridge 側のリゾルバーの時間切れ (3[s])、NXDOMAIN、ストリームの上限のどれが原因かを区別できません。唯一の手段は、接続先の標準エラーへの `REMOTE_HANDS_DNS_TRACE` です。接続先が手元のネットワークの名前を引いた記録も残りません。
- **本来あるべき姿**: 名前解決の結果と失敗の理由を、ツールと操作ログで確認できます。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/remotedns/resolver.go`、`internal/remotedns/target.go`、`internal/bridge/bridge.go`
- **放置した場合のリスク**: 閉鎖環境での CLI 型エージェントや拡張機能の通信の不調を、切り分けられません。接続先から手元のネットワークへの名前の問い合わせを、後から確認できません。

### 推奨される対応策

- **恒久対応案**: `channel.History` と `Snapshot` を使った `dns_status` ツール (名前、アドレス族、結果) と、接続先側の操作ログのイベントを追加します。
- **参考情報**: `internal/remotedns/resolver.go:20-37`、`internal/remotedns/target.go`、[接続元を使う名前解決](../../ja/remote-dns.md)

## BL-051 名前解決アダプターの接続先リゾルバーへのフォールバック

### 概要と問題点

- **現状の事象**: `LD_PRELOAD` のアダプターは、数値のアドレス、`localhost`、`AI_NUMERICHOST` だけを、本来の `getaddrinfo` へ回します (`internal/remotedns/assets/preload.c:64-68`)。`ERR NONAME` は、`EAI_NONAME` を返します (`preload.c:76`)。`--remote-dns` を指定すると、`exec_run` と `job_start` のすべての子プロセスが、接続先の `/etc/hosts` や内部の DNS だけにある名前を引けなくなります。または、手元のネットワークにある同名のホストを、黙って受け取ります。`docs/ja/remote-dns.md:318`、`:320` に、制限として記載があります。
- **本来あるべき姿**: 手元で解決できなかった名前は、接続先のリゾルバーで解決を試みます (選択式)。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は読解です。文書化された制限で、解除の候補です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/remotedns/assets/preload.c`、`--remote-dns` を指定した接続先のすべての子プロセス
- **放置した場合のリスク**: `--remote-dns` を有効にすると、接続先の内部の名前に依存するビルドやテストが失敗します。

### 推奨される対応策

- **恒久対応案**: `ERR NONAME` のときに、元の引数で `real_gai` を呼んでから失敗にします。接続先の DNS が応答しない場合に、その時間切れが加わるため、起動オプションで選べる形にします。
- **参考情報**: `internal/remotedns/assets/preload.c:64-76`、`docs/ja/remote-dns.md:317-320`

## BL-052 経路プロキシの 407 で提示された認証方式を示す

### 概要と問題点

- **現状の事象**: `remote-hands connect` は、応答のヘッダーを `debugf(2, ...)` にだけ渡し (`internal/routeproxy/routeproxy.go:335`)、407 のときは、常に「rejected the credentials of USER (407)」を出力します (`routeproxy.go:347-350`)。`docs/ja/ssh-proxy.md:207` は、原因を、誤ったユーザー名またはパスワードとしています。社内のプロキシが Negotiate や NTLM だけを提示する場合 (未対応であることは、`ssh-proxy.md:243` に記載)、利用者は「rejected the credentials」を見て、パスワードを繰り返し入力し、アカウントがロックされる可能性があります。本当の原因は、`-dd` を付けたときだけ見えます。
- **本来あるべき姿**: プロキシが Basic を提示していない場合は、提示された方式と、対応していないことを、エラーで示します。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/routeproxy/routeproxy.go`、`docs/ja/ssh-proxy.md`・`docs/en/ssh-proxy.md` のトラブルシューティングの表
- **放置した場合のリスク**: 対応していない認証方式のプロキシで、原因が分からないまま、認証の失敗を重ねます。

### 推奨される対応策

- **恒久対応案**: `readResponse` で、`Proxy-Authenticate` の方式を集めます。Basic が含まれない場合は、「proxy offers only Negotiate, NTLM; remote-hands connect supports Basic」のように報告し、トラブルシューティングの表に行を追加します。
- **参考情報**: `internal/routeproxy/routeproxy.go:335`、`:347-350`、`docs/ja/ssh-proxy.md:207`、`:243`

## BL-053 終了したセッションの理由を CLI から確認する

### 概要と問題点

- **現状の事象**: セッションが終了した後、CLI には、理由へたどる経路がありません。`NotRunningError` の文面は固定です (`internal/session/session.go:121-123`)。`State` (`session.go:48-61`) に、ログのフィールドがありません。`internal/session/cmd.go:171` は、次の開始のときに `NAME.log` を切り詰めます。`list()` (`session.go:168-176`) は、残ったソケットを黙って飛ばします。`session logs` も `session dir` もありません (`ssh-pass` には `dir` があります)。夜間に ssh が切れると、すべての `call` が、終了コード 3 と「no session ... start one with ...」になります。原因 (「remote remote-hands disconnected」や、ssh 自身のエラー) は `NAME.log` にありますが、エージェントは、OS ごとに異なるディレクトリを推測する必要があります (文書の 230 行目は、そこを見るよう案内しています)。再び開始すると、ログは消えます。
- **本来あるべき姿**: セッションが終了した理由を、CLI のコマンドで確認できます。再び開始しても、直前のログが失われません。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/session/session.go`、`internal/session/cmd.go`、`.agents/skills/remote-hands-cli/SKILL.md`、`docs/ja/cli-without-mcp.md`
- **放置した場合のリスク**: MCP を使えないエージェントが、切断の原因を把握できず、同じ失敗を繰り返します。

### 推奨される対応策

- **恒久対応案**: `session logs [--name]` (少なくとも `session dir`) を追加し、`State` にログのパスを載せます。`NAME.log` があるときは、`NotRunningError` に、ログの場所と最後の行を含めます。`session list` は、残った項目を削除するか、報告します。開始時は、直前のログを別名で残します。
- **参考情報**: `internal/session/session.go:48-61`、`:121-123`、`:168-176`、`internal/session/cmd.go:171`

## BL-054 bridge と接続先の版ずれの検出と互換性の記述

### 概要と問題点

- **現状の事象**: bridge と接続先が比べるのは、チャネルのプロトコルの版 (`const version = 1`、`internal/channel/protocol.go:16`。確認は `internal/channel/hello.go:24`) だけで、製品の版は比べません。bridge は、接続先の版を中継するだけです (`internal/bridge/bridge.go:242`、`:447-451`)。`docs/ja/port-forward.md:107` と `docs/ja/client-proxy.md:21` は、「両端の版が異なると起動時エラーになる」としており、コードより厳しい記述です。`session status` は、`version` と `remote_version` を公開していますが (`internal/session/session.go:55-56`)、文書化されていません。[運用ガイド](../../ja/operations.md) の「更新」の節 (`docs/ja/operations.md:247-253`) は、接続先のバイナリの置き換えだけを扱い、手元の bridge と、スキルの `bin/` を一緒に更新する必要があるかどうかを述べていません。`remote-hands-connect` のスキルは、bridge のバイナリを `~/.local/bin/remote-hands` へ複製することを勧めており (`SKILL.md:225`)、スキルを更新して `deploy.sh` が接続先を更新しても、複製した手元の bridge は古いままで、不一致を報告するものがありません。改名のコミット `75b5143` は、チャネルのメソッドの接頭辞を、`version` を 1 のまま変えています (`internal/channel/protocol.go:11-16`)。
- **本来あるべき姿**: bridge と接続先の版が異なる場合、利用者に分かる形で知らせます。どの組み合わせが動作するかを、文書が正確に述べます。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー、スキルのレビュー、文書のレビュー。確認方法は読解です。`protocol.go:16` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/channel/hello.go`、`internal/bridge/bridge.go`、`internal/session/session.go`、`docs/ja/port-forward.md`、`docs/ja/client-proxy.md`、`docs/ja/operations.md` と、それぞれの英語版
- **放置した場合のリスク**: 片側だけを更新した構成で、原因の分かりにくい不具合が起きます。チャネルの版を上げずに互換性のない変更を入れると、ネゴシエーションで検出されません。

### 推奨される対応策

- **恒久対応案**: bridge が、接続先の版と自身の版の違いを、初期化応答の案内か標準エラーで警告します。互換性の方針 (チャネルの版が同じなら動作する、など) を文書に書き、`port-forward.md` と `client-proxy.md` の記述を実装に合わせます。互換性のない変更では、チャネルの版を上げる規則を、開発ガイドに加えます。BL-069 の状態確認と合わせます。
- **参考情報**: `internal/channel/protocol.go:11-16`、`internal/channel/hello.go:15-62`、`internal/bridge/bridge.go:242`、`:447-451`、`internal/session/session.go:55-56`、`docs/ja/port-forward.md:107`、`docs/ja/client-proxy.md:21`、`docs/ja/operations.md:247-253`

## BL-055 転送の「存在しない」判定が英語のエラー文に依存する

### 概要と問題点

- **現状の事象**: bridge の `notExist()` は、接続先の `fs_stat` が返す英語のエラー文と照合して、存在しないことを判定します (`internal/bridge/transfer.go:666-669`)。
- **本来あるべき姿**: bridge と接続先のツールの間は、構造化された結果で、状態を伝えます。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビューで、範囲外の気付きとして報告されました。確認方法は読解です。主担当は該当行を読み直していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/transfer.go`、`internal/tools/files.go` の `fs_stat`、`internal/wire`
- **放置した場合のリスク**: エラー文の変更や、OS が返す文面の違い (Windows の日本語のメッセージなど) で、転送が、存在しない宛先を誤って扱います。

### 推奨される対応策

- **恒久対応案**: `fs_stat` が、存在しないことを示す構造化されたコードを返し、`internal/wire` で共有します。
- **参考情報**: `internal/bridge/transfer.go:666-669`

## BL-056 サブコマンドの振り分けとヘルプ・終了コードの統一

### 概要と問題点

- **現状の事象**: `cmd/remote-hands/main.go:51-99` は、7 つの独立した `if os.Args[1] == ...` で振り分け、`Main` のシグネチャが 3 種類あります。その結果、次の不統一があります (いずれも、複製のビルドで実行して確認)。`remote-hands --help` は、Go の既定の「Usage of <実行ファイルの完全なパス>:」と、サーバーのフラグだけを出力し、サブコマンドを示しません (終了コード 0)。引数なしの `remote-hands` は、サブコマンドの一覧を出力します (終了コード 2)。`remote-hands help`、`version`、打ち間違いの `sesion list` は、いずれも、一般的な使い方を終了コード 2 で出力し、「unknown command」がありません。`call --help` は、標準出力に出て、後に何も続かない「options:」で終わります (`internal/cli/cli.go:75-77`)。`call TOOL --help` は、標準エラーに、オプション付きで出ます。`call help` は、ツール名として扱われるため、`isHelp` の `"help"` の分岐 (`cli.go:224`) には到達しません。`session help` は標準出力、`session status --help` は Go の既定の使い方を標準エラーに出し、`session list --help` は「unexpected argument」で終了コード 2 です。`ssh-pass set --help` は、`"--help" is not in the form user@host` (終了コード 1) を報告し、`ssh-pass set a@b --stdin` は、オプションの順序が固定のため、使い方のエラーです (`internal/sshpass/cli.go:80`)。使い方のエラーは、`session`、`call`、`ssh-pass` では終了コード 2、`connect` と `bridge` では 1 です。「セッションなし」は、`call` では 3、`session status` では 1 です。セッションの指定は、`session ...` では `--name`、`call` と `tools` では `--session` で、`session stop --session e` は、「flag provided but not defined」で失敗します。`--version` は標準出力、`connect -V` は標準エラーです。
- **本来あるべき姿**: すべてのサブコマンドで、ヘルプの出力先、終了コード、オプション名が、1 つの規則に従います。未知のコマンドは、その旨を示します。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビュー。確認方法は実行です。`main.go:45-124` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。終了コードとオプション名の変更は、互換性に関わるため、方針の合意が必要です。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `cmd/remote-hands/main.go`、`internal/cli/cli.go`、`internal/session/cmd.go`、`internal/sshpass/cli.go`、`internal/routeproxy`、`internal/bridge`、[リファレンス](../../ja/reference.md) のサブコマンドの節、`remote-hands-cli` のスキル
- **放置した場合のリスク**: `--help` で使い方を探るエージェントや、打ち間違えた利用者が、サブコマンドごとに違う出力先と終了コードを受け取り、手がかりを得られません。サブコマンドを追加するたびに、不統一が増えます。

### 推奨される対応策

- **恒久対応案**: 表を引く 1 つの振り分け (名前、実行する関数、1 行の要約) にし、`help`、`--help`、`version`、「unknown command %q」を提供します。規則を 1 つに決めます (ヘルプは標準出力で終了コード 0、使い方のエラーは終了コード 2)。`--session` を、`--name` の別名として受け付けます。askpass と環境の書き出し役の先行判定は、順序を保ちます。
- **参考情報**: `cmd/remote-hands/main.go:45-124`、`internal/cli/cli.go:24-30`、`:75-77`、`:224`、`internal/sshpass/cli.go:80`

## BL-057 本人限定の権限処理と端末処理の集約

### 概要と問題点

- **現状の事象**: 本人だけに権限を絞る処理と、端末の処理が、3 つのパッケージに分かれ、ほぼ同じ実装が 1 組あります。`internal/ownerdir/restrict_windows.go:7-26` と `internal/sshpass/protect_windows.go:57-77` は、同じ手順 (トークン、SID、SDDL、`SetNamedSecurityInfo`) で、違いは `OICI` のフラグだけです。`internal/sshpass/store.go:16`、`:123` と `askpass.go:194` は、`ReadPasswordFile`、`PromptPassword`、`PromptLine` のためだけに、`routeproxy` を import しています。端末の判定は、`internal/session/os_unix.go:42`・`os_windows.go:28` と、`internal/routeproxy/tty_unix.go:26`・`tty_windows.go:26` の 2 か所にあります。パスワードのディレクトリは `os.MkdirAll` だけで作り (`store.go:83`)、セッションのディレクトリは `ownerdir.Ensure` を使います。
- **本来あるべき姿**: 設計上の約束の「共通部品の再利用」のとおり、権限の検査と制限、端末への問い合わせが、1 つのパッケージにまとまります。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/ownerdir`、`internal/sshpass`、`internal/routeproxy`、`internal/session`
- **放置した場合のリスク**: Windows の DACL と所有者の修正 (BL-009) を、2 か所に入れる必要があります。パスワードの保存が、HTTP プロキシのパッケージに依存し続けます。

### 推奨される対応策

- **恒久対応案**: ファイルとディレクトリの検査・制限と、端末への問い合わせを、1 つの内部パッケージへ移します (`ownerdir` を広げるか、小さなパッケージを追加します)。`session`、`sshpass`、`routeproxy` が、それを呼びます。BL-009 と BL-016 の対策を、この集約と一緒に行います。
- **参考情報**: `internal/ownerdir/restrict_windows.go:7-26`、`internal/sshpass/protect_windows.go:57-77`、`internal/sshpass/store.go:16`、`:83`、`:123`、`internal/sshpass/askpass.go:194`、`internal/session/os_unix.go:42`、`internal/routeproxy/tty_unix.go:26`

## BL-058 接続失敗の分類と同時接続制限の共通化

### 概要と問題点

- **現状の事象**: 接続の失敗の分類と、同時接続数の制限が、機能ごとに実装されています。`dialCode` と `listenCode` は、`forward` にあります (`internal/forward/spec.go:159-192`)。`clientproxy` は、すべての失敗を `CodeFailed`・「connection from bridge failed」にします (`internal/clientproxy/gateway.go:144-147`)。成功の理由は、`clientproxy` が「destination allowed」(`gateway.go:129`)、`forward` が `ReasonEstablished` です。`connection_id` は、`clientproxy` ではストリーム ID (`gateway.go:110`)、`forward` では独自のカウンター (`internal/forward/bridge.go:279-284`) です。64 クライアントの制限は、`internal/clientproxy/listener.go:14-38`、`internal/remotedns/target.go:163-173`、`internal/remotedns/stub.go:80-120` の 3 か所に別々にあり、`forward` にはありません。同じ拒否された宛先が、`forward_status` では「connection refused」、`proxy_status` では区別のない失敗になり、DNS の失敗、拒否、時間切れを区別できません。プロキシは、1 つの接続につき 2 つのイベントを記録し、`forward` は 1 つです。
- **本来あるべき姿**: `internal/channel` の共有部品 (`Describe` など) が、失敗の分類と制限を提供し、状態の出力が、機能の間でそろいます。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/channel`、`internal/forward/spec.go`、`internal/clientproxy/gateway.go`、`internal/clientproxy/listener.go`、`internal/remotedns/target.go`、`internal/remotedns/stub.go`
- **放置した場合のリスク**: プロキシの不調の原因を、状態のツールから切り分けられません。制限の値や動作を変えるときに、3 か所の修正が必要です。

### 推奨される対応策

- **恒久対応案**: `dialCode` を `channel` へ移し、`Gateway.open` で使います。制限の補助を 1 つにし、イベントの規則 (最終結果を 1 つ、同じ ID の出どころ) を共通にします。
- **参考情報**: `internal/forward/spec.go:159-192`、`internal/clientproxy/gateway.go:110`、`:129`、`:144-147`、`internal/forward/bridge.go:279-284`、`docs/ja/development.md:264`

## BL-059 bridge と接続先のオプション名の対応

### 概要と問題点

- **現状の事象**: bridge と接続先のオプション名が、語順だけ違い、意味が異なります。bridge は、`--forward-allow-local RULE`、`--forward-allow-remote RULE`、`--proxy`、`--proxy-allow-host` です (`internal/bridge/bridge.go:74-90`)。接続先は、真偽値の `--allow-forward-local`・`--allow-forward-remote`、`--client-proxy`、`--allow-host` です (`internal/config/config.go:17-27`、`docs/ja/port-forward.md:55-82`)。`--forward-allow-local` (bridge、宛先の規則) と `--allow-forward-local` (接続先、許可のスイッチ) は、語順だけが違い、取り違えると、反対側でフラグの解析エラーになります。プロキシの規則は `--proxy-allow-host` ですが、転送の規則には `-host` の接尾辞がありません。
- **本来あるべき姿**: オプション名から、どちら側の、何を指定するものかが分かります。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。オプション名の変更は、互換性に関わります。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/bridge.go`、`cmd/remote-hands/main.go`、[ポート転送](../../ja/port-forward.md)、[リファレンス](../../ja/reference.md)、`remote-hands-connect` のスキル
- **放置した場合のリスク**: 登録コマンドの組み立てで、取り違えが起きます。

### 推奨される対応策

- **恒久対応案**: 1 つの規則に従う別名 (`--proxy-allow-host` にならった `--forward-local-allow-host` など) を追加し、古い名前を、非推奨の別名として残します。
- **参考情報**: `internal/bridge/bridge.go:74-90`、`internal/config/config.go:17-27`、`docs/ja/port-forward.md:55-82`

## BL-060 復号処理と引数解釈の重複、引数名の不統一

### 概要と問題点

- **現状の事象**: 次の重複と不統一があります。1 つ目は、「自動は行ごとに `DecodeUnlessUTF8`、固定は `transform.NewReader`」という処理が、`internal/tools/files.go:287-300` と `internal/tools/search.go:333-346` に、別々に実装されていることです。2 つ目は、ファイル全体の文字コードの判定と復号が、`internal/tools/edit.go:168-186` と `search.go:417-420` に、別々に実装されていることです。3 つ目は、`files.go:433-446` が、base64 の分岐を再び実装していることです (`internal/tools/args.go:59` に `decodeData` があります)。4 つ目は、`files.go:352-357` と `:384-388` が、`clampMax` に相当する処理を、手で書いていることです。5 つ目は、引数名です。`*_encoding` は、実行系では文字コード (`internal/tools/exec.go:103-104`)、ファイル系とネットワーク系では `text` か `base64` (`files.go:199`、`internal/tools/net_http.go:34`) で、文字コードは `charset` と `body_charset` です。バイト数の上限は、`fs_read` が `length`、`job_read` とネットワーク系が `max_bytes` です。6 つ目は、`files.go:252`、`:445`、`:490` と `args.go:70` の「unknown ...」のエラーが、取りうる値を示さないことです (`search.go:192` は示します)。`fs_read` に `encoding:"shift_jis"` を渡すと、「unknown encoding」だけが返り、正しい引数 (`charset`) が分かりません。
- **本来あるべき姿**: 設計上の約束の「共通部品の再利用」と「MCP 情報のみでの自己完結」のとおり、復号と引数の解釈が共通の部品を使い、エラーが、次の操作を示します。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビュー。確認方法は読解です。`files.go:252` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。引数名の統一は、互換性に関わります。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/files.go`、`search.go`、`edit.go`、`args.go`、`exec.go`、`net_http.go`、`internal/textenc`
- **放置した場合のリスク**: 重複した箇所の片方だけを直す誤りにつながります。エージェントが、引数名を取り違えて、呼び出しをやり直します。

### 推奨される対応策

- **恒久対応案**: `textenc` に、「`Choice` でバッファの全体を復号する関数」と「行のリーダー」を置き、両方のツールから使います。エラーに、取りうる値と、`charset` への案内を入れます。引数名は、別名の受け付けで、段階的にそろえます。
- **参考情報**: `internal/tools/files.go:199`、`:252`、`:287-300`、`:352-357`、`:384-388`、`:433-446`、`:490`、`internal/tools/search.go:192`、`:333-346`、`:417-420`、`internal/tools/edit.go:168-186`、`internal/tools/args.go:59`、`:70`

## BL-061 設計規約を迂回している実装

### 概要と問題点

- **現状の事象**: 次の 2 点が、設計上の約束に合いません。1 つ目は、対応するシェルの一覧が、3 か所に書かれていることです。`internal/tools/env.go:396-409` の `validateEnvShell`、`internal/config/config.go:104-123` の `initShells`・`initShellList`、`internal/proc/proc_unix.go:14-21` と `proc_windows.go:21-37` の `switch` が、それぞれ、OS ごとのシェルの一覧とエラー文を持ちます。シェルを追加すると、3 か所の編集が必要で、ずれる可能性があります。2 つ目は、`internal/tools/processes_other.go:18` が、`exec.Command("ps", ...)` を直接呼ぶことです (規約は `docs/ja/development.md:112`)。macOS の `ps` の呼び出しには、コンテキスト、環境変数の除外、プロセス グループがありません。
- **本来あるべき姿**: シェルの一覧は 1 か所で定義され、子プロセスの起動は、すべて `proc.Command` または `proc.Run` を通ります。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビュー。確認方法は読解です。`proc_unix.go:13-22` は再読済みです。同じ報告の `reg_read` の上限は、BL-031 に含めました。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/env.go`、`internal/config/config.go`、`internal/proc/proc_unix.go`、`proc_windows.go`、`internal/tools/processes_other.go`
- **放置した場合のリスク**: シェルの追加で、検証と実行がずれます。macOS の `proc_list` が、キャンセルと `--unset-env` の対象外になります。

### 推奨される対応策

- **恒久対応案**: 一覧とエラー文を返す `proc.Shells()` を 1 つ公開し、`env.go` と `config.go` が使います。`ps` の呼び出しを、`proc.Run` に通します。
- **参考情報**: `internal/tools/env.go:396-409`、`internal/config/config.go:104-123`、`internal/proc/proc_unix.go:13-22`、`internal/proc/proc_windows.go:21-37`、`internal/tools/processes_other.go:18`、`docs/ja/development.md:112`

## BL-062 危険度の高い処理の回帰テスト不足

### 概要と問題点

- **現状の事象**: 終了処理、ポリシー、フラグ、チャネル、クライアント側の権限に、テストのない処理があります。プロセスとジョブでは、`internal/jobs/jobs_test.go` にあるのは `TestInitialStdinOrder` (と PTY のテスト 1 つ) だけで、`internal/proc/exit_test.go:56` は、終了させた親の直接の子だけを確認します。フラグでは、`cmd/remote-hands/init_test.go` が、`--init-*` のフラグだけを確認します。ポリシーでは、`internal/server/features_test.go:239-294` が、許可ホストの拒否を 1 つだけテストし (拒否されたホストへのリダイレクト、`proxy` 引数、CIDR 規則はなし)、`:296-359` に、読み取り専用の `net_exchange` のケースがありません。チャネルでは、`internal/channel/channel_test.go` に、書き込み待ちがある状態での相手の `close`、制御用キューへの負荷、MCP とデータの公平性、キャンセルされた `Listen` のテストがありません。bridge では、`internal/bridge/bridge_test.go:130-283` (`TestTransfer`、`TestLocalPolicy`、`TestTransferParallel`) が、実サーバーだけを接続先に使い、悪意のあるマニフェストやリンクの起点を使いません。規則のテストに、別表記のケースがありません。クライアント側では、Windows のセッション ディレクトリの保護に、自動の確認がありません (`internal/ownerdir/ownerdir_test.go:18-20` は、Windows では検査の前に戻り、`internal/session/session_test.go:209-211` は、`TestDirPermissions` を省きます。文書は、Windows の ACL を、手動での確認だけとしています)。OpenSSH 8.4 での前置のない問い合わせ、先行入力、余った引数、接続中の停止のテストもありません。
- **本来あるべき姿**: この文書の不具合の課題のそれぞれに、再発を検出するテストがあります。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセス、多重化チャネルと bridge、クライアント側 CLI の各レビュー。確認方法は読解です。チャネルと bridge の不具合 (BL-001、BL-015、BL-023〜BL-026、BL-032) は、30〜80 行の短いインメモリのテストで再現できました。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/jobs`、`internal/proc`、`cmd/remote-hands`、`internal/server`、`internal/channel`、`internal/bridge`、`internal/policy`、`internal/ownerdir`、`internal/session`、`internal/sshpass` のテスト
- **放置した場合のリスク**: この領域の後戻りが、CI で検出されません。

### 推奨される対応策

- **恒久対応案**: 各課題の対策と同時に、テストを追加します。優先するのは、`parseFlags` の位置引数の拒否 (BL-007)、先頭の終了後に残るプロセスと孫プロセスに対する `StopAll` と終了 (BL-020)、許可外のホストへのリダイレクトと `proxy` 引数 (BL-005)、`exec_sudo` と `timeout_sec` (BL-021。CI には、パスワードなしの sudo があります) の 4 つです。続いて、`log_query` の grep の範囲 (BL-036)、2xx 以外の応答での `save_to` (BL-035)、チャネルと bridge の再現テスト、Windows の DACL の確認 (BL-009) を追加します。
- **参考情報**: `internal/jobs/jobs_test.go`、`internal/proc/exit_test.go:56`、`cmd/remote-hands/init_test.go`、`internal/server/features_test.go:239-359`、`internal/channel/channel_test.go`、`internal/bridge/bridge_test.go:130-283`、`internal/ownerdir/ownerdir_test.go:18-20`、`internal/session/session_test.go:209-211`、`internal/routeproxy/perm_windows_test.go`

## BL-063 deploy.sh が改名の後でハッシュを照合する

### 概要と問題点

- **現状の事象**: `deploy.sh` のアップロードは、Linux では `cat > X.new && chmod 755 X.new && mv -f X.new X && sha256sum X` (`.agents/skills/remote-hands-connect/scripts/deploy.sh:80`)、Windows では `Move-Item -Force ($p + '.new') $p; (Get-FileHash $p).Hash` (`deploy.sh:82-83`) です。SHA-256 の照合は、新しいファイルが古い実行ファイルを置き換えた後です。不一致のときは、`remove_cmd` が、そのパスを削除します (`deploy.sh:111-115`)。更新中に転送が途切れると (中継が落ちても、リモートの `cat` は EOF を受け取って終了コード 0 で終わります)、切り詰められたファイルが、動作中の実行ファイルに改名で上書きされ、ハッシュが不一致になり、スクリプトがそれを削除します。経路が切れていれば、壊れたファイルが残ります。古い実行ファイルに問題がなかったにもかかわらず、登録済みの MCP のパスが使えなくなります。
- **本来あるべき姿**: 照合に通った新しいファイルだけが、既存の実行ファイルを置き換えます。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。確認方法は読解です。`deploy.sh:46-118` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #32 でマージ。deploy.sh が、期待する SHA-256 を接続先のコマンドへ渡し、.new ファイルの照合を mv・Move-Item の前に行う。不一致のときは .new だけを削除し、配置済みの実行ファイルは残す (失敗時の後始末も .new だけを消す)。途切れた転送を模したテスト tests/deploy.test.sh を追加し、cmd/remote-hands/deploy_test.go から go test で実行する。SKILL.md に記載。検証済 (自動テスト、CI: ubuntu-latest・windows-latest・macos-latest。修正前のスクリプトで失敗することも確認)。Windows (PowerShell) の分岐は同じ方針で変更したが、実機・自動テストとも未検証。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-connect/scripts/deploy.sh` (Linux と Windows の両方の経路)、接続先のバイナリの更新
- **放置した場合のリスク**: 不安定な経路での更新で、動作していた接続先のバイナリを失います。閉鎖環境では、再配置の手段が限られます。

### 推奨される対応策

- **恒久対応案**: 期待するハッシュを、リモートのコマンドへ渡し、`mv`・`Move-Item` の前に `X.new` と比べます。不一致のときは、`X.new` だけを削除します。途切れた転送を模したテストを追加します (BL-076)。
- **参考情報**: `.agents/skills/remote-hands-connect/scripts/deploy.sh:77-118`

## BL-064 .gitattributes がなく改行が保証されない

### 概要と問題点

- **現状の事象**: `.gitattributes` が、リポジトリにありません (`git check-attr -a` は、`deploy.sh` に対して何も返しません)。`.agents/skills/remote-hands-code-server/SKILL.md:84-87` は、`version.env` と `scripts/linux` を、クライアントの作業ツリーから接続先へ `transfer_push` で送ります。CI が検査するのは、ファイルのモードだけです (`.github/workflows/ci.yml:27-35`)。Git for Windows の既定の `core.autocrlf=true` でクローンすると、スキルのスクリプトが CRLF になります。Linux の接続先での `bash <kit>/scripts/linux/install.sh` は `\r` で失敗し、`source` した `version.env` は、`CODE_SERVER_VERSION` と、そこから組み立てるすべてのパスに CR を入れます。`AGENTS.md` の LF の規則は、どこでも強制されていません。この作業ツリーは `autocrlf=false` で問題がないため、開発者自身は気付きません。
- **本来あるべき姿**: クローンする環境の設定によらず、スクリプトと設定ファイルは LF です。`.cmd` と `.bat` は CRLF です。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。`.gitattributes` がないことは確認済みで、再確認もしました。CRLF による失敗そのものは推定で、実行していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: リポジトリ全体のテキスト ファイル、特に `.agents/skills/` のスクリプトと `version.env`、Windows のクライアントからスキルを使う利用者
- **放置した場合のリスク**: Windows の利用者が、既定の設定でクローンしただけで、Linux の接続先への導入が失敗します。原因が改行だと気付きにくい失敗になります。

### 推奨される対応策

- **恒久対応案**: `.gitattributes` (`* text=auto eol=lf`、`*.cmd` と `*.bat` は `eol=crlf`) を追加します。CI に、`.agents/skills` の配下の CR、BOM、ASCII 以外のバイトで失敗する検査を追加します。
- **参考情報**: `AGENTS.md` の「File encoding」、`.github/workflows/ci.yml:27-35`、`.agents/skills/remote-hands-code-server/SKILL.md:84-87`

## BL-065 pgrep のない接続先で VS Code スキルが誤判定する

### 概要と問題点

- **現状の事象**: VS Code Remote - SSH のスキルの `vscode_running` は、`pgrep ... >/dev/null 2>&1` です (`.agents/skills/remote-hands-vscode-remote-ssh/scripts/linux/common.sh:59-61`)。`cleanup.sh:12-25`、`place.sh:33`、`:71-73`、`status.sh` も、`pgrep`・`pkill` を使いますが、どのスクリプトも `require_cmd pgrep pkill` を呼びません (`require_cmd` を呼ぶのは、`authorize.sh:9` の `ssh-keygen` と、`place.sh:56` の `tar gzip sha256sum df` だけです)。`SKILL.md:50` の確認の対象は、`sshd`、`ssh-keygen`、`ldd` だけです。`docs/ja/vscode-remote-ssh.md:48` は、両方を必須としています。`openssh-server` はあるが `procps` がないコンテナーの接続先 (debian-slim、ubi-minimal) では、`cleanup.sh` が「VS Code Server processes left: 0」を出力し、サーバーが停止したものとして扱い、動作中のサーバーの `/tmp/code-*` と `vscode-*` のソケットを削除します。サーバーは、前のセッションのプロキシのトークンを持ったまま動き続けます。`place.sh --prune` は、動作中のサーバーのファイルを削除します。
- **本来あるべき姿**: 必要なコマンドがない接続先では、スクリプトが、処理の前にエラーで止まります。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。確認方法は読解です。`pgrep`・`pkill`・`require_cmd` の使用箇所は、再確認しました。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 対応済み。PR #33 でマージ。cleanup.sh・place.sh・status.sh が common.sh を読み込んだ直後に require_cmd pgrep pkill ps を実行し、無ければ command not found で失敗する。SKILL.md の手順と接続先のコマンドの一覧、docs/ja・docs/en の vscode-remote-ssh.md に procps を追加した。/proc の走査への移行 (BL-071) は行っていない。テスト tests/require.test.sh を追加し (Linux のみ)、cmd/remote-hands/vscode_skill_test.go から go test で実行する。検証済 (自動テスト、CI: ubuntu-latest)。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-vscode-remote-ssh/scripts/linux/` の `common.sh`、`cleanup.sh`、`place.sh`、`status.sh`、`SKILL.md` の手順 1.2
- **放置した場合のリスク**: 最小構成のコンテナーで、動作中の VS Code Server のファイルとソケットを消し、状態の報告も誤ります。

### 推奨される対応策

- **恒久対応案**: `cleanup.sh`、`place.sh`、`status.sh` の先頭に `require_cmd pgrep pkill ps` を追加し、`SKILL.md` の手順 1.2 の確認にも加えます。BL-071 のとおり、プロセスの検出を `/proc` の走査へ移すと、`procps` への依存をなくせます。
- **参考情報**: `.agents/skills/remote-hands-vscode-remote-ssh/scripts/linux/common.sh:38`、`:59-61`、`cleanup.sh:12-25`、`place.sh:33`、`:56`、`:71-73`、`status.sh:36`、`:50`、`:55`、`docs/ja/vscode-remote-ssh.md:48`

## BL-066 VS Code スキルが既存の VS Code Server を巻き込む

### 概要と問題点

- **現状の事象**: VS Code Remote - SSH のスキルは、`~/.vscode-server` の全体と、一時ディレクトリの `code-*`・`vscode-*` を、自分のものとして扱います。`start.sh:26` は、開始のたびに `cleanup.sh` を実行します。`cleanup.sh:12-14` は、`$HOME/.vscode-server` の配下のすべてのプロセスを終了させ、`:23-24` は、利用者の `TMPDIR` の `code-*`・`vscode-*` を削除し、`:28-31` は、`rm -rf ~/.vscode-server` を行います。`place.sh:34-45` は、他のすべての `Stable-*` と `code-*` を削除します。`SKILL.md:93` と `:125` に説明はありますが、既存の `~/.vscode-server` を確認する手順はありません。利用者が、同じアカウントで通常の Remote - SSH を既に使っている場合、`start.sh` のたびに、そのセッションと端末が終了し、`--prune` は、別の VS Code クライアントのサーバーの版を削除し、`--purge` は、拡張機能とデータを削除します。別の問題として、`TMPDIR` の掃除は、`~/.vscode-server` のプロセスだけを確認するため、`XDG_RUNTIME_DIR` が未設定のとき、同梱の code-server のスキルや、デスクトップ版の VS Code のソケットを削除する可能性があります。
- **本来あるべき姿**: スキルは、自分が配置したものだけを停止・削除します。既存の利用を検出した場合は、利用者に確認します。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。終了と削除の範囲は、読解で確認しました。code-server のソケットとの衝突は、推定です。開発ガイドは、`cleanup.sh` の範囲を広げないよう注意しています (`docs/ja/development.md:314`)。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-vscode-remote-ssh/scripts/linux/` の `start.sh`、`cleanup.sh`、`place.sh`、`SKILL.md`
- **放置した場合のリスク**: 利用者の、既存の VS Code Remote の作業と、拡張機能のデータを失わせます。

### 推奨される対応策

- **恒久対応案**: `place.sh` が、所有を示す印を書きます。`SKILL.md` の手順 1 で、既存の `~/.vscode-server` や、動作中のサーバーを検出し、利用者に確認します。`--purge` と `--prune` は、スキルが配置した版に限定します。
- **参考情報**: `.agents/skills/remote-hands-vscode-remote-ssh/scripts/linux/start.sh:26`、`cleanup.sh:12-31`、`place.sh:34-45`、`SKILL.md:93`、`:125`、`docs/ja/development.md:314`

## BL-067 取得に失敗した拡張機能が適用済みと記録される

### 概要と問題点

- **現状の事象**: `resolve_extensions.py:126-134`、`:151-155` は、ネットワークや API のエラーを、`# skipped` の行に変え、終了コード 0 で終わります。`scripts/windows/download.ps1:186-190` も同じです。`scripts/linux/install.sh:116-132` は、コメントの行を無視した後に、印のファイルを作ります。`install.sh:108-109` は、印があると、処理の全体を省きます (`install.ps1:110-149` も同様です)。`download` の間に Open VSX へ到達できないと (プロキシの未設定など)、すべてが省かれた一覧のまま配布物が作られ、`install` は「default extensions applied」を出力します。その後、取得に成功して再び導入しても、印を手で消さない限り、拡張機能は導入されません。
- **本来あるべき姿**: 取得できなかった拡張機能がある場合は、適用済みと記録されず、次の導入で再び試されます。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。確認方法は読解です。主担当は該当行を読み直していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-code-server/scripts/lib/resolve_extensions.py`、`scripts/windows/download.ps1`、`scripts/linux/install.sh`、`scripts/windows/install.ps1`
- **放置した場合のリスク**: 既定の拡張機能がない code-server が、導入済みとして残り、原因に気付きにくくなります。

### 推奨される対応策

- **恒久対応案**: 一覧に `# skipped` の行があるときは、`install` が印を作らないようにします。または、`query failed`・`download failed` による省略で、`download` を 0 以外の終了コードにします。
- **参考情報**: `.agents/skills/remote-hands-code-server/scripts/lib/resolve_extensions.py:126-134`、`:151-155`、`scripts/windows/download.ps1:186-190`、`scripts/linux/install.sh:108-132`、`scripts/windows/install.ps1:110-149`

## BL-068 code-server スキルの更新と削除の経路

### 概要と問題点

- **現状の事象**: code-server のスキルに、更新と、古い版の削除の経路がありません。導入先は `code-server-${CODE_SERVER_VERSION}` (`scripts/lib/common.sh:19`) で、`install.sh:45-70` は、新しい版を古い版の隣に導入します。削除するのは、`uninstall.sh:21` だけです。`SKILL.md:78-93` は、約 225[MiB] のアーカイブを、`<kit>/packages/` から削除しません (VS Code Remote - SSH のスキルは、`SKILL.md:80` で削除し、`place.sh --prune` もあります)。`start.sh:60-66` は、`/tmp/remote-hands-code-server-<uid>` を作ることがありますが、`uninstall.sh:24-31` は、それを削除しません。`SKILL.md:144-149` は、クライアント側の `~/.config/remote-hands-code-server/<target>/config.yaml` (パスワードを含みます) と `packages/` に触れません。`version.env` を上げた後、各接続先には、古い導入 (約 683[MiB])、`-remote-dns-v1` の複製、古いアーカイブが残り、`install` は、さらに 768[MiB] の空きを要求します。
- **本来あるべき姿**: 版の更新と、不要になったファイルの削除 (接続先とクライアントの両方) の手順が、スキルにあります。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-code-server/` の `SKILL.md`、`scripts/linux/install.sh`、`uninstall.sh`、`start.sh`、`scripts/windows/` の対応するスクリプト、[code-server の導入](../../ja/code-server.md)
- **放置した場合のリスク**: 版を上げるたびに、接続先のディスクを 1[GiB] 近く使い続けます。パスワードを含む設定が、クライアントに残ります。

### 推奨される対応策

- **恒久対応案**: `SKILL.md` に「版の更新の後」の節と、`install --prune` (または、他の版の削除) を追加します。導入の後に、配布物のアーカイブを削除します。`--purge` と `SKILL.md` の削除の手順を、一時ディレクトリのソケットのフォルダーと、クライアント側の複製まで広げます。
- **参考情報**: `.agents/skills/remote-hands-code-server/scripts/lib/common.sh:19`、`scripts/linux/install.sh:45-70`、`uninstall.sh:21-31`、`start.sh:60-66`、`SKILL.md:78-93`、`:144-149`

## BL-069 connect スキルの削除と状態確認

### 概要と問題点

- **現状の事象**: `remote-hands-connect` のスキルに、削除と状態確認のスクリプトがありません。削除は文章での説明で (`SKILL.md:290-293`)、エージェントが、OS ごとに削除のコマンドを組み立てます。`remote.sh` の上で `rm`・`Remove-Item` を即興で組み立てるため、`.new` の残りと、名前解決アダプターを見落とします。`deploy.sh:37`、`:170` は、版を `bin/VERSION` から報告し、`:162` で grep する `--version` の出力からは報告しません。版ずれの検出がないこと (`SKILL.md:225` の、手元への複製の勧め) は、BL-054 に記載しています。
- **本来あるべき姿**: 削除と状態確認が、スクリプトで、漏れなく実行できます。`deploy` の結果は、接続先の実際の版を示します。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-connect/SKILL.md`、`scripts/deploy.sh`、`scripts/remote.sh`
- **放置した場合のリスク**: 接続先に、`.new` の残りやアダプターが残ります。版の食い違いに気付かないまま、利用を続けます。

### 推奨される対応策

- **恒久対応案**: `uninstall.sh ROUTE [PATH]` と、手元の bridge、`bin/VERSION`、接続先の `--version` の値を出力して違いを示す状態確認のモードを追加します。`deploy` の結果に、接続先の実際の `--version` を出力します。
- **参考情報**: `.agents/skills/remote-hands-connect/SKILL.md:225`、`:290-293`、`scripts/deploy.sh:37`、`:162`、`:170`

## BL-070 Windows クライアントの取得処理のプロキシ設定と再試行

### 概要と問題点

- **現状の事象**: Windows のクライアントの取得処理は、プロキシの設定元が異なる 2 つの HTTP の実装を使います。`.agents/skills/remote-hands-code-server/scripts/windows/download.ps1:78-81` は、Open VSX への問い合わせに `Invoke-RestMethod` を使い、`:89`、`:173` は、アーカイブ、ハッシュ、VSIX に `System32\curl.exe` を使います。`.agents/skills/remote-hands-vscode-remote-ssh/scripts/client/fetch.ps1:45`、`:50` は、`Invoke-RestMethod`・`Invoke-WebRequest` を、再試行なしで使います。`fetch.sh:43`、`:51` は、`--retry 3` を使います。`resolve_extensions.py:12-13` は、`HTTPS_PROXY` に従うとしています。プロキシを `HTTPS_PROXY` だけに設定した Windows のクライアントでは、PowerShell 5.1 のコマンドレットがそれを無視するため、すべての拡張機能が省かれ (BL-067 により、その状態が残ります)、`fetch.ps1` は失敗します。システムのプロキシだけを設定した環境では、`curl.exe` が、アーカイブを取得できません。
- **本来あるべき姿**: 1 つのスクリプトの中の取得は、同じプロキシの設定に従い、sh と PowerShell の実装が、同じ再試行を行います。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。2 つの実装を使っていることは、読解で確認しました。プロキシの動作は推定で、実行していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-code-server/scripts/windows/download.ps1`、`.agents/skills/remote-hands-vscode-remote-ssh/scripts/client/fetch.ps1`
- **放置した場合のリスク**: プロキシのある環境の Windows のクライアントで、取得の一部だけが失敗します。

### 推奨される対応策

- **恒久対応案**: 両方のスクリプトで、すべての要求に `curl.exe` を使い、`ConvertFrom-Json` で解析します。または、コマンドレットに、`HTTPS_PROXY` から `-Proxy` を渡します。どのプロキシの設定が使われるかを、文書に記載します。
- **参考情報**: `.agents/skills/remote-hands-code-server/scripts/windows/download.ps1:78-89`、`:173`、`.agents/skills/remote-hands-vscode-remote-ssh/scripts/client/fetch.ps1:45-50`、`fetch.sh:43`、`:51`

## BL-071 スキル間で重複したヘルパーのずれ

### 概要と問題点

- **現状の事象**: 同じ補助の処理が、3 つのスキルにあり、内容がずれています。`die` と `require_cmd` は、`remote-hands-code-server/scripts/lib/common.sh:31-41` (bash、`local` を使用) と、`remote-hands-vscode-remote-ssh/scripts/linux/common.sh:33-42` (POSIX) にあります。`sha256sum` と `shasum` の切り替えは、`deploy.sh:39-45`、code-server の `common.sh:43-49`、`fetch.sh:23-29` の 3 つの複製があります。`fetch.sh` の複製は `--quiet` を加えており、BusyBox の `sha256sum` は、これを拒否します。空き容量は、`deploy.sh:68-71` と `install.sh:56-60` が、`df -Pk | tail | tr | cut` と数値の確認を使い、VS Code の `common.sh:53-57` は、確認なしの `awk NR==2` を使います。glibc のローダーの表は、`deploy.sh:130-133` と code-server の `common.sh:71-76` にあり、VS Code Remote - SSH のスキルには、スクリプトでの glibc の確認が、まったくありません。安全でないディレクトリの確認 (`ls -ldn` の解析) は、`deploy.sh:54-57` と code-server の `start.sh:60-82` にあります。動作中のプロセスの検出は、code-server の `common.sh:98-108` が、余分なツールを避けるために `/proc` を走査し、VS Code の `common.sh:59-61` は、`procps` に依存します (BL-065)。POSIX の単一引用符のエスケープは、`remote.sh:31-33` と `probe.sh:27` にあります。拡張機能の解決と、semver の範囲の処理は、`resolve_extensions.py` と `download.ps1` に、2 回実装されています。
- **本来あるべき姿**: 共通の補助は、1 つの正本があり、各スキルの複製は、正本と一致します。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。確認方法は読解です。BL-065 と BL-070 は、このずれの実例です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-connect/scripts/`、`.agents/skills/remote-hands-code-server/scripts/`、`.agents/skills/remote-hands-vscode-remote-ssh/scripts/`
- **放置した場合のリスク**: 1 つの複製の修正が、他の複製に届きません。BusyBox の接続先や、macOS のクライアントで、片方だけが失敗します。

### 推奨される対応策

- **恒久対応案**: 正本となる POSIX の補助のファイルを 1 つ決め、各スキルへ複製します (配布物は、単体で動く必要があります)。CI で、複製が一致することを確認します。VS Code のプロセスの検出を、`/proc` の走査へ移します。
- **参考情報**: `.agents/skills/remote-hands-connect/scripts/deploy.sh:39-45`、`:54-57`、`:68-71`、`:130-133`、`remote.sh:31-33`、`probe.sh:27`、`.agents/skills/remote-hands-code-server/scripts/lib/common.sh:31-49`、`:71-76`、`:98-108`、`.agents/skills/remote-hands-vscode-remote-ssh/scripts/linux/common.sh:33-61`、`scripts/client/fetch.sh:23-29`

## BL-072 版・ポート範囲・説明の重複

### 概要と問題点

- **現状の事象**: 版、ポートの範囲、説明の段落が、SKILL.md とデータのファイルに繰り返されています。`4.144.0` は、`version.env:8-9`、`:16` のほか、`remote-hands-code-server/SKILL.md:131` と、`scripts/linux/remote-dns/manifest.json:3-4`、`:7` (アーカイブの SHA の複製) に固定されています。開発ガイドの更新の手順 (`docs/ja/development.md:286-290`) は、`version.env` と文書だけを挙げています。code-server を上げると、remote-dns のモードは「unsupported code-server / VS Code version」で止まり、`SKILL.md` は、古い複製のディレクトリを指したままになります。glob の `80[0-7]?` は、code-server の `SKILL.md:51-55`、`:121` と、connect の `SKILL.md:340` に直接書かれており、範囲そのものは `version.env:10-11` にあります。「MCP なしでは、各ツールを `remote-hands call TOOL` で実行する」という段落は、code-server の `SKILL.md:10`、VS Code Remote - SSH の `SKILL.md:9`、coding-agents の `SKILL.md:10`、cli の `SKILL.md:83` にあります。プロキシの区別の段落は、connect の `SKILL.md:100-112`、code-server の `SKILL.md:43`、VS Code Remote - SSH の `SKILL.md:43`、coding-agents の `SKILL.md:16` にあります。`defaults/extensions.txt:1` は、版が「resolved during image build」としています。SKILL.md にないスクリプトのオプションは、`HSVR_SSHD_PORT`、`HSVR_SSHD`、`HSVR_PLACE_MIB` (VS Code の `common.sh:10-11`、`:21`) と、`fetch.sh` の `OUT_DIR` の引数です。ポート 2222 が使用中のとき、エージェントには、内側の sshd を移す、文書化された方法がありません。
- **本来あるべき姿**: 版とポートの範囲は 1 か所で定義され、他は、そこから導くか、一致を検査されます。スクリプトのオプションは、SKILL.md に記載されます。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/` の各 `SKILL.md`、`remote-hands-code-server/version.env`、`scripts/linux/remote-dns/manifest.json`、`defaults/extensions.txt`、`docs/ja/development.md` の code-server の版の更新の手順
- **放置した場合のリスク**: code-server の版の更新で、remote-dns の専用コピー モードが動かなくなります。説明の段落が、スキルの間でずれます。

### 推奨される対応策

- **恒久対応案**: `manifest.json` が `version.env` と一致することを確認するテストを追加します。`SKILL.md` の版の直接の記述を、`<version>` に置き換えます。`HSVR_*` の上書きを文書化します。共有する段落は、1 つのスキルに置き、他は、それを参照します。開発ガイドの更新の手順に、`manifest.json` を加えます。
- **参考情報**: `.agents/skills/remote-hands-code-server/version.env:8-16`、`SKILL.md:10`、`:43`、`:51-55`、`:121`、`:131`、`scripts/linux/remote-dns/manifest.json:3-7`、`defaults/extensions.txt:1`、`.agents/skills/remote-hands-connect/SKILL.md:100-112`、`:340`、`.agents/skills/remote-hands-vscode-remote-ssh/scripts/linux/common.sh:10-11`、`:21`、`docs/ja/development.md:286-290`

## BL-073 authorize.sh が鍵を 1 つしか保持しない

### 概要と問題点

- **現状の事象**: `authorize.sh` は、引数の 1 行で、`authorized_keys` を書き換えます (`.agents/skills/remote-hands-vscode-remote-ssh/scripts/linux/authorize.sh:4` の「replaces the registered key」、`:23-26`)。`SKILL.md:82` の見出しは、「Register the key (first time per target and VS Code machine)」で、`ssh-key.sh:28-34` は、マシンごとに別の鍵を作ります。利用者が、同じ接続先に対して 2 台目の VS Code のマシンを設定すると、手順 4.2 が、1 台目の鍵を黙って削除し、1 台目の次の接続が、`Permission denied (publickey)` で失敗します。
- **本来あるべき姿**: 複数の VS Code のマシンの鍵を、同じ接続先に登録できます。置き換えと削除は、明示した場合だけ行います。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。確認方法は読解です。`authorize.sh` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-vscode-remote-ssh/scripts/linux/authorize.sh`、`SKILL.md` の手順 4.2
- **放置した場合のリスク**: 複数のマシンから同じ接続先を使う利用者が、原因の分かりにくい認証の失敗に遭います。

### 推奨される対応策

- **恒久対応案**: 鍵の本体で重複を除いて追記し、`--replace` と `--remove` を追加し、登録されている鍵の数を出力します。
- **参考情報**: `.agents/skills/remote-hands-vscode-remote-ssh/scripts/linux/authorize.sh:4`、`:16-30`、`SKILL.md:82`、`scripts/client/ssh-key.sh:28-34`

## BL-074 PowerShell が既定シェルの Windows と macOS 接続先の扱い

### 概要と問題点

- **現状の事象**: `detect.sh:23` (`echo %OS% %PROCESSOR_ARCHITECTURE%`)、`:29-30` と、`deploy.sh:50`、`:190-195` (cmd 向けに引用した `powershell -Command "..."`) は、Windows の sshd の `DefaultShell` が PowerShell の場合に動作しません。connect の `SKILL.md:170`、`:186-187` は、利用者に `DefaultShell` の変更を依頼するよう、エージェントに指示します。`probe.sh:26-30` は、既に、PowerShell の引用に対応しています。また、`detect.sh:14-20` に `Darwin` の分岐がなく、Mac を接続先にすると、Windows の PowerShell の案内で終わります。
- **本来あるべき姿**: `DefaultShell` が cmd でも PowerShell でも、配置できます。対応していない OS は、その旨を示すエラーになります。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-connect/scripts/detect.sh`、`deploy.sh`、`SKILL.md`
- **放置した場合のリスク**: よくある Windows の OpenSSH の構成で、配置ができず、管理者による sshd の設定の変更が必要になります。Mac を指定した利用者は、Windows のシェルに関する案内を受け取ります。

### 推奨される対応策

- **恒久対応案**: Windows のコマンドを、`powershell -EncodedCommand <base64 の UTF-16LE>` で送ります (cmd でも PowerShell でも、同じように解釈されます)。`Darwin*` の分岐を追加し、macOS は bridge だけの対応であることを示します。
- **参考情報**: `.agents/skills/remote-hands-connect/scripts/detect.sh:14-30`、`deploy.sh:50`、`:190-195`、`probe.sh:26-30`、`SKILL.md:170`、`:186-187`

## BL-075 connect スキルのスクリプトの堅牢性

### 概要と問題点

- **現状の事象**: 次の 4 点があります。1 つ目は、`probe.sh:54-56` が、標準エラーを、`2>` のリダイレクトで `${TMPDIR:-/tmp}/remote-hands-probe.$$` に書くことです。名前が予測でき、共有のクライアントでは、リダイレクトがシンボリック リンクをたどります。2 つ目は、`remote.sh:83` が、後続の中継の名前を、前の中継のシェルが評価するコマンドへ、引用なしで埋め込むことと、`:96` が、最初のホストの先頭の `-` を拒否しないことです。`t;cmd` や `-oProxyCommand=...` のような経路の要素が、実行されます。3 つ目は、`deploy.sh:159` が、空白と引用符だけを拒否する一方で、パスを、`:62`、`:80`、`:89`、`:162` で、引用なしでリモートのシェルの文面に埋め込むことです。`;`、`$(...)`、`&`、`|` が通ります。4 つ目は、`deploy.sh:54-57` が、グループが書き込めるすべての親ディレクトリを拒否することです。利用者ごとのグループを使う RHEL 系のシステムでは、既存の `~/.local/bin` が、通常 775 のため、connect の `SKILL.md:96` が複数利用者のホスト向けに勧める場所が、`unsafe directory` で失敗します。この文面は、`SKILL.md:184-190` の一覧にありません。
- **本来あるべき姿**: 一時ファイルは安全に作られ、経路とパスは、検証または引用されます。正当なディレクトリは、拒否されません。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。最初の 3 点は読解、4 点目 (umask 002 の場合) は推定です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-connect/scripts/probe.sh`、`remote.sh`、`deploy.sh`、`SKILL.md`
- **放置した場合のリスク**: 利用者やエージェントが、外部から得た経路やパスをそのまま渡すと、手元または中継でコマンドが実行されます。RHEL 系で、推奨の場所への配置が失敗します。

### 推奨される対応策

- **恒久対応案**: `mktemp` を使います。中継の名前を `q` で引用し、`-` で始まる要素を拒否します。`REMOTE_PATH` を、許可する文字の集合に限定します。グループが利用者自身の主グループである、グループ書き込み可のディレクトリを受け入れるか、`chmod g-w` での対処を、文書に記載します。
- **参考情報**: `.agents/skills/remote-hands-connect/scripts/probe.sh:54-56`、`remote.sh:83`、`:96`、`deploy.sh:54-57`、`:62`、`:80`、`:89`、`:159`、`:162`、`SKILL.md:96`、`:184-190`

## BL-076 スキルのテスト不足

### 概要と問題点

- **現状の事象**: `.agents/skills/remote-hands-connect/tests/` にあるのは、`probe.test.sh` だけです。`deploy.sh`、`detect.sh`、`remote.sh` と、すべての `.ps1` を参照するテストはありません。`resolve_extensions.py` の `satisfies` (38〜65 行) と、`download.ps1` の `Test-EngineRange` (52〜76 行) のテストもありません。Windows (Node 24.12) で `node --test .agents/skills/remote-hands-code-server/tests/remote-dns.test.mjs` を実行すると、7 件中 7 件が、`scripts/linux/remote-dns/patch.mjs:29` の `TypeError: process.getuid is not a function` で失敗します。`language-packs.test.mjs` は、8 件中 8 件が成功します。`docs/ja/development.md:14` は、Windows を開発の OS として挙げ、`:284` は、プラットフォームの注記なしで、このコマンドを示しています。
- **本来あるべき姿**: 経路の解析と引用、配置の流れ、版の範囲の判定に、テストがあります。文書に載せたテストのコマンドは、挙げた開発の OS で成功するか、対象外であることを示します。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。node のテストは、実行で確認しました。その他は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-connect/tests/`、`.agents/skills/remote-hands-code-server/tests/`、`scripts/linux/remote-dns/patch.mjs`、`docs/ja/development.md`
- **放置した場合のリスク**: `remote.sh` の経路の解析と引用、`safe_dir`、候補の切り替え、`deploy.sh` の Windows 向けのアップロードのコマンドが、気付かれずに壊れます。

### 推奨される対応策

- **恒久対応案**: `probe.test.sh` と同じ形の、スタブを使う sh のテストを、`remote.sh` のコマンドの組み立てと、`deploy.sh` の流れに追加します。2 つの版の範囲の実装に、表を使うテストを追加します。`remote-dns.test.mjs` は、win32 で省きます。
- **参考情報**: `.agents/skills/remote-hands-connect/tests/probe.test.sh`、`.agents/skills/remote-hands-code-server/tests/remote-dns.test.mjs`、`language-packs.test.mjs`、`scripts/linux/remote-dns/patch.mjs:29`、`scripts/lib/resolve_extensions.py:38-65`、`scripts/windows/download.ps1:52-76`

## BL-077 CI がスキルのテストと検査を実行しない

### 概要と問題点

- **現状の事象**: `.github/workflows/ci.yml:36-60` が実行するのは、`go vet`、`go test`、Linux での `-race`、sudo のテストです。スキルのテストで実行されるのは、`cmd/remote-hands/probe_test.go:11-23` を通る `probe.test.sh` だけです。`docs/ja/development.md:284` と `:317-324` は、`node --test .../tests/*.test.mjs` と、podman での `scripts.test.sh` を、手動の手順として説明しています。`shellcheck`、PSScriptAnalyzer、`gofmt` の検査、`staticcheck`、`govulncheck` のステップは、ありません。
- **本来あるべき姿**: リポジトリにあるテストと、スクリプトの静的な検査は、プル リクエストごとに実行されます。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `.github/workflows/ci.yml`、`docs/ja/development.md`・`docs/en/development.md` の CI の節
- **放置した場合のリスク**: `patch.mjs`、`language-packs.mjs`、`place.sh`、`cleanup.sh` の変更が、既存のテストを実行せずに取り込まれます。`#!/bin/sh` のスクリプトの bash 固有の書き方や、`.ps1` の PowerShell 5.1 と互換のない書き方は、実際の接続先でしか検出されません。

### 推奨される対応策

- **恒久対応案**: ubuntu-latest に `skills` のジョブ (setup-node、`node --test`、コンテナーでの `scripts.test.sh`、`shellcheck`、`gofmt -l` の検査) を追加し、windows-latest に PSScriptAnalyzer を追加します。BL-064 の改行の検査と、BL-078 の `govulncheck` も、同じ機会に加えます。
- **参考情報**: `.github/workflows/ci.yml:27-60`、`cmd/remote-hands/probe_test.go:11-23`、`docs/ja/development.md:165-181`、`:284`、`:317-324`

## BL-078 Go ツールチェーンの固定と依存更新の仕組み

### 概要と問題点

- **現状の事象**: `go.mod:3` は `go 1.26.0` で、`toolchain` の行がありません。`ci.yml:23-25` と `release.yml:42-44` は、`go-version-file: go.mod` を使います。`.github/` にあるのは 3 つのワークフローだけで、dependabot や renovate の設定はありません。`govulncheck` のステップもありません。この開発機のツールチェーンは、go1.27.4 です。タグ付きのバイナリ (HTTP プロキシ、CONNECT、TLS を運ぶ経路を含みます) は、誰かが `go.mod` を手で編集するまで、1.26 の最初の標準ライブラリで出荷され、後のパッチ リリースを含みません。`golang.org/x/net` や go-sdk に脆弱性が見つかっても、知らせるものがありません。直接の依存の 5 つには、新しい版があります (「基準時点の状態」を参照)。
- **本来あるべき姿**: リリースは、サポートされている最新のパッチの Go でビルドされます。依存と、アクションの更新、既知の脆弱性は、自動で検出されます。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。確認方法は読解です。`setup-go` が `1.26.0` を厳密に解決することは、文書化された動作に基づく判断で、実行していません。依存の新しい版は、`go list -m -u` で確認しました。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `go.mod`、`.github/workflows/ci.yml`、`release.yml`、`.github/` の設定
- **放置した場合のリスク**: 標準ライブラリや依存の、修正済みの脆弱性を含むバイナリを、配布し続けます。

### 推奨される対応策

- **恒久対応案**: `toolchain` の行を追加するか、`check-latest` 付きの明示した `go-version` を使います。gomod と github-actions の dependabot を追加し、CI で `govulncheck` を実行します。
- **参考情報**: `go.mod:3`、`.github/workflows/ci.yml:23-25`、`.github/workflows/release.yml:42-44`

## BL-079 リリース物の検証手段と権限

### 概要と問題点

- **現状の事象**: リリースのアーカイブに、チェックサム、来歴、署名がありません。`release.yml:13-14` は、`types: [published, edited]` で起動し、`:65` は、`gh release upload ... --clobber` で上書きします。Release のノートを編集すると、両方のアーカイブが、異なるバイト列 (tar・zip のタイムスタンプ) に置き換わります。閉鎖環境の利用者は、ダウンロードを検証できません。`release.yml:19-20` は、ワークフローの単位で `contents: write` を与えており、`:45-53` の `go test` と `make release` のステップにも及びます。リポジトリのテストのコードが、Release を書き換えられるトークンを持つジョブで動きます。アクションの参照は、タグです (`actions/checkout@v7` など)。`README.md` に、チェックサムへの言及はありません。`docs/ja/development.md:235` は、既に、コード署名を検討するよう述べています。
- **本来あるべき姿**: 利用者が、ダウンロードしたアーカイブを検証できます。ビルドとテストは、書き込みの権限のないジョブで動きます。公開済みのアーカイブは、意図せず置き換わりません。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。確認方法は読解です。`release.yml` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `.github/workflows/release.yml`、`Makefile` の `release`、`README.md`、`docs/ja/development.md` のリリースの節
- **放置した場合のリスク**: 接続先でコマンドを実行できるバイナリを、検証の手段なしで配布します。Release の編集のたびに、同じタグのアーカイブの内容が変わります。

### 推奨される対応策

- **恒久対応案**: `SHA256SUMS` のアセットと、`actions/attest-build-provenance` を公開します。読み取り専用のジョブでビルドし、`contents: write` を持つ別のジョブでアップロードします。`edited` を外すか、アセットがある場合は、再ビルドを省きます。アクションは、コミットの SHA で固定します。
- **参考情報**: `.github/workflows/release.yml:12-24`、`:39-65`、`docs/ja/development.md:183-205`、`:235`

## BL-080 Makefile の前提と .gitignore

### 概要と問題点

- **現状の事象**: `Makefile` は、POSIX のシェルを前提にしています。`:3` (`CGO_ENABLED=0 go build` の環境変数の前置)、`:37-39`、`:42-43`、`:68-75`、`:86` (`mkdir -p`、`cp`、`rm -rf`、`tar`、`zip`)、`:1` (`2>/dev/null`) です。`docs/ja/development.md:10-14` が、Linux、macOS、Windows に対して挙げるのは、Go と GNU make だけです。PATH に `sh.exe` がない Windows の GNU make は、cmd.exe に切り替わり、`make build` が、環境変数の前置で失敗します。`Makefile:77-78` の `test` は、`go test ./...` で、`-race` も、スキルのテストもありません。CI が実行すべきものを、開発者が 1 つのコマンドで実行できません。`.gitignore:22-23` は `/prompts/` を無視しますが、このディレクトリは存在せず、履歴にもありません (記録は `docs/prompts/` にあります)。`.claude/` は、ローカルの除外だけで無視されています。
- **本来あるべき姿**: 開発環境の要件が、実際の前提と一致します。CI と同じ検査を、1 つのコマンドで実行できます。`.gitignore` に、使われていない項目がありません。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。`Makefile` の内容と文書は、読解で確認しました。cmd.exe での失敗は、`make` の実行を控えたため、実行していません。`.gitignore` の `/prompts/` は、再確認しました。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `Makefile`、`.gitignore`、`docs/ja/development.md`・`docs/en/development.md` の開発環境の節
- **放置した場合のリスク**: Windows の開発者が、文書どおりの環境で、ビルドできません。

### 推奨される対応策

- **恒久対応案**: 開発ガイドに、`sh` の要件 (Git for Windows または MSYS2) を記載するか、`CGO_ENABLED`・`GOOS`・`GOARCH` を、make の変数として export します。`make check` (`gofmt -l`、`vet`、`test -race`、node と sh のスキルのテスト) を追加します。`/prompts/` を削除し、`.claude/` を追加します。
- **参考情報**: `Makefile:1-3`、`:37-43`、`:68-78`、`:86`、`.gitignore:22-23`、`docs/ja/development.md:10-14`

## BL-081 Windows のプロセス終了方法の記述

### 概要と問題点

- **現状の事象**: 文書は、Windows のプロセスの終了を `taskkill /T /F` としていますが、コードは、`TerminateProcess` を直接呼び、理由もコメントに書いています (`taskkill` は WMI に依存し、標準ユーザーでは使えないため)。文書側は、`docs/ja/reference.md:1409`、`:1780` (英語版は `:1408`、`:1779`) と、`docs/ja/development.md:80` (英語版も `:80`) です。コード側は、`internal/proc/proc_windows.go:88-118`、`:133`、`internal/tools/admin_windows.go:31-35` です。`docs/ja/user-guide.md:521` と `internal/tools/help/windows.md:11` は、既に `TerminateProcess` としており、文書どうしが矛盾しています。
- **本来あるべき姿**: すべての文書が、実装のとおり、Windows API (`TerminateProcess`) による終了と、子孫の扱いを説明します。

### 経緯と見送り理由

- **摘出契機**: 文書のレビューと、管理・ネットワーク・プロセスのレビュー。確認方法は読解です。該当行は、再確認しました。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/reference.md`、`docs/en/reference.md`、`docs/ja/development.md`、`docs/en/development.md`
- **放置した場合のリスク**: 標準ユーザーでの動作や、孤立した子孫の扱いについて、利用者が、誤った前提を持ちます。

### 推奨される対応策

- **恒久対応案**: リファレンスの `proc_kill` の `tree` の説明、プロセス管理の表、開発ガイドのソース構成の記述を、実装に合わせます。BL-044 の出力の違いも、同時に整理します。
- **参考情報**: `docs/ja/reference.md:1409`、`:1780`、`docs/ja/development.md:80`、`docs/ja/user-guide.md:521`、`internal/proc/proc_windows.go:88-118`

## BL-082 操作ログの記録種別の表

### 概要と問題点

- **現状の事象**: リファレンスの操作ログの記録の表 (`docs/ja/reference.md:1821-1827`) にあるのは、`server_start`、`tool_call`、`server_stop`、`session_env_init`、`session_env_clear` だけで、`:1798` は、ログを、ツールの呼び出しだけのものとして説明しています。接続先は、ほかに 5 つの種別を書きます。`proxy_connect`、`proxy_auth_failed` (`internal/clientproxy/target.go:243`、`:77`)、`forward_connect`、`forward_listen`、`forward_unlisten` (`internal/forward/target.go:91`、`:120-133`、`:195`) です。これらが文書化されているのは、`docs/ja/client-proxy.md:129-130` と `docs/ja/port-forward.md:167` だけです。
- **本来あるべき姿**: リファレンスの表が、接続先が書くすべての記録の種別を、一覧にします。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/reference.md`・`docs/en/reference.md` の操作ログの節
- **放置した場合のリスク**: 操作ログを取り込む仕組みを作る運用者が、プロキシと転送の記録を見落とします。

### 推奨される対応策

- **恒久対応案**: 表に 5 つの種別を加え、冒頭の説明を、「ツールの呼び出しと、プロキシ・転送の通信」に直します。BL-050 で、名前解決のイベントを追加する場合は、同じ表に加えます。
- **参考情報**: `docs/ja/reference.md:1798`、`:1821-1827`、`docs/ja/client-proxy.md:129-130`、`docs/ja/port-forward.md:167`

## BL-083 session の状態 JSON のフィールド

### 概要と問題点

- **現状の事象**: `session status`、`session list`、`session start --detach` が出力する JSON のフィールドに、文書の説明がありません。コードのフィールドは、`name`、`state`、`pid`、`started`、`mode`、`confirm`、`version`、`remote_version`、`command`、`socket`、`clients`、`idle_timeout` です (`internal/session/session.go:48-61`)。文書は、「状態を JSON で出力」とだけ述べています (`docs/ja/reference.md:1679-1680`、`docs/ja/cli-without-mcp.md:58`、`:162-163`)。
- **本来あるべき姿**: 各フィールドの意味と、取りうる値が、リファレンスにあります。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/reference.md`、`docs/ja/cli-without-mcp.md` と、それぞれの英語版、`.agents/skills/remote-hands-cli/SKILL.md`
- **放置した場合のリスク**: エージェントが、`state` の値や、`version` と `remote_version` の違い (BL-054) を、利用できません。

### 推奨される対応策

- **恒久対応案**: リファレンスの `session` の節に、フィールドの表を追加します。BL-053 でログのパスを加える場合は、同じ表に載せます。
- **参考情報**: `internal/session/session.go:48-61`、`docs/ja/reference.md:1679-1680`、`docs/ja/cli-without-mcp.md:58`、`:162-163`

## BL-084 help とツール グループの説明の漏れ

### 概要と問題点

- **現状の事象**: `internal/tools/help/overview.md:13-40` (「Tools at a glance」) は、bridge のツールのうち、`transfer_push` と `transfer_pull` を載せていますが、`proxy_status`、`proxy_rules_update`、`forward_status`、`forward_open`、`forward_close` を載せていません (登録は、`internal/bridge/proxy.go:15`、`:20` と、`internal/bridge/forward.go:33`、`:40`、`:44`。転送のツールは、`help/network.md:49-59` にだけあります)。関連して、`internal/tools/tools.go:63` のグループの説明に、`env_init` と `env_clear` がありません。`docs/ja/reference.md:130` は、これらを `exec` グループとしています。
- **本来あるべき姿**: `help_get` の概要と、グループの説明が、公開されるすべてのツールを含みます。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/help/overview.md`、`internal/tools/tools.go` のグループの説明
- **放置した場合のリスク**: エージェントが、`help_get` の概要から、プロキシと転送のツールを見つけられません。

### 推奨される対応策

- **恒久対応案**: 概要に 5 つのツールを加え (bridge 経由で有効な場合の注記付き)、グループの説明に `env_init` と `env_clear` を加えます。ツールの一覧と、ヘルプの概要の一致を確認するテスト (`catalog_test.go` の拡張) を検討します。
- **参考情報**: `internal/tools/help/overview.md:13-40`、`internal/tools/help/network.md:49-59`、`internal/tools/tools.go:63`、`internal/bridge/proxy.go:15`、`:20`、`internal/bridge/forward.go:33`、`:40`、`:44`

## BL-085 開発ガイドとリファレンスの記述漏れ

### 概要と問題点

- **現状の事象**: 次の記述が、実体と一致しません。1 つ目は、ソース構成のツリー (`docs/ja/development.md:94-101`) が、4 つのスキルを挙げ、`.agents/skills/remote-hands-cli/` を省いていることです (`README.md:132`、`:333` は 5 つを挙げます)。エントリー ポイントの行 (`:41`) も、`bridge` の振り分けだけに触れますが、`cmd/remote-hands/main.go:59-99` は、`ssh`・`scp`、`ssh-pass`、`connect`、`session`、`call`、`tools` も振り分けます。2 つ目は、`docs/ja/reference.md:57` が、「`--mcp`、`bridge`、`--version` のいずれも指定しない場合に使い方を出力する」としていることです。サブコマンドは、ほかに 7 つあります (`main.go:66-99`、使い方の文面は `:107-114`)。英語版の `:57` も同じです。3 つ目は、「ツールの追加」が、注釈の補助として `readOnly()`、`destructive()`、`network()` を挙げ (`docs/ja/development.md:134`)、`additive()` (`internal/tools/tools.go:226`。`fs_mkdir` と `env_clear` が使用) がないことです。4 つ目は、CI の節 (`docs/ja/development.md:167-175`) で、起動の条件に `workflow_dispatch` (`.github/workflows/ci.yml:7`) がなく、ubuntu の行に `go test -race` (`ci.yml:47-49`) がないことです (`docs/ja/session-env.md:148` は、race の実行に言及しています)。5 つ目は、版の例に、2 つの体系があることです。`VERSION=1.0.0`、`v1.0.0` (`docs/ja/development.md:36`、`:185`、`:205`) と、実際のタグの体系の `v20261031.1.0` (`development.md:193`、`README.md:172`。実際のタグは、`v20261030.0.0` から `v20261202.0.0`) です。
- **本来あるべき姿**: 開発ガイドとリファレンスが、現在のソース構成、サブコマンド、補助の関数、CI、版の体系と一致します。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。確認方法は読解です。`development.md` と `main.go` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/development.md`、`docs/ja/reference.md` と、それぞれの英語版
- **放置した場合のリスク**: 開発者とエージェントが、文書から、構成と手順の一部を把握できません。

### 推奨される対応策

- **恒久対応案**: 5 か所を、実体に合わせて直します。版の例は、実際のタグの体系にそろえます。
- **参考情報**: `docs/ja/development.md:36`、`:41`、`:94-101`、`:134`、`:167-175`、`:185-205`、`docs/ja/reference.md:57`、`cmd/remote-hands/main.go:59-114`、`internal/tools/tools.go:226`、`.github/workflows/ci.yml:7`、`:47-49`

## BL-086 出力フィールドとサイズの記述

### 概要と問題点

- **現状の事象**: 一部の出力のフィールドが、`docs/ja` で名前を挙げられていません。`services` (`internal/tools/admin.go:155`)、`interfaces` (`internal/tools/net_system.go:74`)、`deleted` (`internal/tools/registry.go:51`。`reg_delete` は、`docs/ja/reference.md:1533-1544` に、出力の説明がありません)、`initialized_at` (`internal/tools/system.go:138`。`reference.md:1256` は、「時刻」とだけ述べます) です。JSON のタグを、`docs/ja` と突き合わせて見つけました。また、Windows の code-server のサイズが、一致しません。`docs/ja/code-server.md:232` は 611[MiB]、`.agents/skills/remote-hands-code-server/version.env:14` は、windows-amd64 に対して 632[MiB] です。
- **本来あるべき姿**: リファレンスが、各ツールの出力のフィールドを、名前で示します。同じ値は、文書とスキルで一致します。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。フィールドは読解で確認しました。サイズの違いは、別の測り方の可能性があり、推定です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/reference.md`、`docs/ja/code-server.md` と、それぞれの英語版、`.agents/skills/remote-hands-code-server/version.env`
- **放置した場合のリスク**: MCP を使えないエージェントや、結果を処理するスクリプトが、フィールド名を、文書から得られません。

### 推奨される対応策

- **恒久対応案**: 4 つのフィールドを、リファレンスに記載します。サイズは、何を測った値か (アーカイブ、展開後、必要な空き容量) を確かめて、そろえます。
- **参考情報**: `internal/tools/admin.go:155`、`internal/tools/net_system.go:74`、`internal/tools/registry.go:51`、`internal/tools/system.go:138`、`docs/ja/reference.md:1256`、`:1533-1544`、`docs/ja/code-server.md:232`

## BL-087 日本語版と英語版の差分

### 概要と問題点

- **現状の事象**: 14 組の文書は、見出しの並び、表の数、行と列の数、コード ブロックの数が一致しますが (スクリプトで確認)、次の差分があります。1 つ目は、英語版にだけある文です。`docs/en/reference.md:519` は、「For a setup script whose environment must persist … use `env_init`.」で終わりますが、`docs/ja/reference.md:519` は、その前で終わります。2 つ目は、状態の語です。`docs/ja/operations.md:136` は「この構成は検証していません」、`docs/en/operations.md:136` は「This configuration is unverified」です。3 つ目は、VS Code Remote - SSH の検証環境の箇条書きの見出しの食い違いです。日本語版の「接続先 / 手元 / クライアント」(`docs/ja/vscode-remote-ssh.md:235-237`) が、英語版では「Target / Client / VS Code」(`docs/en/vscode-remote-ssh.md:233-235`) で、英語版の「Client」はエージェントと bridge のマシン、日本語版の「クライアント」は VS Code のマシンです。4 つ目は、日本語版にだけある文です。`docs/ja/vscode-remote-ssh.md:108` の「接続先の配置は次のとおりです。」に、英語版の対応がありません (見出しの `:106` から、直接、表に進みます)。5 つ目は、`docs/ja/user-guide.md:218-219` の 2 文 (「操作ログを出力している場合は」) が、`docs/en/user-guide.md:218` では「if needed」にまとめられ、条件が弱くなっていることです。6 つ目は、README の両言語です。英語の `README.md:10` に、日本語の `:211` の括弧書きの一覧 (単一バイナリ、標準入出力の多重化ブリッジ、導入自動化スキル) がなく、英語の `:31` は「glibc name resolution」、日本語の `:232` は「Linux/glibc の名前解決 (`remote-dns`)」です。7 つ目は、`docs/README.md` の日本語の coding-agents の行 (`:48`) に、「クライアント経由プロキシによる」がないことです (英語の `:22` と `README.md:393` にはあります)。8 つ目は、英語版にだけある細部です。`docs/en/container.md:59` (`docker restart`)、`:22-23` (「directly」、「against a cluster」) です。9 つ目は、英語版の状態の語の大文字と小文字の不統一です。「(verified)」(`docs/en/client-proxy.md:51`)、「(Verified)」(`:79`)、「are Unverified」(`docs/en/user-guide.md:212`、`:551`) です。
- **本来あるべき姿**: 英語版は、正本の日本語版と、同じ内容を持ちます。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。確認方法は読解です。すべての組の、検証済みの範囲と制限の節は、全文を読み、項目ごとに一致することを確認しました。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/` と `docs/en/` の `reference.md`、`operations.md`、`vscode-remote-ssh.md`、`user-guide.md`、`container.md`、`client-proxy.md`、`README.md`、`docs/README.md`
- **放置した場合のリスク**: 英語版の読者が、正本と異なる内容や、取り違えやすい用語を受け取ります。

### 推奨される対応策

- **恒久対応案**: 9 か所を、日本語版を基準にそろえます。英語版にだけある内容で、正しいものは、日本語版に取り込んでから反映します。英語の状態の語は、`Verified`・`Unverified` に統一します。
- **参考情報**: 「現状の事象」に挙げた各行

## BL-088 切れたアンカーと全角記号

### 概要と問題点

- **現状の事象**: GitHub のスラッグの規則で、アンカーが 2 つ切れています。`docs/ja/remote-dns.md:23` と `docs/ja/coding-agents.md:109` が、`#code-server-の拡張エージェントホストへの適用` へリンクしています。見出しは、「## code-server の拡張・エージェント ホストへの適用」(`docs/ja/remote-dns.md:196`) で、スラッグは `code-server-の拡張エージェント-ホストへの適用` です。英語版のリンクは、問題ありません。また、全角の記号が 1 つあります。`docs/ja/reference.md:1013` の「コピー＆削除」です。全角の括弧とコロンは、どこにもありません。
- **本来あるべき姿**: 文書内のリンクは、すべて解決します。記号は、半角を使います。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。スラッグの計算で確認しました (別の描画の仕組みを使う場合は、推定です)。リンクと見出しの行は、再確認しました。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/remote-dns.md`、`docs/ja/coding-agents.md`、`docs/ja/reference.md`
- **放置した場合のリスク**: 専用コピー モードの節へのリンクが、ページの先頭に飛びます。

### 推奨される対応策

- **恒久対応案**: 2 つのリンクのアンカーを、`#code-server-の拡張エージェント-ホストへの適用` に直し、全角の「＆」を、「と」などに直します。リンクとアンカーを検査する仕組みを、CI に加えることを検討します。
- **参考情報**: `docs/ja/remote-dns.md:23`、`:196`、`docs/ja/coding-agents.md:109`、`docs/ja/reference.md:1013`

## BL-089 文書規約に合わない記述

### 概要と問題点

- **現状の事象**: `AGENTS.md` の「Documentation policy」に合わない記述があります。1 つ目は、検証済・未検証以外の状態の語です。`docs/ja/vscode-remote-ssh.md:247` の「一部検証済」、`:251`、`:253`、`:256` の「検証済 (制限)」、`:260` の「検証済 (WSL)」(英語版は「Partly verified」、「Verified (limitation)」)、`docs/ja/operations.md:136` の「検証していません」、`docs/ja/coding-agents.md:212` の「確認していません」です。2 つ目は、置き換えられた動作の記述です。`docs/ja/code-server.md:253` の「(旧既定の拡張機能 20 件を含む測定)」と、`:257` の「旧既定の 20 件 (144 MB) でも 3〜4 秒」です (英語版は `:253`、`:257`)。Windows の `install` の時間は、古い測定値ということになります。3 つ目は、検証済みの範囲の文面にある、時系列や、誰が何をしたかの記述です。`docs/ja/vscode-remote-ssh.md:258` の「そのあと、エージェントが SKILL.md の手順に従って…」、`docs/ja/remote-dns.md:291` の「(tester を Administrators から外した状態)」、`:177` の「(検証では … を観測)」、`docs/ja/coding-agents.md:155`、`:193`、`:212`、`docs/ja/user-guide.md:552` の「2 つの場合の結果は同じでした」、`docs/ja/cli-without-mcp.md:245` の「利用者が操作」です。4 つ目は、利用者向けの文書の中の、保守の手順や、将来の作業の記述です。`docs/ja/coding-agents.md:245-247` の「### 検証の記録」(本文で、`docs/prompts/past/` の名前を挙げています。リンクではありません)、`:92` の「検証対象の確定時に追記します」、`:8` の「まだ含まれていません」、`:185` の「確定していません」、`docs/ja/remote-dns.md:307-312` (開発者向けのテストのコマンド) です。
- **本来あるべき姿**: 文書は、現在の最終仕様として、ユース ケース、手順、検証済みの範囲 (検証済・未検証)、制限だけを記載します。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。1 つ目と 2 つ目は読解で確認しました。3 つ目は、規約の境界の判断を含み、推定です。4 つ目は、文面は読解で確認し、規約に合わないかどうかは推定です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/` と `docs/en/` の `vscode-remote-ssh.md`、`operations.md`、`coding-agents.md`、`code-server.md`、`remote-dns.md`、`user-guide.md`、`cli-without-mcp.md`
- **放置した場合のリスク**: 状態の語がばらつき、未検証の項目を機械的に集められません。古い測定値が、現在の仕様として読まれます。

### 推奨される対応策

- **恒久対応案**: 状態を、検証済・未検証の 2 値にし、条件は、内容の列に書きます。古い測定値は、現在の既定で測り直すか、削除します。経緯の記述は、検証の方法と環境の記述に書き換え、経緯そのものは、`docs/prompts/` に残します。
- **参考情報**: 「現状の事象」に挙げた各行、`AGENTS.md` の「Documentation policy」

## BL-090 検証済みの範囲と制限の節

### 概要と問題点

- **現状の事象**: 検証済みの範囲の節がない文書があります。`docs/ja/port-forward.md` には、検証に関する記述が、まったくありません (「検証」という語が 0 件)。`docs/ja/reference.md` には、制限事項 (`:1849`) はありますが、検証済みの範囲がありません。`docs/ja/operations.md` には、どちらもありません。検証の記述が、節ではなく本文の中にある文書は、`docs/ja/user-guide.md:212`、`:552`、`:623-630`、`docs/ja/client-proxy.md:51`、`:79`、`docs/ja/code-server.md:37-41`、`:104`、`:159-169`、`:191` です。制限の節がない文書は、`code-server`、`coding-agents`、`container`、`port-forward`、`client-proxy`、`operations`、`user-guide` です。また、検証済みの範囲の表に、共通のひな形がありません。少なくとも 7 つの配置と、3 つの見出しの名前があります。`docs/ja/cli-without-mcp.md:239` (項目 | 方法・環境 | 状態)、`docs/ja/session-env.md:144` (対象 | 状態 | 方法と環境)、`docs/ja/vscode-remote-ssh.md:239` (項目 | 状態 | 内容)、`docs/ja/remote-dns.md:258` (状態の列なし) と `:279`、`docs/ja/coding-agents.md:195`、`docs/ja/container.md:19` (「対象と検証状況」)、`docs/ja/code-server.md:37` (「対象環境」) です。OS、アーキテクチャー、機能をまとめた一覧表はありません。arm64 は 6 つの文書で、Windows Server は 3 つの文書で、macOS のクライアントは 4 つの文書で、未検証です。
- **本来あるべき姿**: 機能ごとの文書が、同じ形の、検証済みの範囲と制限の節を持ちます。全体の検証の状況を、1 か所で把握できます。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。節と配置は、読解で確認しました。`port-forward.md` に「検証」がないことは、再確認しました。共通のひな形と一覧表は、提案です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。ポート転送は、検証の実施も必要です。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/` と `docs/en/` の全文書、`AGENTS.md` の「Documentation policy」(ひな形を定める場合)
- **放置した場合のリスク**: ポート転送が、どの環境で確かめられたのかを、利用者が判断できません。未検証の項目が、文書に散らばり、把握できません (BL-096)。

### 推奨される対応策

- **恒久対応案**: 検証済みの範囲の表のひな形 (対象、状態、方法と環境) を 1 つ決め、各文書に、検証済みの範囲と制限の節を設けます。`port-forward.md` には、自動テストと実機での検証の範囲を記載します。OS × アーキテクチャー × 機能の一覧表を、`docs/README.md` か、利用ガイドに置くことを検討します。
- **参考情報**: 「現状の事象」に挙げた各行

## BL-091 リファレンスの構成と体裁

### 概要と問題点

- **現状の事象**: 次の構成と体裁の問題があります。1 つ目は、リファレンスの節の構造の誤りです。`exec_run` の出力の表、注記、例 (`docs/ja/reference.md:552-584`) が、「### セッション環境」(`:521`) の下にあり、`exec_run` の引数 (`:501-519`) から切り離されています (英語版も同じです)。同じ注釈の見出しを持つ行が、2 つあります (`:322-323`)。2 つ目は、リファレンス (1859 行) が、複数の読者を対象にしていることです。運用者 (起動とポリシー `:36-232`、操作ログ `:1796-1847`)、MCP のクライアントの開発者 (`:234-328`)、ツールの入出力 (`:413-1544`)、クライアント側のサブコマンド (`:1546-1689`)、実装の内部 (`:1691-1794`。PowerShell のローダー、`__capture-env` の補助、Job Object) です。3 つ目は、`docs/ja/session-env.md` と `docs/en/session-env.md` に、他の 13 文書にある「この文書が正本です」の NOTE の見出しがなく、表に `Table:` のキャプションがないことです (`:44`、`:77`、`:102`、`:144`)。4 つ目は、ひな形があれば解消する、散らばった体裁の違いです。`Figure:` のキャプションが `session-env.md` にだけあること、`:` で終わる擬似的な見出し (`docs/ja/remote-dns.md:301`、`:307`、`docs/ja/user-guide.md:174`、`:186`、`:196`)、2 つの SKILL.md の番号付きの見出しです。
- **本来あるべき姿**: リファレンスの節が、内容と一致します。文書の体裁が、そろいます。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。構造と体裁は、読解で確認しました。分割の候補 (ツールのリファレンス、サブコマンドのリファレンス、内部の実装を開発ガイドへ) は、提案です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/reference.md`、`docs/ja/session-env.md`、`docs/ja/remote-dns.md`、`docs/ja/user-guide.md` と、それぞれの英語版、番号付きの見出しを持つ SKILL.md
- **放置した場合のリスク**: `exec_run` の出力の説明が、見つけにくくなります。リファレンスの保守の負担が増え続けます。

### 推奨される対応策

- **恒久対応案**: `exec_run` の出力を、`exec_run` の節へ戻します。`session-env.md` に、NOTE と `Table:` のキャプションを加えます。擬似的な見出しを、通常の見出しか本文に直します。リファレンスの分割は、リンクの変更を伴うため、別途、方針を決めます。
- **参考情報**: `docs/ja/reference.md:322-323`、`:501-584`、`docs/ja/session-env.md:44`、`:77`、`:102`、`:144`、`docs/ja/remote-dns.md:301`、`:307`、`docs/ja/user-guide.md:174`、`:186`、`:196`

## BL-092 SKILL.md と文書の食い違い

### 概要と問題点

- **現状の事象**: 次の 3 点があります。1 つ目は、`.agents/skills/remote-hands-vscode-remote-ssh/SKILL.md:107` が、Web Fetch は「expected to fail (unverified)」としている一方で、`docs/ja/vscode-remote-ssh.md:251`、`:253` が、その失敗を、検証済として記録していることです。2 つ目は、`.agents/skills/remote-hands-cli/SKILL.md:114-119` で、導入の「for example in Claude Code:」の直後に、`env_init` の注意の段落が続き、JSON の例が、その後に来ることです。3 つ目は、SKILL.md が、文書を、リンクではなく、パスと節の題名の文字列で引用していることです。例は、`remote-hands-connect/SKILL.md:116`、`:128`、`:136`、`:261`、`:265`、`:308`、`:312`、`:336` です。現時点では、すべて解決しますが (確認済み)、リンクを検査する仕組みからは見えません。
- **本来あるべき姿**: SKILL.md と文書の、検証の状態が一致します。例は、導入の文の直後にあります。文書への参照は、検査できる形式です。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-vscode-remote-ssh/SKILL.md`、`.agents/skills/remote-hands-cli/SKILL.md`、`.agents/skills/remote-hands-connect/SKILL.md`
- **放置した場合のリスク**: エージェントが、検証済みの失敗を、未検証として扱います。節の題名を変えたときに、SKILL.md の参照が切れても、検出されません。

### 推奨される対応策

- **恒久対応案**: `SKILL.md:107` を、文書の状態に合わせます。`remote-hands-cli` の例の位置を直します。文書への参照を、相対リンクにします (スキルを単体で配布する場合の扱いを確認したうえで)。
- **参考情報**: `.agents/skills/remote-hands-vscode-remote-ssh/SKILL.md:107`、`.agents/skills/remote-hands-cli/SKILL.md:114-119`、`.agents/skills/remote-hands-connect/SKILL.md:116`、`:128`、`:136`、`:261`、`:265`、`:308`、`:312`、`:336`、`docs/ja/vscode-remote-ssh.md:251`、`:253`

## BL-093 改名に伴う更新手順と旧名の略称

### 概要と問題点

- **現状の事象**: `host-shell` から `remote-hands` への改名について、更新の手順がありません。コミット `75b5143` (2026-12-02) は、「No compatibility with the old names is kept」としています。改名より前のタグが 13 個あり (`v20261030.0.0` から `v20261129.0.0`)、改名を含むタグは、`v20261202.0.0` だけです。現在のツリーは、旧名に触れないため、以前のリリースを導入した利用者は、案内を得られません。コミットが変えたものは、環境変数 (`HOST_SHELL_*` から `REMOTE_HANDS_*`)、操作ログ・セッション・SSH パスワードの保存先のディレクトリ、配置のパスと、code-server・VS Code のスキルの導入先のディレクトリ、MCP のサーバー名と、ヘルプのリソースの URI、名前解決アダプターのファイル名と、リリースのアーカイブ名、チャネルのメソッドの接頭辞 (`version` は 1 のまま。`internal/channel/protocol.go:11-16`) です。`docs/ja/operations.md:247-253` の「更新」は、バイナリの置き換えだけを扱います。また、旧名の略称が残っています。`host-shell`・`hostshell`・`host_shell`・`HOST_SHELL` の検索は、`docs/prompts` の外では 0 件ですが、次の略称があります。例のユーザー名 `hsagent` (`docs/ja/operations.md:71`、`:114`、`:118`、`:125`、`:132`、`:140`、`:147`、`:164`、`:165`、`:180`、`:181`、`:184`。英語版も同じ)、文書化された環境変数 `HSVR_SSHD_PORT` (`docs/ja/vscode-remote-ssh.md:128`) と、スキルのスクリプトの全体にある `HSVR_*`・`HSCS_*` の変数、利用者の初期化のシェルに入るシェル変数 `hs_status` (`internal/proc/capture.go:21`)、CI のユーザー `hstest` (`.github/workflows/ci.yml:55-60`)、Mermaid のノードの ID の `HS`・`hs` (`README.md:54`、`:255`、`docs/ja/ssh-proxy.md:29`、`docs/ja/user-guide.md:39`、`:72`、`:562`) です。改名の作業 (コミット `66417d1`、`75b5143`) には、`docs/prompts` に記録がなく、これらの残りを受けるバックログもありません。
- **本来あるべき姿**: 以前の版の利用者が、改名後の版へ移るために必要な変更 (再登録、環境変数、保存先の移動、古い配置物の削除) を、文書で確認できます。略称は、新しい名前に合わせるか、残す理由が明確です。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。コミットとタグは、読解で確認し、タグと改名のコミットの関係は、`git tag --contains` で再確認しました。以前のタグに対応する Release が公開されているかどうかは、確認していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。略称の変更は、環境変数名の互換性に関わります。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/operations.md`・`docs/en/operations.md` の「更新」、`docs/ja/vscode-remote-ssh.md`、スキルのスクリプトの `HSVR_*`・`HSCS_*`、`internal/proc/capture.go`、`.github/workflows/ci.yml`、README と文書の Mermaid の図
- **放置した場合のリスク**: 以前の版から更新した利用者の環境で、古い環境変数が無視され、保存済みのパスワードやセッションが見つからず、古い配置物が残ります。チャネルのメソッドの接頭辞が変わったため、片側だけの更新では、接続できません。

### 推奨される対応策

- **恒久対応案**: 運用ガイドの「更新」に、改名をまたぐ更新の手順 (両端の同時の更新、MCP の再登録、環境変数の読み替え、保存先の移動または再登録、古い配置物の削除) を記載します。略称は、新しい名前に合わせるか、変えない場合は、その判断を記録します。`hs_status` のように、利用者のシェルに入る名前は、衝突しにくい名前にします。
- **参考情報**: コミット `66417d1`、`75b5143`、`internal/channel/protocol.go:11-16`、`docs/ja/operations.md:71-184`、`:247-253`、`docs/ja/vscode-remote-ssh.md:128`、`internal/proc/capture.go:21`、`.github/workflows/ci.yml:55-60`

## BL-094 リポジトリ単位の文書

### 概要と問題点

- **現状の事象**: リポジトリの単位の文書が、不足しています。変更履歴 (CHANGELOG) や、リリース ノートがありません。`SECURITY.md` (脆弱性の報告の手順) がありません。遠隔でのコマンドの実行を提供するツールとしては、必要性が高い文書です。`CONTRIBUTING` がありません (`AGENTS.md` と開発ガイドが、一部を補っています)。`README.md` は、ライセンスを述べていません (`LICENSE` は MIT です)。ルートのファイルは、`.gitignore`、`AGENTS.md`、`LICENSE`、`Makefile`、`README.md`、`go.mod`、`go.sum` だけです。
- **本来あるべき姿**: 利用者が、版ごとの変更と、脆弱性の報告先、ライセンスを、リポジトリの入口で確認できます。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: リポジトリのルート、`README.md`
- **放置した場合のリスク**: 脆弱性を見つけた人が、非公開で報告する方法を知ることができません。互換性のない変更 (BL-093) を、利用者が、リリースから読み取れません。

### 推奨される対応策

- **恒久対応案**: `SECURITY.md` (報告先と、対応する版の範囲) を追加します。変更履歴を、Release のノートか、`CHANGELOG.md` で管理し、互換性のない変更を明記します。README に、ライセンスの節を加えます。
- **参考情報**: リポジトリのルートのファイルの一覧、`LICENSE`

## BL-095 複数箇所で管理している記述

### 概要と問題点

- **現状の事象**: 同じ内容が、複数の場所で、並行して管理されています (現時点では一致していますが、ずれる可能性があります)。1 つ目は、オプションの表です。接続先のオプションは、`docs/ja/reference.md:61-93`、`port-forward.md:76-80`、`session-env.md:77-81`、`operations.md:85-92`、`.agents/skills/remote-hands-connect/SKILL.md:69-77` にあります。bridge のオプションは、`reference.md:1578-1589`、`port-forward.md:55-61`、`client-proxy.md:19-24` にあります。さらに、`cmd/remote-hands/main.go:135-167` と `internal/bridge/bridge.go:74-99` の、フラグのヘルプの文字列があります。2 つ目は、登録のコマンドと表の、文書と SKILL.md の間での重複です。`claude mcp add` は、`remote-hands-connect/SKILL.md` に 9 回、`README.md` に 4 回、`container.md` に 5 回、`user-guide.md` に 3 回、`ssh-password.md` と `ssh-proxy.md` に各 2 回 (言語ごと) 現れます。コンテナーの経路の表と、4 行の登録のコマンドは、`docs/ja/container.md:35-39`、`:66-69` と、`SKILL.md:267-271`、`:284-287` で同じです。既定の配置の表は、`docs/ja/user-guide.md:150-153` と `SKILL.md:85-88` で同じです。3 つのプロキシの表は、`docs/ja/ssh-proxy.md` と `SKILL.md:104-108` で同じです。3 つ目は、3 か所以上で述べられている事実です。セッションのディレクトリ (`reference.md:1685`、`cli-without-mcp.md:212-216`、`remote-hands-cli/SKILL.md:139`)、`call` の終了コード (`reference.md:1682`、`cli-without-mcp.md:117-123`、`remote-hands-cli/SKILL.md:78`、`internal/cli/cli.go:24-30`)、操作ログのパス (`reference.md:1802-1805`、`operations.md:211-214`)、対応する OS (`reference.md:1858`、`development.md:226-230`、`user-guide.md:116-118`)、Copilot の許可ホスト (`coding-agents.md:116`、`vscode-remote-ssh.md:143`)、「sshd の no-port-forwarding では制限されない」という注意 (`README.md:203`、`:404`、`operations.md:112`、`client-proxy.md:8`、`port-forward.md:165`) です。4 つ目は、一覧の重複です。文書の索引は、4 回あります (`README.md:179-195`、`:380-396`、`docs/README.md:9-25`、`:35-51`)。ツールの一覧は、`README.md:106-121`、`:307-322`、`reference.md:415-460`、`help/overview.md:13-40` にあり、派生の一覧が、`reference.md:126-132`、`:321-324`、`operations.md:191-196`、`user-guide.md:321-337` にあります。「ツールの追加」の確認の一覧 (`docs/ja/development.md:130-138`) が挙げるのは、リファレンスとヘルプだけです。`operations.md:191-196` は、既に、`reference.md:324` が破壊的とする `env_init` を、省いています。
- **本来あるべき姿**: 同じ内容は、1 か所を正本とし、他は、そこを参照するか、一致を検査されます。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `README.md`、`docs/README.md`、`docs/ja/` と `docs/en/` の各文書、`.agents/skills/` の各 `SKILL.md`、`internal/tools/help/overview.md`
- **放置した場合のリスク**: オプションやツールを追加するたびに、更新の漏れが生じます (BL-084 と、`operations.md` の `env_init` は、その実例です)。

### 推奨される対応策

- **恒久対応案**: オプションとツールの一覧は、リファレンスを正本にし、他の文書は、必要な行だけを載せて、リファレンスへリンクします。「ツールの追加」の確認の一覧に、README、`help/overview.md`、`operations.md`、`user-guide.md` を加えます。ツールの一覧と、オプションの一覧について、コードと文書の一致を確認するテストを検討します。
- **参考情報**: 「現状の事象」に挙げた各行

## BL-096 未検証の項目の受け皿

### 概要と問題点

- **現状の事象**: `docs/ja` に、未検証と記載された項目が、約 40 件ありますが、`docs/prompts/current/` に、それを受けるバックログがありませんでした。項目は、次のとおりです。
    - `user-guide.md:212`: Windows の接続先への、標準入力でのバイナリの転送 (手作業の手順と `deploy.sh`) の、Windows Server、arm64、他の版の Win32-OpenSSH
    - `user-guide.md:552`: Windows の、管理者でない接続ユーザーの、ドメイン ユーザー、Windows Server、arm64
    - `client-proxy.md:51`: Basic 以外の認証 (NTLM など) を求める、インターネット側のプロキシ
    - `client-proxy.md:79`: Windows の接続先のクライアントのうち、PowerShell 7 (pwsh) と、`curl.exe`・PowerShell 5.1 以外の HTTP クライアント
    - `code-server.md:40`: Linux arm64 の接続先の実機 (取得、ハッシュ、選択だけを検証済)
    - `code-server.md:167`: Linux arm64 での、表示言語の機能
    - `coding-agents.md:159`、`:225`: `chat.utilityModel`・`chat.utilitySmallModel`
    - `coding-agents.md:163`、`:212`、`:226`: 実際の Azure OpenAI のエンドポイント (ダミーのエンドポイントだけを使用)
    - `coding-agents.md:201`: 期限切れの後の、Copilot CLI の認証
    - `coding-agents.md:206`: 複数の MCP の接続を持つ Copilot CLI
    - `coding-agents.md:232`: agy、Claude Code、Codex、Grok の、取得元の確認、接続先への配置、認証、推論 (手元の `--version` だけ)
    - `coding-agents.md:193`: 通常の TCP の SSH の経路 (確認は、ProxyCommand 経由の `podman exec -i`)
    - `container.md:22`: Docker Engine (Podman の docker 互換の CLI だけ)
    - `container.md:23`: kubectl・Kubernetes (コマンドの書式だけ)
    - `operations.md:136`、`session-env.md:152`: `env_init`・`env_clear` を非公開にした場合の、起動時の初期化の失敗
    - `session-env.md:151`: `authorized_keys` の `command=` による `--init-*` の固定
    - `session-env.md:154`: SSH 経由の Linux の実機
    - `session-env.md:155`: arm64
    - `session-env.md:156`: SSH 経由の Windows の接続先
    - `session-env.md:157`: macOS の実機
    - `cli-without-mcp.md:244`: CLI 経由での、ブラウザーの code-server、手元の VS Code の接続、CLI 型エージェントの認証と推論
    - `cli-without-mcp.md:247`: Windows の手元から、ssh 経由の接続先
    - `cli-without-mcp.md:248`: 自動テストを超える、macOS の手元
    - `ssh-password.md:206`: macOS のクライアントの接続
    - `ssh-proxy.md:237`: macOS の端末でのパスワードの入力
    - `ssh-proxy.md:243`: NTLM のプロキシの手前に置く、cntlm 形式のローカルのプロキシ
    - `remote-dns.md:295`: Windows の接続先での、Copilot CLI・Copilot Chat
    - `remote-dns.md:296`: Windows Server、arm64 (Windows の remote-dns)
    - `remote-dns.md:303`: `web_fetch` 以外の、Copilot SDK の内部と、拡張ホストの中で直接、名前解決する拡張機能
    - `remote-dns.md:304`: arm64 での、専用コピー モード
    - `remote-dns.md:305`: ブラウザーの Web 拡張機能
    - `vscode-remote-ssh.md:47`、`:264`: arm64 の接続先
    - `vscode-remote-ssh.md:177`: VS Code の `update.mode` との組み合わせ
    - `vscode-remote-ssh.md:235`: `ssh -T` を通る経路 (使ったのは `podman exec -i` だけ)
    - `vscode-remote-ssh.md:246`: 接続中に求められる、版の更新
    - `vscode-remote-ssh.md:247`: `start.sh --commit` (自動テストだけ)
    - `vscode-remote-ssh.md:259`: 既定の 3 時間の猶予での、サーバーの終了
    - `vscode-remote-ssh.md:260`: macOS での `fetch.sh`
    - `vscode-remote-ssh.md:263`: Linux・macOS の VS Code での `ssh-key.sh`
    - どこにも記載がないもの: ポート転送 (`port-forward.md` に、検証済みの範囲がありません) と、arm64 の接続先での主なツール (arm64 のバイナリは配布されています。`user-guide.md:131`、`:133`)
- **本来あるべき姿**: 未検証の項目のそれぞれについて、検証する、対象外として文書に明記する、のどちらかが決まっています。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。確認方法は読解です (`docs/ja` の「未検証」を、すべて集めました)。行番号は、基準のコミットのものです。
- **今回の見送り理由**: 読み取りのみのレビューのため、検証していません。多くは、実機 (arm64、Windows Server、macOS) や、外部のサービスが必要です。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/` と `docs/en/` の、各文書の検証済みの範囲
- **放置した場合のリスク**: 配布している arm64 のバイナリや、macOS の bridge が、実機で確かめられないまま、利用されます。未検証の項目が、いつまでも残ります。

### 推奨される対応策

- **恒久対応案**: 項目を、環境ごと (arm64、Windows Server、macOS、外部のサービス) にまとめ、検証の計画を立てます。CI で確かめられるもの (arm64 のランナーでの `go test`、macOS での `fetch.sh` など) は、CI に加えます。検証しないと決めた項目は、制限として、文書に記載します。BL-090 の一覧表と合わせて管理します。
- **参考情報**: 「現状の事象」に挙げた各行、BL-098

## BL-097 制限事項のうち未実装のもの

### 概要と問題点

- **現状の事象**: `docs/ja` の制限の記述のうち、設計上の境界ではなく、未実装の機能と読めるものがあります。レビューの担当の判断による分類は、次のとおりです。
    - 未実装と読めるもの
        - `port-forward.md:39`: TCP だけで、Unix ソケットと UDP の転送がない (過去のバックログで「容認」)
        - `ssh-proxy.md:243`: SOCKS・TELNET、NTLM・Negotiate・Digest、プロキシへの TLS、リダイレクトがない (過去に「対処不要」でクローズ)
        - `ssh-proxy.md:244`: 最初の中継より先の、プロキシがない (クローズ)
        - `ssh-proxy.md:245`、`ssh-password.md:216`: プロキシのパスワードへの SSH_ASKPASS と、OS の資格情報の保存先がない (クローズ)
        - `remote-dns.md:317` の一部: 逆引きと `gethostbyname` がない
        - `vscode-remote-ssh.md:277`: Linux の glibc だけで、Windows の接続先がない
        - `container.md:27`: Windows のコンテナーに対応しない
        - `coding-agents.md:8` (と、`.agents/skills/remote-hands-coding-agents/SKILL.md:8`、`:30`): CLI ごとの、検証済みの導入の手順がなく、「scaffold」である
        - `coding-agents.md:92`: agy・Grok の配布元を「追記します」としている (未了の作業)
    - 不足と読めるもの
        - `remote-dns.md:102`: 接続先が強制終了されると、次の起動か再起動まで、設定が残る (方針は未決定)
        - `vscode-remote-ssh.md:153`、`:275`: VS Code Server に remote-dns がなく、Web Fetch が失敗する (code-server には、専用コピー モードがあります)
        - `vscode-remote-ssh.md:276`: VS Code Server が、`cleanup.sh` まで、セッションより長く残る (「接続中だけリソースを占有」の原則との差)
        - `vscode-remote-ssh.md:228`: `/tmp/mcp-*/mcp.sock` が掃除されない
        - `container.md:87-96`: シェルのないコンテナーは、手作業の複写が必要で、スクリプトを使えない
        - `user-guide.md:621`: `wsl.exe` の経路では、スキルのスクリプトを使えない
        - `session-env.md:166`、`reference.md:1857`: 環境のツールを非公開にした場合に、回復の手段がない
        - `ssh-password.md:214`: 鍵のパスフレーズ、ワンタイム パスワード、パスワード変更の問い合わせに答えない (一部は意図、一部は不足)
    - 設計上の境界、または、避けられないもの
        - `ssh-password.md:213`: 照合がポートを無視する (設計の簡略化)
        - `ssh-password.md:212`: 入れ子の 2 段目では、保存済みパスワードを使えない
        - `remote-dns.md:317` の一部: musl、静的バイナリ、Node の `dns.resolve*` (`LD_PRELOAD` の性質)
        - `remote-dns.md:174`: Windows の DNS サーバーは、A・AAAA (と CNAME) だけに答える
        - `remote-dns.md:236`: ブラウザーの Web 拡張機能と、独自の DNS の API は対象外
        - `vscode-remote-ssh.md:272`: `scp -O` を止められない
        - `vscode-remote-ssh.md:274`: 版の固定が、文書化されていない変数に依存する (受け入れたリスク)
        - `code-server.md:45`: Windows の arm64 は未対応 (上流)
        - `code-server.md:78`: UNC のフォルダーは未対応で、Windows では、フォルダーの URL で回避する (上流の回避策)
        - `session-env.md:161`、`:162`、`cli-without-mcp.md:259`: 運ぶのは環境変数だけで、環境は、すべての呼び出し元で共有される
        - `cli-without-mcp.md:256`、`:258`: 確認は、フォアグラウンドのセッションだけで、切り離したセッションは、対話の認証ができない
        - `reference.md:1851-1854`: pty は `job_start` だけ、UTF-8 以外の文字コードを区別しない、管理ツールは Linux と Windows だけ
        - `client-proxy.md:45`: 規則は、解決後の IP ではなく名前に一致し、CIDR はない
- **本来あるべき姿**: 未実装と不足の項目について、実装する、または、制限として維持する、の判断が、記録されています。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。記述は読解で確認しました。分類は、レビューの担当の判断で、ユーザーの決定ではありません。括弧の中の「容認」「クローズ」は、過去のバックログでの扱いです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。過去にクローズした項目を再び扱うかどうかは、ユーザーの判断が必要です。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: 各機能の実装と、`docs/ja/`・`docs/en/` の制限の記述
- **放置した場合のリスク**: 利用者が必要とする構成 (NTLM のプロキシ、Unix ソケットの転送、Windows の接続先での VS Code Remote など) への対応の判断が、機会ごとの個別の検討になります。

### 推奨される対応策

- **恒久対応案**: 「不足と読めるもの」を優先して、扱いを決めます。特に、`remote-dns.md:102` (強制終了の後に設定が残る) と、`vscode-remote-ssh.md:276` (切断後もサーバーが残る) は、製品の原則に関わります。「未実装と読めるもの」は、需要に応じて判断します。BL-051 と BL-052 は、この一覧の一部への、具体的な対応です。
- **参考情報**: 「現状の事象」に挙げた各行、`docs/prompts/past/261031-port-forward-backlog.md`、`docs/prompts/past/261113-ssh-proxy-backlog.md`

## BL-098 過去の記録に残る持ち越し先のない項目

### 概要と問題点

- **現状の事象**: `docs/prompts/past/` の記録に、持ち越し、見送り、未確認として記録され、受け皿のバックログがない項目があります。レビューの時点で、`docs/prompts/current/` は空でした。バックログのファイルにある項目は、次のとおりです。
    - `261101-code-server-backlog.md:23`、`:53`: BL-001 の arm64 の実機の確認。「容認」とされ、後続のバックログへは、明示的に転記されていません。文書では、未検証のままです (`code-server.md:40`、`:167`)。
    - `261101-code-server-backlog.md:141`: Docker Engine と kubectl は、一部だけ確認。どのバックログにも入っていません。文書は `container.md:22-23` です。
    - `261103-vscode-remote-ssh-backlog.md:7`、`:59`、`:156`: 「接続中の版の更新要求」は、未検証のままクローズ。文書は `vscode-remote-ssh.md:246` です。
    - `261103-vscode-remote-ssh-backlog.md:157`: Copilot CLI が、「ide を待ち続ける」(VS Code の連携)。どの文書にもありません。
    - `261103-vscode-remote-ssh-backlog.md:111`: `update.mode` による緩和は、未検証。文書は `:177` です。
    - `261103-vscode-remote-ssh-backlog.md:212-214`: arm64 の接続先、macOS のクライアント (`fetch.sh` の shasum、`ssh-key.sh`)、Linux の VS Code での `ssh-key.sh`。文書は `:260`、`:263`、`:264` です。
    - `261103-vscode-remote-ssh-backlog.md:238`: 既定の 3 時間の猶予。文書は `:259` です。
    - `261031-port-forward-backlog.md:23`: BL-001 の、Unix ソケット・UDP の転送。「容認」(需要に応じて)。持ち越し先はなく、制限として文書化されています。
    - `261113-ssh-proxy-backlog.md:23-26`: BL-003 から BL-006 (SOCKS・TELNET、Basic 以外の認証、後段の中継のプロキシ、資格情報の保存先)。所有者の判断で、「クローズ (対処不要)」。持ち越し先は、ありません。BL-004 が提案した cntlm での検証は、未検証のままです (`ssh-proxy.md:243`)。
    - すべて解決済みで、持ち越しがないもの: `261031-todo`、`261031-port-forward` の BL-002 から BL-004、`261101-code-server` の BL-002 から BL-004、`261101-code-server-followup`、`261101-session-socket-ci`、`261118-cli-session`、`261128-session-init`
- バックログのファイルがない作業の記録 (未解決の項目が、「残課題」「未確認の項目」「未検証」の節にあるもの) は、次のとおりです。
    - `261105-windows-remote-dns-configure-design.md:56-57`: IPv6 だけの環境と、単一ラベルの名前。どの文書にもありません。
    - `261105-windows-remote-dns-volatile-design.md:50`: 接続先が強制終了された場合の、即時の後始末 (「方針の判断が必要」)。差は、`remote-dns.md:102` に記載されています。
    - `261105-windows-standard-user-validation.md:68`: パスワード認証でのログオンの場合。文書にありません (`user-guide.md:552` が挙げるのは、他の不足だけです)。
    - `261105-windows-ssh-stdin-validation.md:73`、`:75`: 読み取りが止まる場所と、`findstr` では止まらない理由、pwsh 7 の動作。文書にありません。
    - `261105-windows-remaining-validation.md:61`: 統合ターミナルの、最初の表示が遅い原因。文書にありません。
    - `261105-byok-certstore-utility-validation.md:40`: Linux の、エディター内の Chat での、ユーティリティ モデル。文書は、Windows だけを検証済とし (`coding-agents.md:224`)、Linux を未検証として記載していません。
    - `261105-copilot-byok-validation.md:53`: code-server のターミナルでの、BYOK を使う、対話モードの Copilot CLI。文書にありません。
    - `261105-wsl-byok-validation.md:45`: `wsl.exe` の経路への、`remote.sh`・`deploy.sh` の対応。文書化されているのは、制限だけです (`user-guide.md:621`)。
    - `261118-cli-session-validation.md:89`: Windows での、Enter だけによる拒否は、未確認。文書にありません (軽微)。
    - `261128-session-init-validation.md:101-103`: `command=` による固定、環境のツールを非公開にした場合の失敗 (自動テストもなし)、Linux・arm64・SSH 経由の Windows・macOS。文書にはあります (`session-env.md:151-157`) が、バックログは「残課題なし」としています。
    - `261104-windows-remote-dns-design.md:64-65`: Windows での Copilot CLI・Chat、Windows Server・arm64。文書にはあります (`remote-dns.md:295-296`) が、バックログはありません。
    - `261103-copilot-chat-remote-dns-validation.md:44-45`: SDK の内部と、拡張ホストでの名前解決。文書にはあります (`remote-dns.md:303`) が、バックログはありません。
    - `261114-ssh-pass-validation.md:100`: macOS のクライアント。「確かめないことにした (利用者の判断)」。文書にあります (`ssh-password.md:206`)。判断により、クローズ済みです。
    - 改名の作業 (コミット `66417d1`、`75b5143`) には、`docs/prompts` に記録がなく、その残り (BL-093) にも、バックログがありませんでした。
- 構造の面では、過去の約 20 の作業のうち、`-backlog.md` を持つのは 9 つです。残りは、未解決の項目を、設計や検証の記録に置いています。`AGENTS.md` の、記録を `past/` へ移す規則は、バックログを前提に書かれており、これらの項目を対象にしていません。
- **本来あるべき姿**: `AGENTS.md` の規則のとおり、作業の記録が `past/` へ移るのは、バックログのすべての項目が解決するか、別のバックログへ持ち越された後です。未解決の項目は、最新のバックログで把握できます。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。`*-backlog.md` は全文を読み、その他の記録は、「持ち越し」「見送り」「未対応」「保留」「TODO」などの語で検索して確認しました (`past/` は、約 2.3 万行あります)。確認方法は読解です。過去の記録は、当時の断面であり、現在のコードや文書と異なる場合があります。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。`past/` の記録は更新しない規則のため、この課題に転記して引き継ぎます。「容認」や「クローズ」とされた項目を再び扱うかどうかは、ユーザーの判断が必要です。
- **継続作業での経緯と対処**: 次フェーズへ転記。継続案件 `261203-review-remediation` の対策範囲 (BL-001〜BL-019、BL-063、BL-065) に含まれなかったため、[../current/261203-review-remediation-backlog.md](../current/261203-review-remediation-backlog.md) へ同じ課題 ID で転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/prompts/past/` の各記録が扱った機能 (code-server、VS Code Remote - SSH、Windows の remote-dns、Windows の標準ユーザー、Windows の SSH の標準入力、BYOK、WSL、CLI のセッション、セッション環境)、`AGENTS.md` の「Updating」
- **放置した場合のリスク**: 過去の作業で分かっていた未確認の事項が、どのバックログからも見えなくなります。特に、文書にも記載のない項目 (Copilot CLI の ide 待ち、IPv6 だけの環境、単一ラベルの名前、パスワード認証のログオン、pwsh 7 の動作、Linux のユーティリティ モデル、対話モードの BYOK) は、記録を読み直さない限り、忘れられます。

### 推奨される対応策

- **恒久対応案**: この課題の項目を、BL-096 の未検証の項目と突き合わせ、検証する、制限として文書に書く、対処しない、のいずれかを、項目ごとに決めます。文書に記載のない項目は、未検証または制限として、該当する文書に追記します。`AGENTS.md` の規則に、バックログを持たない作業の、未解決の項目の扱い (設計や検証の記録の「残課題」を、バックログへ転記してから `past/` へ移す) を加えることを検討します。
- **参考情報**: `docs/prompts/past/` の、上に挙げた各ファイルと行、`AGENTS.md` の「Updating」、BL-093、BL-096、BL-097
