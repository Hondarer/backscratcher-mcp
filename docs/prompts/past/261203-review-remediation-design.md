<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-03 12:19:18 JST
最終更新エージェント: kiro cli / セッション ID: sess_cf01d6c2-9274-4444-bedf-2d91ca8b4a9f
稼働 OS: Windows
上流文書: 261203-review-remediation-overview.md (全体管理文書)、261203-review-remediation-discussion.md (検討用 Markdown)、261203-review-remediation-lightadr.md (簡易 ADR)、../past/261203-review-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: 261203-review-remediation-backlog.md (この案件の残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。全体管理文書の作業 WBS の `← **CURRENT**` の項目から再開します。この最終仕様は、第 2 ゲートで承認を受けるまで、対象成果物の変更の根拠にしないでください。承認後は、「作業の進め方」の順序と、各課題の仕様に従って実施します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261203 レビュー残課題の対策 最終仕様

## 目的と範囲

製品群の包括レビューで摘出した 98 件の残課題のうち、制限の抜けと安全性に関わる 21 件 (BL-001〜BL-019、BL-063、BL-065) を、回帰テストと文書の更新を付けて対策します。範囲外の 77 件は、この案件の残課題一覧へ転記します。

> [!NOTE]
> 一覧の恒久対応案は、読み取りだけのレビューに基づきます。各課題の実装の前に、対象のコードを読み直し、再現を確かめます。確認方法が「実行」でない課題 (BL-002、BL-003 など、Linux 固有のもの) は、回帰テストを先に書いて、Linux の CI で失敗することを確かめてから修正します。実装が一覧の記述と合わない場合は、書き込みを止めて、ユーザーに確認します。

## 作業の進め方

### ブランチとマージ

- 課題 (BL) ごとに、`main` から `fix/bl-NNN-<要点>` のブランチを作ります。1 ブランチで 1 課題、課題ごとに 1 コミットとします。
- 課題は 1 件ずつ、次の順序で進めます。前の課題のマージが完了してから、次のブランチを更新後の `main` から作ります。
- 各ブランチは、`gh pr create` で PR を作り、`pull_request` で起動する CI (`ci.yml`) の全ジョブが成功した後、`gh pr merge --merge --delete-branch` でマージ コミットを作り、ブランチを削除します。この一連の作業は、エージェントが自動で行います。
- CI が失敗した場合は、同じブランチで修正して再度 push します。原因が仕様の判断を要する場合は、作業を止めて、ユーザーに確認します。
- 第 3 ゲートの前に、`main` だけが残る状態にします。
- 検討文書 (`docs/prompts/current/` の `261203-review-*`) は、全課題のマージの後、`docs/review-remediation-records` のブランチで 1 回だけコミットし、同じ方法でマージします。作業中は、未追跡または未コミットのままにします。

### 課題の順序

同じファイルを変更する課題が連続するように、次の順序とします。

| 順 | 課題 | 主な変更先 |
| --- | --- | --- |
| 1 | BL-007 | `cmd/remote-hands/main.go` |
| 2 | BL-001 | `internal/bridge/transfer.go` |
| 3 | BL-005 | `internal/tools/net_http.go` |
| 4 | BL-006 | `internal/policy/policy.go`、`internal/tools/net_http.go`、`net_exchange.go`、`net_check.go`、`internal/forward/target.go` |
| 5 | BL-015 | `internal/policy/names.go`、`internal/clientproxy/gateway.go` |
| 6 | BL-002 | `internal/policy/policy.go` |
| 7 | BL-003 | `internal/tools/fsops.go` |
| 8 | BL-014 | `internal/policy/policy.go` |
| 9 | BL-013 | `internal/tools/admin*.go` |
| 10 | BL-010 | `internal/tools/progress.go` |
| 11 | BL-011 | `internal/tools/exec.go`、`net_http.go`、`args.go` |
| 12 | BL-012 | `internal/tools/files.go`、`tools.go` |
| 13 | BL-018 | `internal/tools/policy.go` |
| 14 | BL-004 | `internal/sshpass/env.go` |
| 15 | BL-016 | `internal/sshpass/store.go` |
| 16 | BL-017 | `internal/sshpass/askpass.go` |
| 17 | BL-019 | `internal/routeproxy/routeproxy.go`、`internal/sshpass/ssh.go` |
| 18 | BL-008 | `internal/session/confirm.go` |
| 19 | BL-009 | `internal/ownerdir/restrict_windows.go` |
| 20 | BL-063 | `.agents/skills/remote-hands-connect/scripts/deploy.sh` |
| 21 | BL-065 | `.agents/skills/remote-hands-vscode-remote-ssh/scripts/linux/*.sh` |

### 各課題に共通の要件

- 回帰テストを、修正の前に書き、修正前の実装で失敗することを確かめます。確かめられない環境 (Linux 固有の動作を Windows で実行する場合) では、テストを追加し、CI の結果で確認します。
- 動作を変える課題 (BL-006、BL-008、BL-009、BL-013、BL-014) は、`docs/ja/` を先に編集し、同じコミットで `docs/en/` へ反映します。他の課題も、記述が実装と食い違う文書は、同様に更新します。
- 文書には、現在の最終的な仕様、検証状況 (検証済 / 未検証、方法と環境)、制限だけを書きます。作業の日付や経緯は書きません。
- ファイルは、UTF-8、BOM なし、LF で書きます。`.cmd` と `.bat` は CRLF です。
- ビルドの確認には、`go build ./...` または `go vet ./...` を使い、リポジトリのルートに実行ファイルを作りません。
- 各課題のコミットの前に、`go vet ./...`、`gofmt -l cmd internal`、`go test ./...` を実行します (Windows)。スキルの課題は、`sh -n` と、該当するテストも実行します。

## 課題ごとの仕様

### BL-007 起動オプションの余った引数

- `parseFlags` は、`fs.Parse(args)` の後に `fs.NArg() > 0` を検査し、余った引数を示すエラーで起動を止めます。メッセージは、真偽値のオプションが値を取らないこと、および余った引数以降のオプションが無視されることを示します。
- `cmd/remote-hands` のテストに、`--read-only true`、`--allow-command git, ls` (コンマの後の空白)、`--mcp true` のケースを追加します。

### BL-001 transfer_pull のマニフェストのパス

- マニフェストの各項目の相対パスが `filepath.IsLocal(filepath.FromSlash(e.Path))` を満たさない場合は、その項目を拒否します (結果は `error`)。
- ファイルごとに、取得の前に `t.local.CheckWrite(target)` を呼びます。`dest` の中のシンボリック リンクのサブディレクトリを経由する場合も、`CheckWrite` が解決して拒否します。
- `internal/bridge` に、悪意のあるマニフェスト (`../../escaped.txt`) と、リンクのサブディレクトリを使う回帰テストを追加します。

### BL-005 proxy 引数の検査

- `httpTransport` は、明示した `proxy` の URL のホストとポートに、`Policy.CheckHost` を呼びます。許可されない場合は、エラーにします。`none` は検査しません。
- `internal/server/features_test.go` に、許可外の `proxy`、許可内の `proxy` のケースを追加します。

### BL-006 CIDR 規則の接続先の検査

- `Policy` に、接続の直前に実アドレスを検査するための仕組みを設けます。`CheckHost` は、許可の根拠を返します。名前の規則に一致した場合は、実アドレスを制限しません。CIDR 規則だけに一致した場合は、`net.Dialer.Control` で、接続する各 IP アドレスが、ポートの一致する CIDR 規則のいずれかに含まれることを確かめ、含まれなければ接続を拒否します。
- `net_request_http` (トランスポートの `DialContext`)、`net_exchange`、`net_check`、`internal/forward/target.go` のポート転送が、同じ仕組みを使います。
- HTTP のクライアント経由プロキシ (`d.Proxy`) の場合は、接続先がローカルのプロキシのため、従来どおり宛先の URL を `CheckHost` で検査します。
- 検査時と接続時で別の IP アドレスを返す名前解決を模した回帰テストを追加します。`Control` が IP とポートだけを受け取る制約は、実装時にテストで確認します。

> [!IMPORTANT]
> `--allow-host` を CIDR 規則だけで運用している場合、名前解決の結果が範囲外の接続は、接続時に拒否されるようになります。

### BL-015 プロキシの拒否規則の正規化

- 照合の前に、ホストと規則の両方を正規化します。末尾のドットを 1 つ取り除き、IP リテラルは `netip.ParseAddr(...).Unmap().String()` を通します。
- 対象は `internal/policy/names.go` と `internal/clientproxy/gateway.go` の照合です。末尾のドット、IPv4-mapped IPv6 の別表記のテストを、規則のテストに追加します。

### BL-002 リンク先が未作成のリンクの検査

- `resolveExisting` は、`EvalSymlinks` が失敗したとき、`Lstat` で要素を調べます。要素がシンボリック リンクなら、`Readlink` で 1 段ずつ解決し、解決した先に対して同じ処理を繰り返します (循環と段数に上限を設けます)。解決したリンク先が許可範囲の外なら拒否し、中なら許可します。
- リンク先が未作成のケース (範囲外を指すリンク、範囲内を指すリンク、リンクの連鎖、循環) の回帰テストを `internal/policy/policy_test.go` に追加します。シンボリック リンクを作れない環境では、テストをスキップし、Linux の CI で確認します。
- `net_request_http` の `save_to` など、同じ検査を使う書き込みも対象になります。

### BL-003 fs_copy の上書き先のリンク

- `copyFile` は、上書きの前に `Lstat` し、コピー先がシンボリック リンクなら、リンクを削除してから作成します (`copySymlink` と同じ)。
- コピー元がディレクトリでコピー先が同名のファイルの場合は、`Mkdir` の `EEXIST` を成功とみなさず、明確なエラーにします。
- 範囲外のファイルを指すリンクがコピー先にある場合に、範囲外のファイルが変更されないことの回帰テストを追加します (Linux の CI で確認)。

### BL-014 許可コマンドの照合

- `argv[0]` がディレクトリを含む場合は、起動時の PATH で解決した同名のプログラムと一致するときだけ許可します。ベース名だけの場合は、従来どおりです。
- 拒否コマンドは、実行するコマンドだけを検査します。`stdin` と `job_write` の `input` には適用せず、`docs/ja/reference.md` の「制限の限界」に、入力は検査しないことを明記します。
- `internal/policy/policy_test.go` に、ディレクトリを含む `argv[0]` のテストを追加します。`/tmp/git` が拒否され、PATH で解決した `git` の絶対パスが許可されることを確かめます。

> [!NOTE]
> 一覧の BL-014 の恒久対応案のうち、拒否コマンドの入力への適用は採用しません。

### BL-013 管理ツールと許可コマンドの検査

- 管理ツールの入力型 (`svc_list`、`svc_control`、`log_query`、`sudo` 付きの `proc_kill`。Linux のみ) に `CommandArgs` を実装し、要求された場合の `sudo` と、`systemctl`、`journalctl`、`kill` を、許可コマンドの検査の対象にします。
- ユニット名の前に `--` を入れます。
- `--allow-command` を指定した運用では、管理ツールのために、これらのコマンドの許可が必要になることを、`docs/ja/reference.md` の `--allow-command` の節に明記します。
- テストは、`--allow-command` で許可されないときに、3 つのツールが拒否されることを確かめます。

### BL-010 進捗通知の伏せ字と文字コード変換

- 進捗の加工に、`d.redact` と、呼び出しごとのパスワードの置換を使います。進捗の最終行は、呼び出しの出力エンコーディングで UTF-8 に変換してから加工します (`proc.Run` の `OnOutput` は生のバイト列のままです。変換後を渡すと、自動判定の先頭の保留で、短い出力の進捗が遅れるためです)。
- 伏せ字を有効にした状態の進捗メッセージのテストを追加します。

### BL-011 操作ログの機密の値

- `CommandSpec.AuditArgs` は、`env` の値を `<N chars>` に置換します (名前は残します)。
- `net_request_http` の `AuditArgs` は、URL と `proxy` のユーザー情報を隠し、ヘッダーは名前のパターン (`*token*`、`*key*`、`*secret*`、`*auth*`、大文字と小文字を区別しない) で値を置換します。
- `help/limits.md` と `docs/ja/reference.md` の表を、実装に合わせます。

### BL-012 伏せ字と base64 の読み取り

- 伏せ字の有効時は、bridge 以外からの base64 の読み取りで、復号した内容が伏せ字のパターンに一致する場合に拒否します。
- 範囲分割による回避は、限界として、`docs/ja/reference.md` と `help/policy.md` に明記します。
- 一致する内容を含むファイルの base64 の読み取りが拒否されること、含まないファイルは読めることのテストを追加します。

### BL-018 確認メッセージの切り詰め

- 引数の JSON が上限を超える場合は、先頭と末尾の両方を残し、省略した文字数を示します。文字の途中では切りません (`textenc.IncompleteTail` と同様)。
- 省略した中間が見えない限界を、`docs/ja/reference.md` に明記します。
- 末尾に危険な引数がある長い呼び出しの確認メッセージに、末尾が含まれることのテストを追加します。

### BL-004 OpenSSH 8.4 の問い合わせの方式

- `ModeModern` の条件を 8.5 以降に変えます。8.4 は 8.5 より前として扱い、既定で無効にします (`REMOTE_HANDS_SSH_ASKPASS_LEGACY=1` で、パスワード認証の問い合わせだけに答える方式を有効にできます)。8.4 でも、パスワード認証の形式の偽装は、この方式でなければ防げないためです。
- `internal/sshpass/sshpass_test.go` の `OpenSSH_8.4p1` の期待値を直し、8.4 で前置のない `alice@hop1's password:` 以外の問い合わせに答えないことのテストを追加します。
- `docs/ja/ssh-password.md` の版の境界の記述を直します。

### BL-016 保存した SSH パスワードの権限

- ssh-pass の保存先に、専用の検査 (所有者が現在の利用者、`Perm()&0o077 == 0`) を設け、満たさない場合は、`chmod 600` を示すエラーにします。ディレクトリは `ownerdir.Ensure` で作成・検査します。
- 権限が広いファイルとディレクトリを拒否するテストを追加します (Unix。Windows は、既存の保護を使います)。

### BL-017 パスワードを 1 回だけ送る制御

- 状態ファイルの読み書きのエラーは、「初回ではない」として扱い、エラーを出力して拒否の経路へ進みます (パスワードは答えません)。
- 状態ファイルの操作が失敗する条件のテストを追加します。

### BL-019 クライアント側コマンドの入力検査と自己再実行

- `connect` は、HOST に制御文字と空白がないことを検査します。
- ラッパーは、候補が remote-hands 自身かどうかを、`os.SameFile` に加えて、内容 (実行ファイルに埋め込んだ識別子) でも判定します。再帰の深さを環境変数で制限し、上限を超えたらエラーにします。
- HOST の検査と、再帰の制限のテストを追加します。

### BL-008 session の確認の先行入力

- 質問を表示する前に、端末の入力を破棄します (Linux は `tcflush(TCIFLUSH)`、macOS は `TIOCFLUSH`、Windows は `FlushConsoleInputBuffer`)。
- 質問の表示後に読んだ行だけを回答として受け付けます。
- 先行入力 (質問前の `y`)、古い行が複数ある場合のテストを `internal/session` に追加します。
- 標準入力の読み取りは、`ssh` の問い合わせと入力を奪い合わないよう、最初の質問から始めます。各行に最初のバイトを読んだ時刻を付け、質問の表示より前に読んだ行を捨てます。

### BL-009 Windows の既存ディレクトリの扱い

- `ownerdir` の Windows 版は、DACL を設定するのを、この呼び出しが作成したディレクトリだけにします。
- 既存のディレクトリは、所有者が現在の利用者で、DACL が他者にアクセスを与えていないことを確認し、満たさなければ Unix と同じく失敗します。エラーは、原因と対処を示します。
- `REMOTE_HANDS_SESSION_DIR` に既存のフォルダーを指定していた場合に、条件を満たさなければ失敗する動作の変更を、`docs/ja/` のセッションの節に明記します。
- 既存のディレクトリの ACL が変更されないこと、他者のアクセスを許可するディレクトリが拒否されることのテストを追加します (Windows)。

### BL-063 deploy.sh のハッシュの照合

- 期待するハッシュをリモートのコマンドへ渡し、`mv` や `Move-Item` の前に `X.new` のハッシュと比べます。不一致のときは、`X.new` だけを削除し、エラーにします。
- 途切れた転送を模したテスト (不一致のファイルが正しい名前で残らないこと) を追加します。スキルのテストの基盤が不足する場合は、再現しやすい範囲 (`sh` で実行できるテスト) で追加し、制約を検証状況に記載します。

### BL-065 pgrep のない接続先

- `cleanup.sh`、`place.sh`、`status.sh` の先頭に `require_cmd pgrep pkill ps` を追加し、`SKILL.md` の手順 1.2 の確認にも加えます。コマンドがなければ、原因を示して失敗します。
- `/proc` の走査への移行は、この案件の対象外です。

## 受入条件

- 21 件の課題が、それぞれ 1 つの PR で、CI の全ジョブ (Linux、Windows、macOS、dns-lib、build) の成功の後に、`main` へマージされていること。
- 各課題に、修正前に失敗する回帰テスト (または、Linux 固有の課題では、CI で確認する回帰テスト) があること。
- 動作を変える課題の文書が、日本語版と英語版の両方で更新され、検証状況が「検証済 / 未検証」で、方法と環境付きで記載されていること。
- `go vet ./...`、`gofmt -l cmd internal`、`go test ./...` が、`main` で成功すること (Windows と CI)。
- 対策元の一覧の 21 件の状態と、経緯と対処が、最終の状態になっていること。
- この案件の残課題一覧に、範囲外の 77 件と、新たに判明した課題だけが残っていること。

## 検証状況の記載

- Windows で実行したテストは、「自動テスト、Windows 11、go1.27.4」として記載します。
- Linux 固有の動作は、CI の結果が得られるまで「未検証」とし、CI の成功の後、「検証済 (CI、ubuntu-latest)」にします。
- macOS 固有の動作の確認は、CI の macos-latest の結果によります。実機での確認は、「未検証」と記載します。

## 知見の反映計画

| 内容 | 反映先 |
| --- | --- |
| 制限の限界 (拒否コマンドの入力、base64 の範囲分割、確認メッセージの省略部分) | `docs/ja/reference.md` と `docs/en/reference.md`、`help/policy.md`、`help/limits.md` |
| `--allow-command` が管理ツールにも適用されること | `docs/ja/reference.md` の `--allow-command` の節、`docs/ja/development.md` |
| `--allow-host` の CIDR 規則を接続の直前に検査すること | `docs/ja/reference.md` の許可ホストの節、`docs/ja/development.md` |
| Windows のセッション ディレクトリの規則 | `docs/ja/` のセッションの節 |
| OpenSSH 8.5 以降の方式の境界 | `docs/ja/ssh-password.md` と `docs/en/ssh-password.md` |
| 接続先の返すパスを信頼しない設計 | `docs/ja/development.md` の設計規約の節 |

## この案件で扱わない事項

- BL-020 以降の 77 件は、この案件の残課題一覧へ転記し、対策元の一覧では状態を「次フェーズへ転記」にします。
- BL-014 の恒久対応案のうち、拒否コマンドを入力へ適用する部分は、採用しません。
- `/proc` の走査によるプロセスの検出 (BL-071) は、扱いません。
