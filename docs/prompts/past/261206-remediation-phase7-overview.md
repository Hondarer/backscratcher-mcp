<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-06 22:24:10 JST
最終更新エージェント: kiro-cli (claude-opus-5.5) / 調整役 claude code セッション session_01KJc53TghejTcdM2Hgr8NEL
稼働 OS: Windows
上流文書: ../past/261206-remediation-phase6-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: 261206-remediation-phase7-discussion.md (検討用 Markdown)、261206-remediation-phase7-lightadr.md (簡易 ADR)、261206-remediation-phase7-design.md (最終仕様)、261206-remediation-phase7-backlog.md (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS の `← **CURRENT**` の項目から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261206 残課題対策 第 7 期 全体管理

ファイル名: `261206-remediation-phase7-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown ([261206-remediation-phase7-discussion.md](261206-remediation-phase7-discussion.md)) に、決定事項は簡易 ADR (`261206-remediation-phase7-lightadr.md`、未作成) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: 261206-remediation-phase7

検討用 Markdown の版: 1

状態: 完了

## 作業 WBS と進捗管理

この案件の作業 WBS です。対策元は [../past/261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) です。対策する課題の範囲は [Q-001](261206-remediation-phase7-discussion.md#q-001-この案件で対策する課題) の回答で確定するため、フェーズ 4 の項目は、最終仕様の作成時に課題ごとに具体化します。対策元の対象課題は、範囲が決まった時点で「検討中」に、最終仕様の作成時に「対応中」に、各課題の完了時に「対応済み」に更新します。小項目 1 件ごとに、着手直前 (🔁️ への更新と `← **CURRENT**` の付け替え) と完了直後 (✅ への更新と親項目の状態の再判定) に更新します。

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求事項の調査 (候補の 9 件 [BL-100、BL-101、BL-109、BL-110、BL-115、BL-119、BL-120、BL-121、BL-122] の、対策元の記載と、作成時点のコードと文書の読解)
    - ✅ 1.2. 課題・論点の抽出と明確化のための確認項目 (Q-001〜Q-011) の作成と、対策元の残課題一覧のメタ情報 (下流文書) への継続案件の記録
    - ✅ 1.3. Q&A ターンごとのユーザー回答の受付と記録 (JST 日時、Git ユーザー名または発言者)
    - ✅ 1.4. 回答に基づく前提・制約の検証、簡易 ADR (`261206-remediation-phase7-lightadr.md`) への決定事項の反映、WBS の見直し (対策元の対象課題を「検討中」に更新)
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手)
    - ✅ 2.1. 全論点に対する未解決事項および質問の解消確認
    - ✅ 2.2. 方針・前提条件の合意確定 (簡易 ADR の決定事項と、根拠となった解決済み Q の回答またはユーザーの明示的な指示との一致を確認)
- ✅ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ✅ 3.1. `261206-remediation-phase7-design.md` の作成 (対策元の対象課題を「対応中」に更新)
    - ✅ 3.2. 最終仕様における受入条件と整合性の確認
    - ✅ 3.3. 対話セッションにおける最終仕様の承認の受付 (第 2 ゲート: 作業着手の合意)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. 課題ごとの変更と検証 (課題は Q-001 の回答で確定し、最終仕様の作成時に具体化。各課題の完了時に対策元の該当課題を「対応済み」に更新)
    - ✅ 4.2. 正本ドキュメント (`docs/ja/`、`docs/en/`、各 `SKILL.md`) およびコード コメントへの永続的知見の反映 (各課題の PR で実施し、ここでは漏れを確認)
    - ✅ 4.3. 受入条件への適合確認 (全作業の完了確認)
    - ✅ 4.4. 簡易 ADR (`261206-remediation-phase7-lightadr.md`) の最終確認
    - ✅ 4.5. この案件の `261206-remediation-phase7-backlog.md` の再構築と整理 (対策元の未対処の項目の転記と、対策元の最終状態の確定)
    - ✅ 4.6. 検討文書と対策元の一覧のコミットとマージ
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 対話セッションにおける成果物の承認の受付 (「承認」または「完了」の受領によるスキル完了)

## 対象と参照資料

対象成果物: 未確定 ([Q-001](261206-remediation-phase7-discussion.md#q-001-この案件で対策する課題) の回答で確定)。候補の課題にかかわるものは次のとおりです。

- BL-100: `internal/ownerdir/` (Windows のテスト)
- BL-109: `internal/server/sudo_kill_test.go`、`internal/proc/`、`.github/workflows/ci.yml`、`docs/ja/reference.md` の「終了のさせ方」(と英語版)
- BL-110: `internal/tools/admin_svc_linux_test.go`、`internal/tools/admin_svc_windows_test.go`、`.github/workflows/ci.yml`、`docs/ja/reference.md` の `svc_control` (と英語版)
- BL-121: `.agents/skills/remote-hands-connect/` (`scripts/`、`SKILL.md`)、`docs/ja/user-guide.md` の検証済みの範囲 (と英語版)
- BL-115: 新しいリンクの検査 (置き場所は Q-004 で決める)、`.github/workflows/ci.yml`、`docs/ja/development.md` の「CI」(と英語版)
- BL-122: `.agents/skills/remote-hands-connect/SKILL.md`、`docs/ja/user-guide.md` (と英語版)
- BL-120 (条件付き): `internal/tools/files.go`、`internal/tools/fsops.go`、`docs/ja/reference.md` (と英語版)
- BL-119、BL-101 (条件付き): 文書の検証済みの範囲 (`docs/ja/vscode-remote-ssh.md`、`docs/ja/ssh-password.md` と英語版)

今回の対象範囲: 未確定 (Q-001)。ユーザーの指示は「今ある環境で扱える課題から第 7 期を始める」です。

書き込み可能な検討文書: この文書、検討用 Markdown (`261206-remediation-phase7-discussion.md`)、簡易 ADR (`261206-remediation-phase7-lightadr.md`)、残課題一覧 (この案件の `261206-remediation-phase7-backlog.md` と、対策元の `../current/261206-remediation-phase6-backlog.md`)

参照資料と版: 作成時点の作業ツリーの `main` (コミットのハッシュは、git を実行していないため未記入)。対策元の残課題一覧 [../past/261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) (47 件)。リポジトリの規則 `AGENTS.md` と `docs/ja/development.md` の「設計上の約束」。

使える環境: Hyper-V の仮想マシン test-bed (Windows 11 ビルド 26300.9974 amd64、Windows PowerShell 5.1.26100、OpenSSH_for_Windows 9.5p2、ローカルの管理者 `test-bed` だけ、`DefaultShell` は未設定)、WSL 側の副エージェント (WSL2 の Oracle Linux 8.10、`localhost/oracle-linux-8`、`-9`、`-10` からの一時的な podman のコンテナー)、ユーザーによる Windows の VS Code の操作 (頼んだ場合)。

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | ユーザーの指示「p6 を承認し、p7 を開始する」。確かめていない経路の不具合を見つけ、文書の検証済みの範囲を実際に合わせる。利用者は、remote-hands とスキルを使う利用者とエージェント |
| 範囲・境界 | 確認済み | Q-001 と Q-012 で 7 件に確定 (BL-100、BL-109、BL-110、BL-115、BL-120、BL-121 の一部、BL-122)。[Q-001](261206-remediation-phase7-discussion.md#q-001-この案件で対策する課題)。BL-115 の対象のファイルは [Q-003](261206-remediation-phase7-discussion.md#q-003-bl-115-検査の対象のファイル) |
| 入力・根拠 | 確認済み | 対策元の各課題の記載と、作成時点のコードと文書を読んで照合した (行番号は Q に記載)。推定の事項は「実現性・例外」で扱う |
| 整合性・依存関係 | 確認済み | 対策元の記載とコードの食い違いが 2 点ある (BL-121: `detect.sh` は `pwsh` を `shell=powershell` とする。BL-120: 挙げられた `transfer.go:564` は `transfer_pull` の処理)。リファレンスの「権限 0755」と umask の食い違いは [Q-011](261206-remediation-phase7-discussion.md#q-011-bl-120-作るディレクトリの権限)。記録のリンクと `AGENTS.md` の規則の関係は [Q-003](261206-remediation-phase7-discussion.md#q-003-bl-115-検査の対象のファイル) |
| 実現性・例外 | 未解決 | 確かめ方は Q-005〜Q-009。確かめていない前提 (test-bed の ssh のセッションが昇格しているか、CI の windows-latest が SeRestorePrivilege を使えるか、CI の ubuntu-latest が systemd で起動しているか、test-bed に PowerShell 7 がないこと、test-bed の sshd が TCP の転送を許すか) は、作業の最初に確かめる |
| 受入条件・検証 | 未解決 | Q-002〜Q-011 の回答をもとに、最終仕様で課題ごとに定める |

## 質問一覧

各 Q の本文は検討用 Markdown にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261206-remediation-phase7-discussion.md#q-001-この案件で対策する課題) | この案件で対策する課題 | 解決済み | Q-002〜Q-011 | 簡易 ADR (LADR-001〜LADR-011) |
| [Q-002](261206-remediation-phase7-discussion.md#q-002-bl-115-検査するリンクの種類) | BL-115 検査するリンクの種類 | 解決済み | Q-001 (E)、Q-003、Q-004 | 簡易 ADR (LADR-001〜LADR-011) |
| [Q-003](261206-remediation-phase7-discussion.md#q-003-bl-115-検査の対象のファイル) | BL-115 検査の対象のファイル | 解決済み | Q-001 (E)、Q-002、Q-004 | 簡易 ADR (LADR-001〜LADR-011) |
| [Q-004](261206-remediation-phase7-discussion.md#q-004-bl-115-検査の実装と実行の場所) | BL-115 検査の実装と実行の場所 | 解決済み | Q-001 (E)、Q-002、Q-003 | 簡易 ADR (LADR-001〜LADR-011) |
| [Q-005](261206-remediation-phase7-discussion.md#q-005-bl-100-所有者の検査の確かめ方) | BL-100 所有者の検査の確かめ方 | 解決済み | Q-001 (A) | 簡易 ADR (LADR-001〜LADR-011) |
| [Q-006](261206-remediation-phase7-discussion.md#q-006-bl-109-sudo-の終了の確かめ方) | BL-109 sudo の終了の確かめ方 | 解決済み | Q-001 (B) | 簡易 ADR (LADR-001〜LADR-011) |
| [Q-007](261206-remediation-phase7-discussion.md#q-007-bl-110-linux-の操作の確かめ方) | BL-110 Linux の操作の確かめ方 | 解決済み | Q-001 (C)、Q-006 | 簡易 ADR (LADR-001〜LADR-011) |
| [Q-008](261206-remediation-phase7-discussion.md#q-008-bl-121-中継を挟む経路の作り方) | BL-121 中継を挟む経路の作り方 | 解決済み | Q-001 (D)、Q-009 | 簡易 ADR (LADR-001〜LADR-011) |
| [Q-009](261206-remediation-phase7-discussion.md#q-009-bl-121-powershell-7-の導入) | BL-121 PowerShell 7 の導入 | 解決済み | Q-001 (D)、Q-008 | 簡易 ADR (LADR-001〜LADR-011) |
| [Q-010](261206-remediation-phase7-discussion.md#q-010-bl-122-案内を書く場所) | BL-122 案内を書く場所 | 解決済み | Q-001 (F) | 簡易 ADR (LADR-001〜LADR-011) |
| [Q-011](261206-remediation-phase7-discussion.md#q-011-bl-120-作るディレクトリの権限) | BL-120 作るディレクトリの権限 | 解決済み | Q-001 (G) | 簡易 ADR (LADR-001〜LADR-011) |
| [Q-012](261206-remediation-phase7-discussion.md#q-012-bl-120-を範囲に含めるか) | BL-120 を範囲に含めるか | 解決済み | Q-001、Q-011 | 簡易 ADR (LADR-001〜LADR-011) |
| [Q-013](261206-remediation-phase7-discussion.md#q-013-docsprompts-past-の行き先のないリンクの扱い) | docs/prompts past の行き先のないリンクの扱い | 解決済み | Q-002、Q-003 | 簡易 ADR (LADR-001〜LADR-011) |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261206-remediation-phase7-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 未確定 (残懸念なし確認時に確定)

最終仕様 (design.md) の合意版 (第 2 ゲート): 2026-12-06 19:57 の版 (ユーザーの「承認。」)

更新予定の成果物: 未確定

受入条件: 未確定

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-06 15:27 | 案件の開始 | ユーザーの指示「p6 を承認し、p7 を開始する。検討は kiro-cli の opus5.5 に実施してもらってください」により、kiro-cli (claude-opus-5.5) が、全体管理文書と検討用 Markdown (Q-001〜Q-011) を作成。対象の範囲が未確定のため、対策元の課題の状態は変えていない (範囲の確定後に「検討中」へ更新する)。簡易 ADR と、対策元のメタ情報 (下流文書) への記録は未実施 |
| 2026-12-06 15:38 | 調整役の確認 | 調整役 (claude code) が下書きの事実の一部 (`detect.sh:35-37`、`MkdirAll` の箇所) と書式を確かめ、最終更新日時を記入。対策元の残課題一覧のメタ情報 (下流文書) に、この案件を記録し、BL-120 と BL-121 の記載の誤りを各項目の経緯に追記。検討用 Markdown への回答を依頼 |
| 2026-12-06 19:32 | 回答の受領 | Q-001〜Q-011 の回答 (2026-12-06 19:21:02 の保存時点) を受領。Q-001 と Q-011 の食い違いと、Q-003 の補足の意味を対話で確認し、Q-012、Q-013 として記録。範囲は 7 件。簡易 ADR と最終仕様の下書きを kiro-cli (claude-opus-5.5) に依頼する |
| 2026-12-06 19:52 | 簡易 ADR と最終仕様 | kiro-cli (claude-opus-5.5) が簡易 ADR (LADR-001〜LADR-011) と最終仕様を作成。調整役が書式と BL-120 の節を確かめ、日時を記入。全 Q が解決済みのため第 1 ゲートを通過。対策元の対象 7 件を「対応中」に更新。最終仕様の承認 (第 2 ゲート) を依頼 |
| 2026-12-06 20:01 | 第 2 ゲートの承認 | ユーザーの「承認。」を受領。BL-120 の確認の結果が `0755` の場合に VS Code スキルの理由の記述を直すことも、承認の依頼に含めていた。BL-115 から着手 |
| 2026-12-06 20:23 | BL-115 の完了 | PR #112 をマージ (CI の全ジョブが成功、3 つの OS で `TestRepositoryLinks` が成功)。書き換えの前は 299 件が失敗 (すべて `docs/prompts/past/` の `no such file`)。288 件は記録の current/ から past/ への移動、10 件は host-shell から remote-hands への改名で付け替え、削除されたファイルへの 1 件だけインライン コードにした。調整役は当初、Q-013 の回答を狭く読み、past/ の中への付け替えを対話で確認した。ユーザーの回答「追跡できたらリンクを更新しろと指示した。 past/ の実体へ付け替えること。探せないものに限ってインライン コードにすると書いた。読んで」により、Q-013 の回答のとおり付け替えた (最終仕様の BL-115 の 5 の扱いを、この回答で置き換える)。GitHub が表示するアンカーと検査の規則を 6 文書の 410 件で比べ、すべて一致した |
| 2026-12-06 20:32 | BL-122 の完了 | PR #113 をマージ (CI の全ジョブが成功)。手元の Windows 11 で、Git for Windows の OpenSSH_10.6p1 と OpenSSH_for_Windows 9.5p2 の `ssh -G test-bed` を比べた。`HOME` が違うと Git for Windows の `ssh` は Host の設定を使わず、`HOME` を `%USERPROFILE%` にすると一致した。調整役が test-bed 用に書いた `WarnWeakCrypto` が Windows の OpenSSH で `Bad configuration option` になったため、利用者の `~/.ssh/config` の test-bed の Host の設定 (調整役が加えたもの) に `IgnoreUnknown WarnWeakCrypto` を加え、文書にもこの対処を書いた |
| 2026-12-06 20:52 | BL-100 の完了 | PR #114 をマージ (CI の全ジョブが成功)。3 つのテストは CI の windows-latest で飛ばされずに成功し、test-bed (昇格した管理者) でも成功した。権限のない手元では飛ばされる。`ssh-password.md` の行は、ssh-pass が使う `Ensure`、`Verify`、`OpenPrivate` に合わせて書いた (`OpenTrusted` は経路プロキシのパスワード ファイルが使う) |
| 2026-12-06 20:52 | BL-120 の確認の受領 | 副エージェントの報告: Oracle Linux 8.10 の一時コンテナー (Podman 4.9.4、remote-hands b9b2fbc) で、`fs_write`、`fs_mkdir`、`fs_copy`、`fs_move` の `make_dirs` と `transfer_push` が作るディレクトリは、umask 002 と 022 で 755、027 で 750。シェルの `mkdir -p` だけが umask 002 で 775。`transfer_push` は手元のディレクトリの権限を引き継がない。読解どおりのため、最終仕様のとおり文書を直す (VS Code スキルの理由の記述を含む)。一時コンテナーは削除済み |
| 2026-12-06 21:01 | BL-120 の完了 | PR #115 をマージ (CI の全ジョブが成功)。リファレンス (日本語版と英語版) の 5 か所を、Linux では `0755` から umask を除いた権限、Windows では親フォルダーの継承と直した。VS Code スキルの `SKILL.md` と `vscode-remote-ssh.md` の理由の記述を、シェルの `mkdir` だけが `775` を作ると直した (手順は変えない) |
| 2026-12-06 21:29 | BL-109 の不具合の判明と対処 | 新しいテスト `TestSudoLeftRunning` が CI の ubuntu と macOS で失敗し、不具合が判明した: sudo 経由の kill が失敗すると、`exec.Cmd` が `WaitDelay` の後に sudo 自身を終了させ、root のコマンドが動いたまま `left_running` なしの `exit_code: -1` を返す。最終仕様の前提「利用者は自分の sudo のプロセスにシグナルを送れない」は外れていた。最終仕様のとおり作業を止めて確認し、ユーザーの選択「この案件で直す (推奨)」により、`proc.Run` が昇格したコマンドのタイムアウトとキャンセルの後にプロセス グループを確かめ、残っていれば `left_running` と `pid` を返すよう直した |
| 2026-12-06 21:29 | BL-109 の完了 | PR #116 をマージ (CI の全ジョブが成功)。ubuntu-latest の sudo は sudo-rs 0.2.13。パスワードが必要な sudo での認証、タイムアウトとキャンセルの終了、`left_running` のテストが、`use_pty` なしとありの 2 回とも成功。sudo-rs が `timestamp_timeout` と `use_pty` を適用したかは個別には確かめていない (文書にも記載)。パスワードが必要な sudo での接続の終了時の終了と、`pty` のジョブからの sudo は未検証のまま |
| 2026-12-06 21:49 | BL-110 の完了 | PR #117 をマージ (CI の全ジョブが成功)。`TestSvcControlSystemUnit` は CI の ubuntu-latest (systemd 259) で飛ばされずに成功。test-bed の `LanmanServer` は `NOT_PAUSABLE` だったため、最終仕様のとおり確認し、ユーザーの選択「seclogon (推奨)」により `seclogon` で `pause` と `continue` を確かめた (`paused`、`running` に戻った)。test-bed に置いた実行ファイルは削除済み |
| 2026-12-06 22:11 | 記録の整理 | 4.2〜4.5 を完了。残課題一覧 (44 件) を作成し、phase6 の記録を `past/` へ移した。記録のブランチ `docs/remediation-phase7-records` で PR を作る |
| 2026-12-06 22:24 | 記録の PR | PR #119 をマージ (CI の全ジョブが成功)。phase7 の記録を追加し、phase6 の記録を `past/` へ移して、`internal/doclinks` が報告した 54 件のリンクを移した先へ付け替えた |
| 2026-12-06 22:24 | 第 3 ゲートの承認 | 成果物、検証の結果、最終仕様との差分、残課題 (44 件) を提示し、ユーザーの「承認」を受領。案件を完了とした。残課題一覧に未対策の項目があるため、この案件の記録は `current/` に残す |

## 反映と検証の記録

### 課題ごとの PR と検証

Table: 課題ごとの PR と検証

| 課題 | PR | 自動テスト (変更前で失敗することの確認) | 実機・実環境の検証 |
| --- | --- | --- | --- |
| BL-115 | #112 | `internal/doclinks` の単体テストと `TestRepositoryLinks`。書き換えの前は 299 件で失敗 | GitHub が表示するアンカーと 6 文書の 410 件を比べ、すべて一致 |
| BL-122 | #113 | なし (文書) | 手元の Windows 11 で、Git for Windows の OpenSSH_10.6p1 と OpenSSH_for_Windows 9.5p2 の `ssh -G` |
| BL-120 | #115 | なし (文書) | Oracle Linux 8.10 の一時コンテナー (副エージェント)。umask 002 と 022 で 755、027 で 750 |
| BL-100 | #114 | `owner_windows_test.go` の 3 件。コードを変えないため変更前でも成功 (見込みどおり) | CI の windows-latest と test-bed で飛ばされずに成功 |
| BL-109 | #116 | `TestSudoLeftRunning` が変更前のコードで ubuntu と macOS で失敗 (不具合)。直した後に成功 | CI の ubuntu-latest (sudo-rs 0.2.13)、パスワードあり、`use_pty` なしとあり |
| BL-110 | #117 | `TestSvcControlSystemUnit`。コードを変えないため変更前でも成功 (見込みどおり) | CI の ubuntu-latest (systemd 259)。test-bed の `seclogon` で `pause` と `continue` |
| BL-121 | #118 | なし (文書) | test-bed で、既定のシェルが PowerShell 7.7.0 の直接の経路と ProxyJump の経路、cmd の ProxyJump の経路 |

各 PR は、CI の全ジョブが成功してからマージし、ブランチを削除しました。既知の不安定なテストの再発は、第 6 期を閉じる PR #111 の BL-106 の 1 件だけで、この案件の PR では再発はありませんでした。test-bed は作業の前の状態 (`DefaultShell` が未設定、PowerShell 7 がない、作業の配置物がない) に戻しました。副エージェントの一時コンテナー (rh-bl120) は削除済みです (副エージェントの報告)。

### 知見の反映の確認 (4.2)

Table: 知見の反映の確認

| 知見 | 反映先 | 結果 |
| --- | --- | --- |
| 文書のリンクの検査 (対象、確かめるもの、アンカーの規則) | `docs/ja/development.md` (と英語版) の「CI」と「ソースの構成」、`internal/doclinks` のコメント | 反映済み (PR #112) |
| `docs/prompts/past/` で許す変更 | `AGENTS.md` | 反映済み (PR #112) |
| Windows の手元の 2 つの `ssh` と設定ファイル、`IgnoreUnknown` はファイルの先頭 | `docs/ja/user-guide.md` (と英語版)、connect スキルの `SKILL.md` | 反映済み (PR #113、#118) |
| ツールが作るディレクトリの権限 | `docs/ja/reference.md` (と英語版)、VS Code スキルの説明 | 反映済み (PR #115) |
| 機械の設定を変えるテストは環境変数を指定したときだけ動かす | `docs/ja/development.md` (と英語版) の「テスト」 | 反映済み (PR #117) |
| sudo の終了の検証の範囲と `left_running` の判定 | `docs/ja/reference.md` (と英語版) の「終了のさせ方」、`proc.go` のコメント | 反映済み (PR #116) |
| `shell=powershell` は PowerShell 7 も表す | `docs/ja/user-guide.md` (と英語版)、connect スキルの `SKILL.md` | 反映済み (PR #118) |

### 受入条件への適合 (4.3)

- PR: 7 本 (#112〜#118) がすべてマージされ、ブランチは削除済み。CI の全ジョブが成功した。
- BL-115: 書き換えの前に 299 件で失敗し、書き換えの後に CI の 3 つの OS で成功した。書き換えの一覧は PR #112 の本文にある。
- BL-100、BL-109、BL-110: 対象の環境で飛ばされずに成功した。
- BL-120、BL-110 の Windows、BL-121: 確認を行い、結果を文書の検証済みの範囲と PR の本文に書いた。確かめられなかった範囲は「未検証」と書き、BL-123〜BL-126 に記録した。
- test-bed は作業の前の状態に戻り、一時コンテナーは削除済み。
- 知見の反映: 上の表のとおり。
- 対策元の一覧: 対象の 7 件を対応済みにし、範囲外の 40 件を、この案件の残課題一覧へ転記した。

### 最終仕様との差分

- BL-115: `docs/prompts/past/` の記録どうしのリンクも、ユーザーの指摘により、`past/` の中の今の実体へ付け替えた (最終仕様の 5 の扱いを置き換え。LADR-003)。
- BL-109: テストで不具合が見つかり、ユーザーの判断で `proc.Run` を直した (コードの変更を含む。LADR-006)。最終仕様の前提「利用者は自分の sudo のプロセスにシグナルを送れない」は外れていた。
- BL-110: Windows は `LanmanServer` ではなく `seclogon` で確かめた (ユーザーの選択。LADR-007)。
- BL-121: PowerShell 7 は MSI ではなく ZIP で入れた (LADR-009)。BL-122 の文書の `IgnoreUnknown` の置き場所を、この PR で直した。

### 簡易 ADR の最終確認 (4.4)

LADR-001〜LADR-011 と、根拠の Q の回答、実装が一致することを確認した。作業中の判断を、LADR-003、LADR-006、LADR-007、LADR-009 の経緯に追記した。

### 残課題一覧の再構築 (4.5)

[261206-remediation-phase7-backlog.md](261206-remediation-phase7-backlog.md) を作成した。対策元の未対処の 40 件と、この案件で判明した 4 件 (BL-123〜BL-126) の計 44 件。対策元の全項目が対応済みか転記済みになったため、`261206-remediation-phase6-*` の 5 件を `docs/prompts/past/` へ移し、記録の間のリンクを直した (BL-115 の検査で確かめた)。

未着手。作業後の対応箇所、検証結果、未完了項目を記録します。
