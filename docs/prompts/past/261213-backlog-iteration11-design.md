<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-13 11:39:27 JST
最終更新エージェント: claude code (session_01KJc53TY7DWduPCcQpmDeZB)
稼働 OS: Linux (WSL)
上流文書: `261213-backlog-iteration11-overview.md` (全体管理文書)、`261213-backlog-iteration11-discussion.md` (検討用 Markdown)、`261213-backlog-iteration11-lightadr.md` (簡易 ADR)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認し、決定事項を簡易 ADR で、判断の経緯を検討用 Markdown の Q&A で確認します。存在しない場合は、この文書を単体の最終仕様として扱います。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261213 残課題対策 11 最終仕様

ファイル名: `261213-backlog-iteration11-design.md`

この文書は、実際の Azure OpenAI と Copilot CLI (BYOK) の通信と応答の検証と、その結果の文書への反映の最終仕様です。第 1 章は目的と範囲、第 2 章は Azure の準備と後片付け、第 3 章は接続先と経路、第 4 章は検証の手順、第 5 章は判定、第 6 章は文書の変更、第 7 章は秘密情報の扱い、第 8 章は進め方、第 9 章は知見の反映計画、第 10 章は残課題一覧の扱い、第 11 章は設計の選択です。

確認で決まっていない細部のうち、既存の手順や規約から選べるものは、この文書が選んだ内容を「設計の選択」と書き、第 11 章に一覧にしています。`S` は作業用の一時ディレクトリ `/tmp/claude-1000/s/434937684142/scratchpad/it11` を指します。

## 1. 目的と範囲

- 接続先の Copilot CLI (Linux 版) から、クライアント経由 HTTP プロキシを通して、実際の Azure OpenAI のデプロイ (gpt-4.1-mini) と通信し、応答とツールの実行が得られることを確かめます。
- API は Chat Completions と Responses API の両方です。
- 文書 `docs/ja/coding-agents.md` と `docs/en/coding-agents.md` の、BYOK の検証済みの範囲の行と、「HTTPS のエンドポイントとプロキシ」の節の文を、結果に合わせて書き換えます。
- 画面内の Copilot Chat (code-server) は対象外です。
- バイナリとスクリプトは、第 6.1 節の修正 (Q-013) を除いて変えません。検証で不具合が見つかった場合は、作業を止め、直すかを新しい Q で確かめます。

## 2. Azure の準備と後片付け

### 2.1. Azure CLI

- Azure CLI は、`S/az/` に Python の仮想環境を作り、`pip install azure-cli` で入れます。システムには入れません。
- 設定とサインインの情報は `AZURE_CONFIG_DIR=S/azcfg` に置きます。ユーザーの `~/.azure` は使いません。
- サインインは `az login --use-device-code` です。表示されたコードで、ユーザーにブラウザーでサインインしてもらいます。
- サブスクリプションの一覧 (名前と種類) を示し、使う Visual Studio の特典のサブスクリプションをユーザーに確かめてから `az account set` で選びます。サブスクリプション ID とテナント ID は、記録と文書に書きません。

### 2.2. 作業前の状態の記録

作成の前に、次を `S/before/` に保存します。

Table: 作業前に記録する状態

| 項目 | コマンド |
| --- | --- |
| リソース グループの一覧 | `az group list --query "[].name"` |
| 論理的に削除された Cognitive Services のアカウントの一覧 | `az cognitiveservices account list-deleted --query "[].name"` |
| リソース プロバイダーの登録状態 | `az provider show -n Microsoft.CognitiveServices --query registrationState` |

### 2.3. 作るもの

Table: 作る Azure のリソース

| 項目 | 内容 |
| --- | --- |
| リソース グループ | `rg-bs-it11` (作業前の一覧にない名前であることを確かめる) |
| リージョン | gpt-4.1-mini のクォータ (`OpenAI.GlobalStandard.gpt4.1-mini`) が 10 以上残っているリージョン (eastus2 を第一候補)。`az cognitiveservices usage list -l <リージョン>` で確かめる |
| アカウント | `bs-it11-<ランダムな 6 文字>`、種類 `OpenAI`、SKU `S0`、カスタム サブドメインはアカウント名と同じ (エンドポイント `https://<アカウント名>.openai.azure.com/`) |
| デプロイ | 名前 `gpt-4.1-mini`、モデル `gpt-4.1-mini` (形式 `OpenAI`、利用できる最新のモデルの版)、SKU `GlobalStandard`、容量は 100 (10 万 TPM。Q-014) |
| キー | `az cognitiveservices account keys list --query key1 -o tsv` の出力を、表示せずに `S/key` (権限 600) に書く |

