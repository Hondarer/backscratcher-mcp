<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-11 06:01:01 JST
最終更新エージェント: claude code (session_01KJc53T4iC8qNguacpVdfYs)
稼働 OS: Linux (WSL)
上流文書: 261211-backlog-iteration6-overview.md (全体管理文書)、261211-backlog-iteration6-discussion.md (検討用 Markdown)、261211-backlog-iteration6-lightadr.md (簡易 ADR)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認し、決定事項を簡易 ADR で、判断の経緯を検討用 Markdown の Q&A で確認します。存在しない場合は、この文書を単体の最終仕様として扱います。
-->

# 261211 残課題対策 6 最終仕様

ファイル名: `261211-backlog-iteration6-design.md`

この文書は、残課題 5 件 (BL-170、BL-169、BL-171、BL-164 の点 1、BL-172) の対策、リモートの不要なブランチの削除、リリースの最終仕様です。第 1 章は共通の進め方、第 2 章から第 5 章は課題ごとの仕様、第 6 章はブランチの削除、第 7 章はリリース、第 8 章は知見の反映計画、第 9 章は残課題一覧の扱いです。

確認で決まっていない細部のうち、既存の実装や規約から選べるものは、この文書が選んだ内容を「設計の選択」と書き、第 10 章に一覧にしています。行番号は `main` の `5e0be35` のものです。作業の時点の行は、内容で探します。

## 1. 共通の進め方

### 1.1. 役割と委譲

作業の立案、管理、レビュー、マージは、まとめ役の claude code が行います。実装は、codex を優先し、codex の利用の上限に達した場合は claude code (自身またはそのサブエージェント) が行います (第 2 ゲートの承認の際と、その後のユーザーの指示)。codex のモデルは、インターネットの最新の評価に基づき、難易度ごとに選びます。複雑なコーディング向けの最上位の `gpt-6.2-astra` は、Artificial Analysis の Intelligence Index が 62 (`gpt-6.2-sol` は 57) で、日常のコーディング向けの `gpt-6.2-sol` の約 4 倍の費用がかかります。

| 区分 | 担当 | 起動の形 |
| --- | --- | --- |
| 難易度が低または中の実装 | codex (モデル `gpt-6.2-sol`、推論 `medium`) | `codex exec --dangerously-bypass-approvals-and-sandbox -m gpt-6.2-sol -c model_reasoning_effort=medium "<指示>"` |
| 難易度が高の実装 (OS で動作が分かれる通信、手元と接続先の両方を変える転送) | codex (モデル `gpt-6.2-astra`、推論 `high`) | `codex exec --dangerously-bypass-approvals-and-sandbox -m gpt-6.2-astra -c model_reasoning_effort=high "<指示>"` |
| codex が使えない場合の実装 | claude code (自身またはそのサブエージェント) | なし |
| ブランチの削除、リリース、CI の失敗の手直し、commit と push | claude code | なし |

Table: 担当

- codex が、同じ PR で 2 回の手直しを依頼しても受入条件を満たせない場合は、`gpt-6.2-sol` から `gpt-6.2-astra` へ、`gpt-6.2-astra` から claude code 自身の実装へ切り替えます。codex が使えない場合 (利用の上限に達した場合を含む) と、報告を残さずに終わった場合は、claude code が実装または仕上げを行います。切り替えは全体管理文書に記録します。
- codex への指示には、課題 ID、この文書の該当の節、受入条件、`AGENTS.md` の規約 (UTF-8 / LF、日本語版を先に編集して英語版へ同じコミットで反映、`go build` の出力の扱い、文書の規約)、`docs/ja/development.md` の設計上の約束を含めます。codex は作業ツリーを変更するだけで、commit は claude code が行います。
- 実装は、PR ごとに `git worktree` で分けた作業ツリー (`/home/user/backscratcher-mcp-wt/bl-NNN-<短い名前>`) とブランチで行います。ブランチ名は、機能の追加が `feat/bl-NNN-<短い名前>`、修正が `fix/bl-NNN-<短い名前>`、テストと CI だけが `test/bl-NNN-<短い名前>` または `ci/bl-NNN-<短い名前>` です。
- この文書にない仕様の判断が必要になった場合は、作業を止め、検討用 Markdown に新しい Q を追加してユーザーに確認します。
- 全体管理文書の作業 WBS、経緯、反映と検証の記録と、残課題一覧 (対策元とこの案件) は、PR の作成、マージ、確認のたびに更新します。

### 1.2. Pull Request とマージ

- コミットと PR の題名は、既存の形 (`feat(<範囲>): ... (BL-NNN)`、`fix(<範囲>): ...`、`test(<範囲>): ...`、`ci: ...`) に合わせます。PR の説明には、課題 ID、変更の要約、受入条件ごとの確認の結果を記載します。
- claude code は、自身のレビューで指摘が残っていないことと、CI の全ジョブの成功を確かめてから、PR をマージします。CI の失敗が変更と無関係に見える場合も、失敗したテストの名前と出力を全体管理文書に記録してから、失敗したジョブを 1 回だけ再実行します。再び失敗した場合は、マージせずに原因を調べます。再実行で成功した失敗は、残課題一覧に追記します。
- 文書を変える PR は、プッシュの前に `go test ./cmd/backscratcher ./internal/doclinks` と `make check-encoding check-modes` を実行します。
- ツールの引数と出力を変える PR は、スキーマの説明 (`jsonschema` のタグ)、ツールの説明、`help_get` の該当のトピック (`internal/tools/help/*.md`)、日英の文書を、同じ PR で更新します。ツールの追加と変更の手順 (`docs/ja/development.md` の「ツールの追加」) のテスト (ヘルプの項目名のテストなど) も通します。
- 文書には、変更の前の動作と、作業の経緯を書きません。日本語版 (`docs/ja/`) を先に編集し、同じコミットで英語版 (`docs/en/`) へ反映します。`docs/ja/tools.md` と `docs/ja/client.md` には検証済みの範囲の節がないため、この案件では節を新しく作らず、検証は自動テストと CI で行います。
- 互換性に関わる変更は、3.5 節 (`net_exchange` の動作) と 4.6 節 (手元と接続先の版) に挙げたものだけです。ほかに必要だと分かった場合は、作業を止めて Q を追加します。

