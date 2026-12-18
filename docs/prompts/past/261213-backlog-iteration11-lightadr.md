<!--
生成元: agree-before-implement スキル
文書種別: 簡易 ADR (lightadr)
最終更新日時: 2026-12-13 11:39:27 JST
最終更新エージェント: claude code (session_01KJc53TY7DWduPCcQpmDeZB)
稼働 OS: Linux (WSL)
上流文書: `261213-backlog-iteration11-overview.md` (全体管理文書)、`261213-backlog-iteration11-discussion.md` (検討用 Markdown)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認します。存在しない場合は、この文書を単体の決定事項の記録として扱います。この文書は正式な ADR ではありません。正式な ADR への転記はユーザーが必要時に行うため、エージェントは依頼なしに転記や正式な ADR の作成・更新を行わないでください。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261213 残課題対策 11 簡易 ADR

ファイル名: `261213-backlog-iteration11-lightadr.md`

この文書は、検討で得られた事実、ユーザーの選択とコメント、およびそれらに基づく決定事項を、決定 1 件ごとにまとめた簡易 ADR (Architecture Decision Record: 設計判断の記録) です。正式な ADR ではなく、対案の比較や決定の影響の評価は記載していません。  
各決定の「決定」は、方針が変わるたびに書き換え、常に最新の決定だけを示します。変更の推移は「経緯」に時系列で記録します。

## 決定事項一覧