> [!NOTE]
> Visual Studio Professional サブスクリプションでは、gpt-4.1 のクォータがどのリージョンでも 0 で、gpt-4.1-mini (200) と o4-mini (100) にクォータがありました。そのため、gpt-4.1 と同じ系統で、ツール呼び出しとストリーミングに対応した gpt-4.1-mini を使います。クォータの名前は、モデル名からハイフンを除いた形 (`gpt4.1-mini`) です。

### 2.4. 後片付け

1. `az group delete -n rg-bs-it11 --yes` でリソース グループごと削除します。
2. `az cognitiveservices account purge` で、論理的に削除されたアカウントを完全に消します。
3. 作業前に `Microsoft.CognitiveServices` が未登録だった場合は、`az provider unregister` で登録を解除し、`NotRegistered` に戻るまで待ちます。
4. 第 2.2 節の 3 項目を取り直し、作業前と一致することを確かめます。
5. `az logout` を実行し、`S/azcfg` と `S/az` を削除します。

アクティビティ ログ、利用料の記録、サインインの履歴は、Azure の仕様で消せないため対象外です。

## 3. 接続先と経路

Table: 接続先と経路

| 項目 | 内容 |
| --- | --- |
| コンテナー | `localhost/pr07-ol9` (Oracle Linux 9.8) から作る `bs-it11-ol9`。システムの `sshd` を `127.0.0.1` の空いたポートで公開する |
| 経路 | 手元の `ssh -T` (`S` に置いた使い捨ての鍵と known_hosts) で利用者 `bstest` に接続し、コンテナーに置いた `backscratcher` を `--mcp --permit-proxy` で起動する |
| セッション | `backscratcher session start --session it11 --detach --proxy --proxy-allow-host '<アカウント名>.openai.azure.com:443' -- ssh -T ... --mcp --permit-proxy`。ツールは `backscratcher call` で呼ぶ |
| `backscratcher` | `main` のコードから `S/bin/backscratcher` に作る |
| Copilot CLI | `github/copilot-cli` の最新のリリース (作成の時点では v1.0.125) の `copilot-linux-x64.tar.gz` を手元で取得し、`SHA256SUMS.txt` と照合する。`transfer_push` で `~/.local/share/backscratcher-coding-agents/copilot/<版>/` に送り、接続先でも SHA-256 を照合して展開する |

## 4. 検証の手順

1. 接続先で `providers.json` を 2 つ作ります (権限 600)。中身は文書の例のとおりで、`baseUrl` は `https://<アカウント名>.openai.azure.com/openai`、`wireModel` は `gpt-4.1-mini`、`modelId` は `gpt-4.1-mini` です。
    - `providers-chat.json`: `"azure": { "apiVersion": "2024-10-21" }` (文書の例と同じ)
    - `providers-responses.json`: 上に `"wireApi": "responses"` を加え、`apiVersion` を 2025-03-01-preview にしたもの (Q-015。2024-10-21 は Responses API に対応しておらず 404 になる)
2. それぞれについて、`exec_run` で次を実行します。環境変数は `COPILOT_PROVIDERS_CONFIG`、`COPILOT_OFFLINE=true`、`HTTPS_PROXY` (セッションが渡すもの) です。
    - 応答: `copilot --model myazure/gpt -p "Reply with the single word: pong"`
    - ツールの実行: 作業用のディレクトリで `copilot --model myazure/gpt --allow-all-tools -p "Create a file named hello.txt containing the text hello, then run 'cat hello.txt' with bash and report the output."`
3. `proxy_status` で、`<アカウント名>.openai.azure.com:443` への接続が許可されて通ったことと、ほかの宛先がないことを確かめます。

Copilot CLI の要求の大きさ (`proxy_status` の送信バイト数と、Azure の応答の `usage` から分かる場合はトークン数) を記録し、第 6 章の容量の記述の測定値にします。

## 5. 判定 (受入条件)

