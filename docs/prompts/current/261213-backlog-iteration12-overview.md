<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-13 13:01:48 JST
最終更新エージェント: claude code (session_01KJc53TY7DWduPCcQpmDeZB)
稼働 OS: Linux (WSL)
上流文書: `261212-backlog-iteration9-backlog.md` (対策元の残課題一覧。BL-191)。削除されている場合があります。
下流文書: `261213-backlog-iteration12-discussion.md` (検討用 Markdown)、`261213-backlog-iteration12-lightadr.md` (簡易 ADR)、`261213-backlog-iteration12-design.md` (最終仕様)、`261213-backlog-iteration12-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。同一セッション内で会話の文脈が要約 (コンパクション) された後や、長い中断の後に作業を続ける場合も再開として扱います。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS と実態 (対象成果物の内容や差分、生成物、検証結果など) を照合したうえで、`← **CURRENT**` の項目 (並行作業中の待ち状態で `← **CURRENT**` がない場合は実施中 (🔁️) の項目) から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261213 残課題対策 12 全体管理

ファイル名: `261213-backlog-iteration12-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261213-backlog-iteration12-discussion.md`) に、決定事項は簡易 ADR (`261213-backlog-iteration12-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: `261213-backlog-iteration12`

検討用 Markdown の版: 2

状態: 検討中

## 作業 WBS と進捗管理

この案件の作業 WBS です。各ゲートの通過・承認および作業の進行に従って、小項目 (末端項目) 1 件ごとに着手直前と完了直後に都度この文書を更新します。決定事項は、Q を解決済みにした時点、またはユーザーが決定を明示した時点で簡易 ADR へ反映します。見送りの決定や範囲外の気付きは、生じた時点で残課題一覧 (`261213-backlog-iteration12-backlog.md`) に追記します。対策元の BL-191 (`261212-backlog-iteration9-backlog.md`) の状態も、進行に合わせて更新します。

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

