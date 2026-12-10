<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-02 08:10:45 JST
最終更新エージェント: kiro (Kiro CLI) / セッション ID: sess_53d7b694-2e8f-47a4-9d03-85114a0f93cb
稼働 OS: Linux (WSL)
下流文書: `261202-remote-hands-rename-discussion.md` (検討用 Markdown)、`261202-remote-hands-rename-lightadr.md` (簡易 ADR)、`261202-remote-hands-rename-design.md` (最終仕様)、`261202-remote-hands-rename-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS の `← **CURRENT**` の項目から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261202 remote-hands 改名 全体管理

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261202-remote-hands-rename-discussion.md`) に、決定事項は簡易 ADR (`261202-remote-hands-rename-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: 261202-remote-hands-rename

検討用 Markdown の版: 6

状態: 成果物承認待ち

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。  
小項目 1 件ごとに、着手直前と完了直後にこの文書を更新します。第 4 章の項目は Q&A の回答に応じて見直します (括弧内の Q は、その項目の要否や内容を決める質問です)。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求事項の調査 (旧名の出現箇所、派生形、CI、リリース、GitHub の状態、リポジトリ外の参照)
    - ✅ 1.2. 確認項目 [Q-001](261202-remote-hands-rename-discussion.md#q-001-コマンドと製品の呼称) から [Q-011](261202-remote-hands-rename-discussion.md#q-011-検討文書の完了後の配置) の作成 (版 1)
    - ✅ 1.3. 版 1 の回答の受付と記録 (Q-001 から Q-011、Tetsuo Honda、2026-12-02 07:24 JST)
    - ✅ 1.4. 版 1 の回答の検証、簡易 ADR (LADR-004 から LADR-009) への反映、作業 WBS の見直し、追加の確認項目 [Q-012](261202-remote-hands-rename-discussion.md#q-012-作業の基点) から [Q-016](261202-remote-hands-rename-discussion.md#q-016-リリースの公開手順) の作成 (版 2)
    - ✅ 1.5. 版 2 の回答の受付と記録 (Q-012 から Q-016、Tetsuo Honda、2026-12-02 07:29 JST)
    - ✅ 1.6. 版 2 の回答の検証、簡易 ADR (LADR-006、LADR-007) への反映、作業 WBS の見直し (版 3)
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート)
    - ✅ 2.1. 全論点の未解決事項と質問の解消確認
    - ✅ 2.2. 簡易 ADR の決定と根拠の一致確認、合意版の確定
- ✅ 3. 最終仕様の作成と承認の受付
    - ✅ 3.1. `261202-remote-hands-rename-design.md` の作成 (変換表、対象と除外、作業手順、検証手順、GitHub リネームとリリースの手順)
    - ✅ 3.2. 最終仕様の受入条件と整合性の確認 (LADR-001 から LADR-009 の決定が最終仕様に反映されていることを確認)
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート。Tetsuo Honda、2026-12-02 07:36 JST)
- ⚠️ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. 作業の基点の準備と作業ブランチ `feature/rename-remote-hands` の作成 (ユーザーが編集した `AGENTS.md` と `docs/prompts/past/README.md` を退避して早送り後に戻す)
    - ✅ 4.1a. ユーザーが編集した `AGENTS.md` と `docs/prompts/past/README.md` のコミット (改名のコミットより前に、別のコミットとして PR に含める)
    - ✅ 4.2. ディレクトリ名とファイル名の `git mv` (`cmd/host-shell`、`.agents/skills/host-shell-*`、旧名を含むパス。実行権限 100755 の維持を確認)
    - ✅ 4.3. Go モジュール パスと import の置換 (`go.mod`、`github.com/hondarer/host-shell-mcp`)
    - ✅ 4.4. Go ソースの置換 (`cmd/`、`internal/`。実行ファイル名、環境変数、パス、通知名、識別子)
    - ✅ 4.5. ビルドと CI 定義の置換 (`Makefile`、`.gitignore`、`internal/remotedns/assets/preload.c`、`.github/workflows/*.yml`)
    - ✅ 4.6. スキルの置換 (`.agents/skills/*` の `SKILL.md`、スクリプト、テスト、既定設定、パッケージ定義)
    - ✅ 4.7. 文書の置換 (`docs/ja/` を先に、続いて `docs/en/`、`README.md`、`docs/README.md`、`AGENTS.md`)
    - ✅ 4.8. 旧名の検査 (`git grep` で旧名の全派生形が `docs/prompts/past/` と本案件の検討文書以外に 0 件)
    - ✅ 4.9. ビルドとテスト (`make vet`、`make test`、`make dist`、スキルのテスト)
    - ✅ 4.10. ローカル コンテナーでの接続確認 (bridge 経由のツール呼び出し、`remote-hands session`、`--remote-dns`)
    - ✅ 4.11. コミット (改名とファイル内容の置換を分ける)、push、PR の作成と CI の確認
    - ✅ 4.12. ユーザーの対話での指示の後、`gh pr merge --merge` でマージ (2026-12-02 に指示を受領)
    - ✅ 4.13. GitHub リポジトリのリネーム (`gh repo rename remote-hands-mcp`。実行直前に対話で確認)
    - ⚠️ 4.14. `git remote set-url` と、新 URL、旧 URL のリダイレクト、Go モジュール パスの確認 (未確認: `GOPROXY=direct` での取得が失敗。proxy.golang.org 経由では解決を確認済み。扱いは第 3 ゲートでユーザーに確認。残課題 BL-001)
    - ✅ 4.15. リリースの作成 (タグ名は Q-014、リリース ノートは Q-015、公開手順は Q-016)
    - ✅ 4.16. リリースの添付物の確認 (`remote-hands-mcp-<version>-bin.zip`、`.tar.gz`)
    - ✅ 4.17. 受入条件への適合確認
    - ✅ 4.18. 簡易 ADR の最終確認
    - ✅ 4.19. 残課題一覧 (`261202-remote-hands-rename-backlog.md`) の再構築と整理
- 🔁️ 5. 成果物の承認の受付 (第 3 ゲート)
    - 🔁️ 5.1. 成果物・検証結果・残課題の提示 (ローカル作業ディレクトリとエージェント設定の変更手順の案内を含む) ← **CURRENT**
    - ⏸️ 5.2. 成果物の承認の受付
    - ⏸️ 5.3. 検討文書の `docs/prompts/past/` への移動 (別のコミット、作業ブランチと PR、ユーザーの指示の後にマージ。残課題一覧に未解決の項目がなければ移し、残っていれば current に残す。[Q-017](261202-remote-hands-rename-discussion.md#q-017-検討文書を移す条件)。BL-001 が残るため current に残す見込み。current に残す場合のコミットは [Q-018](261202-remote-hands-rename-discussion.md#q-018-検討文書のコミット))

## 対象と参照資料

対象成果物: リポジトリ `host-shell-mcp` の追跡ファイル全体 (ファイル名とディレクトリ名を含む)、GitHub リポジトリ `Hondarer/host-shell-mcp` の名前

今回の対象範囲: 旧名 `host-shell` とその派生形の `remote-hands` 系への置換 (内部の名前を含む)、GitHub リポジトリのリネーム、改名後のリリースの作成。`docs/prompts/past/`、本案件の検討文書、利用者の環境に残る旧名の配置物、ローカル作業ディレクトリとエージェント設定は対象外です。

書き込み可能な検討文書: この文書、`261202-remote-hands-rename-discussion.md`、`261202-remote-hands-rename-lightadr.md`

参照資料と版:

- 調査時の手元の `main` のコミット `9c7d34e` (Merge pull request #10 from Hondarer/feature/cli-followup)
- `origin/main` のコミット `5023d36` (2026-12-02 07:25 JST の `git fetch` 時点。手元の `main` より 8 コミット新しい。作業の基点は Q-012 で確認中)
- [AGENTS.md](../../../AGENTS.md)、[docs/ja/development.md](../../ja/development.md) (`9c7d34e` と `5023d36` の両方を確認。`5023d36` では AGENTS.md にファイルの文字コードとビルド出力の節が追加されている)
- 最新リリース `v20261129.0.0`
- GitHub のリポジトリ情報 (`gh repo view`、2026-12-02 07:20 JST 時点)

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | 依頼 (目的が伝わる名前への改名)、[LADR-001](261202-remote-hands-rename-lightadr.md#ladr-001-改名先と互換性) |
| 範囲・境界 | 確認済み | [Q-001](261202-remote-hands-rename-discussion.md#q-001-コマンドと製品の呼称)、[Q-002](261202-remote-hands-rename-discussion.md#q-002-派生形の変換規則)、[Q-003](261202-remote-hands-rename-discussion.md#q-003-過去の作業記録の扱い)、[Q-004](261202-remote-hands-rename-discussion.md#q-004-旧名の配置物の扱い)、[Q-005](261202-remote-hands-rename-discussion.md#q-005-新しいリリースの作成)、[Q-007](261202-remote-hands-rename-discussion.md#q-007-ローカル作業ディレクトリの改名) |
| 入力・根拠 | 確認済み | 作業の基点を `origin/main` (`5023d36`) とし、件数を再集計 ([Q-012](261202-remote-hands-rename-discussion.md#q-012-作業の基点)) |
| 整合性・依存関係 | 確認済み | [Q-003](261202-remote-hands-rename-discussion.md#q-003-過去の作業記録の扱い) (AGENTS.md に合わせて過去の記録を除外)、[Q-011](261202-remote-hands-rename-discussion.md#q-011-検討文書の完了後の配置)、[Q-015](261202-remote-hands-rename-discussion.md#q-015-リリース-ノートの内容) (リリース ノートは文書規定の対象外) |
| 実現性・例外 | 確認済み | [Q-013](261202-remote-hands-rename-discussion.md#q-013-pr-のマージ方式)、[Q-014](261202-remote-hands-rename-discussion.md#q-014-リリースのタグ名)、[Q-016](261202-remote-hands-rename-discussion.md#q-016-リリースの公開手順) |
| 受入条件・検証 | 確認済み | [Q-010](261202-remote-hands-rename-discussion.md#q-010-検証の範囲) (受入条件は最終仕様で確定) |

## 質問一覧

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261202-remote-hands-rename-discussion.md#q-001-コマンドと製品の呼称) | コマンドと製品の呼称 | 解決済み | Q-002 | LADR-004 |
| [Q-002](261202-remote-hands-rename-discussion.md#q-002-派生形の変換規則) | 派生形の変換規則 | 解決済み | Q-001、Q-003、Q-012 | LADR-004 |
| [Q-003](261202-remote-hands-rename-discussion.md#q-003-過去の作業記録の扱い) | 過去の作業記録の扱い | 解決済み | Q-002 | LADR-005 |
| [Q-004](261202-remote-hands-rename-discussion.md#q-004-旧名の配置物の扱い) | 旧名の配置物の扱い | 解決済み | Q-002、Q-005、Q-015 | LADR-005 |
| [Q-005](261202-remote-hands-rename-discussion.md#q-005-新しいリリースの作成) | 新しいリリースの作成 | 解決済み | Q-004、Q-014、Q-015、Q-016 | LADR-007 |
| [Q-006](261202-remote-hands-rename-discussion.md#q-006-github-リネームの実施順序) | GitHub リネームの実施順序 | 解決済み | Q-008、Q-009 | LADR-006 |
| [Q-007](261202-remote-hands-rename-discussion.md#q-007-ローカル作業ディレクトリの改名) | ローカル作業ディレクトリの改名 | 解決済み | なし | LADR-005 |
| [Q-008](261202-remote-hands-rename-discussion.md#q-008-作業ブランチと-pr) | 作業ブランチと PR | 解決済み | Q-006、Q-009、Q-012 | LADR-006 |
| [Q-009](261202-remote-hands-rename-discussion.md#q-009-pr-のマージの実施者) | PR のマージの実施者 | 解決済み | Q-006、Q-008、Q-013 | LADR-006 |
| [Q-010](261202-remote-hands-rename-discussion.md#q-010-検証の範囲) | 検証の範囲 | 解決済み | なし | LADR-008 |
| [Q-011](261202-remote-hands-rename-discussion.md#q-011-検討文書の完了後の配置) | 検討文書の完了後の配置 | 解決済み | Q-008、Q-013 | LADR-009 |
| [Q-012](261202-remote-hands-rename-discussion.md#q-012-作業の基点) | 作業の基点 | 解決済み | Q-002、Q-008 | LADR-006 |
| [Q-013](261202-remote-hands-rename-discussion.md#q-013-pr-のマージ方式) | PR のマージ方式 | 解決済み | Q-009、Q-011 | LADR-006 |
| [Q-014](261202-remote-hands-rename-discussion.md#q-014-リリースのタグ名) | リリースのタグ名 | 解決済み | Q-005 | LADR-007 |
| [Q-015](261202-remote-hands-rename-discussion.md#q-015-リリース-ノートの内容) | リリース ノートの内容 | 解決済み | Q-004、Q-005、Q-016 | LADR-007 |
| [Q-016](261202-remote-hands-rename-discussion.md#q-016-リリースの公開手順) | リリースの公開手順 | 解決済み | Q-005、Q-015 | LADR-007 |
| [Q-017](261202-remote-hands-rename-discussion.md#q-017-検討文書を移す条件) | 検討文書を移す条件 | 解決済み | Q-011 | LADR-009 |
| [Q-018](261202-remote-hands-rename-discussion.md#q-018-検討文書のコミット) | 検討文書のコミット | 未回答 | Q-011、Q-017 | 未反映 |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261202-remote-hands-rename-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 3 (Q-001 から Q-016 がすべて解決済み)

最終仕様 (design.md) の合意版 (第 2 ゲート): 2026-12-02 07:35 JST 版 (2026-12-02 07:36 JST に承認)

更新予定の成果物: 最終仕様に記載

受入条件: 最終仕様に記載 (受入条件 1 から 7 をすべて満たすことを確認。7 の `docs/prompts/past/README.md` の変更はユーザーの指示による)

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-02 07:21 | 案件の開始 | 全体管理文書、検討用 Markdown (版 1、Q-001 から Q-011)、簡易 ADR (LADR-001 から LADR-003) を作成 |
| 2026-12-02 07:24 | 版 1 の回答の受領 | Q-001 から Q-011 を解決済みにし、簡易 ADR に LADR-004 から LADR-009 を追加 |
| 2026-12-02 07:25 | 作業の基点の不一致を検出 | `git fetch` で手元の `main` が `origin/main` より 8 コミット古いことを確認。Q-012 を追加 |
| 2026-12-02 07:27 | 作業 WBS の見直しと版 2 の提示 | リリースの作業 (4.15、4.16) を追加。Q-012 から Q-016 を追加 |
| 2026-12-02 07:29 | 版 2 の回答の受領 | Q-012 から Q-016 を解決済みにし、LADR-006 と LADR-007 を更新 |
| 2026-12-02 07:31 | 第 1 ゲートの通過 | 全 Q が解決済みで、6 観点がすべて確認済み。最終仕様の作成に着手 |
| 2026-12-02 07:35 | 最終仕様の作成 | `261202-remote-hands-rename-design.md` を作成し、第 2 ゲートの承認を依頼 |
| 2026-12-02 07:36 | 第 2 ゲートの通過 | 最終仕様の承認を受領。ユーザーが編集した `AGENTS.md` と `docs/prompts/past/README.md` を本案件の作業に含める指示を受領 ([LADR-010](261202-remote-hands-rename-lightadr.md#ladr-010-ユーザーの編集の取り込み)) |
| 2026-12-02 07:37 | 作業 WBS の見直しと版 4 の提示 | 4.1a を追加。AGENTS.md の新しい規定と Q-011 の食い違いについて Q-017 を追加 (5.3 だけに影響するため、第 4 章の作業は継続) |
| 2026-12-02 07:54 | 版 4 の回答の受領 | Q-017 を解決済みにし、LADR-009 の移す条件を変更 |
| 2026-12-02 07:55 | PR のマージ | ユーザーの指示で PR #12 を `gh pr merge --merge` でマージ (マージ コミット `ca98221`)。リネームの最終確認待ち |
| 2026-12-02 07:59 | GitHub リネーム | ユーザーの指示で `gh repo rename remote-hands-mcp` を実行し、`origin` の URL を変更 |
| 2026-12-02 08:03 | リリースの下書き | `v20261202.0.0` の下書きを作成。残課題一覧に BL-001 を追加。公開の指示待ち |
| 2026-12-02 08:05 | リリースの公開 | ユーザーの指示で `v20261202.0.0` を公開し、添付物を確認 |
| 2026-12-02 08:08 | 第 3 ゲートの提示 | 成果物と検証結果を提示。4.14 は要注意 (BL-001)。検討文書を current に残す場合のコミットについて Q-018 を追加 |

## 反映と検証の記録

作業ブランチ `feature/rename-remote-hands` (基点 `origin/main` の `5023d36`)、PR [#12](https://github.com/Hondarer/host-shell-mcp/pull/12)。

| コミット | 内容 |
|---|---|
| `0c1dddd` | ユーザーが編集した `AGENTS.md` と `docs/prompts/past/README.md` |
| `66417d1` | 6 ディレクトリの `git mv` (51 ファイル、内容の変更なし) |
| `75b5143` | 変換表による内容の置換 (211 ファイル) |

Table: 作業ブランチのコミット

ローカルの検証環境: Linux (WSL2、カーネル 6.6.87.2)、x86_64、Go 1.27.4 (`/tmp/go`)、Node.js、podman、コンテナー `docker.io/library/oraclelinux:9` (Oracle Linux Server 9.8)。

| 項目 | 結果 |
|---|---|
| 旧名の検査 (内容) | 0 行。英語の一般名詞 `jump host shell` の 2 箇所は製品名ではないため対象外 |
| 旧名の検査 (パス) | 0 行 |
| 実行権限 | `.agents/skills` の `.sh` はすべて 100755 |
| `make vet` | 成功 (Linux、Windows、macOS 向け) |
| `make test` | 成功 (終了コード 0、スキップ 0 件) |
| `make dist` | `dist/remote-hands-<os>-<arch>` 6 ファイルと `.agents/skills/remote-hands-connect/bin/` を生成 |
| `make dns-lib` | `dist/libremotehands_dns-linux-amd64.so` を生成 (最大 glibc シンボル 2.2.5) |
| スキルのテスト | `language-packs.test.mjs` 8 件、`remote-dns.test.mjs` 7 件、`scripts.test.sh`、`probe.test.sh` がすべて成功。`node --test <ディレクトリ>` はディレクトリ指定が使えず失敗するため、ファイルごとに実行 (改名前の `main` でも同じ結果) |
| 初期化応答 | `"serverInfo":{"name":"remote-hands","title":"remote-hands",...}` |
| CLI セッション | `remote-hands session start --detach --remote-dns -- podman exec -i ...` が `ready`。ソケットは `$XDG_RUNTIME_DIR/remote-hands/sessions/default.sock`。`remote-hands tools` が 36 ツール、`remote-hands call exec_run` が接続先の結果を返却。`session stop` 後の `session list` は空 |
| 名前解決の中継 | 接続先に `LD_PRELOAD`、`REMOTE_HANDS_DNS_LIBRARY`、`REMOTE_HANDS_DNS_SOCKET` が設定され、アダプター `libremotehands_dns.so` を使用。ネットワークのないコンテナー (`--network none`) で `getent ahosts github.com` が成功し、`LD_PRELOAD=` で無効にすると失敗 (終了コード 2) |
| GitHub リネーム | `gh repo view Hondarer/remote-hands-mcp` の名前が `remote-hands-mcp`。`https://github.com/Hondarer/host-shell-mcp` は `301` で `https://github.com/Hondarer/remote-hands-mcp` へ転送。`git ls-remote origin main` が `ca98221` を返却 |
| Go モジュール パス | `GOPROXY=https://proxy.golang.org go list -m github.com/hondarer/remote-hands-mcp@main` が `v0.0.0-20261201225550-ca9822158b3a` に解決。`GOPROXY=direct` では `git fetch --unshallow` が `fatal: shallow file has changed since we read it` で失敗 (残課題一覧 BL-001) |
| リリースの下書き | `v20261202.0.0` を下書きで作成 (対象コミット `ca98221`、最終仕様のリリース ノートに自動生成の What's Changed を連結) |
| リリース | `v20261202.0.0` を公開 (タグは `ca98221`)。`release.yml` が成功し、添付物は `remote-hands-mcp-v20261202.0.0-bin.tar.gz` と `remote-hands-mcp-v20261202.0.0-bin.zip` の 2 つ。tar.gz の `dist/` と `.agents/skills/remote-hands-connect/bin/` は新しい名前の 8 ファイルずつで、旧名のパスは 0 件。同梱の `remote-hands-linux-amd64 --version` は `remote-hands v20261202.0.0` |
| 対象外の不変 | `docs/prompts/past/` の変更は、ユーザーの編集 (LADR-010) による `README.md` だけ。既存のタグ 13 件と `v20261129.0.0` の添付物 (`host-shell-mcp-*`) は変更なし。ローカル作業ディレクトリとエージェント設定は変更なし |
| CI (PR #12) | `test (ubuntu-latest)`、`test (windows-latest)`、`test (macos-latest)`、`dns-lib (amd64)`、`dns-lib (arm64)`、`build` がすべて成功。`build` のアーティファクト名は `remote-hands-<sha>` |

Table: 検証結果

> [!NOTE]
> `dist/` と `.agents/skills/remote-hands-connect/bin/` には、改名前のビルドで生成された旧名のファイル (`host-shell-*`、`libhostshell_dns-linux-amd64.so`) が残っています。どちらも `.gitignore` の対象で、作業前から存在していたため削除していません。`make release` は新しい名前のファイルだけを使います。
