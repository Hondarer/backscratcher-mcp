<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-11 10:52:04 JST
最終更新エージェント: claude code (session_01KJc53T4iC8qNguacpVdfYs)
稼働 OS: Linux (WSL)
上流文書: 261211-backlog-iteration6-overview.md (全体管理文書)、261211-backlog-iteration6-discussion.md (検討用 Markdown)、261211-backlog-iteration6-lightadr.md (簡易 ADR)、261210-backlog-iteration5-backlog.md (対策元の残課題一覧)。261211-backlog-iteration6-design.md (最終仕様)。削除されている場合があります。
下流文書: 261211-backlog-iteration7-overview.md (継続案件の全体管理文書)、261211-backlog-iteration7-discussion.md (継続案件の検討用 Markdown)、261211-backlog-iteration7-lightadr.md (継続案件の簡易 ADR)、261211-backlog-iteration7-design.md (継続案件の最終仕様)、261211-backlog-iteration7-backlog.md (継続案件の残課題一覧。随時追記中)。削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。「整理状態」が「整理済み」であれば、この文書が案件の終わりの残件の一覧です。次の案件では、この文書を対策元として扱います。
-->

# 261211 残課題対策 6 残課題一覧

ファイル名: `261211-backlog-iteration6-backlog.md`

## 案件の識別

案件名: `261211-backlog-iteration6`  
作成日: `2026-12-11`  
整理状態: 整理済み

