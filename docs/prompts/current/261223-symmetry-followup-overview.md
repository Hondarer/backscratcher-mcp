<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-23 22:14:39 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53RvKPTnm897B22P7KU
稼働 OS: Windows
上流文書: `261223-repo-symmetry-advisory.md` (対策元)
下流文書: `261223-symmetry-followup-discussion.md`、`261223-symmetry-followup-lightadr.md`、`261223-symmetry-followup-design.md`、`261223-symmetry-followup-backlog.md`、`261223-symmetry-followup-validation.md` (未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261223 アドバイザリ対策 全体管理

## 案件の識別

検討 ID: `261223-symmetry-followup`

検討用 Markdown の版: 5

状態: 成果物は承認済み (第 3 ゲート)。ユーザーによる PR #375 のマージの後にリリースする

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。フェーズ 4 の項目は、回答に応じて見直します。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. アドバイザリの読解、現状の確認、キャプションの描画の確認、過去の `advisory` の記録の確認
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261223-symmetry-followup-discussion.md#q-001-コード-ブロックのキャプションの書き方)〜[Q-006](261223-symmetry-followup-discussion.md#q-006-成果物の納め方)) の作成
    - ✅ 1.3. docsfw の規範と実装を踏まえた質問の見直し (版 2。Q-001〜Q-004)
    - ✅ 1.4. ユーザー回答の受付と記録 (版 3。Q-001、Q-002、Q-004 は A、Q-003、Q-005、Q-006 は B)
    - ✅ 1.5. 回答検証、簡易 ADR (`lightadr.md`) 反映 (`LADR-002`〜`LADR-007`)、WBS 見直し
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
    - ✅ 2.1. 全論点の未解決事項・質問の解消確認
    - ✅ 2.2. 方針確定・簡易 ADR 一致確認・合意版記録
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 ([261223-symmetry-followup-design.md](261223-symmetry-followup-design.md)) の作成
    - ✅ 3.2. 受入条件と整合性の確認
    - ✅ 3.3. `BL-001` の調査 (既存の日本語の文書 19 件と文章規範の照合。文書は変更しない)
    - ✅ 3.4. 調査結果の反映 (残課題 `BL-001`〜`BL-003`、最終仕様、`LADR-004`)
    - ✅ 3.5. `BL-002` と `BL-003` を範囲に加えた最終仕様の見直し (`LADR-008`)
    - ✅ 3.6. 最終仕様の承認の受付 (第 2 ゲート)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. フェンスの書き方の検査とテストの追加 (`internal/doclinks`)、いまの 28 か所の検出の確認
    - ✅ 4.2. キャプションの変更 (`docs/ja/` と `docs/en/` の `operations.md`、`user-guide.md`、`session-env.md`)
    - ✅ 4.3. 規則の変更 (`AGENTS.md`、`docs/ja/development.md`、`docs/en/development.md`)
    - ✅ 4.4. アドバイザリの `past/` への移動とリンクの付け替え、`BL-001` の指摘の一覧 (`validation.md`) の追加
    - ✅ 4.5. Windows での `triage` の修正とテスト (`BL-003`)
    - ✅ 4.6. 文書の事実の誤りの修正 (`BL-002`、日英)
    - ✅ 4.7. 局所テストおよび機械的検証の実施
    - ✅ 4.8. PR ([#375](https://github.com/Hondarer/backscratcher-mcp/pull/375)) の作成と CI の確認
    - ✅ 4.9. 受入条件への適合確認
    - ✅ 4.10. 簡易 ADR (`lightadr.md`) の最終確認
    - ✅ 4.11. 残課題一覧 (`backlog.md`) の再構築と整理
- ✅ 5. `BL-001` を範囲に加える再検討と、最終仕様の承認の受付 (第 1・第 2 ゲート)
    - ✅ 5.1. 指摘 370 か所の読み直しと確認項目 ([Q-007](261223-symmetry-followup-discussion.md#q-007-エージェントを動かすマシンの呼び方)) の作成 (版 4)
    - ✅ 5.2. ユーザー回答の受付と記録 (版 5。Q-007 は C)
    - ✅ 5.3. 回答検証と簡易 ADR (`lightadr.md`) への反映 (`LADR-009`、`LADR-010`)、第 1 ゲートの通過
    - ✅ 5.4. 最終仕様 (`design.md`) の改版
    - ✅ 5.5. 改版した最終仕様の承認の受付 (第 2 ゲート)
- ✅ 6. `BL-001` の実施
    - ✅ 6.1. 日本語の文書の修正と、指摘ごとの対応結果の記録 (`validation.md`)
    - ✅ 6.2. 英語版への反映
    - ✅ 6.3. 別の担当による意味の確認、機械的検証、PR #375 への追加、CI の確認
    - ✅ 6.4. 受入条件の照合、簡易 ADR と残課題一覧の最終整理
- ✅ 7. Windows でのパスワード入力の中断の不具合 (`BL-008`) の対応
    - ✅ 7.1. 原因の調査と直し方の確認 (repo は変更しない)
    - ✅ 7.2. 簡易 ADR (`LADR-011`) への反映と最終仕様 (`design.md`) の改版
    - ✅ 7.3. 改版した最終仕様の承認の受付 (第 2 ゲート)
    - ✅ 7.4. 修正、テスト、文書の変更と検証
- 🔁️ 8. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 8.1. 成果物・検証結果・残課題の提示
    - ✅ 8.2. 成果物の承認の受付 (第 3 ゲート・終了処理)
    - 🔁️ 8.3. ユーザーによるマージの後のリリース ← **CURRENT**

## 対象と参照資料

対象成果物: `AGENTS.md`、`docs/ja/` と `docs/en/` の `operations.md`・`user-guide.md`・`session-env.md`・`development.md`、`internal/doclinks`、アドバイザリの移動、リリース、`BL-002` と `BL-003` で直す文書とコード (最終仕様の「目的と範囲」の表)

今回の対象範囲: [261223-repo-symmetry-advisory.md](../past/261223-repo-symmetry-advisory.md) の改善点 3 件と、調査で見つかった関連する論点 2 件 (Q-002、Q-004)、`BL-001` の調査で見つかった `BL-002` と `BL-003` ([LADR-008](261223-symmetry-followup-lightadr.md#ladr-008-調査で見つかった誤りと不具合の扱い))

書き込み可能な検討文書: この文書、検討用 Markdown (`discussion.md`)、簡易 ADR (`lightadr.md`)、残課題一覧 (`backlog.md`、必要時)

参照資料と版: `main` (`b1c6b58`)、[261223-repo-symmetry-advisory.md](../past/261223-repo-symmetry-advisory.md)、[AGENTS.md](../../../AGENTS.md)、[docs/ja/development.md](../../ja/development.md)、docsfw ([Hondarer/pub_markdown](https://github.com/Hondarer/pub_markdown)、`36aab06`)、`hyperv-tweezers-mcp` の `AGENTS.md`

## 観点別の確認

Table: 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | アドバイザリの各改善点の「影響」と、ユーザーの依頼 ([LADR-001](261223-symmetry-followup-lightadr.md#ladr-001-案件の対象と進め方)) |
| 範囲・境界 | 確認済み (`BL-001` の追加は [LADR-009](261223-symmetry-followup-lightadr.md#ladr-009-文章の指摘の扱い)) | [Q-001](261223-symmetry-followup-discussion.md#q-001-コード-ブロックのキャプションの書き方)、[Q-003](261223-symmetry-followup-discussion.md#q-003-docsfw-の規範への案内)、[Q-004](261223-symmetry-followup-discussion.md#q-004-フェンスの書き方の自動検査)、[Q-005](261223-symmetry-followup-discussion.md#q-005-記録の種類-advisory)、[Q-006](261223-symmetry-followup-discussion.md#q-006-成果物の納め方) |
| 入力・根拠 | 確認済み | 28 か所の所在を `main` (`b1c6b58`) で確認。規範は docsfw の `36aab06` |
| 整合性・依存関係 | 確認済み (用語は [Q-007](261223-symmetry-followup-discussion.md#q-007-エージェントを動かすマシンの呼び方)) | [Q-001](261223-symmetry-followup-discussion.md#q-001-コード-ブロックのキャプションの書き方) (`AGENTS.md` と開発ガイドの規則の一致)、[Q-003](261223-symmetry-followup-discussion.md#q-003-docsfw-の規範への案内) (規範とこの repo の規則の優先順位) |
| 実現性・例外 | 確認済み | [Q-002](261223-symmetry-followup-discussion.md#q-002-キャプションの中のパスの書き方) (GitHub と docsfw での `\` を含むパスの表示) |
| 受入条件・検証 | 確認済み | [Q-004](261223-symmetry-followup-discussion.md#q-004-フェンスの書き方の自動検査) |

## 質問一覧

Table: 質問一覧

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261223-symmetry-followup-discussion.md#q-001-コード-ブロックのキャプションの書き方) | コード ブロックのキャプションの書き方 | 解決済み | なし | [LADR-002](261223-symmetry-followup-lightadr.md#ladr-002-コード-ブロックのキャプションの書き方) |
| [Q-002](261223-symmetry-followup-discussion.md#q-002-キャプションの中のパスの書き方) | キャプションの中のパスの書き方 | 解決済み | Q-001 | [LADR-003](261223-symmetry-followup-lightadr.md#ladr-003-キャプションの中のパスの書き方) |
| [Q-003](261223-symmetry-followup-discussion.md#q-003-docsfw-の規範への案内) | docsfw の規範への案内 | 解決済み | Q-001 | [LADR-004](261223-symmetry-followup-lightadr.md#ladr-004-docsfw-の規範に従う範囲) |
| [Q-004](261223-symmetry-followup-discussion.md#q-004-フェンスの書き方の自動検査) | フェンスの書き方の自動検査 | 解決済み | Q-001 | [LADR-005](261223-symmetry-followup-lightadr.md#ladr-005-フェンスの書き方の自動検査) |
| [Q-005](261223-symmetry-followup-discussion.md#q-005-記録の種類-advisory) | 記録の種類 `advisory` | 解決済み | なし | [LADR-006](261223-symmetry-followup-lightadr.md#ladr-006-記録の種類とアドバイザリの扱い) |
| [Q-006](261223-symmetry-followup-discussion.md#q-006-成果物の納め方) | 成果物の納め方 | 解決済み | Q-004 | [LADR-007](261223-symmetry-followup-lightadr.md#ladr-007-納め方とリリース) |
| [Q-007](261223-symmetry-followup-discussion.md#q-007-エージェントを動かすマシンの呼び方) | エージェントを動かすマシンの呼び方 | 解決済み | Q-003 | [LADR-010](261223-symmetry-followup-lightadr.md#ladr-010-エージェントを動かすマシンの呼び方) |

## 対象成果物と合意版

最終仕様の設計書: [261223-symmetry-followup-design.md](261223-symmetry-followup-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 版 5 (2026-12-23 21:06)。`BL-001` を加える前は版 3 (2026-12-23 19:59)

最終仕様の合意版 (第 2 ゲート): `BL-008` を加えた改版を 2026-12-23 21:44 に承認。`BL-001` を加えた改版を 2026-12-23 21:08 に承認。改版の前の最終仕様は 2026-12-23 20:15 に承認

更新予定の成果物: 最終仕様の「目的と範囲」の表のとおり

受入条件: 最終仕様の「作業の順序と受入条件」の 16 項目

## 経緯

Table: 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-23 19:29 | 案件の開始 | アドバイザリの対策の依頼を受け、調査を開始 |
| 2026-12-23 19:33 | 質問の提示 | 全体管理文書、検討用 Markdown (版 1、Q-001〜Q-006)、簡易 ADR を作成 |
| 2026-12-23 19:49 | 質問の見直し | docsfw を考慮するよう依頼を受け、未回答の Q-001〜Q-004 を直接書き直し (版 2)。Q-002 の B と Q-003 の選択肢を変更 |
| 2026-12-23 19:57 | 回答の受領 | Q-001〜Q-006 の回答を記録 (版 3)。Q-003、Q-005、Q-006 は推奨と異なる B |
| 2026-12-23 19:59 | 第 1 ゲートの通過 | 未解決の質問がないことを確認。最終仕様と残課題一覧 (`BL-001`) を作成し、第 2 ゲートの承認を依頼 |
| 2026-12-23 20:01 | 調査の追加の指示 | 第 2 ゲートの承認前に、残課題 `BL-001` の調査を今行うよう指示を受けて開始 |
| 2026-12-23 20:10 | 調査の完了 | 指摘 420 か所。事実の誤りを `BL-002`、Windows の `triage` の不具合を `BL-003` として残課題に追加。最終仕様に反映し、第 2 ゲートの承認を再度依頼 |
| 2026-12-23 20:11 | 範囲の追加の指示 | `BL-002` もこの案件で直す指示を受け、確認が残っていた 14 か所を確認 |
| 2026-12-23 20:12 | 範囲の追加の指示 | `BL-003` もこの案件で直す指示を受けた |
| 2026-12-23 20:13 | 最終仕様の見直し | `BL-002` と `BL-003` を最終仕様に加え、第 2 ゲートの承認を再度依頼 |
| 2026-12-23 20:15 | 第 2 ゲートの承認 | ユーザーが最終仕様を承認。ブランチ `fix/symmetry-followup` で作業を開始 |
| 2026-12-23 20:29 | 実装と手元の検証 | 検査、キャプション、規則、`BL-003`、`BL-002` を実装し、手元で検証 |
| 2026-12-23 20:49 | 第 3 ゲートの承認の依頼 | PR #375 の CI が全ジョブで成功。受入条件を照合し、残課題一覧を整理 |
| 2026-12-23 21:01 | 範囲の追加の指示 | 第 3 ゲートの承認の前に、`BL-001` も解消する指示を受けた。フェーズ 1 に戻り、Q-007 を提示 (版 4) |
| 2026-12-23 21:04 | 回答の受領 | Q-007 は C (「接続元」にそろえる)。推奨と異なる |
| 2026-12-23 21:06 | 最終仕様の改版 | 残懸念がないことを確認して第 1 ゲートを通過。`BL-001` を最終仕様に加え、第 2 ゲートの承認を依頼 |
| 2026-12-23 21:08 | 第 2 ゲートの承認 | ユーザーが改版した最終仕様を承認。`BL-001` の作業を開始 |
| 2026-12-23 21:29 | 文書の修正と意味の確認の完了 | 指摘 370 か所に対応し、別の担当の確認で見つかった問題を直した。結果は [261223-symmetry-followup-validation.md](261223-symmetry-followup-validation.md)。残課題 `BL-004`〜`BL-007` を追加 |
| 2026-12-23 21:36 | 範囲の追加の指示 | `TestPromptPasswordInterruptedOnConPTY` の原因を調べて直す指示を受けた。原因を特定し、`BL-008` として最終仕様に加え、第 2 ゲートの承認を依頼 |
| 2026-12-23 21:44 | 第 2 ゲートの承認 | ユーザーが改版した最終仕様を承認。`BL-008` の作業を開始 |
| 2026-12-23 22:10 | 第 3 ゲートの承認の依頼 | `BL-008` を直し、PR #375 の CI が全ジョブで成功。受入条件を照合し、残課題一覧を整理 |
| 2026-12-23 22:14 | 第 3 ゲートの承認 | ユーザーが成果物と、マージの後のリリースの公開を承認 |

## 反映と検証の記録

Table: 検証の記録

| 対象 | 結果 | 方法 |
| --- | --- | --- |
| フェンスの検査 | キャプションを直す前は 28 か所だけが失敗し、直した後は 0 件 | `go test ./internal/doclinks` |
| キャプション | 日英 14 か所ずつ。28 か所とも欠けずに表示され、警告は 0 件 | スクリプトでの照合、GitHub の Markdown API、docsfw の pandoc フィルター |
| 文章の指摘 | 370 か所のうち 365 か所を直し、2 か所は一部を直し、3 か所は直さない。結果と理由は [261223-symmetry-followup-validation.md](261223-symmetry-followup-validation.md) | 直した担当とは別の担当による、日英の差分すべての確認 |
| 日英の構造 | 17 文書で、見出しの数と階層、表の数、コード ブロックの数が一致 | スクリプトでの照合 |
| 日本語の表記 | 指摘 0 件 | `text_style_jp.py --dry-run` |
| `BL-003` | 修正前は追加したテストが失敗し、修正後は成功。実際の `triage` は 5 件とも結果を返した | `go test`、Windows 11 での実行 |
| `BL-008` | 修正前はテストが 15 回すべて失敗し、修正後は 200 回すべて成功。実際の `ssh-pass set` の中断は、修正前は 80 回中 16 回が強制終了され、修正後は 80 回すべてが終了コード 5 | `go test`、疑似コンソール (ConPTY)、Windows 11 |
| Go の検査 | `go vet ./...` と `go test ./...` はすべて成功 | Windows 11。`internal/term` の `go vet` は Linux 向けと macOS 向けでも成功 |
| CI | 全ジョブが成功 (`f06b951`) | PR #375 |

接続のプロファイルのテスト (`internal/profile` と `cmd/backscratcher`) は、一時フォルダーに別の SID の書き込み権限があると失敗します。この PC では、権限を絞った一時フォルダーを使って実行しました。

Table: 受入条件との照合

| 番号 | 結果 |
| --- | --- |
| 1、2、4 | 適合 |
| 3 | 一部が最終仕様と異なる。キャプションの文言の差は用語の統一だけ。コード ブロックでは、最終仕様に挙げていない 2 か所を変えた (表の下を参照) |
| 5 | 適合。規範の 4 つの文書と、その repo の URL が開ける |
| 6 | 適合 |
| 7 | 適合。この PC の `go vet` と `go test`、CI の全ジョブが成功 |
| 8 | 適合 |
| 9 | 適合。`sshd_config` の例は Oracle Linux 8 の `sshd -T` で確認。sudoers の注意は公式の資料だけで確認し、実機では未確認 |
| 10 | 適合 |
| 11 | 適合 |
| 12 | 適合。残した用語の種類は [261223-symmetry-followup-validation.md](261223-symmetry-followup-validation.md#残した用語) に記載 |
| 13 | 適合。確認で見つかった問題は、コード ブロックの中の書き方 1 件を除いて直した。直した後の文は、直した担当とは別の担当には確認させず、コードとの照合と機械的な検査で確かめた |
| 14 | 適合 |
| 15 | 適合 |
| 16 | マージとリリースの後に確認 |

条件 3 で最終仕様と異なる変更は、次の 2 か所です。

- `cli-without-mcp.md` (日英): 複数のセッションで呼び出す例を、必ず失敗する `exec_run` から `fs_read` に替えた。
- `client-proxy.md`: 図の中の 2 つの名前を、本文の呼び方にそろえた。

残課題は [261223-symmetry-followup-backlog.md](261223-symmetry-followup-backlog.md) の `BL-004`〜`BL-007` の 4 件です。
