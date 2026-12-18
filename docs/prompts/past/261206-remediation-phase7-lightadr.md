<!--
生成元: agree-before-implement スキル
文書種別: 簡易 ADR (lightadr)
最終更新日時: 2026-12-06 22:11:38 JST
最終更新エージェント: kiro-cli (claude-opus-5.5) / 調整役 claude code セッション session_01KJc53TghejTcdM2Hgr8NEL
稼働 OS: Windows
上流文書: 261206-remediation-phase7-overview.md (全体管理文書)、261206-remediation-phase7-discussion.md (検討用 Markdown)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認します。存在しない場合は、この文書を単体の決定事項の記録として扱います。この文書は正式な ADR ではありません。正式な ADR への転記はユーザーが必要時に行うため、エージェントは依頼なしに転記や正式な ADR の作成・更新を行わないでください。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261206 残課題対策 第 7 期 簡易 ADR

ファイル名: `261206-remediation-phase7-lightadr.md`

この文書は、検討で得られた事実、ユーザーの選択とコメント、およびそれらに基づく決定事項を、決定 1 件ごとにまとめた簡易 ADR (Architecture Decision Record: 設計判断の記録) です。正式な ADR ではなく、対案の比較や決定の影響の評価は記載していません。  
各決定の「決定」は、方針が変わるたびに書き換え、常に最新の決定だけを示します。変更の推移は「経緯」に時系列で記録します。

「得られた事実」の「読解」は、検討の時点のコードと文書を読んで確かめたこと (実行はしていません) です。行番号はその時点のものです。

## 決定事項一覧

