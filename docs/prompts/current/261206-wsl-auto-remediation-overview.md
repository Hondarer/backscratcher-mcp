<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-06 23:45:00 JST
最終更新エージェント: kiro (Kiro CLI) / セッション ID: sess_e51a7950-eb03-4540-b3c3-e1c12ed9f624
稼働 OS: Linux (WSL)
上流文書: 261206-remediation-phase7-backlog.md (対策元の残課題一覧)、261202-remote-hands-rename-backlog.md (BL-001 の転記元)。削除されている場合があります。
下流文書: 261206-wsl-auto-remediation-discussion.md (検討用 Markdown)、261206-wsl-auto-remediation-lightadr.md (簡易 ADR)、261206-wsl-auto-remediation-design.md (最終仕様)、261206-wsl-auto-remediation-backlog.md (残課題一覧)。残課題一覧 (261206-wsl-auto-remediation-backlog.md) は、未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS の `← **CURRENT**` の項目から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261206 WSL 自動対策 全体管理

ファイル名: `261206-wsl-auto-remediation-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261206-wsl-auto-remediation-discussion.md`) に、決定事項は簡易 ADR (`261206-wsl-auto-remediation-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: `261206-wsl-auto-remediation`

検討用 Markdown の版: 2

状態: 完了 (第 3 ゲート通過)

## 作業 WBS と進捗管理

凡例: ⏸ 未着手、🔄 実施中、🚫 ブロック中、⚠ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求事項の調査
    - ✅ 1.2. 論点の抽出と確認項目 (Q-001、Q-002) の作成
    - ✅ 1.3. Q&A ターンごとのユーザー回答の受付と記録
    - ✅ 1.4. 回答に基づく前提・制約の検証、簡易 ADR への決定事項の反映、対策元 `backlog.md` の継続作業状況の更新
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手)
    - ✅ 2.1. 全論点に対する未解決事項および質問の解消確認
    - ✅ 2.2. 方針・前提条件の合意確定
- ✅ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ✅ 3.1. `261206-wsl-auto-remediation-design.md` の作成
    - ✅ 3.2. 最終仕様における受入条件と整合性の確認
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. `.agents/skills/remote-hands-code-server/tests/version-consistency.test.mjs` の新規作成 (版の複製とポート範囲の検査)
    - ✅ 4.2. `.agents/skills/remote-hands-code-server/SKILL.md` の版の直接の記述の置き換え
    - ✅ 4.3. `.agents/skills/remote-hands-vscode-remote-ssh/SKILL.md` への `HSVR_*` と `OUT_DIR` の記載、`tests/options-doc.test.mjs` の新規作成
    - ✅ 4.4. `.agents/skills/remote-hands-code-server/defaults/extensions.txt` の注記の修正
    - ✅ 4.5. `.github/workflows/ci.yml` の Node.js のテストの手順の変更
    - ✅ 4.6. `docs/ja/development.md`、`docs/en/development.md` への反映 (日本語版を先に編集)
    - ✅ 4.7. 局所テストおよび機械的検証 (受入条件 1〜6。変更に対する失敗の確認を含む)
    - ✅ 4.8. 受入条件への適合確認
    - ✅ 4.9. 簡易 ADR の最終確認
    - ✅ 4.10. 残課題一覧 (`261206-wsl-auto-remediation-backlog.md`) の作成 (BL-072 の小項目 4 と、`261206-remediation-phase7-backlog.md` の未対処の項目の転記)、対策元 `backlog.md` の BL-072 の最終状態の確定
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 成果物の承認の受付

## 対象と参照資料

対象成果物: `.agents/skills/remote-hands-code-server/` (`SKILL.md`、`defaults/extensions.txt`、`tests/version-consistency.test.mjs`)、`.agents/skills/remote-hands-vscode-remote-ssh/` (`SKILL.md`、`tests/options-doc.test.mjs`)、`.github/workflows/ci.yml`、`docs/ja/development.md`、`docs/en/development.md`

今回の対象範囲: [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の BL-072 の小項目 1、2、3、5、6 (Q-001、Q-002 で決定)。課題を選ぶ条件は次の 3 つでした。

- 実行と検証が WSL (Linux) の環境だけで完結する。
- 実機、Windows、macOS、GitHub 上の CI など、WSL の外の環境と、ユーザーの手作業を必要としない。
- 受入条件を、機械的な検査で確認できる。

書き込み可能な検討文書: この文書、検討用 Markdown、簡易 ADR。対策元の `261206-remediation-phase7-backlog.md` は、継続作業の状況を随時更新できます。

参照資料と版:

- `261206-remediation-phase7-backlog.md` (最終更新 2026-12-06 22:11:10 JST)
- リポジトリ `main` (`7acded5`)、作業ツリーはクリーン
- `AGENTS.md` の文書規約 (正本は UTF-8 / LF、日本語版を先に編集して英語版へ同時に反映)
- 実行環境: WSL2 (Linux 6.6.87.2-microsoft-standard-WSL2)。`go` は PATH にありません。モジュール キャッシュに Go 1.27.3 の Linux 版ツールチェーン (`~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.3.linux-amd64`) があり、`GOTOOLCHAIN=local` と PATH の指定で `go test` を実行できることを確認しました。`node`、`python3`、`make`、`gcc`、`docker` (podman)、`gh` は利用できます。`shellcheck` はありません。

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | [Q-001](261206-wsl-auto-remediation-discussion.md#q-001-今回対策する案件の選択) (BL-072。code-server の版の更新で remote-dns が止まる再発の防止) |
| 範囲・境界 | 確認済み | [Q-002](261206-wsl-auto-remediation-discussion.md#q-002-bl-072-の今回の対策範囲) (小項目 4 は対象外) |
| 入力・根拠 | 確認済み | 上記の参照資料。候補の分類は検討用 Markdown の Q-001 の Context |
| 整合性・依存関係 | 確認済み | 最終仕様。`AGENTS.md` (UTF-8 / LF、日本語版を先に編集)、CI の ASCII の検査、スキルが単体で配布される前提 |
| 実現性・例外 | 確認済み | 最終仕様。CI の変更は GitHub 上でしか確認できないため「未検証」として明記 |
| 受入条件・検証 | 確認済み | 最終仕様の「受入条件」 |

## 質問一覧

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261206-wsl-auto-remediation-discussion.md#q-001-今回対策する案件の選択) | 今回対策する案件の選択 | 解決済み | なし | [LADR-001](261206-wsl-auto-remediation-lightadr.md#ladr-001-今回対策する案件) |
| [Q-002](261206-wsl-auto-remediation-discussion.md#q-002-bl-072-の今回の対策範囲) | BL-072 の今回の対策範囲 | 解決済み | Q-001 | [LADR-002](261206-wsl-auto-remediation-lightadr.md#ladr-002-bl-072-の対策範囲) |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261206-wsl-auto-remediation-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 2 (Q-001、Q-002 が解決済み)

最終仕様 (design.md) の合意版 (第 2 ゲート): 承認済み (2026-12-06)

更新予定の成果物: 上記の対象成果物

受入条件: [261206-wsl-auto-remediation-design.md](261206-wsl-auto-remediation-design.md) の「受入条件」

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-06 22:55 | 案件の開始 | 全体管理文書と検討用 Markdown を作成。対策元 `261206-remediation-phase7-backlog.md` から、WSL のみで自動で進められる課題を洗い出し、Q-001 で選択を求める |
| 2026-12-06 22:57 | Q-001 の回答 | A (BL-072) が選択された。[LADR-001](261206-wsl-auto-remediation-lightadr.md#ladr-001-今回対策する案件) に反映。対策元 `261206-remediation-phase7-backlog.md` の BL-072 に継続作業の開始を記録し、[Q-002](261206-wsl-auto-remediation-discussion.md#q-002-bl-072-の今回の対策範囲) を追加 |
| 2026-12-06 22:58 | Q-002 の回答 | A、B、C、E、F が選択された (D は対象外)。[LADR-002](261206-wsl-auto-remediation-lightadr.md#ladr-002-bl-072-の対策範囲) に反映。残懸念がないため第 1 ゲートを通過 |
| 2026-12-06 23:05 | 最終仕様の作成 | [261206-wsl-auto-remediation-design.md](261206-wsl-auto-remediation-design.md) を作成。第 2 ゲートの承認を依頼 |
| 2026-12-06 23:10 | 第 2 ゲートの通過 | 最終仕様が承認された。作業の実施に着手 |
| 2026-12-06 23:22 | 作業の完了 | 受入条件 1〜6 を WSL で確認。残課題一覧 [261206-wsl-auto-remediation-backlog.md](261206-wsl-auto-remediation-backlog.md) を作成し、対策元 `261206-remediation-phase7-backlog.md` の最終状態を記録。第 3 ゲートの承認を依頼 |
| 2026-12-06 23:30 | 残課題の追加の転記 | ユーザーの指示により、`261202-remote-hands-rename-backlog.md` の BL-001 を [261206-wsl-auto-remediation-backlog.md](261206-wsl-auto-remediation-backlog.md) へ転記。転記元の状態を「次フェーズへ転記」に更新 |
| 2026-12-06 23:35 | 課題 ID の振り直し | `docs/prompts/past/` の各一覧の BL-001 と重ならないよう、転記した BL-001 を BL-127 に振り直した |
| 2026-12-06 23:40 | 移管済みの案件の移動 | 全項目を移管済みの `261202-remote-hands-rename-*` と `261206-remediation-phase7-*` を `docs/prompts/past/` へ移動し、リンクを修正 |
| 2026-12-06 23:45 | 第 3 ゲートの通過 | 成果物が承認された。`main` へコミットとプッシュを実施 |

## 反映と検証の記録

実行環境: WSL2 (Linux 6.6.87.2-microsoft-standard-WSL2)、Node.js v24.21.0、Go 1.27.3 (モジュール キャッシュのツールチェーン)。

### 対応箇所

| 小項目 | 対応箇所 |
| --- | --- |
| 1 | `.agents/skills/remote-hands-code-server/tests/version-consistency.test.mjs` (新規)、`docs/ja/development.md`・`docs/en/development.md` の更新手順 |
| 2 | `.agents/skills/remote-hands-code-server/SKILL.md` |
| 3 | `version-consistency.test.mjs` (code-server と connect の `SKILL.md` を検査) |
| 5 | `.agents/skills/remote-hands-vscode-remote-ssh/SKILL.md` (「Settings you can override」)、`.agents/skills/remote-hands-vscode-remote-ssh/tests/options-doc.test.mjs` (新規) |
| 6 | `.agents/skills/remote-hands-code-server/defaults/extensions.txt` |
| CI | `.github/workflows/ci.yml` の Node tests (`.agents/skills/*/tests/*.test.mjs`)、開発ガイドの該当の記述 |

### 受入条件の確認

| 受入条件 | 結果 | 方法 |
| --- | --- | --- |
| 1. node テストの成功と既存テストの結果 | 検証済 | `node --test '.agents/skills/*/tests/*.test.mjs'`: 変更前 15 件すべて成功、変更後 24 件 (新規 9 件を含む) すべて成功 |
| 2. 変更に対する失敗 | 検証済 | 8 種類の変更 (`manifest.json` の版、`linux-arm64` の `archiveSha256`、`CODE_SERVER_PORT_LAST`、code-server と connect の `SKILL.md` の glob、`SKILL.md` への版の記述、範囲の表記、`HSVR_SSHD_PORT` の削除) を一時的に加え、対応するテストがすべて、原因の分かるメッセージで失敗することを確認。確認後に元へ戻し、`git status` で対象ファイルに差分がないことを確認 |
| 3. `extensions.test.sh` | 検証済 | `bash .../extensions.test.sh` が `all tests passed` (変更後。`extensions.txt` の 1 行目は、`resolve_extensions.py` と `download.ps1` が `#` 以降を読み飛ばすことをコードで確認) |
| 4. `go test ./internal/doclinks` | 検証済 | 失敗は、変更前から存在する `261202-remote-hands-rename-*` の 8 件だけ。この案件の文書とスキルの変更による新しい失敗はない |
| 5. UTF-8 (BOM なし)・LF、ASCII | 検証済 | 新規と変更したファイルに BOM と CR がなく、`.mjs` と `extensions.txt` に非 ASCII 文字がないことを確認 |
| 6. 日本語版と英語版の対応 | 検証済 | `docs/ja/development.md` と `docs/en/development.md` の同じ 3 か所を変更 |

### 未検証・未完了

- `ci.yml` の変更の GitHub Actions での実行: 未検証 (同じ glob の `node --test` の実行は WSL で成功)。
- Windows と macOS でのテストの実行: 未検証。
- 小項目 4 (重複した説明の段落の整理): 対策せず、残課題一覧へ転記。
