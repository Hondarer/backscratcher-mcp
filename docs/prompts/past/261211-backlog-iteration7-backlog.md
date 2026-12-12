<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-12 14:24:16 JST
最終更新エージェント: claude code (session_01KJc53SsDsrYvmcDR4RiTwy)
稼働 OS: Linux (WSL)
上流文書: 261211-backlog-iteration7-overview.md (全体管理文書)、261211-backlog-iteration7-discussion.md (検討用 Markdown)、261211-backlog-iteration7-lightadr.md (簡易 ADR)、261211-backlog-iteration6-backlog.md (対策元の残課題一覧)。261211-backlog-iteration7-design.md (最終仕様)。削除されている場合があります。
下流文書: 継続案件 `261211-backlog-iteration8` の 261211-backlog-iteration8-overview.md (全体管理文書)、261211-backlog-iteration8-discussion.md (検討用 Markdown)。削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。「整理状態」が「整理済み」であれば、案件の終わりの整理が済んでいます。次の案件では、この文書を対策元として扱います。
-->

# 261211 残課題対策 7 残課題一覧

ファイル名: `261211-backlog-iteration7-backlog.md`

## 案件の識別

案件名: `261211-backlog-iteration7`  
作成日: `2026-12-11`  
整理状態: 整理済み

この文書は、案件 `261211-backlog-iteration7` の終わりの残件の一覧です。対策元 [261211-backlog-iteration6-backlog.md](261211-backlog-iteration6-backlog.md) の 5 件 (BL-173〜BL-177) のうち、先送りと決まった BL-173 の 2 点 (シンボリック リンクと、転送先にだけあるファイルの削除) と BL-174 を、BL-179 と BL-180 として転記しました。BL-173 の空のディレクトリ、BL-175、BL-176、BL-177 は、この案件で対応済みです。この案件で摘出した BL-178 は対応済みのため一覧から除き、BL-181 は残しました (経緯は [全体管理文書](261211-backlog-iteration7-overview.md) にあります)。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-179 | 転送の、シンボリック リンクと、転送先にだけあるファイルの扱い (BL-173 の残り) | 過去 backlog からの転記 / 機能追加 | 低 | 対応済 (案件 `261211-backlog-iteration8` の PR #244、#247、#250。リリース `v20261212.0.0`)。経緯: 対応中 (案件 `261211-backlog-iteration8`) |
| BL-180 | ユーザーの確認で残った項目 (M-02 の supervisor、M-03 の再起動、M-04、M-07、M-19) | 過去 backlog からの転記 / 検証 | 低 | 対応済 (案件 `261211-backlog-iteration8` で M-02 と M-03 を確かめ、文書は PR #251。M-07 の macOS は閉じた。M-04、M-07 の Linux、M-19 は同案件の BL-184 に転記)。経緯: 対応中 (案件 `261211-backlog-iteration8` で M-02 と M-03。M-07 の macOS は閉じた。M-04、M-07 の Linux、M-19 は同案件の BL-184 に転記) |
| BL-181 | CI の `windows-latest` で、負荷のための `go test` の 1 回が失敗した (テスト名は不明) | 作業中摘出 / テスト | 低 | 対応済 (案件 `261211-backlog-iteration8` の再調査。見つかった失敗は同案件の BL-182 で対処)。経緯: 対応中 (案件 `261211-backlog-iteration8`) |

## BL-179 転送の、シンボリック リンクと、転送先にだけあるファイルの扱い (BL-173 の残り)

### 概要と問題点

- **現状の事象**: `transfer_push` と `transfer_pull` は、シンボリック リンクを転送せず、転送先にだけあるファイルを削除しません (文書化された制限です)。空のディレクトリ (BL-173 の 3 点のうちの 1 点) は、案件 `261211-backlog-iteration7` の対象です。
- **本来あるべき姿**: 未定です。需要があれば、点ごとに範囲を決めます。

### 経緯と見送り理由

- **摘出契機**: 対策元 [261208-backlog-iteration3-backlog.md](261208-backlog-iteration3-backlog.md) の BL-045 のうち、再開のほかの範囲です。BL-152 の点 3、BL-164 の点 3、BL-173 と転記されてきました。
- **今回の見送り理由**: 案件 `261211-backlog-iteration7` の [Q-001](261211-backlog-iteration7-discussion.md#q-001-bl-173-転送の空のディレクトリとリンクと余分なファイルの扱い) の回答 (A) で、先送りして転記すると決まったためです ([LADR-001](261211-backlog-iteration7-lightadr.md#ladr-001-残課題の扱いの決め方))。シンボリック リンクは、リンクとして作るか、リンク先の内容を送るか、許可パスの外を指すリンクの扱い、Windows でリンクを作れない場合の扱いの判断が要ります。削除は、指定を誤ると転送先のデータを失います。
- **転記元**: 対策元 [261211-backlog-iteration6-backlog.md](261211-backlog-iteration6-backlog.md) の BL-173 のうちの 2 点です。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/transfer.go`、`internal/tools/search.go` (`fs_manifest`)、`docs/*/client.md` の転送の制限
- **放置した場合のリスク**: シンボリック リンクは転送先にできず、転送先にだけあるファイルは残ります。

### 推奨される対応策

- **恒久対応案**: 需要が確かめられた点から、仕様を決めます。削除は、引数で明示したときだけ行う形と、`dry_run` での確認の形を先に決めます。接続先の中のコピー (`fs_copy`) は、シンボリック リンクを同じリンク先のリンクとして作り直すため、その動作との関係も決めます。
- **参考情報**: 案件 `261211-backlog-iteration7` の検討用 Markdown の Q-001
- **継続作業での経緯と対処**: 案件 `261211-backlog-iteration8` (全体管理文書は [261211-backlog-iteration8-overview.md](../current/261211-backlog-iteration8-overview.md)) で、2026-12-11 に検討を始めました。検討用 Markdown の [Q-001](../current/261211-backlog-iteration8-discussion.md#q-001-bl-179-シンボリック-リンクの転送の扱い) (シンボリック リンク) と [Q-002](../current/261211-backlog-iteration8-discussion.md#q-002-bl-179-転送先にだけあるファイルの削除の扱い) (転送先にだけあるファイルの削除) で、扱いを確認中です。 2026-12-11 18:23 JST の回答 (Q-001 は A、Q-002 は A) で、2 点とも今回の対象と決まりました。仕様は、検討用 Markdown の Q-009〜Q-017、Q-021 で確認中です。 2026-12-12 07:26 JST の回答 (Q-009〜Q-017、Q-021 はすべて A) で、仕様が決まりました (継続案件の LADR-002 と LADR-003)。 2026-12-12 07:31 JST の回答 (Q-023〜Q-025 はすべて A) で、接続先にリンクを作るツール (`fs_symlink`)、結果の示し方、引数の名前 (`delete`) が決まり、継続案件の最終仕様 ([261211-backlog-iteration8-design.md](../current/261211-backlog-iteration8-design.md) の第 2 章と第 3 章) を作成しました。 2026-12-12 に、`fs_symlink` と `fs_manifest` の `links` (PR #244)、リンクの転送 (PR #247)、転送先にだけある項目の削除 `delete` (PR #250) をマージし、`v20261212.0.0` で公開しました。対応済です。

## BL-180 ユーザーの確認で残った項目 (M-02 の supervisor、M-03 の再起動、M-04、M-07、M-19)

### 概要と問題点

- **現状の事象**: ユーザーの確認で、次が確かめられていません。M-02: VS Code 1.149.0 で agent host の supervisor が起動する条件が作れず、supervisor がある場合の `status.sh` の検査が未確認。M-03: VS Code のすべてのウィンドウを閉じる再起動の後に、更新の待機中の版が当たらないこと。M-04: 版の更新を求める通知。M-07: Linux と macOS の VS Code。M-19: 実際の Azure OpenAI のリソース。
- **本来あるべき姿**: 各項目が確かめられ、文書の行が「検証済」になります。

### 経緯と見送り理由

- **摘出契機**: ユーザーの確認 (M-01〜M-20) で残りました。ユーザーの指示「M-07, 19 は未検証のまま残して。時間があるときに取り組む」「vscodeを全部閉じるのはかなり後になるので、backlogでもいいです」によります。
- **今回の見送り理由**: 案件 `261211-backlog-iteration7` の [Q-002](261211-backlog-iteration7-discussion.md#q-002-bl-174-ユーザーの確認で残った項目の扱い) の回答 (A) で、5 項目とも先送りして転記すると決まったためです ([LADR-001](261211-backlog-iteration7-lightadr.md#ladr-001-残課題の扱いの決め方))。
- **転記元**: 対策元 [261211-backlog-iteration6-backlog.md](261211-backlog-iteration6-backlog.md) の BL-174 です。

### 影響範囲とリスク

- **影響対象**: `docs/*/vscode-remote-ssh.md`、`docs/*/coding-agents.md` の「未検証」の行
- **放置した場合のリスク**: 該当の行は「未検証」のまま残ります。

### 推奨される対応策

- **恒久対応案**: 検証の記録の手順で、ユーザーの都合のよい時期に実施します。M-02 は、supervisor が起動する VS Code の版と操作を先に調べます。
- **参考情報**: [261208-backlog-iteration4-validation.md](261208-backlog-iteration4-validation.md) の「PR-19 ユーザーの確認」
- **継続作業での経緯と対処**: 案件 `261211-backlog-iteration8` (全体管理文書は [261211-backlog-iteration8-overview.md](../current/261211-backlog-iteration8-overview.md)) で、2026-12-11 に検討を始めました。検討用 Markdown の [Q-003](../current/261211-backlog-iteration8-discussion.md#q-003-bl-180-ユーザーの確認で残った項目の扱い) で、扱いを確認中です。 棚卸しで、手元の VS Code が 1.150.0 になっていることを確かめました。 2026-12-11 18:23 JST の回答 (Q-003 は B) で、M-02 は今回の対象、M-04、M-19、M-07 の Linux は先送りと決まりました。補足「M-07のうち、MacOSは検証対象外で閉じる。M-03はVM(test-bed)でなら実施できるのでは。」により、M-07 の macOS は閉じ、M-03 は test-bed での実施を Q-007 で確認中です。 2026-12-12 07:26 JST の回答 ([Q-007](../current/261211-backlog-iteration8-discussion.md#q-007-m-03-を-test-bed-で確かめるか) と [Q-008](../current/261211-backlog-iteration8-discussion.md#q-008-macos-の未検証の行の扱い) は A) で、M-03 は test-bed で確かめる (チェックポイントを作り、作業の後に復元する) と決まりました。M-07 の macOS の文書の「未検証」の行は変えません。先送りの M-04、M-07 の Linux、M-19 は、[261211-backlog-iteration8-backlog.md](../current/261211-backlog-iteration8-backlog.md) の BL-184 に転記しました。 2026-12-12 に、M-02 (supervisor) と M-03 (`update.mode`) を確かめ、文書に反映しました (PR #251)。残りは BL-184 への転記で、この課題は対応済です。

## BL-181 CI の `windows-latest` で、負荷のための `go test` の 1 回が失敗した (テスト名は不明)

### 概要と問題点

- **現状の事象**: BL-178 の負荷をかけた調査 (PR #235、CI の run 48699765642) で、各ジョブの裏で動かした `internal/pty` を除く全パッケージの `go test -count=1` のうち、4 番目のジョブの 1 回目が `FAIL` で終わりました。同じジョブの 2 回目は成功しています。出力は一時ファイルにだけ書いて残していないため、失敗したテストの名前と内容は分かりません。同じジョブでは、`TestConPTY` の繰り返しの `go test` が同時に動いていました。
- **本来あるべき姿**: テストが、負荷や並行の実行の下でも安定して成功すること。

### 経緯と見送り理由

- **摘出契機**: 案件 `261211-backlog-iteration7` の BL-178 の追加の調査 (最終仕様の 3.3a 節) で見つかりました。
- **今回の見送り理由**: 調査の手順の外の事象で、手がかり (失敗の出力) がないため、この案件の範囲に入れていません。

### 影響範囲とリスク

- **影響対象**: 不明 (Windows の、`internal/pty` 以外のパッケージのテスト)
- **放置した場合のリスク**: 本来の CI で同じ失敗が起きる可能性があります。2 本の `go test` を同時に動かした干渉による、CI では起きない失敗の可能性もあります。

### 推奨される対応策

- **恒久対応案**: 同じ負荷の組み方で、裏の `go test` の出力を成果物として残して繰り返し、失敗するテストを特定します。本来の CI で、名前の分かる失敗が起きた場合は、その記録で置き換えます。
- **参考情報**: run 48699765642 (PR #235 の調査用のコミット `4a06ab6`)
- **継続作業での経緯と対処**: 案件 `261211-backlog-iteration8` (全体管理文書は [261211-backlog-iteration8-overview.md](../current/261211-backlog-iteration8-overview.md)) で、2026-12-11 に検討を始めました。検討用 Markdown の [Q-004](../current/261211-backlog-iteration8-discussion.md#q-004-bl-181-負荷の下での名前の分からない失敗の扱い) で、扱いを確認中です。 棚卸しで、記録のない断続的な失敗 4 件 (継続案件の BL-182) を見つけました。うち Windows の `TestSessionEnvExecAndJobs` (run 48701173655) は、この課題と同じ日の失敗です。 2026-12-11 18:23 JST の回答 (Q-004 は A) で、単独で再調査すると決まりました。補足は「不安定要素は残しておくべきではない。」です。規模は Q-018 で確認中です。 2026-12-12 07:26 JST の回答 (Q-018 は A) で、前回と同じ組み方と規模で、出力を残して 1 回行うと決まりました。 2026-12-12 に、出力を残した再調査を 2 回行いました。1 回目 (run 48891751885) は再現しませんでした。2 回目 (裏の `go test -v` を計 80 周) で見つかった失敗は、継続案件の BL-182 で原因を直しました (PR #245〜#248、#252〜#255)。修正の後の繰り返し (run 48916049315) では、`TestConPTY` 2687 回、裏の 80 周を含めて失敗はありませんでした。対応済です。

