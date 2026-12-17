# クライアント経由 HTTP プロキシ

> [!NOTE]
> この文書が正本です。英訳は [../en/client-proxy.md](../en/client-proxy.md) にあります。内容が一致しない場合は日本語版が優先されます。

接続先から外部へ直接通信できない環境において、HTTP プロキシに対応した接続先アプリケーションの HTTP / HTTPS 通信を、クライアント側 `bridge` のネットワーク経由で中継します。既存の SSH セッションの標準入出力のみを使用し、SSH のポート転送は不要です。既定では無効です。HTTP 以外の TCP 通信や逆向きの通信には [ポート転送](port-forward.md) を使用します。

本機能は `sshd` の転送機能を使用しないため、`sshd` の `no-port-forwarding` や `AllowTcpForwarding no` では制限されません。接続先で `--permit-proxy` を指定した場合にのみ利用できます。

## 起動

クライアント側と接続先の両方で明示的に有効化し、`bridge` に宛先許可規則を指定します。

```bash
backscratcher bridge --proxy --proxy-allow-host 'packages.example.com:443' -- \
    ssh -T target /path/to/backscratcher --mcp --permit-proxy
```

- `bridge` 側では `--proxy` と `--proxy-allow-host` (複数指定可)、接続先では `--permit-proxy` を指定します。
- `--proxy` を指定する場合は、`--proxy-allow-host` が 1 件以上必要です。
- 片側のみの有効化、両端のバージョン不一致、または不正な許可規則がある場合は起動エラーになります。
- `--no-transfer` とも併用できます。
- `--proxy-deny-host HOST[:PORT]` (複数指定可) で明示的な拒否規則を指定できます。許可と拒否の両方に一致する宛先は拒否します。規則とホストは、大文字と小文字、末尾のドット (`example.com.`)、IP アドレスの表記 (IPv6 の省略形、IPv4 射影アドレス `::ffff:127.0.0.1` など) の違いを同一視して照合します。
- `--proxy-deny-private` (値なし) は `--proxy` が必要です。既定では無効です。指定すると、ループバック、リンク ローカル、プライベート、未指定のアドレスを拒否規則に固定します。許可したホスト名でも、解決したアドレスのどれか、または実際に接続するアドレスが範囲に入れば拒否します。`proxy_rules_update` では外せません。指定しない限り、これらのアドレスも閉鎖網の固定 IP も通ります。
- `--proxy-deny-unresolved` (値なし) は `--proxy` が必要です。既定では無効です。拒否範囲 (CIDR の拒否規則、または `--proxy-deny-private`) があるとき、上流プロキシ経由で手元で解決できない宛先名を拒否します。指定しないときは通し、接続先の `proxy_connect` の `reason` に `unresolved: denied ranges not checked` を記録します。拒否範囲がなければ何もしません。`proxy_rules_update` では外れません。詳しくは [経路と制限](#経路と制限) です。
- `--proxy-idle-timeout 時間` (例: `30m`) は `--proxy` が必要です。`CONNECT` のトンネルと平文の HTTP の本文が、この時間だけどちらの向きにも通信がないと閉じます。既定は `5m`、`0` で無効です。1 秒未満の正の値と負の値は起動エラーです。値はチャネルの開始時に接続先へ伝わり、両端で同じ値を使います。LLM のストリーミング応答や SSE のように、応答の途中で長く無出力になる用途で延ばします。詳しくは [上限と終了](#上限と終了) です。
- MCP でのセッション中の変更を許す場合は `--proxy-allow-rule-updates` を追加します。指定しなければ更新ツールは公開されません。

`bridge` の全オプションは [クライアント サブコマンド リファレンス](client.md#書式)、接続先の全オプションは [リファレンスのオプション](reference.md#オプション) を参照してください。

```mermaid
flowchart LR
    subgraph Target["接続先"]
        App["アプリケーション"] --> Proxy["127.0.0.1<br/>認証付き HTTP プロキシ"]
    end
    subgraph Client["手元のクライアント"]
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

- **宛先許可規則**: `--proxy-allow-host` と `--proxy-deny-host` には、接続先の `--allow-host` と同じく、ホスト名の glob または CIDR 表記と、任意のポート番号を指定します (例: `packages.example.com:443`、`*.example.com:443`、`10.0.0.0/8:443`)。カンマ区切りで複数の規則を指定できます。宛先は TCP のため、`unix:` の規則は理由を示して拒否します。ホスト名の規則は要求されたホスト名を検査します。CIDR の規則は、IP アドレスで指定された宛先と、`bridge` 側で名前解決したすべての IP アドレスが範囲内にあるホスト名を許可します。接続時に実際のアドレスを検査するのは、`bridge` から直接接続する場合だけです。上流プロキシ (`HTTP_PROXY`、`HTTPS_PROXY`。`NO_PROXY` に合う宛先は直接接続) を経由する接続では、宛先名を手元の名前解決と照合し、プロキシが解決して接続するアドレスは検査しません。拒否の規則の CIDR は、解決した IP アドレスの 1 つでも範囲内にあれば拒否します。拒否範囲 (CIDR の拒否規則、または `--proxy-deny-private`) があり、上流プロキシ経由で宛先名を手元で解決できないとき (名前解決の失敗、またはアドレスが空の応答) は、`--proxy-deny-unresolved` を指定していれば拒否します。エラーは `cannot resolve <ホスト> locally to check it against the denied ranges (--proxy-deny-unresolved); the upstream proxy would resolve it` です。利用者への応答は、ほかの宛先拒否と同じ HTTP 403 で、本文は `Forbidden` です (`CONNECT` も拒否します)。指定していなければ要求を渡し、接続先の操作ログの `proxy_connect` の `reason` に `unresolved: denied ranges not checked` を記録します (`result` は `allowed`)。リテラルの IP アドレスはこの扱いには入りません。名前だけの拒否規則で CIDR がない場合も、この扱いには入りません。拒否範囲がなければ、`--proxy-deny-unresolved` は何もしません。プライベート IP アドレスは、`--proxy-deny-private` を指定しない限り禁止しません。指定したときは、[ネットワークの宛先](reference.md#ネットワークの宛先---allow-host) の 10 個の CIDR を拒否規則に固定し、`deny_hosts` に出します。`proxy_status` は `deny_private` を `true` で出し、無効なときは省略します。
- **クライアント側の環境変数**: `bridge` はクライアント起動時の `HTTP_PROXY`、`HTTPS_PROXY`、`NO_PROXY` (および小文字版) を参照するため、インターネット向けプロキシ経由の通信にも対応します。接続先の環境変数はクライアント側へ引き継がれません。また、中継失敗時に直接接続へ自動で切り替えたり再試行したりすることはありません。
- **接続先子プロセスへの環境変数設定**: 接続先の `exec_run` および `job_start` で起動するプロセスには、セッション環境を適用した後、`HTTP_PROXY` と `HTTPS_PROXY` (および小文字版) に接続先中継プロキシの URL を自動設定し、`NO_PROXY` はそのまま維持します。続いて DNS の自動設定、`--unset-env`、ツール引数の `env` の順に適用します (Windows では環境変数名の大文字・小文字を区別しません)。
- **各ツールの優先順位**: `net_request_http` で `proxy` 引数 (プロキシ URL または `none`) を明示指定した場合はその指定が優先され、省略時は接続先中継プロキシ設定と `NO_PROXY` に従います (`unix_socket` 指定時は直接接続します)。`exec_sudo` は `sudo` 自身の環境変数引き継ぎ規則に従うため、プロキシ環境変数が自動伝播するとは限りません。
- **制限の範囲**: 本機能は OS 全体の通信を隔離するものではありません。`CONNECT` は許可されたポートへの任意の TCP ストリームを中継できるため、必要な宛先とポートのみを許可してください。接続先に `--allow-host` が指定されている場合は、ネットワーク ツール (`net_*`) に対する制限として引き続き適用されます。

### DNS と許可対象外の切り分け

本機能は HTTP プロキシであり、接続先 OS の DNS 問い合わせ自体を中継するものではありません。プロキシへホスト名を渡す通信では、クライアント側 (インターネット向けプロキシ利用時はその経路) で名前解決します。そのため、ネットワークを持たないコンテナーで `getaddrinfo` や `nslookup` が失敗しても、プロキシ経由の HTTP/HTTPS 通信は成立します。プロキシ接続前に `getaddrinfo` で独自の名前解決を行う Linux/glibc 上のプログラムには、[接続元を使う名前解決 (remote-dns)](remote-dns.md) (`--remote-dns`) を併用してください。

`proxy_status` の `destination not allowed` は宛先許可規則による拒否であり、DNS エラーではありません (HTTP では 403、HTTPS では `CONNECT` に対する 403)。`--proxy-deny-unresolved` による拒否も HTTP では 403 ですが、`proxy_status` の `reason` はそのエラーの文です。許可済みホストの通信、拒否されたホストとポート、アプリ側のエラーを照合して判断してください。

### Windows の接続先

Windows の接続先では、PowerShell 7 の `Invoke-WebRequest`、git、Python の `urllib.request` は、`HTTPS_PROXY` だけで中継プロキシを使います。次の 2 つのクライアントには、追加の指定が必要です。

| クライアント | 症状 | 対処 |
|---|---|---|
| `curl.exe` (Windows 同梱、TLS は Schannel) | `CONNECT` は成功するが、証明書の失効確認先 (CRL、OCSP) に届かず `CRYPT_E_REVOCATION_OFFLINE` (終了コード 35) で失敗する | `--ssl-revoke-best-effort` (確認できなければ省略する) を指定する。失効確認を行う場合は、認証局の CRL・OCSP の宛先を `--proxy-allow-host` で許可する |
| Windows PowerShell 5.1 の `Invoke-WebRequest`・`Invoke-RestMethod` | `HTTPS_PROXY` を読まず、接続先で名前解決しようとして失敗する | `-Proxy` と `-ProxyCredential` を指定する (下記) |

Table: Windows の接続先で追加の指定が必要なクライアント

```powershell
$u = [Uri]$env:HTTPS_PROXY
$user, $pass = $u.UserInfo.Split(':', 2)
$cred = New-Object PSCredential($user, (ConvertTo-SecureString ([Uri]::UnescapeDataString($pass)) -AsPlainText -Force))
Invoke-WebRequest -UseBasicParsing -Proxy "http://$($u.Authority)" -ProxyCredential $cred https://api.github.com/zen
```

プロキシの URL には認証情報が含まれるため、変数の値を表示しないでください。

- 接続先の `backscratcher.exe` を PowerShell 7 から起動した場合、そこから起動した Windows PowerShell 5.1 は PowerShell 7 の `PSModulePath` を受け継ぎ、上の `ConvertTo-SecureString` が「module could not be loaded」で失敗します。`exec_run` の `env` で `PSModulePath` をマシンの値 (`[Environment]::GetEnvironmentVariable('PSModulePath','Machine')` の結果) にしてください。
- PowerShell 7 は、最初の要求を認証なしで送り、407 を受けてから認証付きで送り直します。そのため、要求ごとに `proxy_status` に `reason` が `authentication`、`result` が `failed` のイベントが 1 件記録されます。要求そのものは成功します。
- `winget` は `HTTPS_PROXY` を使わず、中継プロキシを経由しません。`winget` の `--proxy` (管理者の設定 `ProxyCommandLineOptions` を有効にすると使える) も、中継プロキシには使えません。`winget` のダウンロード (WinINet) が、認証情報を含むプロキシの URL を受け付けず、`InternetOpen() failed.` (`0x80070057`) で失敗するためです。

## 認証と診断

接続先中継プロキシは IPv4 ループバック (`127.0.0.1`) の動的ポートのみで待ち受け、セッション固有のトークンによるプロキシ認証を要求します。

- 同一ユーザーの外部プロセスからプロキシを利用する場合は、`sys_get_info` の `proxy_url_file` が示すファイルから認証付きプロキシ URL を読み取れます。このファイルの内容を会話や通常のログへ貼り付けないでください。
- URL ファイルは接続ユーザーのみが読み取れる権限で作成され、正常終了時および切断時に削除されます (権限を確保できない場合は起動に失敗します)。強制終了等でファイルが残った場合でも、そのトークンは次のセッションでは使用できません。
- 通常のツール結果、操作ログ、進捗通知に含まれるセッション トークンは自動的にマスクされます。

### proxy_status (bridge)

`bridge` が公開する読み取り専用ツール `proxy_status` で、中継の状態や拒否された宛先・理由を確認できます。

```json
{"after_seq": 0, "max_events": 20}
```

- **入力**: `after_seq` (0 以上の整数、既定 `0`)、`max_events` (1〜100、既定 `20`)。
- **出力**: `enabled`、`state`、`idle_timeout_ms` (無通信タイムアウトのミリ秒。無効なら `0`)、`allow_hosts`、`deny_hosts`、`deny_private` (`--proxy-deny-private` のとき `true`。無効なときは省略)、`deny_unresolved` (`--proxy-deny-unresolved` のとき `true`。無効なときは省略)、`rules_revision`、`connections`、`active_connections`、`events`、`next_seq`、`truncated`。
- `connections` は、確立して開いている接続 (HTTP の要求のストリームと `CONNECT`) の配列で、`connection_id` の昇順です。非 DNS の同時接続数の上限 (56) を超えないため、打ち切りはありません。各要素は `connection_id` (イベントの `connection_id` と同じ)、宛先の `host` と `port`、確立した時刻 `opened` (RFC 3339)、確立からの時間 `age_ms`、最後にどちらかの向きへデータが流れてからの時間 `idle_ms` (いずれもミリ秒)、宛先へ向かったバイト数 `bytes_to_destination`、宛先から戻ったバイト数 `bytes_from_destination` を持ちます。HTTP の要求のストリームのバイト数は、`bridge` がストリームから読んだ要求と、ストリームへ書いた応答のバイト数 (ヘッダーを含む) で、ストリームで送ったすべての要求の合計です。
- `events` の各要素は `seq`、`time`、`connection_id`、`side`、`host`、`port`、`result` (`allowed` / `denied` / `failed` / `closed`)、`reason`、および集約時の `count` を持ちます。イベントの規則は、「1 つの接続 (HTTP の要求のストリームまたは `CONNECT`) の試行に、確立 (`allowed`) または失敗 (`denied`、`failed`) のイベントを 1 件。確立した接続は、終了で `closed` のイベントをもう 1 件」です。失敗と拒否の接続に、`closed` のイベントはありません。`allowed` は接続が確立したことを表し、HTTP の要求のストリームでは最初の要求に応答が届いた時点で決まります。HTTP の要求のストリームは、同じ宛先への続く要求も運びます ([平文の HTTP の接続の再利用](#平文の-http-の接続の再利用))。ストリームの 2 件目以降の要求を宛先の規則で拒否した場合は、新しい `connection_id` の `denied` のイベントを 1 件記録し、そのストリームを閉じます。
- `closed` のイベントは、確立のイベントと同じ `connection_id`、`host`、`port` に加えて、終了の理由 (`reason`)、確立から終了までの時間 `duration_ms` (ミリ秒)、`bytes_to_destination`、`bytes_from_destination` を持ちます。確立のイベントの `seq` を `after_seq` に渡すと、その後のイベント (`closed` を含む) だけを読めます。
- `connection_id` は、ポート転送と共通の 1 つのカウンターから接続の試行の開始時に採番し、上限や認証の失敗による拒否でも値を持ちます。`side` は拒否または失敗が決まった側 (`bridge` または `target`) で、`allowed` と `closed` では省略します。
- `reason` は固定の文字列です。ただし、`--proxy-deny-unresolved` で解決できない宛先名を拒否した試行は、`reason` に `cannot resolve <ホスト> locally to check it against the denied ranges (--proxy-deny-unresolved); the upstream proxy would resolve it` を記録します。通した場合の `bridge` 側の確立の `reason` は `connection established` のままです。それ以外の試行のイベントでは `connection established`、`destination not allowed`、`connection limit reached`、`authentication` (`count` に連続した失敗の件数)、`connection refused`、`host unreachable`、`name not resolved`、`connection timeout`、`connection failed` のいずれかです。`closed` のイベントでは次のいずれかです。

| `reason` | 意味 |
| --- | --- |
| `closed by peer` | どちらかの端が正常に閉じた。HTTP の要求のストリームでは、`Connection: close` の応答を送り終えた場合を含む |
| `connection reset` | 強制切断や、読み書きのエラーで終わった |
| `idle timeout` | 無通信の時間制限 (`--proxy-idle-timeout`、既定 5 分) で閉じた。HTTP の要求のストリームでは、要求の本文の読み取りまたは応答の書き込みがその時間進まなかった場合と、次の要求を待つ時間 (90 秒、無通信タイムアウトがそれより短ければその値) を超えた場合 |
| `session ended` | MCP セッションの終了で閉じた |

Table: closed のイベントの reason

- イベントは直近 100 件を保持し、`seq` の昇順で返します。継続取得時は前回の `next_seq` を `after_seq` に渡します。`truncated` は履歴の脱落または未返却のイベントがあることを示します。
- 同じメタ情報は `bridge` の標準エラーにも出力されます。リクエスト本文、URL のパスやクエリ、資格情報は診断情報に含まれません。
- 通信が拒否された場合は `host`、`port`、`reason` を確認し、利用者が判断した必要な宛先のみを許可します。更新ツールが有効なら、後述の手順で再起動せずに反映できます。無効なら起動オプションの変更と再接続が必要です。エージェントが独断で許可範囲を広げることはできません。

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

- 戻り値は更新後の `allow_hosts`、`deny_hosts`、`rules_revision` です (`proxy_status` で取得した既存規則を基にリスト全体を構成してください)。
- 入力の規則をすべて検証してから一括で交換します。不正な規則や世代番号の不一致では変更されません (競合時は `proxy_status` を読み直してください)。
- 拒否 (`deny_hosts`) が許可 (`allow_hosts`) より優先します。空の `allow_hosts` は新規接続をすべて拒否します。
- `--proxy-deny-private` で固定した範囲は、`deny_hosts` に書いて送っても重複せず、書かなくても外れません。更新が置き換えるのは、固定した範囲以外の拒否規則です。`--proxy-deny-unresolved` も、この更新では外れません。
- 更新後の規則は、新しい中継接続と、平文の HTTP のストリームで続く各要求に適用します。処理中の要求と既存の `CONNECT` トンネルは切断しません。平文の HTTP のストリームのうち、要求の間で次の要求を待っているものは閉じます。
- 変更は現在のセッションのメモリ内のみで有効です (`bridge` の標準エラーに世代番号と両リストを記録します)。設定ファイルは書き換えず、次回接続時は起動オプションの規則に戻ります。
- 対象はクライアント経由 HTTP/HTTPS プロキシのみです。接続先の `--allow-host`、ポート転送の許可規則、`remote-dns` の設定は変更しません。

### 接続先の操作ログ

接続先の操作ログには、次のレコードが記録されます。

- `proxy_connect`: HTTP 要求 1 件または `CONNECT` 1 件ごとに、種別 (`http` / `connect`)、宛先のホストとポート、結果 (`allowed` / `denied` / `failed`)、および理由を記録します。HTTP 要求には `stream_reused` (保持していたストリームを使った要求は `true`) を付けます。ストリームを使い回した要求の理由は、そのストリームを開いた要求と同じです。URL のパス・クエリ、ヘッダー、本文、資格情報は記録しません。結果は `bridge` への中継ストリームを開いた時点のものであり、HTTP 要求で `bridge` からの接続が後から失敗した場合 (HTTP 502) も `allowed` と記録されます。上流プロキシ経由で宛先名を手元で解決できず、拒否範囲を検査せずに通したときは、`reason` は `unresolved: denied ranges not checked` です (`result` は `allowed`)。`--proxy-deny-unresolved` で拒否したときは、`reason` は `destination not allowed` です。
- `proxy_auth_failed`: プロキシ認証失敗 (HTTP 407) の件数を記録します。最初の失敗は即座に 1 件として記録し、以降は 1 分ごとにその間の件数をまとめて記録します (セッション終了時に未記録分があれば終了時に出力します)。認証前の要求の宛先は記録しません。

## 平文の HTTP の接続の再利用

平文の HTTP (`http://`) の要求は、接続を使い回して送ります。

```text
利用者のアプリ ──(1 接続)── 接続先のプロキシ ──(ストリーム)── bridge ──(宛先への接続)── 宛先
```

- **接続先**: 利用者のアプリの 1 接続ごとに、直前の宛先 (ホストとポート) へのストリームを 1 本だけ保持します。次の要求の宛先が同じならそのストリームで送り、違えば保持していたストリームを閉じて新しく開きます。平文の HTTP のストリームは、利用者の接続 1 本あたり 1 本までです。別の接続どうしでストリームを共有しません。
- **`bridge`**: 1 本のストリームの中で、宛先 (または上流プロキシ) への接続を Keep-Alive で使い回します。ストリームが閉じると、宛先への接続も閉じます。新しく接続するたびに、接続するアドレスを検査します。
- **宛先の検査**: `bridge` は、ストリームの 2 件目以降の要求でも、送る前に宛先の許可・拒否規則と `--proxy-deny-unresolved` を検査します。拒否した要求には 403 を `Connection: close` 付きで返し、ストリームを閉じます。
- **保持の終わり**: 利用者の接続が閉じたとき、要求か応答が `Connection: close` を持つとき、次の要求を 90 秒 (`--proxy-idle-timeout` がそれより短ければその値) 待っても来ないとき、`proxy_rules_update` で規則を変えたとき (要求の間で待っているストリームだけ)、通信の誤り、セッションの終了で閉じます。
- **閉じた直後の要求**: 保持していたストリームを `bridge` が閉じた直後に要求を送った場合、本文のない要求は新しいストリームで 1 回だけ送り直します。本文のある要求は送り直さず、502 を返します。
- `CONNECT` (HTTPS) は 1 本のトンネルで通信するため、この再利用の対象ではありません。

## 上限と終了

- **同時接続とウィンドウ**: セッション全体の同時接続数上限は 64 ですが、8 枠は [remote-dns](remote-dns.md) 専用に予約されるため、HTTP プロキシ・[ポート転送](port-forward.md)・ファイル転送など非 DNS 種別の合計上限は 56 です。接続先のプロキシの待ち受けも、認証前と無通信の接続を含めて 56 接続までを受け付け、超えた接続には `503` を返します。上限での拒否は `proxy_status` のイベント (`connection limit reached`) と `bridge` の標準エラーに記録します。
- **フレームとウィンドウ**: 1 フレームあたりのデータ ペイロードは最大 32 KiB (生バイナリ、Base64 なし)、片方向のストリーム フロー制御ウィンドウは 512 KiB です。制御フレームとキープアライブが最優先で送られ、MCP メッセージとストリーム データはバイト数ベースで公平に共有されます。
- **タイムアウト**: `bridge` からの接続、および HTTP の最初の要求と応答のヘッダー待ちは 30 秒、終了時の待機は最大 5 秒です。無通信タイムアウトは `bridge` の `--proxy-idle-timeout` (既定 5 分、`0` で無効) で、`CONNECT` のトンネルと平文の HTTP の本文に両端で適用します。接続先は、値を伝えない以前の版の `bridge` とは 5 分を使います。平文の HTTP で次の要求を待つ時間は 90 秒 (無通信タイムアウトがそれより短ければその値) です。
- **HTTP エラー応答**: 宛先拒否は `403`、プロキシ認証失敗は `407`、同時接続上限到達は `503`、`bridge` からの接続失敗は `502`、接続確立タイムアウトは `504` を返します。`CONNECT` 確立後の通信障害はストリームのクローズで通知します。セッション切断時には待ち受けと全中継接続を閉じます。
- **途中で切れた応答**: 平文の HTTP (`http://`) の応答の本体が中継の途中で切れた場合 (SSH の切断、宛先のサーバーの切断、時間切れ) は、プロキシが応答の終わりを示さずに利用者との接続を切ります。利用者のコマンドは、応答が途中で終わった誤りを受け取り、短い本体を正常な応答として受け取ることはありません。宛先のサーバーが長さもチャンク形式の終わりも示さず、接続の終わりで本体の終わりを示す応答では、途中で切れたことを区別できません。プロキシは、応答を書き始めた後も要求の本体を宛先へ送り続けるため、要求の本体を送り終える前に応答を返す宛先とも通信できます。
- **MCP 制限オプションとの関係**: 接続先の `--tools` や読み取り専用 (`--allow-write` なし) は MCP ツールの公開範囲を制御するものであり、プロキシ経由の通信自体は制限しません。プロキシ通信の可否は両端の明示的な有効化と `bridge` の `--proxy-allow-host` で管理してください。

## 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| 中継プロキシ、宛先許可・拒否規則 (CIDR を含む)、`--proxy-deny-private` (既定は制限しない。固定した範囲は `proxy_rules_update` で外れない)、認証、同時接続数上限、`proxy_status` (`connections`、`closed` のイベントと終了の理由、`deny_private` を含む)、`proxy_rules_update`、操作ログ、平文の HTTP の応答が途中で切れた場合の利用者との接続の切断 (チャンク形式、`Content-Length` 付き、`bridge` とのチャネルの切断)、要求の本体を送り終える前に返る応答の中継 | 検証済 | 自動テスト (`internal/clientproxy`)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)) |
| `--proxy-deny-unresolved` (既定は通し、接続先の `proxy_connect` の `reason` に `unresolved: denied ranges not checked` を記録する。指定すると拒否する。拒否範囲がなければ何もしない。`proxy_rules_update` では外れない。`proxy_status` の `deny_unresolved`)。直接接続は接続するアドレスを検査し、上流プロキシ経由は手元の名前解決だけを検査する。名前解決の失敗と、アドレスが空の応答は、どちらも解決できないものとして扱う | 検証済 | 自動テスト (`internal/clientproxy`)。CI は上の行と同じ |
| `--proxy-idle-timeout` (既定、`0` で無効、範囲外の値の起動エラー、`--proxy` なしの起動エラー)、`hello` による接続先への伝達 (値がない以前の版の `bridge` では 5 分)、短い値での無通信の `CONNECT` と平文の HTTP の本文の切断、`0` で切断しないこと、`proxy_status` の `idle_timeout_ms` | 検証済 | 自動テスト (`internal/clientproxy`、`internal/channel`、`internal/bridge`)。CI は上の行と同じ |
| 平文の HTTP の接続の再利用 (同じ利用者の接続から同じ宛先への要求が 1 本のストリームを使うこと、宛先が変わると別のストリームになること、別の利用者の接続どうしで共有しないこと、`bridge` での宛先への接続の再利用、2 件目以降の要求の宛先の検査による 403 と `denied` のイベント、`proxy_rules_update` で待機中のストリームを閉じること、`Connection: close`、次の要求の待ち時間、本文のない要求の送り直し、`proxy_connect` の `stream_reused` と理由の引き継ぎ) | 検証済 | 自動テスト (`internal/clientproxy`)。CI は上の行と同じ |
| インターネット向けプロキシ (`bridge` の `HTTPS_PROXY`) 経由の中継 (`net_request_http`、`curl` による `api.github.com` 取得、未許可宛先の 403) | 検証済 | 外部への経路がない Podman コンテナーを接続先とし、Squid 6.10 (Basic 認証、資格情報は URL エンコードして URL に指定) を経由して確認 |
| Windows の接続先での `curl.exe` (`--ssl-revoke-best-effort`) と Windows PowerShell 5.1 (`-Proxy`・`-ProxyCredential`) による許可宛先 (`api.github.com:443`) への HTTPS 通信と未許可宛先の 403 | 検証済 | Windows 11 Enterprise (ビルド 26300、amd64)、curl 8.21.0 (Schannel)、Windows PowerShell 5.1.26100 |
| Windows の接続先での PowerShell 7 の `Invoke-WebRequest`、git の `ls-remote`、Python の `urllib.request` による、`HTTPS_PROXY` だけでの許可宛先 (`api.github.com:443`、`github.com:443`) への HTTPS 通信と未許可宛先の 403。PowerShell 5.1 の `PSModulePath` の置き換え、PowerShell 7 の要求ごとの 407 のイベント、`winget` が `HTTPS_PROXY` を使わないこと | 検証済 | Windows 11 Pro for Workstations (10.0.26300.10075、amd64)。接続先は同じ機械の `backscratcher.exe --mcp --permit-proxy`。PowerShell 7.7.0、Windows PowerShell 5.1.26100.10068、git 2.56.0.windows.3、Python 3.14.3、winget v1.30.310 |
| Windows の接続先で、環境変数を使わない Windows PowerShell 5.1 の `Invoke-WebRequest` (`-Proxy` なし) がプロキシを通らないこと | 検証済 | Windows 11 Enterprise (10.0.26300、amd64) の接続先に `--proxy --proxy-allow-host github.com:443` で接続し、`exec_run` で `https://github.com` を取得。送信方向を許可した状態では `curl.exe` と `Invoke-WebRequest` がともに 200 を返し、`proxy_status` には `curl.exe` の接続だけが記録された。Windows ファイアウォールの全プロファイルの送信方向の既定の動作を Block にした状態では、`curl.exe` は 200、`Invoke-WebRequest` は接続の失敗。curl 8.23.0 (Schannel)、Windows PowerShell 5.1.26100 |
| Windows の接続先での `winget` の `--proxy` に中継プロキシの URL を指定した場合の失敗 (`InternetOpen() failed.`、`0x80070057`)。SSH のセッションでの `winget search` (ソースのパッケージ `Microsoft.Winget.Source` の登録を含む) | 検証済 | Windows 11 Enterprise (10.0.26300、26H2、amd64) に OpenSSH の SSH のセッションで接続し、`bridge --proxy --proxy-allow-host cdn.winget.microsoft.com:443` の `exec_run` (Windows PowerShell 5.1) で実行。`ProxyCommandLineOptions` を有効にし、`winget source reset --force` の後の `winget source update --proxy <URL>` でソースのダウンロードを起こして確認。`proxy_status` のイベントはなし。winget v1.30.320 (`Microsoft.DesktopAppInstaller` 1.30.319.0) |
| 認証のないプロキシを `winget` の `--proxy` に指定した場合の動作 | 未検証 | なし (中継プロキシは認証を必須とするため) |
| arm64 の Linux への SSH 経由の接続 (CI の `ubuntu-24.04-arm`、Oracle Linux 10 のコンテナーの sshd、OpenSSH 9.9p1) | 検証済 | CI (`skills` ジョブの `ssh-e2e.test.sh`)。`ubuntu-24.04-arm` の Docker Engine で動かす Oracle Linux 10.3 のコンテナーの sshd (OpenSSH 9.9p1) に、ランナーの OpenSSH 9.6p1 のクライアントから `127.0.0.1` に公開したポートで接続。connect スキルの `detect.sh`、`deploy.sh`、`status.sh`、`probe.sh` の実行と、`session start` 経由の `sys_get_info` (アーキテクチャーが `arm64`)、`exec_run`、`fs_write` と `fs_read`、`transfer_push` (1[MiB]、SHA-256 の一致)、`env_init` (次の `exec_run` への反映)、`forward_open` のローカル転送、クライアント経由の HTTP プロキシ (コンテナーの `curl` から手元の待ち受けへの 1 回の要求と、`proxy_status` のイベント)、`--remote-dns` での `getaddrinfo` (`getent ahosts`) と `dns_status`。`ubuntu-latest` (amd64) でも同じ手順を実行 |
| macOS クライアント (自動テスト以外)、Windows Server 実機への SSH 経由の接続、arm64 の Windows 実機への SSH 経由の接続 | 未検証 | なし |

Table: 検証済みの範囲

## 制限

- 通常の HTTP プロキシ要求と `CONNECT` メソッドのみに対応します。TLS の復号や証明書の差し替え、接続先 OS の DNS 問い合わせの中継は行いません (接続先で名前解決が必要な場合は [remote-dns](remote-dns.md) を併用します)。
- OS 全体の通信を隔離するものではありません。`CONNECT` は許可されたポートへの任意の TCP ストリームを中継できます。
- 中継に失敗した場合に直接接続へ自動で切り替えたり再試行したりすることはありません。
- インターネット向けプロキシを経由する接続では、CIDR 規則に対してプロキシ側が行う名前解決の結果を検査できません。
- 手元で解決したアドレスと、上流プロキシが解決して接続するアドレスが同じである保証はありません。名前解決の答えが場所によって違う場合や、解決のたびに答えが変わる場合があります。範囲の外へ解決できても、プロキシが別のアドレスへ接続することを防げません。`--proxy-deny-unresolved` も、この差は塞ぎません。
- 接続先の `--tools` と読み取り専用 (`--allow-write` なし) はプロキシ経由の通信を制限しません。また、`exec_sudo` にはプロキシ環境変数が自動伝播するとは限りません。
- `connections` と `closed` のイベントのバイト数は、`bridge` が中継したバイト数です。宛先へ届いたことは示しません。
- 非 DNS の同時接続数は合計 56 まで (セッション全体 64 のうち 8 枠は remote-dns 専用に予約) です。MCP セッション切断時は待ち受けと全中継接続を閉じます。
- プロキシは、環境変数 (`HTTP_PROXY`、`HTTPS_PROXY`) または引数でプロキシを指定したプログラムの通信だけを通します。環境変数を使わない通信 (Windows PowerShell 5.1 の `Invoke-WebRequest` と `Invoke-RestMethod` は、`-Proxy` を指定しない場合、Windows のシステムのプロキシの設定を使います) は、プロキシを通らず、外部へ直接出られる接続先では直接出て、出られない接続先では失敗します。プロキシの許可の規則も適用されません。
- 無通信タイムアウトを無効 (`0`) にすると、相手が応答しなくなった `CONNECT` のトンネルや平文の HTTP の本文は、どちらかの端が閉じるかセッションが終わるまで残り、非 DNS の同時接続数の枠を使い続けます。
- `--proxy-idle-timeout` は、同じ版の接続先にだけ伝わります。以前の版の接続先は、接続先の側で 5 分を使います。
- 保持していた平文の HTTP のストリームを `bridge` が閉じた直後に送った、本文のある要求は送り直さず、502 を返します。
- 動作を確かめたクライアントは、検証済みの範囲の表のとおりです。ほかの HTTP クライアントは、プロキシの環境変数または設定に従う限り使えますが、個別には確かめていません。
- Basic 以外の認証 (NTLM など) を要求するインターネット向けプロキシには対応しません。
- `winget` は、中継プロキシを経由できません (`HTTPS_PROXY` を使わず、`--proxy` は認証情報を含む URL を受け付けません)。`winget` が使う宛先へ、接続先から直接出られる必要があります。
- `winget` は、`--proxy` に指定した URL を、認証情報を含めて診断ログ (`%LOCALAPPDATA%\Packages\Microsoft.DesktopAppInstaller_8wekyb3d8bbwe\LocalState\DiagOutputDir`) に平文で書きます。中継プロキシの URL を `--proxy` に指定しないでください。トークンはセッションの終了で使えなくなりますが、ログは残ります。
- SSH のセッションの `winget` は、利用者にソースのパッケージ (`Microsoft.Winget.Source`) が登録されていない場合、最初の実行でダウンロードして登録します。この登録が SSH のセッションで失敗し、`0x8a15000f` で終わる場合があります。成功と失敗を分ける条件は確かめていません。