| 決定 ID | 題名 | 最終更新日 | 源泉 |
| --- | --- | --- | --- |
| [LADR-001](#ladr-001-案件の母体と検証に使う-azure-のサブスクリプション) | 案件の母体と検証に使う Azure のサブスクリプション | 2026-12-13 | 対話での指示 |
| [LADR-002](#ladr-002-azure-のリソースの作り方とモデル) | Azure のリソースの作り方とモデル | 2026-12-13 | Q-001、Q-002、Q-012、Q-014 |
| [LADR-003](#ladr-003-検証のクライアントapi経路) | 検証のクライアント、API、経路 | 2026-12-13 | Q-003〜Q-005、Q-015 |
| [LADR-004](#ladr-004-文書の変更の範囲) | 文書の変更の範囲 | 2026-12-13 | Q-008、Q-015、Q-016 |
| [LADR-005](#ladr-005-リリース) | リリース | 2026-12-13 | Q-009 |
| [LADR-006](#ladr-006-api-キーの扱い) | API キーの扱い | 2026-12-13 | Q-006、Q-010 |
| [LADR-007](#ladr-007-検証の後の-azure-の後片付け) | 検証の後の Azure の後片付け | 2026-12-13 | Q-007、Q-011、Q-017 |
| [LADR-008](#ladr-008-作業の委譲) | 作業の委譲 | 2026-12-13 | 対話での指示 |
| [LADR-009](#ladr-009-help_get-の異常終了の修正) | help_get の異常終了の修正 | 2026-12-13 | Q-013 |

## LADR-001 案件の母体と検証に使う Azure のサブスクリプション

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

前の案件 `261212-backlog-iteration9` の残課題 BL-193 (M-19) は、実際の Azure OpenAI のリソースがないため、通信と応答が確かめられていませんでした。ユーザーから、Visual Studio のサブスクリプションの Azure の無料枠でできるかの問い合わせがありました。

### 得られた事実

- Visual Studio の特典の月ごとのクレジットで、Azure OpenAI の利用料を払えます (Microsoft Learn の Visual Studio の Azure 特典の対象のページ)。Enterprise は 150 ドル、Professional は 50 ドルです。既定の使用上限は 0 ドルです。
- Azure OpenAI のクォータは、クレジットとは別の上限です。クォータの表の MSDN の列は、gpt-4.1 が 9 万 TPM です (Microsoft Learn の Azure OpenAI のクォータと制限のページ)。Visual Studio の特典で、クォータが 0 でデプロイできないという利用者の報告があります。

### 決定

- この案件の母体は、BL-193 (M-19) の 1 件です。BL-191 は対象外です。
- 検証には、ユーザーの Visual Studio の特典の Azure のサブスクリプションを使います。
- リソースの作り方、モデル、クライアント、API、経路、キーの受け渡し、検証の後のリソース、文書の範囲、リリースは、検討用 Markdown の Q で決めます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 09:12 より前 (受領の時刻は取得していない。スキルの読み直しの後に最初に取得した時刻が 09:12) | 対話での指示 (Tetsuo Honda) | BL-193 を新しい案件として始める | 問い「次は BL-193。Visual Studio Subscription の Azure 無料枠でできるか」への回答の後に「agree-before-implement をリロードして。BL-193 を新しい案件として始めてください。」 | 新規に決定 (母体は BL-193、Visual Studio の特典のサブスクリプションを使う) |

## LADR-002 Azure のリソースの作り方とモデル

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

検証に使う Azure OpenAI のリソースとデプロイを、誰がどう作り、どのモデルを使うかを決める必要がありました。

### 得られた事実

- 手元の WSL には Azure CLI (`az`) がありません。
- クォータの表の MSDN (Visual Studio の特典) の列は、gpt-4.1 が 9 万 TPM です。Visual Studio の特典で、クォータが 0 の場合があるという利用者の報告があります。
- 2026-12-13 に Visual Studio Professional サブスクリプションの 10 リージョンを確かめると、gpt-4.1 のクォータ (`OpenAI.GlobalStandard.gpt4.1` など) はすべて 0 で、0 でない対話用のモデルは gpt-4.1-mini (`OpenAI.GlobalStandard.gpt4.1-mini`、200) と o4-mini (100) でした。
- Copilot CLI 1.0.125 の 1 回の要求は約 61.6 KB (約 1 万 5000 トークン) で、容量 10 (1 万 TPM) では 429 (`retry-after: 60`) になり、CLI は表示せずに再試行を続けました。Responses API は `api-version=2024-10-21` で 404、2025-03-01-preview で 200 でした。

### 決定

- エージェントが Azure CLI (一時ディレクトリに入れる) でリソースとデプロイを作ります。ユーザーはデバイス コードでのサインインと、使うサブスクリプションの確認だけを行います。
- デプロイするモデルは gpt-4.1-mini (GlobalStandard、クォータのあるリージョン。eastus2 を第一候補) です。gpt-4.1 は、Visual Studio Professional サブスクリプションでクォータがどのリージョンでも 0 だったため使いません。
- デプロイの容量は 100 (10 万 TPM) です。Copilot CLI の 1 回の要求 (約 1 万 5000 トークン) が、当初の容量 10 (1 万 TPM) を超えて応答しなかったためです。従量課金のため、容量を増やしても費用は増えません。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 09:17 | [Q-001](261213-backlog-iteration11-discussion.md#q-001-azure-のリソースを作る人と方法) (Tetsuo Honda) | B (エージェントが Azure CLI で作る) | なし | 新規に決定 |
| 2026-12-13 09:17 | [Q-002](261213-backlog-iteration11-discussion.md#q-002-デプロイするモデル) (Tetsuo Honda) | A (gpt-4.1) | なし | モデルを決定 |
| 2026-12-13 10:07 | [Q-012](261213-backlog-iteration11-discussion.md#q-012-gpt-41-のクォータが-0-の場合のモデル) (Tetsuo Honda、対話) | A (gpt-4.1-mini で検証する) | なし | モデルを gpt-4.1-mini に変更 |
| 2026-12-13 10:38 | [Q-014](261213-backlog-iteration11-discussion.md#q-014-デプロイの容量) (Tetsuo Honda) | A (容量を 100 にする) | なし | 容量を 10 から 100 に変更 |


## LADR-003 検証のクライアント、API、経路

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

実際の Azure OpenAI との通信と応答を、どのクライアント、API、経路で確かめるかを決める必要がありました。

### 得られた事実

- 文書の BYOK の節には、Copilot CLI (`providers.json`、Chat Completions と Responses API) と画面内の Copilot Chat の手順があり、ダミーのエンドポイントで両方を確かめています (`docs/ja/coding-agents.md`)。
- 外部のエンドポイントへは、クライアント経由 HTTP プロキシの許可先 (例: `<リソース名>.openai.azure.com:443`) を使う手順です。

### 決定

- クライアントは Copilot CLI (Linux 版) だけです。
- Chat Completions と Responses API の両方で、`-p` の応答とツールの実行を確かめます。
- 接続先は Oracle Linux 9.8 のコンテナーで、Azure OpenAI へはクライアント経由 HTTP プロキシ (許可先は `<リソース名>.openai.azure.com:443` だけ) を通します。
- Responses API の確認では、`apiVersion` に 2025-03-01-preview を使います。2024-10-21 は Responses API に対応しておらず、404 になるためです。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 09:17 | [Q-003](261213-backlog-iteration11-discussion.md#q-003-確かめるクライアント) (Tetsuo Honda) | A (Copilot CLI (Linux 版) だけ) | なし | 新規に決定 |
| 2026-12-13 09:17 | [Q-004](261213-backlog-iteration11-discussion.md#q-004-確かめる-api) (Tetsuo Honda) | A (両方) | なし | API を決定 |
| 2026-12-13 09:17 | [Q-005](261213-backlog-iteration11-discussion.md#q-005-経路と接続先) (Tetsuo Honda) | A (Oracle Linux 9.8 のコンテナー、クライアント経由 HTTP プロキシ) | なし | 経路を決定 |
| 2026-12-13 10:38 | [Q-015](261213-backlog-iteration11-discussion.md#q-015-responses-api-の-apiversion) (Tetsuo Honda) | A (2025-03-01-preview で検証し、文書に版の条件を書く) | なし | Responses API の版を決定 |


## LADR-004 文書の変更の範囲

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

検証できた場合に、文書のどこを変えるかを決める必要がありました。

### 得られた事実

- `docs/ja/coding-agents.md` の BYOK の検証済みの範囲の「実際の Azure OpenAI との通信と応答」の行は未検証です。「HTTPS のエンドポイントとプロキシ」の節に、公開の認証局の証明書では追加の設定は不要と考えられるが実際の Azure OpenAI では未検証、という文があります。

### 決定

- 検証済みの範囲の行と、本文の文の両方を、検証の結果に合わせて変えます。日本語版を先に直し、英語版を同じコミットで直します。
- Responses API の説明に、`apiVersion` に 2025-03-01-preview 以降を指定することを加えます (Q-015)。
- BYOK の節に、Copilot CLI の 1 回の要求の大きさ (測定値) と、デプロイの容量が小さいと 429 で再試行を続けて応答しないことを加えます (Q-016)。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 09:17 | [Q-008](261213-backlog-iteration11-discussion.md#q-008-文書の変更の範囲) (Tetsuo Honda) | A (行と本文の文の両方) | なし | 新規に決定 |
| 2026-12-13 10:38 | [Q-015](261213-backlog-iteration11-discussion.md#q-015-responses-api-の-apiversion) (Tetsuo Honda) | A | なし | 版の条件を文書に加える |
| 2026-12-13 10:38 | [Q-016](261213-backlog-iteration11-discussion.md#q-016-容量についての文書の記述) (Tetsuo Honda) | A (BYOK の節に書く) | なし | 容量の注意を文書に加える |


## LADR-005 リリース

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

この案件で変える見込みは文書だけです。リリースを作るかを決める必要がありました。

### 得られた事実

- 変更の対象は `docs/ja/coding-agents.md` と `docs/en/coding-agents.md` です。

### 決定

- リリースは作りません。不具合を直すことになった場合は、そのときの Q で決めます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 09:17 | [Q-009](261213-backlog-iteration11-discussion.md#q-009-リリース) (Tetsuo Honda) | A (リリースを作らない) | なし | 新規に決定 |

## LADR-006 API キーの扱い

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

Copilot CLI の `providers.json` には API キーを書きます。キーは秘密情報で、表示、記録、文書への記載をしてはいけません。リソースをエージェントが Azure CLI で作ることになったため ([LADR-002](#ladr-002-azure-のリソースの作り方とモデル))、キーの取得と受け渡しの方法を決める必要がありました。

### 得られた事実

- 文書の手順では、`providers.json` の権限を利用者だけに絞ります (`docs/ja/coding-agents.md`)。
- Azure CLI の `az cognitiveservices account keys list` で、キーを取得できます。

### 決定

- エージェントが Azure CLI でキーを取得し、表示せずに、一時ディレクトリのファイル (権限 600) に書きます。そこから接続先の `providers.json` (権限 600) を作ります。検証の後に両方を削除します。キーは記録と文書に書きません。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 09:17 | [Q-006](261213-backlog-iteration11-discussion.md#q-006-api-キーの受け渡し) (Tetsuo Honda) | A (手元のファイル (権限 600) で渡す) | なし | Q-001 の B で前提が変わったため保留 |
| 2026-12-13 09:27 | [Q-010](261213-backlog-iteration11-discussion.md#q-010-azure-cli-で作る場合の-api-キーの扱い) (Tetsuo Honda) | A (エージェントが Azure CLI で取得し、表示せずにファイル (権限 600) に書く) | なし | 新規に決定 |

## LADR-007 検証の後の Azure の後片付け

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

検証の後に、Azure のリソースと、作業で生じた変化をどうするかを決める必要がありました。

### 得られた事実

- Azure OpenAI のアカウントは削除しても一定期間「削除済み」として残り、`az cognitiveservices account purge` で完全に消せます。
- サブスクリプションで `Microsoft.CognitiveServices` が未登録の場合、作成のときに登録されます。
- アクティビティ ログ (90 日保持) と利用料の記録は、Azure の仕様で消せません。

### 決定

- この案件専用のリソース グループに作り、検証の後にリソース グループごと削除します。
- 論理的に削除されたアカウントを完全に消し (purge)、リソース プロバイダーの登録を作業前の状態に戻し、Azure CLI のサインインの情報を消します。
- 作業の前と後で、リソース グループの一覧、削除済みのアカウントの一覧、プロバイダーの登録状態を比べて、一致を確かめます。
- アクティビティ ログ、利用料の記録、サインインの履歴は、消せないものとして対象外にします。
- リソース プロバイダーの登録は、API で戻せる `Unregistered` まで戻し、作業前の `NotRegistered` との差は、残る差として記録します (Q-017)。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 09:17 | [Q-007](261213-backlog-iteration11-discussion.md#q-007-検証の後の-azure-のリソース) (Tetsuo Honda) | A (リソースを削除する) | 「Azure は、作業前と同じ状態に掃除すること。」 | 範囲の確認のため保留 |
| 2026-12-13 09:27 | [Q-011](261213-backlog-iteration11-discussion.md#q-011-azure-を作業前と同じ状態に戻す範囲) (Tetsuo Honda) | A (消せるものをすべて戻し、前と後の一覧を比べる。消せない記録は対象外) | なし | 新規に決定 |
| 2026-12-13 11:39 | [Q-017](261213-backlog-iteration11-discussion.md#q-017-戻せないプロバイダーの状態の差) (Tetsuo Honda) | A (差を受け入れて記録する) | 「問題ない。」(対話) | プロバイダーの状態の差を受け入れる |

## LADR-008 作業の委譲

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

最終仕様 (作成時) は、作業をまとめ役 (claude code) が行い、委譲しないとしていました。第 2 ゲートの承認と同時に、作業の担い手についての指示がありました。

### 得られた事実

- 手元の kiro-cli 3.10.2 で使えるモデルに、`auto`、`claude-sonnet-5.5`、`claude-opus-5.5` があります (`kiro-cli chat --list-models`)。

### 決定

- 作業は kiro-cli に委譲し、モデルは `auto`、`claude-sonnet-5.5`、`claude-opus-5.5` の順に使います。品質が足りない場合に次のモデルへ切り替えます。
- まとめ役は、管理監督、レビュー、ユーザーとの対話の窓口を行います。コミット、push、Pull Request のマージは、まとめ役が行います。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 09:38 より前 (受領の時刻は取得していない。受領の後に最初に取得した時刻が 09:38) | 対話での指示 (Tetsuo Honda) | 最終仕様の承認と、kiro-cli の優先利用 | 「承認。作業には、kiro-cli auto, kiro-cli sonnet5.5, kiro-cli opus5.5 を優先利用すること。あなたは管理監督とレビュー、ユーザーとの対話窓口を行う。」 | 新規に決定 (最終仕様の第 8 章を書き換えた) |

## LADR-009 help_get の異常終了の修正

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

検証の途中で、出力の秘匿が有効なときに `help_get` を呼ぶと、接続先の `backscratcher --mcp` が panic で終了する不具合が見つかりました。BL-193 の範囲外です。

### 得られた事実

- `internal/tools/policy.go` の `redactOutput` は、出力の値を `reflect` で複製した後、`v.Interface().(T)` で戻します。出力の型 `T` が `any` で値が nil のとき、この型アサーションが panic します。
- 出力の型が `any` のツールは `help_get` だけです。
- 秘匿は、`--redact` (と `--redact-pattern`) の指定と、セッションの秘密の登録 (`AddSecret`。`--permit-proxy` など) で有効になります。

### 決定

- この案件で直します。`redactOutput` で nil の interface を扱い、秘匿を有効にして `help_get` を呼ぶ自動試験を加えます。文書の変更 (PR-01) とは別の Pull Request (PR-02) にします。
- リリースは行いません ([LADR-005](#ladr-005-リリース))。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 10:27 | [Q-013](261213-backlog-iteration11-discussion.md#q-013-検証中に見つかった-help_get-の異常終了の扱い) (Tetsuo Honda、対話) | B (この案件で直す) | なし | 新規に決定 |