### 1.3. 検証の環境

| 環境 | 用途 |
| --- | --- |
| WSL2 (Linux 6.18.58.1-microsoft-standard-WSL2、amd64、Oracle Linux 8.10) | `go vet`、`go test`、`make check-encoding check-modes`、文書のリンクの検査、スキルのシェルのテスト、Podman のコンテナーでの `ssh-e2e.test.sh` (`BACKSCRATCHER_TEST_RUNTIME=podman`)。Go は、モジュール キャッシュの Go 1.27.4 を使います |
| GitHub Actions | PR の CI。Windows は `windows-latest`、macOS は `macos-latest` と `macos-26-intel`、arm64 の Linux は `ubuntu-24.04-arm` |

Table: 検証の環境

- バイナリーが必要な検証では、`make build` (`dist/`)、または `-o` でリポジトリの外を指定した `go build` を使います。
- Windows と macOS の実機は使いません。Windows と macOS での動作は、CI で確かめます。test-bed は使いません。

### 1.4. 作業の順序

「先行」の列が空の項目は、ほかの項目と並行して準備できます。同じファイルを変える PR は、先の PR のマージ後の `main` から、後の PR のブランチを作るか、リベースします。

| 順 | 番号 | 課題 | 内容 | 担当 | 先行 |
| --- | --- | --- | --- | --- | --- |
| 1 | PR-01 | BL-170、BL-169 | `net_exchange` の `read_error`、証明書を求められた接続のリセットの誤り、`close_write` (第 2 章) | codex (`gpt-6.2-astra`) | |
| 2 | PR-02 | BL-171 | `TestJobStdin` の原因の確認とテストの修正 (第 3 章) | codex (`gpt-6.2-sol`) | |
| 3 | PR-03 | BL-164 の点 1 | 接続先のツール: `fs_write` の `mod_time` と、`fs_manifest` の `mod_time` (4.2、4.3 節) | codex (`gpt-6.2-sol`) | |
| 4 | PR-04 | BL-164 の点 1 | `bridge` の転送: `transfer_push` と `transfer_pull` の更新時刻の保持 (4.4、4.5 節) | codex (`gpt-6.2-astra`) | PR-03 |
| 5 | PR-05 | BL-172 | `ssh-e2e.test.sh` への zsh と dash の接続先と、入れ子の経路の追加 (第 5 章) | codex (`gpt-6.2-sol`) | |
| 6 | OPS-01 | ブランチ | リモートの不要なブランチ 6 本の削除 (第 6 章) | claude code | |
| 7 | REL-01 | リリース | この案件の変更を含むリリース (第 7 章) | claude code | PR-01〜PR-05 |

Table: 作業の順序

- PR-01 と PR-03 は、どちらも `docs/*/tools.md` を変えます (`net_exchange` の節と、`fs_write`、`fs_manifest` の節)。後にマージするほうを、先のマージの後にリベースします。
- PR-04 と PR-05 は、どちらも `docs/*/user-guide.md` を変えます (転送の説明と、検証済みの範囲の表)。同じ扱いです。
- 検討文書 (この案件の文書と、対策元の残課題一覧の更新) は、ブランチ `docs/it6-start` に積みます。上の PR には数えません。

## 2. BL-170、BL-169 `net_exchange` の読み取りの誤りと `close_write` (PR-01)

### 2.1. 目的

相手が接続をリセットまたは中断したことを、利用者が成功と区別できるようにします。TLS 1.3 でクライアント証明書を求めるサーバーが、送信の前の待ちの後に拒否した場合も、どの OS でも誤りとして報告します。あわせて、待ちの間にデータを読んだ接続でも、`close_write: true` が働くようにします。

### 2.2. 受信の終わり方の分類 (BL-170)

`internal/tools/net_exchange.go` の `receive` (187 行) は、読み取りの誤りを次の表のとおりに分類します。TCP、TLS、Unix ソケットで同じです。

| 読み取りの誤り | 結果 | 出力 |
| --- | --- | --- |
| TLS のアラート (`isTLSAlert`) | ツールの誤り (アラートの文) | なし |
| `io.EOF` (相手の正常な終了) | 成功 | `closed_by_peer: true` |
| 時間切れ (`idle_ms` の経過、`timeout_sec` の経過、呼び出しのキャンセル) | 成功 | 追加のフィールドなし |
| 上のどれでもない誤り (リセット、中断、TLS の終了の通知のない切断 (`io.ErrUnexpectedEOF`) など) | 成功 (2.3 節の場合を除く) | `read_error` に誤りの文。`closed_by_peer` は設定しない。受信済みのデータは、そのまま `received` に返す |

Table: 受信の終わり方

