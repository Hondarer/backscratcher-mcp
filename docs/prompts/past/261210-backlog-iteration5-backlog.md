<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-11 07:21:55 JST
最終更新エージェント: claude code (session_01KJc53T4iC8qNguacpVdfYs)
稼働 OS: Linux (WSL)
上流文書: 261210-backlog-iteration5-overview.md (全体管理文書)、261210-backlog-iteration5-discussion.md (検討用 Markdown)、261210-backlog-iteration5-lightadr.md (簡易 ADR)、261210-backlog-iteration5-design.md (最終仕様)、261208-backlog-iteration4-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: 継続案件 `261211-backlog-iteration6` の 261211-backlog-iteration6-overview.md (全体管理文書)、261211-backlog-iteration6-discussion.md (検討用 Markdown)、261211-backlog-iteration6-lightadr.md (簡易 ADR)、261211-backlog-iteration6-design.md (最終仕様)、261211-backlog-iteration6-backlog.md (残課題一覧)。削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認します。この文書は、案件の終わり (作業 WBS の 4.12) に、対策元の未対処の項目の転記を含めて作成しました。
-->

# 261210 残課題対策 5 残課題一覧

ファイル名: `261210-backlog-iteration5-backlog.md`

## 案件の識別

案件名: `261210-backlog-iteration5`  
作成日: `2026-12-10`  
整理状態: 整理済み

この文書は、案件 `261210-backlog-iteration5` の残課題 7 件を記録します。対策元 [261208-backlog-iteration4-backlog.md](../past/261208-backlog-iteration4-backlog.md) のうち対象にしなかった 5 件を、案件の終わりに転記しました。作業中に見つけた 2 件 (BL-169、BL-170) を加えました。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-164 | 転送の、更新時刻の扱いと、空のディレクトリなどの扱い (BL-152 の点 1 と点 3) | 対策元からの再編 / 機能追加 | 低 | 一部対応済み (点 1。点 3 は次フェーズへ転記) |
| BL-165 | 遅い SSH の経路での MCP の送信の割合 (送信の先読み) | 過去 backlog からの転記 / 機能追加 | 低 | 容認 (文書に記載済み) |
| BL-166 | ユーザーの確認で残った項目 (M-02 の supervisor、M-03 の再起動、M-04、M-07、M-19) | 過去 backlog からの転記 / 検証 | 低 | 次フェーズへ転記 |
| BL-167 | 中継のシェルが評価する入れ子の経路 (W-13) が未検証 | 過去 backlog からの転記 / 検証 | 低 | 次フェーズへ転記 |
| BL-168 | Windows の接続先での `winget` の `--proxy` (W-15) が未検証 | 過去 backlog からの転記 / 検証 | 低 | 次フェーズへ転記 |
| BL-169 | `net_exchange` の待ちで読んだデータがある場合に `close_write` が無視される | 作業中摘出 / 不具合 | 低 | 対応済み |
| BL-170 | `net_exchange` が、アラートでも EOF でもない読み取りの誤り (リセットなど) を成功として返す | 作業中摘出 / 不具合 | 中 | 対応済み |

## BL-164 転送の、更新時刻の扱いと、空のディレクトリなどの扱い (BL-152 の点 1 と点 3)

### 概要と問題点

- **現状の事象**: `transfer_push` と `transfer_pull` について、次の 2 点が残っています (BL-152 の点 2 のファイルごとの往復は、案件 `261210-backlog-iteration5` の Q-003 の回答で容認として閉じました)。
    - 更新時刻を保持しないこと。変更のないファイルの判定は、両端で全体の SHA-256 を計算して行います。変更のない大きなツリーの再同期でも、両端のディスクの全体を読みます (回線は使いません)。
    - 空のディレクトリとシンボリック リンクを転送しないことと、転送先の余分なファイルを削除しないこと (文書化された制限です)。
