<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-12 15:24:58 JST
最終更新エージェント: claude code (session_01KJc53SsDsrYvmcDR4RiTwy)
稼働 OS: Linux (WSL)
上流文書: 261211-backlog-iteration7-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: 261211-backlog-iteration8-discussion.md (検討用 Markdown)、261211-backlog-iteration8-lightadr.md (簡易 ADR)、261211-backlog-iteration8-backlog.md (残課題一覧。随時追記中)。最終仕様 (261211-backlog-iteration8-design.md)。削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。同一セッション内で会話の文脈が要約 (コンパクション) された後や、長い中断の後に作業を続ける場合も再開として扱います。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS と実態 (対象成果物の内容や差分、生成物、検証結果など) を照合したうえで、`← **CURRENT**` の項目 (並行作業中の待ち状態で `← **CURRENT**` がない場合は実施中 (🔁️) の項目) から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261211 残課題対策 8 全体管理

ファイル名: `261211-backlog-iteration8-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261211-backlog-iteration8-discussion.md`) に、決定事項は簡易 ADR (`261211-backlog-iteration8-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: `261211-backlog-iteration8`

検討用 Markdown の版: 11 (Q-041、Q-042 を追加し、対話での回答を代行記入)

状態: 作業中 (第 2 ゲートで最終仕様を承認)

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

作業 WBS の 3 以降は、Q の回答で対象が決まった後に詳細化します。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 残件の棚卸し (この文書の「残件の棚卸し」)。対策元 `261211-backlog-iteration7-backlog.md` の 3 件 (BL-179〜BL-181) の確認 (`main` の `4106a5f` のコード、文書の「未検証」の行)、GitHub の Issue と PR の確認、CI の失敗の記録の確認。作業中の気付き 2 件 (BL-182、BL-183) を、この案件の残課題一覧に追記。BL-182 の手元での繰り返し (負荷なし)
    - ✅ 1.2. 論点の抽出と確認項目 ([Q-001](261211-backlog-iteration8-discussion.md#q-001-bl-179-シンボリック-リンクの転送の扱い)〜[Q-006](261211-backlog-iteration8-discussion.md#q-006-bl-183-psscriptanalyzer-の取得の失敗の扱い)) の作成 (版 1)。簡易 ADR の LADR-001 の作成、対策元のメタ情報 (下流文書) と 3 件の状態 (検討中) と経緯の更新
    - ✅ 1.3. Q&A ターンごとのユーザー回答の受付と記録 (JST 日時、Git ユーザー名または発言者)
        - ✅ 1.3.1. 版 1 (Q-001〜Q-006) の回答の受付と記録 (2026-12-11 18:23 JST、Tetsuo Honda。検討用 Markdown への保存)
        - ✅ 1.3.2. 版 2 (Q-007〜Q-022) の回答の受付と記録 (2026-12-12 07:26 JST、Tetsuo Honda。検討用 Markdown への保存)
        - ✅ 1.3.3. 版 3 (Q-023〜Q-025) の回答の受付と記録 (2026-12-12 07:31 JST、Tetsuo Honda。検討用 Markdown への保存。同時に、対話で「ここからの作業は codex を優先使用すること。」)
    - ✅ 1.4. 回答に基づく前提・制約の検証、簡易 ADR (`261211-backlog-iteration8-lightadr.md`) への決定事項の反映、追加の Q の作成、WBS の見直し、対策元 `261211-backlog-iteration7-backlog.md` への合意方針や見送り決定の反映
        - ✅ 1.4.1. 版 1 の回答の検証 (Q-001、Q-002、Q-004〜Q-006 は解決済み。Q-001、Q-002、Q-004、Q-006 は推奨と違う選択。Q-003 は選択と補足が食い違うため未解決)、簡易 ADR の LADR-001 の更新、追加の Q (Q-007〜Q-022) の作成 (版 2)、対策元の 3 件の経緯の更新、BL-182 と BL-183 の状態の更新
        - ✅ 1.4.2. 版 2 の回答の検証 (すべて推奨と同じ A。Q-012 の補足は選択と食い違わない。Q-003 は解決)、簡易 ADR の LADR-001 の更新と LADR-002〜LADR-004 の作成、BL-180 の先送りの 3 項目のこの案件の残課題一覧 (BL-184) への転記、対策元の経緯の更新。最終仕様の作成の前のコードの確認で見つけた判断 (接続先にリンクを作る手段、リンクの結果の示し方、削除の引数の名前) の Q-023〜Q-025 の作成 (版 3)
        - ✅ 1.4.3. 版 3 の回答の検証 (すべて推奨と同じ A、補足なし)、簡易 ADR の LADR-002 と LADR-003 の更新
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手)
    - ✅ 2.1. 全論点に対する未解決事項および質問の解消確認
    - ✅ 2.2. 方針・前提条件の合意確定 (簡易 ADR と、解決済みの Q の回答、ユーザーの指示の一致の確認)。第 1 ゲートは自動で通過
- ✅ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ✅ 3.1. `261211-backlog-iteration8-design.md` の作成 (対策元の残課題一覧に、確定した方針と状態を反映)
    - ✅ 3.2. 最終仕様における受入条件と整合性の確認
    - ✅ 3.3. 対話セッションにおける最終仕様の承認の受付 (第 2 ゲート: 作業着手の合意)。2026-12-12 07:42 JST に Tetsuo Honda が「承認」
- ✅ 4. 承認された最終仕様に従った作業の実施 (課題の完了のたびに、対策元の残課題一覧を更新)
    - ✅ 4.1. 最終仕様の各 PR と調査の作業 (最終仕様 1.4 節)
        - ✅ 4.1.1. PR-01: BL-179: `fs_symlink` と `fs_manifest` の `links` (2.2、2.3 節)。PR #244 をマージ (`main` の `6cdb16f`)。CI の全 14 ジョブ成功
        - ✅ 4.1.2. PR-02: BL-179: 転送のシンボリック リンク (2.4〜2.6 節)。codex (`gpt-6.3-astra`) が利用の上限 (12:16 まで) で中断したため、1.1 節の切り替えで Claude が引き継いで仕上げ、PR #247 を作成。CI の `windows-latest` で、許可の外へ出るリンクのテストが失敗 (テストのジャンクションを許可の検査がたどらない。BL-185)。テストをシンボリック リンクに直し、PR #247 をマージ (`main` の `6b18df6`、CI の全 14 ジョブ成功)
        - ✅ 4.1.3. PR-03: BL-179: 引数 `delete` (第 3 章)。codex の上限のため Claude が実装し、PR #250 を作成。CI の全 14 ジョブ成功。kiro-cli のレビューの補助の後にマージ。Q-034〜Q-037 は推奨どおり。レビューの補助の指摘の修正 (最終仕様 3.4、3.7 節) を kiro-cli に委譲。kiro-cli の修正を受領し、まとめ役が確認して push (`baead89`)。CI の全 14 ジョブ成功。PR #250 をマージ (`main` の `5766ddf`)
        - ✅ 4.1.4. PR-04: BL-183: PSScriptAnalyzer の取得の再試行 (第 4 章)。PR #243 をマージ (`main` の `f9a5a8d`)。CI の全 14 ジョブ成功
        - ✅ 4.1.5. INV-01: BL-181: 負荷の下の繰り返し (第 5 章)。2 回目 (run 48893153729) で、裏の `go test -v` の 80 周のうち 4 周が失敗。失敗したテストは 4 周とも `TestSessionEnvExecAndJobs` (BL-182 の PR-08)、うち 1 周は `TestSessionLogsAndPrevious` も。第 5 章の判定表により、BL-181 は BL-182 にまとめて閉じ、`TestSessionLogsAndPrevious` を第 6 章の調査に加える (PR-10)。`TestConPTY` は計 3030 回で失敗 0 回。PR #242 は、PR-08 と PR-10 の修正の後の繰り返し (6.4 節) に使うため開いたまま
        - ✅ 4.1.6. PR-05〜PR-08、PR-10、PR-12: BL-182 (第 6 章)。PR-05 (PR #246)、PR-06 (PR #245)、PR-08 (PR #248、`main` の `844ba64`) をマージ。PR-08 は、修正の後の Windows の繰り返し (run 48899859433) で `TestSessionEnvExecAndJobs` が 200 回で失敗 0 回、裏の 80 周でも失敗なし。PR-10 (`TestSessionLogsAndPrevious`) は今回の 80 周では再現せず、調査前。同じ run の裏の 1 周で `TestSignalGroupTerminatesDescendants` (`internal/proc`、`signal_windows_test.go:74: descendants [728 856] still running`) が失敗し、第 5 章の判定表の 2 行目により PR-12 として調査に加える。PR-10 と PR-12 の調査は kiro-cli (`claude-opus-5.5`) が完了 ([検証記録](261211-backlog-iteration8-validation.md))。PR-10 は実装の問題 (Windows で `session stop` の後、終わりかけのセッションのプロセスがログを開いたままで、次の `start --detach` の名前の変更が失敗し、前のログが失われる。待ちの注入で 10 回中 10 回再現)。PR-12 はテストの問題 (子のプロセスをプロセスの番号だけで判断し、番号の再利用で無関係のプロセスを数える。注入で再現)。ユーザーの指示「PR-10 と PR-12 の修正 (実装とテスト) は kiro-cli に進めさせて」により、kiro-cli (`claude-opus-5.5`) が修正し、まとめ役が差分を確認して PR-10 を PR #252、PR-12 を PR #253 として作成。どちらも CI の全 14 ジョブ成功。kiro-cli のレビューの補助の待ち。PR-12 は、レビューの補助で「マージ可」、6.4 節の繰り返し (run 48916049315、負荷の下で 200 回、失敗 0) の後に PR #253 をマージ (`main` の `01fbe7b`)。PR-10 は Q-038 (A) の修正 (最終仕様 6.6 節) を kiro-cli から受領し push (`2d5f237`。手元の Windows で新しいテストが旧版で失敗、修正版で成功)。CI の全 14 ジョブ成功の後、PR #252 をマージ (`main` の `29c524c`)。PR-10 の修正前の版の 6.4 節の繰り返しは、run 48916049315 で 200 回、失敗 0。PR-13 (PR #255) と PR-14 (PR #254) もマージし、BL-182 を対応済に
        - ✅ 4.1.7. OPS-01: BL-180 M-02 (第 7 章)。Agents ウィンドウから `m02` に接続し、supervisor (`code-<C> ... agent host`) が起動。`status.sh` は supervisor の行を出し、警告なし、終了コード 0 (7.4 節の判定の 1 行目)。後片付けは完了 (コンテナー `m02`、セッション、転送を削除)。Q-028 は A で解決。文書への反映は PR-09
        - ✅ 4.1.8. OPS-02: BL-180 M-03 (test-bed。第 8 章)。チェックポイント `before-it8-m03` を作成済み。D1 (1.149.0 のインストール) と D2 (起動) は完了。停止理由: VS Code が管理者の権限で動き、更新を止めている (`updates are disabled due to running as Admin in user setup`)。Q-031 (A) により、`test-bed-admin` が Explorer を通して管理者でない権限 (Medium) で起動し直し、D3 は完了 (09:06:33 に `update#setState ready`)。D1〜D6 は完了。8.6 節の判定は 1 行目 (D5 で版が変わらず、D6 で版が上がる) で、文書の行を「検証済」にする (PR-09)。ユーザーの承認「back-sub-win への指示を承認します」により、`back-sub-win` が 09:45:36 に復元し、SSH で VS Code がない状態を確認。`back-sub-win` が 09:46:00 にチェックポイント `before-it8-m03` を名前の指定で削除し、ほかの 4 件は変わらないことを確認
        - ✅ 4.1.9. PR-09: BL-180 の結果の文書への反映 (7.5、8.7 節)。codex の上限のため Claude が作成し、PR #251 を作成。CI の全 14 ジョブ成功。kiro-cli のレビューの補助の待ち。レビューの補助の指摘 6 件を直して push (`5fd2021`。`SKILL.md` の手順 4 に Agents ウィンドウの注意、「制限」に Agents ウィンドウの行、更新の取り消しを Windows のユーザー インストーラーに限る書き方、未検証の行 2 つ、`where.exe ssh`、環境の詳細)。CI の全 14 ジョブ成功。PR #251 をマージ (`main` の `62b1f05`)
        - ✅ 4.1.10. PR-11: BL-185: Windows の許可の検査がジャンクションをたどる (Q-030)。PR #249 を作成。Windows 11 の手元の機械で、テストが修正前に失敗、修正後に成功。PR #249 をマージ (`main` の `d10983c`、CI の全 14 ジョブ成功)
        - ✅ 4.1.12. OPS-03: BL-186 版のずれの警告のコンテナーでの確認 (7.6 節。Q-032 は A)。判定表の 1 行目 (警告が出て終了コード 1)。PR-09 (PR #251) に文書の行を「検証済」として追加
        - ✅ 4.1.13. PR-13: BL-187 `session stop` の終了の待ち (6.5 節。Q-033 は A)。codex の上限のため kiro-cli (`claude-opus-5.5`) に委譲。PR-10 のブランチから作り、PR-10 のマージの後にリベース。kiro-cli の実装は完了 (手元の Windows で 40 回成功、待ちを外すと失敗)。Q-039 は A。Unix の調べる間隔は、新しい値を作らないよう、今のソケットの待ちと同じ 100 ms に直す。PR-10 のマージの後の `main` に付け替え (`logs_test.go`、`os_unix.go`、`os_windows.go` の衝突をまとめ役が解消。PR-10 の新しいテストも残す)。Unix の間隔を 100 ms に。手元の Windows で `internal/session` を 3 回成功。PR #255 を作成。CI の全 14 ジョブ成功の後、まとめ役が `stop` の差分を確かめてマージ (`main` の `cd6fa80`)
        - ✅ 4.1.14. PR-14: BL-188 `KillTree` の PID の再利用 (6.7 節。Q-040 は A)。kiro-cli に委譲。kiro-cli の実装を受領し、PR #254 を作成 (親の PID は、スナップショットの取り直しではなく、開いたハンドルから読む。子が一覧の後に終わっても、その子の下をたどれるため)。Q-041 は A (2000 回のまま)、Q-042 は A (止めたプロセスのハンドルを `KillTree` が戻るまで保つ) で、kiro-cli に追加の修正を依頼。受領し、既存の不安定なテストをまとめ役が直して push (`2703808`)。`main` との衝突を rebase で解消して強制 push (`f5ab615`)。CI の全 14 ジョブ成功の後、マージ (`main` の `327ac3a`)
        - ✅ 4.1.11. REL-01: リリース (第 9 章)。`v20261212.0.0` を `main` の `327ac3a` から公開。アーカイブ 2 つと `SHA256SUMS`、`sha256sum -c` は OK、`gh attestation verify` は 2 つとも `release.yml@refs/tags/v20261212.0.0`、Linux amd64 のバイナリは `backscratcher v20261212.0.0` を報告
    - ✅ 4.2. 正本ドキュメントおよびコード コメントへの永続的知見の反映。設計 10 章の表を `main` で 1 件ずつ確かめ、足りなかった 4 点 (リンクの字句の判定の理由、リンクをファイルの後に作る理由、取得でのリンクの手元の検査、`fs_symlink` が `target` を検査しない理由) をコメント、`client.md` (ja/en)、help に追記して PR #256 を作成。CI の全 14 ジョブ成功の後にマージ (`main` の `398d0a4`)
    - ✅ 4.3. 局所テストおよび機械的検証 (`go vet ./...`、`go test ./...`、`make check-encoding check-modes`、`main` の CI)。`398d0a4` で vet (linux、windows、darwin)、`go test ./...` (26 パッケージ)、検査がすべて成功。`main` の CI も成功
    - ✅ 4.4. 受入条件への適合確認 (全作業の完了確認)。各 PR は CI の全ジョブ成功の後にマージ。6.4 節の修正後の繰り返しを `main` (`398d0a4`) で行った (run 48936908006。失敗 0)。REL-01 の受入条件も満たした
    - ✅ 4.5. 簡易 ADR の最終確認。LADR-001 と LADR-003 に、Q-030、Q-032〜Q-037、Q-040 の決定を追記
    - ✅ 4.6. 残課題一覧 (`261211-backlog-iteration8-backlog.md`) の再構築と整理、対策元の残課題一覧の最終状態の確認。この案件の残課題一覧を整理済みにした (残件は BL-184 と BL-189)。対策元の BL-179〜BL-181 は対応済で、iteration7 の記録を `past/` へ移した
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)。2026-12-12 15:24 JST に対話で「承認。」
    - ⏸️ 5.1. 成果物・検証結果・残課題の提示
    - ⏸️ 5.2. 対話セッションにおける成果物の承認の受付 (「承認」または「完了」の受領によるスキル完了)。承認の後、対策元 (案件 `261211-backlog-iteration7`) の記録を `docs/prompts/past/` へ移動 (残課題がすべて最終状態になった場合)

## 対象と参照資料

対象成果物: 最終仕様のとおりです (`internal/bridge`、`internal/tools`、`internal/channel`、`internal/server`、`internal/forward` のコードとテスト、`.github/workflows/ci.yml`、`docs/ja/`、`docs/en/`)

今回の対象範囲: 対策元の BL-179〜BL-181 と、棚卸しで追記した BL-182、BL-183 を検討の母体にしました ([LADR-001](261211-backlog-iteration8-lightadr.md#ladr-001-残課題の扱いの決め方))。今回の対象: BL-179 (シンボリック リンクの転送と、転送先にだけあるファイルの削除)、BL-180 の M-02 と M-03 (test-bed)、BL-181 (単独の再調査)、BL-182 (4 件)、BL-183 (取得の再試行)、リリース。BL-180 の M-07 の macOS は閉じ、M-04、M-07 の Linux、M-19 はこの案件の残課題一覧の BL-184 に転記

書き込み可能な検討文書: この文書、検討用 Markdown (`261211-backlog-iteration8-discussion.md`)、簡易 ADR (`261211-backlog-iteration8-lightadr.md`)、残課題一覧 (`261211-backlog-iteration8-backlog.md`)、対策元の残課題一覧 (`261211-backlog-iteration7-backlog.md`)。最終仕様 (`261211-backlog-iteration8-design.md`) は第 1 ゲートの後に作成します

参照資料と版: `main` の `4106a5f` (リリース `v20261211.2.0` の後は、記録の変更だけです)、対策元 [261211-backlog-iteration7-backlog.md](261211-backlog-iteration7-backlog.md) (整理済み)、GitHub の `Hondarer/backscratcher-mcp` の Actions の記録 (2026-12-11 17:20 JST の時点の直近 400 回)

作業の前提 (まとめ役から受けた情報): 実装の委譲先の案は、claude code (まとめ役、またはそのサブエージェント) を基本にします。kiro-cli も使えます。codex は、2026-12-11 は残量がほぼないため使いません。test-bed は、前の案件の終わりに復元し、`test-bed-admin` のセッションは終わっています。

## 残件の棚卸し

2026-12-11 の時点の残件のすべてです。推奨と規模は、エージェントの意見です。「事実」は、コード、文書、CI の記録、手元の実行で確かめたことで、「推測」は、確かめていないことです。

### 確認した範囲と結果

Table: 確認した範囲と結果

| 確認した範囲 | 結果 |
| --- | --- |
| 対策元 `261211-backlog-iteration7-backlog.md` | 3 件 (BL-179〜BL-181)。すべて未着手でした (この案件の開始で「検討中」に更新) |
| GitHub の Issue と PR | 開いている Issue と PR は 0 件です。最新のリリースは `v20261211.2.0` です |
| CI の失敗の記録 (2026-12-06 からの CI と Release の直近 400 回。失敗 38 回) | 失敗したジョブのログの `--- FAIL` の行を調べました。記録の変更だけのブランチ (コードは `main` と同じ) の失敗は 5 件で、`TestConPTY` (BL-178、対応済み) のほかの 4 件は記録がありません (BL-182)。`skills-windows` ジョブの PSScriptAnalyzer の取得の失敗 1 件も記録がありません (BL-183)。`main` への push の失敗のうち、`TestWindowUpdatesAreCoalesced` と `TestEndReason` は過去の記録にあり、`TestRuleChangesPreserveExistingCONNECT` と `TestRelayTrafficAndReasons` は同じ日の BL-049 のコミット (`7888e61`) の後は起きていません。ほかの失敗は、作業中のブランチの変更の途中の失敗です (`TestDocumentsUseReferenceNames` の 12 回など) |
| BL-180 の条件 | 手元の VS Code は 1.150.0 です (前の案件の記録では 1.149.0)。ほかの項目の条件は変わっていません |
| BL-182 の手元での繰り返し (WSL2、Oracle Linux 8.10、amd64、go1.27.5、負荷なし) | すべて成功しました。`-race` 付きで、`TestRelayPassesResetToStream` は 300 回、`TestConnectionsAndClosedEvents` は 100 回、`TestStartupInitFailureAndRecovery` は 30 回、`TestSessionEnvExecAndJobs` は 200 回 (Linux のため ConPTY は通らない) です。負荷のない手元では再現していません |

### 項目ごとの推奨

規模は、小 (1 つの PR で、判断が要らない)、中 (仕様の判断と 1〜2 つの PR)、大 (設計と複数の PR) の目安です。

Table: 項目ごとの推奨

| 順位 | 項目 | 優先度 | 推奨 | 規模 | 依存と前提 | 理由 |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | BL-182 記録のなかった断続的な失敗 4 件 (この案件で追記) | 中 | 今回の対象 (原因の調査から。[Q-005](261211-backlog-iteration8-discussion.md#q-005-bl-182-記録のなかった断続的な失敗の扱い)) | 中 | 確認は手元の繰り返しと CI | コードの変更と無関係に CI を失敗させます。BL-177 のように、実装の不具合が隠れている可能性があります |
| 2 | BL-181 負荷の下での名前の分からない失敗 | 低 | BL-182 の調査にまとめて閉じる ([Q-004](261211-backlog-iteration8-discussion.md#q-004-bl-181-負荷の下での名前の分からない失敗の扱い)) | 小 | BL-182 を対象にする場合 | 出力がなく、単独では手がかりがありません |
| 3 | BL-183 PSScriptAnalyzer の取得の失敗 (この案件で追記) | 低 | 容認して閉じる ([Q-006](261211-backlog-iteration8-discussion.md#q-006-bl-183-psscriptanalyzer-の取得の失敗の扱い)) | 小 | なし | 400 回で 1 回だけの、外のサービスの一時の失敗です |
| 4 | BL-179 転送のシンボリック リンク | 低 | 容認して閉じる ([Q-001](261211-backlog-iteration8-discussion.md#q-001-bl-179-シンボリック-リンクの転送の扱い)) | 中〜大 | なし | 4 つの案件で転記が続き、具体的な要望がありません。動作は文書にあります |
| 5 | BL-179 転送先にだけあるファイルの削除 | 低 | 容認して閉じる ([Q-002](261211-backlog-iteration8-discussion.md#q-002-bl-179-転送先にだけあるファイルの削除の扱い)) | 中 | なし | 誤るとデータを失う機能で、`fs_delete` で代わりが利きます |
| 6 | BL-180 ユーザーの確認で残った項目 (M-02、M-03、M-04、M-07、M-19) | 低 | 先送り (転記。[Q-003](261211-backlog-iteration8-discussion.md#q-003-bl-180-ユーザーの確認で残った項目の扱い)) | ユーザーの作業 | ユーザーの時間、Linux と macOS の機械、Azure の契約 | ユーザーの指示「時間があるときに取り組む」のとおりです |

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | 転送のリンクと削除 (BL-179)、CI の結果の信頼 (BL-181〜BL-183)、未検証の行の確認 (BL-180)。LADR-001 |
| 範囲・境界 | 確認済み | BL-180 の扱い (Q-003、Q-007、Q-008)、リリース (Q-020)。LADR-001、LADR-004 |
| 入力・根拠 | 確認済み | 対策元の残課題一覧 (整理済み)、`main` の `4106a5f`、CI の記録、手元の繰り返し |
| 整合性・依存関係 | 未解決 | `fs_copy` とのそろえ方 (Q-009〜Q-011、Q-021)、古い接続先との組み合わせ (Q-013) は確認済み (LADR-002)。接続先にリンクを作る手段 (Q-023)、結果の示し方 (Q-024)、削除の引数の名前 (Q-025) は回答待ち |
| 実現性・例外 | 確認済み | Windows でリンクを作れない場合 (Q-012)、削除と失敗 (Q-016)、test-bed の操作 (Q-007)。LADR-001〜LADR-003 |
| 受入条件・検証 | 確認済み | 再調査の規模 (Q-018)、`dry_run` の示し方 (Q-017)。LADR-003、LADR-004。受入条件は最終仕様で決める |

## 質問一覧

各 Q の本文は検討用 Markdown にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261211-backlog-iteration8-discussion.md#q-001-bl-179-シンボリック-リンクの転送の扱い) | BL-179 (転送のシンボリック リンク) の扱い | 解決済み | Q-002 | LADR-001 |
| [Q-002](261211-backlog-iteration8-discussion.md#q-002-bl-179-転送先にだけあるファイルの削除の扱い) | BL-179 (転送先にだけあるファイルの削除) の扱い | 解決済み | Q-001、Q-014 | LADR-001 |
| [Q-003](261211-backlog-iteration8-discussion.md#q-003-bl-180-ユーザーの確認で残った項目の扱い) | BL-180 (ユーザーの確認で残った項目) の扱い | 解決済み | なし | LADR-001 |
| [Q-004](261211-backlog-iteration8-discussion.md#q-004-bl-181-負荷の下での名前の分からない失敗の扱い) | BL-181 (負荷の下での名前の分からない失敗) の扱い | 解決済み | Q-005 | LADR-001 |
| [Q-005](261211-backlog-iteration8-discussion.md#q-005-bl-182-記録のなかった断続的な失敗の扱い) | BL-182 (記録のなかった断続的な失敗 4 件) の扱い | 解決済み | Q-004 | LADR-001 |
| [Q-006](261211-backlog-iteration8-discussion.md#q-006-bl-183-psscriptanalyzer-の取得の失敗の扱い) | BL-183 (PSScriptAnalyzer の取得の失敗) の扱い | 解決済み | Q-005 | LADR-001 |
| [Q-007](261211-backlog-iteration8-discussion.md#q-007-m-03-を-test-bed-で確かめるか) | M-03 を test-bed で確かめるか (BL-180) | 解決済み | Q-003 | LADR-001 |
| [Q-008](261211-backlog-iteration8-discussion.md#q-008-macos-の未検証の行の扱い) | macOS の未検証の行の扱い (BL-180) | 解決済み | Q-003 | LADR-001 |
| [Q-009](261211-backlog-iteration8-discussion.md#q-009-シンボリック-リンクの転送の既定) | シンボリック リンクの転送の既定 (BL-179) | 解決済み | Q-001、Q-010、Q-013 | LADR-002 |
| [Q-010](261211-backlog-iteration8-discussion.md#q-010-シンボリック-リンクをリンクとして作るかリンク先の内容を送るか) | リンクとして作るかリンク先の内容を送るか (BL-179) | 解決済み | Q-009、Q-011 | LADR-002 |
| [Q-011](261211-backlog-iteration8-discussion.md#q-011-転送の範囲の外を指すシンボリック-リンクの扱い) | 転送の範囲の外を指すリンクの扱い (BL-179) | 解決済み | Q-010 | LADR-002 |
| [Q-012](261211-backlog-iteration8-discussion.md#q-012-windows-でシンボリック-リンクを作れない場合の扱い) | Windows でリンクを作れない場合の扱い (BL-179) | 解決済み | Q-009 | LADR-002 |
| [Q-013](261211-backlog-iteration8-discussion.md#q-013-取得の側でシンボリック-リンクの一覧を得る手段) | 取得の側でリンクの一覧を得る手段 (BL-179) | 解決済み | Q-009 | LADR-002 |
| [Q-014](261211-backlog-iteration8-discussion.md#q-014-削除を行う条件) | 削除を行う条件 (BL-179) | 解決済み | Q-002、Q-015〜Q-017 | LADR-003 |
| [Q-015](261211-backlog-iteration8-discussion.md#q-015-除外に当たる転送先のファイルの削除) | 除外に当たる転送先のファイルの削除 (BL-179) | 解決済み | Q-014 | LADR-003 |
| [Q-016](261211-backlog-iteration8-discussion.md#q-016-転送の失敗があった場合の削除) | 転送の失敗があった場合の削除 (BL-179) | 解決済み | Q-014 | LADR-003 |
| [Q-017](261211-backlog-iteration8-discussion.md#q-017-dry_run-での削除の対象の示し方) | `dry_run` での削除の対象の示し方 (BL-179) | 解決済み | Q-014 | LADR-003 |
| [Q-018](261211-backlog-iteration8-discussion.md#q-018-bl-181-の再調査の規模) | BL-181 の再調査の規模 | 解決済み | Q-004、Q-005 | LADR-004 |
| [Q-019](261211-backlog-iteration8-discussion.md#q-019-psscriptanalyzer-の取得の再試行の間隔) | PSScriptAnalyzer の取得の再試行の間隔 (BL-183) | 解決済み | Q-006、Q-022 | LADR-004 |
| [Q-020](261211-backlog-iteration8-discussion.md#q-020-リリースの有無) | リリースの有無 | 解決済み | Q-001、Q-002、Q-005 | LADR-004 |
| [Q-021](261211-backlog-iteration8-discussion.md#q-021-転送先に同じ名前の項目がある場合のシンボリック-リンクの扱い) | 転送先に同じ名前の項目がある場合のリンクの扱い (BL-179) | 解決済み | Q-009 | LADR-002 |
| [Q-022](261211-backlog-iteration8-discussion.md#q-022-psscriptanalyzer-の取得の再試行の回数) | PSScriptAnalyzer の取得の再試行の回数 (BL-183) | 解決済み | Q-006、Q-019 | LADR-004 |
| [Q-023](261211-backlog-iteration8-discussion.md#q-023-送信の側でシンボリック-リンクを接続先に作る手段) | 送信の側でリンクを接続先に作る手段 (BL-179) | 解決済み | Q-009、Q-010、Q-021 | LADR-002、LADR-003 |
| [Q-024](261211-backlog-iteration8-discussion.md#q-024-シンボリック-リンクの転送の結果の示し方) | リンクの転送の結果の示し方 (BL-179) | 解決済み | Q-017、Q-021 | LADR-002、LADR-003 |
| [Q-025](261211-backlog-iteration8-discussion.md#q-025-削除を指定する引数の名前) | 削除を指定する引数の名前 (BL-179) | 解決済み | Q-014、Q-017 | LADR-002、LADR-003 |
| [Q-026](261211-backlog-iteration8-discussion.md#q-026-bl-181-の再調査で再現しなかった場合の扱い) | BL-181 の再調査で再現しなかった場合の扱い | 解決済み | Q-004、Q-018 | LADR-004 |
| [Q-027](261211-backlog-iteration8-discussion.md#q-027-bl-181-のもう-1-回の調査の規模) | BL-181 のもう 1 回の調査の規模 | 解決済み | Q-026 | LADR-004 |
| [Q-028](261211-backlog-iteration8-discussion.md#q-028-agents-ウィンドウから接続する場合の-ssh-の設定を文書に書くか) | Agents ウィンドウから接続する場合の SSH の設定を文書に書くか | 解決済み | なし | 最終仕様 7.5 節 (PR-09) |
| [Q-029](261211-backlog-iteration8-discussion.md#q-029-pr-08-job_read-の待ちが端末制御シーケンスだけで戻ることの直し方) | PR-08 `job_read` の待ちが端末制御シーケンスだけで戻ることの直し方 | 解決済み | なし | PR-08 |
| [Q-030](261211-backlog-iteration8-discussion.md#q-030-bl-185-windows-のジャンクションと書き込みの許可規則の扱い) | BL-185 Windows のジャンクションと書き込みの許可規則の扱い | 解決済み | なし | LADR-001、PR-11 |
| [Q-031](261211-backlog-iteration8-discussion.md#q-031-m-03-で-vs-code-が管理者として動き更新が無効になる場合の進め方) | M-03 で VS Code が管理者として動き、更新が無効になる場合の進め方 | 解決済み | なし | OPS-02 |
| [Q-032](261211-backlog-iteration8-discussion.md#q-032-m-02-の版のずれの警告をこの案件で確かめる方法) | M-02 の版のずれの警告をこの案件で確かめる方法 | 解決済み | なし | LADR-001、最終仕様 7.6 節 (OPS-03) (BL-186) |
| [Q-033](261211-backlog-iteration8-discussion.md#q-033-session-stop-がセッションのプロセスの終了を待たないことの直し方) | `session stop` がセッションのプロセスの終了を待たないことの直し方 | 解決済み | なし | LADR-001、最終仕様 6.5 節 (PR-13) (BL-187) |
| [Q-034](261211-backlog-iteration8-discussion.md#q-034-pr-03-大文字と小文字だけが違う名前の削除) | PR-03 大文字と小文字だけが違う名前の削除 | 解決済み | なし | LADR-003、PR-03 |
| [Q-035](261211-backlog-iteration8-discussion.md#q-035-pr-03-接続先の-fs_manifest-が数えない特殊なファイル) | PR-03 接続先の `fs_manifest` が数えない特殊なファイル | 解決済み | なし | LADR-003、PR-03 |
| [Q-036](261211-backlog-iteration8-discussion.md#q-036-pr-03-接続先の許可の外を指すリンクの削除-transfer_push) | PR-03 接続先の許可の外を指すリンクの削除 (`transfer_push`) | 解決済み | なし | LADR-001、LADR-003、PR-03 |
| [Q-037](261211-backlog-iteration8-discussion.md#q-037-pr-03-500-件の省略で削除しない理由と削除の行が消えること) | PR-03 500 件の省略で、削除しない理由と削除の行が消えること | 解決済み | なし | LADR-003、PR-03 |
| [Q-038](261211-backlog-iteration8-discussion.md#q-038-pr-10-namelog1-が開かれている場合の置き換え) | PR-10 `NAME.log.1` が開かれている場合の置き換え | 解決済み | なし | PR-10 |
| [Q-039](261211-backlog-iteration8-discussion.md#q-039-pr-13-stop-を呼ぶプロセス自身がセッションの場合) | PR-13 `stop` を呼ぶプロセス自身がセッションの場合 | 解決済み | なし | PR-13 |
| [Q-040](261211-backlog-iteration8-discussion.md#q-040-killtree-の一覧の取得と開く間の-pid-の再利用) | `KillTree` の、一覧の取得と開く間の PID の再利用 | 解決済み | なし | LADR-001、最終仕様 6.7 節 (PR-14) |
| [Q-041](261211-backlog-iteration8-discussion.md#q-041-pr-14-pid-の再利用を作り込むテストの試行の上限) | PR-14 PID の再利用を作り込むテストの試行の上限 | 解決済み | Q-040 | PR-14 |
| [Q-042](261211-backlog-iteration8-discussion.md#q-042-pr-14-親の-pid-が再利用される場合) | PR-14 親の PID が再利用される場合 | 解決済み | Q-040 | PR-14 |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: [261211-backlog-iteration8-design.md](261211-backlog-iteration8-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 版 3 (Q-001〜Q-025 がすべて解決済み。自動で通過)

最終仕様 (design.md) の合意版 (第 2 ゲート): コミット `a3610b9` の版 (2026-12-12 07:42 JST に承認)

更新予定の成果物: `internal/tools` (`fs_symlink`、`fs_manifest`)、`internal/wire`、`internal/bridge` (転送)、`internal/tools/help/`、`.github/workflows/ci.yml`、BL-182 の結果によるテストと実装、`docs/*/tools.md`、`docs/*/client.md`、`docs/*/vscode-remote-ssh.md`、リリース

受入条件: 最終仕様の各章の「受入条件」

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-11 17:18 | 案件の開始 | ユーザーの指示「全項目を母体に、新規イテレーションを開始して」を受領 ([LADR-001](261211-backlog-iteration8-lightadr.md#ladr-001-残課題の扱いの決め方))。`main` の `4106a5f` からブランチ `docs/it8-start` を作成 |
| 2026-12-11 17:21 | CI の失敗の記録の調査 | 直近 400 回の実行のうち、失敗 38 回のログを調べ、記録のない断続的な失敗 4 件 (BL-182) と、PSScriptAnalyzer の取得の失敗 1 件 (BL-183) を見つけた |
| 2026-12-11 17:37 | BL-182 の手元での繰り返し (負荷なし) | 4 件とも再現せず (棚卸しの表) |
| 2026-12-11 17:37 | 全体管理文書と検討用 Markdown の作成 | Q-001〜Q-006 を作成 (版 1)。簡易 ADR の LADR-001、この案件の残課題一覧 (BL-182、BL-183) を作成。対策元の 3 件の状態を「検討中」にし、継続案件を下流文書に追記。ユーザーの回答待ち |
| 2026-12-11 18:23 | 版 1 の回答の受領 | Tetsuo Honda が検討用 Markdown を保存。Q-001 A、Q-002 A、Q-003 B (補足あり)、Q-004 A (補足あり)、Q-005 A (補足あり)、Q-006 A (補足あり) |
| 2026-12-11 18:27 | 版 2 の作成 | SSH で、test-bed に VS Code が入っていないことを確認 (Q-007 の事実)。版 1 の回答を記録し、Q-003 を未解決にした。Q-007〜Q-022 を追加。簡易 ADR の LADR-001、対策元の残課題一覧、この案件の残課題一覧を更新。ユーザーの回答待ち |
| 2026-12-12 07:26 | 版 2 の回答の受領 | Tetsuo Honda が検討用 Markdown を保存。Q-007〜Q-022 はすべて A (推奨)。Q-012 に補足「Windows そのものの制限は承知している。知らないユーザー向けにドキュメントには明記すること。」 |
| 2026-12-12 07:30 | 版 3 の作成 | 版 2 の回答を記録し、Q-003 を解決済みにした。簡易 ADR の LADR-001 を更新し、LADR-002〜LADR-004 を作成。BL-180 の先送りの 3 項目を BL-184 に転記。最終仕様の作成の前にコードを確かめ、接続先に任意のリンクを作るツールがないことなどから、Q-023〜Q-025 を追加。ユーザーの回答待ち |
| 2026-12-12 07:31 | 版 3 の回答の受領 | Tetsuo Honda が検討用 Markdown を保存。Q-023〜Q-025 はすべて A (推奨)。対話で「ここからの作業は codex を優先使用すること。」 |
| 2026-12-12 07:36 | 第 1 ゲートの自動の通過、最終仕様の作成、第 2 ゲートの依頼 | 版 3 の回答を記録し、簡易 ADR の LADR-002 と LADR-003 を更新。すべての Q が解決済みのため第 1 ゲートを通過。最終仕様を作成 (実装と調査は codex を優先)。ユーザーの承認待ち |
| 2026-12-12 07:38 | codex の利用基準の決定 | ユーザーの指示「codex の利用基準をインターネットの評価から決めて」を受け、公開の評価を調べて、最終仕様の 1.1 節に「codex の利用基準」を加えた (設計の選択 11)。第 2 ゲートの承認待ち |
| 2026-12-12 07:40 | codex のモデルの決定 | ユーザーの指示「モデルも決めて GPT-6.3 astra が利用できる」を受け、`gpt-6.3-astra` の公開の評価を調べ、手元の codex で応答を確認。最終仕様 1.1 節の利用基準を、難の作業は `gpt-6.3-astra`、中の作業は `gpt-6.2-sol` に改めた。第 2 ゲートの承認待ち |
| 2026-12-12 07:42 | 第 2 ゲートの承認 | Tetsuo Honda が対話で「承認」。作業を開始: PR-01、PR-04、BL-182 の Linux の 3 件の調査、M-02 の条件の調査を codex に委譲し、INV-01 をまとめ役が準備 |
| 2026-12-12 07:45 | 委譲と INV-01 の開始 | codex を 4 つ起動 (PR-01: `gpt-6.3-astra` high、PR-04: `gpt-6.2-sol` medium、BL-182 の調査: `gpt-6.3-astra` xhigh、M-02 の条件の調査: `gpt-6.2-sol` medium。ユーザーの事前承認「codex 依頼時に安全制限の解除が必要な場合は、これを事前承認します。」により、安全制限を解除して実行)。INV-01 の下書きの PR #242 を作成 |
| 2026-12-12 07:48 | PR-04 の作成、M-02 の条件の調査の完了 | PR-04: codex の実装 (手元の pwsh 7.4.2 の置き換えで、3 回の試行と、1 回の失敗の後の成功を確認) のうち、3 回目の失敗の後にも 10 秒待つ点をまとめ役が直し、PR #243 を作成。M-02: VS Code 1.150.0 のソース (`src/vs/platform/agentHost/node/sshRemoteAgentHostService.ts` など) から、Agents ウィンドウで SSH の接続先に接続し、エージェントの実行を「Run in the Background」にすると、接続先に `code-<COMMIT> ... agent host` の supervisor が起動すると分かった (既定で有効な `chat.remoteAgentHostsEnabled`)。前の確認 (1.149.0) では、通常の Remote - SSH のエディターの経路だけを使っていた。手順は最終仕様 7.3 節の「条件を作る操作」として使う。ユーザーの操作の時間の連絡待ち |
| 2026-12-12 07:50 | INV-01 の結果、Q-026 と Q-027 の追加 | run 48891751885: `TestConPTY` は 4 ジョブ × 50 回で失敗 0 回、裏の `go test -v` は計 8 周ですべて成功。前回 (run 48699765642) も計 8 周で、1 周が失敗していた。最終仕様第 5 章の判定表により、扱いを Q-026 と Q-027 で確認する。ユーザーの回答待ち |
| 2026-12-12 07:51 | Q-026 と Q-027 の回答の受領 | Tetsuo Honda が検討用 Markdown を保存。どちらも A (推奨)。簡易 ADR の LADR-004 を更新 |
| 2026-12-12 07:54 | PR-01 の作成 | codex (`gpt-6.3-astra`) の実装 (`fs_symlink`、`fs_manifest` の `links`、日英の文書、help) をレビューし、指摘なし。手元の `go vet ./...` と関係するパッケージの `go test`、`make check-encoding check-modes` の成功を確かめて PR #244 を作成。最終仕様 2.2 節の `--deny-path` は、このリポジトリにない (書き込みの許可規則は `fs_write` と同じものを適用) |
| 2026-12-12 07:54 | INV-01 の 2 回目の開始 | PR #242 に、裏の `go test -v` を各ジョブ 20 周まわし、その間 `TestConPTY` と `TestSessionEnvExecAndJobs` (各ジョブ 50 回まで) を繰り返す変更を積み、run 48893153729 を開始 |
| 2026-12-12 07:55 | OPS-02 の開始 | ユーザーの指示「test-bed-admin に依頼して」。まとめ役からの SSH (`test-bed`、172.31.59.141、ホストの中継経由) は接続の時間切れで失敗したため、8.4 節の読み取りだけの確認 (VS Code の有無、`update.code.visualstudio.com` への接続、sshd の状態と IP アドレス) を `test-bed-admin` に依頼 |
| 2026-12-12 07:55 | OPS-02 の読み取りだけの確認 (8.4 節) | `test-bed-admin` の報告: 利用者 `desktop-7ol5r8o\test-bed`、Windows 10.0.26300.0 (26H2)。VS Code はない (2 つのインストール先とアンインストールの登録のどれにもない。`Code` のプロセスは 0)。`https://update.code.visualstudio.com/1.149.0/win32-x64-user/stable` への HEAD は 200。sshd は Running (Automatic)。IPv4 アドレスは 172.29.99.152 に変わっていた。まとめ役は、`ssh -o HostName=172.29.99.152 -o HostKeyAlias=172.31.59.141 test-bed` で接続でき (前のアドレスで記録したホスト鍵と一致)、SSH の設定は変えていない。チェックポイント `before-it8-m03` の作成を `back-sub-win` に依頼 |
| 2026-12-12 07:58 | PR-04 のマージ | PR #243: CI の全 14 ジョブ成功 (`skills-windows` で PSScriptAnalyzer 1.25.0 を 1 回目で取得)。マージ (`main` の `f9a5a8d`) |
| 2026-12-12 07:58 | BL-182 の Linux の 3 件の調査の結果 | codex (`gpt-6.3-astra` xhigh) の調査を確認し、[検証記録](261211-backlog-iteration8-validation.md) に移した。channel (PR-05) と forward (PR-07) は同じ実装の問題 (`Abort` が終了フレームを確保する前に `stop` を呼び、逆方向の通常の `Close` が先に終了フレームを送る)。forward は負荷のみで 975 回中 1 回再現。server の起動時の操作ログ (PR-06) は、日付の変わり目で記録が翌日のファイルに入り、テストが前日の空のファイルを読むテストの問題。修正は、文書どおりの動作 (リセットの伝達と `connection reset` の理由) に戻すもので、利用者に見える仕様は変えないため、Q を追加せずに進める (最終仕様 6.2 節)。PR-05 (PR-07 をまとめる) と PR-06 を codex に委譲 |
| 2026-12-12 07:58 | OPS-02 のチェックポイントと、インストールの拒否 | `back-sub-win` がユーザーの確認の後に `before-it8-m03` を作成 (2026-12-12 07:56:51。既存の 4 つは変わらず、test-bed は再起動していない)。`test-bed-admin` は、VS Code 1.149.0 のインストーラーを取得 (SHA-256 `1FCC038F…22BCA`、Authenticode は Microsoft Corporation で有効) したが、インストーラーの実行は、そのセッションの権限の設定 (自動モードの判定) に拒否された。test-bed の変更は、一時フォルダーのインストーラーだけ。まとめ役は、ほかのセッションで代わりに実行しない。ユーザーの判断待ち |
| 2026-12-12 08:02 | OPS-01 の接続先の用意 | ユーザーの指示「今からできるので、コンテナーを用意して」。WSL の Podman で `localhost/m-ol9` (Oracle Linux 9.8) のコンテナー `m02` を `sleep infinity` で起動 (システムの sshd は動かさない)。`make build` のバイナリ (v20261211.2.0-37-g386120c) を置き、`backscratcher session start --session m02` (`podman exec -i -u bstest`、`--permit-forward-local`) で接続。VS Code スキルの手順で、手元の VS Code 1.150.0 (コミット `c1c08d4b…`) のサーバーと CLI を `fetch.sh` で取得して配置 (`place.sh`)、Windows で `ssh-key.ps1` の鍵 (`backscratcher-vscode-m02`) を作って登録、`start.sh` の内側の sshd と、`127.0.0.1:42222` のローカル転送を開いた。Windows から鍵での SSH のログインを確認 |
| 2026-12-12 08:21 | PR-01、PR-06 のマージ、PR-05、PR-02 | PR #244 (PR-01) と PR #245 (PR-06) を、CI の全 14 ジョブの成功の後にマージ。PR-05 の codex の実装 (終了フレームの取得を `stop()` の前に移す。回帰テストつき) をレビューし、PR #246 を作成。PR-02 を codex (`gpt-6.3-astra`、high) に依頼 |
| 2026-12-12 08:21 | OPS-01 の接続の失敗 | Agents ウィンドウの接続が `getaddrinfo ENOTFOUND backscratcher-vscode-m02`。VS Code 1.150.0 の `sharedProcessMain.js` は、一覧を `%USERPROFILE%\.ssh\config` から作り、解決を PATH の `ssh` の `ssh -G` で行う (`remote.SSH.path` は使わない)。この機械の PATH の先頭は Git for Windows の `ssh.exe` (OpenSSH 10.6) で、`HOME` が `C:\ProgramData\tetsuo\devbin-win\data` のため設定を読まない。その `ssh -G` の出力 (既定の鍵の一覧) と VS Code のログが一致。直し方 (Git の `ssh` の HOME に設定を作る、または PATH の順を変える) をユーザーに提示 |
| 2026-12-12 08:24 | OPS-01 の確認 | ユーザーが Git の `ssh` の `HOME` の設定の `UserKnownHostsFile` を絶対パスにして、Agents ウィンドウから接続。接続先で supervisor `backscratcher-cli/code-c1c08d4b… --cli-data-dir … agent host --port 0 …` (pid 837、init の子、独自のプロセス グループ) が起動し、その下にサーバー、agent host (`--type=agentHost`)、`copilot-runtime`。4 つとも `BACKSCRATCHER_VSCODE_SKILL=1`。`status.sh` は `agent host supervisor: code-c1c08d4b… (pid 837) runs: c1c08d4b…`、`running server: Stable-c1c08d4b…`、警告なし、終了コード 0。版のずれの状態は作れないため未確認。Agents ウィンドウの SSH の設定の条件の文書化を Q-028 で確認 |
| 2026-12-12 08:26 | OPS-01 の後片付け | ユーザーが Agents ウィンドウの接続を切った。`cleanup.sh` を実行 (出力は取り損ねた)、転送と `start.sh` のジョブを止め、セッション `m02` を終了し、コンテナー `m02` を削除 (`podman rm -f`)。ポート 42222 の待ち受けがないことを確認。Windows の設定と鍵の削除はユーザーに依頼 |
| 2026-12-12 08:29 | PR-02 の引き継ぎ | codex が最終の確認の途中で利用の上限 (「try again at 12:16 PM」) に達して終了。作業ツリーの変更 (`transfer_links.go`、テスト、`client.md`、help) を Claude がレビューし、`go vet ./...`、`GOOS=windows go vet ./...`、`go test ./...`、`check-encoding`、`check-modes` を確認して PR #247 を作成。codex の上限が戻るまで、残りの実装 (PR-03 など) は Claude が行う |
| 2026-12-12 08:28 | Q-028 の回答の受領 | Tetsuo Honda が検討用 Markdown を保存。A (推奨)。補足: 固有のパスを書かず、`ssh.exe` が複数ある場合は PATH と設定ファイルの関係を確かめる旨を書く。最終仕様 7.5 節に反映 |
| 2026-12-12 08:32 | INV-01 の 2 回目の結果 | run 48893153729 の 4 ジョブがすべて失敗 (終了コード 1)。`TestConPTY` は 756、749、772、753 回 (計 3030 回) で失敗 0 回。`TestSessionEnvExecAndJobs` は各ジョブ 50 回 (計 200 回) で 4、0、1、1 回失敗 (計 6 回)。どれも `session_env_test.go:75: job_start pty=true output = ""`。裏の `go test -v` は各ジョブ 20 周 (計 80 周) で 1、1、0、2 周が失敗 (計 4 周)。4 周とも `internal/server` の `TestSessionEnvExecAndJobs` が同じ出力で失敗し、shard 3 の 1 周では `internal/session` の `TestSessionLogsAndPrevious` も `logs_test.go:177: logs --previous: code=1 equal=false stderr="backscratcher: no previous log of session \"log1\"\n"` で失敗。判定: BL-181 は BL-182 にまとめて閉じ、`TestSessionLogsAndPrevious` を PR-10 として第 6 章の調査に加える |
| 2026-12-12 08:32 | PR-08 の筋道 | codex の上限のため Claude が調査。`waitForOutput` は `wait_sec` だけの場合、1 バイトでも出力が増えると戻り、`pty` のジョブは戻す前に制御シーケンスを取り除く。手元の Linux で、制御シーケンスの後に 1 秒おいて値を出すジョブを `wait_sec: 10` で読むと、2 回とも `output` が空、`running` が `true`。Windows の ConPTY が先に出す設定のシーケンスが原因と推測 (Windows では未確認)。利用者に見える動作が変わる直し方を含むため、Q-029 で確認 |
| 2026-12-12 08:36 | Q-029 の回答の受領 | Tetsuo Honda が検討用 Markdown を保存。A (推奨)。対話で「直して」 |
| 2026-12-12 08:41 | PR-08 の修正、PR-02 の CI の失敗、BL-185 | PR-08: `waitForOutput` が `pty` のジョブ (`raw` でない、`screen` でない) の `wait_sec` だけの待ちと `idle_ms` の待ちを、整形後のテキストの変化で判断するように修正。回帰テスト `TestJobReadPTYWaitIgnoresControlSequences` は修正前に失敗 (0.4 ms と 300 ms で空の出力)、修正後に成功。PR #248 を作成。PR #242 に修正を入れ、`main` を取り込んで (ci.yml の衝突は調査用の側を採用) 再実行。PR-02: `TestPullUntrustedLinks` が `windows-latest` で失敗 (`escape/link` が `sent`、許可の外の `link` が作られた)。テストの `escape` は `mklink /J` のジャンクションで、`internal/policy` の `resolveExisting` がたどらないため。テストをシンボリック リンクに直して push。許可の検査がジャンクションをたどらない問題を BL-185 として記録し、扱いを Q-030 で確認 |
| 2026-12-12 08:42 | Q-030 の回答の受領 | 対話で「A で進めて」。ユーザーの指示「回答の代行記入もしておいてください」により、検討用 Markdown にエージェントが代行記入 |
| 2026-12-12 08:45 | PR-11 (BL-185) | `internal/policy` の `resolveExisting` が、Windows では既存部分を `GetFinalPathNameByHandle` で解決し (シンボリック リンクとジャンクション)、リンク先のないジャンクションも `os.Readlink` でたどるように修正。テスト `junction_test.go` を、クロス コンパイルしたテストの実行ファイルで手元の Windows 11 で実行: 修正前は、ジャンクション経由の許可の外の書き込みと読み取りが検査を通って失敗、修正後は `internal/policy` 全体が成功。読み取りの検査 (`--allow-read-path` など) も同じく迂回できていた。`reference.md` (ja/en) を更新。PR #249 を作成 |
| 2026-12-12 09:03 | PR-02、PR-11 のマージ、PR-03、M-03 の停止 | PR #247 (PR-02) と PR #249 (PR-11) を CI の全ジョブの成功の後にマージ。PR-03 (`delete`) を Claude が実装し PR #250 を作成。`test-bed-admin` の報告: D1 (インストーラーの SHA256 は前と同じ、Authenticode 有効、終了コード 0、`code --version` は 1.149.0 / `fd90a6de…` / x64) と D2 (08:47:34 に起動。初回のサインインの画面は開いたまま、サインインなし) は完了。D3 は、`main.log` に `update#setState disabled` と `updates are disabled due to running as Admin in user setup` だけ (09:00:41 時点)。`%TEMP%\vscode-stable-user-x64` なし。セッションの権限 (High Mandatory Level) を `Code.exe` が受け継いだため。8.5 節の 3 により作業を止め、Q-031 を追加 |
| 2026-12-12 09:03 | M-03 の `test-bed-admin` の提案 | `test-bed-admin` が、一時的な予定のタスク (`Interactive`、`Limited`) で VS Code を管理者でない権限で起動する案を送ってきた (そちらのユーザーは承認済み)。最終仕様 8.2 節の許された変更の外のため、Q-031 の選択肢 B に加え、ユーザーの回答まで待つよう `test-bed-admin` に返信 |
| 2026-12-12 09:04 | Q-031 の回答の受領 | 対話で「A でよい。」。検討用 Markdown に代行記入。`test-bed-admin` に A を依頼 |
| 2026-12-12 09:05 | M-03 の起動し直し (Q-031 の A) | `test-bed-admin` の報告: 管理者の権限の VS Code を `CloseMainWindow` で閉じ (09:04:53 に `Code` のプロセス 0、強制終了なし)、09:05:04 に `explorer.exe "%LOCALAPPDATA%\Programs\Microsoft VS Code\Code.exe"` で起動。主の `Code.exe` (親はデスクトップの Explorer) と utility は Medium、gpu-process は Low、renderer は Untrusted。新しい `main.log` の更新の行は `update#setState idle` だけで、管理者のための無効の行はない。予定のタスク (B) は作っていない。D3 を 2 分ごとに 09:35 まで |
| 2026-12-12 09:06 | レビューの補助の推論の度合いの変更 | ユーザーの指示「レビュー補助であれば 6.3 astra の medium で充分では」。PR-03 のレビューの補助を `gpt-6.3-astra` の `medium` に変更し、最終仕様 1.1 節の表を更新。点検は、テストの通った差分の見落としを探す作業で、共有の codex の利用枠も節約できるため、同意 |
| 2026-12-12 09:07 | M-03 の D3 の完了 | `test-bed-admin` の報告: `main.log` で 09:05:06 `idle`、09:05:36 `checking for updates`、`downloading`、09:05:46 `downloaded`、09:06:33 `ready`。`%TEMP%\vscode-stable-user-x64` に `CodeSetup-stable-c1c08d4b….exe` (260070464 バイト)、`.flag`、`update-metadata.json`。更新の通知は押していない。D4 (設定を記録してから `update.mode` を `none` にし、すべてのウィンドウを閉じて、終了の間のログと `Code.exe` の版を記録) を依頼 |
| 2026-12-12 09:08 | M-03 の D4 の完了 | `test-bed-admin` の報告: `settings.json` は変更前になかった。09:07:47 に `{"update.mode": "none"}` で作成 (UTF-8、BOM なし)。動いている VS Code が直ちに `update#setState cancelling`、`updates are disabled by user preference`、`update#setState disabled` を出した (ウィンドウを閉じる前に、適用の待ちが取り消された)。09:07:53 に通常の操作で閉じ、09:07:55 に `Code` のプロセス 0、インストーラーのプロセスもなし。終了の間の `update#` の行はない。`%TEMP%\vscode-stable-user-x64` の `.flag` が消え、`.exe` と `update-metadata.json` は残った。`Code.exe` は 1.149.0。まとめ役が SSH で 09:08:11 に、`Code` のプロセス 0、`Code.exe` 1.149.0、`settings.json` の中身を確認 (8.5 節の 4 の S)。D5 と D6 を依頼 |
| 2026-12-12 09:16 | PR-08 の修正の後の繰り返しと、PR-08 のマージ | run 48899859433 (PR #242 に PR-08 の修正を入れ、`main` を取り込んだもの): `TestConPTY` 772、775、772、763 回 (計 3082 回) で失敗 0 回。`TestSessionEnvExecAndJobs` 計 200 回で失敗 0 回 (修正前は 6 回)。裏の `go test -v` 計 80 周のうち 1 周 (shard 3 の 5 周目) が失敗し、テストは `internal/proc` の `TestSignalGroupTerminatesDescendants` (`descendants [728 856] still running`)。`TestSessionLogsAndPrevious` は失敗せず。6.4 節の受入条件 (同じ規模で失敗しない、CI の全ジョブの成功) を満たしたため PR #248 をマージ (`844ba64`)。`TestSignalGroupTerminatesDescendants` を PR-12 として調査に加える |
| 2026-12-12 09:19 | PR-10、PR-12 の調査の委譲 | ユーザーの指示「PR-10 と PR-12 の調査は、kiro-cli に与えて」。kiro-cli (`--no-interactive --trust-all-tools --model claude-opus-5.5`。競合の調査のため最上位のモデル) に、それぞれ別の作業ツリー (`main` の切り離し) で依頼。範囲はコードの読み取りと繰り返しの実行まで (最終仕様 6.2 節)。Windows の繰り返しは、クロス コンパイルしたテストの実行ファイルを手元の Windows で 200 回、30 分まで。修正はしない |
| 2026-12-12 09:20 | M-03 の D5、D6 の結果 | `test-bed-admin` の報告。D5: 09:08:23 に Explorer を通して起動 (Medium)。`code --version` は 1.149.0 / `fd90a6de…`、`Code.exe` も 1.149.0。`main.log` は `updates are disabled by user preference`、`disabled`。取得済みの `c1c08d4b…` のインストーラーと `update-metadata.json` は残り、`.flag` はない。09:08:46 に閉じ、インストーラーは動かず版は 1.149.0 のまま。D6 (対照): 09:08:51 に `settings.json` を削除 (変更前の状態) して起動。09:09:22 `checking`、09:09:36 `downloaded`、09:10:23 `ready`。取得されたのは 1.149.1 (`b26542a0…`、`VSCodeUserSetup-x64-1.149.1.exe`) で、D3 の `c1c08d4b…` (1.150.0) と違う版。09:11:20 に閉じ (終了の間に `update#` の行なし。インストーラーのプロセスは 0.5 秒ごとの観察では見えなかった)、09:19:22 までに `Code.exe` が 1.149.1 に。09:19:30 に起動し `code --version` は 1.149.1 / `b26542a0…`。09:19:47 に閉じた。判定: 8.6 節の 1 行目 (D5 で版が変わらず、D6 で版が上がる) |
| 2026-12-12 09:20 | M-03 のインストーラーのログ (補足) | `test-bed-admin` の報告 (変更なし)。Inno Setup のログ `%TEMP%\Setup Log 2026-12-12 #001.txt` (`c1c08d4b…`): 09:06:32 から「Checking whether application is still running...」で待ち、09:07:47.519 に「Cancel file detected, aborting background update.」(`update.mode` を `none` にした時刻)。`#002.txt` (`b26542a0…`、D6): 09:09:40 に開始 (Inno Setup 6.4.1、RunAsInvoker、`/update=<.flag> /cancel=<cancel.flag> /nocloseapplications` など)、09:10:22 に新しい版を `%LOCALAPPDATA%\Programs\Microsoft VS Code\b26542a094` へ置き、アプリケーションの終了を待って 09:11:21 に `inno_updater` を起動、09:11:22 に完了。更新の後に VS Code は自分では起動しておらず、09:08:51 の後の起動は 09:19:30 の D6 の 7 だけ (ログのフォルダーによる)。取得済みの更新は、取得の直後から裏のインストーラーが終了を待っており、`update.mode` の変更で取り消しの印のファイルが置かれて中止される |
| 2026-12-12 09:30 | PR-10、PR-12 の調査の結果と、手元の Windows のダイアログ | kiro-cli の報告を検証記録に移した。PR-10: 自然には 170 回で再現せず、子の終了を 500 ms 遅らせる注入で 10 回中 10 回、CI と同じ失敗。原因は、ログを `FILE_SHARE_DELETE` なしで開くため、`stop` の後もプロセスが開いている間は名前を変えられず、失敗が捨てられて前のログが消えること (`internal/session/cmd.go:238`、`:262`)。判定は「筋道が確か」で、実装の問題。修正案は、Windows でログを `FILE_SHARE_DELETE` 付きで開く。PR-12: 負荷の下 150 回で再現せず、注入で 2 つの筋道 (親の番号の再利用、`alive` の番号の再利用) を再現。判定は「筋道が確か」で、テストの問題。修正案は、子をハンドルで持ち、作成時刻で絞る。ユーザーが手元の Windows で「'\\' が見つかりません」のダイアログを見た件は、kiro-cli に確認した。PR-12 の診断用テストの最初の版が `cmd.exe /d /c start "" /b ping ...` を Go の `exec.Command` で渡し、引用符が `\"\"` に変わって `start` が `\\` を開こうとしたためと推測 (確認はしていない)。また、kiro-cli は Windows のプロセスを WSL の UNC の作業ディレクトリのまま起動していた |
| 2026-12-12 09:45 | PR-10、PR-12 の修正の委譲と、M-03 の復元の依頼 | kiro-cli に PR-10 (Windows でログを `FILE_SHARE_DELETE` で開く。終了を遅らせるテスト用の仕掛けで回帰テスト) と PR-12 (テストだけ。子をハンドルで持ち作成時刻で絞る) を依頼。Windows では対象のパッケージのテストだけを、手元の作業ディレクトリで動かし、`start` などデスクトップに窓を出すものは使わないよう指定。ユーザーの承認で、`back-sub-win` にチェックポイント `before-it8-m03` の一覧の記録、復元、起動を依頼 (削除はまとめ役の SSH の確認の後) |
| 2026-12-12 09:46 | M-03 のチェックポイントの復元 | `back-sub-win` の報告。復元の前の一覧は 5 件 (`test-bed - (2026/12/07 - 6:42:31)` 系の 2026/12/07 6:42:32、`before-bl134-ssh-setup` 2026/12/08 5:25:33、`before-bl134-verify` 2026/12/08 6:22:15、`before-remaining-backlog-bl051` 2026/12/08 6:56:29、`before-it8-m03` 2026/12/12 7:56:51)。`Restore-VMCheckpoint` は 09:45:26 開始、09:45:36 成功。復元の直後から Running (保存された実行中の状態) のため `Start-VM` は不要。まとめ役の SSH の確認 (09:45:47): 応答あり、LastBootUpTime 2026-12-11 11:14:50、`%LOCALAPPDATA%\Programs\Microsoft VS Code`、`%APPDATA%\Code`、`%TEMP%\vscode-stable-user-x64` はなく、`Code` のプロセスは 0、2026-12-12 の Setup Log もない。`back-sub-win` に `before-it8-m03` だけの名前を指定した削除と、削除後の一覧を依頼 |
| 2026-12-12 09:46 | M-03 のチェックポイントの削除 | `back-sub-win` の報告。`Remove-VMCheckpoint -VMName test-bed -Name before-it8-m03` (名前だけ) を 09:45:58 に開始、09:46:00 に成功。削除後の一覧は 4 件 (`test-bed - (2026/12/07 - 6:42:31)` 系 2026/12/07 6:42:32、`before-bl134-ssh-setup` 2026/12/08 5:25:33、`before-bl134-verify` 2026/12/08 6:22:15、`before-remaining-backlog-bl051` 2026/12/08 6:56:29) で変わらず。test-bed は Running のまま。OPS-02 を完了とし、PR-09 に着手 |
| 2026-12-12 09:47 | PR-09 の作成と、スキルの読み直し | `docs/ja/vscode-remote-ssh.md` と `docs/en/vscode-remote-ssh.md`: supervisor がある状態の検査の行を「検証済」に、版のずれの警告の行 (未検証) を追加。`update.mode` を `none` にしたときの行を「検証済」にし、「VS Code の更新」の手順 2 に、設定を変えた時点で取得済みの更新が取り消されることを追記。Q-028 のとおり「SSH の設定」に Agents ウィンドウの解決の説明を加え、その接続の行 (検証済) を追加。機械に固有のパスは書いていない。PR #251 を作成。ユーザーの指示「agree-before-implement スキルを更新したのでリロードして」によりスキルを読み直し、応答に `🙋ユーザーへの依頼:` を加える |
| 2026-12-12 10:16 | PR-10、PR-12 の修正の受領と PR の作成 | kiro-cli の報告 (09:50、09:52)。PR-10: Windows でログを `FILE_SHARE_DELETE` 付きで開く `createLog`、`openLog` (`internal/session/os_windows.go`。Unix は従来どおり) を `startBackground` と `session logs` で使う。回帰テスト `TestSessionPreviousLogWhileStoppedSessionExits` (テストの実行ファイルだけが読む `BS_SESSION_TEST_EXIT_DELAY` で終了を 2 秒遅らせる) は、手元の Windows で修正前 5 回中 5 回失敗、修正後 10 回中 10 回成功。`stop` が終了まで待つ変更は入れていない。PR-12: テストだけを変更し、子をハンドルで持ち作成時刻で絞って `WaitForSingleObject` で待つ。手元の Windows で 100 回成功、親の番号の再利用を作り込んだテストで旧版が失敗、新版が成功。どちらも `go vet` (Linux、Windows)、`go test ./...`、文字コードの検査が成功。まとめ役が差分を確認し、PR #252 と PR #253 を作成。PR-09 (PR #251) の CI は全 14 ジョブ成功 |
| 2026-12-12 10:22 | Q-032、Q-033 の追加 | ユーザーの指示「この案件で直す方向で Q を準備して」。作業中に見つかった 2 件を残課題一覧に BL-186 (M-02 の版のずれの警告が未検証)、BL-187 (`session stop` がプロセスの終了を待たず、文書とずれる) として追加し、扱いを Q-032 (確かめ方。推奨 A: コンテナーで本物の CLI) と Q-033 (直し方。推奨 A: 実装を直す) で確認 |
| 2026-12-12 10:35 | Q-032、Q-033 の回答の受領 | ファイルでの回答: Q-032 は A (コンテナーで本物の CLI でずれた状態を作る)、Q-033 は A (実装を直し、プロセスの終了まで待つ)。どちらも補足なし。最終仕様に 6.5 節 (PR-13) と 7.6 節 (OPS-03)、作業の順序の行、設計の選択 12、13 を追加。WBS に 4.1.12 (OPS-03) と 4.1.13 (PR-13) を追加 (REL-01 の番号は 4.1.11 のまま) |
| 2026-12-12 10:40 | PR-13 の委譲と OPS-03 の確認 | PR-13: kiro-cli に、最終仕様 6.5 節のとおりの実装と回帰テストを依頼 (ブランチ `fix/bl-187-stop-wait`、PR-10 のブランチから)。OPS-03: WSL の Podman の `localhost/m-ol9` (Oracle Linux 9.8) のコンテナー `m03v` で、利用者 `bstest` に `fetch.sh` で取得した 1.149.0 (`fd90a6de…`) と 1.150.0 (`c1c08d4b…`) を `place.sh` で置いた (手段は `podman cp` と `podman exec`。最終仕様 7.6 節の `backscratcher session` の代わりで、判定に影響しない)。`BACKSCRATCHER_VSCODE_SKILL=1 VSCODE_CLI_INITIAL_AH_VERSION=<1.149.0>` で `backscratcher-cli/code-<1.150.0> --cli-data-dir … agent host --port 0 --server-data-dir … --new-instance --without-connection-token` を起動。ログに `Using initial agent host version override: fd90a6de…`。`curl` の WebSocket の接続で、同じプロセス グループに `Stable-fd90a6de…/server/node` が起動 (印あり)。`status.sh`: `agent host supervisor: code-c1c08d4b… (pid 512) runs: fd90a6de…`、`WARNING: agent host of code-c1c08d4b… runs Stable-fd90a6de…, not its own commit`、終了コード 1 (サーバーが `lru.json` の先頭を 1.149.0 に書き換えていた)。`cleanup.sh` で 0 個にし (終了コード 0)、コンテナーを削除。判定は 7.6 節の表の 1 行目。PR #251 に行を「検証済」として追加 (`599f9f0`) |
| 2026-12-12 10:46 | レビューの補助の kiro-cli への切り替え | ユーザーの指示「codex のレビューの補助を待たずに、kiro-cli で進めてよいです」。PR #250 (PR-03)、#251 (PR-09)、#252 (PR-10)、#253 (PR-12) のレビューの補助を、kiro-cli (`claude-opus-5.5`、読み取りと結果の書き出しだけを許可) に、PR ごとに PR の先頭の切り離しの作業ツリーで並行して依頼。指摘はまとめ役が確かめてから扱う |
| 2026-12-12 10:58 | レビューの補助の結果と Q-034〜Q-040 の追加 | kiro-cli のレビューの補助 (結果は検証記録)。PR-03: 「直してから」。12 件の指摘。PR-09: 「直してから」。6 件。PR-10: 「直してから」。6 件。PR-12: 「マージ可」。3 件。まとめ役が主な指摘をコードで確かめた。PR-10 の 1 件目 (開かれている `NAME.log.1` への置き換え) は、手元の Windows 11 で、`FILE_SHARE_DELETE` 付きで開かれていても `os.Rename` が `Access is denied` になることを確認。仕様の判断が要る 7 件を Q-034〜Q-040 にした。PR-10 と PR-12 の 6.4 節の受入の繰り返し (負荷の下で各 200 回) を、PR #242 に 2 つのブランチを取り込んで実施中 (run 48916049315)。PR-13 の kiro-cli の報告を受領 |
| 2026-12-12 11:00 | Q-034〜Q-040 の回答の受領 | ファイルでの回答: すべて推奨どおり (Q-034 A、Q-035 A、Q-036 C、Q-037 C、Q-038 A、Q-039 A、Q-040 A)。補足なし。最終仕様の 3.4 節を書き換え、3.7 節 (PR-03 のレビューによる変更)、6.5 節の追記、6.6 節 (PR-10)、6.7 節 (PR-14) を追加。残課題に BL-189 (`fs_remove` のリンクの検査) を先送りとして追加、BL-188 を対応中に。WBS に 4.1.14 (PR-14) を追加 |
| 2026-12-12 11:02 | 修正の委譲と PR-09 の修正 | kiro-cli に、PR-03 のレビューの修正 (最終仕様 3.4、3.7 節)、PR-10 の追加の修正 (6.6 節)、PR-14 (6.7 節) を、それぞれの作業ツリーで並行して依頼。PR-09 は、まとめ役がレビューの補助の指摘 6 件を直して push (`5fd2021`) |
| 2026-12-12 11:29 | PR-10、PR-12 の 6.4 節の繰り返しと PR-12 のマージ | run 48916049315 (PR #242 に PR-10 と PR-12 のブランチを取り込み): 4 つの shard で、`TestConPTY` 680、681、660、666 回、`TestSessionLogsAndPrevious` と `TestSessionPreviousLogWhileStoppedSessionExits` の組 計 200 回、`TestSignalGroupTerminatesDescendants` 計 200 回、裏の `go test -v` 計 80 周、すべて失敗 0。PR-12 は 6.4 節の受入条件を満たし、PR #253 をマージ (`01fbe7b`)。PR-10 は、6.6 節の追加の修正の後に、新しいテストを含めて手元の Windows で確かめる |
| 2026-12-12 12:11 | 委譲した修正の受領、PR-09 のマージ、Q-041、Q-042 の追加 | kiro-cli の報告 (11:07〜11:13)。PR-03: 最終仕様 3.4、3.7 節の修正 (名前の畳み込み、`fs_manifest` の `others`、ディレクトリでない項目の下を残す、リンクのルートの走査、理由の行を先頭、省略の順序、テスト 10 件の追加)。省略で `exists` の行も残す (失敗の行のため。Q-037 の趣旨)。転送先の特殊な項目は、削除の対象 (ファイル、ディレクトリ、リンク) でないので残す。`bridge` は接続先の `fs_manifest` の `others` を起動時に要求する (`links` と同じ扱い)。PR-10: 6.6 節の POSIX の意味の置き換え、`OPEN_ALWAYS` と切り詰め、失敗の経路の `openLog`、待ちのコメント。新しいテスト `TestSessionPreviousLogReplacedWhileOpen` は、旧版で失敗、修正版で成功 (手元の Windows)。PR-14: 6.7 節。親の PID を開いたハンドルから読む方法にした (最終仕様の「取り直し」と違うが、子が一覧の後に終わってもその下をたどれるため)。まとめ役が 3 つの作業ツリーで `GOOS=windows go vet` と該当のパッケージの `go test` を確かめ、PR-03 (`baead89`)、PR-10 (`2d5f237`) を push、PR-14 を PR #254 として作成。PR-09 は CI の全 14 ジョブ成功の後にマージ (`62b1f05`)。PR-14 の判断の要る 2 点を Q-041、Q-042 にした |
| 2026-12-12 12:19 | Q-041、Q-042 の回答の受領 | 対話で「041:A, 042:A」。検討用 Markdown に代行記入。最終仕様 6.7 節に追記。kiro-cli に PR-14 の追加の修正 (止めたプロセスのハンドルを `KillTree` が戻るまで保つ) を依頼 |
| 2026-12-12 12:29 | PR-03、PR-10 のマージと PR-13 の作成 | PR #250 (PR-03) と PR #252 (PR-10) は、修正の後の CI の全 14 ジョブ成功の後にマージ (`5766ddf`、`29c524c`)。PR-03 の修正の主な部分 (削除の計画、省略、`fs_manifest` の `others`) はまとめ役が読んで確かめた。PR-13 は、PR-10 の追加の修正との衝突をまとめ役が解消して `main` に付け替え、`GOOS=windows go vet`、`go test ./internal/session ./internal/cli` (Linux)、手元の Windows で `internal/session` を 3 回成功。PR #255 を作成 |
| 2026-12-12 12:43 | PR-13 のマージ | PR #255 は CI の全 14 ジョブ成功。まとめ役が `stop` の差分 (状態から PID を取り、ソケットが閉じた後に同じ期限で終了を待つ。自分の PID と PID なしはソケットだけ) を確かめてマージ (`cd6fa80`) |
| 2026-12-12 13:46 | PR-14 の追加修正の受け取り | kiro-cli の報告 (12:28 に作成。まとめ役の待機処理が自分自身の命令行に一致し、受け取りが遅れた) を受け取った。`KillTree` は終了させたプロセスのハンドルを戻るまで閉じない ([Q-042](261211-backlog-iteration8-discussion.md) の A)。新しいテスト `TestKillTreeHoldsTerminatedHandles` は修正を外すと 5 回とも失敗する。報告にあった既存の不安定 (`TestKillTreeSkipsReusedChildID` が約 1/6 で「forcing the ID reuse」で失敗) は、フックの時点で子がすでに終了していた場合で、まとめ役がテストを直した (ID は空いているので同じく再利用を強制する)。Windows で 40 回 (PASS 33、SKIP 7、失敗 0。子がすでに終了していた回は 2 回)。PR #254 に push (`2703808`)、CI の待ち |
| 2026-12-12 13:57 | PR-14 の rebase | 前回の push では、`main` と衝突していて CI が動かなかった (PR-12 が `childrenOf` を、親より後に作成された子だけを開いて返す形に変え、`alive` を消していた)。`main` に rebase し、PR-14 のテストを新しい `childrenOf` に合わせた (イメージ名で ping と cmd を選び、自分のハンドルはすぐ閉じる)。`alive` はテストに戻した。Windows で `internal/proc` を 20 回: PR-14 のテストは失敗 0 (再利用のテストは PASS 17、SKIP 3)。`TestNoOpShellEnvironmentChanges` の失敗はこの Windows 機で `main` でも起きる既知のもの。強制 push (`f5ab615`)、CI の待ち |
| 2026-12-12 14:06 | PR-14 のマージ、BL の完了 | PR #254 は CI の全 14 ジョブ成功の後にマージ (`main` の `327ac3a`)。BL-182 (PR-05〜08、10、12、13、14)、BL-185 (PR-11)、BL-188 (PR-14) を対応済に。負荷の繰り返し用の draft PR #242 は、マージせずに閉じてブランチを削除。次は REL-01 |
| 2026-12-12 14:21 | REL-01 | `main` の CI 成功 (`327ac3a`) の後、`v20261212.0.0` を作成 (`--target` にコミットの ID を渡すと拒否されたため `main` で作成し、タグが `327ac3a` を指すことを確認)。ノートは英語と日本語 (更新の注意、新機能、変更、修正、テストと CI、文書)。release.yml の run 48935209486 成功。受入条件をすべて満たした |
| 2026-12-12 14:24 | 知見の反映、対策元の更新 | 設計 10 章の表の 10 項目を `main` で確かめた。6 項目は反映済み (`wire.go` のコメント、`tools.md` の Windows の権限と `target`、削除の条件のコメント、`ci.yml` の再試行のコメント、`vscode-remote-ssh.md` の supervisor と `update.mode`)。足りない 4 点を PR #256 で追記。対策元 [261211-backlog-iteration7-backlog.md](261211-backlog-iteration7-backlog.md) の BL-179〜BL-181 を対応済にした (対策元の全件が最終の状態) |
| 2026-12-12 15:08 | 修正後の繰り返し (6.4 節) | draft PR #257 (`main` の `398d0a4` に負荷の CI を加えたもの。マージせず閉じた): run 48936908006 の 4 shard で、`TestConPTY` 528、529、530、536 回、セッションのログと停止のテスト (PR-13 の `TestSessionStopWaitsForExit` を含む) 計 200 回、プロセスの終了のテスト (PR-14 の `TestKillTreeHoldsTerminatedHandles` を含む) 計 200 回、裏の負荷はすべて成功。失敗 0 |
| 2026-12-12 15:08 | 残課題一覧の整理と対策元 | この案件の残課題一覧を再構築し、整理済みにした。対応済の BL-182、BL-183、BL-185〜BL-188 を除き、BL-184 (転記) と BL-189 (先送り) を残した。対策元の iteration7 の記録 5 件は、残課題がすべて対応済のため `past/` へ移し、リンクを直した (`internal/doclinks` は成功)。この案件の記録は、残件があるため `current/` に残す |
| 2026-12-12 15:24 | 第 3 ゲート | 対話で「承認。」。スキルのフローを完了。記録の PR #241 をマージし、一時ファイルを削除する |

## 反映と検証の記録

まだありません。