- 時間切れは、`errors.Is(err, os.ErrDeadlineExceeded)`、または `net.Error` の `Timeout()` が真であることで判定します。
- 出力の型 `NetExchangeOutput` に、`ReadError string` (`json:"read_error,omitempty"`) を加えます。`jsonschema` の説明は、「the read error that ended receiving, other than a normal close or a timeout (for example a connection reset); received holds the data read before it」の趣旨にします。
- **設計の選択 (誤りの文)**: `read_error` の値は、誤りが `*net.OpError` の場合は、その中の誤り (`Err`) の文です (例: Linux は `read: connection reset by peer`、Windows は `wsarecv: An existing connection was forcibly closed by the remote host.`)。手元と相手のアドレスを含む外側の文 (`read tcp 10.0.0.1:50000->10.0.0.2:25: ...`) は使いません (アドレスは `remote_addr` にあります)。`*net.OpError` でない場合は、誤りの文の全体です (例: `unexpected EOF`)。
- `receive` には、動作を切り替える引数を加えません。`receive` は `out.ReadError` を設定し、2.3 節の判定は呼び出し側 (`netExchange`) が行います。

### 2.3. クライアント証明書を求められた接続の誤り (BL-170)

次の 3 つをすべて満たす場合、`net_exchange` は成功ではなく、ツールの誤りを返します。

1. TLS 1.3 の接続で、サーバーがクライアント証明書を求めた (既存の `requested` と `tc.ConnectionState().Version == tls.VersionTLS13`。`client_cert` を指定したかどうかは問いません)。
2. 受信で、2.2 節の表の最後の行の誤りが起きた。
3. 受信したデータが 0 バイトである (送信の前の待ちで読んだデータを含めて数えます)。

誤りの文は、`connection reset by the server after the TLS handshake (the server may have rejected the client certificate): <read_error と同じ文>` です。

- **設計の選択 (誤りの文の末尾)**: 確認で示した文の後ろに、`: ` と OS の誤りの文を付けます。リセットのほかの誤りでも、利用者が原因を読めるようにするためです。
- 1 バイト以上を受信した後の誤りは、2.2 節のとおり、成功と `read_error` です。
- `net_check` と、送信の前の待ち (`waitClientCertVerdict`) は変えません。

### 2.4. `close_write` (BL-169)

`internal/tools/net_tls.go` の `prefixConn` (224 行) に、メソッド `CloseWrite() error` を加えます。包んだ接続が `CloseWrite() error` を持つ場合はそれを呼び、持たない場合は `nil` を返します。`netExchange` の `close_write` の処理 (151 行) は変えません。

### 2.5. 文書 (PR-01)

日本語版を先に変え、英語版へ同じ内容を反映します。

- `docs/ja/tools.md` と `docs/en/tools.md` の `net_exchange` の節:
    - 出力の一覧 (1213 行) に `read_error` を加えます。
    - アラートの説明の段落 (1211 行) の後に、次の内容を書きます。受信が、相手の正常な終了でも時間切れでも TLS のアラートでもない読み取りの誤り (接続のリセットや中断) で終わった場合は、それまでに受信したデータを返し、`read_error` に OS の誤りの文を入れ、`closed_by_peer` は設定しないこと。文は OS で違うこと (Linux と Windows の例)。TLS 1.3 でサーバーがクライアント証明書を求めた接続で、1 バイトも受信せずにこの誤りが起きた場合は、拒否の可能性を示す誤りを返すこと (誤りの文の例)。
- `internal/tools/help/network.md` (英語): `net_exchange` の出力の説明に `read_error` と、上の誤りを加えます。`closed_by_peer` との違い (正常な終了と、リセットなど) を 1 文で書きます。
- ツールの説明 (`internal/tools/net.go` の `net_exchange` の `Description`): 出力に触れている場合は、`read_error` を加えます。
- `close_write` は、文書のとおりの動作にする修正のため、文書は変えません。

### 2.6. テスト

`internal/tools` のテストに、次を加えます。サーバーは、テストの中で `net.Listen` と `crypto/tls` で作ります。リセットは、サーバー側の TCP の接続に `SetLinger(0)` を設定してから閉じて起こします。

| 番号 | 場合 | 期待 |
| --- | --- | --- |
| T1 | TCP。サーバーは、要求を読んだ後、何も送らずにリセットする | 成功。`read_error` が空でない。`closed_by_peer` は偽。`received_bytes` は 0 |
| T2 | TCP。サーバーは、応答を送り、300 ミリ秒の後にリセットする | 成功。`read_error` が空でない。Linux と macOS では `received` が応答と一致する (Windows では、`received` が空か、応答と一致する) |
| T3 | TCP。サーバーは、応答を送って正常に閉じる | 成功。`closed_by_peer` は真。`read_error` は出力しない (既存の動作の確認) |
| T4 | TCP。サーバーは、応答を送って接続を開いたままにする | 成功。`read_error` も `closed_by_peer` も出力しない (時間切れ。`idle_ms` を短くする) |
| T5 | TLS 1.3。サーバーは証明書を求めず、ハンドシェイクと要求の読み取りの後にリセットする | 成功。`read_error` が空でない |
| T6 | TLS 1.3。サーバーはクライアント証明書を求め (`tls.RequestClientCert`)、ハンドシェイクと要求の読み取りの後に、何も送らずにリセットする | ツールの誤り。文が `connection reset by the server after the TLS handshake` を含む |
| T7 | TLS 1.3。サーバーはクライアント証明書を求め、応答を送り、300 ミリ秒の後にリセットする | 成功。`read_error` が空でない (Linux と macOS では `received` が応答と一致する) |
| T8 | TLS 1.3。サーバーはクライアント証明書を必須にし (`tls.RequireAndVerifyClientCert`)、サーバー側の接続を包んで、サーバーが最初の応答 (ServerHello など) を書いた後の読み取りを 400 ミリ秒遅らせる (送信の前の待ちの後に拒否が届く、遅いサーバーの再現)。`client_cert` なしで、データを送る | ツールの誤り。文が、TLS のアラート (`certificate required` など)、または `the server may have rejected the client certificate` を含む。成功を返さない |
| T9 | TLS 1.3。サーバーはクライアント証明書を求め、ハンドシェイクの直後に先に話し、クライアントの送信の終わり (EOF) を読んでから、最後の応答を送って閉じる。`close_write: true` | 成功。`received` が、最初の応答と最後の応答を含む。`closed_by_peer` は真。`timeout_sec` より十分に短い時間で終わる |
| T10 | Unix ソケット (Windows 以外)。サーバーは、要求を読まずに閉じる (読み残しのある切断) | 成功。`read_error` が空でないか、`closed_by_peer` が真 (OS による) |

