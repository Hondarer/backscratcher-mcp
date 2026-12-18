<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-04 01:09:06 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53UEPtP1wYgwi5Bc6WA
稼働 OS: Windows
上流文書: 261203-remediation-phase2-overview.md (全体管理文書)、261203-remediation-phase2-discussion.md (検討用 Markdown)、261203-remediation-phase2-lightadr.md (簡易 ADR)、../past/261203-review-remediation-backlog.md (対策元の残課題一覧)。いずれも削除されている場合があります。
下流文書: 261203-remediation-phase2-backlog.md (この案件の残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。全体管理文書の作業 WBS の `← **CURRENT**` の項目から再開します。この最終仕様は、第 2 ゲートで承認を受けるまで、対象成果物の変更の根拠にしないでください。承認後は、「作業の進め方」の順序と、各課題の仕様に従って実施します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261203 残課題対策 第 2 期 最終仕様

## 目的と範囲

前案件の残課題一覧 (84 件) のうち、優先度の高い不具合と、リポジトリの基盤に関わる 6 件 (BL-020、BL-023、BL-024、BL-031、BL-064、BL-077) と、前案件の検証不足のうちテストで閉じられる 3 件 (BL-103、BL-104、BL-105) の計 9 件を、回帰テストと文書の更新を付けて対策します。範囲外の 75 件は、この案件の残課題一覧へ転記します。

> [!NOTE]
> 一覧の恒久対応案と、この仕様の行番号は、読み取りによる調査に基づきます。各課題の実装の前に、対象のコードを読み直します。不具合の課題は、回帰テストを先に書き、修正前の実装で失敗することを確かめてから修正します。Linux 固有の動作は、テストを追加して CI (ubuntu-latest) で確かめます。実装がこの仕様と合わない場合は、書き込みを止めて、ユーザーに確認します。

## 作業の進め方

### ブランチとマージ

- 課題 (BL) ごとに、`main` から `fix/bl-NNN-<要点>` のブランチを作ります (BL-077 と BL-064 は `ci/bl-NNN-<要点>`)。1 ブランチで 1 課題、課題ごとに 1 コミットとします。
- 課題は 1 件ずつ、次の順序で進めます。前の課題のマージが完了してから、次のブランチを更新後の `main` から作ります。
- 各ブランチは、`gh pr create` で PR を作り、CI (`ci.yml`) の全ジョブが成功した後、`gh pr merge --merge --delete-branch` でマージ コミットを作り、ブランチを削除します。この一連の作業は、エージェントが行います。
- CI が失敗した場合は、同じブランチで修正して再度 push します。失敗が既知の不安定なテスト (BL-105 の対策前の `TestIdleTimeout`、`TestNegotiationRules`) による場合に限り、失敗したジョブを再実行します。原因が仕様の判断を要する場合は、作業を止めて、ユーザーに確認します。
- 検討文書 (`docs/prompts/current/` の `261203-remediation-phase2-*`) と対策元の一覧の更新は、全課題のマージの後に `docs/remediation-phase2-records` のブランチで 1 回だけコミットし、同じ方法でマージします。作業中は、未追跡または未コミットのままにします。
- 第 3 ゲートの前に、`main` だけが残る状態にします。

### 課題の順序

CI の信頼性を先に上げる課題を前に置き、同じパッケージを変更する課題を続けます。

Table: 課題の順序

| 順 | 課題 | ブランチ | 主な変更先 |
| --- | --- | --- | --- |
| 1 | BL-064 | `ci/bl-064-line-endings` | `.gitattributes`、`docs/en/reference.md`、`.github/workflows/ci.yml` |
| 2 | BL-105 | `fix/bl-105-flaky-tests` | `internal/session`、`internal/channel/negotiation.go` |
| 3 | BL-077 | `ci/bl-077-skill-checks` | `.github/workflows/ci.yml`、`.agents/skills/**` |
| 4 | BL-103 | `fix/bl-103-cidr-not-allowed` | `internal/policy/policy.go`、`internal/forward` |
| 5 | BL-104 | `fix/bl-104-sudo-progress-test` | `internal/server` (テストのみ) |
| 6 | BL-020 | `fix/bl-020-leftover-processes` | `internal/proc`、`internal/procfs` (新規)、`internal/jobs`、`internal/pty`、`internal/server`、`internal/tools` |
| 7 | BL-023 | `fix/bl-023-control-frames` | `internal/channel` |
| 8 | BL-024 | `fix/bl-024-stream-abort` | `internal/channel` |
| 9 | BL-031 | `fix/bl-031-output-limits` | `internal/tools`、`internal/tools/help` |

### 各課題に共通の要件

- 動作や仕様を変える課題は、`docs/ja/` を先に編集し、同じコミットで `docs/en/` へ反映します。ツールのヘルプ (`internal/tools/help/*.md`) とスキーマの説明 (`jsonschema` タグ) も、実装と同じコミットで更新します。
- 文書には、現在の最終的な仕様、検証状況 (検証済 / 未検証、方法と環境)、制限だけを書きます。作業の日付や経緯は書きません。CI で確かめる動作は、その課題の CI が成功するまで「未検証」とし、成功を確かめてから「検証済」に書き換えます (同じコミットを修正して push します)。
- ファイルは、UTF-8、BOM なし、LF で書きます。`.cmd` と `.bat` は CRLF です。
- ビルドの確認には、`go build ./...` または `go vet ./...` を使い、リポジトリのルートに実行ファイルを作りません。
- 各課題のコミットの前に、`go vet ./...`、`gofmt -l cmd internal`、`go test ./...` を実行します (Windows)。スキルの課題は、`sh -n` と、該当するテストも実行します。
- 通信の形式 (多重化チャネルのフレームの種類、チャネルの版 1、機能の名前) は変えません。新版と旧版の `remote-hands` は、どの組み合わせでも接続できます。

## 課題ごとの仕様

### BL-064 改行と文字コードの保証

#### 改行の規則

リポジトリのルートに `.gitattributes` を置きます。

```text
* text=auto eol=lf
*.sh text eol=lf
*.ps1 text eol=lf
*.mjs text eol=lf
*.py text eol=lf
*.env text eol=lf
*.cmd text eol=crlf
*.bat text eol=crlf
```

- `.gitattributes` の追加後に `git add --renormalize .` を実行し、変更が生じないこと (追跡中のファイルがすべて LF であること) を確かめます。
- 画像などのバイナリ ファイルの指定 (`binary`) は、該当するファイルを追加するときに加えます。

#### 紛れた CR の修正

`docs/en/reference.md` の 61 行目の単独の CR (0x0D) 1 バイトを「r」に戻し、`remote-hands therefore refuses to start` とします。修正後、`git ls-files --eol docs/en/reference.md` が `i/lf` を示すことを確かめます。

#### CI の文字コードの検査

`ci.yml` の `test (ubuntu-latest)` の「Check skill script modes」の次に、「Check text encoding」の手順を加えます。検査は Git の追跡ファイルだけを対象とし、次のいずれかがあれば、該当するファイルを `::error::` で示して失敗させます。

Table: 文字コードの検査

| 検査 | 対象 | 判定 |
| --- | --- | --- |
| CR | Git がテキストと判定する全ファイル (`.cmd`、`.bat` を除く) | CR (0x0D) を含む |
| BOM | Git がテキストと判定する全ファイル | 先頭が UTF-8 の BOM (EF BB BF) |
| ASCII 以外 | `.agents/skills` の配下の `.sh`、`.ps1`、`.mjs`、`.py`、`.env` | 0x80 以上のバイトを含む |

> [!NOTE]
> 文書 (`SKILL.md` や `docs/`) は、日本語やダッシュなどの記号を含むため、ASCII 以外の検査の対象にしません。スクリプトを ASCII に限るのは、Windows PowerShell 5.1 が BOM のない `.ps1` を ANSI として読むためです。

#### 知見の反映

- `docs/ja/development.md` の「CI」の節の `test (ubuntu-latest)` の行に文字コードの検査を加え、検査の内容を 1 文で説明します (英語版も同様)。
- `AGENTS.md` の「File encoding」の節に、`.gitattributes` が改行を LF に正規化し、CI が CR と BOM とスクリプトの ASCII 以外の文字を検査することを 1 文で加えます。

#### 受入条件

- `.gitattributes` があり、`git add --renormalize .` で差分が生じない。
- `docs/en/reference.md` が Git でテキストとして扱われる。
- CI の文字コードの検査が成功する。CR を含むファイルで失敗することを、ブランチ上の一時的なコミットで確かめ、確かめた後にそのコミットを取り除く (PR には含めない)。

### BL-105 不安定なテストの修正

#### TestIdleTimeout

- `internal/session/session_test.go` の `TestIdleTimeout` のアイドル時間を 500[ms] から 3[s] に延ばします。クライアントの接続後の待機は 4[s]、クライアントの切断後にセッションの終了を待つ上限は 10[s] とします。
- `internal/session/start.go` の、準備完了の時点ですでに接続があればタイマーを止める分岐 (`if s.state.Clients > 0 { s.idle.Stop() }`) を削除します。接続は準備完了の後にしか数えられないため、この分岐は実行されません。

#### TestNegotiationRules

- `internal/channel/channel_test.go` の `TestNegotiationRules` の期限を 5[s] から 1 分に延ばします (同じファイルの `pair()` と同じ値)。
- `internal/channel/negotiation.go` の取り決めの失敗のエラーに、元の原因を含めます。`errNoAnswer` (「target closed or did not answer」) との一致 (`errors.Is`) は保ったまま、原因の文言 (`context deadline exceeded`、読み取りのエラー、取り決めの期限 `negotiationTimeout` による切断など) を後ろに付けます。

#### ほかの時間に依存するテスト

調査で見つかった、経過時間の上限や固定の待機を前提にするテストは変更せず、この案件の残課題一覧に記録します (`internal/server/features_test.go:424`、`internal/server/session_env_test.go:226`、`:311`、`internal/server/session_env_startup_test.go:245`、`internal/forward/forward_test.go:240`、`internal/routeproxy/routeproxy_test.go:234` など)。

#### 知見の反映

取り決めのエラーの原因を含める理由を、`negotiation.go` のコメントに 1 文で書きます。文書の変更はありません。

#### 受入条件

- 2 つのテストが Windows の開発機で成功し、CI の全ジョブが成功する。
- 取り決めの失敗のエラーが原因を含むことを、テストで確かめる (期限切れの場合に、エラーの文言が期限切れを示す)。

### BL-077 スキルのテストと静的検査の CI

#### CI のジョブ

`ci.yml` に 2 つのジョブを加え、`build` の `needs` に含めます。

Table: 追加する CI のジョブ

| ジョブ | ランナー | 内容 |
| --- | --- | --- |
| `skills` | ubuntu-latest | `gofmt -l` の検査、`node --test`、`shellcheck`、コンテナーでの `scripts.test.sh` |
| `skills-windows` | windows-latest | PSScriptAnalyzer |

- `gofmt -l`: Git の追跡する `.go` ファイルを対象とし、出力があれば失敗させます。
- `node --test`: `actions/setup-node` で Node.js の LTS (24) を用意し、`node --test .agents/skills/remote-hands-code-server/tests/*.test.mjs` を実行します。
- `shellcheck`: ランナーに導入済みの `shellcheck` で、`.agents/skills` の配下の Git の追跡する `.sh` をすべて検査します。重大度は既定 (style 以上) とします。
- `scripts.test.sh`: `oraclelinux:8` と `oraclelinux:10` を基に、テストに必要なコマンド (`tar`、`gzip`、`sha256sum`、`pgrep`、`ssh-keygen`) を導入したイメージをジョブの中で作り、`docs/ja/development.md` の手順と同じく、`--network none --user 1000:1000` と、スキルの読み取り専用のマウントで実行します。
- PSScriptAnalyzer: PowerShell Gallery から導入し、`.agents/skills` の配下の `.ps1` をすべて既定の規則と重大度 (Information 以上) で検査し、指摘があれば失敗させます。

> [!NOTE]
> 文字コードの検査は、BL-064 で `test (ubuntu-latest)` に置きます。このジョブでは重ねて実行しません。`probe.test.sh`、`deploy.test.sh`、`require.test.sh` は、すでに Go のテストから実行されているため、このジョブでは実行しません。

#### 既存の警告の扱い

- 既存の指摘は、同じ PR ですべて直します。修正でスクリプトの機能 (外から見た動作) は変えません。
- 指摘のとおりに直すと動作が変わる箇所は、動作を変えない別の書き方に直します。別の書き方がない行に限り、理由を書いた無効化のコメント (`# shellcheck disable=SCxxxx` と理由、PSScriptAnalyzer は `[Diagnostics.CodeAnalysis.SuppressMessageAttribute()]` と `Justification`) をその行またはその関数に付けます。
- 規則を設定ファイル (`.shellcheckrc`、PSScriptAnalyzer の設定ファイル) で全体から除外することはしません。
- 手元に `shellcheck` と PSScriptAnalyzer がないため、指摘の一覧は CI で得ます。指摘が多く、無効化のコメントが 10 か所を超える場合は、書き込みを止めて、一覧を示してユーザーに確認します。

#### 知見の反映

- `docs/ja/development.md` の「CI」の節のジョブの表に `skills` と `skills-windows` を加え、無効化のコメントの規則 (動作を変えない別の書き方を優先し、やむを得ない行だけを理由付きで無効化する) を 1 文で書きます (英語版も同様)。
- スキルの保守の節にある、`node --test` とコンテナーでの `scripts.test.sh` の説明に、CI でも実行することを加えます。

#### 受入条件

- `skills` と `skills-windows` が成功し、`build` がそれらの成功を待つ。
- 既存のスキルのテスト (Go のテストから実行するもの、`node --test`、`scripts.test.sh`) が、修正の後も成功する。
- 無効化のコメントがすべて理由を含む。

### BL-103 CIDR 規則で拒否した接続の分類

- `internal/policy` に、接続した実アドレスが規則で許可されないことを示すエラー (`policy.ErrNotAllowed` を包むエラー) を設けます。`Policy.Control` の拒否は、このエラーを返します。メッセージの文言は変えません。
- `internal/forward/spec.go` の `dialCode` は、`errors.Is(err, policy.ErrNotAllowed)` のエラーを `channel.CodeNotAllowed` に分類します (期限切れなどの判定より先に検査します)。
- `internal/forward/target.go` の接続の失敗の記録は、`CodeNotAllowed` の場合、名前による拒否と同じく、結果を `denied`、理由を `not allowed` とします。
- テスト: `internal/forward` に、`--allow-host` に CIDR 規則だけを持つポリシーで、規則の外のアドレスに解決される名前 (`policy.LookupIP` をテストで差し替え) へのローカル転送と SOCKS5 の接続を行い、bridge 側が `not_allowed` を受け取り、SOCKS5 の応答が 0x02 になり、操作ログの記録が `denied` になることを確かめるテストを加えます。

#### 知見の反映

`docs/ja/reference.md` の、CIDR 規則を実アドレスにも適用する記述に、拒否が「許可されていない」(not_allowed、SOCKS5 は 0x02) として報告されることを加えます (英語版も同様)。

#### 受入条件

- 追加したテストが全 OS の CI で成功する。修正前の実装では、分類が `failed` になって失敗する。

### BL-104 exec_sudo の伏せ字のテスト

- `internal/server/progress_redact_test.go` の補助関数 `progressMessages` に、呼び出すツールの名前を引数として加えます。既存のテストは `exec_run` を渡します。
- `exec_sudo` に `password` を渡し、そのパスワードを含む行を出力して 2.5[s] 待つコマンドを実行し、進捗の通知がパスワードを含まず、`[REDACTED]` を含む最後の行を示すことを確かめるテスト `TestSudoProgressIsRedacted` を加えます。`sudo -n true` が失敗する環境と Windows では、テストを省略します。

#### 受入条件

- 追加したテストが CI の ubuntu-latest で実行されて成功する (省略されていないことを `-v` の出力で確かめる)。
- 伏せ字の処理 (`internal/tools/system.go` の `prog.mask` の差し替え) を一時的に外すと失敗することを、手元または CI で確かめる。

### BL-020 切断後に残るプロセスの終了

#### プロセス グループの記録

- `internal/proc` に、起動したプロセス グループを記録する型 `Groups` を設けます。`server.New` が 1 つ作り、ジョブの管理 (`jobs.Manager`) と、ツールの依存 (`tools.Deps`) に渡します。
- `proc.Run` (`exec_run`、`exec_sudo`、`env_init`、`--init-command`、管理ツールのコマンド) と、ジョブの起動は、プロセスの起動の直後に、そのプロセス グループの ID (先頭のプロセスの PID) を `Groups` に記録します。`proc.Run` は、記録のために `cmd.Run` を `cmd.Start` と `cmd.Wait` に分けます。`proc.Options` に `Groups` を加え、未設定 (nil) なら記録しません。
- PTY のジョブは、端末のセッションの ID (先頭のプロセスの PID) として記録します。
- 記録は、記録時と終了時に、グループやセッションに属するプロセスが残っていないものを取り除きます (`kill(-pgid, 0)` が `ESRCH`、セッションは後述の走査で 0 件)。

> [!IMPORTANT]
> プロセス グループの ID は、グループのプロセスがすべて終わると、別のプロセスの PID として再び使われる場合があります。記録した ID が空になった時点で取り除くことで、無関係なグループへ `SIGKILL` を送る危険を小さくします。空になってから取り除くまでの間に ID が再利用される可能性は残ります。

#### 終了させる時点

Table: 残ったプロセスを終了させる時点

| 時点 | 終了させる範囲 |
| --- | --- |
| セッションの終了 (`server.New` の後始末: 切断、サーバーの終了) | `jobs.StopAll` の後に、`Groups` に記録したすべてのグループとセッション |
| 終了済みのジョブへの `job_stop` (`signal` が `kill`) | そのジョブのグループ (PTY はセッション) |
| 実行中のジョブへの `job_stop` (`kill`)、タイムアウト、キャンセル | 現在どおり先頭のプロセスのグループ。PTY はセッション |
| 先頭のプロセスの終了 (`exec_run` の完了など) | 終了させない (セッション中は動き続ける) |

- グループの終了は `kill(-pgid, SIGKILL)` です。
- セッションの終了は、Linux では `/proc` を走査して、セッションの ID が一致するプロセスすべてへ `SIGKILL` を送ります。走査と送信を、該当するプロセスがなくなるまで最大 5 回繰り返します。Linux 以外の Unix (macOS) では、グループの終了だけを行います。
- Windows は Job Object で対策済みのため、`Groups` は何もしません。

#### /proc の読み取りの共通化

`internal/tools/processes_linux.go` の `readStat` と `procPIDs` を、新しいパッケージ `internal/procfs` (Linux 専用) へ移します。`procfs` の `Stat` は、プロセス グループの ID とセッションの ID も返します。`proc_list` と `proc_kill` の `tree` は、この共通の処理を使います。

#### テスト

Linux で次を確かめるテストを加えます (`internal/server` と `internal/jobs`)。

- `exec_run` で `sleep 300 & echo $!` を実行して PID を得た後、セッションを閉じると、そのプロセスが終了している。
- 終了済みのジョブ (`job_start` で `sleep 300 & echo $!`) に `job_stop` を送ると、残ったプロセスが終了する。
- PTY のジョブで `set -m` によって別のグループに置いたプロセスが、`job_stop` で終了する。
- セッション中は、`exec_run` で起動した背景のプロセスが動き続ける。

#### 知見の反映

- `docs/ja/reference.md` の「終了のさせ方」の表の Linux の行を、起動したグループ (PTY はセッション) を記録し、セッションの終了時と終了済みのジョブへの `job_stop` でも終了させる仕様に書き換えます。捕捉できないプロセスは、`setsid` などで別のグループやセッションへ離脱したもののままです。macOS の PTY ジョブはグループだけを終了させることを制限として書きます。
- `docs/ja/user-guide.md` の切断時の後始末の表と、ジョブのヘルプ (`internal/tools/help/jobs.md`) に、`&` で起動した背景のプロセスは切断まで動き続け、切断で終了することを書きます。
- 英語版も同様に更新します。
- `proc.Groups` のコメントに、記録の目的 (`os/exec` が先頭のプロセスの終了後にグループへ触れないこと) と、ID の再利用の危険を書きます。

#### 受入条件

- 追加したテストが CI の ubuntu-latest で成功し、修正前の実装では失敗する。
- 既存の `exec_run`、ジョブ、PTY のテストと、`proc_list`、`proc_kill` のテストが全 OS で成功する。
- `exec_run` の終了コードと出力の取得が変わらない。

### BL-023 制御フレームの送信

#### 保留リスト

- `internal/channel` の `Conn` に、制御フレームの保留リスト (排他制御付きの可変長の列と、書き込み側を起こす通知) を設けます。
- `emit` は、セッションが続いている限り失敗せず、保留リストの末尾に追加して戻ります。セッションの終了後は、現在どおり `io.ErrClosedPipe` を返します。
- 書き込み側 (`writer`) は、保留リスト、`window` フレーム (後述)、優先キュー `high`、データ用のキュー `data` の順に送ります。
- `emit` の失敗を受けてセッションを閉じていた箇所 (`streamConn.Close`、`Dial` の取り消し、`Unlisten`、`open_result` と `listen_result` の応答) は、セッションの終了後の失敗だけを扱う形にします。

#### window フレームの合算

- 受信の処理 (`stream.receive`) は、読み進めた量を、ストリームごとの返す量に加算し、書き込み側に通知するだけにします。`window` フレームを送り終えるまで待ちません。
- 書き込み側は、返す量が 0 でないストリームごとに、その時点の合計で 1 つの `window` フレームを作って送り、返す量を 0 に戻します。合計は相手の受信の枠 (`windowSize`) を超えないため、相手の検査 (`handleWindow`) に収まります。
- 閉じたストリームの返す量は捨てます。

> [!NOTE]
> 保留リストの長さは、ストリームの上限 (64) と転送の上限の和程度に収まります。`window` フレームはストリームごとに最大 1 件しか送信待ちになりません。フレームの形式は変えないため、旧版の相手とも接続できます。

#### テスト

- 48 本のストリームで受信し、相手への書き込みを 1 メッセージあたり 20[ms] 遅らせた状態で、すべてのストリームを閉じても、`Close` がエラーを返さず、セッションが続くことを確かめます (対策元の再現手順)。
- 多数の受信中のストリームがあるときに、`window` フレームが合算され、転送が最後まで完了することを確かめます。

#### 知見の反映

`channel.go` の `emit` と `writer` のコメントに、制御フレームを混雑で失わない理由と送信の優先順位を書きます。文書の変更はありません。

#### 受入条件

- 追加したテストが全 OS の CI で成功し、修正前の実装では `control queue full` でセッションが終わって失敗する。
- 既存の `internal/channel`、`internal/forward`、`internal/clientproxy`、`internal/remotedns`、`internal/bridge` のテストが成功する。

### BL-024 ストリームの中断の伝達

#### 相手が閉じたストリームの解体

相手から `close` を受けたストリームは、次のとおり扱います。

- 書き込み: 送信の処理 (`transmit`) を止め、送信側のパイプを閉じます。保留中と以後の `Write` は、すぐにエラーを返します (中断なら `ErrAborted`、それ以外は `io.ErrClosedPipe`)。
- 読み取り: 受信済みのデータをすべて渡した後に、正常な終了なら EOF を、中断なら `ErrAborted` を返します。
- 枠の回収: 受信済みのデータを渡し終えた時点で、ストリームを接続の一覧から外し、ストリームの上限 (64) の枠を空けます。アプリケーション側の `Close` は、その後も安全に呼べます。

#### 中断の伝え方

- `close` フレームの既存の `error` フィールドに、中断を示す値 `aborted` (新しい定数 `CodeAborted`) を入れて送ります。値のない `close` は、現在どおり正常な終了です。
- 受け取った `close` の `error` が空でなければ、中断として扱います。旧版の相手は `close` の `error` を読まないため、今と同じく EOF として扱います。
- `streamConn` に `Abort()` を加えます。`Abort` は、ストリームを止め、中断の値付きの `close` を送ります。
- `channel` パッケージに `ErrAborted` を設けます。`errors.Is(err, channel.ErrAborted)` で判定できます。

#### 中継 (Relay) での伝達

- `Relay` は、一方の読み取りが EOF 以外のエラー (TCP の RST など) で終わった場合、もう一方を中断で閉じます。ストリームを中断で閉じるときは `Abort` を、TCP 接続を中断で閉じるときは `SetLinger(0)` の後に `Close` を呼び、RST を送ります。TLS などで包んだ接続は、元の TCP 接続を取り出して設定します。取り出せない接続は、現在どおり `Close` で閉じます。
- ストリームの読み取りが `ErrAborted` で終わった場合も、相手の TCP 接続を同じく RST で閉じます。
- アイドルの制限 (`Idle`) と、片方向の終了後の待機 (`Linger`) で閉じる場合は、現在どおり通常の `Close` とします。

#### テスト

- 相手が `close` したとき、書き込み待ちの `Write` がすぐに戻り、受信済みのデータを読み切った後に `Active()` が 0 になることを確かめます。対策元の再現手順 (ローカル転送で大きなデータを取得中にクライアントが中断する) で、中継が止まり、5[s] 以内に枠が空くことを確かめます。
- `Abort` したストリームの相手は、受信済みのデータを読み切った後に `ErrAborted` を受け、`Close` したストリームの相手は EOF を受けることを確かめます。
- ポート転送で、接続先のサーバーが RST で切ると、手元のクライアントの TCP 接続も RST (読み取りのエラー) で終わり、逆向きも同様であることを確かめます。
- HTTP のプロキシの応答の後の `Close` (`half_close` のない `close`) が、中断として扱われないことを確かめます。

#### 知見の反映

- `docs/ja/reference.md` のポート転送の節に、途中で切れた接続は相手へも接続の強制切断 (RST) として伝わり、正常な終了と区別されることを書きます。相手が旧版の `remote-hands` の場合は、正常な終了 (FIN) として伝わることを制限として書きます (英語版も同様)。
- `protocol.go` の `close` フレームの説明のコメントに、`error` の意味を書きます。

#### 受入条件

- 追加したテストが全 OS の CI で成功する。修正前の実装では、書き込み待ちが解除されないこと、または中断が EOF になることで失敗する。
- 既存の多重化チャネルを使うパッケージのテストが成功する。

### BL-031 一覧と検索の出力の制限

#### 対象のツールと共通の規則

`fs_list`、`search_grep`、`search_find`、`fs_manifest`、`reg_read` に、次の規則を共通の補助関数 (`internal/tools` の出力の予算の型) で適用します。

- 走査しながら、結果の 1 件ごとに JSON にしたときのバイト数を積算します。合計が出力の上限 (`--max-output`、既定 64[KiB]) を超える件に達したら、その件を含めずに止め、`truncated: true` を返します。最初の 1 件は、上限を超えても返します。
- 入力に `offset` (先頭から読み飛ばす件数、既定 0) を加えます。走査は毎回最初からやり直し、`offset` 件を読み飛ばしてから結果に加えます。
- 出力に `next_offset` を加え、`truncated` が `true` のときだけ返します。値は、次に読む件の位置 (`offset` + 返した件数) です。
- `truncated` の説明は、件数の上限または出力の上限で止まったこと、`offset` に `next_offset` を渡すと続きを読めることを示します。

#### ツールごとの件の数え方と上限

Table: ツールごとの件と上限

| ツール | 件 | 件数の引数 (既定 → 上限) | 補足 |
| --- | --- | --- | --- |
| `fs_list` | エントリ | `max_entries` (1000 → 10000) | |
| `search_grep` | `content` は一致行、`files` と `count` はファイル | `max_matches` (200 → 2000) | `context`、`before`、`after` の上限は 50 行 |
| `search_find` | パス | `max_results` (1000 → 10000) | `sort: mtime` では、並べ替えの後に `offset` を適用 |
| `fs_manifest` | ファイル | `max_files` (2000 → 20000) | bridge からの呼び出しは制限を免除 |
| `reg_read` | サブキーの名前、続いて値 | なし | 大きな値は切り詰める |

- 上限を超える引数は、エラーにせず上限に切り詰めます (`clampMax`)。切り詰めはヘルプとリファレンスに書きます。
- `search_grep` の `files_scanned`、`files_matched` などの集計は、止めた時点までの値です (現在どおり)。

#### fs_manifest の bridge の免除

`fs_manifest` は、bridge からの呼び出し (`fromBridge(req)`) では、バイト数の制限と `max_files` の上限を適用しません。bridge の出力はエージェントのコンテキストに入らないためです。bridge は現在どおり `max_files: 1000000` で呼びます。

#### reg_read

- `value` を省略した場合、サブキーの名前の一覧と値の一覧を、この順につなげた列として件を数え、`offset` と `next_offset` を適用します。出力に `truncated` と `next_offset` を加えます。
- 1 つの値のデータが出力の上限の半分を超える場合は、データを切り詰めて `data_truncated: true` を付けます。文字列は UTF-8 の文字の境界で、`REG_MULTI_SZ` は後ろの要素を除いて、バイナリは base64 にする前のバイト列で切り詰めます。`value` を指定した場合も同じです。

#### テスト

- 長い名前のファイルを 2000 個置いたディレクトリで、既定の引数の `fs_list` の出力が上限以下になり、`truncated` と `next_offset` が返り、`offset` で続きを読むと全件を重複なく得られることを確かめます。`search_find`、`search_grep` (`content` と `files`)、`fs_manifest` も同様に確かめます。
- 上限を超える件数の引数と、51 行以上の前後の行数が切り詰められることを確かめます。
- 出力の上限を小さくしたサーバーで、bridge の `transfer_pull` が多数のファイルを含むディレクトリを取得できることを確かめます。
- Windows で、`HKCU` の下のテスト用のキーに多数の値と大きな値を作り、`reg_read` の `truncated`、`next_offset`、`data_truncated` を確かめます (windows-latest の CI)。

#### 知見の反映

- `docs/ja/reference.md` の 5 つのツールの引数と出力の表に、`offset`、`next_offset`、引数の上限、`truncated` の意味の変更を反映します (英語版も同様)。
- ヘルプの `limits.md` (出力の上限で止まり、`offset` と `next_offset` で続きを読むこと)、`search.md`、`admin.md` (`reg_read`) と、ファイルのヘルプを更新します。
- `docs/ja/development.md` の設計規約の「共通部品の再利用」に、一覧や検索の出力を上限に収める共通の補助関数を加えます。

#### 受入条件

- 追加したテストが全 OS (`reg_read` は Windows) の CI で成功する。
- 既定の引数での 5 つのツールの出力が、出力の上限を超えない。
- bridge のファイル転送の既存のテストが成功する。

## 範囲外と残課題

- 対策元の残課題一覧のうち、この案件の範囲外の 75 件は、この案件の残課題一覧 (`261203-remediation-phase2-backlog.md`) に転記します。
- BL-105 の調査で見つかった、ほかの時間に依存するテストの一覧を、残課題として記録します。
- 作業中に見つかった範囲外の不具合は、対策せずに残課題として記録します。

## 全体の受入条件

- 9 件の課題のブランチが、それぞれ CI の全ジョブの成功の後に `main` へマージされ、ブランチが削除されている。
- 各課題の受入条件を満たしている。
- 文書の検証状況が、CI の結果と一致している (未検証の記述が残っていない、または残る理由が残課題に記録されている)。
- 対策元の残課題一覧の 9 件の状態が「対応済み」になり、対処の内容と確認の結果が記録されている。
- この案件の残課題一覧が作成され、範囲外の項目と新たな気付きが記録されている。
