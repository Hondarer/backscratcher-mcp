<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-12 23:46:24 JST
最終更新エージェント: claude code (session_01KJc53TY7DWduPCcQpmDeZB)
稼働 OS: Linux (WSL)
上流文書: `261211-backlog-iteration8-backlog.md` (対策元の残課題一覧。BL-189)。削除されている場合があります。
下流文書: `261212-backlog-iteration9-discussion.md` (検討用 Markdown)、`261212-backlog-iteration9-lightadr.md` (簡易 ADR)、`261212-backlog-iteration9-design.md` (最終仕様)、`261212-backlog-iteration9-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。同一セッション内で会話の文脈が要約 (コンパクション) された後や、長い中断の後に作業を続ける場合も再開として扱います。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS と実態 (対象成果物の内容や差分、生成物、検証結果など) を照合したうえで、`← **CURRENT**` の項目 (並行作業中の待ち状態で `← **CURRENT**` がない場合は実施中 (🔁️) の項目) から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261212 残課題対策 9 全体管理

ファイル名: `261212-backlog-iteration9-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261212-backlog-iteration9-discussion.md`) に、決定事項は簡易 ADR (`261212-backlog-iteration9-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: `261212-backlog-iteration9`

検討用 Markdown の版: 8

状態: 検討中

## 作業 WBS と進捗管理

この案件の作業 WBS です。各ゲートの通過・承認および作業の進行に従って、小項目 (末端項目) 1 件ごとに着手直前と完了直後に都度この文書を更新します。決定事項は、Q を解決済みにした時点、またはユーザーが決定を明示した時点で簡易 ADR へ反映します。見送りの決定や範囲外の気付きは、生じた時点で残課題一覧 (`261212-backlog-iteration9-backlog.md`) に追記します。対策元 [261211-backlog-iteration8-backlog.md](../past/261211-backlog-iteration8-backlog.md) の BL-189 の状態と経緯も随時更新します。

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求事項の調査 (候補の調査は codex に委譲。C-1 の再現。対策元の BL-189 を「検討中」へ更新)
    - ✅ 1.2. 課題・論点の抽出と明確化のための確認項目 (Q-001〜Q-012) の作成。版 2 で Q-013〜Q-017 を追加
    - ✅ 1.3. Q&A ターンごとのユーザー回答の受付と記録 (JST 日時、Git ユーザー名または発言者)。版 1 (Q-001〜Q-012) と版 2 (Q-013〜Q-017) を記録
    - ✅ 1.4. 回答に基づく前提・制約の検証、簡易 ADR への決定事項の反映、WBS の見直し (対策元の BL-189 に合意方針を反映)
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手)
    - ✅ 2.1. 全論点に対する未解決事項および質問の解消確認
    - ✅ 2.2. 方針・前提条件の合意確定
- ✅ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ✅ 3.1. `261212-backlog-iteration9-design.md` の作成 (対策元の BL-189 に確定方針を反映)
    - ✅ 3.2. 最終仕様における受入条件と整合性の確認
    - ✅ 3.3. 対話セッションにおける最終仕様の承認の受付 (第 2 ゲート)