Table: `net_exchange` のテスト

- T8 は、Windows で、送信の後の読み取りが接続の誤りになる場合の確認です。CI の `windows-latest` で成功することを、受入条件にします。
- 時間に依存するテスト (T2、T7、T8) が CI で不安定な場合は、待ちの時間を延ばす前に、失敗の出力を全体管理文書に記録します。
- 既存のテスト (`TestNetExchangeClientCert`、`TestNetCheckClientCert`、`TestNetCheckNoCertRequestDoesNotWait`、`TestNetTLS12ClientCertRejected`、`TestNetExchangeCancellation`) は、変えずに成功させます。

### 2.7. 受入条件

1. 2.6 節の T1〜T10 が、CI の `ubuntu-latest`、`ubuntu-24.04-arm`、`windows-latest`、`macos-latest`、`macos-26-intel` で成功する (T10 は Windows を除く)。
2. 既存のテストが、変更なしで成功する。
3. `help_get` の `network` のトピックと、日英の `tools.md` に、`read_error` と誤りの文がある。
4. `go vet ./...`、`go test ./...`、`make check-encoding check-modes` が成功する。

## 3. BL-171 `TestJobStdin` の断続的な失敗 (PR-02)

### 3.1. 原因の見立てと確認

`job_read` は、`wait_sec` を指定しても、`offset` より後に出力があると、すぐに返ります (`internal/tools/exec.go` の `waitForOutput`)。`TestJobStdin` (`internal/server/tools_test.go` の 201 行) は、`offset` を指定せずに `job_read` を最大 10 回呼びます。`first` が出力された後は、どの呼び出しも待たずに返るため、`cat` が `second` を出力して終わる前に 10 回が終わると、失敗します。

修正の前に、この見立てを手元で確かめます。

1. テストのコマンドを、終わるのが遅いもの (`sh -c 'cat; sleep 0.5'`) に一時的に変えると、いまのテストが必ず失敗すること。
2. 3.2 節の待ち方に直すと、同じコマンドで成功すること。

1 が成り立たない場合 (見立てが違う場合) は、テストを変えずに作業を止め、分かったことを新しい Q で確認します。一時的な変更は、PR に含めません。

### 3.2. テストの修正

- `TestJobStdin` の読み取りを、`job_read` の `next_offset` を次の `offset` に渡し、出力をつなげる形にします。ジョブが終わる (`running` が偽) まで繰り返し、全体で 20 秒を超えたら失敗にします。つなげた出力が `first\nsecond\n` であることを確かめます。
- 失敗の出力は、`%q` で 1 行にします (CI のログの絞り込みは、テストの出力の 1 行目だけを残すためです)。
- `internal/server` と `internal/tools` のテストで、同じ待ち方 (`offset` を進めずに `job_read` を繰り返して、ジョブの終了を待つ) をしている箇所を探し、あれば同じ形に直します。
- 製品のコードは変えません。調査で製品の不具合が見つかった場合は、作業を止めて Q を追加します。

### 3.3. 受入条件

1. 3.1 節の 1 と 2 の結果を、全体管理文書の「反映と検証の記録」に記録している。
2. 手元で `go test ./internal/server -run 'TestJobStdin' -count=200` が成功する。
3. PR の CI の `macos-latest` と `macos-26-intel` を含む全ジョブが成功する。

> [!NOTE]
> macOS の実機はないため、macOS で失敗が起きなくなったことは、CI の成功の積み重ねでしか確かめられません。この案件のほかの PR の CI で `TestJobStdin` が再び失敗した場合は、出力を記録して、残課題一覧に残します。

## 4. BL-164 の点 1 転送の更新時刻の保持

### 4.1. 目的と範囲

`transfer_push` と `transfer_pull` が、転送したファイルに、転送元のファイルの更新時刻を設定します。

- 変更の判定は、SHA-256 のままです。更新時刻は、判定に使いません。
- 内容が同じファイル (`unchanged`) と、上書きしないファイル (`exists`) は、更新時刻を含めて変えません。`dry_run` は何も変えません。
- 引数は加えません (常に保持します)。転送の出力は変えません。
- ディレクトリの更新時刻は保持しません。空のディレクトリとシンボリック リンクを転送しないことは、変わりません。

### 4.2. `fs_write` の `mod_time` (PR-03)

`internal/tools/files.go` の `FsWriteInput` (620 行) に、入力 `mod_time` (文字列、省略できる) を加えます。

