<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-11 14:50:00 JST
最終更新エージェント: claude code (session_01KJc53T4iC8qNguacpVdfYs)
稼働 OS: Linux (WSL)
上流文書: 261211-backlog-iteration6-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: 261211-backlog-iteration7-discussion.md (検討用 Markdown)、261211-backlog-iteration7-lightadr.md (簡易 ADR)、261211-backlog-iteration7-design.md (最終仕様)、261211-backlog-iteration7-backlog.md (残課題一覧。随時追記中)。削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。同一セッション内で会話の文脈が要約 (コンパクション) された後や、長い中断の後に作業を続ける場合も再開として扱います。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS と実態 (対象成果物の内容や差分、生成物、検証結果など) を照合したうえで、`← **CURRENT**` の項目 (並行作業中の待ち状態で `← **CURRENT**` がない場合は実施中 (🔁️) の項目) から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261211 残課題対策 7 全体管理

ファイル名: `261211-backlog-iteration7-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261211-backlog-iteration7-discussion.md`) に、決定事項は簡易 ADR (`261211-backlog-iteration7-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: `261211-backlog-iteration7`

検討用 Markdown の版: 3 (版 2 の回答を反映。追加の Q はなし)

状態: 合意フローは完了 (第 3 ゲートで成果物を承認)。残課題は `261211-backlog-iteration7-backlog.md` の BL-179〜BL-181

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

作業 WBS の 4 は、最終仕様の 1.4 節の順序のとおりです (最終仕様の作成のときに見直し)。PR-01、PR-02、PR-03、PR-05、OPS-01 は並行して準備できます。括弧の中の数字は、最終仕様の章と節です。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 残件の棚卸し (この文書の「残件の棚卸し」)。対策元 `261211-backlog-iteration6-backlog.md` の 5 件 (BL-173〜BL-177) の確認 (`main` の `6a47215` のコード、文書の「未検証」の行、CI の記録)。BL-177 の手元での再現と原因の確認 (一時ディレクトリの複製で実施。リポジトリのコードは変えていない)。作業中の気付き 1 件 (BL-178) を、この案件の残課題一覧に追記
    - ✅ 1.2. 論点の抽出と確認項目 ([Q-001](261211-backlog-iteration7-discussion.md#q-001-bl-173-転送の空のディレクトリとリンクと余分なファイルの扱い)〜[Q-007](261211-backlog-iteration7-discussion.md#q-007-中継の途中で切れた応答の見せ方)) の作成 (版 1)。簡易 ADR の LADR-001 の作成、対策元のメタ情報 (下流文書) と 5 件の状態 (検討中) と経緯の更新
    - ✅ 1.3. Q&A ターンごとのユーザー回答の受付と記録 (JST 日時、Git ユーザー名または発言者)
        - ✅ 1.3.1. 版 1 (Q-001〜Q-007) の回答の受付と記録 (2026-12-11 10:21 JST、Tetsuo Honda。検討用 Markdown への保存)
        - ✅ 1.3.2. 版 2 (Q-008〜Q-012) の回答の受付と記録 (2026-12-11 10:44 JST、Tetsuo Honda。検討用 Markdown への保存)
    - ✅ 1.4. 回答に基づく前提・制約の検証、簡易 ADR (`261211-backlog-iteration7-lightadr.md`) への決定事項の反映、追加の Q の作成、WBS の見直し、対策元 `261211-backlog-iteration6-backlog.md` への合意方針や見送り決定の反映
        - ✅ 1.4.1. 版 1 の回答の検証 (Q-001〜Q-007 は解決済み。Q-004 は推奨と違う B)、簡易 ADR の LADR-001 の更新と LADR-002、LADR-003 の作成、追加の Q (Q-008〜Q-012) の作成 (版 2)、先送りの項目のこの案件の残課題一覧への転記 (BL-179、BL-180)、対策元の 5 件の状態と経緯の更新、作業 WBS の 4 の見直し
        - ✅ 1.4.2. 版 2 の回答の検証 (Q-008〜Q-012 は解決済み)、簡易 ADR の LADR-003 の更新と LADR-004、LADR-005 の作成、対策元の残課題一覧の経緯の更新。追加の Q はなし
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手)
    - ✅ 2.1. 全論点に対する未解決事項および質問の解消確認 (Q-001〜Q-012 は解決済み。観点別の確認は、すべて確認済み)
    - ✅ 2.2. 方針・前提条件の合意確定 (簡易 ADR の LADR-001〜LADR-005 と、解決済みの Q の回答、ユーザーの指示の一致を確認。合意版は版 3)
- ✅ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ✅ 3.1. `261211-backlog-iteration7-design.md` の作成 (対策元の残課題一覧に、確定した方針と状態を反映)
    - ✅ 3.2. 最終仕様における受入条件と整合性の確認 (受入条件は 2.7、3.4、4.9、5.5、6.8 節と第 7 章。設計上の約束との整合を確認)
    - ✅ 3.3. 対話セッションにおける最終仕様の承認の受付 (第 2 ゲート: 作業着手の合意)。2026-12-11 11:15 JST、Tetsuo Honda「承認」
- ✅ 4. 承認された最終仕様に従った作業の実施 (課題の完了のたびに、対策元の残課題一覧を更新)
    - ✅ 4.1. PR-01: BL-177: `internal/clientproxy/target.go` の修正、テスト、`docs/*/client-proxy.md` (第 2 章)。PR #238。T1 は変更前のコードで 3 回中 3 回失敗 (原因の再現)、T2 と T4 も変更前は失敗、T3 は変更前も成功 (Go のサーバーが `Content-Length` に満たない場合に接続を切るため)。T5 は手元で 2000 回中 2000 回成功。まとめ役のレビューで指摘なし、CI の全 14 ジョブ成功を確かめてマージ (`main` の `b98856c`)
    - ✅ 4.2. PR-02: BL-178: `TestConPTY` の原因の調査と、原因に応じた修正 (第 3 章)。調査は完了 (下書きの PR #235。200 回で再現せず)。[Q-013](261211-backlog-iteration7-discussion.md#q-013-bl-178-の調査で再現しなかった場合の扱い) の回答 C により、負荷をかけた追加の調査 (最終仕様 3.3a 節) を実施。200 回で再現せず (run 48699765642)。[Q-017](261211-backlog-iteration7-discussion.md#q-017-bl-178-の負荷をかけた調査でも再現しなかった場合の扱い) の回答 A により、3.3 節の修正を PR #235 に入れた。まとめ役のレビューで指摘なし、CI の全 14 ジョブ成功 (run 48701252439) を確かめてマージ (`main` の `1fba048`)
    - ✅ 4.3. PR-03: BL-173: 接続先のツール `fs_manifest` の出力 `dirs` (4.2 節)。PR #237。まとめ役のレビューで指摘なし、CI の全ジョブ成功を確かめてマージ (`main` の `f6bcf21`)
    - ✅ 4.4. PR-04: BL-173: `bridge` の転送がディレクトリを作る (4.3〜4.5 節)。先行: PR-03。PR #239。D5〜D11 は手元で成功、`ssh-e2e.test.sh` も成功。CI の macOS (intel) のランナーの失敗は、1 回の再実行で成功。CI の全 14 ジョブ成功を確かめてマージ (`main` の `f2184de`)
    - ✅ 4.5. PR-05: BL-175: `ssh-windows.test.sh` への入れ子の経路の追加と文書 (第 5 章)。PR #236 を作成。CI で cmd の中継の N1 が通らず (5.3 節)、[Q-015](261211-backlog-iteration7-discussion.md#q-015-bl-175-cmd-が中継の入れ子の経路が通らない場合の扱い) の回答 A により、`remote.sh` の修正 (最終仕様 5.6 節) を実施。cmd、Windows PowerShell 5.1、PowerShell 7、Git for Windows の bash の中継で N1 と N2 が通った (中継の ssh は OpenSSH_for_Windows 9.5p2、bash は OpenSSH 10.6p1)。`ssh-windows` ジョブは 2 分 19〜21 秒 (`main` より 26〜45 秒増、目安の範囲内)。まとめ役のレビューの指摘 (PowerShell の中継での `,` と先頭の `@` の制限の記載、`reference.md` の `--args-b64` の行) を反映。CI の全 14 ジョブ成功を確かめてマージ (`main` の `dfa73c0`)
    - ✅ 4.6. OPS-01: BL-176: test-bed での `winget` の調査 (6.2〜6.6 節)
        - ✅ 4.6.1. 読み取りだけの確認 (6.4 節。SSH のセッションと `test-bed-admin`)。S の R4 は最初から成功 (6.4 節の末尾の場合。6.5 節は不要)
        - ✅ 4.6.2. チェックポイント `before-it7-bl176` の作成 (6.3 節。`back-sub-win` に依頼) と結果の記録
        - ✅ 4.6.3. SSH のセッションで動く条件の試行 (6.5 節)。R4 が最初から成功したため不要 (C1〜C4 は行っていない。ただし 6.6 節の確認で `winget source reset --force` と `source update` を使った)
        - ✅ 4.6.4. `--proxy` の確認、設定の戻し、配置したファイルの削除 (6.6 節)
        - ✅ 4.6.5. チェックポイントの削除 (6.3 節。`back-sub-win` に依頼) と結果の記録。ユーザーの判断で、案件の作業がすべて終わった後 (4.13 の後、第 3 ゲートの前) に、test-bed を復元してから削除する ([LADR-008](261211-backlog-iteration7-lightadr.md#ladr-008-test-bed-の復元))。監査ログは復元で取り除く (Q-014) 12:58:46 に復元、12:58:54 に削除 (`back-sub-win`、ユーザーの確認の後)
    - ✅ 4.7. PR-06: BL-176: 調査の結果の `docs/*/client-proxy.md` への反映 (6.7 節)。先行: OPS-01、PR-01。まとめ役が PR #240 を作成し、CI の全 14 ジョブ成功を確かめてマージ。検証済みの範囲は、6.6 節の表の「未検証のまま」から、確かめた失敗の動作と SSH のセッションの `winget search` を「検証済」の行にし、認証のないプロキシの場合を「未検証」の行にした (確かめた事実を正確に書くため)
    - ✅ 4.8. 正本ドキュメントおよびコード コメントへの永続的知見の反映 (第 8 章。各 PR に含める) の確認
    - ✅ 4.9. 局所テストおよび機械的検証 (`go vet ./...`、`go test ./...`、`make check-encoding check-modes`、`main` の CI)
    - ✅ 4.10. REL-01: リリース (第 7 章)。先行: PR-01〜PR-06
    - ✅ 4.11. 受入条件への適合確認 (全作業の完了確認)
    - ✅ 4.12. 簡易 ADR の最終確認
    - ✅ 4.13. 残課題一覧 (`261211-backlog-iteration7-backlog.md`) の再構築と整理 (第 9 章)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 対話セッションにおける成果物の承認の受付 (「承認」または「完了」の受領によるスキル完了)。承認の後、対策元 (案件 `261211-backlog-iteration6`) の記録を `docs/prompts/past/` へ移動 (残課題がすべて最終状態になった場合)。2026-12-11 14:44 JST、Tetsuo Honda が「承認」。対策元の記録 5 件を `docs/prompts/past/` へ移し、リンクを直した (`go test ./internal/doclinks` が成功)

## 対象と参照資料

対象成果物: コード (`internal/clientproxy`、`internal/bridge`、`internal/tools`、`internal/wire`、`internal/pty` のテスト)、connect スキルのテスト (`ssh-windows.test.sh`)、`docs/ja/`、`docs/en/`、`internal/tools/help/`、test-bed での調査、リリース。詳細は最終仕様

今回の対象範囲: BL-173 の空のディレクトリ、BL-175、BL-176、BL-177、BL-178 ([LADR-001](261211-backlog-iteration7-lightadr.md#ladr-001-残課題の扱いの決め方)、[LADR-002](261211-backlog-iteration7-lightadr.md#ladr-002-平文の-http-の応答が途中で切れる動作の直し方)、[LADR-003](261211-backlog-iteration7-lightadr.md#ladr-003-winget-のプロキシの指定の調べ方))。対象外 (先送りして転記): BL-173 のシンボリック リンクと転送先にだけあるファイルの削除 (BL-179)、BL-174 (BL-180)。リリースを 1 つ作ります ([LADR-005](261211-backlog-iteration7-lightadr.md#ladr-005-リリース))。転送が作るディレクトリの仕様は [LADR-004](261211-backlog-iteration7-lightadr.md#ladr-004-転送が作るディレクトリ) です

書き込み可能な検討文書: この文書、検討用 Markdown (`261211-backlog-iteration7-discussion.md`)、簡易 ADR (`261211-backlog-iteration7-lightadr.md`)、最終仕様 (`261211-backlog-iteration7-design.md`)、残課題一覧 (`261211-backlog-iteration7-backlog.md`)、対策元の残課題一覧 (`261211-backlog-iteration6-backlog.md`)

参照資料と版: `main` の `6a47215` (リリース `v20261211.1.0` の後は、記録の変更だけです)、対策元 [261211-backlog-iteration6-backlog.md](../past/261211-backlog-iteration6-backlog.md) (整理済み)、GitHub の `Hondarer/backscratcher-mcp` の Actions の記録 (2026-12-11 08:58 JST の時点)

作業の前提 (まとめ役から受けた情報): 実装の委譲先の案は、claude code (まとめ役、またはそのサブエージェント) を基本にします。kiro-cli も使えます。codex は、2026-12-11 は残量がほぼないため使いません。BL-176 では、test-bed の中の Claude Code のセッション `test-bed-admin` と、Hyper-V のホストの側のセッション `back-sub-win` を使います。セッション間の通信は、まとめ役が行います (サブエージェントからは送りません)。担当は最終仕様の 1.1 節と 6.2 節です。第 2 ゲートの承認のときのユーザーの注意: test-bed を再起動すると、test-bed の中の Claude Code (`test-bed-admin`) が終わるため、再起動しない (最終仕様の 6.2 節)。

## 残件の棚卸し

2026-12-11 の時点の残件のすべてです。推奨と規模は、エージェントの意見です。決定は、Q-001〜Q-007 の回答のとおりで、簡易 ADR の LADR-001〜LADR-003 にあります (BL-176 だけ、推奨と違う B が選ばれました)。下の表は、案件の開始の時点の棚卸しです。「事実」は、コード、文書、CI の記録、手元の実行で確かめたことで、「推測」は、確かめていないことです。

### 確認した範囲と結果

| 確認した範囲 | 結果 |
| --- | --- |
| 対策元 `261211-backlog-iteration6-backlog.md` | 5 件 (BL-173〜BL-177)。すべて未着手でした (この案件の開始で「検討中」に更新) |
| CI とリリース | `main` の `6a47215` の CI (run 48673394616) は成功しています。最新のリリースは `v20261211.1.0` です |
| CI の失敗の記録 (2026-12-07 からの CI と Release の 295 回の実行。失敗 24 回、再実行 4 回) | 失敗したジョブのログの `--- FAIL` の行で、`TestHTTPAndCONNECTWithMCP` は 1 回 (BL-177)、`TestConPTY` は 1 回 (BL-178。残課題一覧に記録がなかった) です。ほかの失敗は、変更の途中の失敗か断続的な失敗かを調べていません |
| BL-177 の手元での再現 (WSL2、Oracle Linux 8.10、amd64、論理 CPU 72、go1.27.5) | 負荷のない状態の `go test -count=2000` では 0 回。CPU を 2 個に絞り、8 プロセスを同時に動かすと (各 250 回、計 2000 回)、10 回失敗しました。原因は確かめました (下の表と [Q-005](261211-backlog-iteration7-discussion.md#q-005-bl-177-プロキシのテストの断続的な失敗の扱い)) |

Table: 確認した範囲と結果

### 項目ごとの推奨

規模は、小 (1 つの PR で、判断が要らない)、中 (仕様の判断と 1〜2 つの PR)、大 (設計と複数の PR) の目安です。

| 順位 | 項目 | 優先度 | 推奨 | 規模 | 依存と前提 | 理由 |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | BL-177 `TestHTTPAndCONNECTWithMCP` の断続的な失敗 | 中 | 今回の対象 ([Q-005](261211-backlog-iteration7-discussion.md#q-005-bl-177-プロキシのテストの断続的な失敗の扱い)、[Q-007](261211-backlog-iteration7-discussion.md#q-007-中継の途中で切れた応答の見せ方)) | 小〜中 | なし。確認は自動テストと CI | テストの待ち方ではなく、実装の問題と確かめました。平文の HTTP の要求で、応答の本体が途中で切れ、利用者には成功に見えます。原因と、直す案の 1 つの効果を、手元で確かめています |
| 2 | BL-178 `TestConPTY` の断続的な失敗 (この案件で追記) | 低 | 今回の対象 (原因の調査から。[Q-006](261211-backlog-iteration7-discussion.md#q-006-bl-178-testconpty-の断続的な失敗の扱い)) | 小 | 確認は CI の `windows-latest` だけ | CI が、変更と無関係に失敗します。BL-177 と同じ PR の系列で扱えます。発生は 1 回で、原因は未確認です |
| 3 | BL-175 入れ子の経路 (W-13) | 低 | 今回の対象 (CI の `ssh-windows` ジョブに入れ子を加える。[Q-003](261211-backlog-iteration7-discussion.md#q-003-bl-175-中継のシェルが評価する入れ子の経路の扱い)) | 小〜中 | test-bed は使わない。Windows のシェルが中継で値を変える場合は、新しい Q | POSIX のシェルの中継は、CI で検証済みです。残りは Windows のシェルの中継で、CI のランナーで確かめられる見込みです (見込みは推測) |
| 4 | BL-176 `winget` の `--proxy` (W-15) | 低 | 今回の対象 (手元の Windows で確かめる。[Q-004](261211-backlog-iteration7-discussion.md#q-004-bl-176-winget-のプロキシの指定の扱い)) | 小 | 手元の Windows の `winget` の管理者の設定 (`ProxyCommandLineOptions`) を、ユーザーが一時的に有効にする | 手元の Windows では `winget` (v1.30.320) が動きます。`--proxy` は、管理者の設定が無効のため、いまは使えません |
| 5 | BL-173 転送の、空のディレクトリ、シンボリック リンク、転送先にだけあるファイル | 低 | 空のディレクトリだけ今回の対象、ほかの 2 つは先送り ([Q-001](261211-backlog-iteration7-discussion.md#q-001-bl-173-転送の空のディレクトリとリンクと余分なファイルの扱い)) | 中 (3 つとも入れると大) | `fs_manifest` は通常のファイルだけを返すため、取得の側は接続先のツールの出力の追加が要る | ユーザーのコメント「点3は問題なので残す。」があります。3 つのうち、どれが問題かは確かめていません |
| 6 | BL-174 ユーザーの確認で残った項目 (M-02、M-03、M-04、M-07、M-19) | 低 | 先送り (転記。[Q-002](261211-backlog-iteration7-discussion.md#q-002-bl-174-ユーザーの確認で残った項目の扱い)) | ユーザーの作業 | ユーザーの時間、Linux と macOS の機械、Azure の契約 | ユーザーの指示「時間があるときに取り組む」のとおりで、前の案件から事情は変わっていません |

Table: 項目ごとの推奨

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | 利用者に誤った結果を返す不具合の解消 (BL-177)、CI の結果の信頼 (BL-177、BL-178)、転送が空のディレクトリを作ること、未検証の行の確認 (BL-175、BL-176)。LADR-001 |
| 範囲・境界 | 確認済み | LADR-001 (対象と先送り)、LADR-003 (test-bed の操作の範囲とチェックポイント)、LADR-004 (作るディレクトリの範囲)、LADR-005 (リリース) |
| 入力・根拠 | 確認済み | 対策元の残課題一覧 (整理済み)、`main` の `6a47215`、CI の記録、手元の再現、test-bed の作業の前の状態 (`test-bed-admin` と `back-sub-win` の読み取りだけの確認) |
| 整合性・依存関係 | 確認済み | LADR-004 (古い接続先は起動のときの確認で止まる。出力の名前は `fs_copy` の `dirs` に合わせる)。設計上の約束との整合 (bridge と接続先のツールの分離、共有の型は `internal/wire`、出力の上限は `pager`) は最終仕様の第 4 章 |
| 実現性・例外 | 確認済み | 最終仕様の「設計の選択」(第 10 章)。BL-175 で通らないシェルがある場合、BL-178 の原因が分からない場合、BL-176 で判定できない場合や手順にない操作が要る場合、OPS-01 が終えられない場合は、作業を止めて Q で確認する (最終仕様の 1.4、3.2、5.3、6.2、6.6 節) |
| 受入条件・検証 | 確認済み | 最終仕様の 2.7、3.4、4.9、5.5、6.8 節と第 7 章 |

## 質問一覧

各 Q の本文は検討用 Markdown にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261211-backlog-iteration7-discussion.md#q-001-bl-173-転送の空のディレクトリとリンクと余分なファイルの扱い) | BL-173 (転送の、空のディレクトリ、リンク、余分なファイル) の扱い | 解決済み | Q-008、Q-009、Q-010 | LADR-001、LADR-004 |
| [Q-002](261211-backlog-iteration7-discussion.md#q-002-bl-174-ユーザーの確認で残った項目の扱い) | BL-174 (ユーザーの確認で残った項目) の扱い | 解決済み | なし | LADR-001 |
| [Q-003](261211-backlog-iteration7-discussion.md#q-003-bl-175-中継のシェルが評価する入れ子の経路の扱い) | BL-175 (入れ子の経路、W-13) の扱い | 解決済み | なし | LADR-001 |
| [Q-004](261211-backlog-iteration7-discussion.md#q-004-bl-176-winget-のプロキシの指定の扱い) | BL-176 (`winget` の `--proxy`、W-15) の扱い | 解決済み | Q-011 | LADR-001、LADR-003 |
| [Q-005](261211-backlog-iteration7-discussion.md#q-005-bl-177-プロキシのテストの断続的な失敗の扱い) | BL-177 (`TestHTTPAndCONNECTWithMCP` の断続的な失敗) の扱い | 解決済み | Q-007 | LADR-001、LADR-002 |
| [Q-006](261211-backlog-iteration7-discussion.md#q-006-bl-178-testconpty-の断続的な失敗の扱い) | BL-178 (`TestConPTY` の断続的な失敗) の扱い | 解決済み | なし | LADR-001 |
| [Q-007](261211-backlog-iteration7-discussion.md#q-007-中継の途中で切れた応答の見せ方) | 中継の途中で切れた応答の見せ方 (BL-177) | 解決済み | Q-005 | LADR-002 |
| [Q-008](261211-backlog-iteration7-discussion.md#q-008-作るディレクトリの範囲) | 作るディレクトリの範囲 (BL-173) | 解決済み | Q-001、Q-009、Q-010 | LADR-004 |
| [Q-009](261211-backlog-iteration7-discussion.md#q-009-取得の側でディレクトリの一覧を得る手段) | 取得の側でディレクトリの一覧を得る手段 (BL-173) | 解決済み | Q-001、Q-008 | LADR-004 |
| [Q-010](261211-backlog-iteration7-discussion.md#q-010-作ったディレクトリの報告の形) | 作ったディレクトリの報告の形 (BL-173) | 解決済み | Q-001、Q-008 | LADR-004 |
| [Q-011](261211-backlog-iteration7-discussion.md#q-011-test-bed-で行ってよい操作の範囲) | test-bed で行ってよい操作の範囲 (BL-176) | 解決済み | Q-004 | LADR-003 |
| [Q-012](261211-backlog-iteration7-discussion.md#q-012-リリースの有無) | リリースの有無 | 解決済み | Q-005、Q-009 | LADR-005 |
| [Q-013](261211-backlog-iteration7-discussion.md#q-013-bl-178-の調査で再現しなかった場合の扱い) | BL-178 の調査で再現しなかった場合の扱い | 解決済み | Q-006 | LADR-006 |
| [Q-014](261211-backlog-iteration7-discussion.md#q-014-test-bed-に残った監査ログの扱い) | test-bed に残った監査ログの扱い (BL-176) | 解決済み | Q-011 | LADR-008 |
| [Q-015](261211-backlog-iteration7-discussion.md#q-015-bl-175-cmd-が中継の入れ子の経路が通らない場合の扱い) | cmd が中継の入れ子の経路が通らない場合の扱い (BL-175) | 解決済み | Q-003 | LADR-007 |
| [Q-016](261211-backlog-iteration7-discussion.md#q-016-test-bed-をチェックポイントへ復元するか) | test-bed をチェックポイントへ復元するか (BL-176) | 解決済み | Q-011、Q-014 | LADR-008 |
| [Q-017](261211-backlog-iteration7-discussion.md#q-017-bl-178-の負荷をかけた調査でも再現しなかった場合の扱い) | BL-178 の負荷をかけた調査でも再現しなかった場合の扱い | 解決済み | Q-013 | LADR-006 |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261211-backlog-iteration7-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 3 (2026-12-11 10:44 JST の保存に、回答の記録を加えたもの)

最終仕様 (design.md) の合意版 (第 2 ゲート): `16facba` の版 (2026-12-11 11:15 JST 承認。承認のときの条件「test-bed を再起動しない」を、最終仕様の 6.2 節に追記)

更新予定の成果物: 最終仕様の 1.4 節の PR-01〜PR-06、OPS-01、REL-01

受入条件: 最終仕様の 2.7、3.4、4.9、5.5、6.8 節と第 7 章

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-11 08:37 | 案件の開始 | ユーザーの指示「5 件とも Q に乗せて棚卸しする」を、まとめ役 (claude code) 経由で受領 ([LADR-001](261211-backlog-iteration7-lightadr.md#ladr-001-残課題の扱いの決め方))。今回のセッションは計画までで、実装はしない。`main` の `6a47215` からブランチ `docs/it7-start` を作成。対策元は `261211-backlog-iteration6-backlog.md` の 5 件 |
| 2026-12-11 08:40 | BL-177 の再現の試行 (負荷なし) | 手元の `go test -count=2000 -run 'TestHTTPAndCONNECTWithMCP$' ./internal/clientproxy` は 2000 回とも成功 (126.7 秒) |
| 2026-12-11 08:43 | BL-177 の再現 (負荷あり) | テストのバイナリーを一時ディレクトリに作り、`taskset -c 0-1` で CPU を 2 個に絞って 8 プロセスを同時に実行 (各 250 回)。計 2000 回のうち 10 回が、CI と同じ形 (平文の HTTP の応答が短く、誤りなし) で失敗 |
| 2026-12-11 08:53 | BL-177 の原因の確認 | 一時ディレクトリの複製に記録の出力を加えて再実行。失敗の 9 回のすべてで、接続先の側の要求の本体の読み取りが `http: invalid Read on closed Body` で失敗し、`http.Transport` の書き込みの処理がストリームを閉じていた。`serveRequest` に `EnableFullDuplex` を加えた複製では、同じ負荷の 2000 回が成功。詳細は Q-005 |
| 2026-12-11 08:58 | CI の失敗の記録の確認、BL-178 の摘出 | 2026-12-07 からの 295 回の実行の、失敗したジョブのログを確認。`TestConPTY` の失敗 (run 48665617383、`windows-latest`) が残課題一覧になかったため、この案件の残課題一覧に BL-178 として追記。全体管理文書を作成 (調査を先に進めたため、作成は調査の後。ここまでの行の時刻は、コマンドの出力で記録した時刻) |
| 2026-12-11 09:03 | 版 1 の Q の提示、回答待ち | 検討用 Markdown に Q-001〜Q-007 を作成 (対策元の 5 件に 1 件ずつの Q-001〜Q-005、この案件で摘出した BL-178 の Q-006、BL-177 の直し方の Q-007)。簡易 ADR の LADR-001、この案件の残課題一覧 (BL-178) を作成し、対策元の残課題一覧 (下流文書、5 件の状態と経緯) を更新。ユーザーの回答を待つ |
| 2026-12-11 10:23 | 版 1 の回答の受領 | ユーザー (Tetsuo Honda) が Q-001〜Q-007 に回答 (検討用 Markdown の保存は 2026-12-11 10:21 JST。まとめ役経由で連絡を受け、ファイルの差分で確認)。回答の記録と検証に着手 |
| 2026-12-11 10:25 | 版 1 の回答の検証、版 2 の Q の提示 | Q-001〜Q-007 は解決済み (Q-004 だけ推奨と違う B。補足は、test-bed の Claude Code をセッション間の通信で使ってよい、という内容)。簡易 ADR の LADR-001 を更新し、LADR-002、LADR-003 を作成。先送りの項目を、この案件の残課題一覧に BL-179、BL-180 として転記し、対策元の残課題一覧を更新。新しい仕様の判断 (空のディレクトリの範囲、取得の側の手段、報告の形、test-bed の操作の範囲、リリース) が要るため、Q-008〜Q-012 を追加 (版 2)。作業 WBS の 4 を、対象の課題ごとの項目に見直し。まとめ役からの連絡: test-bed とのセッション間の通信はまとめ役が行う、実装の委譲先は claude code を前提にする。ユーザーの回答を待つ |
| 2026-12-11 10:48 | 版 2 の回答の受領 | ユーザー (Tetsuo Honda) が Q-008〜Q-012 に回答 (検討用 Markdown の保存は 2026-12-11 10:44 JST。まとめ役経由で連絡を受け、ファイルの差分で確認)。5 件とも A。Q-011 の補足は「チェックポイントを作り、作業がすべて終了した後に、チェックポイントを削除すればよい。」。簡易 ADR の LADR-003 を更新し、LADR-004、LADR-005 を作成 |
| 2026-12-11 10:52 | 第 1 ゲートの通過、最終仕様の作成、第 2 ゲートの依頼 | Q-001〜Q-012 は解決済みで、追加の Q はなし (版 3)。観点別の確認はすべて確認済み。最終仕様 `261211-backlog-iteration7-design.md` を作成 (PR-01〜PR-06、OPS-01、REL-01。設計の選択は 13 件)。作成の途中で、まとめ役から次の連絡を受けて反映: `back-sub-win` (Hyper-V のホストの側のセッション) の読み取りだけの確認の結果 (仮想マシンの名前は `test-bed`、既存のチェックポイントは 4 つ、Hyper-V Administrators のメンバー)、チェックポイントの作成と削除は `back-sub-win` に依頼すること、test-bed の中のセッション `test-bed-admin` の読み取りだけの確認の結果 (最終仕様の 6.2 節の表)。作業 WBS の 4 を、最終仕様の順序に見直し。対策元の残課題一覧に、最終仕様と確定した方針を反映。ユーザーの承認を待つ |
| 2026-12-11 11:15 | 第 2 ゲートの承認、作業の開始 | ユーザー (Tetsuo Honda) が「承認」。あわせて注意「test-bed を再起動すると、test-bed の中の Claude が終わる」を受領し、最終仕様の 6.2 節に、再起動しないこと (再起動が要ると分かった場合は止めて確認すること) を追記。作業 WBS の 4 に着手 |
| 2026-12-11 11:18 | 作業の並行の開始、OPS-01 の S の読み取り | `main` の `6a47215` から作業ツリー 4 つ (`/home/user/backscratcher-mcp-wt/` の下) を作り、PR-01、PR-02、PR-03、PR-05 を claude code のサブエージェント 4 体に並行して依頼。まとめ役が SSH で test-bed の R1〜R7 を実行し、R4 (`winget search`) が SSH のセッションで最初から成功した (最終仕様 6.4 節の末尾の場合)。前の記録との差の理由を調べるため、`test-bed-admin` に D の確認を依頼 |
| 2026-12-11 11:20 | チェックポイントの作成 | `back-sub-win` が、ユーザーの確認の後に `before-it7-bl176` を作成 (11:20:38)。既存の 4 つは変わらず、test-bed は Running のまま |
| 2026-12-11 11:23 | OPS-01 の確認の完了、Q-013 と Q-014 の提示 | `--proxy` の確認 (反映と検証の記録)、設定の戻し、配置したファイルの削除を終え、`back-sub-win` にチェックポイントの削除を依頼。PR-02 の調査 (200 回で再現せず) の扱いを Q-013、監査ログの扱いを Q-014 として追加。PR-03 は PR #237 を作成。PR-05 (PR #236) は cmd の中継の入れ子の経路が通らず、扱いを Q-015 として追加 |
| 2026-12-11 11:24 | チェックポイントの削除の見送り | `back-sub-win` のセッションのユーザーが削除を見送った。理由は「案件の最後にすべきでは。チェックポイントを削除すると VM が再起動すると思うので」。削除は、案件の作業がすべて終わった後に、改めて依頼する。チェックポイントは 5 つのまま |
| 2026-12-11 11:25 | 復元の指摘、Q-016 の提示 | `back-sub-win` のセッションのユーザーから「一時的な変更を戻すためのチェックポイントなので、巻き戻す必要があるのでは」と指摘。最終仕様にない操作のため、Q-016 として追加 |
| 2026-12-11 11:34 | PR-03 のマージ、PR-04 の開始 | PR #237 をマージ (`f6bcf21`)。`f6bcf21` から作業ツリー `bl-173-transfer-dirs` を作り、PR-04 を claude code のサブエージェントに依頼 |
| 2026-12-11 11:38 | Q-013〜Q-016 の回答の受領 | ユーザー (Tetsuo Honda) が回答 (検討用 Markdown の保存は 2026-12-11 11:36 JST)。Q-013 は C (負荷をかけた追加の調査。推奨と違う)、Q-014 は C (補足「チェックポイントを巻き戻せば消えるのでは」)、Q-015 は A (`remote.sh` を直す。推奨と違い、範囲が広がる)、Q-016 は A (案件の最後に復元してから削除)。簡易 ADR に LADR-006〜LADR-008 を作成。最終仕様に 3.3a 節 (負荷をかけた調査) と 5.6 節 (`remote.sh` の引用の変更、設計の選択 14) を追記。PR-02 と PR-05 のサブエージェントに再開を依頼 |
| 2026-12-11 11:48 | BL-178 の負荷をかけた調査の結果、Q-017 の提示 | run 48699765642: 負荷 (`internal/pty` を除く全パッケージの `go test` を裏で途切れなく実行) の下で `TestConPTY` を 200 回、失敗 0 回。powershell のプロンプトまでの時間は最大 1.037 秒。判定表で決まらないため Q-017 を追加。負荷のための `go test` の 1 回の失敗 (テスト名不明) を BL-181 として残課題一覧に追記 |
| 2026-12-11 11:49 | Q-017 の回答の受領 | ユーザー (Tetsuo Honda) が A (3.3 節の修正と時間の記録を入れて BL-178 を閉じる) を選択 (保存は 2026-12-11 11:49 JST)。LADR-006 を更新。PR-02 のサブエージェントに、調査用の CI の変更の取り消しと 3.3 節の修正を依頼 |
| 2026-12-11 12:06 | PR-02 のマージ | PR #235 (BL-178: 待ち時間 60 秒と 90 秒、失敗の文と時間の記録) をマージ (`1fba048`)。調査用の CI の変更は取り消し済み。PR-05 (PR #236) は 4 つのシェルの中継で N1 と N2 が通り、レビューの指摘 (PowerShell の中継で `,` と先頭の `@` の制限の記載) の手直し中 |
| 2026-12-11 12:10 | PR-01 のマージ、PR-06 の作成 | PR #238 (BL-177) をマージ (`b98856c`)。まとめ役が PR-06 を `b98856c` から作り、PR #240 を作成 |
| 2026-12-11 12:15 | PR-05 のマージ | PR #236 (BL-175: `remote.sh` の引用の変更、`ssh-windows` の入れ子の経路) をマージ (`dfa73c0`) |
| 2026-12-11 12:25 | PR-06 のマージ | PR #240 (BL-176: `winget` の `--proxy` の結果と制限) をマージ。OPS-01 は、案件の最後の test-bed の復元とチェックポイントの削除 (4.6.5) を残す |
| 2026-12-11 12:31 | PR-04 の CI の失敗と再実行 | PR #239 の CI (run 48700214347) で `test (macos-26-intel)` (job 149697614585) だけが失敗。`actions/setup-go` の段階で 45 分止まって打ち切られ、注釈は「The hosted runner lost communication with the server.」、ジョブのログは残っていない (テストは実行されていない)。変更と無関係と判断し、最終仕様 1.2 節のとおり、失敗したジョブを 1 回だけ再実行。まとめ役のレビューでは、`pullDirs` の検査 (`filepath.IsLocal`、`CheckWrite`) と送信の `fs_mkdir` の呼び方に指摘なし |
| 2026-12-11 12:46 | PR-04 のマージ、`main` の検証、リリースの作成 | 再実行した `test (macos-26-intel)` が成功し、PR #239 をマージ (`f2184de`)。`main` の `f2184de` で、手元の `go vet ./...`、`go test ./... -count=1`、`govulncheck ./...` (No vulnerabilities found)、`make check-encoding check-modes`、shellcheck v0.11.0 が成功。`main` の CI (run 48707076843) が成功。12:46 に `v20261211.2.0` を作成し、リリースのワークフロー (run 48708294161) を待つ |
| 2026-12-11 12:52 | リリースの確認、残課題一覧の整理 | リリースのワークフロー (run 48708294161) が成功。`v20261211.2.0` のアーカイブ 2 つと `SHA256SUMS` を取得し、`sha256sum -c` が OK、`gh attestation verify` の署名者が `release.yml@refs/tags/v20261211.2.0`、Linux amd64 のバイナリーが `backscratcher v20261211.2.0` を報告。受入条件 (2.7、3.4、4.9、5.5、6.8 節 (チェックポイントを除く)、第 7 章) を確認。簡易 ADR の LADR-001〜LADR-008 を確認。残課題一覧を整理済みにし、BL-178 を除いた (BL-179、BL-180、BL-181 が残る)。次は test-bed の復元とチェックポイントの削除 (LADR-008) |
| 2026-12-11 12:58 | test-bed の復元とチェックポイントの削除 | `back-sub-win` が、ユーザーの確認の後に `Restore-VMCheckpoint` (12:58:33〜12:58:46、直後の State は Running) と `Remove-VMCheckpoint -Name before-it7-bl176` (12:58:52〜12:58:54) を実行。既存の 4 つのチェックポイントは変わらず。`test-bed-admin` のセッションは、復元で終了 (LADR-008 のとおり) |
| 2026-12-11 12:59 | 復元の後の確認、第 3 ゲートの依頼 | まとめ役が SSH で test-bed に接続できること、監査ログ `audit-2026-12-11.log` と 11:2x の `winget` の診断ログがないこと、`ProxyCommandLineOptions` が Disabled であることを確認。成果物・検証結果・残課題を提示し、ユーザーの承認を待つ |
| 2026-12-11 14:44 | 第 3 ゲートの承認、対策元の記録の移動 | Tetsuo Honda が「承認」。対策元 `261211-backlog-iteration6-backlog.md` の BL-173〜BL-177 の「継続作業での経緯と対処」に最終の結果を追記した (5 件とも最終状態)。対策元の記録 5 件を `docs/prompts/past/` へ移し、リンクを直した。記録の PR #234 を `main` へマージする |

## 反映と検証の記録

作業後の対応箇所、検証結果、未完了項目を記録します。

### 棚卸しでの調査 (リポジトリのコードは変えていない)

| 対象 | 結果 | 方法と環境 |
| --- | --- | --- |
| BL-177 の再現 (負荷なし) | 2000 回とも成功 (126.7 秒) | `go test -count=2000 -run 'TestHTTPAndCONNECTWithMCP$' ./internal/clientproxy`。WSL2、Oracle Linux 8.10、amd64、論理 CPU 72、go1.27.5、`main` の `6a47215` |
| BL-177 の再現 (負荷あり) | 2000 回のうち 10 回が失敗。平文の HTTP の応答が 32768〜163840 バイトで終わり、誤りなし | 同じ環境。`go test -c` で一時ディレクトリに作ったテストのバイナリーを、`taskset -c 0-1` で 8 プロセス同時に実行 (各 `-test.count=250`) |
| BL-177 の原因 | 失敗の 9 回のすべてで、要求の本体の読み取りが `http: invalid Read on closed Body`、ストリームを閉じたのは `http.Transport` の書き込みの処理 (`persistConn.writeLoop`)、応答の本体の写しは `io: read/write on closed pipe` | 一時ディレクトリの複製 (`git archive HEAD`) の `target.go`、`gateway.go`、`stream.go` に記録の出力を加え、同じ負荷で 2000 回を実行 |
| BL-177 の直す案の試行 | 2000 回とも成功 | 同じ複製の `serveRequest` に `EnableFullDuplex` を加え、同じ負荷で実行 |
| CI の失敗の記録 | 295 回の実行 (2026-12-07 から。失敗 24 回、再実行 4 回) の失敗したジョブの `--- FAIL` の行に、`TestHTTPAndCONNECTWithMCP` が 1 回、`TestConPTY` が 1 回 | `gh run list` と `gh api .../jobs/<ID>/logs` |
| 手元の Windows の `winget` | v1.30.320。管理者の設定の `ProxyCommandLineOptions` と `DefaultProxy` は Disabled | WSL から `winget.exe --version` と `winget.exe --info` (読み取りだけ) |

Table: 棚卸しでの調査

### OPS-01 の読み取りだけの確認 (6.4 節)

| 番号 | S (SSH のセッション、まとめ役) | D (画面のセッション、`test-bed-admin`) |
| --- | --- | --- |
| R1 | `desktop-7ol5r8o\test-bed`、High Mandatory Level (昇格している) | `desktop-7ol5r8o\test-bed`、High Mandatory Level。RDP (REMOTE INTERACTIVE LOGON) のトークン |
| R2 | v1.30.320、`Microsoft.DesktopAppInstaller` v1.30.319.0。管理者の設定はすべて Disabled (`ProxyCommandLineOptions` を含む。6.6 節で戻す先は Disabled) | S と同じ |
| R3 | `msstore` (`https://storeedgefd.dsx.mp.microsoft.com/v9.0`)、`winget` (`https://cdn.winget.microsoft.com/cache`)、`winget-font` (`https://cdn.winget.microsoft.com/fonts`、Explicit) | S と同じ |
| R4 | 成功 (`PowerShell Microsoft.PowerShell 7.7.1.0` の 1 行、終了コード 0)。前の記録 (`0x8a15000f`) と違う | 成功 (同じ 1 行、終了コード 0) |
| R5 | `Microsoft.DesktopAppInstaller` 1.30.319.0 (Ok)、`Microsoft.Winget.Source` 2026.1211.225.1 (Ok) | S と同じ |
| R6 | `C:\Users\test-bed\AppData\Local\Microsoft\WindowsApps\winget.exe` | S と同じ |
| R7 | `DefaultShell` は未設定、sshd は Running / Automatic、10.0.26300.0、26H2 | 済 (前の確認) |

Table: OPS-01 の読み取りだけの確認

- R4 の差の理由: `winget` のログで、S の最初の `winget search` (11:17:25) が、利用者に `Microsoft.Winget.Source` が登録されていないことを見つけ (`Did not find extension`)、`https://cdn.winget.microsoft.com/cache/source2.msix` をダウンロードして登録し (`AddPackage`)、成功していた。前の記録 (`0x8a15000f`) は、この登録が SSH のセッションで失敗した場合と見られる。今回は、同じ利用者の RDP のセッション (`test-bed-admin`) がサインインしている。前の記録のときにサインインしていたかは分からず、登録が成功する条件は切り分けていない (切り分けには、サインインを終えるか登録を外す必要があり、`test-bed-admin` を止めるおそれがあるため行わない)。
- 最初の `winget search` が、ソースのパッケージを登録した (状態の変更)。読み取りだけのコマンドで起きたもので、チェックポイントの作成 (11:20:38) より前である。

### OPS-01 の `--proxy` の確認 (6.6 節)

まとめ役が、`main` の `6a47215` から作ったバイナリー (v20261211.1.0-25-g6a47215) を `deploy.sh` で test-bed に置き、手元の `bridge --proxy --proxy-allow-rule-updates --proxy-allow-host cdn.winget.microsoft.com:443` から MCP で操作した (`exec_run` は SSH のセッションの PowerShell。プロキシの URL は、接続先の `proxy_url_file` から読み、記録と出力に出していない)。

| 番号 | 時刻 | 操作 | 結果 |
| --- | --- | --- | --- |
| P1 | 11:21 | 配置、`bridge` の起動 | `permit_proxy` が true、接続先の `HTTPS_PROXY` が設定されている |
| P2 | 11:21、11:22 | `winget settings --enable ProxyCommandLineOptions` | Enabled |
| P3 | 11:21 | `--proxy` 付きの R4、`source update --name winget`、`winget show` | すべて成功したが、`proxy_status` のイベントは 0 件。`winget` のログで、どれもネットワークに出ていない (ソースと情報がキャッシュにあった) |
| P3 (再) | 11:22 | `winget source reset --force` (6.2 節で許された操作)、続けて `--proxy` 付きの `winget source update` | `winget-font` のソースのダウンロードで、`winget` のログに `Using proxy http://<認証の値>@127.0.0.1:<port>` の後、`InternetOpen() failed.` (`0x80070057`、引数が正しくない)。`winget-font` は Cancelled。`proxy_status` のイベントは 0 件 |
| P5 | 11:21 | `--proxy` なしの `winget show` | `proxy_status` のイベントは 0 件 (`HTTPS_PROXY` を使わない) |
| P6 | 11:21、11:22 | `winget settings --disable ProxyCommandLineOptions` | Disabled (元の状態) |
| 後始末 | 11:23 | `--proxy` なしの `winget source update --name winget-font`、`uninstall.sh test-bed` | `winget-font` は Done。ソースの一覧は R3 と同じ。`backscratcher.exe` とディレクトリを削除。`backscratcher-proxy-*` の一時ディレクトリは残っていない |

Table: `--proxy` の確認

- 判定 (6.6 節の表の 3 行目): `winget` のダウンロード (WinINet) は、認証の値を含むプロキシの URL を受け付けない。`winget` は、認証の要る中継プロキシを `--proxy` で使えない。文書の行は「未検証」のまま、制限に書く (PR-06)。
- 気付き: `winget` は、`--proxy` の値 (認証の値を含む URL) を、診断のログ (`DiagOutputDir`) に平文で書く。中継プロキシの認証の値はセッションごとで、セッションの終わりで使えなくなる。文書の制限に書く (PR-06)。
- 監査ログ `audit-2026-12-11.log` が残っている ([Q-014](261211-backlog-iteration7-discussion.md#q-014-test-bed-に残った監査ログの扱い))。

### リリース (第 7 章)

| 対象 | 結果 | 方法と環境 |
| --- | --- | --- |
| `v20261211.2.0` の資産 | `backscratcher-mcp-v20261211.2.0-bin.tar.gz`、`backscratcher-mcp-v20261211.2.0-bin.zip`、`SHA256SUMS` | `gh release view`、リリースのワークフロー run 48708294161 (dns-lib ×2、build、upload が成功) |
| チェックサム | 2 つとも OK | `sha256sum -c SHA256SUMS` (WSL2) |
| 署名 | 2 つとも、署名者は `https://github.com/Hondarer/backscratcher-mcp/.github/workflows/release.yml@refs/tags/v20261211.2.0` | `gh attestation verify --format json` |
| 版の報告 | `backscratcher v20261211.2.0` | tar.gz の Linux amd64 のバイナリーの `--version` |

Table: リリースの確認

