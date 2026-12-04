<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-04 08:04:12 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53UEPtP1wYgwi5Bc6WA
稼働 OS: Windows
上流文書: 261204-remediation-phase3-overview.md (全体管理文書)、261204-remediation-phase3-discussion.md (検討用 Markdown)、261204-remediation-phase3-lightadr.md (簡易 ADR)、../past/261203-remediation-phase2-backlog.md (対策元の残課題一覧)。いずれも削除されている場合があります。
下流文書: 261204-remediation-phase3-backlog.md (この案件の残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。全体管理文書の作業 WBS の `← **CURRENT**` の項目から再開します。この最終仕様は、第 2 ゲートで承認を受けるまで、対象成果物の変更の根拠にしないでください。承認後は、「作業の進め方」の順序と、各課題の仕様に従って実施します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261204 残課題対策 第 3 期 最終仕様

## 目的と範囲

前案件の残課題一覧 (76 件) のうち、規模が小さく、CI で修正前に失敗するテストを書ける不具合 11 件 (BL-021、BL-022、BL-025、BL-029、BL-030、BL-032、BL-033、BL-038、BL-040、BL-067、BL-073) を、回帰テストと文書の更新を付けて対策します。範囲外の 65 件は、この案件の残課題一覧へ転記します。

各課題の方針は、理想の最終形を優先し、既存の呼び出し方やファイルの形式との互換性は維持せず、より効率的な実装を目指す基準で定めています。そのため、次の 3 点は、利用者から見て互換性のない変更です。

- `svc_control` から `status` の操作を削除し、状態の取得を新しいツール `svc_status` に移します (BL-038)。
- `remote-hands call` の `KEY=@-` は、`-` という名前のファイルではなく、標準入力を読みます (BL-040)。
- VS Code Remote-SSH スキルの `authorize.sh` の呼び出し方を、サブコマンドの形に変えます (BL-073)。

> [!NOTE]
> この仕様の行番号と関数名は、読み取りによる調査に基づきます。各課題の実装の前に、対象のコードを読み直します。不具合の課題は、回帰テストを先に書き、修正前の実装で失敗することを確かめてから修正します。Linux と macOS に固有の動作は、テストを追加して CI で確かめます。実装がこの仕様と合わない場合は、書き込みを止めて、ユーザーに確認します。

## 作業の進め方

### ブランチとマージ

- 課題ごとに、`main` から `fix/bl-NNN-<要点>` のブランチを作り、1 ブランチで 1 課題、1 コミットとします。例外として、BL-029 と BL-030 は 1 つのブランチ (`fix/bl-029-030-fs-read`) と 1 つのコミットで対策します。
- 課題は 1 件ずつ、次の順序で進めます。前の課題のマージが完了してから、次のブランチを更新後の `main` から作ります。
- 各ブランチは、`gh pr create` で PR を作り、CI (`ci.yml`) の全ジョブが成功した後、`gh pr merge --merge --delete-branch` でマージ コミットを作り、ブランチを削除します。この一連の作業は、エージェントが行います。
- CI が失敗した場合は、同じブランチで修正して再度 push します。原因が仕様の判断を要する場合は、作業を止めて、ユーザーに確認します。
- 修正前の実装でテストが失敗することを CI で確かめる場合は、一時的なコミットを使い、確認後に作業ブランチから取り除きます。
- 検討文書 (`docs/prompts/current/` の `261204-remediation-phase3-*`) と対策元の一覧の更新は、全課題のマージの後に `docs/remediation-phase3-records` のブランチで 1 回だけコミットし、同じ方法でマージします。作業中は、未追跡または未コミットのままにします。

### 課題の順序

変更の小さい課題から進め、同じパッケージを変更する課題を続けます。BL-021 は、BL-022 (ジョブの終了) の後に置きます。

| 順 | 課題 | ブランチ | 主な変更先 |
| --- | --- | --- | --- |
| 1 | BL-025 | `fix/bl-025-cancel-listen` | `internal/channel/listen.go` |
| 2 | BL-040 | `fix/bl-040-call-file-values` | `internal/cli` |
| 3 | BL-029、BL-030 | `fix/bl-029-030-fs-read` | `internal/tools/files.go` |
| 4 | BL-032 | `fix/bl-032-linked-roots` | `internal/tools/search.go`、`internal/bridge/transfer.go` |
| 5 | BL-033 | `fix/bl-033-grep-long-lines` | `internal/tools/search.go` |
| 6 | BL-038 | `fix/bl-038-svc-status` | `internal/tools/admin*.go`、`internal/tools/tools.go` |
| 7 | BL-022 | `fix/bl-022-signals` | `cmd/remote-hands`、`internal/jobs` |
| 8 | BL-021 | `fix/bl-021-sudo-kill` | `internal/proc`、`internal/tools` |
| 9 | BL-067 | `fix/bl-067-extension-record` | `.agents/skills/remote-hands-code-server`、`.github/workflows/ci.yml` |
| 10 | BL-073 | `fix/bl-073-authorize-keys` | `.agents/skills/remote-hands-vscode-remote-ssh` |

Table: 課題の順序

### 各課題に共通の要件

- 動作や仕様を変える課題は、`docs/ja/` を先に編集し、同じコミットで `docs/en/` へ反映します。ツールのヘルプ (`internal/tools/help/*.md`) とスキーマの説明 (`jsonschema` タグ)、スキルの `SKILL.md` も、実装と同じコミットで更新します。
- 文書には、現在の最終的な仕様、検証状況 (検証済 / 未検証、方法と環境)、制限だけを書きます。作業の日付や経緯、以前の動作は書きません。CI で確かめる動作は、その課題の CI が成功するまで「未検証」とし、成功を確かめてから「検証済」に書き換えます (同じコミットを修正して push します)。
- ファイルは、UTF-8、BOM なし、LF で書きます。
- ビルドの確認には、`go build ./...` または `go vet ./...` を使い、リポジトリのルートに実行ファイルを作りません。
- 各課題のコミットの前に、`go vet ./...` (Windows、Linux、macOS 向け)、`gofmt -l cmd internal`、`go test ./...` を実行します (Windows)。スキルの課題は、`sh -n` (または `bash -n`) と、該当するテストも実行します。
- 多重化チャネルの通信の形式 (フレームの種類、チャネルの版、機能の名前) は変えません。新版と旧版の `remote-hands` は、どの組み合わせでも接続できます。

## 課題ごとの仕様

### BL-025 取り消したリモート転送の後始末

#### 取り消しの処理

bridge の `Conn.Listen` (`internal/channel/listen.go`) は、`listen` を送った後にコンテキストが取り消されると、次のように処理します。

1. 待ち合わせの記録 (`listens`) を消し、転送の受け付け (`forwards`) を無効にします (今までどおり)。
2. 転送の ID を、取り消した ID の集合 (`Conn` の新しいフィールド) に加えます。
3. `unlisten` を送ります。接続先はフレームを届いた順に処理するため、待ち受けに成功していれば閉じ、失敗していれば何もしません。

`listen` の送信に失敗した場合は、`unlisten` を送らず、取り消した ID にも加えません。

`handleListenResult` は、待ち合わせのない結果を受け取ったとき、その ID が取り消した ID の集合にあれば、集合から消して結果を捨てます (成否を問いません)。集合にない ID の結果は、今までどおり規約違反 (`unexpected listen result`) とします。

接続先 (`handleListen`、`handleUnlisten`) は変更しません。

#### テスト

`internal/channel` のテストで、接続先の `Listen` の処理を遅らせ、bridge の `Listen` を応答の前に取り消します。次を確かめます。

- 取り消しの後に結果が届いても、セッションが閉じない (修正前は閉じる)。
- 接続先の `Unlisten` が呼ばれ、待ち受けが閉じる。
- 取り消した後も、同じ `Conn` で次の `Listen` が成功する。

#### 知見の反映

`docs/ja/port-forward.md` (と英語版) のリモート転送の節に、`forward_open` を取り消すと接続先の待ち受けも閉じることを書きます。

#### 受入条件

- 追加したテストが、修正前の実装で失敗し、修正後に成功する。
- CI の全ジョブが成功する。

### BL-040 call の値のファイルと標準入力

#### UTF-8 の検査

`remote-hands call` の `KEY=@FILE` で読んだ内容は、引数の型に関わらず、UTF-8 として正しいかを `utf8.Valid` で検査します (`internal/cli/args.go` の `buildArgs`)。不正な場合は、送信の前に、次の内容のエラーを標準エラーに出し、終了コード 2 (引数の誤り) で終わります。

```text
remote-hands call fs_write: argument content: logo.png is not valid UTF-8; send binary files with transfer_push, or pass base64 with encoding=base64
```

#### 標準入力からの値

`KEY=@-` は、標準入力の全体を、その引数の値として読みます。

- `@-` を使える引数は、1 回の呼び出しで 1 つだけです。2 つ以上の引数に `@-` を指定した場合は、引数の誤り (終了コード 2) とします。
- `--json -` と `KEY=@-` を同時に指定した場合は、引数の誤り (終了コード 2) とします。
- 読んだ値は、`@FILE` と同じく、引数の型に従って変換し、UTF-8 の検査をします。
- `-` という名前のファイルは、`@./-` で渡します。`@@` は、今までどおり `@` で始まる文字列を表します。

#### テスト

`internal/cli/args_test.go` に、次を加えます。

- 不正な UTF-8 のファイル (バイト 0x89、0xFF、0xFE を含む) を文字列と JSON の引数に渡すと、エラーになる (修正前は置換文字で成功する)。
- `KEY=@-` が標準入力を読む。`@-` の 2 回の指定と、`--json -` との併用がエラーになる。

#### 知見の反映

`docs/ja/cli-without-mcp.md` と `docs/ja/reference.md` (と英語版) の `call` の引数の表、`internal/cli/cli.go` の使い方の表示、`.agents/skills/remote-hands-cli/SKILL.md` に、`KEY=@-`、UTF-8 でないファイルの拒否と代わりの手段を書きます。

#### 受入条件

- 不正な UTF-8 のテストが、修正前の実装で失敗し、修正後に成功する。
- CI の全ジョブが成功する。

### BL-029 と BL-030 fs_read の読み取り

#### 読むファイルの種類

`fs_read` は、開く前に `os.Stat` でパスの種類を調べ、通常のファイル (`Mode().IsRegular()`) だけを読みます。ディレクトリ、FIFO、ソケット、デバイスは、開かずに `<path> is not a regular file (<種類>)` のエラーを返します。行モード、バイト モード、base64 のすべてに適用します。Linux の `/proc` と `/sys` の擬似ファイルは、通常のファイルとして読めます。

#### 終端の判定

終端 (`eof`) は、`Stat` のサイズではなく、実際の読み取りの結果で判定します。

- 行モード: 読み取りの範囲を `Stat` のサイズで区切らず、`io.EOF` まで読みます。
- バイト モードと base64: 読めたバイト数が要求より少ない、または `io.EOF` が返った場合に終端とします。要求したバイト数をちょうど読めた場合は `eof: false` とし、続きの読み取りが空で `eof: true` を返します。

出力の `size` は、今までどおり `Stat` の値を返します。スキーマの説明に「サイズを報告しないファイル (擬似ファイルなど) では 0 になる」ことを加えます。

#### 長い行

行モードは、1 行を丸ごとメモリに読みません。`bufio.Reader.ReadSlice` で読み、1 行あたり出力の上限 (`MaxOutputBytes`) までだけ保持して、残りを改行まで読み捨てます。行番号は、読み捨てた行も数えます。読み飛ばす行 (`line_start` より前) は保持しません。1 行が上限を超えた場合の出力 (切り詰めて返し、`truncated: true` と `next_line` を次の行にする) は、今までどおりです。

#### テスト

- サイズを 0 と報告するファイル (Linux の `/proc/self/status` など) を、行モードとバイト モードで読み、内容が空でないこと、終端まで読めることを確かめます (Linux。修正前は空で失敗する)。
- 改行のない、出力の上限より大きいファイルを行モードで読み、メモリを上限の数倍以上使わずに切り詰めた行を返すことを確かめます。
- FIFO (Unix) を指定すると、すぐにエラーが返ることを確かめます (修正前は戻らない。テストは期限付きで実行する)。

#### 知見の反映

`internal/tools/help/files.md` と `docs/ja/reference.md` (と英語版) の `fs_read` に、通常のファイルだけを読むこと、終端の判定、`size` の意味を書きます。

#### 受入条件

- 追加したテストが、修正前の実装で失敗し (FIFO は期限切れ)、修正後に成功する。
- CI の全ジョブが成功する。

### BL-032 起点がリンクの走査

#### 走査の規則

`search_grep`、`search_find`、`fs_manifest` (`internal/tools/search.go` の `walkFiles`) と `transfer_push` (`internal/bridge/transfer.go` の `localFiles`) は、起点がディレクトリへのリンク (シンボリック リンク、Windows のジャンクション) の場合、起点だけリンクをたどって、実体の中を歩きます。

- 起点より下のリンクは、今までどおりたどりません。
- 結果のパスは、引数に渡したパスを基準にします。例えば、`/var/www/current -> releases/42` を起点にした結果は、`/var/www/current/app.js` です。相対パス (`rel`) は、今までどおり起点からの相対です。
- 読み書きの許可の検査は、今までどおり実体のパスで行います。
- 実装は、起点が (リンクをたどって) ディレクトリの場合に、起点を開いたファイル システム (`os.DirFS(root)`) を `fs.WalkDir` で歩き、各項目のパスを起点のパスと連結する方法を基本とします。`.gitignore` の判定と除外のディレクトリの判定は、今までどおりの結果になるようにします。

#### テスト

- Unix: 起点をディレクトリへのシンボリック リンクにして、`search_grep`、`search_find`、`fs_manifest` が実体の中のファイルを返し、パスがリンクのパスを基準にしていることを確かめます。起点より下のリンクの中は歩かないことも確かめます。
- Windows: 同じことを、ジャンクションの起点で確かめます。
- `transfer_push` の `local_path` をリンクにして、ファイルが送られることを確かめます (bridge のテスト)。

いずれも、修正前の実装では 0 件で失敗します。

#### 知見の反映

`internal/tools/help/search.md`、`internal/tools/help/transfer.md`、`docs/ja/reference.md` (と英語版) に、起点のリンクはたどり、起点より下のリンクはたどらないことを書きます。

#### 受入条件

- 追加したテストが、修正前の実装で失敗し、修正後に成功する (Linux、macOS、Windows の CI)。
- CI の全ジョブが成功する。

### BL-033 search_grep の長い行

#### 照合の規則

`search_grep` の `grepFile` は、`bufio.Scanner` をやめ、`bufio.Reader` で行を読みます。1 行が 1[MiB] を超える場合は、先頭の 1[MiB] だけで照合し、残りを改行まで読み捨てて、次の行から走査を続けます。行番号は、長い行も 1 行として数えます。照合の結果に示す行の内容 (`text`) は、今までどおり短く切り詰めます。前後の行 (`context`) も同じ規則です。複数行モード (`multiline`) は対象外です (ファイル全体を読む別の経路のため)。

#### 出力

`SearchGrepOutput` に、`long_line_files` (整数、0 の場合は省略) を加えます。1[MiB] を超える行があり、その行の 1[MiB] より後ろを照合しなかったファイルの数です。スキーマの説明は次のとおりです。

```text
files with a line longer than 1 MiB; only the first 1 MiB of such lines was matched
```

#### テスト

10 行目に 2[MiB] の行を置き、その後ろの行の語と、長い行の先頭部分の語を検索します。両方が見つかり、`long_line_files` が 1 であることを確かめます (修正前は後ろの行が見つからない)。

#### 知見の反映

`internal/tools/help/search.md` と `docs/ja/reference.md` (と英語版) の `search_grep` の制限の記述を、この規則と `long_line_files` に書き換えます。

#### 受入条件

- 追加したテストが、修正前の実装で失敗し、修正後に成功する。
- CI の全ジョブが成功する。

### BL-038 サービスの状態の取得

#### svc_status

読み取り専用のツール `svc_status` を加えます (`internal/tools/admin.go`、グループは `svc_control` と同じ)。

- 注釈は `readOnly()` です。`--read-only` でも公開され、`--confirm destructive` の承認の対象になりません。
- 入力は `name` (必須)、`user` (Linux: `systemctl --user`)、`sudo` (Linux: `sudo -n` で実行) です。
- 出力は、今の `svc_control` の `status` の出力と同じ (`service`、`properties`、`status_text`) です。
- 実装は、今の `controlService` の `status` の処理を、`svc_status` の処理として切り出します。

#### svc_control

- `action` から `status` を削除し、`action` を必須にします (既定値をなくします)。`status` を指定した場合は、`svc_status` を案内するエラーを返します。
- 読み取り専用の分岐 (`--read-only` で `status` だけを許す処理) を削除します。`svc_control` は、今までどおり `--read-only` では公開されません。
- 操作の後の状態を返す動作は変えません。

#### テスト

- `internal/server/features_test.go`: `--read-only` で `svc_status` が公開され、`svc_control` が公開されないことを確かめます。
- `--confirm destructive` で、`svc_status` が承認を求めないことを確かめます。
- Linux: `svc_status` が、存在するユニット (CI のランナーのサービス) の状態を返すことを確かめます (`internal/tools/admin_linux_test.go`)。
- `svc_control {action: status}` がエラーになることを確かめます。

#### 知見の反映

`internal/tools/help/admin.md`、`overview.md` (手順 6)、`windows.md`、`commands.md`、`jobs.md` のうち `svc_control` の `status` を案内している箇所と、`docs/ja/reference.md`、`user-guide.md`、`operations.md`、`development.md`、`README.md` (と英語版) を、`svc_status` に書き換えます。

#### 受入条件

- `--read-only` で `svc_status` を呼べる。追加したテストが、修正前の実装で失敗し (`svc_status` がない)、修正後に成功する。
- CI の全ジョブが成功する。

### BL-022 シグナルによる終了と後始末

#### シグナル

- 接続先の `run` (`cmd/remote-hands/main.go`) は、`SIGINT`、`SIGTERM` に加えて `SIGHUP` を受け取り、同じく後始末をして終了します。
- Unix では、起動の直後に `SIGPIPE` を無視します (`signal.Ignore`)。標準出力や標準エラーへの書き込みが壊れたパイプに当たった場合は、書き込みのエラーになり、通常の終了の経路で後始末をします。Unix だけのファイル (`//go:build !windows`) に置きます。

#### ジョブの一括終了

`jobs.Manager.StopAll` は、全ジョブの取り消しとプロセス グループの終了を先に行い、その後、共通の期限 (今の 1 件あたりの待ち時間と同じ値) で全ジョブの終了を 1 回だけ待ちます。

#### テスト

- Unix: テスト用に起動した `remote-hands` の子プロセスに `SIGHUP` を送り、後始末 (ジョブで起動したプロセスの終了) が行われることを確かめます (修正前は後始末をせずに終了する)。
- Unix: 標準出力を閉じたパイプにして書き込ませ、プロセスが `SIGPIPE` で終わらず、後始末をすることを確かめます。
- `StopAll` が、終了の遅いジョブ 3 件を、1 件分の待ち時間で終えることを確かめます。

#### 知見の反映

`docs/ja/user-guide.md` または `operations.md` (と英語版) の、切断時の後始末の説明に、`SIGHUP` と `SIGPIPE` の扱いを加えます。該当する記述がない場合は、切断時の後始末を説明している節に 1 文を加えます。

#### 受入条件

- 追加したテストが、修正前の実装で失敗し、修正後に成功する (Linux、macOS の CI)。
- CI の全ジョブが成功する。

### BL-021 sudo のコマンドの終了

#### 再現の確認

最初に、修正前の実装で次のテストを CI (ubuntu-latest。パスワードなしの sudo がある) で実行します。

- `exec_sudo` で、自分の PID を出力してから 30[s] 眠るコマンドを `timeout_sec: 1` で実行し、呼び出しが戻るまでの時間と、出力した PID のプロセスが残っていないことを確かめます。
- 同じことを、キャンセルと、切断時の終了 (`Groups.KillAll`) でも確かめます。

テストが失敗すれば再現とし、次の修正を行います。テストが成功すれば (再現しなければ)、回帰テストだけを加えて対策を終え、結果を対策元の一覧と全体管理文書に記録します。

#### 終了の経路

- `proc.Options` に、終了のための昇格の手段 (sudo のコマンドの前置部分と環境変数) を指定するフィールドを加えます。`exec_sudo` は、パスワードがあれば `sudo -A` と askpass の環境変数を、なければ `sudo -n` を指定します。管理ツールの `sudo: true` (`runTool`) は `sudo -n` を指定します。
- 昇格の手段が指定されたコマンドは、タイムアウトとキャンセルで、一般ユーザーの kill を試さず、`<前置部分> kill -KILL -- -<pgid>` で終了させます (`cmd.Cancel`)。この kill のコマンドは、短い期限 (5[s]) で実行します。
- プロセス グループの記録 (`proc.Groups`) にも、昇格の手段を記録します。切断時の終了 (`KillAll`) と、終了済みのジョブへの `job_stop` では、`sudo -n kill` を使います。askpass は呼び出しの終了時に片付けるため、切断時にはパスワードを使えません。

#### 終了できない場合

終了の処理の後、2[s] (今の `waitDelay` と同じ) を待ってもコマンドが終わらない場合は、待つのをやめて結果を返します。

- `proc.Result` に、`left_running` (真偽値、偽の場合は省略) と `pid` (整数、`left_running` が真の場合だけ) を加えます。スキーマの説明は「the command could not be terminated and may still be running on the host as this pid」とします。
- `timed_out` または `cancelled` は、今までどおり設定します。
- 終わらなかったプロセスの回収 (`Wait`) は、呼び出しの外で続けます。

#### 知見の反映

`docs/ja/user-guide.md` (sudo のコマンドの終了の記述) と `docs/ja/reference.md` の `exec_sudo` と管理ツールの `sudo` (と英語版)、`internal/tools/help/` の該当箇所に、sudo のコマンドを sudo 経由の kill で終了させること、`left_running` と `pid`、切断時は `sudo -n` を使うためパスワードが必要な接続先では終了できない場合があること、`use_pty` が有効な場合の制限 (CI の結果に基づく) を書きます。

#### 受入条件

- 再現した場合: 追加したテストが、修正前の実装で失敗し、修正後に成功する (ubuntu-latest)。
- 再現しなかった場合: 回帰テストが成功し、その結果を記録する。
- CI の全ジョブが成功する。

### BL-067 既定の拡張機能の適用の記録

#### 記録の形式

適用済みの印 (`.remote-hands-code-server-defaults`) の中身を、適用した既定の拡張機能の ID の一覧 (1 行に 1 つ、UTF-8、LF) にします。今の空の印は、記録のない一覧として扱います。

#### install の処理

Linux (`scripts/linux/install.sh`) と Windows (`scripts/windows/install.ps1`) で、次のとおりにします。

1. 記録 (印) を読みます。ない場合は空の一覧とします。
2. 一覧 (`resolved-extensions.txt`) の各拡張機能について、ID が記録にあれば省きます (利用者が削除した拡張機能を戻さないため)。記録になければ、導入済みでなければ導入し、記録に ID を追記します。ID の比較は、大文字と小文字を区別しません。
3. `# skipped` の行の拡張機能は、記録に追記しません。次の `install` で、配布物に含まれていれば導入します。省いた拡張機能があれば、その旨を出力します。

記録の追記は、1 件の導入に成功するたびに行います。途中で失敗しても、成功した分の記録は残ります。

Linux の処理は、テストできるように、`scripts/lib/` の関数に切り出します (code-server の CLI の呼び出しを差し替えられるようにします)。

#### テスト

`.agents/skills/remote-hands-code-server/tests/` に、シェルのテストを加えます。code-server の CLI をスタブに差し替え、次を確かめます。

- `# skipped` の拡張機能は記録されず、その拡張機能を含む配布物で再び `install` すると導入される (修正前は印があるため導入されない)。
- 記録にある拡張機能は、導入されていなくても導入しない。
- 空の印は記録なしとして扱われる。

CI の `skills` ジョブで、このテストを Oracle Linux 8 と 10 のコンテナーで実行します。Windows (`install.ps1`) は、PSScriptAnalyzer の検査だけで、動作の自動テストはありません。

#### 知見の反映

`docs/ja/code-server.md` (と英語版) の印の説明 (既定の拡張機能を適用する条件、既定の状態に戻す方法) と、`SKILL.md` の該当箇所を、記録の形式に合わせて書き換えます。

#### 受入条件

- 追加したテストが、修正前の実装で失敗し、修正後に成功する (Oracle Linux 8 と 10)。
- CI の全ジョブが成功する。Windows の動作は未検証として、この案件の残課題一覧に記録する。

### BL-073 鍵の登録の指定の形

#### 指定の形

`.agents/skills/remote-hands-vscode-remote-ssh/scripts/linux/authorize.sh` を、次のサブコマンドの形にします。

```text
authorize.sh add "PUBLIC_KEY_LINE"     鍵を追記する (鍵の種類と本体が同じ鍵は重複させない)
authorize.sh remove "PUBLIC_KEY_LINE"  鍵の種類と本体が同じ鍵を削除する
authorize.sh list                      登録されている鍵の指紋を表示する
```

- どのサブコマンドも、最後に、登録されている鍵の数とホスト鍵 (`host key: ...`) を表示します。ホスト鍵は、今までどおり最初の実行で作ります。
- 引数なしと、不明なサブコマンドは、使い方を表示して終了コード 2 で終わります。
- `add` の鍵の検査 (1 行であること、OpenSSH の公開鍵の形式、`ssh-keygen -l` で読めること) は、今までどおりです。
- `remove` で最後の鍵を削除した場合は、`authorized_keys` を空のファイルとして残します。`start.sh` は、鍵のない状態では起動せず、`add` を案内します。
- `authorized_keys` の書き換えは、一時ファイルに書いてから置き換えます。権限は、ディレクトリが 700、ファイルが 600 のままです。

#### テスト

`tests/scripts.test.sh` の `authorize.sh` のテストを書き換え、次を確かめます。

- 2 つの鍵を `add` すると、両方が残る (修正前は 1 つ目が消える)。同じ鍵の 2 回目の `add` で重複しない。
- `remove` で指定した鍵だけが消える。
- `list` が鍵の指紋とホスト鍵を表示する。引数なしがエラーになる。

#### 知見の反映

`SKILL.md` の手順 4.2 とスクリプトの表、`docs/ja/vscode-remote-ssh.md` (と英語版) の鍵の登録の手順を、サブコマンドの形と、マシンごとに鍵を追記できること、`remove` で削除できることに書き換えます。

#### 受入条件

- 追加したテストが、修正前の実装で失敗し、修正後に成功する (Oracle Linux 8 と 10)。
- CI の全ジョブが成功する。

## 範囲外と残課題

- 対策元の 76 件のうち、範囲外の 65 件は、この案件の残課題一覧 (`261204-remediation-phase3-backlog.md`) へ転記します。
- 作業中に判明した事項と、CI で確かめられなかった範囲 (BL-067 の Windows の動作など) は、同じ残課題一覧に記録します。

## 全体の受入条件

- 10 本の PR がすべてマージされ、課題のブランチが削除されている。
- 各課題の受入条件を満たす。
- 変更した文書に、CI の成功を確かめた後も「未検証」のまま残る記載がない (CI で確かめられない範囲を除く)。
- 対策元の一覧の 11 件の状態と対処が記録され、範囲外の 65 件が、この案件の残課題一覧へ転記されている。