- 値は RFC 3339 の時刻です。秒より細かい桁と、タイム ゾーンの指定を受け付けます (`time.Parse(time.RFC3339Nano, ...)`)。例: `2026-11-01T09:00:00+09:00`、`2026-11-01T00:00:00.123456789Z`。
- 値が解釈できない場合は、何も書き込まずに、誤り `invalid mod_time "<値>" (use RFC 3339, for example 2026-11-01T09:00:00Z)` を返します。
- 値が 1677-09-22T00:00:00Z より前か 2262-04-11T00:00:00Z より後の場合 (Go の時刻の初期値 `0001-01-01T00:00:00Z` を含む) は、何も書き込まずに、誤り `invalid mod_time "<値>" (out of range: use a time between 1677-09-22 and 2262-04-11)` を返します (Q-013)。`os.Chtimes` は時刻を 1970 年からのナノ秒の数 (64 ビット) で OS へ渡すため、範囲外の値は誤りなく別の時刻になるか、初期値は「変えない」の意味になります。文書の `fs_write` の説明に範囲を書き、テストで範囲の両端の外と初期値が誤りになり、ファイルが作られないことを確かめます。
- 書き込みが成功した後に、書き込んだファイルの更新時刻を、その時刻にします (`os.Chtimes`)。`mode` (`overwrite`、`append`、`create`)、`offset`、`atomic` のどの組み合わせでも同じです。
- **設計の選択 (アクセス時刻)**: アクセス時刻も同じ時刻にします (`fs_copy` の `os.Chtimes(..., info.ModTime(), info.ModTime())` と同じ)。
- 更新時刻の設定に失敗した場合は、誤り `set mod_time: <OS の誤り>` を返します (内容は書き込み済みです)。
- 確認の手順 (`--confirm`)、許可規則、操作の記録は、いまの `fs_write` と同じです。`mod_time` は、操作の記録にそのまま残します。
- `jsonschema` の説明は、「set the file's modification time after writing (RFC 3339, e.g. 2026-11-01T09:00:00Z; fractional seconds are kept as far as the file system stores them)」の趣旨にします。

### 4.3. `fs_manifest` の `mod_time` (PR-03)

`internal/wire/wire.go` の `ManifestEntry` (19 行) に、`ModTime string` (`json:"mod_time"`) を加えます。`fs_manifest` (`internal/tools/search.go`) は、ファイルごとに、更新時刻を入れます。

- **設計の選択 (書式)**: RFC 3339 の UTC で、秒より細かい桁を、ある場合だけ付けます (`time.RFC3339Nano`。例: `2026-11-01T00:00:00.123456789Z`)。転送で、ファイル システムが持つ細かさを落とさないためです。`fs_stat` と `fs_list` の `mod_time` (秒まで、接続先のタイム ゾーン) は変えません。
- `fs_manifest` の出力は、1 件あたり約 40 バイト増えます。`--max-output` による区切り (`truncated` と `next_offset`) の位置が、その分だけ変わります。

### 4.4. `transfer_push` (PR-04)

`internal/bridge/transfer.go` を変えます。

- `localFile` (271 行) に更新時刻を加え、`localFiles` が、ファイルの情報から入れます。
- `sendFile` (485 行) は、部分ファイルへの `fs_write` のすべての呼び出しに、`mod_time` (手元のファイルの更新時刻。4.3 節と同じ書式) を付けます。
- **設計の選択 (すべての書き込みに付ける)**: 最後の書き込みだけに付ける形は、ファイルの大きさが 1 MiB の倍数のときに、最後の書き込みを先に知ることができず、呼び出しが 1 回増えます。すべての書き込みに付ければ、呼び出しは増えず、最後の書き込みの後の更新時刻が残ります。再開した転送でも同じです。
- 照合 (`fs_manifest`) と名前の変更 (`fs_move`) は、更新時刻を変えません。名前を変えた後のファイルが、手元の更新時刻を持ちます。
- `transferNeeds` (53 行) の `fs_write` に `mod_time` を加えます。接続先が `mod_time` を持たない版の場合、`bridge` は、いまと同じ誤り (接続先の更新か `--no-transfer` の指定を求める) で起動を止めます。

### 4.5. `transfer_pull` (PR-04)

- `fetchFile` (638 行) は、部分ファイルの照合と権限の反映の後、名前を変える前に、部分ファイルの更新時刻を、マニフェストの `mod_time` にします (`os.Chtimes`。アクセス時刻も同じ時刻)。
- **設計の選択 (`mod_time` がない、または解釈できない場合)**: そのファイルを `error` にし、部分ファイルを削除します (照合の不一致と同じ扱い)。4.4 節の起動のときの確認で、接続先は `mod_time` を返す版に限られるため、通常は起きません。
- 更新時刻の設定に失敗した場合も、そのファイルを `error` にします。

### 4.6. 互換性

- 手元の `bridge` をこの変更の版にすると、接続先も、この変更の版 (`fs_write` が `mod_time` を持つ版) が要ります。古い接続先では、`bridge` は起動のときに誤りで止まります (`--no-transfer` を指定すれば、転送のツールなしで起動します)。いまの方針 (古い接続先のための処理を持たない) のとおりです。リリース ノートに書きます (第 7 章)。
- 古い `bridge` と新しい接続先の組み合わせは、いまのまま動きます (`fs_write` の `mod_time` は省略でき、マニフェストの知らないフィールドは無視されます)。
- 転送先のファイル システムが持つ細かさより細かい桁は、落ちます。

### 4.7. 文書

日本語版を先に変え、英語版へ同じ内容を反映します。

- PR-03:
    - `docs/*/tools.md` の `fs_write` の引数の表に `mod_time` を加えます (内容、書式、解釈できない場合の誤り、ファイル システムの細かさ)。
    - `docs/*/tools.md` の `fs_manifest` の出力のファイルごとの項目に `mod_time` を加えます (書式が `fs_stat` と違うことを書きます)。
    - `internal/tools/help/files.md` (英語) の `fs_write` と `fs_manifest` の節に、同じ内容を加えます。