1. Chat Completions と Responses API のそれぞれで、`-p` の応答に `pong` が含まれ、終了コードが 0 である。
2. それぞれで、ツールの実行により接続先に `hello.txt` (中身 `hello`) ができ、`bash` の実行結果が応答に含まれる。
3. `proxy_status` で、Azure OpenAI への通信がクライアント経由 HTTP プロキシを通ったことと、許可先以外への接続がないことを確かめる。`NODE_EXTRA_CA_CERTS` などの証明書の追加の設定なしで成功している。
4. 後片付けの後に、第 2.2 節の 3 項目が作業前と一致する。キーのファイル、`providers.json`、コンテナー、一時ディレクトリが残っていない。
5. 文書が第 6 章のとおりで、`go test ./internal/doclinks`、`make check-encoding check-modes`、CI の全ジョブが成功する。

判定 1〜3 のいずれかを満たさない場合は、作業を止め、結果と原因の調査を示して、扱いを新しい Q で確かめます。

## 6. 文書の変更

`docs/ja/coding-agents.md` を次のとおりに変えます。英語版も同じコミットで同じ内容にします。版や細部は、検証の結果で埋めます。

検証済みの範囲 (BYOK の表):

```markdown
| 実際の Azure OpenAI との通信と応答 (Copilot CLI) | 検証済 | Oracle Linux 9.8 のコンテナー (Podman) の Copilot CLI <版> (Linux 版) から、クライアント経由 HTTP プロキシ (許可先は `<リソース名>.openai.azure.com:443` だけ) を通して、Azure OpenAI の gpt-4.1-mini のデプロイへ。Chat Completions と Responses API で、`-p` の応答とツールの実行 (ファイルの作成と `bash`) を確認。証明書の追加の設定なし |
```

BYOK の節の本文 (Q-015、Q-016。測定値は検証のやり直しで確かめた値にする):

```markdown
変更前: プロバイダーに `"wireApi": "responses"` を加えると、Responses API (`<baseUrl>/responses?api-version=...`) を使います。
変更後: プロバイダーに `"wireApi": "responses"` を加えると、Responses API (`<baseUrl>/responses?api-version=...`) を使います。
        Responses API では、`apiVersion` に 2025-03-01-preview 以降を指定します。2024-10-21 では 404 になり、CLI はモデルが見つからないと表示します。
追加 (「ツール呼び出しとストリーミングに対応している必要があります」の後):
        Copilot CLI の 1 回の要求は、システムの指示とツールの定義を含めて約 1 万 5000 トークンになります (Copilot CLI 1.0.125 で測定)。
        Azure OpenAI のデプロイの容量 (1 分あたりのトークン数) がこれより小さいと、429 の応答で再試行を続け、応答が返りません。
        容量は 1 分あたり 3 万トークン以上を目安にします。
```

「HTTPS のエンドポイントとプロキシ」の節の文:

```markdown
変更前: 公開の認証局の証明書 (Azure OpenAI など) では追加の設定は不要と考えられますが、実際の Azure OpenAI では未検証です。
変更後: 公開の認証局の証明書 (Azure OpenAI など) では、追加の設定は要りません。
```

### 6.1. help_get の異常終了の修正 (PR-02)

検証の途中で見つかった不具合を、Q-013 の回答 (B) に従って直します。

- **不具合**: 出力の秘匿が有効なとき (`--redact`、`--redact-pattern`、セッションの秘密の登録)、`help_get` を呼ぶと、`internal/tools/policy.go` の `redactOutput` が `v.Interface().(T)` で panic し、`backscratcher --mcp` が終了します。出力の型 `T` が `any` で、値が nil のためです。
- **修正**: `redactOutput` で、複製した値が nil の interface の場合 (`v.Kind() == reflect.Interface && v.IsNil()`) は、型アサーションをせずに `out` をそのまま返します。ほかの型の扱いは変えません。
- **自動試験**: `internal/tools` に、秘匿を有効にした `Deps` で `help_get` を呼び、panic せずに使い方の文章が返ることを確かめる試験を加えます。修正の前にこの試験が panic で失敗することも確かめます。
- **文書**: 利用者から見た仕様は変わらないため、文書は変えません。
- **Pull Request**: 文書の変更 (PR-01) とは別の Pull Request (PR-02) にし、CI の全ジョブの成功を確かめてからマージします。リリースは行いません。