- 🔁️ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求事項の調査 (VS Code の CLI の agent host の版の更新の経路、文書の該当行、過去の記録。対策元の BL-191 を「検討中」へ更新)
    - ✅ 1.2. 課題・論点の抽出と明確化のための確認項目 (Q-001〜Q-005) の作成
    - 🚫 1.3. Q&A ターンごとのユーザー回答の受付と記録 (JST 日時、Git ユーザー名または発言者)。版 1 (Q-001〜Q-005) を記録。Q-004 の選択と補足の食い違いの確認 ([Q-006](261213-backlog-iteration12-discussion.md#q-006-委譲先の順序)) と grok の利用の上限 ([Q-007](261213-backlog-iteration12-discussion.md#q-007-grok-の利用の上限)) の回答待ち ← **CURRENT**
    - ⏸️ 1.4. 回答に基づく前提・制約の検証、簡易 ADR への決定事項の反映、WBS の見直し (対策元の BL-191 に合意方針を反映)
- ⏸️ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手)
    - ⏸️ 2.1. 全論点に対する未解決事項および質問の解消確認
    - ⏸️ 2.2. 方針・前提条件の合意確定
- ⏸️ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ⏸️ 3.1. `261213-backlog-iteration12-design.md` の作成 (対策元の BL-191 に確定方針を反映)
    - ⏸️ 3.2. 最終仕様における受入条件と整合性の確認
    - ⏸️ 3.3. 対話セッションにおける最終仕様の承認の受付 (第 2 ゲート)
- ⏸️ 4. 承認された最終仕様に従った作業の実施 (項目は最終仕様の作成時に具体化)
    - ⏸️ 4.1. 検証の環境の準備 (Oracle Linux 9.8 のコンテナー、VS Code の配布物、版の固定)
    - ⏸️ 4.2. 版の更新の経路の検証 (Q-001〜Q-003 で決める範囲)
    - ⏸️ 4.3. 文書の更新 (`docs/ja/vscode-remote-ssh.md` → `docs/en/vscode-remote-ssh.md`)
    - ⏸️ 4.4. 後片付け
    - ⏸️ 4.5. 局所テストおよび機械的検証 (`go test ./internal/doclinks`、`make check-encoding check-modes`、CI)
    - ⏸️ 4.6. 受入条件への適合確認と簡易 ADR の最終確認
    - ⏸️ 4.7. 残課題一覧の再構築と整理、対策元の BL-191 の最終状態の確認
- ⏸️ 5. 成果物の承認の受付 (第 3 ゲート)
    - ⏸️ 5.1. 成果物・検証結果・残課題の提示
    - ⏸️ 5.2. 対話セッションにおける成果物の承認の受付

## 対象と参照資料

対象成果物: 文書 `docs/ja/vscode-remote-ssh.md` と `docs/en/vscode-remote-ssh.md` の検証済みの範囲の「接続中の版の更新要求」の行と、関連する本文 (「版の固定」の節、「Remote - SSH 自身による取得」の節、「制限」の節)

今回の対象範囲: 対策元の BL-191 (M-04。接続中の版の更新要求の確認) の 1 件です。ユーザーの指示「スキルをリロードし、BL-191を開始」によります ([LADR-001](261213-backlog-iteration12-lightadr.md#ladr-001-案件の母体))。

書き込み可能な検討文書: この文書、検討用 Markdown (`261213-backlog-iteration12-discussion.md`)、簡易 ADR (`261213-backlog-iteration12-lightadr.md`)、残課題一覧 (この案件のものと、対策元の `261212-backlog-iteration9-backlog.md`)

参照資料と版: `main` の `4cc7be2` (PR #272 の後)。VS Code のソースは、タグ `1.149.0` (`fd90a6d`)、`1.150.0` (`c1c08d4`)、`main` (`95eb928`、2026-12-12) の `cli/src/tunnels/agent_host.rs`、`cli/src/commands/agent_host.rs`、`src/vs/platform/agentHost/`

事前の調査の結果:

| 項目 | 結果 |
| --- | --- |
| 文書の該当行 | `docs/ja/vscode-remote-ssh.md` の検証済みの範囲の「接続中の版の更新要求」は未検証で、「クライアントとサーバーのプロトコルの版が合わない場合に、agent host が版を上げる経路がある」と書かれている。「版の固定」の節は、固定すると `update.code.visualstudio.com` への確認も行われない、と書いている |
| 過去の記録 | `261103-vscode-remote-ssh-backlog.md` の BL-002 で、1.144.0 の配布物を調べ、版を上げる経路はプロトコルの版が合わない場合だけ、固定した版がクライアントの commit と同じなら使われない、とした。`261208-backlog-iteration4` のユーザーの確認 (M-04) では、通知は出なかった |
| `VSCODE_CLI_INITIAL_AH_VERSION` の働き (1.150.0 と `main`) | `cli/src/tunnels/agent_host.rs` の説明は「最初に版を解決するときだけ、この commit を使う。その後の更新は、実際の最新版を解決する。更新の流れの試験用」。`get_latest_release` は、2 回目以降は更新の取得先 (`update.code.visualstudio.com`) に最新版を問い合わせ、失敗した場合は前の版 (固定の版) を使う |
| 経路 1: クライアントからの更新の要求 | クライアントの initialize で、提示したプロトコルの版がどれも合わない場合、agent host は `vscodeUpgradeMethod` を返す。クライアントがそれを呼ぶと、CLI の管理用ソケットへ `POST /upgrade` が送られる。CLI は最新版を解決し、動いている版より新しければ取得して agent host のサーバーを起動し直す。接続済みのクライアントからも呼べる (`triggerServerUpgrade`) |
| 経路 2: 6 時間ごとの更新の確認 | `agent host` の起動時に `run_update_loop` が始まり、6 時間 (`UPDATE_CHECK_INTERVAL`) ごとに最新版を解決する。新しい版があれば、サーバーが止まっているときに取得する。以後のサーバーの起動は、解決した最新版を使う (ソースから読み取った動作で、未確認) |
| プロトコルの版 | `PROTOCOL_VERSION` は 1.149.0、1.150.0、`main` のいずれも `1.2.0`。今の公開版どうしの組み合わせでは、経路 1 の「版が合わない」状態は起きない |
| 最新の stable | 1.150.0 (`update.code.visualstudio.com/api/releases/stable`、2026-12-13) |
| 影響する構成 | 更新の取得先に届かない構成 (オフライン、許可先に `update.code.visualstudio.com:443` がない) では、最新版の問い合わせが失敗し、固定の版が使われる見込み。届く構成 (「Remote - SSH 自身による取得」の許可先) では、経路 1 と経路 2 のどちらでも固定の版から最新版へ変わる見込み |

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | ユーザーの指示 (BL-191 を始める)。対策元の BL-191 の「本来あるべき姿」 |
| 範囲・境界 | 確認済み | [Q-001](261213-backlog-iteration12-discussion.md#q-001-確かめる経路) |
| 入力・根拠 | 確認済み | 上の事前の調査の結果 |
| 整合性・依存関係 | 確認済み | [Q-002](261213-backlog-iteration12-discussion.md#q-002-経路-1-の起こし方)、[Q-003](261213-backlog-iteration12-discussion.md#q-003-経路-2-の確かめ方) (文書の「版の固定」の記述との整合は結果で判断) |
| 実現性・例外 | 未解決 | [Q-002](261213-backlog-iteration12-discussion.md#q-002-経路-1-の起こし方) (管理用ソケットへの直接の要求で起こす)。作業の担い手は [Q-006](261213-backlog-iteration12-discussion.md#q-006-委譲先の順序)、[Q-007](261213-backlog-iteration12-discussion.md#q-007-grok-の利用の上限) で確認中 |
| 受入条件・検証 | 確認済み | [Q-005](261213-backlog-iteration12-discussion.md#q-005-リリース) (リリースする)。受入条件は最終仕様で決める |

## 質問一覧

各 Q の本文は検討用 Markdown にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261213-backlog-iteration12-discussion.md#q-001-確かめる経路) | 確かめる経路 | 解決済み | なし | [LADR-002](261213-backlog-iteration12-lightadr.md#ladr-002-確かめる経路と方法) |
| [Q-002](261213-backlog-iteration12-discussion.md#q-002-経路-1-の起こし方) | 経路 1 の起こし方 | 解決済み | Q-001 | [LADR-002](261213-backlog-iteration12-lightadr.md#ladr-002-確かめる経路と方法) |
| [Q-003](261213-backlog-iteration12-discussion.md#q-003-経路-2-の確かめ方) | 経路 2 の確かめ方 | 解決済み | Q-001 | [LADR-002](261213-backlog-iteration12-lightadr.md#ladr-002-確かめる経路と方法) |
| [Q-004](261213-backlog-iteration12-discussion.md#q-004-作業の担い手) | 作業の担い手 | 未解決 | なし | 未定 (Q-006、Q-007) |
| [Q-005](261213-backlog-iteration12-discussion.md#q-005-リリース) | リリース | 解決済み | なし | [LADR-003](261213-backlog-iteration12-lightadr.md#ladr-003-リリース) |
| [Q-006](261213-backlog-iteration12-discussion.md#q-006-委譲先の順序) | 委譲先の順序 | 未回答 | Q-004 | 未定 |
| [Q-007](261213-backlog-iteration12-discussion.md#q-007-grok-の利用の上限) | grok の利用の上限 | 未回答 | Q-004、Q-006 | 未定 |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261213-backlog-iteration12-design.md` (未作成)

検討用 Markdown の合意版 (第 1 ゲート): 未定

最終仕様 (design.md) の合意版 (第 2 ゲート): 未定

受入条件: 最終仕様で決める

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-13 12:47 | 案件の開始 | ユーザーの指示「スキルをリロードし、BL-191を開始」(受領の後に最初に取得した時刻が 12:47)。agree-before-implement を読み直し、対策元の BL-191 と文書の該当行、過去の記録、VS Code のソースを調査 |
| 2026-12-13 12:56 | 検討用 Markdown の作成 | Q-001〜Q-005 を作成 (版 1)。対策元の BL-191 を「検討中」に |
| 2026-12-13 13:01 | 版 1 の回答と版 2 | ユーザーが検討用 Markdown に回答を保存 (13:00)。Q-001〜Q-003 は A、Q-005 は B (リリースする)。Q-004 は A だが補足で grok を優先と指定し、選択と食い違うため未解決。Q-006 (委譲先の順序) と Q-007 (grok の利用の上限) を追加 (版 2)。簡易 ADR に LADR-002、LADR-003 を追加 |

## 反映と検証の記録

| 対象 | 対応箇所 | 内容 | 検証結果 |
| --- | --- | --- | --- |
