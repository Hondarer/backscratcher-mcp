<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-13 20:50:42 JST
最終更新エージェント: claude code (session_01KJc53TY7DWduPCcQpmDeZB)
稼働 OS: Linux (WSL)
上流文書: `261212-backlog-iteration9-overview.md` (全体管理文書)、`261212-backlog-iteration9-design.md` (最終仕様)、`261212-backlog-iteration9-discussion.md` (検討用 Markdown)、`261212-backlog-iteration9-lightadr.md` (簡易 ADR)。いずれも削除されている場合があります。
下流文書: この残課題一覧を対策する継続作業が開始された場合は、その全体管理文書・検討用 Markdown・最終仕様・残課題一覧のパスを追記します。BL-192: `../past/261213-backlog-iteration10-overview.md` (全体管理文書)、`../past/261213-backlog-iteration10-discussion.md` (検討用 Markdown)、`../past/261213-backlog-iteration10-design.md` (最終仕様)。 BL-193: `../past/261213-backlog-iteration11-overview.md` (全体管理文書)、`../past/261213-backlog-iteration11-discussion.md` (検討用 Markdown)、`../past/261213-backlog-iteration11-design.md` (最終仕様)。未作成の場合や、削除されている場合があります。 BL-191: `261213-backlog-iteration12-overview.md` (全体管理文書)、`261213-backlog-iteration12-discussion.md` (検討用 Markdown)、`261213-backlog-iteration12-design.md` (最終仕様)、`261213-backlog-iteration12-backlog.md` (残課題一覧)。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。「整理状態」が「随時追記中」であれば、案件の作業中です。気付いた事項を追記し、第 3 ゲートの前に文書を再構築して整理します。上流文書が存在する場合は、各課題の背景と見送りの判断を上流文書で確認します。存在しない場合は、この文書を単体の残課題一覧として扱います。このファイルの残課題を参照して新たな成果物の作成または更新を始めるときは、元案件の再開とは別の作業として扱います。その開始には agree-before-implement を原則として使い、新しい全体管理文書と検討用 Markdown から開始してください。継続作業によってこのファイルの残課題を対策する場合は、このファイルや各項目の記載を削除することなく、継続作業の開始時 (全体管理文書と検討用 Markdown の作成時) から検討・設計・実装・整理の各段階において、このファイルのメタ情報、各項目の状態、および経緯と対処を随時更新することを原則とします。また、フェーズ分けした対策で対処できていない項目がある場合は、当該継続作業の backlog にも必ず転記し、最新作業の backlog を見れば残件が把握できるようにしてください。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261212 残課題対策 9 残課題一覧

ファイル名: `261212-backlog-iteration9-backlog.md`

## 案件の識別

案件名: `261212-backlog-iteration9`  
作成日: `2026-12-12`  
整理状態: 整理済み