## 7. 秘密情報の扱い

- API キーは `S/key` (権限 600) と、接続先の `providers-*.json` (権限 600) にだけ置きます。表示、記録、文書、コミット、PR への記載をしません。`providers-*.json` を作るときは、キーをコマンドの引数に書かず、ファイルから読み込みます。
- サブスクリプション ID、テナント ID、サインインしたアカウントは、記録と文書に書きません。アカウント名 (`bs-it11-...`) は、削除の後に記録に書いてよいものとします。
- 後片付けで、キーのファイル、`providers-*.json`、`S/azcfg` を削除します。リソースの削除でキーも無効になります。

## 8. 進め方

- 作業 (Azure の操作、接続先の準備、検証、文書の変更) は kiro-cli に委譲します。モデルは `auto`、`claude-sonnet-5.5`、`claude-opus-5.5` の順に使い、品質が足りない場合に次のモデルへ切り替えます。kiro-cli は `kiro-cli chat --no-interactive --trust-all-tools --model <モデル> "<依頼>" < /dev/null` でバックグラウンドで動かし、文書の変更は git の worktree で行わせます。
- まとめ役 (claude code) は、管理監督 (依頼、進行の記録、全体管理文書と対策元の残課題一覧の更新)、レビュー (委譲先の結果と差分の確認、判定)、ユーザーとの対話の窓口 (デバイス コードの受け渡し、サブスクリプションの確認、Q) を行います。コミット、push、Pull Request の作成とマージは、まとめ役が行います。
- 委譲先への依頼には、第 7 章の秘密情報の扱いを含めます。委譲先がキーやサブスクリプション ID を出力した場合は、まとめ役がその出力を記録に転記しません。
- ユーザーにお願いするのは、デバイス コードでのサインインと、サブスクリプションの確認です。
- 文書の変更は 1 つの Pull Request (PR-01) にし、CI の全ジョブの成功を確かめてからマージします。
- 第 6.1 節の修正は、別の Pull Request (PR-02) にします。kiro-cli が git の worktree の別のブランチで修正と試験を行い、まとめ役が差分をレビューします。
- 記録 (この案件の文書と、対策元の残課題一覧) は PR #272 で更新し、案件の終わりにマージします。
- リリースは作りません。

## 9. 知見の反映計画

Table: 知見の反映計画

| 反映先 | 内容 |
| --- | --- |
| `docs/ja/coding-agents.md` (と英語版) の BYOK の検証済みの範囲 | 第 6 章の行 |
| `docs/ja/coding-agents.md` (と英語版) の「HTTPS のエンドポイントとプロキシ」 | 第 6 章の文 |
| `docs/ja/coding-agents.md` (と英語版) の BYOK の節の本文 | 第 6 章の Responses API の版の条件と、容量の注意 (Q-015、Q-016) |

## 10. 残課題一覧の扱い

- この案件の残課題一覧 (`261213-backlog-iteration11-backlog.md`) は、見送りの決定や範囲外の気付きが生じた時点で作ります。作業がすべて終わった後に、全体を再構築します。
- 対策元の BL-193 (`261212-backlog-iteration9-backlog.md`) は、この文書を作った時点で「対応中」にし、PR-01 のマージの後に「対応済」にします。

## 11. 設計の選択

Table: 設計の選択

| 番号 | 内容 | 理由 |
| --- | --- | --- |
| 1 | Azure CLI を Python の仮想環境で一時ディレクトリに入れ、`AZURE_CONFIG_DIR` も一時ディレクトリにする | システムとユーザーの `~/.azure` を変えず、後片付けで消せるため |
| 2 | デプロイの SKU は `GlobalStandard` を先に試し、クォータがなければ `Standard` にする | 利用できるリージョンが広く、クォータが付きやすいため |
| 3 | デプロイの容量を 100 (10 万 TPM) にする | Copilot CLI の 1 回の要求が約 1 万 5000 トークンで、容量 10 では 429 で応答しなかったため (Q-014)。従量課金のため費用は増えない |
| 4 | Copilot CLI は、検証の時点の最新のリリースを、`SHA256SUMS.txt` と照合して使う | コーディング エージェントのスキルの手順 (取得、照合、配置) に従うため |
| 5 | 応答の確認の問い合わせに、決まった単語 (`pong`) を返させる | 判定を機械的に行えるため |
