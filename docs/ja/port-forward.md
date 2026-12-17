# SSH stdio 経由のポート転送

> [!NOTE]
> この文書が正本です。英訳は [../en/port-forward.md](../en/port-forward.md) にあります。内容が一致しない場合は日本語版が優先されます。

SSH のポート転送 (`-L`、`-R`、`-D`) が使えない環境において、既存の SSH セッションの標準入出力のみを使用して TCP ポート転送を行います。[クライアント経由 HTTP プロキシ](client-proxy.md) と同じ多重化チャネルを共用します。既定では無効です。

## 転送の種類

| 種類 | 待ち受け側 | 発信側 | `ssh` の相当オプション | 用途の例 |
| --- | --- | --- | --- | --- |
| ローカル転送 | クライアント (`bridge`) | 接続先 | `-L` | 接続先で起動した開発サーバーを手元のブラウザーで確認する |
| リモート転送 | 接続先 | クライアント (`bridge`) | `-R` | 接続先のアプリケーションから手元や社内の DB・Git サーバーへ接続する |
| SOCKS5 | クライアント (`bridge`) | 接続先 (宛先は接続ごとに指定) | `-D` | 手元のブラウザーから接続先の内部ネットワークを閲覧する |

Table: 転送の種類

ローカル転送の具体例として、閉鎖環境の接続先へ code-server を導入して手元のブラウザーから開く手順を [code-server の導入](code-server.md) にまとめています。

```mermaid
flowchart LR
    subgraph client ["クライアント"]
        app1["手元のアプリ"]
        bridge["backscratcher bridge"]
        dst2["手元から到達可能な宛先"]
    end
    subgraph target ["接続先"]
        remote["backscratcher --mcp"]
        dst1["接続先から到達可能な宛先"]
        app2["接続先のアプリ"]
    end
    app1 -->|"ローカル転送・SOCKS5"| bridge
    bridge <-->|"SSH stdio"| remote
    remote --> dst1
    app2 -->|"リモート転送"| remote
    bridge --> dst2
```

Figure: ローカル転送・SOCKS5・リモート転送の経路

転送対象は TCP のみです (Unix ドメイン ソケットと UDP には対応していません)。接続先は Linux / Windows、`bridge` は Linux / Windows / macOS に対応します。

## 起動

`bridge` 側の転送オプションで機能を要求し、接続先側の許可オプションで方向ごとに許可します。

```bash
backscratcher bridge \
    --forward-local 8080:localhost:3000 \
    --forward-remote 15432:db.client.example:5432 \
    --forward-socks 1080 --forward-local-allow-host '*.internal.example' \
    -- ssh -T target /path/to/backscratcher --mcp --permit-forward-local --permit-forward-remote
```

### bridge のオプション