- PR-04:
    - `docs/*/client.md` の `transfer_push` の手順 3 に、すべての書き込みで `mod_time` を渡し、転送したファイルが手元のファイルの更新時刻を持つことを書きます。`transfer_pull` の手順 4 に、名前を変える前に、接続先のファイルの更新時刻を設定することを書きます。
    - 同じ節に、次を書きます。内容が同じファイル (`unchanged`) の更新時刻は変えないこと。ディレクトリの更新時刻は保持しないこと。細かさは転送先のファイル システムによること。接続先が `mod_time` を持たない版の場合の起動の誤り。
    - `docs/*/user-guide.md` の転送の説明 (549 行の「Linux の実行権限も維持されます」の文) に、更新時刻も維持されることを加えます。
    - `internal/tools/help/transfer.md` (英語) の「Executable permissions are preserved ...」の項目に、更新時刻の保持と、`unchanged` のファイルは変えないことを加えます。
    - `internal/bridge/transfer.go` のツールの説明 (34 行の案内と、`transfer_push`、`transfer_pull` の `Description`) に、更新時刻の保持を 1 句で加えます。

### 4.8. テスト

- PR-03 (`internal/tools`):
    - `fs_write` に `mod_time` を指定すると、ファイルの更新時刻がその時刻になる (`overwrite`、`append`、`offset`、`atomic` のそれぞれ)。秒より細かい桁のある値と、タイム ゾーンのある値を含めます。比較は、差が 1 秒未満であることで行います。
    - 解釈できない `mod_time` は誤りになり、ファイルが作られず、既存のファイルが変わらない。
    - `mod_time` を省略した場合の動作が変わらない (既存のテスト)。
    - `fs_manifest` の各項目に `mod_time` があり、`time.RFC3339Nano` で解釈でき、ファイルの更新時刻と差が 1 秒未満である。
- PR-04 (`internal/bridge`。既存の転送のテストの仕組みを使います):
    - `transfer_push`: 更新時刻を過去にした手元のファイル (単一のファイルと、ディレクトリの中の複数のファイル。1 MiB より大きいファイルと、ちょうど 1 MiB のファイルと、空のファイルを含む) を送ると、接続先のファイルの更新時刻が、手元と差が 1 秒未満になる。
    - `transfer_pull`: 同じことを、逆の向きで確かめる。
    - 再開した転送 (既存の再開のテストの形) でも、更新時刻が保持される。
    - 内容が同じで更新時刻だけが違うファイルは `unchanged` で、転送先の更新時刻が変わらない (両方の向き)。
    - `dry_run` は、転送先を変えない。
    - 接続先が `fs_write` の `mod_time` を持たない場合、起動のときの確認が、`fs_write mod_time` を挙げた誤りになる (`transfer_init_test.go` の形)。
    - マニフェストの `mod_time` が空の場合、`transfer_pull` のそのファイルが `error` になり、部分ファイルが残らない。
- CI の `ssh-e2e.test.sh` の `transfer_push` の確認に、接続先のファイルの更新時刻 (秒まで) が手元と一致することの確認を 1 つ加えます (PR-04)。

### 4.9. 受入条件

1. 4.8 節のテストが、CI の全ジョブ (Windows と macOS を含む) で成功する。
2. `help_get` の `files` と `transfer` のトピック、日英の `tools.md`、`client.md`、`user-guide.md` に、4.7 節の内容がある。
3. `go vet ./...`、`go test ./...`、`make check-encoding check-modes` が成功する。

## 5. BL-172 Base64 の起動オプションの受け渡しの確認 (PR-05)

### 5.1. 目的

`--args-b64` と `probe.sh` の値の受け渡しを、bash 以外の POSIX のシェル (zsh、dash) の接続先と、中継のシェルが次の `ssh` を評価する入れ子の経路で確かめ、CI で確かめ続けます。

### 5.2. `ssh-e2e.test.sh` の変更