- ✅ 4. 承認された最終仕様に従った作業の実施 (項目は最終仕様の作成時に具体化)
    - ✅ 4.1. C-1: リンクそのものを操作するときの許可の検査 (`internal/policy`、`internal/tools`、`internal/bridge`、`docs/*/tools.md`、`docs/*/client.md`。対策元の BL-189 を完了時に更新)。PR #261 (`8e8393a`)
    - ✅ 4.2. C-2: Windows の Job Object の設定の失敗の扱い (`cmd/backscratcher/main.go`、`internal/proc`、`docs/*/development.md`)。PR #259 (`24db1b5`)
    - ✅ 4.3. C-3: sudo の呼び出しの後に残ったプロセスの検証 (CI の `sudo` ジョブ、`docs/*/development.md`)。観測は PR #262 (`921f0f9`)。4 つの組み合わせのすべてで残った。原因 (接続の終了時の `sudo -n`) をコンテナーで確認し、直し方は Q-022 で決定 (パスワードを保ち、接続の終了時に `sudo -A`)。PR-03b は PR #266 (`80e5207`)
    - ✅ 4.4. C-5: 中継 2 台以上の SSH 経路の検証 (`ssh-e2e.test.sh`、`docs/*/reference.md` など)。PR #264 (`e18eb3c`)
    - ✅ 4.5. C-4: 内部の DNS サーバーだけにある名前のフォールバックの検証 (`dns-lib.yml`、`docs/*/remote-dns.md`)。PR #263 (`1f544eb`)
    - ✅ 4.6. C-6: `session logs` の機能の追加 (`internal/session`、`docs/*/cli-without-mcp.md`)。PR #260 (`eefb201`)
    - ✅ 4.7. C-8: 帯域の狭い経路での転送の偏りの調査 (`internal/channel` など、`docs/*/port-forward.md`)。計測は PR #265。原因の調査の結果から、直し方は Q-018〜Q-020 で決定 (上限の量と窓 512[KiB]、互換は保たない)。Q-021 で、上限の値は 3 つの値で測ってから Q で決めることに決定。PR-08 は PR #267 (`2c0c56d`)。上限の値は Q-023 で 1[MiB] に決定
    - ✅ 4.8. リリース (案件の終わりに 1 回。C-1 の先行のリリースはしない。LADR-009)。`v20261212.1.0` (`1096a8a`)
    - ✅ 4.9. 正本ドキュメントおよびコード コメントへの永続的知見の反映 (最終仕様 第 10 章の 5 件が `main` にあることを確認)
    - ✅ 4.10. 局所テストおよび機械的検証 (`go vet ./...`、`go test ./...`、`make check-encoding check-modes`、`main` の CI)
    - ✅ 4.11. 受入条件への適合確認 (全作業の完了確認)
    - ✅ 4.12. 簡易 ADR の最終確認 (LADR-008 の決定を最終の値に更新、LADR-011 を追加)
    - ✅ 4.13. 残課題一覧の再構築と整理、対策元の BL-189 の最終状態の確認 (BL-190 は解消のため除外、前の案件の BL-184 を転記。BL-189 は対応済)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 対話セッションにおける成果物の承認の受付

## 対象と参照資料

対象成果物: `backscratcher` のコード (`internal/`、`cmd/`)、CI (`.github/workflows/`)、スキルのテスト (`.agents/skills/backscratcher-connect/tests/`)、文書 (`docs/ja/`、`docs/en/`、`internal/tools/help/`)

今回の対象範囲: ユーザーの指示「C-1、C-2、C-3、C-5、C-4、C-6 と C-8 を母体にして」による 7 件です。候補 C-1〜C-8 は、ユーザーの指示「次に取り組むべき内容を codex の GPT-6.3-Astra medium に依頼して検討」で codex (`gpt-6.3-astra`、reasoning effort は medium、読み取り専用) が調べ、まとめ役が根拠をコードと文書で確かめたものです。C-7 (BL-184、ユーザーの環境が要る確認) は対象外で、対策元の残課題一覧で先送りのままです。

Table: この案件の母体

| ID | 内容 | 種別 | 根拠 |
| --- | --- | --- | --- |
| C-1 | BL-189 と逆向きの問題: リンクそのものを消す、置き換える、動かすときの許可の検査 | 安全 | `internal/policy/policy.go` の `checkPath` と `resolveExisting`、`internal/tools/fsops.go`。一時ディレクトリでの再現 (Q-001) |
| C-2 | Windows で Job Object の設定に失敗した場合の扱いと、文書の保証 | 安全 | `cmd/backscratcher/main.go:289`、`internal/proc/proc_windows.go` の `KillChildrenOnExit`、`docs/ja/development.md` の終了の表 |
| C-3 | パスワードが必要な `sudo` の呼び出しの後に残ったプロセスの、接続の終了時の終了の検証 | 検証 | `docs/ja/development.md` の sudo の検証の表 (未検証の行) |
| C-4 | 接続先の内部の DNS サーバーだけにある名前のフォールバックの検証 | 検証 | `docs/ja/remote-dns.md` の検証済みの範囲 (未検証の行) |
| C-5 | 中継 2 台以上の SSH 経路での `--args-b64` の受け渡しの検証 | 検証 | `docs/ja/reference.md` の検証済みの範囲 (未検証の行) |
| C-6 | `session logs` の末尾の表示と追従 | 機能 | `internal/session/cmd.go`、`docs/ja/cli-without-mcp.md` |
| C-8 | 帯域の狭い SSH 経路での、ポート転送とファイル転送の帯域の偏り | 機能 | `docs/ja/port-forward.md` の制限と検証済みの範囲 |

