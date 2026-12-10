<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-10 10:26 JST
最終更新エージェント: claude code (back-main-wsl、session_01KJc53QAim6qMCffmtcktoD)
稼働 OS: Linux (WSL)
上流文書: 261210-backlog-iteration5-overview.md (全体管理文書)、261210-backlog-iteration5-discussion.md (検討用 Markdown、合意版 4)、261210-backlog-iteration5-lightadr.md (簡易 ADR)、261208-backlog-iteration4-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: 261210-backlog-iteration5-backlog.md (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。全体管理文書の再開手順に従ってください。この文書は、第 2 ゲートで承認された後に限り、対象成果物の変更の根拠になります。
-->

# 261210 残課題対策 5 最終仕様

ファイル名: `261210-backlog-iteration5-design.md`

この文書は、対策元の残課題一覧の 6 件 (BL-154、BL-156、BL-157、BL-158、BL-159、BL-160) の対策と、BL-153 を閉じるときの文書の記載の最終仕様です。第 1 章は共通の進め方、第 2 章から第 5 章は課題ごとの仕様、第 6 章はリリース、第 7 章は知見の反映計画、第 8 章は残課題一覧の扱いです。

確認で決まっていない細部のうち、慣例や既存の実装から選べるものは、この文書が選んだ内容を「設計の選択」と書き、第 9 章に一覧にしています。行番号は `main` の `60615cd` のものです。作業の時点の行は、内容で探します。

## 1. 共通の進め方

### 1.1. 役割と委譲

作業の立案、管理、レビューは claude code (back-main-wsl) が行います。実装は、kiro-cli または claude code 自身が行います。

| 区分 | 担当 | 起動の形 |
| --- | --- | --- |
| 難易度が低または中の実装 | kiro-cli (モデル `auto`) | `kiro-cli chat --no-interactive --trust-all-tools --model auto "<指示>"` |
| 難易度が高の実装 | kiro-cli (モデル `claude-opus-5.5`) | `kiro-cli chat --no-interactive --trust-all-tools --model claude-opus-5.5 "<指示>"` |
| 文書だけの PR、test-bed での確認、リリース | claude code | なし |

Table: 担当

- kiro-cli が、同じ PR で 2 回の手直しを依頼しても受入条件を満たせない場合は、`auto` から `claude-opus-5.5` へ、`claude-opus-5.5` から claude code 自身の実装へ切り替えます。kiro-cli が使えない場合と、報告を残さずに終わった場合は、claude code が実装または仕上げを行います。切り替えは全体管理文書に記録します。
- kiro-cli への指示には、課題 ID、この文書の該当の節、受入条件、`AGENTS.md` の規約 (UTF-8 / LF、日本語版を先に編集して英語版へ同じコミットで反映、`go build` の出力の扱い、文書の規約) を含めます。
- 実装は、PR ごとに `git worktree` で分けた作業ツリー (`/home/user/backscratcher-mcp-wt/bl-NNN-<短い名前>`) とブランチで行います。ブランチ名は、機能の追加が `feat/bl-NNN-<短い名前>`、修正が `fix/bl-NNN-<短い名前>`、文書だけが `docs/bl-NNN-<短い名前>` です。
- この文書にない仕様の判断が必要になった場合は、作業を止め、検討用 Markdown に新しい Q を追加してユーザーに確認します。

### 1.2. Pull Request とマージ

- コミットと PR の題名は、既存の形 (`feat(<範囲>): ... (BL-NNN)`、`fix(<範囲>): ...`、`docs: ...`) に合わせます。PR の説明には、課題 ID、変更の要約、受入条件ごとの確認の結果を記載します。
- claude code は、自身のレビューで指摘が残っていないことと、CI の全ジョブの成功を確かめてから、PR をマージします。CI の失敗が変更と無関係な場合 (ランナーの準備の失敗など) は、失敗したジョブを 1 回だけ再実行し、再び失敗した場合は、マージせずに原因を調べます。
- 文書を変える PR は、プッシュの前に `go test ./cmd/backscratcher ./internal/doclinks` と `make check-encoding` を実行します (`TestDocumentsUseReferenceNames` は、文書の `--xxx` をオプションの名前として検査します)。
- ツールの引数、出力、起動オプションを変える PR は、スキーマの説明 (`jsonschema` のタグ)、`help_get` の該当のトピック (`internal/tools/help/*.md`)、日英の文書を、同じ PR で更新します。
- 文書には、変更の前の動作と、作業の経緯を書きません。検証済みの範囲の状態の列は、「検証済」と「未検証」だけです。
- 互換性のない変更は、BL-154 の `BACKSCRATCHER_PROBE_QUOTE` の削除だけです (2.4 節)。ほかに互換性のない変更が必要だと分かった場合は、作業を止めて Q を追加します。

### 1.3. 検証の環境

| 環境 | 用途 |
| --- | --- |
| WSL2 (Linux 6.18.58.1-microsoft-standard-WSL2、amd64、Oracle Linux 8.10) | `go test`、`go vet`、`make check-encoding`、文書のリンクの検査、スキルのシェルのテスト。Go は、モジュール キャッシュの Go 1.27.4 を使います |
| GitHub Actions | PR の CI (`ubuntu-latest`、`ubuntu-24.04`、`ubuntu-24.04-arm`、`windows-latest`、`macos-latest`、`macos-26-intel`、`ssh-windows`、`skills-windows` など) |
| Hyper-V の仮想マシン `test-bed` (Windows 11) | BL-160 の確認 (5.3 節)。WSL の `~/.ssh/config` の `Host test-bed` で接続します |

Table: 検証の環境

- バイナリーが必要な検証では、`make build` (`dist/`)、または `-o` でリポジトリの外を指定した `go build` を使います。
- `test-bed` の設定を変える場合は、変える前の値を記録し、確認の後に元へ戻します。変更と復元は、全体管理文書の「反映と検証の記録」に残します。

### 1.4. 作業の順序

PR は次の表の順にマージします。「先行」の列が空の PR は、ほかの PR と並行して準備できます。同じファイルを変える PR は、先の PR のマージ後の `main` から、後の PR のブランチを作ります。

| 順 | 番号 | 課題 | 内容 | 担当 | 先行 |
| --- | --- | --- | --- | --- | --- |
| 1 | PR-01 | BL-154 | `--args-b64` と `backscratcher args`、文書 | kiro-cli (`claude-opus-5.5`) | |
| 2 | PR-02 | BL-154 | connect スキルの `probe.sh` の Base64 への切り替えとテスト | kiro-cli (`claude-opus-5.5`) | PR-01 |
| 3 | PR-03 | BL-156、BL-153 | クライアント証明書の拒否の検出と、ネットワーク ツールの対応範囲の記載 | kiro-cli (`auto`) | |
| 4 | PR-04 | BL-157、BL-158 | VS Code スキルの Windows の `ssh` と、Copilot CLI の宛先 | claude code | |
| 5 | PR-05 | BL-159 | code-server の起動の環境の `NO_PROXY` | kiro-cli (`auto`) | |
| 6 | PR-06 | BL-160 | test-bed での確認と、環境変数を使わない通信の制限 | claude code | PR-04 |
| 7 | REL-01 | リリース | この案件の変更を含むリリース (第 6 章) | claude code | PR-01〜PR-06 |

Table: 作業の順序

- PR-04 と PR-06 は、どちらも `docs/*/coding-agents.md` を変えるため、PR-04 の後に PR-06 のブランチを作ります。
- 検討文書 (この案件の文書と、対策元の残課題一覧の更新) は、下書きの PR #219 に積み、第 3 ゲートの後にマージします。上の PR には数えません。

## 2. BL-154 起動オプションをシェルに依存せず渡す

### 2.1. 目的

接続先の `backscratcher` の起動オプションを、接続先と中継のシェルの種類によらず、同じ書き方で同じ値として届けます。

### 2.2. `--args-b64` (PR-01)

- **書式**: `--args-b64 STRING` と `--args-b64=STRING` を受け付けます。`--mcp` で起動する場合 (接続先のオプション) に有効です。
- **中身**: `STRING` は、JSON の文字列の配列 (例: `["--init-command","call \"C:\\x y\\a.cmd\""]`) を Base64 にしたものです。URL 安全の文字 (`-`、`_`) と標準の文字 (`+`、`/`) の両方を受け付け、末尾の `=` (パディング) はあってもなくても受け付けます (設計の選択)。
- **展開**: フラグの解析の前に、コマンド ラインの `--args-b64` を、展開した配列の要素で、その位置に置き換えます。複数の `--args-b64` も、それぞれの位置で置き換えます。展開の後のコマンド ラインを、従来と同じ規則で解析します (同じオプションを 2 回指定した場合の扱いも従来と同じです)。
- **誤り**: 次の場合は、誤りの 1 行を標準エラーに出し、終了コード 2 で終了します (既存の起動オプションの誤りと同じ扱い)。
    - Base64 として読めない。
    - JSON の文字列の配列でない (配列でない、文字列以外の要素がある)。
    - 展開した要素に `--args-b64` (または `--args-b64=` で始まる要素) がある。
    - `--args-b64` の後に値がない。
- **操作ログ**: 操作ログの起動の記録には、展開の後のオプションを記録します。既存の起動の記録が伏せる値 ([操作ログ](../../ja/reference.md#記録しない値) の規則) は、展開の後のオプションにも同じ規則を適用します。
- **実装の場所**: `cmd/backscratcher/main.go` の、`--mcp` の起動で `parseFlags` を呼ぶ前 (設計の選択)。展開の処理は、テストできる関数に分けます。

### 2.3. `backscratcher args` (PR-01)

```text
backscratcher args encode -- OPTION...
backscratcher args decode STRING
```

- `encode` は、`--` の後の引数を JSON の文字列の配列にし、URL 安全でパディングなしの Base64 にした文字列だけを、標準出力に 1 行で出します。`--` がない場合は誤り (終了コード 2) にします (オプションの名前を `args` 自身のオプションと区別するため。設計の選択)。引数が 0 個の場合も誤りにします。
- `decode` は、`STRING` を 2.2 節と同じ規則で読み、各要素を JSON の文字列の表記 (`"..."`) で 1 行に 1 つ出します。改行などを含む値も 1 行に収まります (設計の選択)。2.2 節の誤りと同じ場合は、誤り (終了コード 2) にします。
- サブコマンドは手元と接続先のどちらでも動きます (OS によらない処理のため)。`backscratcher help args` と、`backscratcher help` の一覧に加えます。

### 2.4. connect スキルの `probe.sh` (PR-02)

- **渡し方**: 引用の要るオプション (いまの `quote_arg` が引用する文字を含むもの) が 1 つでもある場合は、`probe.sh` に渡されたオプションのうち引用の要るものを、それぞれの位置で `--args-b64 STRING` に置き換えます。並びを保つため、連続する引用の要るオプションは 1 つの `--args-b64` にまとめ、引用の要らないオプションはそのまま渡します (設計の選択)。たとえば、`--tools all --init-command 'call a b'` は `--tools all --init-command --args-b64 <"call a b" の 1 要素>` になります。
- **文字列の作り方**: 手元の `backscratcher args encode` を使います。手元の `backscratcher` は、`status.sh` と同じく、`$BACKSCRATCHER_BRIDGE`、なければ `PATH` の `backscratcher` です。引用の要るオプションがあるのに見つからない場合は、`NG:` で始まる誤りを出して終了コード 1 で終わります。引用の要るオプションがない場合は、手元の `backscratcher` を使いません。
- **`BACKSCRATCHER_PROBE_QUOTE` の削除**: `quote_arg` の `posix`、`cmd`、`powershell` の分岐と、`BACKSCRATCHER_PROBE_QUOTE` を削除します。環境変数が空でない値で設定されている場合は、「`BACKSCRATCHER_PROBE_QUOTE` は不要になった。値は `--args-b64` で渡す」旨の誤りを出し、終了コード 2 で終わります。
- **関係する変更**: `detect.sh` の先頭の説明から、`BACKSCRATCHER_PROBE_QUOTE` への言及を除きます (2 行目の `shell=` の出力は残します)。connect スキルの `SKILL.md` の「Checking startup」から、`BACKSCRATCHER_PROBE_QUOTE` の案内を除き、値は自動で Base64 で渡ることを書きます。
- **テスト**: `tests/probe.test.sh` を、Base64 で渡すことの確認に書き直します (手元の `backscratcher` には、テスト用にビルドしたものを `BACKSCRATCHER_BRIDGE` で渡します)。`tests/ssh-windows.test.sh` は、シェルごとの `BACKSCRATCHER_PROBE_QUOTE` の設定をやめ、同じ値 (空白、`"`、`'`、`$`、`\` を含む) が 4 つのシェル (cmd、Windows PowerShell 5.1、PowerShell 7、Git for Windows の bash) のどれでも `sys_get_info` に同じく届くことを確かめます。`tests/ssh-e2e.test.sh` が `probe.sh` に値を渡している場合は、同じく確かめます。

### 2.5. 文書 (PR-01、PR-02)

- `docs/*/reference.md`: 「書式」に `backscratcher args encode|decode` の行を加え、「オプション」の表に `--args-b64` を加えます。展開の規則と誤りは、表の後に短い説明で書きます。
- `docs/*/session-env.md`: 空白や引用符を含む値は、`backscratcher args encode` で作った `--args-b64` で渡す手順を主に案内し、MCP クライアントの設定の例を示します。Windows PowerShell 5.1 の接続先で値を直接書く場合は、値の中の `"` を `\"` と書くという案内を、注意として残します。
- `docs/*/user-guide.md`: `probe.sh` の説明と、制限の「`\"` と書かないと届かない」の行を、`--args-b64` を使う場合は書き分けが要らないことがわかる形に直します。検証済みの範囲の `probe.sh` の行を、2.4 節のテストに合わせます。
- `docs/*/development.md`: `ssh-windows.test.sh` の説明から、`BACKSCRATCHER_PROBE_QUOTE` の設定を除きます。

### 2.6. 受入条件

1. 単体テストで、2.2 節の展開 (併用、複数、`=` の形、パディングの有無、2 種類の文字) と、4 つの誤りが確かめられていること。
2. 単体テストで、`args encode` の出力を `args decode` と `--args-b64` に渡すと、元の引数 (空白、`"`、`'`、`$`、`\`、改行、非 ASCII を含む) に戻ることが確かめられていること。
3. CI の `ssh-windows` ジョブで、4 つのシェルのどれでも、`probe.sh` の値が同じく届くこと。
4. `BACKSCRATCHER_PROBE_QUOTE` を設定した `probe.sh` が、終了コード 2 で終わること (`probe.test.sh`)。
5. 2.5 節の文書の変更が日英でそろい、`go test ./...` と CI の全ジョブが成功すること。

## 3. BL-156 クライアント証明書の拒否の検出と、BL-153 の対応範囲の記載

### 3.1. 目的

相互 TLS のサーバーがクライアント証明書を拒否した場合 (証明書がない場合を含む) に、`net_exchange` と `net_check` が成功と報告しないようにします。あわせて、両ツールが STARTTLS と UDP に対応しないことを文書に書きます。

### 3.2. `net_exchange` (PR-03)

- ハンドシェイクの後の読み取りで、TLS のアラート (Go の `tls.AlertError`、またはアラートを示す読み取りの誤り) を受けた場合は、`closed_by_peer` として扱わず、ツールの誤り (`tls: <アラートの説明>`、例: `remote error: tls: certificate required`) を返します。
- 送信のデータは、従来どおりハンドシェイクの後に送ります。送信の誤りが、拒否による切断で起きた場合も、上と同じ誤りにします (読み取りで拒否を確かめられる場合)。
- TLS 1.2 では、拒否はハンドシェイクの誤り (`tls handshake: ...`) になり、従来どおりです。

### 3.3. `net_check` (PR-03)

- TLS の検査で、サーバーがクライアント証明書を求めたか (CertificateRequest を受けたか) を記録します。Go の `tls.Config` の `GetClientCertificate` で検出します。`client_cert` が指定されている場合は、その証明書を返します (設計の選択)。
- TLS 1.3 で、サーバーがクライアント証明書を求めた場合だけ、ハンドシェイクの後に読み取りを待ちます。待つ時間は、その宛先の TCP の接続にかかった時間 (`connect_ms`) の 2 倍で、下限 100 ミリ秒、上限 1 秒、`timeout_ms` の残りまでです。
- 待つ間に TLS のアラートを受けた場合は、その宛先の `error` に理由 (例: `remote error: tls: certificate required`) を入れます。`tls` の情報 (証明書、版、検証の結果) は残します。
- 待つ間に、相手が何も送らずに接続を閉じた場合も、`error` に `connection closed by the server after the TLS handshake` を入れます (設計の選択)。
- 待つ時間の中でデータもアラートも届かなかった場合と、データが届いた場合は、従来どおり成功とします。
- 出力の項目は増やしません (設計の選択)。

### 3.4. 文書 (PR-03)

- `docs/*/tools.md` の `net_exchange` と `net_check`: 3.2 節と 3.3 節の動作を書きます。両ツールの説明に、「TCP、TLS、Unix ドメイン ソケットに対応し、UDP と、平文で始めて途中で TLS に切り替える STARTTLS には対応しません」を書きます。
- `internal/tools/help/network.md`: 同じ内容を書き、STARTTLS の確認の代わりの手段として、接続先に `openssl` がある場合は `exec_run` で `openssl s_client -starttls <プロトコル>` を使えることを 1 行で書きます。
- スキーマの説明 (`jsonschema` のタグ) は、`client_cert` の説明に、拒否が誤りになることが分かる短い語を加える場合だけ変えます (設計の選択)。

### 3.5. 受入条件

1. 単体テスト (`internal/tools/net_tls_test.go` の相互 TLS のサーバー) で、TLS 1.3 のサーバーに対して、`client_cert` なしの `net_exchange` が誤りを返し、`net_check` が `error` を入れることが確かめられていること。
2. 同じサーバーに、正しい `client_cert` を渡した場合は、両ツールが従来どおり成功すること。
3. クライアント証明書を求めない TLS 1.3 のサーバーで、`net_check` が読み取りを待たないこと (検査の時間が、接続とハンドシェイクの時間に収まること) が確かめられていること。
4. TLS 1.2 に固定したサーバーで、`client_cert` なしの両ツールが、ハンドシェイクの誤りになること。
5. 3.4 節の文書の変更が日英でそろい、`go test ./...` と CI の全ジョブが成功すること。

## 4. BL-157、BL-158、BL-159 スキルと文書の手直し

### 4.1. BL-157 Windows の Remote - SSH が使う `ssh` (PR-04)

- `docs/*/vscode-remote-ssh.md` の、Host ブロックを `~/.ssh/config` に追加する手順の後に、Windows の場合の確認を加えます。
    - Remote - SSH は、`PATH` の最初の `ssh.exe` を使います。Git for Windows などの別の `ssh.exe` が先にある場合、その `ssh` は別の場所の設定を読むため、追加した Host ブロックが読まれず、`Could not resolve hostname` で接続できません。
    - 確認: `ssh -G backscratcher-vscode-NAME` の出力の `hostname` と `port` が、Host ブロックの値 (`127.0.0.1` と待ち受けのポート) であること。
    - 対処: VS Code の設定 `remote.SSH.path` に `C:\Windows\System32\OpenSSH\ssh.exe` を指定します。
- VS Code スキルの `SKILL.md` の手順 4 (Host ブロックの提示) に、同じ確認と対処を 1 行で加えます。
- 検証済みの範囲に、Windows 11 の VS Code 1.149.0 で `remote.SSH.path` を指定して接続できたこと (前回の案件のユーザーの確認 M-01) を、`remote.SSH.path` の行として加えます。

### 4.2. BL-158 Copilot CLI のセッションの宛先 (PR-04)

- VS Code スキルの `SKILL.md` の 6 節の宛先の一覧に、「Copilot CLI sessions (VS Code installs the CLI on the target): `gh.io:443`, `raw.githubusercontent.com:443`, `release-assets.githubusercontent.com:443`」を加えます。
- `docs/*/vscode-remote-ssh.md` の「プロキシ経由の通信」と、`docs/*/coding-agents.md` の「Copilot の許可先」の表に、同じ 3 つの宛先と用途 (VS Code の「新しい Copilot CLI セッション」が接続先に Copilot CLI を入れる) を加えます。`release-assets.githubusercontent.com:443` は、既存の「Copilot CLI の自動更新」の行と用途を併記します。
- 検証済みの範囲: 3 つの宛先を許可して Copilot CLI のセッションを開けたこと (前回の案件のユーザーの確認 M-11) を、既存の行の方法と環境に加えるか、行を加えます。
- `cmd/backscratcher/vscode_skill_test.go` が宛先の一覧を検査している場合は、同じ PR で合わせます。

### 4.3. BL-159 code-server の `NO_PROXY` (PR-05)

- `scripts/linux/start.sh` と `scripts/windows/start.ps1` は、code-server を起動する前に、`HTTPS_PROXY` または `HTTP_PROXY` (小文字を含む) が設定されている場合、`NO_PROXY` と `no_proxy` に `127.0.0.1`、`localhost`、`::1` を加えます。既存の値がある場合は、その後ろに、まだ含まれていない値だけを、カンマで区切って加えます (VS Code スキルの `start.sh` の値と同じ 3 つ。足し合わせは設計の選択)。プロキシが設定されていない場合は変えません。
- 足し合わせの処理は、テストできる関数として `scripts/lib` (または各 OS の共通のスクリプト) に置き、`tests/` にテストを加えます (Linux は既存のシェルのテストの形、Windows は既存の `.ps1` のテストの形)。
- `docs/*/code-server.md`: プロキシの利用の説明に、ターミナルと拡張機能から接続先の自身 (`127.0.0.1`、`localhost`) への要求はプロキシを通らないことを 1 行で書きます。

### 4.4. 受入条件

1. BL-157、BL-158: 文書とスキルの変更が日英でそろい、`go test ./...` (スキルの文書の検査を含む) と CI が成功すること。
2. BL-159: テストで、既存の値がない場合、ある場合 (重複を含む)、プロキシがない場合の 3 つが確かめられていること。CI の `skills` と `skills-windows` のジョブが成功すること。

## 5. BL-160 環境変数のプロキシを使わない通信

### 5.1. 目的

クライアント経由 HTTP プロキシが、環境変数 (`HTTP_PROXY`、`HTTPS_PROXY`) を使うプログラムの通信だけを通すことを、利用者が文書で知れるようにし、外部へ出られない接続先での動作を確かめます。

### 5.2. 文書 (PR-06)

- `docs/*/client-proxy.md` の制限に、次の内容を書きます。「プロキシは、環境変数 (`HTTP_PROXY`、`HTTPS_PROXY`) を使うプログラムの通信だけを通します。環境変数を使わない通信 (Windows PowerShell 5.1 の `Invoke-WebRequest` と `Invoke-RestMethod` は、Windows のシステムのプロキシの設定を使います) は、プロキシを通らず、外部へ直接出られる接続先では直接出て、出られない接続先では失敗します。」
- `docs/*/coding-agents.md` の制限に、Windows の接続先のエージェントが Windows PowerShell 5.1 の `Invoke-WebRequest` で取得する場合、その通信はプロキシを通らないことを書き、`client-proxy.md` の制限へリンクします。
- 検証済みの範囲 (`client-proxy.md`): 5.3 節の結果を、方法と環境とともに書きます。

### 5.3. test-bed での確認 (PR-06)

claude code が、WSL から `test-bed` に接続して行います。始める前に、Windows の側のセッション (back-sub-win) に、test-bed の外向きの通信を止める時間帯を連絡します。

1. **前の値の記録**: `Get-NetFirewallProfile | Select-Object Name, Enabled, DefaultOutboundAction` の結果を記録します。
2. **セッション**: 手元で `backscratcher session start --detach --proxy --proxy-allow-host github.com:443 -- ssh -T test-bed <配置先の backscratcher.exe> --mcp --permit-proxy` でセッションを開きます (配置先は、test-bed の既存の配置。版は、PR-01〜PR-05 のマージ後の `main` からビルドしたもの)。
3. **止める前**: `exec_run` で、`curl.exe -sS -o NUL -w "%{http_code}" https://github.com` (環境変数のプロキシを使う) と、Windows PowerShell 5.1 の `(Invoke-WebRequest https://github.com -UseBasicParsing).StatusCode` (使わない) の両方が `200` を返すこと、`proxy_status` に `github.com` の接続が `curl.exe` の 1 件だけ記録されることを確かめます。
4. **外向きの通信を止める**: 昇格した PowerShell で、`Set-NetFirewallProfile -All -DefaultOutboundAction Block` を実行します。受け付けた SSH の接続の応答と、ループバックの通信は止まりません (Windows ファイアウォールは、受け付けた接続の応答を許可し、ループバックを検査しません)。止めた後もセッションが応答することを、`sys_get_info` で確かめます。
5. **止めた後**: 3 の 2 つを再び実行し、`curl.exe` が `200` (プロキシ経由)、`Invoke-WebRequest` が失敗することを確かめます。失敗の内容 (例外の種類と文言) を記録します。
6. **戻す**: 1 で記録した各プロファイルの `DefaultOutboundAction` に戻し、`Get-NetFirewallProfile` で、1 の記録と同じになったことを確かめます。セッションを閉じます。
7. **途中で止めた場合**: どの段階で作業が中断しても、6 を必ず行います。セッションが応答しなくなった場合は、Hyper-V のコンソール (ユーザーまたは back-sub-win) から 6 を行います。

### 5.4. 受入条件

1. 5.3 節の 3 と 5 の結果が、記録 (全体管理文書の「反映と検証の記録」) にあること。
2. 6 で、ファイアウォールの設定が 1 の記録と同じに戻っていること。
3. 5.2 節の文書の変更が日英でそろい、CI が成功すること。
4. 5 で `Invoke-WebRequest` が失敗しなかった場合 (前提が違う場合) は、文書を書かずに作業を止め、結果を示してユーザーに確認すること。

## 6. リリース (REL-01)

- PR-01〜PR-06 のマージと、`main` の CI の成功の後に作ります。
- **タグ**: 既存の形式 `vYYYYMMDD.N.N` です。日付は、リリースを作る日 (JST) です。その日付のタグがない場合は `vYYYYMMDD.0.0`、ある場合は 2 番目の数字を 1 つ上げます (2026-12-10 に作る場合は `v20261210.1.0`)。
- **手順**: `gh release create <タグ> --target main --title <タグ> --notes-file <ノート>` で公開します。ワークフロー (`release.yml`) がアーカイブと `SHA256SUMS` を添付します。完了の後、アーカイブを取得し、`sha256sum -c SHA256SUMS` と `gh attestation verify` で確かめます。
- **リリース ノート**: 英語と日本語で、次を書きます。
    - 互換性のない変更: connect スキルの `probe.sh` は `BACKSCRATCHER_PROBE_QUOTE` を受け付けなくなり、引用の要る値は `--args-b64` で渡します。`probe.sh` が値を渡すには、手元にこのリリース以降の `backscratcher` が要ります。
    - 追加: `--args-b64`、`backscratcher args encode|decode`。
    - 変更: `net_exchange` と `net_check` が、クライアント証明書の拒否を誤りとして報告します。
    - スキル: VS Code スキルの Windows の `ssh` の確認と Copilot CLI の宛先、code-server の `NO_PROXY`。
    - 文書: 環境変数を使わない通信の制限、ネットワーク ツールの対応範囲。
- **受入条件**: Release にアーカイブ 2 つと `SHA256SUMS` があること。`sha256sum -c` と `gh attestation verify` が成功すること (`gh attestation verify` が何も表示しない場合は、`--format json` で署名したワークフローとタグを確かめます)。

## 7. 知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| 起動オプションは接続先と中継のシェルが解釈するため、空白や引用符を含む値は `--args-b64` で渡すと、シェルによらず同じ値が届く | `docs/*/session-env.md`、`docs/*/reference.md`、connect スキルの `SKILL.md` |
| `--args-b64` は、その位置に展開したものとして解釈され、ほかのオプションと併用できる | `docs/*/reference.md`、`backscratcher help args` |
| TLS 1.3 では、クライアント証明書の拒否はハンドシェイクの後に届く。`net_check` は、求められた場合だけ待つ | `docs/*/tools.md`、`internal/tools/help/network.md`、`internal/tools/net_tls.go` のコメント |
| ネットワーク ツールは UDP と STARTTLS に対応しない | `docs/*/tools.md`、`internal/tools/help/network.md` |
| Windows の Remote - SSH は `PATH` の最初の `ssh.exe` を使い、その `ssh` の設定を読む | `docs/*/vscode-remote-ssh.md`、VS Code スキルの `SKILL.md` |
| VS Code の Copilot CLI のセッションは、接続先に CLI を入れるために 3 つの宛先を要する | VS Code スキルの `SKILL.md`、`docs/*/vscode-remote-ssh.md`、`docs/*/coding-agents.md` |
| プロキシの環境変数を設定する起動では、接続先の自身への要求を `NO_PROXY` で除く | code-server スキルの `start.sh`、`start.ps1` のコメント、`docs/*/code-server.md` |
| プロキシは環境変数を使う通信だけを通す | `docs/*/client-proxy.md`、`docs/*/coding-agents.md` |

Table: 知見の反映計画

## 8. 残課題一覧の扱い

- この案件の残課題一覧 (`261210-backlog-iteration5-backlog.md`) には、対策元から次を転記します: BL-152 の点 1 (更新時刻。ユーザーのコメント「点1は時刻を追加したほうがいいので残す。」を記載し、保持と比較のどちらにするかは対策する案件で決める) と点 3 (空のディレクトリ、シンボリック リンク、転送先にだけあるファイル)、BL-155、BL-161、BL-162、BL-163。作業中に見つけた事項も追記します。
- 対策元の残課題一覧の最終状態: BL-154、BL-156〜BL-160 は「対応済み」、BL-153 は「容認 (文書に記載)」、BL-152 は「一部を次フェーズへ転記 (点 2 は容認)」、BL-155、BL-161〜BL-163 は「次フェーズへ転記」。

## 9. 設計の選択の一覧

| 節 | 内容 |
| --- | --- |
| 2.2 | Base64 の 2 種類の文字とパディングの有無を受け付ける。展開を `--mcp` の起動の `parseFlags` の前で行う |
| 2.3 | `encode` は `--` を必須にし、0 個の引数を誤りにする。`decode` は各要素を JSON の文字列の表記で 1 行に 1 つ出す |
| 2.4 | `probe.sh` は、連続する引用の要るオプションを 1 つの `--args-b64` にまとめ、引用の要らないオプションはそのまま渡す |
| 3.3 | `GetClientCertificate` で要求を検出し、`client_cert` があればそれを返す。待つ間に何も送らずに閉じた場合も誤りとする。出力の項目を増やさない |
| 3.4 | スキーマの説明は、必要な場合だけ短く変える |
| 4.3 | `NO_PROXY` の既存の値に、含まれていない値だけを足す |

Table: 設計の選択の一覧