| 決定 ID | 題名 | 最終更新日 | 源泉 |
| --- | --- | --- | --- |
| [LADR-001](#ladr-001-対策する課題の範囲) | 対策する課題の範囲 | 2026-12-06 | [Q-001](261206-remediation-phase7-discussion.md#q-001-この案件で対策する課題)、[Q-012](261206-remediation-phase7-discussion.md#q-012-bl-120-を範囲に含めるか) |
| [LADR-002](#ladr-002-bl-115-検査するリンクの種類) | BL-115 検査するリンクの種類 | 2026-12-06 | [Q-002](261206-remediation-phase7-discussion.md#q-002-bl-115-検査するリンクの種類) |
| [LADR-003](#ladr-003-bl-115-検査の対象のファイルと記録のリンクの直し方) | BL-115 検査の対象のファイルと記録のリンクの直し方 | 2026-12-06 | [Q-003](261206-remediation-phase7-discussion.md#q-003-bl-115-検査の対象のファイル)、[Q-013](261206-remediation-phase7-discussion.md#q-013-docsprompts-past-の行き先のないリンクの扱い) |
| [LADR-004](#ladr-004-bl-115-検査の実装と実行の場所) | BL-115 検査の実装と実行の場所 | 2026-12-06 | [Q-004](261206-remediation-phase7-discussion.md#q-004-bl-115-検査の実装と実行の場所) |
| [LADR-005](#ladr-005-bl-100-所有者の検査の確かめ方) | BL-100 所有者の検査の確かめ方 | 2026-12-06 | [Q-005](261206-remediation-phase7-discussion.md#q-005-bl-100-所有者の検査の確かめ方) |
| [LADR-006](#ladr-006-bl-109-sudo-の終了の確かめ方) | BL-109 sudo の終了の確かめ方 | 2026-12-06 | [Q-006](261206-remediation-phase7-discussion.md#q-006-bl-109-sudo-の終了の確かめ方) |
| [LADR-007](#ladr-007-bl-110-svc_control-の操作の確かめ方) | BL-110 svc_control の操作の確かめ方 | 2026-12-06 | [Q-007](261206-remediation-phase7-discussion.md#q-007-bl-110-linux-の操作の確かめ方) |
| [LADR-008](#ladr-008-bl-121-中継を挟む経路の作り方) | BL-121 中継を挟む経路の作り方 | 2026-12-06 | [Q-008](261206-remediation-phase7-discussion.md#q-008-bl-121-中継を挟む経路の作り方) |
| [LADR-009](#ladr-009-bl-121-powershell-7-の導入と後片付け) | BL-121 PowerShell 7 の導入と後片付け | 2026-12-06 | [Q-009](261206-remediation-phase7-discussion.md#q-009-bl-121-powershell-7-の導入) |
| [LADR-010](#ladr-010-bl-122-案内を書く場所) | BL-122 案内を書く場所 | 2026-12-06 | [Q-010](261206-remediation-phase7-discussion.md#q-010-bl-122-案内を書く場所) |
| [LADR-011](#ladr-011-bl-120-作るディレクトリの権限) | BL-120 作るディレクトリの権限 | 2026-12-06 | [Q-011](261206-remediation-phase7-discussion.md#q-011-bl-120-作るディレクトリの権限)、[Q-012](261206-remediation-phase7-discussion.md#q-012-bl-120-を範囲に含めるか) |

## LADR-001 対策する課題の範囲

決定者: Tetsuo Honda  
最終更新日: 2026-12-06

### 背景と課題

対策元の残課題一覧 (`261206-remediation-phase6-backlog.md`) の 47 件のうち、この案件で対策する課題を決める必要がありました。ユーザーの指示は「今ある環境で扱える課題から第 7 期を始める」で、候補は 9 件 (BL-100、BL-101、BL-109、BL-110、BL-115、BL-119、BL-120、BL-121、BL-122) でした。

### 得られた事実

- 使える環境は、Hyper-V の仮想マシン test-bed (Windows 11 ビルド 26300.9974 amd64、Windows PowerShell 5.1.26100、OpenSSH_for_Windows 9.5p2、ローカルの管理者 `test-bed` だけ、`DefaultShell` は未設定)、WSL 側の副エージェント (WSL2 の Oracle Linux 8.10、`localhost/oracle-linux-8`、`-9`、`-10` からの一時的な podman のコンテナー)、ユーザーによる Windows の VS Code の操作 (頼んだ場合) です (全体管理文書の「対象と参照資料」)。
- BL-119 (VS Code スキルを実際の VS Code から確かめる) には、Windows の VS Code から一時コンテナーへの経路が要りますが、その経路は確かめられていません (対策元の記載)。
- BL-101 (OpenSSH 8.4 での ssh-pass) には OpenSSH 8.4 のクライアントが要ります。Oracle Linux 8 の OpenSSH は 8.0p1 です (第 6 期の記録)。
- Q-001 では G (BL-120) が選ばれていませんでしたが、BL-120 の方針を問う Q-011 には回答がありました。調整役が対話で確認しました。

### 決定

次の 7 件を、この案件で対策します。

- BL-100 (Windows の ownerdir の所有者の検査)
- BL-109 (sudo のコマンドの終了の未検証の範囲)
- BL-110 (svc_control の Windows の `pause`、`continue` と、Linux の `mask`、`unmask`、`reset-failed`、時間切れ)
- BL-115 (文書のリンクの検査)
- BL-120 (ツールが作るディレクトリの権限。文書の修正と、`umask 002` の接続先で作られるディレクトリの権限の確認)
- BL-121 の一部 (sshd の既定のシェルが PowerShell 7 (`pwsh`) の場合と、test-bed 自身を中継にした ProxyJump の経路)
- BL-122 (Git for Windows の `ssh` と設定ファイルの案内)

BL-121 のうち、Windows Server、arm64、ほかの OpenSSH の版、既定のシェルが bash などの場合、シェルが評価する入れ子の中継とコンテナーの経路は対象外です。BL-119、BL-101 と、ほかの 38 件は対策せず、この案件の残課題一覧へ転記します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-06 19:21 | [Q-001](261206-remediation-phase7-discussion.md#q-001-この案件で対策する課題) | A: BL-100、B: BL-109、C: BL-110、D: BL-121 の一部 (既定のシェルが PowerShell 7 の場合と、中継を挟む経路)、E: BL-115、F: BL-122 (推奨どおり) | なし | 新規に決定 (6 件) |
| 2026-12-06 19:32 | [Q-012](261206-remediation-phase7-discussion.md#q-012-bl-120-を範囲に含めるか) | C: その他 | 「BL-120 をすべて対象に」 | 決定を変更 (BL-120 を追加し 7 件。文書の修正に加えて、`umask 002` の接続先で作られるディレクトリの権限の確認を含む) |

## LADR-002 BL-115 検査するリンクの種類

決定者: Tetsuo Honda  
最終更新日: 2026-12-06

### 背景と課題

BL-115 の文書のリンクの検査で、相対リンクの先のファイル、見出しのアンカー、外部 URL のどれを確かめるかを決める必要がありました。

### 得られた事実

- 読解: `docs/ja/` の 15 文書で、相対リンクかアンカーへのリンクを含む行は約 300 行、外部 URL を含む行は 15 行です (行単位の検索による概数)。
- 前の案件 (BL-088) で見つかった誤りは、GitHub の見出しの規則に合わないアンカー (`#code-server-の拡張エージェントホストへの適用`。正しくは `#code-server-の拡張エージェント-ホストへの適用`) でした。

### 決定

相対リンクの先のファイル (ディレクトリを含む) と、アンカー (同じ文書の見出しと、別の文書の見出し) を確かめます。外部 URL は確かめません。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-06 19:21 | [Q-002](261206-remediation-phase7-discussion.md#q-002-bl-115-検査するリンクの種類) | A: 相対リンクの先のファイルと、アンカー (同じ文書の見出しと、別の文書の見出し) を確かめる (推奨どおり) | なし | 新規に決定 |

## LADR-003 BL-115 検査の対象のファイルと記録のリンクの直し方

決定者: Tetsuo Honda  
最終更新日: 2026-12-06

### 背景と課題

BL-115 の検査の対象のファイルを決める必要がありました。`docs/prompts/` の記録を対象に含めると、`AGENTS.md` が書き換えないと定める `docs/prompts/past/` の記録のリンクを直す必要が生じるため、その直し方も決める必要がありました。

### 得られた事実

- 読解: `AGENTS.md` の Documentation policy は、`README.md`、`docs/README.md`、`docs/ja/`、`docs/en/`、各 `SKILL.md` を文書とし、`docs/prompts/past/` の記録を更新しないスナップショットとしています。
- 読解: `docs/prompts/past/` には、`](../` で始まるリンクを含む行が 417 行あります (48 ファイル)。
- 調整役の行単位の検索による概数: `docs/prompts/past/` には、行き先のないファイルへのリンクが 299 か所 (9 ファイル) あり、多くは改名前の名前 (`host-shell-connect` など) を指します。アンカーの切れは数えていません。
- 読解: `.agents/skills/` の `SKILL.md` のうち 3 つに、リンクを含む行が計 14 行あります。`AGENTS.md` にも `docs/` へのリンクがあります。

### 決定

- 検査の対象は、`README.md`、`docs/README.md`、`docs/ja/`、`docs/en/`、各 `SKILL.md`、`AGENTS.md`、および `docs/prompts/` の全体 (`current/` と `past/`) です。
- `docs/prompts/past/` で行き先のないリンクは、改名と移動を追跡し (Git の履歴の改名と、既知の改名の対応)、`docs/prompts/past/` 以外に今の実体があれば、リンク先をその実体に直します。実体が見つからない場合だけ、リンクの記法をやめてインライン コードにします。
- アンカーの切れも同じ考え方で扱います。見出しが見つかればアンカーを直し、見つからなければファイルへのリンクにとどめます。
- `AGENTS.md` の「`docs/prompts/past/` の記録は更新しない」に、この書き換えを例外として書き加えます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-06 19:21 | [Q-003](261206-remediation-phase7-discussion.md#q-003-bl-115-検査の対象のファイル) | C: A (正本の文書と `AGENTS.md`) に加えて `docs/prompts/` の全体 | 「docs/prompts/past/ で行き先がない場合はコード ブロックにする。」 | 新規に決定 (補足の意味は Q-013 で確認) |
| 2026-12-06 19:32 | [Q-013](261206-remediation-phase7-discussion.md#q-013-docsprompts-past-の行き先のないリンクの扱い) | C: その他 | 「インライン コードにする。ただし、追跡の結果、prompts/past 以外に実体が存在していれば、リンクを変え、リンクが見つからない場合のみ、インライン コードにする。」 | 決定を補足 (改名の追跡とリンク先の付け替え、見つからない場合のインライン コード、アンカーの扱い、`AGENTS.md` の例外) |
| 2026-12-06 19:52 | 最終仕様の作成 | なし (エージェントの解釈) | なし | 決定を補足。インライン コードの形 (リンクの文言を残し、元のリンク先をインライン コードで添える)、同じ文書の中のアンカーで見出しが見つからない場合はインライン コードにすること、追跡した実体が `docs/prompts/past/` の中にある場合は文面どおりインライン コードにして PR の本文で別に示すことを、最終仕様で定めた (第 2 ゲートで確認) |
| 2026-12-06 20:23 | 対話での指摘 (BL-115 の作業中) | 「追跡できたらリンクを更新しろと指示した。 past/ の実体へ付け替えること。探せないものに限ってインライン コードにすると書いた。読んで」 | なし | 決定を明確化 (追跡できた実体が `docs/prompts/past/` の中にある場合も付け替える。インライン コードは実体が見つからない場合だけ) |

## LADR-004 BL-115 検査の実装と実行の場所

決定者: Tetsuo Honda  
最終更新日: 2026-12-06

### 背景と課題

BL-115 のリンクの検査を、何で実装し、CI のどこで動かすかを決める必要がありました。

### 得られた事実

- 読解: CI (`.github/workflows/ci.yml`) には、`test` (ubuntu、windows、macos の 3 つ)、`skills`、`skills-windows`、`dns-lib`、`build` のジョブがあり、`test` は `go test -count=1 -v ./...` を実行します (`ci.yml:69-71`)。
- 読解: 直接の依存は 6 つのモジュールで、`docs/ja/development.md` の「依存」の表で管理しています。
- 読解: リポジトリのスクリプトを Go のテストから動かす前例があります (`cmd/remote-hands/probe_test.go` などが `.agents/skills/remote-hands-connect/tests/*.test.sh` を実行)。

### 決定

検査は、標準ライブラリだけを使う Go のテストとして書き、`go test ./...` で動かします。新しい依存は加えません。CI の `test` ジョブの 3 つの OS と、手元の `go test` で同じ検査が動きます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-06 19:21 | [Q-004](261206-remediation-phase7-discussion.md#q-004-bl-115-検査の実装と実行の場所) | A: Go のテストとして書き、`go test ./...` で動かす (推奨どおり) | なし | 新規に決定 |

## LADR-005 BL-100 所有者の検査の確かめ方

決定者: Tetsuo Honda  
最終更新日: 2026-12-06

### 背景と課題

Windows の `ownerdir` が、ほかの利用者が所有するフォルダーを拒否することを、どの方法で確かめるかを決める必要がありました。test-bed の利用者は管理者の 1 人だけで、テスト用の別のアカウントはありません。

### 得られた事実

- 読解: `ownerdir.Ensure` (`internal/ownerdir/ownerdir.go:30`) は、既存のフォルダーを `check` (`ownerdir_windows.go:78`) で調べ、`ownerOnly` (`:120`) は、所有者が本人でも Administrators でもない場合に `belongs to another user (...)` で拒否します (`:129-131`)。拒否の条件は、所有者がどのアカウントかによりません。
- 読解: この検査は、`REMOTE_HANDS_SESSION_DIR` を指定したときのセッションの置き場所 (`internal/session/session.go:84`) と、ssh-pass の保存先 (`internal/sshpass/store.go:84`、`:140`、`:143`) で使われます。
- 読解: Windows の自動テスト (`internal/ownerdir/restrict_windows_test.go`) は、Everyone、Users、Authenticated Users への許可を加えたフォルダーの拒否だけを確かめています。

### 決定

BL-100 は、Windows の自動テストで確かめます。テストは、作ったフォルダー (とファイル) の所有者を組み込みのアカウントに書き換え、拒否されることと、フォルダーが変わらないことを確かめます。所有者を書き換える権限がない環境では、テストを飛ばします。test-bed に一時的なアカウントを作って一度だけ確かめる方法は使いません。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-06 19:21 | [Q-005](261206-remediation-phase7-discussion.md#q-005-bl-100-所有者の検査の確かめ方) | A: 自動テストにする (推奨どおり) | なし | 新規に決定 |
| 2026-12-06 19:52 | 最終仕様の作成 | なし (エージェントの解釈) | なし | 決定を補足。CI の windows-latest でテストが飛ばされた場合は、同じテストのバイナリを test-bed で実行して結果を記録すること (Q-005 の推奨理由に書いた制約)、ファイルを開く検査 (`OpenPrivate`、`OpenTrusted`) の所有者の拒否も同じテストで確かめることを、最終仕様で定めた (第 2 ゲートで確認) |

## LADR-006 BL-109 sudo の終了の確かめ方

決定者: Tetsuo Honda  
最終更新日: 2026-12-06

### 背景と課題

`exec_sudo` の終了のうち、パスワードが必要な sudo (`sudo -A` での kill)、`use_pty` が有効な sudo、`left_running` を返す経路は未検証です。どこで確かめるかを決める必要がありました。

### 得られた事実

- 読解: `exec_sudo` は、`password` があれば `sudo -A` と askpass、なければ `sudo -n` で起動し、タイムアウトとキャンセルでは同じ認証で `kill -KILL -- -<グループ>` を送ります (`internal/tools/system.go:50-63`、`internal/proc/proc.go:184`、`internal/proc/groups_unix.go:37-48`)。kill の後 4 秒 (`waitDelay` の 2 秒の 2 倍、`proc.go:67`、`:222-236`) たっても終わらなければ、`left_running` と `pid` を返します。接続の終了時は `sudo -n` で kill します (`groups_unix.go:21-33`)。
- 読解: `internal/server/sudo_kill_test.go` の 3 つのテストは、パスワードなしの sudo がないと飛ばします (`needSudo`)。CI の ubuntu-latest の手順「Test sudo with a password」は、パスワードが必要な利用者 `hstest` を作り、`TestSudoPassword` だけを実行します (`.github/workflows/ci.yml:76-84`)。
- 読解: `docs/ja/reference.md:1902` は、3 点を未検証としています。

### 決定

BL-109 は、CI の ubuntu-latest の、パスワードが必要な利用者 `hstest` の手順にテストを加えて確かめます。パスワードありのタイムアウトとキャンセル、`left_running` のテストを加え、`use_pty` は、同じ手順で sudoers に `Defaults:hstest use_pty` を加えて確かめます。以後の PR でも毎回確かめます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-06 19:21 | [Q-006](261206-remediation-phase7-discussion.md#q-006-bl-109-sudo-の終了の確かめ方) | A: CI の、パスワードが必要な利用者の手順にテストを加える (推奨どおり) | なし | 新規に決定 |
| 2026-12-06 19:52 | 最終仕様の作成 | なし (エージェントの解釈) | なし | 決定を補足。kill が askpass を通ることを確かめるために `Defaults:hstest timestamp_timeout=0` を加えること、`left_running` は `internal/proc` のテストで kill の手段を何もしないコマンドに差し替えて作ること、パスワードが必要な sudo での接続の終了時の kill は文書の制限のままとしテストしないことを、最終仕様で定めた (第 2 ゲートで確認) |
| 2026-12-06 21:29 | 対話での選択 (BL-109 の作業中に判明した不具合) | 「この案件で直す (推奨)」 | なし | 決定を変更 (テストに加えて、`proc.Run` の `left_running` の判定を直す。コードの変更を含む) |

## LADR-007 BL-110 svc_control の操作の確かめ方

決定者: Tetsuo Honda  
最終更新日: 2026-12-06

### 背景と課題

`svc_control` の操作のうち、Linux のシステム ユニットへの `mask`、`unmask`、`reset-failed`、実際のサービスでの時間切れ (`in_progress`)、Windows の `pause` と `continue` の成功は未検証です。Linux の操作をどの方法で確かめるかを決める必要がありました。

### 得られた事実

- 読解: `svc_control` は、`user: true` なら `systemctl --user`、`sudo: true` なら `sudo -n systemctl` を実行し (`internal/tools/admin_linux.go:103-108`、`:194-`)、`wait_sec` を上限に `systemctl` を動かして、時間切れなら `in_progress` を返します。
- 読解: Linux の自動テストは `--user` の `daemon-reload` だけです (`internal/tools/admin_svc_linux_test.go:11-`)。
- 読解: Windows の `pause` と `continue` は Service Control Manager へ制御を送り、目的の状態まで待ちます (`internal/tools/admin_windows.go:192-199`)。自動テストは、停止中のサービスへの `pause` の失敗だけです (`admin_svc_windows_test.go:30-`)。
- 読解: CI の ubuntu-latest では、パスワードなしの sudo が使えます (`docs/ja/reference.md:1901` の検証済み)。

### 決定

Linux 側は、CI の ubuntu-latest で、テスト専用のシステム ユニットを `/run/systemd/system` に置き、`sudo: true` で `mask`、`unmask`、`reset-failed` と時間切れを確かめます。テストは環境変数を指定したときだけ動き、CI の ubuntu-latest で指定します。終わったらユニットを消します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-06 19:21 | [Q-007](261206-remediation-phase7-discussion.md#q-007-bl-110-linux-の操作の確かめ方) | A: CI の ubuntu-latest で、テスト専用のシステム ユニットを `sudo: true` で操作する (推奨どおり) | なし | 新規に決定 |
| 2026-12-06 19:52 | 最終仕様の作成 | なし (エージェントの解釈) | なし | 決定を補足。環境変数の名前を `REMOTE_HANDS_TEST_SYSTEM_UNITS` とすること、Windows の `pause` と `continue` は Q-007 の前提に書いた予定のとおり test-bed で `LanmanServer` を使って確かめ、自動テストは加えないことを、最終仕様で定めた (第 2 ゲートで確認) |
| 2026-12-06 21:49 | 対話での選択 (test-bed の `LanmanServer` が `NOT_PAUSABLE`) | 「seclogon (推奨)」 | なし | 決定を変更 (Windows の `pause` と `continue` は `seclogon` で確かめる) |

## LADR-008 BL-121 中継を挟む経路の作り方

決定者: Tetsuo Honda  
最終更新日: 2026-12-06

### 背景と課題

BL-121 の、中継を挟む経路での connect スキルの確認を、どの経路で行うかを決める必要がありました。

### 得られた事実

- 読解: `remote.sh` は ProxyJump を扱わず、`REMOTE_HANDS_SSH_OPTS` の値をそのまま `ssh` に渡します (`.agents/skills/remote-hands-connect/scripts/remote.sh:15`、`:30`、`:105`)。
- 読解: `ps_encode` の 1 行は、引用符、`%`、`$` を含みません (`scripts/ps.sh:4-7` のコメント)。

### 決定

中継を挟む経路は、test-bed 自身を ProxyJump の中継にして (手元から test-bed を通り、test-bed の `127.0.0.1:22` へ)、`REMOTE_HANDS_SSH_OPTS` に `-o ProxyJump=test-bed` と `-o HostKeyAlias=test-bed` などを付けて確かめます。シェルが評価する入れ子の中継は確かめません。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-06 19:21 | [Q-008](261206-remediation-phase7-discussion.md#q-008-bl-121-中継を挟む経路の作り方) | A: test-bed 自身を ProxyJump の中継にする (推奨どおり) | なし | 新規に決定 |
| 2026-12-06 19:52 | 最終仕様の作成 | なし (エージェントの解釈) | なし | 決定を補足。ProxyJump の経路を、既定のシェルが PowerShell 7 の状態と、未設定 (cmd) に戻した状態の両方で確かめることを、最終仕様で定めた (第 2 ゲートで確認) |

## LADR-009 BL-121 PowerShell 7 の導入と後片付け

決定者: Tetsuo Honda  
最終更新日: 2026-12-06

### 背景と課題

BL-121 の、sshd の既定のシェルが PowerShell 7 (`pwsh`) の場合を確かめるため、test-bed に PowerShell 7 を入れるかを決める必要がありました。

### 得られた事実

- 読解: `detect.sh` は、`DefaultShell` が `pwsh` (または `pwsh.exe`) なら `shell=powershell` を出します (`.agents/skills/remote-hands-connect/scripts/detect.sh:35-37`)。対策元の記載「`pwsh` では `shell=unknown (...)` を出す」は、コードと合いません。
- 読解: `ps_encode` が作る 1 行は、既定のシェルによらず Windows PowerShell 5.1 (`powershell`) を起動します (`scripts/ps.sh:18`)。
- 第 6 期では、検証のために `DefaultShell` を変え、検証後に元の未設定へ戻しました (第 6 期の全体管理文書の経緯)。

### 決定

test-bed に PowerShell 7 を入れ、`DefaultShell` を `pwsh` にして `detect.sh`、`deploy.sh`、`probe.sh` を確かめます。検証後に `DefaultShell` を未設定に戻し、PowerShell 7 をアンインストールし、配置したファイルを削除します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-06 19:21 | [Q-009](261206-remediation-phase7-discussion.md#q-009-bl-121-powershell-7-の導入) | A: PowerShell 7 を入れて確かめ、終わったら取り除く (推奨どおり) | なし | 新規に決定 |
| 2026-12-06 22:11 | 作業中の事実 (BL-121) | なし (調整役の判断) | なし | 決定を補足 (PowerShell 7.7.0 のリリースに win-x64 の MSI がないため、SHA-256 を照合した ZIP を `C:\Program Files\PowerShell\7` に展開して入れ、後片付けでフォルダーを削除した。入れて確かめ、取り除くという決定は変えていない) |

## LADR-010 BL-122 案内を書く場所

決定者: Tetsuo Honda  
最終更新日: 2026-12-06

### 背景と課題

手元が Windows の場合に、スキルのスクリプトが使う `sh` と `ssh`、それが読む設定ファイルの案内を、どこに書くかを決める必要がありました。

### 得られた事実

- 読解: connect スキルの `SKILL.md` は、手元が Windows の場合の `sh` と `ssh` の扱いを書いていません (`.agents/skills/remote-hands-connect/SKILL.md:44` は、`~/.ssh/config` の Host 名を使えるとだけ書いています)。
- 読解: 利用ガイドは、「必要なもの」でクライアントに OpenSSH クライアントを求め (`docs/ja/user-guide.md:118`)、「接続用のスクリプト」に Windows のクライアント用の `.cmd` の例を載せています (`:264-`)。
- 第 6 期の検証の記録: Git for Windows の `sh` と `ssh` は、`HOME` の `.ssh/config` を読み、Windows のユーザー プロファイルの設定を使いませんでした。

### 決定

案内は、connect スキルの `SKILL.md` と、利用ガイド (`docs/ja/user-guide.md` と英語版) の両方に書きます。スクリプトの動作は変えません。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-06 19:21 | [Q-010](261206-remediation-phase7-discussion.md#q-010-bl-122-案内を書く場所) | A: connect スキルの `SKILL.md` と、利用ガイド (日本語版と英語版) の両方 (推奨どおり) | なし | 新規に決定 |

## LADR-011 BL-120 作るディレクトリの権限

決定者: Tetsuo Honda  
最終更新日: 2026-12-06

### 背景と課題

`transfer_push` など、ツールが親ディレクトリを作るときの権限を、どう扱うかを決める必要がありました。リファレンスは「権限 `0755` で作成する」と書き、umask の影響を書いていません。

### 得られた事実

- 読解: `transfer_push` は、接続先の `fs_write` を `make_dirs: true` で呼びます (`internal/bridge/transfer.go:438-445`)。`fs_write` は親ディレクトリを `os.MkdirAll(..., 0o755)` で作ります (`internal/tools/files.go:592-596`)。`fs_mkdir` (`internal/tools/fsops.go:40`) と、`fs_copy`、`fs_move` の `make_dirs` (`fsops.go:209-211`) も同じです。
- 読解: リファレンスは「権限 `0755` で作成する」と書き (`docs/ja/reference.md:927`、`:1024`)、ファイルの権限は「`perm` から umask の分を除いた権限」と書いています (`:950`)。
- 読解: 対策元が挙げた `internal/bridge/transfer.go:564` は、`transfer_pull` が手元に書く処理で、接続先の権限には関係しません。
- 読解: `mkdir(2)` は、指定した権限から umask の分を除いた権限でディレクトリを作ります。umask はビットを除くだけで加えないため、`0755` で作るディレクトリは `umask 002` の接続先でも `0755` のままと読めます。Q-011 の Context の「`umask 002` の接続先では 775 になります」とは異なり、BL-120 の確認で確かめます。

### 決定

ツールの動作は変えず、リファレンス (日本語版と英語版) の記述を、`0755` から umask の分を除いた権限で作る、という実際の動作に合わせます。あわせて、`umask 002` の接続先で、ツールが作るディレクトリの実際の権限を確かめます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-06 19:21 | [Q-011](261206-remediation-phase7-discussion.md#q-011-bl-120-作るディレクトリの権限) | A: 動作は変えず、文書を実際の動作に合わせる (推奨どおり) | なし | 新規に決定 (Q-001 で G が選ばれていないため、範囲は Q-012 で確認) |
| 2026-12-06 19:32 | [Q-012](261206-remediation-phase7-discussion.md#q-012-bl-120-を範囲に含めるか) | C: その他 | 「BL-120 をすべて対象に」 | 決定を補足 (文書の修正に加えて、`umask 002` の接続先で作られるディレクトリの権限の確認を行う) |
| 2026-12-06 19:52 | 最終仕様の作成 | なし (エージェントの解釈) | なし | 決定を補足。確認で期待する権限を `0755` とし、確認の結果が `0755` であれば、VS Code スキルの `SKILL.md` と `docs/ja/vscode-remote-ssh.md` (と英語版) の「`transfer_push` が `775` で作る」旨の理由の記述も実際の動作に合わせる (手順は変えない) ことを、最終仕様で定めた (第 2 ゲートで確認) |