書き込み可能な検討文書: この文書、検討用 Markdown (`261212-backlog-iteration9-discussion.md`)、簡易 ADR (`261212-backlog-iteration9-lightadr.md`)、残課題一覧 (この案件のものと、対策元の `261211-backlog-iteration8-backlog.md`)

参照資料と版: `main` の `29b3b8b` (リリース `v20261212.0.0` の後に、記録と知見の反映を加えたもの)

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | ユーザーの指示 (母体の 7 件)。各候補の目的は上の表。C-6 の名前は [Q-015](261212-backlog-iteration9-discussion.md#q-015-c-6-オプションの名前) で決定 |
| 範囲・境界 | 確認済み | [Q-002](261212-backlog-iteration9-discussion.md#q-002-c-1-検査を直すツールの範囲)、[Q-006](261212-backlog-iteration9-discussion.md#q-006-c-4-内部の-dns-サーバーの検証の範囲)、[Q-007](261212-backlog-iteration9-discussion.md#q-007-c-5-中継-2-台の経路のシェル)、[Q-008](261212-backlog-iteration9-discussion.md#q-008-c-5-bashzshdash-以外の-posix-のシェル)、[Q-010](261212-backlog-iteration9-discussion.md#q-010-c-8-帯域の偏りの調査の到達点) |
| 入力・根拠 | 確認済み | 上の表の根拠。C-1 は一時ディレクトリで再現 |
| 整合性・依存関係 | 確認済み | [Q-001](261212-backlog-iteration9-discussion.md#q-001-c-1-リンクそのものを操作するときの許可の検査) (許可規則の意味)、[Q-004](261212-backlog-iteration9-discussion.md#q-004-c-2-windows-で-job-object-の設定に失敗した場合の扱い) (文書の保証と実装) |
| 実現性・例外 | 確認済み | [Q-016](261212-backlog-iteration9-discussion.md#q-016-c-6-追い続ける機能の終わり方)、[Q-017](261212-backlog-iteration9-discussion.md#q-017-c-6-追い続ける機能と---previous-の組み合わせ) (C-6 の終わり方と組み合わせ)。[Q-005](261212-backlog-iteration9-discussion.md#q-005-c-3-sudo-の呼び出しの後に残ったプロセスが見つかった場合)、[Q-009](261212-backlog-iteration9-discussion.md#q-009-c-6-session-logs-に加える機能) |
| 受入条件・検証 | 確認済み | [Q-013](261212-backlog-iteration9-discussion.md#q-013-kiro-cli-のモデルを切り替える条件)、[Q-014](261212-backlog-iteration9-discussion.md#q-014-kiro-cli-のモデルを切り替えた後の範囲) (委譲先のモデルの切り替え)。[Q-003](261212-backlog-iteration9-discussion.md#q-003-c-1-の修正の先行リリース)、[Q-011](261212-backlog-iteration9-discussion.md#q-011-案件の終わりのリリース)、[Q-012](261212-backlog-iteration9-discussion.md#q-012-実装の委譲先)。受入条件は最終仕様で決める |

## 質問一覧

各 Q の本文は検討用 Markdown にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261212-backlog-iteration9-discussion.md#q-001-c-1-リンクそのものを操作するときの許可の検査) | C-1 リンクそのものを操作するときの許可の検査 | 解決済み | なし | [LADR-002](261212-backlog-iteration9-lightadr.md#ladr-002-c-1-リンクそのものを操作するときの許可の検査) |
| [Q-002](261212-backlog-iteration9-discussion.md#q-002-c-1-検査を直すツールの範囲) | C-1 検査を直すツールの範囲 | 解決済み | なし | [LADR-002](261212-backlog-iteration9-lightadr.md#ladr-002-c-1-リンクそのものを操作するときの許可の検査) |
| [Q-003](261212-backlog-iteration9-discussion.md#q-003-c-1-の修正の先行リリース) | C-1 の修正の先行リリース | 解決済み | なし | [LADR-009](261212-backlog-iteration9-lightadr.md#ladr-009-リリース) |
| [Q-004](261212-backlog-iteration9-discussion.md#q-004-c-2-windows-で-job-object-の設定に失敗した場合の扱い) | C-2 Windows で Job Object の設定に失敗した場合の扱い | 解決済み | なし | [LADR-003](261212-backlog-iteration9-lightadr.md#ladr-003-c-2-windows-で-job-object-の設定に失敗した場合の扱い) |
| [Q-005](261212-backlog-iteration9-discussion.md#q-005-c-3-sudo-の呼び出しの後に残ったプロセスが見つかった場合) | C-3 sudo の呼び出しの後に残ったプロセスが見つかった場合 | 解決済み | なし | [LADR-004](261212-backlog-iteration9-lightadr.md#ladr-004-c-3-sudo-の呼び出しの後に残ったプロセスの検証) |
| [Q-006](261212-backlog-iteration9-discussion.md#q-006-c-4-内部の-dns-サーバーの検証の範囲) | C-4 内部の DNS サーバーの検証の範囲 | 解決済み | なし | [LADR-005](261212-backlog-iteration9-lightadr.md#ladr-005-c-4-内部の-dns-サーバーの検証の範囲) |
| [Q-007](261212-backlog-iteration9-discussion.md#q-007-c-5-中継-2-台の経路のシェル) | C-5 中継 2 台の経路のシェル | 解決済み | なし | [LADR-006](261212-backlog-iteration9-lightadr.md#ladr-006-c-5-中継-2-台以上の経路の検証の範囲) |
| [Q-008](261212-backlog-iteration9-discussion.md#q-008-c-5-bashzshdash-以外の-posix-のシェル) | C-5 bash、zsh、dash 以外の POSIX のシェル | 解決済み | なし | [LADR-006](261212-backlog-iteration9-lightadr.md#ladr-006-c-5-中継-2-台以上の経路の検証の範囲) |
| [Q-009](261212-backlog-iteration9-discussion.md#q-009-c-6-session-logs-に加える機能) | C-6 session logs に加える機能 | 解決済み | なし | [LADR-007](261212-backlog-iteration9-lightadr.md#ladr-007-c-6-session-logs-に加える機能) |
| [Q-010](261212-backlog-iteration9-discussion.md#q-010-c-8-帯域の偏りの調査の到達点) | C-8 帯域の偏りの調査の到達点 | 解決済み | なし | [LADR-008](261212-backlog-iteration9-lightadr.md#ladr-008-c-8-帯域の偏りの調査の到達点) |
| [Q-011](261212-backlog-iteration9-discussion.md#q-011-案件の終わりのリリース) | 案件の終わりのリリース | 解決済み | なし | [LADR-009](261212-backlog-iteration9-lightadr.md#ladr-009-リリース) |
| [Q-012](261212-backlog-iteration9-discussion.md#q-012-実装の委譲先) | 実装の委譲先 | 解決済み | Q-013、Q-014 | [LADR-010](261212-backlog-iteration9-lightadr.md#ladr-010-実装の委譲先) |
| [Q-013](261212-backlog-iteration9-discussion.md#q-013-kiro-cli-のモデルを切り替える条件) | kiro-cli のモデルを切り替える条件 | 解決済み | Q-012 | [LADR-010](261212-backlog-iteration9-lightadr.md#ladr-010-実装の委譲先) |
| [Q-014](261212-backlog-iteration9-discussion.md#q-014-kiro-cli-のモデルを切り替えた後の範囲) | kiro-cli のモデルを切り替えた後の範囲 | 解決済み | Q-012 | [LADR-010](261212-backlog-iteration9-lightadr.md#ladr-010-実装の委譲先) |
| [Q-015](261212-backlog-iteration9-discussion.md#q-015-c-6-オプションの名前) | C-6 オプションの名前 | 解決済み | Q-009 | [LADR-007](261212-backlog-iteration9-lightadr.md#ladr-007-c-6-session-logs-に加える機能) |
| [Q-016](261212-backlog-iteration9-discussion.md#q-016-c-6-追い続ける機能の終わり方) | C-6 追い続ける機能の終わり方 | 解決済み | Q-009 | [LADR-007](261212-backlog-iteration9-lightadr.md#ladr-007-c-6-session-logs-に加える機能) |
| [Q-017](261212-backlog-iteration9-discussion.md#q-017-c-6-追い続ける機能と---previous-の組み合わせ) | C-6 追い続ける機能と --previous の組み合わせ | 解決済み | Q-009 | [LADR-007](261212-backlog-iteration9-lightadr.md#ladr-007-c-6-session-logs-に加える機能) |
| [Q-018](261212-backlog-iteration9-discussion.md#q-018-c-8-帯域の偏りの直し方) | C-8 帯域の偏りの直し方 | 解決済み | Q-010 | [LADR-008](261212-backlog-iteration9-lightadr.md#ladr-008-c-8-帯域の偏りの調査の到達点) |
| [Q-019](261212-backlog-iteration9-discussion.md#q-019-c-8-ストリームごとの窓の大きさ) | C-8 ストリームごとの窓の大きさ | 解決済み | Q-018 | [LADR-008](261212-backlog-iteration9-lightadr.md#ladr-008-c-8-帯域の偏りの調査の到達点) |
| [Q-020](261212-backlog-iteration9-discussion.md#q-020-c-8-旧版との接続での窓の扱い) | C-8 旧版との接続での窓の扱い | 解決済み | Q-018 | [LADR-008](261212-backlog-iteration9-lightadr.md#ladr-008-c-8-帯域の偏りの調査の到達点) |
| [Q-021](261212-backlog-iteration9-discussion.md#q-021-c-8-書き込みと回線の間に置く量の上限) | C-8 書き込みと回線の間に置く量の上限 | 解決済み | Q-018 | [LADR-008](261212-backlog-iteration9-lightadr.md#ladr-008-c-8-帯域の偏りの調査の到達点) |
| [Q-022](261212-backlog-iteration9-discussion.md#q-022-c-3-sudo-の呼び出しの後に残ったプロセスの直し方) | C-3 sudo の呼び出しの後に残ったプロセスの直し方 | 解決済み | Q-005 | [LADR-004](261212-backlog-iteration9-lightadr.md#ladr-004-c-3-sudo-の呼び出しの後に残ったプロセスの検証) |
| [Q-023](261212-backlog-iteration9-discussion.md#q-023-c-8-上限の値) | C-8 上限の値 | 解決済み | Q-021 | [LADR-008](261212-backlog-iteration9-lightadr.md#ladr-008-c-8-帯域の偏りの調査の到達点) |
| [Q-024](261212-backlog-iteration9-discussion.md#q-024-bl-190-をこの案件で扱う範囲) | BL-190 をこの案件で扱う範囲 | 解決済み | Q-022 | 反映済み (BL-190、PR #268) |
| [Q-025](261212-backlog-iteration9-discussion.md#q-025-bl-190-コードで対処するか) | BL-190 コードで対処するか | 解決済み | Q-024 | 反映済み (BL-190、PR #268) |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261212-backlog-iteration9-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 2 (2026-12-12 21:01 JST の保存。Q-001〜Q-017 がすべて解決済み)

最終仕様 (design.md) の合意版 (第 2 ゲート): 2026-12-12 21:06:23 JST の版 (コミット `d980926`)。2026-12-12 21:10 に承認

更新予定の成果物: 最終仕様の第 1.4 節の表 (PR-01〜PR-08、REL-01) と、各章の文書の節

受入条件: 最終仕様の各章の「受入条件」の節

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-12 16:19 | 候補の調査の依頼 | ユーザーの指示「次に取り組むべき内容を codex の GPT-6.3-Astra medium に依頼して検討。スキルを改めて読むこと」。スキルを読み直し、codex (`gpt-6.3-astra`、medium、読み取り専用) に依頼。1 回目は標準入力を待って止まったため、16:42 に止めて、標準入力を閉じて再実行 |
| 2026-12-12 16:51 | 候補の確認と案件の開始 | codex の報告 (候補 C-1〜C-8) の根拠を、まとめ役がコードと文書で確かめた。C-1 は、許可の外のリンクが許可の内を指すと書き込みの検査を通ることを、一時ディレクトリに複製したリポジトリで再現。ユーザーの指示「C-1、C-2、C-3、C-5、C-4、C-6 と C-8 を母体にして」で案件を開始。全体管理文書、検討用 Markdown (Q-001〜Q-012)、簡易 ADR (LADR-001) を作成。対策元の BL-189 を「検討中」に |
| 2026-12-12 20:58 | Q-001〜Q-012 の回答の記録と追加の Q | ユーザーが検討用 Markdown に回答を保存 (20:56)。Q-001〜Q-011 を解決済みにし、簡易 ADR に LADR-002〜LADR-010 を追加。Q-003 は推奨と違う B (先行のリリースをしない)。Q-012 は B と補足「kiro-cli の auto で。品質が悪い状態が続いたら kiro-cli の opus。」で、判定と範囲を Q-013、Q-014 で確認。C-6 の詳細を Q-015〜Q-017 で確認。検討用 Markdown を版 2 に。対策元の BL-189 に合意方針を反映 |
| 2026-12-12 21:06 | Q-013〜Q-017 の回答の記録と第 1 ゲートの通過 | ユーザーが検討用 Markdown に回答を保存 (21:01)。Q-013〜Q-017 と Q-012 を解決済みにし、LADR-007 と LADR-010 を更新。Q-014 は推奨と違う B (切り替えはその作業だけ)。未解決の Q と観点がなくなったため、第 1 ゲートを通過し、最終仕様の作成に着手 |
| 2026-12-12 21:06 | 最終仕様の作成 | `261212-backlog-iteration9-design.md` を作成 (第 1 章 共通、第 2〜8 章 C-1〜C-8、第 9 章 リリース、設計の選択 13 件)。対策元の BL-189 を「対応中」に。第 2 ゲートの承認を依頼 |
| 2026-12-12 21:10 | 第 2 ゲートの承認 | ユーザーの承認「承認」。最終仕様 (コミット `d980926`) に従って実装に着手 |
| 2026-12-12 21:41 | C-3 の観測の結果と C-8 の原因の調査、追加の Q | C-3: パスワードが必要な sudo の 4 つの組み合わせのすべてで、呼び出しの後に残ったプロセスが接続の終了後も残った (CI の `sudo` ジョブ)。原因の確認と直し方の候補の試作を kiro-cli に依頼 (コンテナーで再現)。C-8: 計測 (PR #265) で、プロセス内は公平 (約 37.5%)、実際の SSH の経路は 8.1%。kiro-cli の調査で、書き込みと回線の間のバッファーと、ストリームごとの窓 (64[KiB]) の組み合わせが原因と確認。まとめ役が窓 512[KiB] を追加で計測 (33.1%)。直し方を Q-018〜Q-020 として追加 (版 3) |
| 2026-12-12 21:44 | Q-018〜Q-020 の回答と Q-021 の追加 | ユーザーが検討用 Markdown に回答を保存 (21:43)。Q-018 は推奨と違う B (書き込みと回線の間に置く量の上限)、Q-019 は A (窓 512[KiB])、Q-020 は E (「まだ商用していないので、破壊的に更新して OK」。互換を保たず版を上げる)。LADR-008 を更新。上限の値の決め方を Q-021 として追加 (版 4) |
| 2026-12-12 21:46 | Q-021 の回答と PR-01 のマージ | Q-021 は A (3 つの値で測ってから Q で決める)。LADR-008 を更新。PR #261 (C-1) をマージ。対策元の BL-189 を対応済に |
| 2026-12-12 21:50 | PR-07 のマージと C-3 の直し方の Q | PR #265 (C-8 の計測) をマージ。C-3: kiro-cli がコンテナー (ubuntu:24.04 の従来の sudo、ubuntu:26.04 の sudo-rs) で 4 つの組み合わせを再現し、原因 (接続の終了時の `sudo -n` が、パスワードが必要な sudo で失敗) を確認。試作の 2 案はどちらも 4 つすべてで残ったプロセスを終了させた。直し方を Q-022 として追加 (版 5) |
| 2026-12-12 21:56 | Q-022 の回答 | Q-022 は A (推奨どおり)。LADR-004 を更新。PR-03b を kiro-cli に依頼 |
| 2026-12-12 22:09 | PR-03b、PR-08 の作成と Q-023 | PR #266 (C-3 の修正。手元のコンテナーで 4 つの組み合わせとも 40〜60 ms で終了)、PR #267 (C-8 の修正。1[MiB/s] で forward 39.2〜41.5%) を作成。上限の値を Q-023 として追加 (版 6)。PR-03b の作業中に見つかった文書と実装の食い違いを、残課題一覧に BL-190 として記録 |
| 2026-12-12 22:26 | PR-03b のマージ | PR #266 (C-3 の修正) の CI 14 ジョブ成功 (`sudo` ジョブで 4 つの組み合わせとも 40〜50 ms で終了) を確かめてマージ。PR #267 (C-8) も CI 14 ジョブ成功。Q-023 の回答を待ってマージする |
| 2026-12-12 22:29 | Q-023 の回答 | Q-023 は C (推奨どおり、1[MiB])。LADR-008 を更新。PR #267 の値と文書の計測値を 1[MiB] に合わせて push |
| 2026-12-12 22:30 | 最終仕様の追記 | 第 4.4 節 (C-3) と第 8.4 節 (C-8) に、Q-022 と Q-018〜Q-020、Q-023 で決まった直し方を書き、設計の選択に 14〜17 を追加 (C-3 の確かめる間隔、`job_stop` を変えないこと、C-8 の `ack` の単位、`part` フレーム)。追記の確認をユーザーに依頼 |
| 2026-12-12 22:32 | 最終仕様の追記の承認 | (代行記入) 対話での回答「承認します」。エージェントが記入した (Q-030 での指示「回答の代行記入もしておいてください」による)。第 4.4 節、第 8.4 節、設計の選択 14〜17 の追記が承認された |
| 2026-12-12 22:45 | BL-190 の問い合わせと Q-024 | ユーザーから、BL-190 をこのセッションで対処できるかの問い合わせ。コードで現状を確かめ、扱う範囲を Q-024 として追加 (版 7) |
| 2026-12-12 22:46 | PR-08 のマージ | PR #267 (C-8 の修正、上限 1[MiB]) の CI 14 ジョブ成功を確かめてマージ。これで PR-01〜PR-08 がすべてマージ済み。リリースは Q-024 の回答を待つ |
| 2026-12-12 22:49 | Q-024 の回答 | Q-024 は A。補足「より良い実装があるか Fable に相談してほしい。もしコードで対処できるならこのセッションで対処してしまいたい。」により、動作の確認を kiro-cli に、コードでの対処の相談を Fable に依頼 |
| 2026-12-12 22:58 | BL-190 の確認と Q-025 | kiro-cli がコンテナーで 4 つの組み合わせと 4 つの場面を確認 (pty でないジョブ、`use_pty` の pty のジョブ、`setsid` で root のプロセスが残る)。Fable は、パスワードなしで終了させる確実な方法はないと評価し、結果で知らせる方法を推奨。知らせる方法は pty でないジョブにしか届かないため、文書だけ直す案を推奨として Q-025 を追加 (版 8) |
| 2026-12-12 23:04 | Q-025 の回答 | Q-025 は A (推奨どおり)。補足「文章を直し、残課題にせずクローズする。」。文書の修正の PR を作る |
| 2026-12-12 23:17 | BL-190 のマージ | PR #268 の CI 14 ジョブ成功を確かめてマージ。BL-190 を対応済みにした。リリースへ進む |
| 2026-12-12 23:37 | リリースと最終確認 | `v20261212.1.0` をリリースし、チェックサム、構成証明、`--version` を確認。知見の反映、局所の検査、受入条件、簡易 ADR (LADR-008 の更新、LADR-011 の追加) を確認。残課題一覧を整理 (BL-190 を除外、前の案件の BL-184 を転記して前の案件の残課題をすべて最終の状態に)。第 3 ゲートの確認を依頼 |
| 2026-12-12 23:46 | 第 3 ゲートの承認 | (代行記入) 対話での回答「承認」。エージェントが記入した (Q-030 での指示「回答の代行記入もしておいてください」による)。成果物が承認された。前の案件 `261211-backlog-iteration8` の記録を、残課題がすべて最終の状態になったため `docs/prompts/past/` へ移動。この案件の記録は、BL-184 が未着手のため `current/` に残す |

## 反映と検証の記録

| 項目 | PR / マージ | 内容 | 検証 |
| --- | --- | --- | --- |
| PR-01 (C-1) | #261 / `8e8393a` | `policy.CheckWriteEntry` と `EntryPathArgs`。`fs_remove`、`fs_symlink`、`fs_move`、`fs_copy`、`net_request_http` の `save_to`、`transfer_pull` のリンク・ファイル・削除。レビューで、許可のルートを指すリンクを許す特例 (逆向きの問題が残る) を除去。Windows でディレクトリへのリンクの上へのファイルの改名を OS が拒むため、その場合は許可の検査だけを確かめる形にテストを修正 | 手元の Linux と Windows。CI 14 ジョブ成功 (修正の後) |
| PR-02 (C-2) | #259 / `24db1b5` | `run()` の Job Object の設定の関数を差し替え可能に。`TestRunContinuesWhenKillChildrenOnExitFails`。development.md の Windows の残留しうるケースと検証の表 | 手元の Linux と Windows (3 回)。CI 14 ジョブ成功 |
| PR-06 (C-6) | #260 / `eefb201` | `session logs` の `--tail N` と `--follow`。レビューで、状態を確かめられない場合に終了コード 1 で終える処理を追加。cli-without-mcp.md、client.md、backscratcher-cli スキル | 手元の Linux と Windows (`TestSessionLogs*` を 3 回)。CI 14 ジョブ成功 |
| PR-04 (C-5) | #264 / `e18eb3c` | `ssh-e2e.test.sh` に中継 2 台の経路 (bash → zsh → zsh、dash → dash → dash)。reference.md の行を分割し、中継 3 台以上を制限に。レビューで、手元の版 (Oracle Linux 10.2) を行に追記、shellcheck の指摘 (SC2016) を修正 | 手元の Podman 4.9.4 で `ssh-e2e.test.sh` 成功。CI 14 ジョブ成功 |
| PR-03 (C-3) | #262 / `921f0f9` | `TestSudoLeftoverAtConnectionEnd` (観測。残っても失敗にしない) と CI の `sudo` ジョブ。レビューで、root のプロセスへのシグナル 0 の EPERM を「動いている」と扱うよう修正 | CI 14 ジョブ成功。観測: 従来の sudo 1.9.15p5 と sudo-rs 0.2.13 の、`use_pty` の無効と有効の 4 つすべてで `still running after 10s` |
| PR-03b (C-3) | #266 / `80e5207` | パスワードを渡した `exec_sudo` のグループが残る間だけパスワードをメモリに保ち (約 10 秒ごとに確かめて捨てる)、接続の終了時に `sudo -A` で終了。`TestSudoLeftoverAtConnectionEnd` を、残れば失敗する形に。development.md の制限と行を検証済に | 手元のコンテナー (ubuntu:24.04 の sudo 1.9.15p5、ubuntu:26.04 の sudo-rs 0.2.13。`use_pty` の無効と有効) で 40〜60 ms で終了。CI の `sudo` ジョブで 4 つとも 40〜50 ms で終了。CI 14 ジョブ成功 |
| PR-05 (C-4) | #263 / `1f544eb` | `TestHookFallbackInternalDNS` (テストの中の DNS サーバー)、`dns-lib` ジョブの AlmaLinux 8 のコンテナーの手順、remote-dns.md の行を検証済に | 手元の almalinux:8.10 の Podman のコンテナー。CI 14 ジョブ成功 |
| PR-07 (C-8) | #265 / `3bfd9df` | `TestShareOnSlowLink` (プロセス内) と `scripts/measure-forward-share.sh` (実際の SSH の経路)、development.md の使い方 | 手元で両方を実行 (1[MiB/s]: プロセス内 約 37.5%、SSH の経路 8.1%)。CI 14 ジョブ成功 |
| PR-08 (C-8) | #267 / `2c0c56d` | `ack` フレームと上限 (`inFlightLimit`、1[MiB]。Q-023)、32[KiB] を超える MCP のメッセージの `part` フレーム、停滞の監視の対象の拡大、窓 512[KiB]、プロトコルの版 2。port-forward.md の共存の行を検証済に、development.md | 手元 (WSL2、Podman 4.9.4 の Oracle Linux 10) で 3 つの値を計測 (1[MiB/s]、16[MiB] で forward 39.2% / 40.6% / 41.5%)。CI 14 ジョブ成功 |
| BL-190 (Q-024、Q-025) | #268 / `1096a8a` | development.md (ja → en) の、終了済みのジョブへの `job_stop` が `sudo -n` を使うという記載を、実際の動作 (ジョブの中の `sudo` が終わった後に残った root のプロセスは終わらない場合と、`exec_sudo` での終了) に書き換え、検証済みの範囲に行を追加 | kiro-cli が rootless Podman 4.9.4 のコンテナー (従来の sudo 1.9.15p5、sudo-rs 0.2.13。`use_pty` の無効と有効) で 4 つの場面を確認。CI 14 ジョブ成功 |
| REL-01 | `v20261212.1.0` / `1096a8a` | `gh release create --target main`、英語と日本語のリリース ノート (更新の注意: プロトコルの版 2、C-1 の判定の変化) | タグが `main` の `1096a8a` を指すことを確認。`release.yml` 成功。`sha256sum -c SHA256SUMS` (tar.gz と zip が OK)、`gh attestation verify` (2 つとも `refs/tags/v20261212.1.0` の `release.yml`)、linux-amd64 のバイナリの `--version` が `backscratcher v20261212.1.0` |
| 最終の検査 | `main` / `1096a8a` | 知見の反映 (最終仕様 第 10 章) の確認、受入条件の確認 | 手元で `go vet ./...` (linux、windows、darwin)、`gofmt -l`、`make check-encoding check-modes`、`go test ./... -count=1` がすべて成功。`main` の CI 14 ジョブ成功 (`dns-lib` の amd64 と arm64、`sudo` の 2 つを含む) |