`bridge` の全オプションは [クライアント サブコマンド リファレンス](client.md#書式) を参照してください。ポート転送に使うオプションは次のとおりです。

| オプション | 値 | 内容 |
| --- | --- | --- |
| `--forward-local` | `[BIND:]PORT:HOST:HOSTPORT` | 常設のローカル転送。手元の `PORT` で待ち受け、接続先から `HOST:HOSTPORT` へ接続する |
| `--forward-remote` | `[BIND:]PORT:HOST:HOSTPORT` | 常設のリモート転送。接続先の `PORT` で待ち受け、手元から `HOST:HOSTPORT` へ接続する |
| `--forward-socks` | `[BIND:]PORT` | 常設の SOCKS5 プロキシ。手元の `PORT` で待ち受ける |
| `--forward-local-allow-host` | `HOST[:PORT]`、`CIDR[:PORT]` (カンマ区切り可) | `forward_open` で作成するローカル転送の宛先、および SOCKS5 の各接続の宛先に対する許可規則 |
| `--forward-remote-allow-host` | `HOST[:PORT]`、`CIDR[:PORT]` (カンマ区切り可) | `forward_open` で作成するリモート転送の宛先に対する許可規則 |
| `--forward-local-deny-host` | `HOST[:PORT]`、`CIDR[:PORT]` (カンマ区切り可) | `forward_open` で作成するローカル転送の宛先、および SOCKS5 の各接続の宛先に対する拒否規則。許可規則より優先する |
| `--forward-local-deny-private` | なし | ローカル転送と SOCKS5 の宛先のうち、ループバック、リンク ローカル、プライベート、未指定のアドレスを拒否する。既定は無効。接続先の発信時に強制する |
| `--forward-remote-deny-host` | `HOST[:PORT]`、`CIDR[:PORT]` (カンマ区切り可) | `forward_open` で作成するリモート転送の宛先に対する拒否規則。許可規則より優先する |

Table: bridge の転送オプション (`--forward-local-deny-private` 以外は複数指定可)

- `BIND` に指定できるのは `127.0.0.1` (省略時の既定値) または `[::1]` のみです。外部ホストからの接続は受け付けません。
- `PORT` に `0` を指定すると空きポートを自動割り当てします。割り当てられたポート番号は `forward_status` で確認できます。
- `HOST` に IPv6 アドレスを指定する場合は `[2001:db8::1]` のように `[` と `]` で囲みます。
- 許可規則の書式は `--proxy-allow-host` と同じく、ホスト名の glob または CIDR 表記と任意のポートで、カンマ区切りで複数指定できます。`unix:` の規則は指定できません。CIDR の規則は、IP アドレスで指定された宛先と、`bridge` 側で名前解決したすべての IP アドレスが範囲内にあるホスト名を許可します。`forward_open` で作成したリモート転送では、`bridge` が実際に接続する IP アドレスも検査します。ローカル転送と SOCKS5 では接続先が接続するため、接続先の `--allow-host` も適用されます。
- ポート番号にも glob を使用できます。たとえば `'127.0.0.1:80[0-7]?'` は 8000〜8079 に一致します (シェルに展開されないよう引用符で囲んでください)。
- 拒否規則の書式と複数指定は `--proxy-deny-host` と同じです。許可規則と拒否規則の両方に一致する宛先は拒否します (許可規則が `'*'` でも同じです)。拒否規則は、宛先が規則に触れる可能性がある場合に拒否します。ホスト名の規則はホスト名を、CIDR の規則は、`bridge` 側で名前解決したアドレスの 1 つでも範囲内にあれば、その宛先を拒否します。`forward_open` で作成したリモート転送では、`bridge` が実際に接続する IP アドレスにも、拒否の CIDR の規則を適用します。拒否規則だけを指定しても、許可規則がなければ、その方向の `forward_open` と SOCKS5 は使えません。
- 拒否した `forward_open` は、許可規則に一致しない場合と同じエラーを返します。拒否した SOCKS5 の接続は、`destination not allowed` (`side` は `bridge`、`result` は `denied`) としてイベントに記録し、応答コード `0x02` を返します。
- `--forward-local` と `--forward-remote` による常設転送は、起動オプションの指定自体を利用者の明示的な許可とみなすため、`bridge` の起動時には `--forward-local-allow-host`・`--forward-remote-allow-host` の許可規則、およびホスト名の拒否規則とは照合しません。
- `--forward-local-deny-private` (値なし) は既定で無効です。指定すると、ローカル転送と SOCKS5 の拒否規則に、ループバック、リンク ローカル、プライベート、未指定のアドレスの CIDR を加えます。既定のままでは、これらのアドレスも、閉鎖網の固定 IP も通ります。リモート転送には加えません。
- ローカル転送と SOCKS5 では、拒否規則のうち CIDR だけを、チャネルの `open` の `deny_cidrs` として接続先へ送ります。常設のローカル転送も含みます。ホスト名の拒否規則は `bridge` に残します。接続先は、`--allow-host` の検査のあと、`deny_cidrs` を解釈できない場合は接続せず、範囲に触れる宛先と、実際に接続するアドレスを拒否します (`destination not allowed`、`side` は `target`)。`forward_open` で作る転送は、`bridge` でも拒否規則に触れる宛先を拒否します。
- `--forward-socks` を使用する場合は、1 件以上の `--forward-local-allow-host` が必要です。すべての宛先を許可する場合は `--forward-local-allow-host '*'` を明示的に指定します。
- 常設転送のいずれかで待ち受けに失敗した場合 (ポートが使用中など) は、接続先での待ち受け失敗も含めて起動エラーになります。

### 接続先のオプション

接続先の全オプションは [リファレンスのオプション](reference.md#オプション) を参照してください。ポート転送に使うオプションは次のとおりです。

| オプション | 内容 |
| --- | --- |
| `--permit-forward-local` | ローカル転送と SOCKS5 (接続先からの発信) を許可する (値なし) |
| `--permit-forward-remote` | リモート転送 (接続先のループバックでの待ち受け) を許可する (値なし) |
| `--forward-remote-allow-port PORT[-PORT]` | リモート転送で接続先が待ち受けるポート番号を指定範囲に限定する (`ssh` の `PermitListen` に相当)。複数指定およびカンマ区切りに対応し、`--permit-forward-remote` が必要 |

Table: 接続先の許可オプション

- 接続先から発信するローカル転送と SOCKS5 の宛先には、接続先の `--allow-host` も適用されます (`--allow-host` 未指定時は接続先側では宛先を制限しません)。
- 接続先で待ち受けるポート番号は、`--forward-remote-allow-port` を指定しない限り制限されません。指定した場合は範囲外のポートでの待ち受けを拒否します (常設のリモート転送は起動エラー、`forward_open` はツール エラーになります)。ポート `0` (自動割り当て) が要求された場合は、指定された範囲を先頭から順に小さいポート番号から探索して空きポートを割り当て、範囲内に空きがなければエラーにします。許可されているポート範囲は `sys_get_info` の `restrictions` で確認できます。

  ```bash
  backscratcher --mcp --permit-forward-remote --forward-remote-allow-port 15432,20000-20099
  ```

- 読み取り専用 (`--allow-write` なし) と `--tools` はポート転送を制限しません。既定の読み取り専用の接続先であっても、`--permit-forward-local` を付与するとローカル転送経由で接続先のサービス (DB など) へ書き込めます。読み取り専用を厳格な境界として運用する場合は、転送の許可オプションを指定しないでください。
- これらの許可オプションは `--permit-proxy` とは独立しています。

### 要求と許可の照合

| `bridge` 側の指定 (要求) | 接続先に必要な指定 (許可) |
| --- | --- |
| `--forward-local`、`--forward-socks`、`--forward-local-allow-host` | `--permit-forward-local` |
| `--forward-remote`、`--forward-remote-allow-host` | `--permit-forward-remote` |

Table: 要求と許可の対応

- 接続先で許可されていない機能を `bridge` が要求した場合は、不足しているオプション名を示して起動エラーになります。
- 接続先で許可オプションを指定していても、`bridge` 側が要求しない機能は無効のまま正常に起動します。そのため、管理者は `authorized_keys` の `command=` に許可オプションをあらかじめ設定しておくことができます。
- `bridge` が中継機能を何も要求しない場合は、通常の MCP セッションとして動作します。
- 両端の `backscratcher` のバージョンが異なる場合も起動エラーになります。両端を同じバージョンにそろえてください。

## ツール (bridge)

ツール全体の一覧は [ツール リファレンス](tools.md#ツール一覧) を参照してください。ポート転送のツールは次のとおりです。

| ツール | 公開される条件 | 内容 |
| --- | --- | --- |
| `forward_status` | 常設転送または許可規則を 1 件以上指定した場合 | 転送の一覧、許可規則、開いている接続の一覧、および接続のイベントの履歴を返す |
| `forward_open` | 許可規則 (`--forward-local-allow-host` または `--forward-remote-allow-host`) を 1 件以上指定した場合 | 新しいポート転送を作成する |
| `forward_close` | 許可規則 (`--forward-local-allow-host` または `--forward-remote-allow-host`) を 1 件以上指定した場合 | `forward_open` で作成した転送を閉じ、確立中の接続も切断する |

Table: 転送ツール

### forward_open と forward_close

`forward_open` の入力は `direction` (`local`、`remote`、`socks`)、`listen_address` (`127.0.0.1` または `::1`、既定 `127.0.0.1`)、`listen_port` (既定 `0`)、および `host` と `port` (`local`・`remote` では必須、`socks` では指定不可) です。出力として `forward_id` と実際の待ち受けアドレス・ポートを返します。

```json
{"direction": "local", "host": "localhost", "port": 3000}
```

- 宛先は、`local` と `socks` では `--forward-local-allow-host`、`remote` では `--forward-remote-allow-host` の許可規則に一致する必要があります。許可規則が指定されていない方向の転送は作成できません。
- 起動オプション (`--forward-local` 等) で作成した常設転送は `forward_close` では閉じられません。
- `remote` の `forward_open` を、接続先の応答の前に取り消した場合、`bridge` は接続先の待ち受けを閉じ、その後に届いた応答を捨てます。MCP セッションは維持されます。

### forward_status

`forward_status` の入力は `proxy_status` と同じく `after_seq` と `max_events` (1〜100、既定 `20`) です。出力として `state`、`forwards` (`forward_id`、`direction`、`persistent`、`listen_address`、`listen_port`、`host`、`port`、`active_connections`)、`local_allow_hosts`、`remote_allow_hosts`、`local_deny_hosts`、`remote_deny_hosts` (拒否規則、指定がなければ空の配列)、`local_deny_private` (`--forward-local-deny-private` のとき `true`。無効なときは省略。固定した範囲は `local_deny_hosts` に含まれる)、`connections`、`active_connections`、`events`、`next_seq`、`truncated` を返します。

`connections` は、確立して開いている転送の接続の配列で、`connection_id` の昇順です。常設の転送の接続も含みます。同時接続数の上限 (64) を超えないため、打ち切りはありません。各要素の項目は次のとおりです。

| 項目 | 意味 |
| --- | --- |
| `connection_id` | 接続の番号 (イベントの `connection_id` と同じ) |
| `forward_id`、`direction` | 転送の番号と向き (`local`、`remote`、`socks`) |
| `host`、`port` | 宛先 |
| `opened` | 確立した時刻 (RFC 3339) |
| `age_ms` | 確立からの時間 (ミリ秒) |
| `idle_ms` | 最後に、どちらかの向きへデータが流れてからの時間 (ミリ秒) |
| `bytes_to_destination`、`bytes_from_destination` | 宛先へ向かったバイト数と、宛先から戻ったバイト数 |

Table: connections の項目

`events` の各要素は、`proxy_status` と共通の `seq`、`time`、`connection_id`、`side`、`host`、`port`、`result` (`allowed` / `denied` / `failed` / `closed`)、`reason` に、`forward_id` と `direction` を加えたもので、直近 100 件を保持します。イベントの規則は次のとおりです。

- 接続の試行には、確立 (`allowed`) または失敗 (`denied`、`failed`) のイベントを 1 件記録します。
- 確立した接続には、終わったときに、もう 1 件 `closed` のイベントを記録します。確立のイベントと同じ `connection_id`、`forward_id`、`direction`、宛先 (`host`、`port`) に加えて、終了の理由 (`reason`)、確立から終了までの時間 (`duration_ms`、ミリ秒)、`bytes_to_destination`、`bytes_from_destination` を持ちます。
- 失敗と拒否の接続に、`closed` のイベントはありません。確立のイベントの `seq` を `after_seq` に渡すと、その後のイベント (`closed` を含む) だけを読めます。

`connection_id` は、HTTP プロキシと共通の 1 つのカウンターから接続の試行の開始時に採番し、上限による拒否でも値を持ちます。`side` は拒否または失敗が決まった側 (`bridge` または `target`) で、`allowed` と `closed` では省略します。`reason` には次の固定文字列が入ります。

| `reason` | 意味 |
| --- | --- |
| `connection established` | 接続が確立した (`allowed`) |
| `destination not allowed` | `bridge` の許可・拒否規則 (`side` が `bridge`)、接続先の `--allow-host`、または接続先が強制する `deny_cidrs` (`side` が `target`) に合わない |
| `connection limit reached` | 同時接続数の上限に達した |
| `forward closed` | 確立の前に転送が閉じられた (`denied`)。または、`forward_close` か転送の終了で、確立した接続が終わった (`closed`) |
| `unsupported SOCKS request` | 未対応の SOCKS 要求を受信した |
| `connection refused`、`host unreachable`、`name not resolved`、`connection timeout`、`connection failed` | 宛先への接続に失敗した |
| `closed by peer` | どちらかの端が、確立した接続を正常に閉じた (`closed`) |
| `connection reset` | 確立した接続が、強制切断や読み書きのエラーで終わった (`closed`) |
| `session ended` | MCP セッションの終了で、確立した接続が終わった (`closed`) |

Table: forward_status の reason

同じ内容は `bridge` の標準エラーにも出力されます。転送された通信データ自体は記録されません。

## SOCKS5

- SOCKS5 の `CONNECT` コマンドのみに対応します (`BIND`、`UDP ASSOCIATE`、および SOCKS4 / 4a にはエラー応答を返します)。
- 宛先アドレスには IPv4、IPv6、ドメイン名を指定できます。ドメイン名を接続先側で名前解決させるため、`curl` 等では `socks5h://` を使用してください。

  ```bash
  curl --proxy socks5h://127.0.0.1:1080 http://intranet.internal.example/
  ```

- 認証は行いません (認証方式 `0x00` のみ)。
- SOCKS5 応答コードは、許可規則による拒否が `0x02`、名前解決失敗・到達不能が `0x04`、接続拒否が `0x05`、接続確立タイムアウト (30 秒) が `0x06` です。

## 安全性

- 待ち受けソケットはクライアント・接続先の両側ともループバック (`127.0.0.1` または `::1`) 限定です。ただし待ち受けポートへの接続自体には認証がないため、同一ホスト上の他ユーザーのプロセスからも接続できます (これは `ssh` の `-L`、`-R`、`-D` と同じ性質です)。
- 本機能は `sshd` の転送機能を使用しないため、`sshd` の `no-port-forwarding` や `AllowTcpForwarding no` では制限されません。接続先の管理者は `--permit-forward-local` / `--permit-forward-remote` の有無で可否を制御し、禁止する場合は `authorized_keys` の `command=` にこれらのオプションを含めないようにします。
- リモート転送では、`bridge` は宛先へ直接 TCP 接続を行い、`HTTP_PROXY` や `HTTPS_PROXY` は経由しません。
- 接続先の操作ログには、リモート転送の待ち受け開始・終了・拒否 (`forward_listen`、`forward_unlisten`) と、ローカル転送および SOCKS5 の発信接続 (`forward_connect`: 方向、宛先、結果) が記録されます。
- `sys_get_info` は、接続先で許可された転送方向 (`permit_forward_local`、`permit_forward_remote`) と、接続先で現在待ち受け中のリモート転送一覧 (`remote_forwards`) を返します。

## 上限と終了

- **同時接続数**: [クライアント経由 HTTP プロキシ](client-proxy.md) と [remote-dns](remote-dns.md) と合わせて 1 セッションあたり最大 64 接続です。ローカル転送と SOCKS5 の待ち受けは、それぞれ 64 接続までを受け付け、超えた接続は閉じて `connection limit reached` (`side` が `bridge`) を記録します。リモート転送で接続先が上限に達した接続は `side` が `target` になります。
- **転送 (待ち受け) 数**: 常設転送と `forward_open` の合計で 1 セッションあたり最大 16 件です。
- **タイムアウト**: 宛先への接続確立待ちは 30 秒です。確立後の転送ストリームには無通信タイムアウトはなく、両端のいずれかが閉じるか、`forward_close` が呼ばれるか、MCP セッションが終了するまで維持されます。
- **ハーフ クローズ**: 片方向の終了 (half-close) はそのまま相手側ソケットへ伝達されます。
- **途中での切断**: 一方の端の接続が途中で強制切断 (TCP のリセット) された場合は、もう一方の端の接続も強制切断として閉じ、正常な終了 (FIN) とは区別します。途中で切れたダウンロードなどが、完了したように見えることはありません。相手が強制切断を伝えない旧版の `backscratcher` の場合は、正常な終了として伝わります。
- **相手が閉じた接続**: 一方の端が閉じた接続への書き込みはすぐに失敗し、受信済みのデータを読み終えた時点で同時接続数の枠を空けます。
- **セッション切断時**: MCP セッションが切断されると、両端の待ち受けと確立中の全接続を即座に閉じます (自動再接続は行いません)。
- **MCP との共存**: 転送のデータと MCP のメッセージ (ツールの呼び出しと結果、`transfer_push` などのファイル転送を含む) は、同じ SSH の標準入出力を、送ったバイト数で公平に分け合います。送ったが相手がまだ読み取ったと報告していない量が 1[MiB] に達すると、書き込みは相手の報告を待ちます。ssh のパイプなどの回線の手前のバッファーが、大きなファイル転送で埋まって、転送の窓の更新がその後ろで待つことを防ぐためです。大きな MCP メッセージは 16[KiB] ごとに分けて送ります。ストリームごとの窓は 512[KiB] です。大きなファイル転送の最中でも転送の接続は止まらず、転送のデータが多くても MCP の応答は止まりません。
- **遅い回線**: 書き込みは、30 秒の間まったく進まない場合に限り、相手が読み取りを止めたものとしてセッションを閉じます。遅い回線で 1 つのメッセージの書き込みに 30 秒以上かかっても、書き込みが進んでいる間はセッションを維持します。

## 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| 書式解析、常設ローカル転送・リモート転送、SOCKS5 (IPv4・IPv6・ドメイン名・拒否応答・タイムアウト)、`forward_open`・`forward_close`・`forward_status` (ページング、`connections`、`closed` のイベントと終了の理由を含む)、IPv6 待ち受け、リモート待ち受けポート範囲の制限、CIDR による拒否、拒否規則 (`--forward-local-deny-host`、`--forward-remote-deny-host`、`--forward-local-deny-private`) の名前・CIDR・ポートと許可規則に対する優先、常設転送のホスト名規則は起動時に照合しないこと、CIDR (`deny_cidrs`) は接続先の発信時に強制すること、`local_deny_hosts`・`remote_deny_hosts`・`local_deny_private`、同時接続数上限、強制切断の伝達、操作ログ (`forward_unlisten`) | 検証済 | 自動テスト (`internal/forward`)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)) および Linux (WSL、`-race` を含む) |
| Podman コンテナーを接続先にした `session start` と `forward_open` のローカル転送・リモート転送 | 検証済 | 手元は WSL2 (Oracle Linux 8.10)、接続先は Podman 4.9.4 の `python:3-alpine` (Alpine 3.24、`--network none`) コンテナー。`podman exec -i` で接続し、ローカル転送で接続先の `127.0.0.1:8080` へ、リモート転送で手元の `127.0.0.1:18080` へ HTTP の要求が届き、`forward_status` に `connection established` が記録されること |
| Windows の接続先での `session start` と `forward_open` のローカル転送・リモート転送 | 検証済 | Windows 11 Pro for Workstations (10.0.26300、amd64)。同じマシンの `backscratcher --mcp` を `session start` の `--` 以降で直接起動。ローカル転送で接続先の `127.0.0.1:8080` へ、リモート転送で手元の `127.0.0.1:18080` へ HTTP の要求が届き (接続先側は `exec_run` の `curl.exe`)、`forward_status` に `connection established` が記録されること |
| SSH 経由で別のマシンの Windows を接続先にした `session start` と `forward_open` のローカル転送・リモート転送 | 検証済 | 手元は WSL2、接続先は Hyper-V 仮想マシンの Windows 11 Enterprise (10.0.26300、amd64)、OpenSSH の `sshd` (既定のシェルは cmd)。`ssh -T` で接続し、ローカル転送で接続先の `127.0.0.1:8080` (PowerShell の `TcpListener`) へ、リモート転送で手元の `127.0.0.1:18080` へ HTTP の要求が届き (接続先側は `exec_run` の `Invoke-WebRequest`)、`forward_status` に `connection established` が記録されること |
| MCP とデータの公平な送信と、進まない書き込みの監視 | 検証済 | 自動テスト (`internal/channel` の `TestMCPAndDataShareTheLink`、`TestWriteStallWatch`、`TestWriterWaitsForAcks`、`TestLargeMessageInParts`、`TestStallWatchWithoutAcks`)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)) |
| 実際の遅い SSH の経路での、MCP とデータの共存 | 検証済 | 手元は WSL2 (Oracle Linux 8.10、OpenSSH 8.0p1)、接続先は Podman 4.9.4 の Oracle Linux 10.2 のコンテナー (OpenSSH 9.9p1)。`ProxyCommand` に、両方向の速度を抑える中継を挟んだ `session start`。1[MiB/s] の回線で、16[MiB] の `transfer_push` (`parallel` は 4) の最中に、同じ向きにデータを送り続けたローカル転送が、回線を通ったバイト数の 41.5% を運んだ (等分は約 38%。`scripts/measure-forward-share.sh`)。速さを抑えない回線では、64[MiB] の `transfer_push` が 4.9 秒 (同じ負荷のローカル転送が回線の 60.2%) |
| 実際の遅い SSH の経路での、MCP の応答と、遅い回線での大きな書き込み | 検証済 | 手元は WSL2 (Oracle Linux 8.10、OpenSSH 8.0p1)、接続先は Podman 4.9.4 の Oracle Linux 10.2 のコンテナー (OpenSSH 9.9p1)。`ProxyCommand` に、両方向の速度を抑える中継を挟んだ `session start`。1[MiB/s] の回線で、64[MiB] の `transfer_push` (`parallel` は 4) の最中に、`backscratcher call fs_stat` の 10 回の所要時間は、最初の 1 回が 1.3 秒、残りの 9 回は 0.34 秒前後 (呼び出しのプロセスの起動を含む)。32[KiB/s] の回線で、1[MiB] の `fs_write` が 26 秒で成功し、セッションは閉じない |
| arm64 の Linux への SSH 経由の接続 (CI の `ubuntu-24.04-arm`、Oracle Linux 10 のコンテナーの sshd、OpenSSH 9.9p1) | 検証済 | CI (`skills` ジョブの `ssh-e2e.test.sh`)。`ubuntu-24.04-arm` の Docker Engine で動かす Oracle Linux 10.3 のコンテナーの sshd (OpenSSH 9.9p1) に、ランナーの OpenSSH 9.6p1 のクライアントから `127.0.0.1` に公開したポートで接続。connect スキルの `detect.sh`、`deploy.sh`、`status.sh`、`probe.sh` の実行と、`session start` 経由の `sys_get_info` (アーキテクチャーが `arm64`)、`exec_run`、`fs_write` と `fs_read`、`transfer_push` (1[MiB]、SHA-256 の一致)、`env_init` (次の `exec_run` への反映)、`forward_open` のローカル転送、クライアント経由の HTTP プロキシ (コンテナーの `curl` から手元の待ち受けへの 1 回の要求と、`proxy_status` のイベント)、`--remote-dns` での `getaddrinfo` (`getent ahosts`) と `dns_status`。`ubuntu-latest` (amd64) でも同じ手順を実行 |
| Windows Server 2025 への SSH 経由の接続 (CI の `windows-latest`、同じランナーの sshd、OpenSSH_for_Windows 9.5p2) | 検証済 | CI (`ssh-windows` ジョブの `ssh-windows.test.sh`)。`windows-latest` (Windows Server 2025 Datacenter、10.0.26100.33828) で OpenSSH のサーバー (OpenSSH_for_Windows 9.5p2) を起動し、ランナーの管理者の利用者のテスト用の鍵を `administrators_authorized_keys` に登録して、同じランナーの Git for Windows の bash から、Git for Windows の OpenSSH のクライアント (OpenSSH 10.6p1) で `127.0.0.1` に接続。sshd の既定のシェル (`DefaultShell`) を、未設定 (cmd)、Windows PowerShell 5.1、PowerShell 7、Git for Windows の bash の順に変え、それぞれで connect スキルの `detect.sh`、`deploy.sh`、`status.sh`、`probe.sh`、`uninstall.sh` の実行と、`session start` 経由の `sys_get_info`、`exec_run`、`fs_write` と `fs_read`、`env_init` (次の `exec_run` への反映)、`forward_open` のローカル転送 (手元の待ち受けへの 1 回の要求) |
| macOS クライアントでの実機接続 (自動テスト以外)、arm64 の Windows 実機への SSH 経由の接続 | 未検証 | なし |

Table: 検証済みの範囲

## 制限

- 転送対象は TCP のみです (Unix ドメイン ソケットと UDP には対応していません)。
- 待ち受けソケットは両端ともループバック (`127.0.0.1` または `::1`) 限定ですが、接続時の認証はないため、同一ホスト上の他ユーザーからも接続できます。
- リモート転送で `bridge` が宛先へ接続する際は直接 TCP 接続を行い、`HTTP_PROXY` や `HTTPS_PROXY` は経由しません。
- 接続先の読み取り専用 (`--allow-write` なし) と `--tools` はポート転送を制限しません。
- SOCKS5 は `CONNECT` コマンドのみに対応し、認証方式は `0x00` (認証なし) のみです (`BIND`、`UDP ASSOCIATE`、SOCKS4 / 4a には非対応)。
- ローカル転送と SOCKS5 の宛先は、接続先が接続します。`--forward-local-deny-host` と `--forward-local-deny-private` の CIDR は `deny_cidrs` として接続先へ渡り、接続先が解決したアドレスと、実際に接続するアドレスの両方で拒否します。ホスト名だけの拒否規則は `bridge` で解決した名前に適用し、接続先が別のアドレスへ解決し直した名前には適用しません。アドレスで確実に制限する場合は CIDR の拒否規則か、接続先の `--allow-host` を使います。既定ではプライベート アドレスもループバックも拒否しません。
- `connections` と `closed` のイベントのバイト数は、`bridge` が中継したバイト数です。ローカル転送と SOCKS5 では、`bridge` が接続先へ送った後に、接続先の側で宛先へ届く前に切れたバイトも含みます。
- 実際の遅い SSH の経路では、転送のデータは、大きなファイル転送と回線をほぼ等しく分け合います (検証済みの範囲の表の環境で、1[MiB/s] の回線では回線の 41.5%)。ポート転送のデータが多い間は、`transfer_push` はその分だけ遅くなります (16[MiB] で 46.8 秒)。回線の手前に置く量の上限 (1[MiB]) と窓の大きさは、速い回線の往復の時間が長いほど、1 回の往復で送れる量を抑えます。
- 受け取り側は、ストリームごとに窓の大きさ (512[KiB]) のバッファーを持ちます (最大 64 接続で 32[MiB])。プロトコルの版が違う `backscratcher` (v2 以前と v3 の混在など) とは接続できません (交渉時に更新を促すエラーで失敗します)。
- 1 セッションあたりの上限は転送 (待ち受け) 16 件、同時接続数は全体 64 件です。このうち 8 枠は `remote-dns` 専用に予約されるため、ポート転送・HTTP プロキシ・ファイル転送など非 DNS 種別の合計上限は 56 件 (さらにファイル転送は最大 16 件) となります。MCP セッション切断時は全待ち受けと接続を閉じ、自動再接続は行いません。
