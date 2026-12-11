<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-11 10:25:55 JST
最終更新エージェント: claude code (session_01KJc53T4iC8qNguacpVdfYs)
稼働 OS: Linux (WSL)
上流文書: 261211-backlog-iteration6-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: 261211-backlog-iteration7-discussion.md (検討用 Markdown)、261211-backlog-iteration7-lightadr.md (簡易 ADR)、261211-backlog-iteration7-backlog.md (残課題一覧。随時追記中)。261211-backlog-iteration7-design.md (最終仕様) は未作成です。削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。同一セッション内で会話の文脈が要約 (コンパクション) された後や、長い中断の後に作業を続ける場合も再開として扱います。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS と実態 (対象成果物の内容や差分、生成物、検証結果など) を照合したうえで、`← **CURRENT**` の項目 (並行作業中の待ち状態で `← **CURRENT**` がない場合は実施中 (🔁️) の項目) から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261211 残課題対策 7 全体管理

ファイル名: `261211-backlog-iteration7-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261211-backlog-iteration7-discussion.md`) に、決定事項は簡易 ADR (`261211-backlog-iteration7-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: `261211-backlog-iteration7`

検討用 Markdown の版: 2 (版 1 の回答を反映し、Q-008〜Q-012 を追加)

状態: 検討中 (版 2 の Q-008〜Q-012 の回答待ち)

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

作業 WBS の 4 は、版 1 の回答で決まった対象の課題ごとの項目です (2026-12-11 に見直し)。PR の分け方、順序、委譲先は、最終仕様で決め、そのときにもう一度見直します。

- 🚫 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 残件の棚卸し (この文書の「残件の棚卸し」)。対策元 `261211-backlog-iteration6-backlog.md` の 5 件 (BL-173〜BL-177) の確認 (`main` の `6a47215` のコード、文書の「未検証」の行、CI の記録)。BL-177 の手元での再現と原因の確認 (一時ディレクトリの複製で実施。リポジトリのコードは変えていない)。作業中の気付き 1 件 (BL-178) を、この案件の残課題一覧に追記
    - ✅ 1.2. 論点の抽出と確認項目 ([Q-001](261211-backlog-iteration7-discussion.md#q-001-bl-173-転送の空のディレクトリとリンクと余分なファイルの扱い)〜[Q-007](261211-backlog-iteration7-discussion.md#q-007-中継の途中で切れた応答の見せ方)) の作成 (版 1)。簡易 ADR の LADR-001 の作成、対策元のメタ情報 (下流文書) と 5 件の状態 (検討中) と経緯の更新
    - 🚫 1.3. Q&A ターンごとのユーザー回答の受付と記録 (JST 日時、Git ユーザー名または発言者)
        - ✅ 1.3.1. 版 1 (Q-001〜Q-007) の回答の受付と記録 (2026-12-11 10:21 JST、Tetsuo Honda。検討用 Markdown への保存)
        - 🚫 1.3.2. 版 2 (Q-008〜Q-012) の回答の受付と記録。停止理由: ユーザーの回答待ち ([Q-008](261211-backlog-iteration7-discussion.md#q-008-作るディレクトリの範囲)、[Q-009](261211-backlog-iteration7-discussion.md#q-009-取得の側でディレクトリの一覧を得る手段)、[Q-010](261211-backlog-iteration7-discussion.md#q-010-作ったディレクトリの報告の形)、[Q-011](261211-backlog-iteration7-discussion.md#q-011-test-bed-で行ってよい操作の範囲)、[Q-012](261211-backlog-iteration7-discussion.md#q-012-リリースの有無)) ← **CURRENT**
    - 🔁️ 1.4. 回答に基づく前提・制約の検証、簡易 ADR (`261211-backlog-iteration7-lightadr.md`) への決定事項の反映、追加の Q の作成、WBS の見直し、対策元 `261211-backlog-iteration6-backlog.md` への合意方針や見送り決定の反映
        - ✅ 1.4.1. 版 1 の回答の検証 (Q-001〜Q-007 は解決済み。Q-004 は推奨と違う B)、簡易 ADR の LADR-001 の更新と LADR-002、LADR-003 の作成、追加の Q (Q-008〜Q-012) の作成 (版 2)、先送りの項目のこの案件の残課題一覧への転記 (BL-179、BL-180)、対策元の 5 件の状態と経緯の更新、作業 WBS の 4 の見直し
        - ⏸️ 1.4.2. 版 2 の回答の検証、簡易 ADR への反映、対策元の残課題一覧の更新
- ⏸️ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手)
    - ⏸️ 2.1. 全論点に対する未解決事項および質問の解消確認
    - ⏸️ 2.2. 方針・前提条件の合意確定 (簡易 ADR の決定事項と、根拠となった解決済み Q の回答またはユーザーの明示的な指示との一致を確認し、懸念がないことをもってフェーズ 2 へ着手)
- ⏸️ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ⏸️ 3.1. `261211-backlog-iteration7-design.md` の作成 (対策元の残課題一覧に、確定した方針と状態を反映)
    - ⏸️ 3.2. 最終仕様における受入条件と整合性の確認
    - ⏸️ 3.3. 対話セッションにおける最終仕様の承認の受付 (第 2 ゲート: 作業着手の合意)
- ⏸️ 4. 承認された最終仕様に従った作業の実施 (課題の完了のたびに、対策元の残課題一覧を更新)
    - ⏸️ 4.1. BL-177: `internal/clientproxy/target.go` の修正 (要求の本体が閉じられる原因の解消、途中で切れた応答で利用者との接続を切る) と自動テスト、`docs/ja/client-proxy.md` と `docs/en/client-proxy.md` (LADR-002)
    - ⏸️ 4.2. BL-178: `TestConPTY` の原因の調査 (ログと繰り返しの実行まで) と、原因に応じた修正 (`internal/pty`)
    - ⏸️ 4.3. BL-173 の空のディレクトリ: `internal/bridge/transfer.go`、接続先のツール、`docs/ja/client.md`、`docs/en/client.md`、`internal/tools/help/` (Q-008〜Q-010 の回答による)
    - ⏸️ 4.4. BL-175: CI の `ssh-windows` ジョブ (`.agents/skills/backscratcher-connect/tests/ssh-windows.test.sh`) への入れ子の経路の追加と、`docs/ja/user-guide.md`、`docs/en/user-guide.md` の検証済みの範囲
    - ⏸️ 4.5. BL-176: test-bed での `winget` の調査 (まとめ役が、test-bed の Claude Code とのセッション間の通信で実施。操作の範囲は Q-011) と、`docs/ja/client-proxy.md`、`docs/en/client-proxy.md` の検証済みの範囲と制限 (LADR-003)
    - ⏸️ 4.6. 正本ドキュメントおよびコード コメントへの永続的知見の反映
    - ⏸️ 4.7. 局所テストおよび機械的検証 (`go vet ./...`、`go test ./...`、`make check-encoding check-modes`、CI)
    - ⏸️ 4.8. リリース (Q-012 の回答による)
    - ⏸️ 4.9. 受入条件への適合確認 (全作業の完了確認)
    - ⏸️ 4.10. 簡易 ADR の最終確認
    - ⏸️ 4.11. 残課題一覧 (`261211-backlog-iteration7-backlog.md`) の再構築と整理 (対処できなかった対象の課題の転記、対策元の最終状態と転記先の確定)
- ⏸️ 5. 成果物の承認の受付 (第 3 ゲート)
    - ⏸️ 5.1. 成果物・検証結果・残課題の提示
    - ⏸️ 5.2. 対話セッションにおける成果物の承認の受付 (「承認」または「完了」の受領によるスキル完了)

## 対象と参照資料

対象成果物: コード (`internal/clientproxy`、`internal/bridge`、`internal/tools`、`internal/wire`、`internal/pty` のテスト)、connect スキルのテスト (`ssh-windows.test.sh`)、`docs/ja/`、`docs/en/`、`internal/tools/help/`。詳細は最終仕様で決めます

今回の対象範囲: BL-173 の空のディレクトリ、BL-175、BL-176、BL-177、BL-178 ([LADR-001](261211-backlog-iteration7-lightadr.md#ladr-001-残課題の扱いの決め方)、[LADR-002](261211-backlog-iteration7-lightadr.md#ladr-002-平文の-http-の応答が途中で切れる動作の直し方)、[LADR-003](261211-backlog-iteration7-lightadr.md#ladr-003-winget-のプロキシの指定の調べ方))。対象外 (先送りして転記): BL-173 のシンボリック リンクと転送先にだけあるファイルの削除 (BL-179)、BL-174 (BL-180)。リリースの有無は [Q-012](261211-backlog-iteration7-discussion.md#q-012-リリースの有無) で確認中です

書き込み可能な検討文書: この文書、検討用 Markdown (`261211-backlog-iteration7-discussion.md`)、簡易 ADR (`261211-backlog-iteration7-lightadr.md`)、残課題一覧 (`261211-backlog-iteration7-backlog.md`)、対策元の残課題一覧 (`261211-backlog-iteration6-backlog.md`)

参照資料と版: `main` の `6a47215` (リリース `v20261211.1.0` の後は、記録の変更だけです)、対策元 [261211-backlog-iteration6-backlog.md](261211-backlog-iteration6-backlog.md) (整理済み)、GitHub の `Hondarer/backscratcher-mcp` の Actions の記録 (2026-12-11 08:58 JST の時点)

作業の前提 (まとめ役から受けた情報): 実装の委譲先の案は、claude code (まとめ役、またはそのサブエージェント) を基本にします。kiro-cli も使えます。codex は、2026-12-11 は残量がほぼないため使いません。委譲先は、最終仕様で課題ごとに決めます。BL-176 の test-bed の Claude Code とのセッション間の通信は、まとめ役が行います (サブエージェントからは送りません)。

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
| 目的・利用者 | 確認済み | 利用者に誤った結果を返す不具合の解消 (BL-177)、CI の結果の信頼 (BL-177、BL-178)、転送の空のディレクトリ、未検証の行の確認 (BL-175、BL-176)。LADR-001 |
| 範囲・境界 | 未解決 | 対象の課題は LADR-001 で確定。空のディレクトリの範囲 ([Q-008](261211-backlog-iteration7-discussion.md#q-008-作るディレクトリの範囲))、test-bed の操作の範囲 ([Q-011](261211-backlog-iteration7-discussion.md#q-011-test-bed-で行ってよい操作の範囲))、リリース ([Q-012](261211-backlog-iteration7-discussion.md#q-012-リリースの有無)) が未回答 |
| 入力・根拠 | 確認済み | 対策元の残課題一覧 (整理済み)、`main` の `6a47215`、CI の記録、手元の再現 |
| 整合性・依存関係 | 未解決 | 取得の側の手段と、手元と接続先の版の前提 ([Q-009](261211-backlog-iteration7-discussion.md#q-009-取得の側でディレクトリの一覧を得る手段))、出力の名前 ([Q-010](261211-backlog-iteration7-discussion.md#q-010-作ったディレクトリの報告の形))。設計上の約束 (`docs/ja/development.md`) との整合は最終仕様で確かめる |
| 実現性・例外 | 未解決 | BL-175 の CI での確認の見込み、BL-178 の原因、BL-176 の SSH のセッションで動く条件は未確認。通らない場合や分からない場合は、作業を止めて Q で確認する (Q-003、Q-006 の Assessment) |
| 受入条件・検証 | 未解決 | 最終仕様で定める |

## 質問一覧

各 Q の本文は検討用 Markdown にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261211-backlog-iteration7-discussion.md#q-001-bl-173-転送の空のディレクトリとリンクと余分なファイルの扱い) | BL-173 (転送の、空のディレクトリ、リンク、余分なファイル) の扱い | 解決済み | Q-008、Q-009、Q-010 | LADR-001 |
| [Q-002](261211-backlog-iteration7-discussion.md#q-002-bl-174-ユーザーの確認で残った項目の扱い) | BL-174 (ユーザーの確認で残った項目) の扱い | 解決済み | なし | LADR-001 |
| [Q-003](261211-backlog-iteration7-discussion.md#q-003-bl-175-中継のシェルが評価する入れ子の経路の扱い) | BL-175 (入れ子の経路、W-13) の扱い | 解決済み | なし | LADR-001 |
| [Q-004](261211-backlog-iteration7-discussion.md#q-004-bl-176-winget-のプロキシの指定の扱い) | BL-176 (`winget` の `--proxy`、W-15) の扱い | 解決済み | Q-011 | LADR-001、LADR-003 |
| [Q-005](261211-backlog-iteration7-discussion.md#q-005-bl-177-プロキシのテストの断続的な失敗の扱い) | BL-177 (`TestHTTPAndCONNECTWithMCP` の断続的な失敗) の扱い | 解決済み | Q-007 | LADR-001、LADR-002 |
| [Q-006](261211-backlog-iteration7-discussion.md#q-006-bl-178-testconpty-の断続的な失敗の扱い) | BL-178 (`TestConPTY` の断続的な失敗) の扱い | 解決済み | なし | LADR-001 |
| [Q-007](261211-backlog-iteration7-discussion.md#q-007-中継の途中で切れた応答の見せ方) | 中継の途中で切れた応答の見せ方 (BL-177) | 解決済み | Q-005 | LADR-002 |
| [Q-008](261211-backlog-iteration7-discussion.md#q-008-作るディレクトリの範囲) | 作るディレクトリの範囲 (BL-173) | 未回答 | Q-001、Q-009、Q-010 | 未反映 |
| [Q-009](261211-backlog-iteration7-discussion.md#q-009-取得の側でディレクトリの一覧を得る手段) | 取得の側でディレクトリの一覧を得る手段 (BL-173) | 未回答 | Q-001、Q-008 | 未反映 |
| [Q-010](261211-backlog-iteration7-discussion.md#q-010-作ったディレクトリの報告の形) | 作ったディレクトリの報告の形 (BL-173) | 未回答 | Q-001、Q-008 | 未反映 |
| [Q-011](261211-backlog-iteration7-discussion.md#q-011-test-bed-で行ってよい操作の範囲) | test-bed で行ってよい操作の範囲 (BL-176) | 未回答 | Q-004 | 未反映 |
| [Q-012](261211-backlog-iteration7-discussion.md#q-012-リリースの有無) | リリースの有無 | 未回答 | Q-005、Q-009 | 未反映 |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261211-backlog-iteration7-design.md` (未作成)

検討用 Markdown の合意版 (第 1 ゲート): 未確定 (残懸念なし確認時に確定)

最終仕様 (design.md) の合意版 (第 2 ゲート): 未承認

更新予定の成果物: 未確定

受入条件: 未確定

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

## 反映と検証の記録

対象成果物の作業は未着手です。作業後の対応箇所、検証結果、未完了項目を記録します。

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
