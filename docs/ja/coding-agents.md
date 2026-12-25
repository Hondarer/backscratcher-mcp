# 隔離環境への CLI 型 AI コーディング エージェントの導入

> [!NOTE]
> この文書が正本です。英訳は [../en/coding-agents.md](../en/coding-agents.md) にあります。内容が一致しない場合は日本語版が優先されます。

接続先から直接インターネットへ通信できない隔離環境でも、SSH 経由の中継で Copilot、agy、Claude Code、Codex、Grok の CLI を利用できます。  
この文書では、CLI を接続先のユーザー領域へ配置し、[code-server](code-server.md) のターミナルから利用する構成と検証手順を説明します。  
主要な CLI 型コーディング エージェントにおける検証状況は [検証済みの範囲](#検証済みの範囲) の各表を参照してください。

利用者が用意したモデルを使う [BYOK](#byok-利用者が用意するモデル) では、Copilot CLI と画面内の Copilot Chat を GitHub へのサインインなしで使えます。

code-server 用スキルは CLI 型 AI コーディング エージェントの導入・認証を自動実行しません。  
エージェント向けの手順のひな型は [backscratcher-coding-agents スキル](../../.agents/skills/backscratcher-coding-agents/SKILL.md) にあります。CLI ごとのインストーラーは含みません。

## 接続の構成

接続先へ SSH の標準入出力で到達でき、接続元から認証サービスや AI API へ通信できることを前提にします。  
接続先からインターネットへの直接通信や、接続先のサービス設定の変更は必要ありません。  
必要な通信を SSH 経由で中継できることが条件です。  
この構成は、完全オフラインでの推論を可能にするものではありません。

```mermaid
flowchart LR
    Browser[接続元のブラウザー] -->|ローカル転送| Editor[接続先の code-server]
    Editor --> Terminal[ターミナル内のコーディング エージェント]
    Terminal --> Proxy[接続先の HTTP プロキシ]
    Proxy -->|SSH stdio| Bridge[接続元の backscratcher bridge]
    Bridge --> API[認証サービス・AI API]
```

Figure: 接続先でのコーディング エージェントの接続構成

CLI 本体、依存物、設定の転送には `transfer_push` を使用します。  
転送やコマンドの実行は接続先を変更するため、接続先を `--allow-write` 付きで起動する必要があります。  
ブラウザーへの画面転送と CLI からの外部通信は、それぞれ [ポート転送](port-forward.md) と [クライアント経由 HTTP プロキシ](client-proxy.md) が担当します。

## 登録と通信経路

登録のコマンドや設定は、`backscratcher register` で表示できます ([登録コマンドの生成](client.md#登録コマンドの生成-register))。  
プロキシのオプションを含む長い設定は、[プロファイル](client.md#接続先のプロファイル-profile) に書いて `--profile` で指定すると、繰り返さずに済みます。

code-server の登録コマンドにプロキシのオプションを組み合わせます。  
以下の `api.vendor.example` と `auth.vendor.example` は説明用であり、実際の CLI のバージョン・認証方式に必要な宛先へ置き換えてください。

```bash
backscratcher bridge --proxy \
    --proxy-allow-host 'api.vendor.example:443' \
    --proxy-allow-host 'auth.vendor.example:443' \
    --forward-local-allow-host '127.0.0.1:80[0-7]?' -- \
    ssh -T target /path/to/backscratcher --mcp \
    --allow-write --permit-proxy --permit-forward-local
```

`job_start` で起動する code-server には `HTTP_PROXY`、`HTTPS_PROXY` と小文字版が設定され、ターミナルの子プロセスにも通常は継承されます。  
プロキシを有効にしてから code-server を起動してください。  
CLI が認証付き HTTP プロキシに対応しているか、シェル設定が環境変数を上書きしていないかを確認してください。  
プロキシ URL には認証情報が含まれるため、`env` や `printenv` で出力しないでください。

`backscratcher` は `NO_PROXY` を変えず、そのまま引き継ぎます。  
code-server の `start` は、`HTTP_PROXY` か `HTTPS_PROXY` が設定されている場合、既存の項目を残したまま、`127.0.0.1`、`localhost`、`::1` のうち足りないものを `NO_PROXY` に加えます ([個別の拡張機能の追加導入](code-server.md#個別の拡張機能の追加導入))。  
外部 API が `NO_PROXY` に含まれているとプロキシを通さず直接通信を試みるため、接続先に合わせて見直してください。  
許可先には推論 API だけでなく、ログイン、トークン更新、必要な追加機能の宛先も含めてください。  
拒否の調査には `proxy_status` を使用してください。

HTTP CONNECT 後の TLS 通信は復号されません。  
CLI が独自の通信実装を使う場合や、平文 HTTP の Upgrade を必要とする場合は別途互換性確認が必要です。

## CLI の配置

1. 接続先の OS・CPU・libc と空き容量を確認します。Linux x86_64 での起動確認を、Windows や arm64 の確認として扱わないでください。
2. 接続元で対象環境用の配布物を取得し、バージョン、配布元、SHA-256 を記録します。公式の署名・ハッシュが提供される場合は照合します。
3. `transfer_push` で専用ディレクトリ (例: `~/.local/share/backscratcher-coding-agents/<CLI>/<version>/`) へ転送し、接続先でも SHA-256 を照合します。実行権限とランタイム・共有ライブラリを確認します。
4. 最初は絶対パスで `--version` と `--help` を実行します。利用者の PATH やシェル起動ファイルを変更せずに確認できます。
5. code-server のターミナルから対話起動し、認証後に小さな検証用ディレクトリで推論・編集・コマンド実行を確認します。

接続元のコマンドがシンボリック リンクの場合、リンク先の実体と必要な同梱ファイルを転送します。  
npm 版はエントリ ポイントだけでは動きません。  
対象環境用の依存物と対応する Node.js が必要です。  
code-server 同梱の Node.js を CLI のランタイムとして利用できるとは限りません。  
自己更新や追加ツールの自動取得も別の通信・依存物を要求するため、初回検証では固定バージョンを使います。

## 認証と CLI ごとの確認

Table: CLI ごとの確認点

| CLI | 導入・認証で確認する点 |
| --- | --- |
| Copilot | ネイティブ版と npm 版を区別する。npm 版には Node.js 22 以降が必要になる。リモート環境ではデバイス コード認証や対応トークンによる認証を検討する |
| agy | 同名コマンドとの混同を避け、配布元とバージョンを記録する。対象版の認証方法、ランタイム、プロキシ対応を実機で確認する |
| Claude Code | ネイティブ配布物と OS 要件を確認する。HTTP/HTTPS プロキシに対応している。認証先と利用するモデル基盤に応じて許可先を設定する |
| Codex | 対象 OS 用の配布物と同梱ヘルパーを確認する。ChatGPT または API キー認証を選択し、ヘッドレス環境の認証手順とサンドボックス要件を確認する |
| Grok | 同名 CLI があるため配布元とバージョンを固定する。対象版のログイン、API 接続、プロキシ対応、補助プロセスを確認する |

デバイス コード認証に対応した CLI での通信例です。  
bridge は TLS を復号せず、中継のみを行います。

```mermaid
sequenceDiagram
    participant CLI as 接続先の CLI
    participant Bridge as 接続元の bridge
    participant Auth as 認証サービス
    participant User as 利用者のブラウザー
    CLI->>Bridge: プロキシ経由でデバイス認証を開始
    Bridge->>Auth: 認証要求
    Auth-->>Bridge: 認証 URL と一時コード
    Bridge-->>CLI: 認証情報を中継
    CLI-->>User: URL と一時コードを案内
    User->>Auth: ログイン・承認
    CLI->>Bridge: 認証完了を確認
    Bridge->>Auth: トークン取得要求
    Auth-->>Bridge: トークン
    Bridge-->>CLI: トークンを含む TLS 通信を中継
```

Figure: デバイス コード認証の通信例

デバイス コード認証では接続元のブラウザーを利用できますが、接続先の CLI 自身も認証サーバーへ通信できる必要があります。  
ブラウザー認証が `localhost` へ戻る方式では、接続元のブラウザーの localhost と接続先の localhost は別です。  
そのため、対応するデバイス認証を使うか、コールバックのポートを別途ローカル転送してください。

Copilot CLI では `/login` でアカウント (`GitHub.com`) を選び、`Sign in with a device code` を選びます。  
`Sign in with your browser` は接続先の localhost へ戻る方式のため、使用しないでください。

キーチェーンなどの安全な保存先がない接続先 (コンテナーや最小構成の Linux) では、認証後に `System vault not available` と表示され、トークンを `~/.copilot/config.json` (パーミッション 600) へ平文保存するかを問われます。  
拒否すると、サインインは取り消されます。  
使い捨ての検証環境では `1. Yes, store in plain text (insecure)` を選択できますが、共有環境や長期間使用する接続先では平文保存の可否を利用者と確認してください。  
GitHub 側の認可は、GitHub の設定の Applications から別途取り消せます。

認証は利用者が行い、API キーやトークンをドキュメント、ツール引数、会話履歴、検証ログへ貼り付けないでください。  
認証ファイルを含むホーム ディレクトリ全体を複製しないでください。  
同じ接続先ユーザーでは CLI の認証情報や会話履歴も共有され得るため、別アカウントを併用する場合は CLI が正式に対応する設定領域の分離方法を確認してください。

公式資料: [Copilot の導入](https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/install-copilot-cli)、[Copilot の認証](https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/authenticate-copilot-cli)、[Claude Code の導入](https://code.claude.com/docs/en/setup)、[Claude Code のネットワーク設定](https://code.claude.com/docs/en/network-config)、[Codex の認証](https://learn.chatgpt.com/docs/auth?surface=cli)。

## 隔離と終了

隔離の境界は接続先の OS・コンテナー・ファイル権限です。  
code-server 内から起動した CLI のファイル操作・コマンド実行には、backscratcher の MCP ツール用のパス・コマンド制限や承認は適用されず、その内容も MCP の操作ログには記録されません。  
プロキシのログは接続先と結果を記録するもので、CLI の操作内容の監査を代替しません。

外部サービスへの通信では、プロンプトやコードが送信されます。  
隔離環境内で実行することと、データを外部へ送らないことは別の条件です。  
CLI 独自のサンドボックスも、接続先のカーネル機能やコンテナー設定によって動作しない場合があります。

MCP 接続終了時には code-server とプロキシ・転送を停止します。  
code-server のターミナルで対話実行していた CLI は、ターミナルのシェルが backscratcher とは別のセッションにあっても、ターミナルが閉じることで終了します (検証済みの範囲を参照)。  
`nohup` や `setsid` などでターミナルから切り離して起動した子孫のプロセスは、残る可能性があります。  
すべてのプロセスが必ず終了するとはみなさないでください。  
配置したバイナリ、認証情報、履歴、作業ファイルは切断だけでは削除されません。

## 名前解決が必要な内蔵ツール

HTTP プロキシは DNS 自体を中継しません。  
プロキシ対応のプログラムはホスト名をプロキシへ渡し、名前解決は接続元で行われます。  
一方、接続前に接続先で名前解決を行う内蔵ツールは、DNS のない接続先では失敗します。

Copilot CLI の内蔵 Web Fetch も接続前に名前解決を行うため、`WebFetchBlockedUrlError: failed to lookup address information: Name or service not known` で失敗します。  
宛先許可を追加しても解消しません。  
両端で [remote-dns](remote-dns.md) を有効にしてから code-server を起動してください。  
`backscratcher-connect` スキルが、名前解決用の共有ライブラリ (アダプター) を接続先に配置し、`--remote-dns-library` に指定するパスを示します。

- 拒否 (HTTP 403、`CONNECT tunnel failed, response 403`) は DNS 障害ではありません。`proxy_status` で拒否理由を確認してください。
- 画面内の Copilot Chat など、VS Code の拡張ホスト・エージェント ホストで動く処理には、code-server の [専用コピー モード](remote-dns.md#code-server-の拡張エージェント-ホストへの適用) が必要です。
- 代替としてプロキシ対応の `curl` などを使う場合も、必要なホスト・ポートへの明示的な許可が必要です。

## Copilot の許可先

Table: Copilot の許可先

| 用途 | 許可先 | 備考 |
| --- | --- | --- |
| ログイン、API、推論 | `github.com:443`、`api.github.com:443`、`*.githubcopilot.com:443`、`copilot-proxy.githubusercontent.com:443` | Copilot の利用に必要 |
| Copilot Chat の BYOK モデル一覧 (`https://main.vscode-cdn.net/extensions/copilotChat.json`) | `main.vscode-cdn.net:443` | 一覧を取得する場合だけ必要 |
| VS Code の「新しい Copilot CLI セッション」による接続先への Copilot CLI の導入 | `gh.io:443`、`raw.githubusercontent.com:443`、`release-assets.githubusercontent.com:443` | 許可しない場合は導入が `403` で失敗する |
| Copilot CLI の自動更新 | `release-assets.githubusercontent.com:443` | 未許可では起動時に `Error auto updating: TypeError: fetch failed` と表示され、プロキシ履歴にこの宛先の拒否が記録される。CLI の利用には影響しない |

画面内の Copilot Chat は、起動時に [BYOK](#byok-利用者が用意するモデル) の既知モデル一覧を `main.vscode-cdn.net` から取得します ([取得処理の実装](https://github.com/microsoft/vscode/blob/main/extensions/copilot/src/extension/byok/vscode-node/byokContribution.ts))。  
未許可の場合は `Failed to update known models list` が記録されます。  
取得を許可する場合は `--proxy-allow-host main.vscode-cdn.net:443` を追加してください。  
実行中のセッションでは、[`proxy_rules_update`](client-proxy.md#proxy_rules_update-bridge) でも反映できます。  
テレメトリや実験用の宛先 (`mobile.events.data.microsoft.com`、`default.exp-tas.com` など) は不要です。

## BYOK (利用者が用意するモデル)

BYOK (Bring Your Own Key) は、利用者が用意したモデルのエンドポイントと API キーで推論する方式です。  
Copilot CLI も画面内の Copilot Chat も、BYOK のモデルは GitHub へのサインインなしで使えます。  
GitHub の認証が要る機能 (Copilot CLI の `/delegate`、GitHub MCP サーバー、Chat のインライン補完など) は使えません。  
推論の要求とプロンプトは、指定したエンドポイントへ送られます。

接続先からエンドポイントへの経路は、ほかの通信と同じく `bridge` が中継します。  
接続元や閉じたネットワーク内のエンドポイントには [リモート転送](port-forward.md) を、外部のエンドポイントには [クライアント経由 HTTP プロキシ](client-proxy.md) の許可先 (例: `<リソース名>.openai.azure.com:443`) を使ってください。

### Copilot CLI

エンドポイントを `providers.json` に書き、環境変数 `COPILOT_PROVIDERS_CONFIG` でそのパスを指定します。  
`COPILOT_OFFLINE=true` を指定すると、GitHub のサーバーへの通信 (テレメトリを含む) を行いません。  
次は Azure OpenAI の例です。  
`apiKey` は実際のキーに置き換え、ファイルの権限はユーザー本人だけに絞ってください。

```json
{
  "providers": [
    {
      "name": "myazure",
      "type": "azure",
      "baseUrl": "https://<リソース名>.openai.azure.com/openai",
      "apiKey": "<API キー>",
      "azure": { "apiVersion": "2024-10-21" }
    }
  ],
  "models": [
    { "id": "gpt", "provider": "myazure", "wireModel": "<デプロイ名>", "modelId": "gpt-4.1" }
  ]
}
```

起動時に `--model myazure/gpt` でモデルを選びます (対話中は `/model`)。  
`type: azure` の場合、CLI は `<baseUrl>/deployments/<wireModel>/chat/completions?api-version=<apiVersion>` へ `api-key` ヘッダーでキーを送ります。  
プロバイダーに `"wireApi": "responses"` を加えると、Responses API (`<baseUrl>/responses?api-version=...`) を使います。  
Responses API では、`apiVersion` に 2025-03-01-preview 以降を指定してください。  
2024-10-21 では 404 になり、CLI はモデルが見つからないと表示します。

モデルとエンドポイントは、ツール呼び出しとストリーミングに対応している必要があります ([BYOK モデルの利用](https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/use-byok-models))。  
Copilot CLI の 1 回の要求は、システムの指示とツールの定義を含めて約 1 万 2000 トークンになります (Copilot CLI 1.0.125 で測定)。  
Azure OpenAI のデプロイの容量 (1 分あたりのトークン数) がこれより小さいと、CLI は 429 の応答を表示せずに再試行を続け、応答が返りません。  
ツールの実行では 1 分に複数回の要求があるため、容量は 1 分あたり 3 万トークン以上を目安にしてください。

### 画面内の Copilot Chat

1. チャット欄のモデル選択から「+」を選び、言語モデルの画面の「モデルの追加」で提供元 (Azure、OpenAI、Custom Endpoint など) を選びます。
2. グループ名と API キーを入力します。ユーザー データの `User/chatLanguageModels.json` が開きます。
3. `models` の `id`、`name`、`url` を埋めて保存します。Azure では、`url` にデプロイの Chat Completions の URL を指定します (例: `https://<リソース名>.openai.azure.com/openai/deployments/<デプロイ名>/chat/completions?api-version=2024-10-21`)。
4. ブラウザーでページを読み込み直します。登録したモデルがモデル選択に表示されます。

`*.openai.azure.com` 以外の URL を指定した場合、Chat はキーを `Authorization: Bearer` ヘッダーで送信します。

キーは秘密情報としてセキュア ストレージに保存され、ファイルの `apiKey` には参照 (`${input:chat.lm.secret...}`) だけが書かれます。  
`apiKey` が受け付けるのはこの参照だけです。  
キーは画面から入力し、ファイルに直接書かないでください。  
直接書いた値はキーとして使われず、Azure の提供元では Microsoft アカウントでのサインイン (Entra ID の認証) を求められます。

サインインしていない場合、チャット欄に「Set BYOK utility models」と表示され、補助処理 (進行中の表示文の生成など) は動きません。  
この表示の「Configure」から設定 `chat.byokUtilityModelDefault` を「Main Agent Model」(`mainAgent`) にすると、補助処理にも選択中の BYOK のモデルが使われ、表示は消えます。  
補助処理の要求も同じエンドポイントへ送られます。  
補助処理ごとに別のモデルを使う場合は、`chat.utilityModel` と `chat.utilitySmallModel` に、登録した BYOK のモデルを指定してください。

### HTTPS のエンドポイントとプロキシ

クライアント経由 HTTP プロキシを使う場合、接続先の CLI と code-server は `HTTPS_PROXY` に従って `CONNECT` で接続元を経由し、TLS は接続先のプロセスとエンドポイントの間で結ばれます。  
そのため、エンドポイントの証明書は接続先の側で検証されます。  
公開の認証局の証明書 (Azure OpenAI など) では、追加の設定は要りません。  
社内の認証局など、接続先が信頼していない認証局の証明書を使うエンドポイントでは、次のように認証局の証明書を渡してください。

- **Copilot CLI**: 認証局の証明書 (PEM) を接続先に置き、`NODE_EXTRA_CA_CERTS` にそのパスを指定して起動します。Windows 版と Linux 版の両方で、指定しないと証明書の検証で失敗し、指定すると応答します。
- **画面内の Copilot Chat (Linux)**: `NODE_EXTRA_CA_CERTS` は使われません。接続先の既定の証明書の束 (Ubuntu では `/etc/ssl/certs/ca-certificates.crt`) と認証局の証明書をつないだファイルをユーザーの領域に作り、code-server を起動する `job_start` の `env` で `SSL_CERT_FILE` にそのパスを指定します。
- **画面内の Copilot Chat (Windows)**: `NODE_EXTRA_CA_CERTS` と `SSL_CERT_FILE` のどちらも使われず、`unable to verify the first certificate` で失敗します。認証局を Windows の証明書ストア (ローカル コンピューターの「信頼されたルート証明機関」) に登録すると、環境変数なしで接続できます。登録には管理者の権限が要り、接続先に残る設定のため、backscratcher では行いません。必要な場合は、接続先の管理者の了承を得て登録してください。

画面内の Copilot Chat は、エンドポイントのホスト名が `localhost` の場合、`HTTPS_PROXY` があってもプロキシを通さずに接続先の `localhost` へ直接接続します。接続元のエンドポイントには、リモート転送を使ってください。

## Copilot CLI のコピーが動作しない場合

通常のターミナルではコピーできるのに、Copilot CLI の対話画面内でだけ、`Copied` と表示されてもクリップボードが更新されない場合の対処です。

マウス操作が有効な間は Copilot がマウス入力を受け取るため、ドラッグでは code-server 側の選択を作れません。  
`Shift` を押しながらのドラッグや `Ctrl+Shift+C` でもコピーできません。

Table: Copilot CLI のコピー方法

| 方法 | 手順 | 制限と向く場面 |
| --- | --- | --- |
| コマンド パレットで表示範囲をコピー (推奨) | `Ctrl+Shift+P` で `Terminal: Select All` を実行し、続けて `Terminal: Copy Selection` を実行する。ブラウザー外のエディターなどへ貼り付け、必要な部分を切り出す | Copilot CLI では、そのとき画面に表示されている範囲 (枠やステータス行を含む) だけがコピーされ、画面外の会話は含まれない。ホイールでスクロールしてから実行すると、その表示範囲がコピーされる。部分的な選択はできない。頻繁に使う場合は 2 つのコマンドにキーを割り当てる |
| `/share` で保存 | 会話をファイルへ保存し、エディターで開いてコピーする | 部分的な選択や、画面に収まらない長い出力に向く |
| マウス処理の無効化 | `copilot --continue --no-mouse` で再開し、マウスで選択・コピーする | ホイール スクロールが効かないなど、操作性が下がる |

推奨の方法なら、ホイール スクロールなど Copilot のマウス操作を維持できます。  
`Copied` の表示だけで成功とは扱わず、ブラウザー外へ貼り付けて確認してください。  
関連する報告は [Copilot CLI Issue #2082](https://github.com/github/copilot-cli/issues/2082) (`mouse: false` による回避、Copied 表示後もクリップボードが変わらない報告) と [code-server Issue #7938](https://github.com/coder/code-server/issues/7938) (TUI のマウス処理による選択・コピーの問題) にあります。

通常のターミナルからもコピーできない場合は別の原因です。  
ブラウザーのクリップボード権限やアクセス URL を確認してください。  
関連する操作と設定は [Copilot の公式リファレンス](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference) を参照してください。

## 検証済みの範囲

### Copilot CLI

検証環境は、Copilot CLI 1.0.83 (`copilot-linux-x64.tar.gz`、[github/copilot-cli の v1.0.83](https://github.com/github/copilot-cli/releases/tag/v1.0.83)、SHA-256 `ffbe1c429664b8a05efed67ecdb467123e40fcaa3c6c14ef9a98ba74da4687b7`)、code-server 4.144.0、および `--network none` (外部へのルートなし) で起動した Oracle Linux 10.2 / x86_64 / glibc 2.39 の Podman コンテナーです。  
接続経路は `ProxyCommand` (`podman exec -i` による標準入出力中継) 経由のコンテナー内 sshd です。  
表の「操作」の行は、同じ構成のコンテナーへの `podman exec -i` による直接接続と、[remote-dns](remote-dns.md) の専用コピー モードで起動した code-server のターミナルで検証しています。  
[Copilot CLI のコピーが動作しない場合](#copilot-cli-のコピーが動作しない場合) の対処は、Copilot CLI 1.0.83、code-server 4.144.0、Microsoft Edge の組み合わせで確認しています。  
コピーされる範囲は、Chrome for Testing 148 (WSLg) から Windows のクリップボードへコピーした内容で確認しています。

Table: Copilot CLI の検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| 配置 (転送・ハッシュ照合・依存物確認) | 検証済 | 上記の Oracle Linux 10.2 の Podman コンテナー環境 |
| 起動 (`--version`・`--help`) | 検証済 | 上記の Oracle Linux 10.2 の Podman コンテナー環境 |
| ターミナル (描画・入力・Ctrl-C・リサイズ) | 検証済 | 上記の Oracle Linux 10.2 の Podman コンテナー環境 (code-server 内) |
| クリップボード ([コマンド パレットの方法](#copilot-cli-のコピーが動作しない場合) によるコピー) | 検証済 | 上記の Oracle Linux 10.2 の Podman コンテナー環境 (code-server 内からブラウザー外へコピー) |
| 認証 (デバイス コード方式による別ブラウザーからのログイン) | 検証済 | 上記の Oracle Linux 10.2 の Podman コンテナー環境 |
| 認証 (有効期限後の維持) | 検証済 | 外部への経路がない内部ネットワークだけにつながる Oracle Linux 9.8 のコンテナー (Podman。踏み台のコンテナーを `ProxyCommand` の `ssh -W` で経由)。Copilot CLI 1.0.123 にデバイス コードでサインインしてから約 24 時間の後、backscratcher v20261208.1.0 のクライアント経由 HTTP プロキシだけを通して `copilot -p "hello"` を実行し、再びサインインを求められずに応答が返った |
| 推論 (直接通信を遮断し bridge 経由のみで応答取得) | 検証済 | 上記の Oracle Linux 10.2 の Podman コンテナー環境 |
| 内蔵 Web Fetch (接続先に DNS がない状態で [remote-dns](remote-dns.md) を併用) | 検証済 | 上記の Oracle Linux 10.2 の Podman コンテナー環境 |
| 操作 (承認後のファイル作成・編集、読み取り専用コマンド実行) | 検証済 | 上記の Oracle Linux 10.2 の Podman コンテナー環境 (`podman exec -i` 直接接続、remote-dns 専用コピー モードの code-server ターミナル) |
| 終了 (MCP 切断による `backscratcher`・code-server・ターミナル・Copilot CLI・待ち受けポート・一時ディレクトリの終了と削除。配置物・認証情報・作業ファイルは残存) | 検証済 | 上記の Oracle Linux 10.2 の Podman コンテナー環境 |
| 通常の TCP による SSH 接続経路 | 検証済 | 外部への経路がない内部ネットワークだけにつながる Oracle Linux 9.8 のコンテナー (Podman。踏み台のコンテナーを `ProxyCommand` の `ssh -W` で経由) へ `ssh` で接続し、code-server のターミナルから Copilot CLI 1.0.123 にデバイス コードでサインインして、クライアント経由 HTTP プロキシだけを通して応答が返った |
| 複数接続 (別接続の起動・認証状態・切断の影響) | 検証済 | 同じコンテナーへの 2 つ目の接続 (VS Code スキルの sshd を経由) でサインインの状態が使え、1 つ目の接続を `session stop` で終えた後も応答が返った |
| [許可先](#copilot-の許可先) の「ログイン、API、推論」の 4 つだけを許可した認証と対話応答 | 検証済 | 上記の Oracle Linux 10.2 の Podman コンテナー環境 |
| BYOK モデル一覧 (`copilotChat.json`) の取得 | 検証済 | 上記の Oracle Linux 10.2 の Podman コンテナー環境。`main.vscode-cdn.net:443` の許可後に、接続先から直接取得した |
| VS Code の「新しい Copilot CLI セッション」による接続先への Copilot CLI の導入 | 検証済 | [VS Code の Remote - SSH での接続の検証済みの範囲](vscode-remote-ssh.md#検証済みの範囲) に記載 |

### BYOK

検証の推論先は、接続元のホストで動作する Azure OpenAI 形式のダミー エンドポイント (Chat Completions と Responses API に固定の文を返し、指示に応じてツール呼び出しを返す検証用サーバー) です。  
接続先からはリモート転送 (接続先の `127.0.0.1:18443` から接続元のダミー) で到達します。  
HTTPS の検証では、検証用の認証局で発行した証明書でダミーを HTTPS 化し、クライアント経由 HTTP プロキシ (許可先はダミーのホスト名とポートのみ) で到達します。  
GitHub へのサインインは使用しません。

Table: BYOK の検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| Copilot CLI 1.0.105 (`copilot-win32-x64.zip`、SHA-256 `34e16e9cf47de0e1534920171d6f39fa246638bddbb6ece820870b382bcc061a`): `COPILOT_OFFLINE=true` の有無両方、Chat Completions / Responses API、`-p` 応答、`--allow-all-tools` (`create`・`powershell`) | 検証済 | Windows 11 Enterprise (ビルド 26300、amd64) の Hyper-V 仮想マシン、`exec_run` から実行 |
| 画面内の Copilot Chat (code-server 4.144.0、GitHub Copilot Chat 0.72.0): Azure 提供元の BYOK 登録・応答、`create_file`・`read_file` | 検証済 | 同上、ホストの Chrome から操作 |
| Copilot CLI 1.0.105 Linux 版 (`copilot-linux-x64.tar.gz`、SHA-256 `aba1f06f27bc0447656647f76e0a4cf58b4b2a341c75ff04a750982b6aeb6bd2`): Windows 版と同じ確認 (`create`・`bash`) | 検証済 | 同じ仮想マシン上の WSL 2 (WSL 3.0.3、Ubuntu 24.04、x86_64、glibc 2.39)。接続先は `ssh <接続先> wsl -d ubuntu -- <backscratcher> --mcp` |
| 画面内の Copilot Chat (Linux 版 code-server 4.144.0): Windows と同じ確認 | 検証済 | 同上、ホストの Chrome から操作 |
| Copilot CLI 1.0.105 (Windows 版・Linux 版) の HTTPS とクライアント経由プロキシ (`NODE_EXTRA_CA_CERTS` なしでの検証失敗・ありでの応答とツール実行、`proxy_status` で許可宛先のみ経由) | 検証済 | Windows 版は上記仮想マシン、Linux 版は同仮想マシンの WSL 2 (WSL の sshd と ProxyJump で接続) |
| 画面内の Copilot Chat (Linux 版 code-server 4.144.0) の HTTPS とクライアント経由プロキシ (`SSL_CERT_FILE` で成功、`NODE_EXTRA_CA_CERTS` のみで失敗、`localhost` はプロキシ非経由) | 検証済 | 同上の WSL 2、ホストの Chrome から操作 |
| 画面内の Copilot Chat (Windows 版 code-server 4.144.0) の HTTPS とクライアント経由プロキシ (`NODE_EXTRA_CA_CERTS` と `SSL_CERT_FILE` のどちらでも検証失敗することを確認) | 検証済 | 上記の仮想マシン、ホストの Chrome から操作 |
| 画面内の Copilot Chat (Windows) で認証局をローカル コンピューターの `Root` 証明書ストアに登録した場合の環境変数なしでの応答・ツール実行 | 検証済 | 上記の仮想マシン、ホストの Chrome から操作 |
| 画面内の Copilot Chat (Windows) の補助用モデル (`chat.byokUtilityModelDefault` を `mainAgent` に設定) | 検証済 | 同上 |
| 画面内の Copilot Chat (Linux) の補助用モデル (`chat.byokUtilityModelDefault` を `mainAgent` に設定) | 検証済 | Oracle Linux 9.8 のコンテナー (Podman) の code-server 4.144.0 (GitHub Copilot Chat 0.72.0)、Windows 11 のブラウザーから操作。Azure 提供元の BYOK でダミーを登録して応答が返り、進行中の表示文を作る補助用の要求と本体の要求がダミーに届いた |
| code-server のターミナルでの BYOK を使う対話モードの Copilot CLI | 検証済 | 同上の code-server のターミナルで、`COPILOT_PROVIDERS_CONFIG`、`COPILOT_OFFLINE=true`、`NO_PROXY=127.0.0.1,localhost` を設定し、対話モードの Copilot CLI 1.0.123 で応答が返り、要求がダミーに届いた |
| `chat.utilityModel`・`chat.utilitySmallModel` による個別の指定 | 検証済 | 同上。2 つの設定に 2 つ目の BYOK のモデルを指定すると、補助用の要求はそのモデルのデプロイメントに、本体の要求は選択中のモデルのデプロイメントに届いた |
| 実際の Azure OpenAI との通信と応答 (Copilot CLI) | 検証済 | Oracle Linux 9.8 のコンテナー (Podman) の Copilot CLI 1.0.125 Linux 版から、クライアント経由 HTTP プロキシ (許可先は `<リソース名>.openai.azure.com:443` だけ) を通して、Azure OpenAI (eastus2、GlobalStandard) の gpt-4.1-mini (2025-04-14) のデプロイへ。Chat Completions (`apiVersion` 2024-10-21) と Responses API (`apiVersion` 2025-03-01-preview) で、`-p` の応答とツールの実行 (ファイルの作成と `bash`) を確認。証明書の追加の設定なし。Responses API は `apiVersion` 2024-10-21 では 404。容量 10 (1 分あたり 1 万トークン) では 429 の再試行が続き、応答しない |

### その他の CLI

Table: その他の CLI の検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| agy 1.4.12、Claude Code 2.1.316、Codex 0.166.0、Grok 1.0.70 の `--version` 起動 | 検証済 | 接続元の Linux x86_64 で、単体実行と、同じマシンの `backscratcher` の PTY 付き `job_start` を確認 (Codex は読み取り専用ファイル システムで PATH 用エイリアス作成不可の警告を出すが、バージョン表示には影響しない) |
| agy 1.5.26、Claude Code 2.1.332、Codex 0.174.0、Grok 1.0.106 の配布元照合 (Grok を除く)、接続先への配置、認証、推論 | 検証済 | 外部への経路がない内部ネットワークだけにつながる Oracle Linux 9.8 のコンテナー (Podman。踏み台のコンテナーを `ProxyCommand` の `ssh -W` で経由)。接続元で取得した配布物 (Grok 以外は配布元のハッシュと照合) を `~/.local/share/backscratcher-coding-agents/<CLI>/<版>/` に置き、接続先でも SHA-256 を照合して `--version` を確認。backscratcher v20261208.1.0 のクライアント経由 HTTP プロキシだけを通して、それぞれサインインと応答が成功 |

配布元、照合、認証方式、許可先は次のとおりです。  
許可先は、`proxy_status` で許可の記録が出た宛先です。

Table: その他の CLI の配布元と許可先

| CLI | 配布元 | 照合 | 認証方式 | 許可先 |
| --- | --- | --- | --- | --- |
| agy 1.5.26 | `https://antigravity.google/cli/install.sh` が読む `linux_amd64.json` の URL (`cli_linux_x64.tar.gz`) | manifest の SHA-512 と一致 | ブラウザーでの Google のサインイン | `oauth2.googleapis.com`、`www.googleapis.com`、`daily-cloudcode-pa.googleapis.com`、`aicode.googleapis.com`、`play.googleapis.com` |
| Claude Code 2.1.332 | `claude-code-releases/2.1.332/linux-x64/claude` (`stable` が指す版) | 同じ場所の `manifest.json` の `linux-x64` の SHA-256 と一致 | URL とコードの貼り付け | 記録なし (`proxy_status` のイベントの保持件数を超えた) |
| Codex 0.174.0 | GitHub `openai/codex` の `rust-v0.174.0` の `codex-package-x86_64-unknown-linux-musl.tar.gz` | GitHub の digest と一致 | `codex login --device-auth` | `auth.openai.com`、`chatgpt.com`、`ab.chatgpt.com` |
| Grok 1.0.106 | `https://x.ai/cli/grok-1.0.106-linux-x86_64` (`https://x.ai/cli/stable` が指す版) | 公式のハッシュが公開されていないため、配布元との照合はしていない | デバイスのサインイン | `auth.x.ai`、`cli-chat-proxy.grok.com`、`grok.com`、`storage.googleapis.com` |

### 検証の記録

新しく検証したときは、この文書の検証済みの範囲に、OS・CPU・libc、CLI と code-server と backscratcher のバージョン、配布元・ハッシュ、認証方式 (秘密値を除く)、許可先、検証済みの段階と失敗理由を記載します。

## 制限

- code-server のターミナル上で CLI 型コーディング エージェントが行う操作は `backscratcher` の MCP ツールを経由しないため、`backscratcher` のポリシー制限 (`--allow-command`、`--allow-path` など)、伏せ字 (`--redact`)、確認 (`--confirm`)、操作ログの対象外です。
- 接続先で直接名前解決を行う内蔵ツール (Web Fetch など) は、閉鎖環境では [remote-dns](remote-dns.md) を併用しないと動作しません。
- code-server 内の Copilot CLI でコピーが `Copied` 表示のままブラウザーのクリップボードへ反映されない場合は、[コマンド パレットの方法](#copilot-cli-のコピーが動作しない場合) を使用する必要があります。
- Windows 版 code-server の画面内 Copilot Chat は、`NODE_EXTRA_CA_CERTS` や `SSL_CERT_FILE` による独自認証局の信頼に対応しません。ローカル コンピューターの `Root` 証明書ストアへ登録する必要があります。
- Windows の接続先のエージェント (Copilot Chat など) が、Windows PowerShell 5.1 の `Invoke-WebRequest` などのターミナルのコマンドで取得する場合、その通信はクライアント経由のプロキシを通りません ([クライアント経由 HTTP プロキシの制限](client-proxy.md#制限))。
- Grok は公式のハッシュを公開していないため、配布元と照合できません。