- **本来あるべき姿**: 未定です。需要があれば、範囲を決めます。点 1 は、ユーザーのコメント「点1は時刻を追加したほうがいいので残す。」により、更新時刻を加える方向です。保持 (転送先に同じ更新時刻を設定) と比較 (変更の判定に使う) のどちらにするかは、対策する案件で決めます。

### 経緯と見送り理由

- **摘出契機**: 対策元 [261208-backlog-iteration3-backlog.md](../past/261208-backlog-iteration3-backlog.md) の BL-045 のうち、再開のほかの範囲です。
- **今回の見送り理由**: Q-010 の回答で、再開 (A、B) だけを実施すると決まったためです。更新時刻による比較は、節約できるのがディスクの読み取りだけで、内容が違うのに「変更なし」と判定する場合があり、接続先のツールの入力と出力も変わります。ほかの 2 点は、転送の仕様を広げる変更です。
- **転記元**: 対策元 [261208-backlog-iteration4-backlog.md](../past/261208-backlog-iteration4-backlog.md) の BL-152 を、案件 `261210-backlog-iteration5` の終わりに転記しました ([LADR-001](261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。
- **継続作業での経緯と対処**: 2026-12-11、継続案件 `261211-backlog-iteration6` ([261211-backlog-iteration6-overview.md](../current/261211-backlog-iteration6-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261211-backlog-iteration6-discussion.md#q-001-今回の対象とする課題))。 2026-12-11、Q-001 の回答で、点 1 (更新時刻) は継続案件の対象、点 3 (空のディレクトリ、シンボリック リンク、転送先にだけあるファイル) は対象外で、Q-002 の回答により、継続案件の残課題一覧へ転記すると決まりました ([LADR-001](../current/261211-backlog-iteration6-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。点 1 の方式は、継続案件の Q-007〜Q-009 で確認中です。 2026-12-11、Q-007〜Q-009 の回答で、点 1 は、保持だけを加え (変更の判定は SHA-256 のまま)、内容が同じファイルの更新時刻は合わせず、`fs_write` の入力 `mod_time` で設定すると決まりました ([LADR-004](../current/261211-backlog-iteration6-lightadr.md#ladr-004-転送の更新時刻の保持-bl-164-の点-1))。最終仕様 [261211-backlog-iteration6-design.md](../current/261211-backlog-iteration6-design.md) の第 4 章を作成し、点 1 の状態を「対応中」にしました (承認待ち)。 2026-12-11、点 1 は PR #230 と PR #231 で対処し、CI の成功の後にマージしました。 2026-12-11、案件の終わりの整理で、継続案件の残課題一覧 [261211-backlog-iteration6-backlog.md](../current/261211-backlog-iteration6-backlog.md) の BL-173 へ点 3 を転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/transfer.go`、`internal/wire/wire.go` の `ManifestEntry`、`internal/tools/search.go` の `fs_manifest`、`internal/tools/files.go` の `fs_write`
- **放置した場合のリスク**: 大きなツリーの再同期に、両端のディスクの読み取りの時間がかかります。空のディレクトリとシンボリック リンクは転送先にできず、転送先にだけあるファイルは残ります。

### 推奨される対応策

- **恒久対応案**: 需要が確かめられた点から、仕様を決めます。更新時刻による比較は、既定を SHA-256 のままにし、引数で選ぶ形が考えられます。
- **参考情報**: 検討用 Markdown の Q-010、簡易 ADR の LADR-007

## BL-165 遅い SSH の経路での MCP の送信の割合 (送信の先読み)

### 概要と問題点

- **現状の事象**: 帯域を絞った SSH の経路 (1[MiB/s]) で、大きな `transfer_push` と MCP の要求を同時に送ると、MCP の送信の割合は 6.5[%] で、最終仕様の基準 2 (20[%] 以上) を満たしませんでした (PR-08、検証の記録)。`bridge` が公平に分けるのは自身が SSH の標準入力へ書く順序で、その先の `ssh` の送信のバッファーと TCP のバッファーに、先に書いたファイル転送のデータが溜まることが原因の候補です。
- **本来あるべき姿**: 遅い経路でも、ファイル転送の最中の MCP の応答が、大きく遅れません。

### 経緯と見送り理由

- **摘出契機**: 対策元 `261208-backlog-iteration3-backlog.md` の BL-111 を、PR-08 (PR #205) で計測した結果、基準 2 を満たさなかったため、次フェーズへ転記しました。
- **今回の見送り理由**: 対策 (送信の先読み、または書き込みの量の制御) は、この案件の範囲外です (最終仕様の 2.9 節)。
- **転記元**: 対策元 [261208-backlog-iteration4-backlog.md](../past/261208-backlog-iteration4-backlog.md) の BL-155 を、案件 `261210-backlog-iteration5` の終わりに転記しました ([LADR-001](261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。
- **継続作業での経緯と対処**: 2026-12-11、継続案件 `261211-backlog-iteration6` ([261211-backlog-iteration6-overview.md](../current/261211-backlog-iteration6-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261211-backlog-iteration6-discussion.md#q-001-今回の対象とする課題))。 2026-12-11、Q-001、Q-002 の回答で、継続案件の対象外で、容認として閉じ、継続案件の残課題一覧へ転記しないと決まりました ([LADR-001](../current/261211-backlog-iteration6-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。`docs/*/port-forward.md` の制限 (計測の値) と検証済みの範囲の「未検証」の行は、いまのまま残します。文書では、基準を満たさなかったのはローカル転送のデータの割合 (6.5%) で、同じ計測で MCP の応答は 1 秒以内でした。状態を「容認 (文書に記載済み)」にしました。

### 影響範囲とリスク

- **影響対象**: `internal/bridge` のチャネルの送信、`docs/*/port-forward.md` の検証済みの範囲 (「未検証」の行と制限)
- **放置した場合のリスク**: 遅い回線で大きなファイルを転送している間、MCP の操作の応答が遅れます。

### 推奨される対応策

- **恒久対応案**: SSH の標準入力へ書く量を、送信の待ち (書き込みの遅れ) に応じて絞るか、データのチャネルの書き込みを小さく分けて、MCP のフレームが先に出られるようにします。同じ中継 (検証の記録の「中継のプログラム」) で計測し直します。
- **参考情報**: PR #205、`261208-backlog-iteration4-validation.md` の「PR-08」

## BL-166 ユーザーの確認で残った項目 (M-02 の supervisor、M-03 の再起動、M-04、M-07、M-19)

### 概要と問題点

- **現状の事象**: ユーザーの確認で、次が確かめられていません。M-02: VS Code 1.149.0 で agent host の supervisor が起動する条件が作れず、supervisor がある場合の `status.sh` の検査が未確認。M-03: VS Code のすべてのウィンドウを閉じる再起動の後に、更新の待機中の版が当たらないこと。M-04: 版の更新を求める通知。M-07: Linux と macOS の VS Code。M-19: 実際の Azure OpenAI のリソース。
- **本来あるべき姿**: 各項目が確かめられ、文書の行が「検証済」になります。

### 経緯と見送り理由

- **摘出契機**: ユーザーの確認 (M-01〜M-20) で残りました。ユーザーの指示「M-07, 19 は未検証のまま残して。時間があるときに取り組む」「vscodeを全部閉じるのはかなり後になるので、backlogでもいいです」によります。
- **今回の見送り理由**: ユーザーの時間と環境 (すべての VS Code の終了、Linux と macOS の機械、Azure の契約) が要ります。
- **転記元**: 対策元 [261208-backlog-iteration4-backlog.md](../past/261208-backlog-iteration4-backlog.md) の BL-161 を、案件 `261210-backlog-iteration5` の終わりに転記しました ([LADR-001](261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。
- **継続作業での経緯と対処**: 2026-12-11、継続案件 `261211-backlog-iteration6` ([261211-backlog-iteration6-overview.md](../current/261211-backlog-iteration6-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261211-backlog-iteration6-discussion.md#q-001-今回の対象とする課題))。 2026-12-11、Q-001、Q-002 の回答で、継続案件の対象外で、継続案件の残課題一覧へ転記すると決まりました ([LADR-001](../current/261211-backlog-iteration6-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。 2026-12-11、案件の終わりの整理で、継続案件の残課題一覧 [261211-backlog-iteration6-backlog.md](../current/261211-backlog-iteration6-backlog.md) の BL-174 へ転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/*/vscode-remote-ssh.md`、`docs/*/coding-agents.md` の「未検証」の行
- **放置した場合のリスク**: 該当の行は「未検証」のまま残ります。

### 推奨される対応策

- **恒久対応案**: 検証の記録の手順で、ユーザーの都合のよい時期に実施します。M-02 は、supervisor が起動する VS Code の版と操作を先に調べます。
- **参考情報**: 検証の記録の「PR-19 ユーザーの確認」

## BL-167 中継のシェルが評価する入れ子の経路 (W-13) が未検証

### 概要と問題点

- **現状の事象**: connect スキルの入れ子の経路 (`HOST1,HOST2`) で、中継のシェル (WSL 2 の bash、Windows の cmd と PowerShell) が値を評価する組み合わせを確かめていません。最終仕様の 3.3 節の W-13 は、test-bed の WSL 2 を使う予定でしたが、test-bed に WSL がインストールされていませんでした。
- **本来あるべき姿**: 2 つの組み合わせ (中継が WSL 2 で接続先が Windows、中継が Windows で接続先が WSL 2 の sshd) で、配置と `probe.sh` が成功し、値がそのまま届くことが確かめられています。

### 経緯と見送り理由

- **摘出契機**: PR-18 で、test-bed の前提を確かめたときに見つかりました。
- **今回の見送り理由**: 最終仕様の 3.3 節のとおり、前提がない項目は実施していません。
- **転記元**: 対策元 [261208-backlog-iteration4-backlog.md](../past/261208-backlog-iteration4-backlog.md) の BL-162 を、案件 `261210-backlog-iteration5` の終わりに転記しました ([LADR-001](261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。
- **継続作業での経緯と対処**: 2026-12-11、継続案件 `261211-backlog-iteration6` ([261211-backlog-iteration6-overview.md](../current/261211-backlog-iteration6-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261211-backlog-iteration6-discussion.md#q-001-今回の対象とする課題))。 2026-12-11、Q-001、Q-002 の回答で、継続案件の対象外で、継続案件の残課題一覧へ転記すると決まりました ([LADR-001](../current/261211-backlog-iteration6-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。 2026-12-11、案件の終わりの整理で、継続案件の残課題一覧 [261211-backlog-iteration6-backlog.md](../current/261211-backlog-iteration6-backlog.md) の BL-175 へ転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/*/user-guide.md` の「中継のシェルが評価する入れ子の経路」の行
- **放置した場合のリスク**: WSL などを中継にする経路で、オプションの値が変わって届く場合に気付けません。

### 推奨される対応策

- **恒久対応案**: test-bed に WSL 2 とディストリビューションを入れ、その中で sshd を起動してから、W-13 の手順で確かめます。WSL の導入は、test-bed の利用の範囲 (Q-015) で、ユーザーに確かめてから行います。
- **参考情報**: 検討用 Markdown の Q-015、最終仕様の 3.3 節、全体管理文書の反映と検証の記録 (PR-18)

## BL-168 Windows の接続先での `winget` の `--proxy` (W-15) が未検証

### 概要と問題点

- **現状の事象**: test-bed の SSH のセッション (昇格した管理者) では、`winget search` が `--proxy` なしでも `0x8a15000f : Data required by the source is missing` で失敗します。`winget source update` は成功しますが、検索は失敗のままです。そのため、`--proxy` で中継プロキシを指定したときの動作を確かめられませんでした。
- **本来あるべき姿**: SSH のセッションで `winget` が動く条件が分かり、`--proxy` で中継プロキシを経由することが確かめられています。

### 経緯と見送り理由

- **摘出契機**: PR-18 で見つかりました。
- **今回の見送り理由**: 最終仕様の 3.3 節のとおり、前提がない項目は実施していません。
- **転記元**: 対策元 [261208-backlog-iteration4-backlog.md](../past/261208-backlog-iteration4-backlog.md) の BL-163 を、案件 `261210-backlog-iteration5` の終わりに転記しました ([LADR-001](261210-backlog-iteration5-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。
- **継続作業での経緯と対処**: 2026-12-11、継続案件 `261211-backlog-iteration6` ([261211-backlog-iteration6-overview.md](../current/261211-backlog-iteration6-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261211-backlog-iteration6-discussion.md#q-001-今回の対象とする課題))。 2026-12-11、Q-001、Q-002 の回答で、継続案件の対象外で、継続案件の残課題一覧へ転記すると決まりました ([LADR-001](../current/261211-backlog-iteration6-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。 2026-12-11、案件の終わりの整理で、継続案件の残課題一覧 [261211-backlog-iteration6-backlog.md](../current/261211-backlog-iteration6-backlog.md) の BL-176 へ転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/*/client-proxy.md` の「`winget` のプロキシの指定 (`--proxy`)」の行
- **放置した場合のリスク**: Windows の接続先で、`winget` を中継プロキシ経由で使えるかが分かりません。

### 推奨される対応策

- **恒久対応案**: SSH のセッションで `winget` のソース (Microsoft.Winget.Source のパッケージ) を使える状態にする方法 (`winget source reset --force`、パッケージの登録など) を調べ、使える状態で `--proxy` を確かめます。使えない場合は、その動作を制限に書きます。
- **参考情報**: 全体管理文書の反映と検証の記録 (PR-18)

## BL-169 `net_exchange` の待ちで読んだデータがある場合に `close_write` が無視される

### 概要と問題点

- **現状の事象**: TLS 1.3 でサーバーがクライアント証明書を求めた場合、`net_exchange` は送信の前に拒否を待ちます。待つ間にデータを読んだ場合 (サーバーが先に話す場合)、そのデータを残すために接続を `prefixConn` (`internal/tools/net_tls.go`) で包みます。`prefixConn` は `CloseWrite` を持たないため、`close_write: true` が黙って無視されます。
- **本来あるべき姿**: 待ちの有無によらず、`close_write: true` で送信側を閉じます。

### 経緯と見送り理由

- **摘出契機**: Q-017 の再考で、Fable が型の確認で見つけ、claude code が `main` のコードで確かめました。
- **今回の見送り理由**: Q-017 の回答 (A) で、次の案件で扱うと決まりました。
- **継続作業での経緯と対処**: 2026-12-11、継続案件 `261211-backlog-iteration6` ([261211-backlog-iteration6-overview.md](../current/261211-backlog-iteration6-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261211-backlog-iteration6-discussion.md#q-001-今回の対象とする課題))。 2026-12-11、Q-001 の回答で、継続案件の対象です ([LADR-001](../current/261211-backlog-iteration6-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。対応策は「推奨される対応策」のとおりです。 2026-12-11、最終仕様 [261211-backlog-iteration6-design.md](../current/261211-backlog-iteration6-design.md) の 2.4 節を作成し、状態を「対応中」にしました (承認待ち)。 2026-12-11、案件 `261211-backlog-iteration6` の PR-01 (PR #229) で対処し、CI の 14 ジョブ (`windows-latest` を含む) が成功してマージしました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/net_tls.go` の `prefixConn`、`internal/tools/net_exchange.go`
- **放置した場合のリスク**: TLS 1.3 の相互 TLS で、サーバーが先に話すプロトコルに `close_write: true` を使うと、サーバーが送信の終わりを受け取れず、応答が時間切れまで遅れる場合があります。

### 推奨される対応策

- **恒久対応案**: `prefixConn` に、包んだ接続の `CloseWrite` を呼ぶメソッドを加えます。証明書を受け入れて先に話すサーバーで `close_write: true` を指定し、サーバー側で EOF を受けることをテストで確かめます。
- **参考情報**: 検討用 Markdown の Q-017

## BL-170 `net_exchange` が、アラートでも EOF でもない読み取りの誤り (リセットなど) を成功として返す

### 概要と問題点

- **現状の事象**: `net_exchange` の受信 (`receive`) は、読み取りの誤りが TLS のアラートでも EOF でもない場合 (接続のリセットや中断)、時間切れと同じに扱い、誤りのない成功を返します。TLS に限らない既存の動作です。Windows では、TLS 1.3 のサーバーがクライアント証明書を拒否した後に送信すると、読み取りがこの誤りになります。送信の前の待ちの時間の中に拒否が届かない遅いサーバーでは、Windows で拒否を成功として返します (d3be8de での実測からの類推)。
- **本来あるべき姿**: リセットなどを、成功と区別して報告します。扱い (誤りにするか、`closed_by_peer` のように出力で示すか、受け取ったデータをどう返すか) は未定です。

### 経緯と見送り理由

- **摘出契機**: Q-017 の再考で、Fable が Windows での実測から見つけ、claude code が `main` のコードで確かめました。
- **今回の見送り理由**: Q-017 の回答 (A) で、次の案件で扱うと決まりました。TCP、Unix ソケットを含む `net_exchange` 全体の動作の変更で、新しい仕様の判断が要ります。
- **継続作業での経緯と対処**: 2026-12-11、継続案件 `261211-backlog-iteration6` ([261211-backlog-iteration6-overview.md](../current/261211-backlog-iteration6-overview.md)) で、対象にするかを検討中です ([Q-001](../current/261211-backlog-iteration6-discussion.md#q-001-今回の対象とする課題))。 2026-12-11、Q-001 の回答で、継続案件の対象です ([LADR-001](../current/261211-backlog-iteration6-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。Q-003、Q-004 の回答で、リセットなどの読み取りの誤りは、成功として返して出力のフィールドで示し、TLS 1.3 でクライアント証明書を求められた接続で 1 バイトも受信していない場合だけ、拒否の可能性を示すツールの誤りにすると決まりました ([LADR-002](../current/261211-backlog-iteration6-lightadr.md#ladr-002-net_exchange-の読み取りの誤りの報告-bl-170))。フィールドの名前は、継続案件の Q-010 で確認中です。 2026-12-11、Q-010 の回答で、フィールドは `read_error` (文字列) と決まりました。最終仕様 [261211-backlog-iteration6-design.md](../current/261211-backlog-iteration6-design.md) の第 2 章を作成し、状態を「対応中」にしました (承認待ち)。 2026-12-11、案件 `261211-backlog-iteration6` の PR-01 (PR #229) で対処し、CI の 14 ジョブ (`windows-latest` を含む) が成功してマージしました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/net_exchange.go` の `receive`、`docs/*/tools.md`、`internal/tools/help/network.md`
- **放置した場合のリスク**: 相手が接続をリセットした場合に、利用者が成功と誤解します。

### 推奨される対応策

- **恒久対応案**: TLS 1.3 でクライアント証明書を求められた接続では、送信の後のリセットを、拒否の可能性を示す誤り (例: `connection reset by the server after the TLS handshake (the server may have rejected the client certificate)`) にします。それ以外の接続の扱いは、案件の Q で決めます。Windows の実機と CI の `windows-latest` で確かめます。
- **参考情報**: 検討用 Markdown の Q-017、簡易 ADR の LADR-003