この文書は、見送る決定がなされた問題点や、作業中に潜在的な問題や別問題として判明したものの、今回は対策しなかった最終的な残渣 (残課題) を記録したものです。作業期間中は気付いた時点で随時追記し、設計および実装・検証作業がすべて完了した後に、再構築して整理しています。当該作業中に解消した問題や、仕様・制約として容認した問題点は整理時に除外しています。後続の継続作業でこの文書の残課題を対策する場合は、このファイルや記載を削除せず、継続作業の開始時から進行に応じて各項目の状態および経緯と対処を随時更新します。また、フェーズ分けした対策で未対処の項目がある場合は、最新作業の backlog にも転記します。各項目はチケット管理システム (GitHub Issues、Jira など) への起票にそのまま利用できる詳細度・具体性で記載されています。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-184 | ユーザーの確認で残った項目 (M-04、M-07 の Linux、M-19) | 過去 backlog からの転記 / 検証 | 低 | 分割済 (BL-191、BL-192、BL-193 に分割) |
| BL-191 | 接続中の版の更新要求の確認 (M-04) | 検証 | 低 | 対応済 (PR #276、案件 `261213-backlog-iteration12`) |
| BL-192 | Linux の VS Code での `ssh-key.sh` の確認 (M-07 の Linux) | 検証 | 低 | 対応済 (案件 `261213-backlog-iteration10`、PR #271) |
| BL-193 | 実際の Azure OpenAI との通信と応答の確認 (M-19) | 検証 | 低 | 対応済 (PR #274、案件 `261213-backlog-iteration11`) |

作業中に記録した BL-190 (終了済みのジョブへの `job_stop` が `sudo -n` を使うという文書の記載が、実装と合わない) は、この案件の PR #268 (`1096a8a`) で文書を直して解消したため、整理時に除外しました ([Q-025](261212-backlog-iteration9-discussion.md#q-025-bl-190-コードで対処するか))。

## BL-184 ユーザーの確認で残った項目 (M-04、M-07 の Linux、M-19)

### 概要と問題点

- **現状の事象**: ユーザーの確認で、次が確かめられていません。M-04: 接続中の版の更新を求める通知 (`docs/ja/vscode-remote-ssh.md` の「接続中の版の更新要求」)。M-07 の Linux: Linux の VS Code (同「`ssh-key.sh`」)。M-19: 実際の Azure OpenAI のリソース (`docs/ja/coding-agents.md` の「実際の Azure OpenAI との通信と応答」)。
- **本来あるべき姿**: 各項目が確かめられ、文書の行が「検証済」になります。

### 経緯と見送り理由

- **摘出契機**: `261208-backlog-iteration4` のユーザーの確認 (M-01〜M-20) で残りました。ユーザーの指示「M-07, 19 は未検証のまま残して。時間があるときに取り組む」があります。
- **今回の見送り理由**: この案件の母体の候補 C-7 でしたが、ユーザーの環境が要るため対象にしませんでした ([LADR-001](261212-backlog-iteration9-lightadr.md#ladr-001-案件の母体))。
- **転記元**: [261211-backlog-iteration8-backlog.md](../past/261211-backlog-iteration8-backlog.md) の BL-184 です。

### 影響範囲とリスク

- **影響対象**: `docs/*/vscode-remote-ssh.md`、`docs/*/coding-agents.md` の「未検証」の行
- **放置した場合のリスク**: 該当の行は「未検証」のまま残ります。

### 推奨される対応策

- **恒久対応案**: M-04 はクライアントとサーバーの版が合わない状態を作って確かめます。M-07 の Linux は Linux の VS Code を用意して確かめます。M-19 は Azure の契約とリソースが要ります。ユーザーの都合のよい時期に実施します。
- **参考情報**: [261208-backlog-iteration4-validation.md](../past/261208-backlog-iteration4-validation.md) の「PR-19 ユーザーの確認」

### 継続作業での経緯と対処

- **継続作業での経緯と対処**: 2026-12-13 に、ユーザーの指示「BL-184 を項目ごとに分割して」により、M-04 を BL-191、M-07 の Linux を BL-192、M-19 を BL-193 に分割しました。以後の状態は各項目で管理します。

## BL-191 接続中の版の更新要求の確認 (M-04)

### 概要と問題点

- **現状の事象**: 接続中の版の更新を求める通知が確かめられていません。ユーザーの確認では、通知は出ませんでした。
- **本来あるべき姿**: 通知が出て、版の更新が求められることが確かめられ、文書の行が「検証済」になります。

### 経緯と見送り理由

- **摘出契機**: `261208-backlog-iteration4` のユーザーの確認 (M-01〜M-20) で残りました。ユーザーの指示「M-07, 19 は未検証のまま残して。時間があるときに取り組む」があります。
- **今回の見送り理由**: ユーザーの環境が要るため、この案件の対象にしませんでした ([LADR-001](261212-backlog-iteration9-lightadr.md#ladr-001-案件の母体))。
- **分割元**: この文書の [BL-184](#bl-184-ユーザーの確認で残った項目-m-04m-07-の-linuxm-19) です。

### 影響範囲とリスク

- **影響対象**: `docs/*/vscode-remote-ssh.md` の「接続中の版の更新要求」の行
- **放置した場合のリスク**: 該当の行は「未検証」のまま残ります。

### 推奨される対応策

- **恒久対応案**: クライアントとサーバーのプロトコルの版が合わない状態を作って確かめます。ユーザーの都合のよい時期に実施します。
- **参考情報**: [261208-backlog-iteration4-validation.md](../past/261208-backlog-iteration4-validation.md) の「PR-19 ユーザーの確認」

### 継続作業での経緯と対処

- **継続作業での経緯と対処**: 案件 `261213-backlog-iteration12` (全体管理文書は [261213-backlog-iteration12-overview.md](../current/261213-backlog-iteration12-overview.md)) で、2026-12-13 に検討を始めました。VS Code のソースの調査で、版を変え得る経路が 2 つ (クライアントからの更新の要求と、6 時間ごとの更新の確認) あり、版の固定 (`VSCODE_CLI_INITIAL_AH_VERSION`) は最初の版の解決だけに効くことが分かりました。13:00〜13:09 JST の回答で、2 つの経路を、更新の取得先に届かない構成と届く構成の両方で確かめること (経路 1 は管理用ソケットへの直接の `POST /upgrade`、経路 2 は実際に 6 時間以上待つ)、作業を grok に委譲すること、首尾よく終われば区切りとしてリリースすることが決まりました。最終仕様 [261213-backlog-iteration12-design.md](../current/261213-backlog-iteration12-design.md) を作成し、状態を「対応中」にしました。
- **対処の結果**: Oracle Linux 9.8 のコンテナー (Podman) で、VS Code 1.149.0 に固定した agent host を、更新の取得先に届かない構成と届く構成 (クライアント経由 HTTP プロキシ) で確かめました。管理用ソケットへの `POST /upgrade`、スクリプトのクライアントによる要求 (プロトコルの版が合わない `initialize` の後の `_vscodeUpgrade`)、起動から約 6 時間後の更新の確認のいずれも、届かない構成では 1.149.0 のまま (固定が保たれる)、届く構成では 1.150.0 に変わりました (`status.sh` は警告と終了コード 1)。文書の「接続中の版の更新要求」の行を 3 つの検証済の行に置き換え、「版の固定」の誤った文 (確認も行われない) を直し、取得先を許可から外す手順と制限を加えました (PR #276)。リリース `v20261213.0.0` に含めました。VS Code の画面の通知は、公開版どうしでは出せないため、`261213-backlog-iteration12-backlog.md` の BL-001 に転記しました。


## BL-192 Linux の VS Code での `ssh-key.sh` の確認 (M-07 の Linux)

### 概要と問題点

- **現状の事象**: Linux の VS Code を動かすマシンで、`ssh-key.sh` (鍵の作成、known_hosts、Host ブロック) による接続が確かめられていません。自動試験でのみ確かめています。macOS は、`261211-backlog-iteration8` で検証の対象外として閉じました。
- **本来あるべき姿**: Linux の VS Code から接続できることが確かめられ、文書の行の Linux の部分が「検証済」になります (macOS は未検証のまま残ります)。

### 経緯と見送り理由

- **摘出契機**: `261208-backlog-iteration4` のユーザーの確認 (M-01〜M-20) で残りました。ユーザーの指示「M-07, 19 は未検証のまま残して。時間があるときに取り組む」があります。
- **今回の見送り理由**: ユーザーの環境が要るため、この案件の対象にしませんでした ([LADR-001](261212-backlog-iteration9-lightadr.md#ladr-001-案件の母体))。
- **分割元**: この文書の [BL-184](#bl-184-ユーザーの確認で残った項目-m-04m-07-の-linuxm-19) です。

### 影響範囲とリスク

- **影響対象**: `docs/*/vscode-remote-ssh.md` の「`ssh-key.sh`」の行
- **放置した場合のリスク**: 該当の行は「未検証」のまま残ります。

### 推奨される対応策

- **恒久対応案**: Linux の VS Code を用意し、`ssh-key.sh key` と `ssh-key.sh trust` で作った鍵と Host ブロックで接続して確かめます。ユーザーの都合のよい時期に実施します。
- **参考情報**: [261208-backlog-iteration4-validation.md](../past/261208-backlog-iteration4-validation.md) の「PR-19 ユーザーの確認」

### 継続作業での経緯と対処

- **継続作業での経緯と対処**: 案件 `261213-backlog-iteration10` (全体管理文書は [261213-backlog-iteration10-overview.md](../past/261213-backlog-iteration10-overview.md)) で、2026-12-13 に検討を始めました。ユーザーの問い「BL-192は、WSLにVS Codeを一時的に導入すれば対応できないか」への回答の後の指示「進めましょう」により、WSL2 に Linux 版の VS Code を一時的に展開し、WSLg で表示して確かめます。2026-12-13 08:06 JST の回答 (Q-001〜Q-006 はすべて A) で、進め方が決まりました。鍵は本来の `~/.ssh` に作り (作業の前にバックアップを取り、後で一致を確かめる)、Host ブロックは一時ディレクトリの設定ファイルに置きます。接続先は Oracle Linux 9.8 のコンテナーで、手順 1〜8 をすべて通し、文書の行は「`ssh-key.sh` (Linux)」と「`ssh-key.sh` (macOS)」の 2 行に分けます。リリースは作りません。最終仕様 [261213-backlog-iteration10-design.md](../past/261213-backlog-iteration10-design.md) を作成し、状態を「対応中」にしました。 2026-12-13 に、WSL2 の Linux 版の VS Code 1.150.0 と Remote - SSH 0.128.0 から Oracle Linux 9.8 のコンテナーへ手順 1〜8 で接続し、`ssh-key.sh` の鍵で認証されること、`status.sh` が版の固定を示すこと、`cleanup.sh` で止まることを確かめました。文書の行を「`ssh-key.sh` (Linux)」(検証済) と「`ssh-key.sh` (macOS)」(未検証) に分け (PR #271、`72af420`)、この課題は対応済です。

## BL-193 実際の Azure OpenAI との通信と応答の確認 (M-19)

### 概要と問題点

- **現状の事象**: 実際の Azure OpenAI のリソースとの通信と応答が確かめられていません。
- **本来あるべき姿**: 実際の Azure OpenAI のリソースで通信と応答が確かめられ、文書の行が「検証済」になります。

### 経緯と見送り理由

- **摘出契機**: `261208-backlog-iteration4` のユーザーの確認 (M-01〜M-20) で残りました。ユーザーの指示「M-07, 19 は未検証のまま残して。時間があるときに取り組む」があります。
- **今回の見送り理由**: ユーザーの環境が要るため、この案件の対象にしませんでした ([LADR-001](261212-backlog-iteration9-lightadr.md#ladr-001-案件の母体))。
- **分割元**: この文書の [BL-184](#bl-184-ユーザーの確認で残った項目-m-04m-07-の-linuxm-19) です。

### 影響範囲とリスク

- **影響対象**: `docs/*/coding-agents.md` の「実際の Azure OpenAI との通信と応答」の行
- **放置した場合のリスク**: 該当の行は「未検証」のまま残ります。

### 推奨される対応策

- **恒久対応案**: Azure の契約とリソースを用意して確かめます。ユーザーの都合のよい時期に実施します。
- **参考情報**: [261208-backlog-iteration4-validation.md](../past/261208-backlog-iteration4-validation.md) の「PR-19 ユーザーの確認」

### 継続作業での経緯と対処

- **継続作業での経緯と対処**: 案件 `261213-backlog-iteration11` (全体管理文書は [261213-backlog-iteration11-overview.md](../past/261213-backlog-iteration11-overview.md)) で、2026-12-13 に検討を始めました。ユーザーの問い「次はBL-193。Visual Studio SubscriptionのAzure無料枠でできるか」への回答の後の指示「BL-193 を新しい案件として始めてください。」により、ユーザーの Visual Studio の特典の Azure のサブスクリプションで確かめます。2026-12-13 09:17 JST の回答で、エージェントが Azure CLI で gpt-4.1 のデプロイを作り (ユーザーはサインインだけ)、Oracle Linux 9.8 のコンテナーの Copilot CLI から、クライアント経由 HTTP プロキシを通して、Chat Completions と Responses API の両方で確かめることが決まりました。文書は検証済みの範囲の行と本文の文の両方を直し、リリースは作りません。09:27 JST の回答で、キーはエージェントが Azure CLI で取得して表示せずにファイル (権限 600) で扱うこと、検証の後に Azure を作業前と同じ状態に戻すこと (リソース グループの削除、purge、プロバイダーの登録の復元、比較。アクティビティ ログと利用料の記録は対象外) が決まりました。最終仕様 [261213-backlog-iteration11-design.md](../past/261213-backlog-iteration11-design.md) を作成し、状態を「対応中」にしました。
- **対処の結果**: Visual Studio Professional サブスクリプションで gpt-4.1 のクォータが 0 だったため、gpt-4.1-mini (eastus2、GlobalStandard、容量 100) で確かめました。Copilot CLI 1.0.125 (Oracle Linux 9.8 のコンテナー) から、クライアント経由 HTTP プロキシを通して、Chat Completions (`apiVersion` 2024-10-21) と Responses API (`apiVersion` 2025-03-01-preview) の両方で、`-p` の応答とツールの実行が成功しました。文書の行を「検証済」にし、Responses API の版の条件と容量の注意を加えました ([PR #274](https://github.com/Hondarer/backscratcher-mcp/pull/274))。検証の途中で見つかった `help_get` の異常終了は、[PR #273](https://github.com/Hondarer/backscratcher-mcp/pull/273) で直しました。Azure は作業前の状態に戻しました (リソース プロバイダーの状態の差 `NotRegistered` → `Unregistered` だけが残り、ユーザーが受け入れ)。2026-12-13 11:39 JST に「対応済」にしました。