この文書は、案件 `261211-backlog-iteration6` の終わりの残件の一覧です。対策元 [261210-backlog-iteration5-backlog.md](261210-backlog-iteration5-backlog.md) のうち、この案件で対処しなかった BL-164 の点 3、BL-166、BL-167、BL-168 を、BL-173〜BL-176 として転記しました (Q-002 の回答)。BL-177 は、この案件の作業中に気付いた事項です。対策元の BL-165 は容認として閉じ、BL-164 の点 1、BL-169、BL-170 は対応済みです。この案件の作業中に追記した BL-171 と BL-172 は、この案件で対応済みのため、一覧から除きました (経緯は [全体管理文書](261211-backlog-iteration6-overview.md) にあります)。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-173 | 転送の、空のディレクトリ、シンボリック リンク、転送先にだけあるファイルの扱い (BL-152 の点 3) | 過去 backlog からの転記 / 機能追加 | 低 | 一部対応済み (空のディレクトリは案件 `261211-backlog-iteration7` の PR #237 と PR #239)。シンボリック リンクと削除は次フェーズへ転記 (BL-179) |
| BL-174 | ユーザーの確認で残った項目 (M-02 の supervisor、M-03 の再起動、M-04、M-07、M-19) | 過去 backlog からの転記 / 検証 | 低 | 次フェーズへ転記 (BL-180) |
| BL-175 | 中継のシェルが評価する入れ子の経路 (W-13) が未検証 | 過去 backlog からの転記 / 検証 | 低 | 対応済み (案件 `261211-backlog-iteration7` の PR #236) |
| BL-176 | Windows の接続先での `winget` の `--proxy` (W-15) が未検証 | 過去 backlog からの転記 / 検証 | 低 | 対応済み (案件 `261211-backlog-iteration7` の OPS-01 と PR #240。`winget` は `--proxy` で中継プロキシを使えないことを制限に記載) |
| BL-177 | `TestHTTPAndCONNECTWithMCP` が、リリースのビルドで断続的に失敗する | 作業中摘出 / テスト | 中 | 対応済み (案件 `261211-backlog-iteration7` の PR #238) |

## BL-173 転送の、空のディレクトリ、シンボリック リンク、転送先にだけあるファイルの扱い (BL-152 の点 3)

### 概要と問題点

- **現状の事象**: `transfer_push` と `transfer_pull` は、空のディレクトリとシンボリック リンクを転送せず、転送先の余分なファイルを削除しません (文書化された制限です)。更新時刻の保持 (BL-152 の点 1) は、案件 `261211-backlog-iteration6` で対応済みです。
- **本来あるべき姿**: 未定です。需要があれば、範囲を決めます。

### 経緯と見送り理由

- **摘出契機**: 対策元 [261208-backlog-iteration3-backlog.md](261208-backlog-iteration3-backlog.md) の BL-045 のうち、再開のほかの範囲です。
- **今回の見送り理由**: 案件 `261211-backlog-iteration6` の Q-001 と Q-002 の回答で、対象外とし、転記すると決まったためです。3 つとも、転送の仕様を広げる変更です。
- **転記元**: 対策元 [261210-backlog-iteration5-backlog.md](261210-backlog-iteration5-backlog.md) の BL-164 を、案件 `261211-backlog-iteration6` の終わりに転記しました ([LADR-001](261211-backlog-iteration6-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。
- **継続作業での経緯と対処**: 案件 `261211-backlog-iteration7` (検討 ID は同じ。全体管理文書は [261211-backlog-iteration7-overview.md](../current/261211-backlog-iteration7-overview.md)) で、2026-12-11 に検討を始めました。検討用 Markdown の [Q-001](../current/261211-backlog-iteration7-discussion.md#q-001-bl-173-転送の空のディレクトリとリンクと余分なファイルの扱い) で、扱いを確認中です。扱いは未決定です。エージェントの推奨は、空のディレクトリだけを対象にし、ほかの 2 つを先送りすることです。 2026-12-11 10:21 JST の回答 (A) で、空のディレクトリだけを案件 `261211-backlog-iteration7` の対象にし、シンボリック リンクと、転送先にだけあるファイルの削除は、先送りと決まりました。先送りの 2 点は、[261211-backlog-iteration7-backlog.md](../current/261211-backlog-iteration7-backlog.md) の BL-179 に転記しました。空のディレクトリの仕様 (作る範囲、取得の側の手段、報告の形) は、同じ検討用 Markdown の Q-008〜Q-010 で確認中です。 2026-12-11 10:44 JST の回答 (Q-008〜Q-010 はすべて A) で、除外に当たらないディレクトリはすべて作る、取得の側は `fs_manifest` の出力 `dirs` を使う、転送の出力に件数 `dirs` を加える、と決まりました。最終仕様は [261211-backlog-iteration7-design.md](../current/261211-backlog-iteration7-design.md) の第 4 章 (PR-03、PR-04) です。2026-12-11 11:15 JST に第 2 ゲートで承認され、空のディレクトリの転送を PR #237 と PR #239 で対応しました。シンボリック リンクと転送先にだけあるファイルは、[261211-backlog-iteration7-backlog.md](../current/261211-backlog-iteration7-backlog.md) の BL-179 に転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/transfer.go`、`docs/*/client.md` の転送の制限
- **放置した場合のリスク**: 空のディレクトリとシンボリック リンクは転送先にできず、転送先にだけあるファイルは残ります。

### 推奨される対応策

- **恒久対応案**: 需要が確かめられた点から、仕様を決めます。
- **参考情報**: 案件 `261210-backlog-iteration5` の検討用 Markdown の Q-010、簡易 ADR の LADR-007。更新時刻の保持は、案件 `261211-backlog-iteration6` の LADR-004

## BL-174 ユーザーの確認で残った項目 (M-02 の supervisor、M-03 の再起動、M-04、M-07、M-19)

### 概要と問題点

- **現状の事象**: ユーザーの確認で、次が確かめられていません。M-02: VS Code 1.149.0 で agent host の supervisor が起動する条件が作れず、supervisor がある場合の `status.sh` の検査が未確認。M-03: VS Code のすべてのウィンドウを閉じる再起動の後に、更新の待機中の版が当たらないこと。M-04: 版の更新を求める通知。M-07: Linux と macOS の VS Code。M-19: 実際の Azure OpenAI のリソース。
- **本来あるべき姿**: 各項目が確かめられ、文書の行が「検証済」になります。

### 経緯と見送り理由

- **摘出契機**: ユーザーの確認 (M-01〜M-20) で残りました。ユーザーの指示「M-07, 19 は未検証のまま残して。時間があるときに取り組む」「vscodeを全部閉じるのはかなり後になるので、backlogでもいいです」によります。
- **今回の見送り理由**: 案件 `261211-backlog-iteration6` の Q-001 と Q-002 の回答で、対象外とし、転記すると決まったためです。
- **転記元**: 対策元 [261210-backlog-iteration5-backlog.md](261210-backlog-iteration5-backlog.md) の BL-166 を、案件 `261211-backlog-iteration6` の終わりに転記しました ([LADR-001](261211-backlog-iteration6-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。
- **継続作業での経緯と対処**: 案件 `261211-backlog-iteration7` (検討 ID は同じ。全体管理文書は [261211-backlog-iteration7-overview.md](../current/261211-backlog-iteration7-overview.md)) で、2026-12-11 に検討を始めました。検討用 Markdown の [Q-002](../current/261211-backlog-iteration7-discussion.md#q-002-bl-174-ユーザーの確認で残った項目の扱い) で、扱いを確認中です。扱いは未決定です。エージェントの推奨は、5 項目とも先送りして転記することです。 2026-12-11 10:21 JST の回答 (A) で、5 項目とも先送りと決まり、[261211-backlog-iteration7-backlog.md](../current/261211-backlog-iteration7-backlog.md) の BL-180 に転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/*/vscode-remote-ssh.md`、`docs/*/coding-agents.md` の「未検証」の行
- **放置した場合のリスク**: 該当の行は「未検証」のまま残ります。

### 推奨される対応策

- **恒久対応案**: 検証の記録の手順で、ユーザーの都合のよい時期に実施します。M-02 は、supervisor が起動する VS Code の版と操作を先に調べます。
- **参考情報**: 検証の記録の「PR-19 ユーザーの確認」

## BL-175 中継のシェルが評価する入れ子の経路 (W-13) が未検証

### 概要と問題点

- **現状の事象**: connect スキルの入れ子の経路 (`HOST1,HOST2`) で、中継のシェル (WSL 2 の bash、Windows の cmd と PowerShell) が値を評価する組み合わせを確かめていません。最終仕様の 3.3 節の W-13 は、test-bed の WSL 2 を使う予定でしたが、test-bed に WSL がインストールされていませんでした。
- **本来あるべき姿**: 2 つの組み合わせ (中継が WSL 2 で接続先が Windows、中継が Windows で接続先が WSL 2 の sshd) で、配置と `probe.sh` が成功し、値がそのまま届くことが確かめられています。

### 経緯と見送り理由

- **摘出契機**: PR-18 で、test-bed の前提を確かめたときに見つかりました。
- **今回の見送り理由**: 案件 `261211-backlog-iteration6` の Q-001 と Q-002 の回答で、対象外とし、転記すると決まったためです。
- **転記元**: 対策元 [261210-backlog-iteration5-backlog.md](261210-backlog-iteration5-backlog.md) の BL-167 を、案件 `261211-backlog-iteration6` の終わりに転記しました ([LADR-001](261211-backlog-iteration6-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。
- **継続作業での経緯と対処**: 案件 `261211-backlog-iteration7` (検討 ID は同じ。全体管理文書は [261211-backlog-iteration7-overview.md](../current/261211-backlog-iteration7-overview.md)) で、2026-12-11 に検討を始めました。検討用 Markdown の [Q-003](../current/261211-backlog-iteration7-discussion.md#q-003-bl-175-中継のシェルが評価する入れ子の経路の扱い) で、扱いを確認中です。扱いは未決定です。棚卸しで、中継が POSIX のシェルの場合は CI (`ssh-e2e.test.sh`) で検証済みで、CI の `ssh-windows` ジョブには入れ子の確認がないことを確かめました。エージェントの推奨は、`ssh-windows` ジョブに入れ子の経路を加えて、Windows のシェルの中継を確かめることです (test-bed は使わない)。 2026-12-11 10:21 JST の回答 (A) で、推奨のとおり、案件 `261211-backlog-iteration7` の対象と決まりました。 最終仕様は [261211-backlog-iteration7-design.md](../current/261211-backlog-iteration7-design.md) の第 5 章 (PR-05) です。WSL 2 の組み合わせは確かめず、文書の「未検証」の行として残します。第 2 ゲートで承認され、PR #236 で対応しました (CI の `ssh-windows` ジョブで、cmd、PowerShell 5.1、PowerShell 7、bash の中継を検証済み)。

### 影響範囲とリスク

- **影響対象**: `docs/*/user-guide.md` の「中継のシェルが評価する入れ子の経路」の行
- **放置した場合のリスク**: WSL などを中継にする経路で、オプションの値が変わって届く場合に気付けません。

### 推奨される対応策

- **恒久対応案**: test-bed に WSL 2 とディストリビューションを入れ、その中で sshd を起動してから、W-13 の手順で確かめます。WSL の導入は、test-bed の利用の範囲 (Q-015) で、ユーザーに確かめてから行います。
- **参考情報**: 検討用 Markdown の Q-015、最終仕様の 3.3 節、全体管理文書の反映と検証の記録 (PR-18)

## BL-176 Windows の接続先での `winget` の `--proxy` (W-15) が未検証

### 概要と問題点

- **現状の事象**: test-bed の SSH のセッション (昇格した管理者) では、`winget search` が `--proxy` なしでも `0x8a15000f : Data required by the source is missing` で失敗します。`winget source update` は成功しますが、検索は失敗のままです。そのため、`--proxy` で中継プロキシを指定したときの動作を確かめられませんでした。
- **本来あるべき姿**: SSH のセッションで `winget` が動く条件が分かり、`--proxy` で中継プロキシを経由することが確かめられています。

### 経緯と見送り理由

- **摘出契機**: PR-18 で見つかりました。
- **今回の見送り理由**: 案件 `261211-backlog-iteration6` の Q-001 と Q-002 の回答で、対象外とし、転記すると決まったためです。
- **転記元**: 対策元 [261210-backlog-iteration5-backlog.md](261210-backlog-iteration5-backlog.md) の BL-168 を、案件 `261211-backlog-iteration6` の終わりに転記しました ([LADR-001](261211-backlog-iteration6-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。
- **継続作業での経緯と対処**: 案件 `261211-backlog-iteration7` (検討 ID は同じ。全体管理文書は [261211-backlog-iteration7-overview.md](../current/261211-backlog-iteration7-overview.md)) で、2026-12-11 に検討を始めました。検討用 Markdown の [Q-004](../current/261211-backlog-iteration7-discussion.md#q-004-bl-176-winget-のプロキシの指定の扱い) で、扱いを確認中です。扱いは未決定です。棚卸しで、手元の Windows (WSL のホスト) では `winget` v1.30.320 が動き、管理者の設定 `ProxyCommandLineOptions` が Disabled であることを確かめました (設定は変えていません)。エージェントの推奨は、手元の Windows で設定を一時的に有効にして `--proxy` を確かめ、SSH のセッションで失敗することを制限に書くことです。 2026-12-11 10:21 JST の回答は、推奨と違う B (test-bed の SSH のセッションで `winget` が動く条件を調べる) で、案件 `261211-backlog-iteration7` の対象と決まりました。補足は「test-bed 内でユーザーが Claude Code を動作させ、あなたはそれをセッション間通信で利用してよい。」です。test-bed の状態を変える操作の範囲を、Q-011 で確認中です。 2026-12-11 10:44 JST の回答 (Q-011 は A) で、`winget source reset --force`、パッケージの登録、`ProxyCommandLineOptions` の有効化 (確認の後に戻す) を行ってよいと決まりました。補足は「チェックポイントを作り、作業がすべて終了した後に、チェックポイントを削除すればよい。」です。最終仕様は [261211-backlog-iteration7-design.md](../current/261211-backlog-iteration7-design.md) の第 6 章 (OPS-01、PR-06) です。第 2 ゲートで承認され、OPS-01 で test-bed の SSH のセッションで確かめました。`winget` は認証の値を含むプロキシの URL を受け付けないため、`--proxy` で中継プロキシを使えません。この動作を、PR #240 で文書の制限に書きました。test-bed は、作業の後にチェックポイントの時点へ戻しました。

### 影響範囲とリスク

- **影響対象**: `docs/*/client-proxy.md` の「`winget` のプロキシの指定 (`--proxy`)」の行
- **放置した場合のリスク**: Windows の接続先で、`winget` を中継プロキシ経由で使えるかが分かりません。

### 推奨される対応策

- **恒久対応案**: SSH のセッションで `winget` のソース (Microsoft.Winget.Source のパッケージ) を使える状態にする方法 (`winget source reset --force`、パッケージの登録など) を調べ、使える状態で `--proxy` を確かめます。使えない場合は、その動作を制限に書きます。
- **参考情報**: 全体管理文書の反映と検証の記録 (PR-18)

## BL-177 `TestHTTPAndCONNECTWithMCP` が、リリースのビルドで断続的に失敗する

### 概要と問題点

- **現状の事象**: `v20261211.0.0` のリリースのワークフロー (run 48659553992 の 2 回目、`ubuntu-latest` の `build` ジョブ) で、`internal/clientproxy` の `TestHTTPAndCONNECTWithMCP` が失敗しました。ログは `proxy_test.go:95: http://127.0.0.1:41683 response differs: 65536, <nil>` で、応答が 65536 バイトで途切れています。直前の接続の記録は `bytes_to_destination=1000181 bytes_from_destination=65693` です。`internal/clientproxy` は、この案件で変えていません (最後の変更は BL-049)。失敗したジョブを再実行しました。
- **本来あるべき姿**: テストが安定して成功し、リリースのビルドが変更と無関係な理由で失敗しないこと。

### 経緯と見送り理由

- **摘出契機**: 案件 `261211-backlog-iteration6` の REL-01 で、リリースのワークフローが失敗しました (最終仕様の設計の選択 12 により、残課題一覧に追記)。同じ実行の 1 回目は、`dns-lib (arm64)` が 26 分止まったため取り消しました。
- **今回の見送り理由**: この案件の対象の外の、既存のテストの断続的な失敗で、原因の調査が要るためです。
- **継続作業での経緯と対処**: 案件 `261211-backlog-iteration7` (検討 ID は同じ。全体管理文書は [261211-backlog-iteration7-overview.md](../current/261211-backlog-iteration7-overview.md)) で、2026-12-11 に検討を始めました。検討用 Markdown の [Q-005](../current/261211-backlog-iteration7-discussion.md#q-005-bl-177-プロキシのテストの断続的な失敗の扱い) と [Q-007](../current/261211-backlog-iteration7-discussion.md#q-007-中継の途中で切れた応答の見せ方) で、扱いを確認中です。棚卸しで、次を確かめました (WSL2、Oracle Linux 8.10、amd64、go1.27.5、`main` の `6a47215`)。
    - 再現: 負荷のない `go test -count=2000` は 2000 回とも成功。CPU を 2 個に絞って 8 プロセスを同時に動かすと、計 2000 回のうち 10 回が、CI と同じ形 (平文の HTTP の応答が途中で終わり、誤りなし) で失敗しました。
    - 原因: テストの待ち方ではなく、実装 (`internal/clientproxy/target.go` の `serveRequest`) の問題です。接続先の側のプロキシが応答を書き始めると、Go の HTTP/1 のサーバーが要求の本体を閉じます。要求を送っている `http.Transport` の最後の読み取りがまだ終わっていないと、`http: invalid Read on closed Body` で失敗し、`http.Transport` がストリームを閉じます。応答の本体の写しは途中で終わりますが、`serveRequest` は写しの誤りを見ないため、利用者には短い応答が正常に終わったように届きます。影響は、平文の HTTP の、本体のある要求だけです (HTTPS の `CONNECT` は通りません)。
    - 直す案の試行: 一時ディレクトリの複製で、`serveRequest` に `http.ResponseController` の `EnableFullDuplex` を加えると、同じ負荷の 2000 回が成功しました。リポジトリのコードは変えていません。
    - エージェントの推奨は、今回の対象にして実装を直すこと (Q-005) と、途中で切れた応答を、切れたと分かる形で終えること (Q-007) です。
    - 2026-12-11 10:21 JST の回答 (Q-005 は A、Q-007 は A) で、案件 `261211-backlog-iteration7` の対象にして実装の原因を直し、途中で切れた応答は利用者との接続を切ると決まりました。
    - 最終仕様は [261211-backlog-iteration7-design.md](../current/261211-backlog-iteration7-design.md) の第 2 章 (PR-01) です。第 2 ゲートで承認され、PR #238 で対応しました (同じ負荷の 2000 回が成功)。

### 影響範囲とリスク

- **影響対象**: `internal/clientproxy/proxy_test.go` の `TestHTTPAndCONNECTWithMCP`、またはクライアント経由の HTTP プロキシの中継 (応答の途切れが実装の問題である可能性は未確認)
- **放置した場合のリスク**: リリースと CI が、変更と無関係に失敗します。実装の問題の場合は、大きな応答が途中で途切れる可能性があります。

### 推奨される対応策

- **恒久対応案**: 65536 バイト (64 KiB) で途切れる条件を、手元での繰り返しの実行 (`-count`、`-race`) で再現し、テストの待ち方の問題か、中継の実装の問題かを切り分けます。
- **参考情報**: run 48659553992 の `build` ジョブのログ
