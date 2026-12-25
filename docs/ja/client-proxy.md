# クライアント経由 HTTP プロキシ

> [!NOTE]
> この文書が正本です。英訳は [../en/client-proxy.md](../en/client-proxy.md) にあります。内容が一致しない場合は日本語版が優先されます。

接続先から外部へ直接通信できない環境において、HTTP プロキシに対応した接続先アプリケーションの HTTP / HTTPS 通信を、接続元の `bridge` のネットワーク経由で中継します。既存の SSH セッションの標準入出力のみを使用し、SSH のポート転送は不要です。既定では無効です。HTTP 以外の TCP 通信や逆向きの通信には [ポート転送](port-forward.md) を使用します。

本機能は `sshd` の転送機能を使用しないため、`sshd` の `no-port-forwarding` や `AllowTcpForwarding no` では制限されません。接続先で `--permit-proxy` を指定した場合にのみ利用できます。

この文書では、`bridge` がインターネットに出るときに使うプロキシを「インターネット向けプロキシ」、接続先の `127.0.0.1` で待ち受けて `bridge` へ中継するプロキシを「接続先中継プロキシ」と呼びます ([3 つのプロキシ](ssh-proxy.md#3-つのプロキシ))。`reason` に現れる `the upstream proxy` は、インターネット向けプロキシを指します。

## 起動

接続元と接続先の両方で明示的に有効化し、`bridge` に宛先許可規則を指定します。

```bash
backscratcher bridge --proxy --proxy-allow-host 'packages.example.com:443' -- \
    ssh -T target /path/to/backscratcher --mcp --permit-proxy
```

- `bridge` 側では `--proxy` と 1 件以上の `--proxy-allow-host` (複数指定可)、接続先では `--permit-proxy` を指定します。
- 片側のみの有効化、両端のチャネルのプロトコルの版の不一致、または不正な許可規則がある場合は起動エラーになります。`backscratcher` のバージョンだけが違う場合は、警告を出して続行します。
- `--no-transfer` とも併用できます。
- `--proxy-deny-host HOST[:PORT]` (複数指定可) で明示的な拒否規則を指定できます。
- `--proxy-deny-private` (値なし、`--proxy` 必須、既定無効) は、ループバック、リンク ローカル、プライベート、未指定アドレス (`0.0.0.0/8`、`::/128`) を拒否規則に固定します。`proxy_rules_update` では解除できません。
- `--proxy-deny-unresolved` (値なし、`--proxy` 必須、既定無効) は、拒否範囲を設定していて、インターネット向けプロキシを経由する場合に、接続元で名前を解決できない宛先を拒否します。`proxy_rules_update` では解除できません。詳細は [宛先許可・拒否規則](#宛先許可拒否規則) を参照してください。
- `--proxy-idle-timeout 時間` (例: `30m`、`--proxy` 必須) は、`CONNECT` のトンネルと平文の HTTP の本文の無通信タイムアウトを設定します。既定は `5m`、`0` で無効です。1 秒未満の正の値と負の値は起動エラーになります。詳細は [上限と終了](#上限と終了) を参照してください。
- MCP でのセッション中の規則変更を許可する場合は `--proxy-allow-rule-updates` を追加します。指定しなければ更新ツールは公開されません。

`bridge` の全オプションは [クライアント サブコマンド リファレンス](client.md#書式)、接続先の全オプションは [リファレンスのオプション](reference.md#オプション) を参照してください。

```mermaid
flowchart LR
    subgraph Target["接続先"]
        App["アプリケーション"] --> Proxy["127.0.0.1<br/>認証付き HTTP プロキシ"]
    end
    subgraph Client["接続元"]
        Bridge["bridge<br/>宛先許可規則"]
        InternetProxy["インターネット向けプロキシがある場合"]
    end
    Proxy <-->|"SSH stdio / Binary Framing (v3)"| Bridge
    Bridge <--> External["外部サーバー"]
    Bridge <--> InternetProxy
    InternetProxy <--> External
```

Figure: クライアント経由 HTTP プロキシの通信経路

通常の HTTP プロキシ要求と `CONNECT` メソッドに対応します。TLS の復号や証明書の差し替えは行いません。接続先は Linux / Windows、`bridge` は Linux / Windows / macOS に対応します。

## 経路と制限

### 宛先許可・拒否規則

`--proxy-allow-host` と `--proxy-deny-host` には、接続先の `--allow-host` と同じく、ホスト名の glob または CIDR 表記と任意のポート番号を指定します (例: `packages.example.com:443`、`*.example.com:443`、`10.0.0.0/8:443`)。カンマ区切りで複数の規則を指定できます。

- **優先順位**: 許可と拒否の両方に一致する宛先は拒否します。
- **照合の正規化**: 規則とホストは、大文字と小文字、末尾のドット (`example.com.`)、IP アドレスの表記 (IPv6 の省略形、IPv4 射影アドレス `::ffff:127.0.0.1` など) の違いを同一視して照合します。
- **`unix:` の規則**: 宛先は TCP のため、理由を示して拒否します。
- **ホスト名の規則**: 要求されたホスト名を検査します。
- **許可の CIDR 規則**: 1 つの規則の範囲に、宛先のすべての IP アドレスが入る場合に許可します。複数の規則を合わせてすべてのアドレスを覆っても、許可しません。宛先がホスト名の場合は、`bridge` 側で名前解決した IP アドレスで判定します。
- **拒否の CIDR 規則**: 宛先の IP アドレスが 1 つでも範囲に入る場合に拒否します。宛先がホスト名の場合は、許可の CIDR 規則と同じく、`bridge` 側で名前解決した IP アドレスで判定します。
- **名前解決の回数**: 1 件の要求の判定 (拒否、許可、接続元で解決できない名前の検査) では、宛先名を 1 回だけ解決し、同じアドレスの集合で判定します。解決結果は接続をまたいで保存しません。2 件目以降の要求と接続時の再検査では、そのつど解決し直します。
- **直接接続とインターネット向けプロキシ**: 接続時に実際のアドレスを検査するのは、`bridge` から直接接続する場合だけです。インターネット向けプロキシ (`HTTP_PROXY`、`HTTPS_PROXY`。`NO_PROXY` に一致する宛先は直接接続) を経由する接続では、宛先名を接続元の名前解決と照合し、インターネット向けプロキシが解決して接続するアドレスは検査しません。
- **`--proxy-deny-private`**: 指定しない限り、ループバック、リンク ローカル、プライベート、未指定アドレス (`0.0.0.0/8`、`::/128`)、閉鎖網の固定 IP への要求も通します。指定すると、[ネットワークの宛先](reference.md#ネットワークの宛先---allow-host) の 10 個の CIDR を拒否規則に固定して `deny_hosts` に含め、許可したホスト名でも解決したアドレスのどれか、または実際に接続するアドレスが範囲に入れば拒否します。`proxy_status` は `deny_private` を `true` で返し、無効なときは省略します。
- **`--proxy-deny-unresolved`**: 拒否範囲 (CIDR の拒否規則、または `--proxy-deny-private`) があり、インターネット向けプロキシを経由する要求の宛先名を接続元で解決できないときに、その要求を拒否します。名前解決の失敗と、アドレスが空の応答が対象です。
    - **指定した場合**: ほかの宛先拒否と同じ HTTP `403` (本文 `Forbidden`) を返します。`CONNECT` も拒否します。`proxy_status` の `reason` には `cannot resolve <ホスト> locally to check it against the denied ranges (--proxy-deny-unresolved); the upstream proxy would resolve it` を記録します。
    - **指定しない場合**: 要求を通します。接続先の操作ログの `proxy_connect` に、`result` を `allowed`、`reason` を `unresolved: denied ranges not checked` として記録します。
    - **対象外**: 宛先がリテラル IP アドレスの要求、拒否規則が CIDR を含まない名前だけの構成、拒否範囲がない構成では、何も行いません。

### 環境変数と適用範囲

- **接続元の環境変数**: `bridge` は起動時の `HTTP_PROXY`、`HTTPS_PROXY`、`NO_PROXY` (および小文字版) を参照し、インターネット向けプロキシ経由の通信にも対応します。接続先の環境変数は接続元へ引き継がれません。中継失敗時に直接接続へ自動で切り替えたり再試行したりすることはありません。
- **接続先子プロセスへの環境変数設定**: `exec_run` および `job_start` で起動するプロセスには、セッション環境の適用後に `HTTP_PROXY` と `HTTPS_PROXY` (および小文字版) へ接続先中継プロキシの URL を自動設定し、`NO_PROXY` は維持します。続けて DNS の自動設定、`--unset-env`、ツール引数の `env` の順に適用します (Windows では環境変数名の大文字・小文字を区別しません)。
- **各ツールの優先順位**: `net_request_http` で `proxy` 引数 (プロキシ URL または `none`) を明示指定した場合はその指定が優先され、省略時は接続先中継プロキシ設定と `NO_PROXY` に従います (`unix_socket` または `connect_to` の指定時は直接接続します)。`exec_sudo` は `sudo` 自身の環境変数引き継ぎ規則に従うため、プロキシ環境変数が自動伝播するとは限りません。
- **制限の範囲**: 本機能は OS 全体の通信を隔離しません。`CONNECT` は許可されたポートへの任意の TCP ストリームを中継できるため、必要な宛先とポートのみを許可してください。接続先の `--allow-host` はネットワーク ツール (`net_*`) に対する制限として引き続き適用されます。

### DNS と許可対象外の切り分け

本機能は HTTP プロキシであり、接続先 OS の DNS 問い合わせは中継しません。プロキシへホスト名を渡す通信では、接続元 (インターネット向けプロキシ利用時はその経路) で名前解決されます。そのため、ネットワークを持たないコンテナーで `getaddrinfo` や `nslookup` が失敗しても、プロキシ経由の HTTP / HTTPS 通信は成立します。プロキシ接続前に `getaddrinfo` で独自の名前解決を行う Linux / glibc 上のプログラムには、[接続元を使う名前解決 (remote-dns)](remote-dns.md) (`--remote-dns`) を併用してください。

`proxy_status` の `destination not allowed` は宛先許可規則による拒否であり、DNS エラーではありません (HTTP では `403`、HTTPS では `CONNECT` に対する `403`)。`--proxy-deny-unresolved` による拒否も HTTP `403` を返しますが、`proxy_status` の `reason` には前述のエラー文字列が記録されます。許可済みホストの通信、拒否されたホストとポート、アプリ側のエラーを照合して判断してください。

### Windows の接続先

Windows の接続先では、PowerShell 7 の `Invoke-WebRequest`、git、Python の `urllib.request` は、`HTTPS_PROXY` だけで接続先中継プロキシを使います。次の 2 つの HTTP クライアントには追加の指定が必要です。

Table: Windows の接続先で追加の指定が必要な HTTP クライアント

| HTTP クライアント | 症状 | 対処 |
|---|---|---|
| `curl.exe` (Windows 同梱、TLS は Schannel) | `CONNECT` は成功するが、証明書の失効確認先 (CRL、OCSP) に届かず `CRYPT_E_REVOCATION_OFFLINE` (終了コード 35) で失敗する | `--ssl-revoke-best-effort` (確認できなければ省略) を指定する。失効確認を維持する場合は、認証局の CRL・OCSP の宛先を `--proxy-allow-host` で許可する |
| Windows PowerShell 5.1 の `Invoke-WebRequest`・`Invoke-RestMethod` | `HTTPS_PROXY` を読まず、接続先で名前解決しようとして失敗する | `-Proxy` と `-ProxyCredential` を指定する (下記) |

```powershell
$u = [Uri]$env:HTTPS_PROXY
$user, $pass = $u.UserInfo.Split(':', 2)
$cred = New-Object PSCredential($user, (ConvertTo-SecureString ([Uri]::UnescapeDataString($pass)) -AsPlainText -Force))
Invoke-WebRequest -UseBasicParsing -Proxy "http://$($u.Authority)" -ProxyCredential $cred https://api.github.com/zen
```

プロキシの URL には認証情報が含まれるため、変数の値を表示しないでください。

- 接続先の `backscratcher.exe` を PowerShell 7 から起動した場合、そこから起動した Windows PowerShell 5.1 は PowerShell 7 の `PSModulePath` を受け継ぎ、上の `ConvertTo-SecureString` が「module could not be loaded」で失敗します。`exec_run` の `env` で `PSModulePath` をマシンの値 (`[Environment]::GetEnvironmentVariable('PSModulePath','Machine')` の結果) に設定してください。
- PowerShell 7 は最初の要求を認証なしで送り、`407` を受けてから認証付きで再送します。そのため、要求ごとに `proxy_status` に `reason` が `authentication`、`result` が `failed` のイベントが 1 件記録されますが、要求自体は成功します。
- `winget` は `HTTPS_PROXY` を使わず、接続先中継プロキシを経由しません。管理者設定 `ProxyCommandLineOptions` で有効になる `winget` の `--proxy` も、ダウンロード処理 (WinINet) が認証情報付きの URL を受け付けず `InternetOpen() failed.` (`0x80070057`) で失敗するため使用できません。

## 認証と診断

接続先中継プロキシは IPv4 ループバック (`127.0.0.1`) の動的ポートのみで待ち受け、セッション固有のトークンによるプロキシ認証を要求します。

- 同一ユーザーの外部プロセスからプロキシを利用する場合は、`sys_get_info` の `proxy_url_file` が示すファイルから認証付きプロキシ URL を読み取れます。このファイルの内容を会話や通常のログへ貼り付けないでください。
- URL ファイルは接続ユーザーのみが読み取れる権限で作成され、正常終了時および切断時に削除されます (権限を確保できない場合は起動に失敗します)。強制終了等でファイルが残った場合でも、そのトークンは次のセッションでは使用できません。
- 通常のツール結果、操作ログ、進捗通知に含まれるセッション トークンは、`--redact` の指定にかかわらず伏せ字化されます。

### proxy_status (bridge)

`bridge` が公開する読み取り専用ツール `proxy_status` で、中継の状態や拒否された宛先と理由を確認できます。

```json
{"after_seq": 0, "max_events": 20}
```

- **入力**: `after_seq` (0 以上の整数、既定 `0`)、`max_events` (1〜100、既定 `20`。`0` は省略と同じ)。
- **出力**: 次の表の項目。

Table: proxy_status の出力

| 項目 | 意味 | 省略される条件 |
| --- | --- | --- |
| `enabled` | プロキシが有効か (常に `true`) | なし |
| `state` | セッションの状態 (`ready` または `disconnected`) | なし |
| `idle_timeout_ms` | 無通信タイムアウトのミリ秒。無効なら `0` | なし |
| `allow_hosts` | 宛先の許可規則 | なし |
| `deny_hosts` | 宛先の拒否規則。`--proxy-deny-private` で固定した範囲を含む | なし |
| `deny_private` | `--proxy-deny-private` のとき `true` | 無効時 |
| `deny_unresolved` | `--proxy-deny-unresolved` のとき `true` | 無効時 |
| `rules_revision` | 規則の世代番号 | なし |
| `connections` | 確立して開いている接続の一覧 | なし |
| `active_connections` | セッションで開いているストリームの数 (ポート転送など、ほかの機能の分を含む) | なし |
| `events` | 接続のイベントの履歴 | なし |
| `next_seq` | 続きを取得するときに `after_seq` に渡す値 | なし |
| `truncated` | 履歴の脱落または未返却のイベントがあるか | なし |

`connections` は確立して開いている接続 (HTTP の要求ストリームと `CONNECT`) の配列で、`connection_id` の昇順です。非 DNS の同時接続数の上限 (56) を超えないため打ち切りはありません。各要素は次の項目を含みます。

- `connection_id` (イベントの `connection_id` と同じ)、宛先の `host` と `port`、`opened` (確立時刻、RFC 3339)、`age_ms` (確立からのミリ秒)、`idle_ms` (最後にいずれかの向きへデータが流れてからのミリ秒)
- `bytes_to_destination` (宛先へ向かったバイト数) と `bytes_from_destination` (宛先から戻ったバイト数)。HTTP の要求ストリームでは、`bridge` がストリームから読んだ要求とストリームへ書いた応答のバイト数 (ヘッダーを含む) を、ストリームで送った全要求について合計した値です。

`events` は直近 100 件を保持し、`seq` の昇順で返します。各要素は `seq`、`time`、`connection_id`、`side`、`host`、`port`、`result` (`allowed` / `denied` / `failed` / `closed`)、`reason`、`count` を持ちます。`count` は通常 `1` で、連続した認証失敗をまとめたイベントではその件数です。継続取得時は前回の `next_seq` を `after_seq` に渡します。`truncated` は履歴の脱落または未返却のイベントがあることを示します。

- 1 つの接続 (HTTP の要求ストリームまたは `CONNECT`) の試行につき、確立 (`allowed`) または失敗 (`denied` / `failed`) のイベントを 1 件記録します。HTTP の要求ストリームでは、最初の要求に応答が届いた時点で `allowed` が決まります。
- 確立した接続の終了時には、同じ `connection_id`、`host`、`port` に加え、`reason`、`duration_ms` (確立から終了までのミリ秒)、`bytes_to_destination`、`bytes_from_destination` を持つ `closed` のイベントを 1 件記録します。確立イベントの `seq` を `after_seq` に渡すと、`closed` を含む後続イベントだけを読めます。失敗と拒否の接続に `closed` はありません。
- HTTP の要求ストリームの 2 件目以降の要求を宛先の規則で拒否した場合は、新しい `connection_id` で `denied` のイベントを 1 件記録し、そのストリームを閉じます ([平文の HTTP の接続の再利用](#平文の-http-の接続の再利用))。
- `connection_id` はポート転送と共通のカウンターから試行開始時に採番され、上限到達による拒否や認証失敗にも付きます。`side` は拒否または失敗が決まった側 (`bridge` または `target`) で、`allowed` と `closed` では省略します。

接続の試行のイベント (`allowed`、`denied`、`failed`) の `reason` は、次の固定文字列のいずれかです。

Table: 接続の試行のイベントの reason

| `reason` | 意味 |
| --- | --- |
| `connection established` | 接続が確立した (`allowed`) |
| `destination not allowed` | 宛先の許可規則に一致しないか、拒否規則に一致する (`denied`) |
| `connection limit reached` | 同時接続数の上限に達した (`denied`) |
| `authentication` | 接続先中継プロキシの認証に失敗した (`failed`)。`count` に連続失敗件数が入る |
| `connection refused`、`host unreachable`、`name not resolved`、`connection timeout`、`connection failed` | 宛先への接続に失敗した (`failed`) |

`--proxy-deny-unresolved` で拒否した試行 (`denied`) の `reason` だけは、宛先名を含む `cannot resolve <ホスト> locally to check it against the denied ranges (--proxy-deny-unresolved); the upstream proxy would resolve it` になります。同じ宛先を通した場合の `bridge` 側の確立の `reason` は、`connection established` のままです。

`closed` のイベントの `reason` は次のとおりです。

Table: closed のイベントの reason

| `reason` | 意味 |
| --- | --- |
| `closed by peer` | どちらかの端が正常に閉じた。HTTP の要求ストリームでは、`Connection: close` の応答を送り終えた場合を含む |
| `connection reset` | 強制切断または読み書きのエラーで終了した |
| `idle timeout` | 無通信タイムアウト (`--proxy-idle-timeout`、既定 5 分) で閉じた。HTTP の要求ストリームでは、要求本文の読み取りまたは応答の書き込みが進まなかった場合と、次の要求の待機時間 (90 秒、無通信タイムアウトが短ければその値) を超えた場合 |
| `session ended` | MCP セッションの終了で閉じた |

同じメタ情報は `bridge` の標準エラーにも出力されます。リクエスト本文、URL のパスやクエリ、資格情報は診断情報に含まれません。通信が拒否された場合は `host`、`port`、`reason` を確認し、利用者が判断した必要な宛先のみを許可してください。更新ツールが有効なら再起動せずに反映でき、無効なら起動オプションの変更と再接続が必要です。エージェントが独断で許可範囲を広げてはいけません。

### proxy_rules_update (bridge)

`bridge` を `--proxy --proxy-allow-rule-updates` 付きで起動すると、セッション内の宛先許可・拒否規則を変更する `proxy_rules_update` を公開します。接続先の追加オプションは不要です。プロキシを無効にした状態で後から有効化する機能ではありません。

1. `proxy_status` で現在の `allow_hosts`、`deny_hosts`、`rules_revision` を取得します (初期世代は `1`)。
2. 利用者が承認した変更を加えた **両リスト全体** を、取得した世代番号とともに渡します。差分追加の API ではないため、維持する既存宛先も含めます。

```json
{
  "expected_revision": 1,
  "allow_hosts": ["api.github.com:443", "hondarer-soft.com:443"],
  "deny_hosts": []
}
```

- 戻り値は更新後の `allow_hosts`、`deny_hosts`、`rules_revision` です。
- 入力の規則をすべて検証してから一括で交換します。不正な規則や世代番号の不一致では変更されません (競合時は `proxy_status` を読み直してください)。
- 拒否 (`deny_hosts`) が許可 (`allow_hosts`) より優先します。空の `allow_hosts` は新規接続をすべて拒否します。
- `--proxy-deny-private` で固定した範囲は、`deny_hosts` に含めて送っても重複せず、省略しても外れません。更新が置き換えるのは固定範囲以外の拒否規則です。`--proxy-deny-unresolved` も更新では外れません。
- 更新後の規則は、新しい中継接続と、平文の HTTP ストリームで続く各要求に適用します。処理中の要求と既存の `CONNECT` トンネルは切断しませんが、要求の間で待機中の平文の HTTP ストリームは閉じます。
- 変更は現在のセッションのメモリ内のみで有効です (`bridge` の標準エラーに世代番号と両リストを記録します)。設定ファイルは書き換えず、次回接続時は起動オプションの規則に戻ります。
- 対象はクライアント経由 HTTP / HTTPS プロキシのみです。接続先の `--allow-host`、ポート転送の許可規則、`remote-dns` の設定は変更しません。

### 接続先の操作ログ

接続先の操作ログには、次のレコードが記録されます。

- `proxy_connect`: HTTP 要求 1 件または `CONNECT` 1 件ごとに記録します。
    - **記録する項目**: 種別 (`http` / `connect`)、宛先のホストとポート、結果 (`allowed` / `denied` / `failed`)、理由を記録します。HTTP 要求には `stream_reused` (保持ストリームの再利用時は `true`) を付け、再利用時の理由はストリームを開いた要求と同じになります。
    - **記録しない項目**: URL のパス・クエリ、ヘッダー、本文、資格情報は記録しません。
    - **HTTP 要求の `allowed`**: `allowed` は `bridge` への中継ストリームを開けたことを示し、宛先への接続の成功は示しません。`bridge` からの接続が後から失敗した場合 (HTTP `502`) も `allowed` と記録されます。
    - **接続元で宛先名を解決できない場合**: インターネット向けプロキシを経由する要求の宛先名を接続元で解決できず、拒否範囲を検査せずに通した場合は、`reason` が `unresolved: denied ranges not checked` (`result` は `allowed`) です。`--proxy-deny-unresolved` で拒否した場合は、`reason` が `destination not allowed` です。
- `proxy_auth_failed`: プロキシ認証失敗 (HTTP `407`) の件数を記録します。最初の失敗は即座に 1 件として記録し、以降は 1 分ごとにまとめて出力します (セッション終了時に未記録分があれば終了時に出力します)。認証前の要求の宛先は記録しません。

## 平文の HTTP の接続の再利用

平文の HTTP (`http://`) の要求は、接続を再利用して送ります。

```text
アプリケーション -- (1 接続) -- 接続先中継プロキシ -- (ストリーム) -- bridge -- (宛先への接続) -- 宛先
```

- **接続先**: アプリケーションの 1 接続ごとに、直前の宛先 (ホストとポート) へのストリームを 1 本だけ保持します。次の要求の宛先が同じならそのストリームで送り、異なれば保持していたストリームを閉じて新しく開きます。平文の HTTP のストリームは、アプリケーションの接続 1 本あたり 1 本までで、別の接続とは共有しません。
- **`bridge`**: 1 本のストリームの中で、宛先 (またはインターネット向けプロキシ) への接続を Keep-Alive で再利用します。ストリームが閉じると宛先への接続も閉じます。宛先へ新しく直接接続するたびに、実際に接続する宛先のアドレスを検査します。
- **宛先の検査**: `bridge` は、ストリームの 2 件目以降の要求でも送信前に宛先の許可・拒否規則と `--proxy-deny-unresolved` を検査します。拒否した要求には `403` を `Connection: close` 付きで返し、ストリームを閉じます。
- **保持の終わり**: アプリケーションの接続の切断、要求または応答の `Connection: close`、次の要求の待機時間超過 (90 秒、`--proxy-idle-timeout` が短ければその値)、`proxy_rules_update` による規則変更 (要求の間で待機中のストリームのみ)、通信エラー、セッション終了のいずれかで閉じます。
- **閉じた直後の要求**: 保持していたストリームを `bridge` が閉じた直後に要求を送った場合、本文のない要求は新しいストリームで 1 回だけ再送します。本文のある要求は再送せず、`502` を返します。
- `CONNECT` (HTTPS) は 1 本のトンネルで通信するため、この再利用の対象外です。

## 上限と終了

- **同時接続数**: セッション全体の同時接続数上限は 64 ですが、8 枠は [remote-dns](remote-dns.md) 専用に予約されるため、HTTP プロキシ・[ポート転送](port-forward.md)・ファイル転送など非 DNS 種別の合計上限は 56 です。接続先中継プロキシの待ち受けも、認証前と無通信の接続を含めて 56 接続までを受け付け、超過した接続には `503` を返します。上限での拒否は `proxy_status` のイベント (`connection limit reached`) と `bridge` の標準エラーに記録します。
- **フレームとウィンドウ**: 1 フレームあたりのデータ ペイロードは最大 32 KiB (生バイナリ、Base64 なし)、片方向のストリーム フロー制御ウィンドウは 512 KiB です。制御フレームとキープ アライブが最優先で送られ、MCP メッセージとストリーム データはバイト数ベースで公平に共有されます。
- **タイムアウト**: `bridge` からの接続、および HTTP の最初の要求と応答のヘッダー待ちは 30 秒、終了時の待機は最大 5 秒です。無通信タイムアウト (`--proxy-idle-timeout`、既定 5 分、`0` で無効) は、チャネル開始時に接続先へ伝達されて両端で同じ値を `CONNECT` トンネルと平文の HTTP の本文に適用します (LLM のストリーミング応答や SSE のように無出力時間が長い用途では延ばします)。値を伝えない以前の版の `bridge` と接続する場合は 5 分を使います。平文の HTTP で次の要求を待つ時間は 90 秒 (無通信タイムアウトが短ければその値) です。
- **HTTP エラー応答**: 宛先拒否は `403`、プロキシ認証失敗は `407`、同時接続上限到達は `503`、`bridge` からの接続失敗は `502`、接続確立タイムアウトは `504` を返します。`CONNECT` 確立後の通信障害はストリームのクローズで通知します。セッション切断時には待ち受けと全中継接続を閉じます。
- **途中で切れた応答**: 平文の HTTP (`http://`) の応答本文が中継の途中で切れた場合 (SSH の切断、宛先サーバーの切断、タイムアウト)、接続先中継プロキシは応答の終わりを示さずに、プロキシを利用するアプリケーションとの接続を閉じ、短い本文が正常な応答として扱われることを防ぎます。長さもチャンク形式の終わりも示さず接続の切断で本体の終わりを表す応答では、途中切断を区別できません。また、応答の書き込み開始後も要求本文の送信を継続するため、要求本文の完了前に応答を返す宛先とも通信できます。
- **MCP 制限オプションとの関係**: 接続先の `--tools` や読み取り専用 (`--allow-write` なし) は MCP ツールの公開範囲を制御するものであり、プロキシ経由の通信自体は制限しません。プロキシ通信の可否は両端の明示的な有効化と `bridge` の `--proxy-allow-host` で管理してください。

## 検証済みの範囲

Table: 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| 接続先中継プロキシ、許可・拒否規則 (CIDR を含む)、`--proxy-deny-private` (既定は制限なし。固定範囲は `proxy_rules_update` で解除不可)、認証、同時接続上限、`proxy_status` (`connections`、`closed` の理由、`deny_private`)、`proxy_rules_update`、操作ログ、平文の HTTP 応答の途中切断時の接続切断 (チャンク形式、`Content-Length` 付き、`bridge` チャネル切断)、要求本文の完了前に返る応答の中継 | 検証済 | 自動テスト (`internal/clientproxy`)。CI (GitHub Actions: `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 macOS)) |
| `--proxy-deny-unresolved` (既定は通し、`proxy_connect` の `reason` に `unresolved: denied ranges not checked` を記録。指定時は拒否。拒否範囲なしでは無動作。`proxy_rules_update` で解除不可。`proxy_status` の `deny_unresolved`)、直接接続の実アドレス検査と、インターネット向けプロキシを経由する要求の宛先名を接続元で解決して行う検査 (解決失敗・空応答の双方) | 検証済 | 自動テスト (`internal/clientproxy`)。CI は上の行と同じ |
| 1 件の要求の判定での宛先名の解決 (解決は 1 回、拒否と許可が同じアドレスの集合で判定、接続をまたぐ保存なし、複数の規則を合わせた被覆は不許可、解決失敗) | 検証済 | 自動テスト (`internal/policy`、`internal/clientproxy`) |
| `--proxy-idle-timeout` (既定、`0` で無効、範囲外と `--proxy` なしの起動エラー)、`hello` 伝達 (非送信の旧版 `bridge` では 5 分)、短時間での無通信 `CONNECT` / 平文 HTTP 本文の切断、`0` で非切断、`proxy_status` の `idle_timeout_ms` | 検証済 | 自動テスト (`internal/clientproxy`、`internal/channel`、`internal/bridge`)。CI は上の行と同じ |
| 平文の HTTP の接続の再利用 (同一宛先の 1 ストリーム共用、宛先変更時の切替、別接続の非共有、`bridge` での宛先接続再利用、2 件目以降の宛先検査による `403` と `denied` イベント、`proxy_rules_update` 時の待機ストリーム終了、`Connection: close`、次要求の待機時間、本文なし要求の再送、`proxy_connect` の `stream_reused` と理由の引き継ぎ) | 検証済 | 自動テスト (`internal/clientproxy`)。CI は上の行と同じ |
| インターネット向けプロキシ (`bridge` の `HTTPS_PROXY`) 経由の中継 (`net_request_http`、`curl` による `api.github.com` 取得、未許可宛先の `403`) | 検証済 | 外部経路のない Podman コンテナーを接続先とし、Squid 6.10 (Basic 認証、資格情報は URL エンコードして URL に指定) を経由 |
| Windows の接続先での `curl.exe` (`--ssl-revoke-best-effort`) と Windows PowerShell 5.1 (`-Proxy`・`-ProxyCredential`) による `api.github.com:443` への HTTPS 通信と未許可宛先の `403` | 検証済 | Windows 11 Enterprise (ビルド 26300、amd64)、curl 8.21.0 (Schannel)、Windows PowerShell 5.1.26100 |
| Windows の接続先での PowerShell 7 `Invoke-WebRequest`、git `ls-remote`、Python `urllib.request` による `HTTPS_PROXY` のみでの `api.github.com:443` / `github.com:443` への HTTPS 通信と未許可宛先の `403`、PS 5.1 の `PSModulePath` 置換、PS 7 の要求ごとの `407` イベント、`winget` が `HTTPS_PROXY` を使わないこと | 検証済 | Windows 11 Pro for Workstations (10.0.26300.10075、amd64)。同一マシンの `backscratcher.exe --mcp --permit-proxy`。PowerShell 7.7.0、Windows PowerShell 5.1.26100.10068、git 2.56.0.windows.3、Python 3.14.3、winget v1.30.310 |
| Windows の接続先で、環境変数を使わない Windows PowerShell 5.1 `Invoke-WebRequest` (`-Proxy` なし) がプロキシを通らないこと | 検証済 | Windows 11 Enterprise (10.0.26300、amd64) に `--proxy --proxy-allow-host github.com:443` で接続し、`exec_run` で `https://github.com` を取得。送信許可時は `curl.exe` と `Invoke-WebRequest` がともに 200 で `proxy_status` に記録されたのは `curl.exe` のみ。全プロファイルの送信既定を Block にした状態では `curl.exe` が 200、`Invoke-WebRequest` が接続失敗。curl 8.23.0 (Schannel)、Windows PowerShell 5.1.26100 |
| Windows の接続先での `winget --proxy` への接続先中継プロキシの URL 指定時の失敗 (`InternetOpen() failed.`、`0x80070057`)、SSH セッションでの `winget search` (`Microsoft.Winget.Source` 登録を含む) | 検証済 | Windows 11 Enterprise (10.0.26300、26H2、amd64)、OpenSSH セッション、`bridge --proxy --proxy-allow-host cdn.winget.microsoft.com:443` の `exec_run` (Windows PowerShell 5.1)。`ProxyCommandLineOptions` 有効化後に `winget source reset --force` と `winget source update --proxy <URL>` を実行し、`proxy_status` イベントなしを確認。winget v1.30.320 (`Microsoft.DesktopAppInstaller` 1.30.319.0) |
| 認証のないプロキシを `winget --proxy` に指定した場合の動作 | 未検証 | なし (接続先中継プロキシは認証を必須とするため) |
| arm64 Linux への SSH 経由の接続 (CI の `ubuntu-24.04-arm`、`ubuntu-latest` も同手順) | 検証済 | CI (`skills` ジョブの `ssh-e2e.test.sh`)。Docker Engine 上の Oracle Linux 10.3 コンテナーの sshd (OpenSSH 9.9p1) に、ランナーの OpenSSH 9.6p1 から `127.0.0.1` 公開ポートで接続。connect スキルの `detect.sh`、`deploy.sh`、`status.sh`、`probe.sh`、および `session start` 経由の `sys_get_info` (`arm64`)、`exec_run`、`fs_write`、`fs_read`、`transfer_push` (1[MiB]、SHA-256 一致)、`env_init` (次 `exec_run` への反映)、`forward_open` ローカル転送、HTTP プロキシ (コンテナーの `curl` から接続元の待ち受けへの 1 要求と `proxy_status` イベント)、`--remote-dns` の `getaddrinfo` (`getent ahosts`) と `dns_status` |
| macOS の接続元 (自動テスト以外)、Windows Server 実機および arm64 Windows 実機への SSH 経由の接続 | 未検証 | なし |

## 制限

- 通常の HTTP プロキシ要求と `CONNECT` メソッドのみに対応し、TLS の復号・証明書の差し替え・接続先 OS の DNS 問い合わせの中継は行いません (名前解決が必要な場合は [remote-dns](remote-dns.md) を併用します)。
- OS 全体の通信を隔離するものではありません。`CONNECT` は許可されたポートへの任意の TCP ストリームを中継できます。
- 中継に失敗した場合に直接接続へ自動で切り替えたり再試行したりすることはありません。
- インターネット向けプロキシ経由の接続では、インターネット向けプロキシが行う名前解決の結果を CIDR 規則に対して検査できません。また、接続元で解決したアドレスとインターネット向けプロキシが接続するアドレスが一致する保証はなく (場所による差や解決ごとの変動)、`--proxy-deny-unresolved` でもこの差は解消されません。
- 接続先の `--tools` と読み取り専用 (`--allow-write` なし) はプロキシ経由の通信を制限しません。`exec_sudo` にはプロキシ環境変数が自動伝播するとは限りません。
- `connections` と `closed` のイベントのバイト数は `bridge` が中継したバイト数であり、宛先への到達は保証しません。
- 非 DNS の同時接続数は合計 56 まで (全体 64 のうち 8 枠は remote-dns 専用に予約) です。MCP セッション切断時は待ち受けと全中継接続を閉じます。
- 環境変数 (`HTTP_PROXY`、`HTTPS_PROXY`) または引数でプロキシを指定したプログラムの通信だけを通します。環境変数を使わない通信 (Windows PowerShell 5.1 の `Invoke-WebRequest` と `Invoke-RestMethod` は `-Proxy` 省略時に Windows のシステム プロキシ設定を使用) はプロキシを通らず、外部へ直接出られる接続先では直接通信し、出られない接続先では失敗します。プロキシの許可規則も適用されません。
- 無通信タイムアウトを無効 (`0`) にすると、無応答の `CONNECT` トンネルや平文の HTTP の本文はどちらかの端が閉じるかセッション終了まで残り、非 DNS の同時接続数の枠を消費し続けます。
- `--proxy-idle-timeout` は同じ版の接続先にのみ伝達されます。以前の版の接続先は接続先側で 5 分を使用します。
- 保持していた平文の HTTP ストリームを `bridge` が閉じた直後に送った本文のある要求は再送せず、`502` を返します。
- 動作確認済みの HTTP クライアントは検証済みの範囲の表のとおりです。他の HTTP クライアントはプロキシの環境変数または設定に従う限り利用できますが、個別には確認していません。
- Basic 以外の認証 (NTLM など) を要求するインターネット向けプロキシには対応しません。
- `winget` は接続先中継プロキシを経由できません (`HTTPS_PROXY` を使わず、`--proxy` は認証情報付きの URL を受け付けないため)。`winget` が利用する宛先へ接続先から直接到達できる必要があります。
- `winget` は `--proxy` に指定した URL を認証情報を含めて診断ログ (`%LOCALAPPDATA%\Packages\Microsoft.DesktopAppInstaller_8wekyb3d8bbwe\LocalState\DiagOutputDir`) に平文で記録します。接続先中継プロキシの URL を `--proxy` に指定しないでください (トークンはセッション終了で無効になりますが、ログは残ります)。
- SSH セッションの `winget` は、ソースのパッケージ (`Microsoft.Winget.Source`) が未登録の場合に初回実行でダウンロードして登録しますが、SSH セッションでは登録が失敗して `0x8a15000f` で終了する場合があります。成否を分ける条件は未確認です。