`.agents/skills/backscratcher-connect/tests/ssh-e2e.test.sh` を変えます。いまの確認 (207〜225 行。空白、`"`、`'`、`$`、`\` を含む `--allow-path` の値を `probe.sh` で渡し、`sys_get_info` が同じ値を報告する) を、次の組み合わせでも行います。

| 番号 | 経路 | 接続先のログイン シェル | コンテナー |
| --- | --- | --- | --- |
| S1 | 直接 (既存) | bash | Oracle Linux 10 |
| S2 | 直接 | zsh | Oracle Linux 10 |
| S3 | 直接 | dash | Debian |
| S4 | 入れ子 (`中継,接続先`)。中継のログイン シェルは bash | zsh | Oracle Linux 10 (中継と接続先は、同じコンテナーの別の利用者。中継から `127.0.0.1` へ接続) |
| S5 | 入れ子。中継のログイン シェルは dash | dash | Debian (同じ形) |

Table: 確かめる組み合わせ

- **設計の選択 (dash のイメージ)**: Oracle Linux 10 の標準のリポジトリには zsh はありますが、dash がありません (`dnf list --available dash zsh` で確認)。dash は、dash が `/bin/sh` である Debian のイメージ (`docker.io/library/debian:13`) で確かめます。イメージは、環境変数で差し替えられるようにします (いまの `BACKSCRATCHER_TEST_IMAGE` と同じ形)。
- **設計の選択 (入れ子の経路の作り方)**: コンテナーを増やさず、同じコンテナーの中で、中継の利用者から `127.0.0.1` の接続先の利用者へ `ssh` します。イメージに `ssh` のクライアントを加え、中継の利用者に、接続先の利用者へ入るためのテスト用の鍵を置きます (鍵は、テストの一時ディレクトリで作り、テストの終わりに消えます)。connect スキルの経路の指定 (`中継,接続先`) を、`remote.sh` を通して使います。
- 利用者ごとの `backscratcher` の配置は、いまの `deploy.sh` の手順を使います。
- S2〜S5 は、値の受け渡しの確認だけを行います。`session start` 経由のツール、転送、プロキシ、名前解決の確認は、S1 だけのままです。
- 値がそのまま届かない組み合わせが見つかった場合は、作業を止め、結果を示して、製品の不具合として直すか、文書の制限にするかを、新しい Q で確認します。
- CI の `skills` ジョブの時間の増加を、変更の前後で比べて、PR の説明と全体管理文書に記録します。増加が 3 分を超える場合は、マージの前に、手元での 1 回の確認に切り替えるかを、新しい Q で確認します。

### 5.3. 文書

日本語版を先に変え、英語版へ同じ内容を反映します。

- `docs/*/reference.md` の検証済みの範囲: 「`--args-b64` の値の SSH 経由の受け渡し」の「検証済」の行に、zsh と dash の接続先と、入れ子の経路を加えます (方法は CI の `skills` ジョブの `ssh-e2e.test.sh`、環境はイメージと版)。「未検証」の行 (390 行) は、確かめた範囲を除いた残り (確かめていない POSIX のシェル) があれば、その内容に書き直し、なければ削除します。
- `docs/*/user-guide.md` の検証済みの範囲: 「`probe.sh` のオプションの値」の行 (718 行) と「未検証」の行 (720 行) を、同じ形で直します。
- `docs/*/development.md` の `ssh-e2e.test.sh` の説明 (516 行) と、CI の `skills` ジョブの説明 (224 行) に、2 つ目のイメージと、確かめる組み合わせを加えます。
- 「中継のシェルが評価する入れ子の経路」の「未検証」の行 (`user-guide.md` の 715 行。BL-167) は、中継が WSL 2 や Windows の場合の行で、この案件では変えません。

### 5.4. 受入条件

1. CI の `skills` ジョブ (`ubuntu-latest` と `ubuntu-24.04-arm`) で、S1〜S5 が成功する。
2. 手元 (WSL2、`BACKSCRATCHER_TEST_RUNTIME=podman`) で、`ssh-e2e.test.sh` が成功する。
3. 日英の `reference.md`、`user-guide.md`、`development.md` が、5.3 節のとおりになっている。
4. `make check-encoding check-modes` と、CI の shellcheck が成功する。

## 6. リモートの不要なブランチの削除 (OPS-01)

対象は次の 6 本です。

- `docs/close-backscratcher-rename`
- `feature/rename-backscratcher`
- `feature/rename-remote-hands`
- `dependabot/go_modules/golang.org/x/sys-0.50.0`
- `dependabot/go_modules/github.com/modelcontextprotocol/go-sdk-1.9.0`
- `dependabot/go_modules/github.com/charmbracelet/x/vt-0.1.1`

手順:

1. `git ls-remote --heads origin` で、各ブランチの先頭のコミットの ID を取得し、全体管理文書の「反映と検証の記録」に記録します。
2. 削除の直前に、前の 3 本は `main` にないコミットが 0 件であること、後の 3 本は開いている PR がないことを、もう一度確かめます。条件を満たさないブランチは削除せず、ユーザーに確認します。
3. `git push origin --delete <ブランチ>` で、1 本ずつ削除します。
4. `git ls-remote --heads origin` で、6 本がないことと、`main` とこの案件のブランチが残っていることを確かめます。

受入条件: 6 本のコミットの ID が記録されていて、リモートに 6 本がないこと。ほかのブランチ、タグ、リリースを変えていないこと。

## 7. リリース (REL-01)

- PR-01〜PR-05 のマージと、`main` の CI の成功の後に作ります。
- **タグ**: 既存の形式 `vYYYYMMDD.N.N` です。日付は、リリースを作る日 (JST) です。その日付のタグがない場合は `vYYYYMMDD.0.0`、ある場合は 2 番目の数字を 1 つ上げます。
- **手順**: `gh release create <タグ> --target main --title <タグ> --notes-file <ノート>` で公開します。ワークフロー (`release.yml`) がアーカイブと `SHA256SUMS` を添付します。完了の後、アーカイブを取得し、`sha256sum -c SHA256SUMS` と `gh attestation verify` で確かめます。
- **リリース ノート**: 英語と日本語で、次を書きます。
    - 更新の注意: このリリースの `bridge` で転送を使うには、接続先の `backscratcher` も、このリリース以降にします。古い接続先では、`bridge` は起動のときに誤りで止まります (`--no-transfer` で、転送なしで起動できます)。
    - 変更: `net_exchange` は、受信がリセットなどの読み取りの誤りで終わった場合に、出力の `read_error` で示します。TLS 1.3 でクライアント証明書を求めたサーバーが、何も送らずに接続をリセットした場合は、誤りを返します。
    - 修正: `net_exchange` の `close_write` が、TLS 1.3 でクライアント証明書を求め、先に話すサーバーで働かなかった。
    - 追加: `transfer_push` と `transfer_pull` が、更新時刻を保持します。`fs_write` の入力 `mod_time`、`fs_manifest` の出力 `mod_time`。
    - テストと CI: `TestJobStdin` の待ち方、zsh と dash の接続先と入れ子の経路での `--args-b64` の確認。
- **受入条件**: Release にアーカイブ 2 つと `SHA256SUMS` があること。`sha256sum -c` と `gh attestation verify` が成功すること (`gh attestation verify` が何も表示しない場合は、`--format json` で署名したワークフローとタグを確かめます)。Linux amd64 のバイナリーが、タグの版を報告すること。

## 8. 知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| `net_exchange` の受信の終わり方の分類 (アラート、正常な終了、時間切れ、そのほかの誤り) と、`read_error` の文の作り方 | `internal/tools/net_exchange.go` の `receive` のコメント、`docs/*/tools.md`、`internal/tools/help/network.md` |
| Windows では、相手が閉じた後に送信すると、読み取りがアラートではなく接続の誤りになるため、証明書を求められた TLS 1.3 の接続の、受信なしの誤りを、拒否の可能性として報告すること | `internal/tools/net_exchange.go` のコメント (判定の箇所) |
| `prefixConn` が、包んだ接続の `CloseWrite` を渡す理由 | `internal/tools/net_tls.go` の `prefixConn` のコメント |
| `job_read` は、`offset` より後に出力があるとすぐに返るため、終了を待つ読み取りは `next_offset` を進めること | `internal/server/tools_test.go` の `TestJobStdin` のコメント。`internal/tools/help/jobs.md` に同じ注意がない場合は、1 文を加える (PR-02) |
| 転送が、すべての書き込みに `mod_time` を付ける理由と、`unchanged` のファイルを変えないこと | `internal/bridge/transfer.go` の `sendFile` と `fetchFile` のコメント、`docs/*/client.md` |
| マニフェストの `mod_time` の書式 (UTC、秒より細かい桁) と、`fs_stat` との違い | `internal/wire/wire.go` の `ManifestEntry` のコメント、`docs/*/tools.md` |
| dash の接続先に Debian のイメージを使う理由と、入れ子の経路の作り方 | `ssh-e2e.test.sh` の先頭のコメント、`docs/*/development.md` |

Table: 知見の反映計画

コードのコメントとスキルのスクリプトのコメントは、英語で書きます。作業の経緯 (どの案件で、どの失敗から分かったか) は、コメントと文書に書きません。

## 9. 残課題一覧の扱い

- 作業中に気付いた事項は、気付いた時点で `261211-backlog-iteration6-backlog.md` に追記します。
- 案件の終わりに、`261211-backlog-iteration6-backlog.md` を再構築します。対策元 `261210-backlog-iteration5-backlog.md` のうち、BL-164 の点 3、BL-166、BL-167、BL-168 を転記します。BL-171 と BL-172 は、この案件で解消した場合は除きます。
- 対策元の BL-164 は「一部対応済み (点 3 は次フェーズへ転記)」、BL-169 と BL-170 は「対応済み」、BL-165 は「容認 (文書に記載済み)」、BL-166、BL-167、BL-168 は「次フェーズへ転記」にします。
- 第 3 ゲートの承認の後、対策元の案件 `261210-backlog-iteration5` の記録を `docs/prompts/past/` へ移し、リンクの検査 (`go test ./internal/doclinks`) を通します。

## 10. 設計の選択の一覧

| 番号 | 節 | 選んだ内容 | 理由 |
| --- | --- | --- | --- |
| 1 | 2.2 | `read_error` の値は、`*net.OpError` の中の誤りの文 (アドレスを含まない) | 確認で示した例の形 (`read: connection reset by peer`)。アドレスは `remote_addr` にある |
| 2 | 2.2 | TLS の終了の通知のない切断 (`unexpected EOF`) も `read_error` で示す | 正常な終了でも時間切れでもアラートでもない誤りのため |
| 3 | 2.3 | 拒否の可能性を示す誤りの文の末尾に、OS の誤りの文を付ける | 原因を読めるようにするため |
| 4 | 2.3 | 「0 バイト」は、送信の前の待ちで読んだデータを含めて数える | 待ちで読んだデータも、受信したデータのため |
| 5 | 4.2 | `mod_time` は、アクセス時刻にも設定する | `fs_copy` と同じ |
| 6 | 4.3 | マニフェストの `mod_time` は、UTC で、秒より細かい桁を付ける | ファイル システムの細かさを落とさないため |
| 7 | 4.4 | 転送は、すべての書き込みに `mod_time` を付ける | 呼び出しを増やさないため |
| 8 | 4.5 | マニフェストに `mod_time` がない場合は、そのファイルを `error` にする | 黙って違う更新時刻にしないため |
| 9 | 5.2 | dash の接続先は Debian のイメージ | Oracle Linux 10 の標準のリポジトリに dash がない |
| 10 | 5.2 | 入れ子の経路は、同じコンテナーの別の利用者で作る | コンテナーとネットワークを増やさないため |
| 11 | 5.2 | CI の時間の増加が 3 分を超える場合は、Q で確認する | 確認で、増加が大きい場合は確認するとしたため。3 分は、この文書が置いた目安 |
| 12 | 1.2 | 再実行で成功した CI の失敗は、残課題一覧に追記する | 変更と無関係に見える失敗を、見失わないため |
| 13 | 4.4 | 再開で、部分ファイルの内容がすでに転送元の全体と一致する場合は、照合の前に末尾へ 0 バイトの `fs_write` (`mod_time` 付き) を 1 回呼ぶ (第 2 ゲートの後に、PR-04 の実装の前の確認で追加) | この場合は内容を書き込まないため、ほかの方法では転送元の更新時刻を設定できない。内容の再送は 0 バイトのまま |

Table: 設計の選択
