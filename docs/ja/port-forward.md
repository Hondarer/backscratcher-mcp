# SSH stdio 経由のポート転送

> [!NOTE]
> この文書が正本です。英訳は [../en/port-forward.md](../en/port-forward.md) にあります。内容が一致しない場合は日本語版が優先されます。

SSH のポート転送 (`-L`、`-R`、`-D`) が使えない環境において、既存の SSH セッションの標準入出力のみを使用して TCP ポート転送を行います。[クライアント経由 HTTP プロキシ](client-proxy.md) と同じ多重化チャネルを共用します。既定では無効です。

## 転送の種類

Table: 転送の種類

| 種類 | 待ち受け側 | 発信側 | `ssh` の相当オプション | 用途の例 |
| --- | --- | --- | --- | --- |
| ローカル転送 | クライアント (`bridge`) | 接続先 | `-L` | 接続先で起動した開発サーバーを手元のブラウザーで確認する |
| リモート転送 | 接続先 | クライアント (`bridge`) | `-R` | 接続先のアプリケーションから手元や社内の DB・Git サーバーへ接続する |
| SOCKS5 | クライアント (`bridge`) | 接続先 (宛先は接続ごとに指定) | `-D` | 手元のブラウザーから接続先の内部ネットワークを閲覧する |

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

Table: bridge の転送オプション (`--forward-local-deny-private` 以外は複数指定可)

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

#### アドレスとポートの規則

- `BIND` に指定できるのは `127.0.0.1` (省略時の既定値) または `[::1]` のみです。外部ホストからの接続は受け付けません。
- `PORT` に `0` を指定すると空きポートを自動割り当てします。割り当てられたポート番号は `forward_status` で確認できます。
- `HOST` に IPv6 アドレスを指定する場合は `[2001:db8::1]` のように `[` と `]` で囲みます。
- `--forward-socks` には 1 件以上の `--forward-local-allow-host` が必要です (すべての宛先を許可する場合は `--forward-local-allow-host '*'` を明示的に指定します)。
- 常設転送のいずれかで待ち受けに失敗した場合 (ポートが使用中など) は、接続先での待ち受け失敗も含めて起動エラーになります。

#### 許可・拒否規則と常設転送

- **許可規則の書式**: `--proxy-allow-host` と同じく、ホスト名の glob または CIDR 表記と任意のポートをカンマ区切りで複数指定できます (`unix:` は指定不可)。ポート番号にも glob を使用でき、たとえば `'127.0.0.1:80[0-7]?'` は 8000〜8079 に一致します (シェルに展開されないよう引用符で囲んでください)。
- **許可の CIDR 検査**: CIDR 規則は、IP アドレスで指定された宛先と、`bridge` 側で名前解決したすべての IP アドレスが範囲内にあるホスト名を許可します。1 件の接続の拒否と許可の判定は、宛先名を 1 回だけ解決し、同じアドレスの集合で行います (解決結果は接続をまたいで保存しません)。`forward_open` のリモート転送では `bridge` が実際に接続する IP アドレスも検査し、ローカル転送と SOCKS5 では接続先が接続するため接続先の `--allow-host` も適用されます。
- **拒否規則の書式と優先順位**: `--proxy-deny-host` と同じ書式と複数指定に対応します。許可規則 (たとえば `'*'`) と拒否規則の両方に一致する宛先は拒否します。ホスト名の規則はホスト名を、CIDR 規則は `bridge` 側で解決したアドレスの 1 つでも範囲内にあればその宛先を拒否します (`forward_open` のリモート転送では実接続 IP アドレスにも適用)。拒否規則のみを指定しても、許可規則がなければその方向の `forward_open` と SOCKS5 は使えません。
- **拒否時の応答**: 拒否した `forward_open` は許可規則に一致しない場合と同じエラーを返します。拒否した SOCKS5 接続は `destination not allowed` (`side` は `bridge`、`result` は `denied`) として記録し、応答コード `0x02` を返します。
- **`--forward-local-deny-private`**: 既定では無効で、ループバック、リンク ローカル、プライベート、未指定のアドレスも閉鎖網の固定 IP も通ります。指定すると、これらの CIDR をローカル転送と SOCKS5 の拒否規則に追加します (リモート転送には追加しません)。
- **接続先での `deny_cidrs` 強制**: ローカル転送と SOCKS5 では (常設のローカル転送を含め)、拒否規則のうち CIDR のみをチャネルの `open` の `deny_cidrs` として接続先へ送ります。ホスト名の拒否規則は `bridge` に残します。接続先は `--allow-host` 検査の後に `deny_cidrs` を検査し、解釈できない場合は接続せず、範囲に該当する宛先と実接続アドレスを拒否します (`destination not allowed`、`side` は `target`)。`forward_open` の転送は `bridge` でも拒否規則を検査します。
- **常設転送の扱い**: `--forward-local` と `--forward-remote` による常設転送は起動オプションの指定自体を利用者の明示的な許可とみなすため、`bridge` 起動時には `--forward-local-allow-host`・`--forward-remote-allow-host` の許可規則およびホスト名の拒否規則とは照合しません。

### 接続先のオプション

接続先の全オプションは [リファレンスのオプション](reference.md#オプション) を参照してください。ポート転送に使うオプションは次のとおりです。

Table: 接続先の許可オプション

| オプション | 内容 |
| --- | --- |
| `--permit-forward-local` | ローカル転送と SOCKS5 (接続先からの発信) を許可する (値なし) |
| `--permit-forward-remote` | リモート転送 (接続先のループバックでの待ち受け) を許可する (値なし) |
| `--forward-remote-allow-port PORT[-PORT]` | リモート転送で接続先が待ち受けるポート番号を指定範囲に限定する (`ssh` の `PermitListen` に相当)。複数指定およびカンマ区切りに対応し、`--permit-forward-remote` が必要 |

- 接続先から発信するローカル転送と SOCKS5 の宛先には、接続先の `--allow-host` も適用されます (`--allow-host` 未指定時は接続先側では宛先を制限しません)。
- 接続先で待ち受けるポート番号は、`--forward-remote-allow-port` を指定しない限り制限されません。指定時は範囲外のポートでの待ち受けを拒否します (常設リモート転送は起動エラー、`forward_open` はツール エラー)。ポート `0` (自動割り当て) が要求された場合は、指定範囲の先頭から小さいポート番号順に探索して空きポートを割り当て、空きがなければエラーにします。許可されているポート範囲は `sys_get_info` の `restrictions` で確認できます。

  ```bash
  backscratcher --mcp --permit-forward-remote --forward-remote-allow-port 15432,20000-20099
  ```

- 読み取り専用 (`--allow-write` なし) と `--tools` はポート転送を制限しません。既定の読み取り専用の接続先でも、`--permit-forward-local` を付与するとローカル転送経由で接続先のサービス (DB など) へ書き込めます。読み取り専用を厳格な境界として運用する場合は、転送の許可オプションを指定しないでください。
- これらの許可オプションは `--permit-proxy` とは独立しています。

### 要求と許可の照合

Table: 要求と許可の対応

| `bridge` 側の指定 (要求) | 接続先に必要な指定 (許可) |
| --- | --- |
| `--forward-local`、`--forward-socks`、`--forward-local-allow-host` | `--permit-forward-local` |
| `--forward-remote`、`--forward-remote-allow-host` | `--permit-forward-remote` |

- 接続先で許可されていない機能を `bridge` が要求した場合は、不足しているオプション名を示して起動エラーになります。
- 接続先で許可オプションを指定していても、`bridge` 側が要求しない機能は無効のまま正常に起動します。そのため、管理者は `authorized_keys` の `command=` に許可オプションをあらかじめ設定しておけます。
- `bridge` が中継機能を何も要求しない場合は、通常の MCP セッションとして動作します。
- 両端のチャネルのプロトコルの版が異なる場合も起動エラーになります。`backscratcher` のバージョンだけが異なる場合は、警告を出力して続行します。両端を同じバージョンにそろえてください。

## ツール (bridge)

ツール全体の一覧は [ツール リファレンス](tools.md#ツール一覧) を参照してください。ポート転送のツールは次のとおりです。

Table: 転送ツール

| ツール | 公開される条件 | 内容 |
| --- | --- | --- |
| `forward_status` | 常設転送または許可規則を 1 件以上指定した場合 | 転送の一覧、許可規則、開いている接続の一覧、および接続のイベント履歴を返す |
| `forward_open` | 許可規則 (`--forward-local-allow-host` または `--forward-remote-allow-host`) を 1 件以上指定した場合 | 新しいポート転送を作成する |
| `forward_close` | 許可規則 (`--forward-local-allow-host` または `--forward-remote-allow-host`) を 1 件以上指定した場合 | `forward_open` で作成した転送を閉じ、確立中の接続も切断する |

### forward_open と forward_close

`forward_open` の入力は `direction` (`local`、`remote`、`socks`)、`listen_address` (`127.0.0.1` または `::1`、既定 `127.0.0.1`)、`listen_port` (既定 `0`)、および `host` と `port` (`local`・`remote` では必須、`socks` では指定不可) です。出力として `forward_id` と実際の待ち受けアドレス・ポートを返します。

```json
{"direction": "local", "host": "localhost", "port": 3000}
```

- 宛先は、`local` と `socks` では `--forward-local-allow-host`、`remote` では `--forward-remote-allow-host` の許可規則に一致する必要があります。許可規則が指定されていない方向の転送は作成できません。
- 起動オプション (`--forward-local` 等) で作成した常設転送は `forward_close` では閉じられません。
- `remote` の `forward_open` を接続先の応答前に取り消した場合、`bridge` は接続先の待ち受けを閉じ、後から届いた応答を破棄します。MCP セッションは維持されます。

### forward_status

- **入力**: `proxy_status` と同じく `after_seq` と `max_events` (1〜100、既定 `20`)。
- **出力**: `state`、`forwards` (`forward_id`、`direction`、`persistent`、`listen_address`、`listen_port`、`host`、`port`、`active_connections`)、`local_allow_hosts`、`remote_allow_hosts`、`local_deny_hosts`、`remote_deny_hosts` (未指定時は空配列)、`local_deny_private` (`--forward-local-deny-private` のとき `true`。無効時は省略。固定範囲は `local_deny_hosts` に含まれる)、`connections`、`active_connections`、`events`、`next_seq`、`truncated`。

`connections` は確立して開いている転送の接続 (常設転送を含む) の配列で、`connection_id` の昇順です。同時接続数の上限 (64) を超えないため打ち切りはありません。

Table: connections の項目

| 項目 | 意味 |
| --- | --- |
| `connection_id` | 接続番号 (イベントの `connection_id` と同じ) |
| `forward_id`、`direction` | 転送番号と向き (`local`、`remote`、`socks`) |
| `host`、`port` | 宛先 |
| `opened` | 確立時刻 (RFC 3339) |
| `age_ms` | 確立からの時間 (ミリ秒) |
| `idle_ms` | 最後にいずれかの向きへデータが流れてからの時間 (ミリ秒) |
| `bytes_to_destination`、`bytes_from_destination` | 宛先へ向かったバイト数と、宛先から戻ったバイト数 |

`events` の各要素は、`proxy_status` と共通の `seq`、`time`、`connection_id`、`side`、`host`、`port`、`result` (`allowed` / `denied` / `failed` / `closed`)、`reason` に `forward_id` と `direction` を加えたもので、直近 100 件を保持します。

- 接続の試行ごとに、確立 (`allowed`) または失敗 (`denied` / `failed`) のイベントを 1 件記録します。
- 確立した接続の終了時には、同じ `connection_id`、`forward_id`、`direction`、`host`、`port` に加え、`reason`、`duration_ms` (確立から終了までのミリ秒)、`bytes_to_destination`、`bytes_from_destination` を持つ `closed` のイベントを 1 件記録します。確立イベントの `seq` を `after_seq` に渡すと、`closed` を含む後続イベントだけを読めます。失敗と拒否の接続に `closed` はありません。

`connection_id` は HTTP プロキシと共通のカウンターから試行開始時に採番され、上限到達による拒否にも付きます。`side` は拒否または失敗が決定した側 (`bridge` または `target`) で、`allowed` と `closed` では省略します。`reason` には次の固定文字列が入ります。

Table: forward_status の reason

| `reason` | 意味 |
| --- | --- |
| `connection established` | 接続が確立した (`allowed`) |
| `destination not allowed` | `bridge` の許可規則に一致しないか、拒否規則に一致する (`side` が `bridge`)。または、接続先の `--allow-host` に一致しないか、接続先が強制する `deny_cidrs` に一致する (`side` が `target`) |
| `connection limit reached` | 同時接続数の上限に達した |
| `forward closed` | 確立前に転送が閉じられた (`denied`)。または `forward_close` か転送の終了で確立した接続が終了した (`closed`) |
| `unsupported SOCKS request` | 未対応の SOCKS 要求を受信した |
| `connection refused`、`host unreachable`、`name not resolved`、`connection timeout`、`connection failed` | 宛先への接続に失敗した |
| `closed by peer` | どちらかの端が確立した接続を正常に閉じた (`closed`) |
| `connection reset` | 確立した接続が強制切断または読み書きのエラーで終了した (`closed`) |
| `session ended` | MCP セッションの終了で確立した接続が終了した (`closed`) |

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

- 待ち受けソケットはクライアント・接続先の両側ともループバック (`127.0.0.1` または `::1`) 限定です。待ち受けポートへの接続自体には認証がないため、同一ホスト上の他ユーザーのプロセスからも接続できます (`ssh` の `-L`、`-R`、`-D` と同じ性質です)。
- 本機能は `sshd` の転送機能を使用しないため、`sshd` の `no-port-forwarding` や `AllowTcpForwarding no` では制限されません。接続先の管理者は `--permit-forward-local` / `--permit-forward-remote` の有無で可否を制御し、禁止する場合は `authorized_keys` の `command=` に含めないようにします。
- リモート転送では、`bridge` は宛先へ直接 TCP 接続を行い、`HTTP_PROXY` や `HTTPS_PROXY` は経由しません。
- 接続先の操作ログには、リモート転送の待ち受け開始・終了・拒否 (`forward_listen`、`forward_unlisten`) と、ローカル転送および SOCKS5 の発信接続 (`forward_connect`: 方向、宛先、結果) が記録されます。
- `sys_get_info` は、接続先で許可された転送方向 (`permit_forward_local`、`permit_forward_remote`) と、接続先で待ち受け中のリモート転送一覧 (`remote_forwards`) を返します。

## 上限と終了

- **同時接続数**: [クライアント経由 HTTP プロキシ](client-proxy.md) と [remote-dns](remote-dns.md) と合わせて 1 セッションあたり最大 64 接続です。ローカル転送と SOCKS5 の待ち受けはそれぞれ 64 接続までを受け付け、超過した接続は閉じて `connection limit reached` (`side` が `bridge`) を記録します。リモート転送で接続先が上限に達した接続は `side` が `target` になります。
- **転送 (待ち受け) 数**: 常設転送と `forward_open` の合計で 1 セッションあたり最大 16 件です。
- **タイムアウト**: 宛先への接続確立待ちは 30 秒です。確立後の転送ストリームには無通信タイムアウトはなく、両端のいずれかが閉じるか、`forward_close` が呼ばれるか、MCP セッションが終了するまで維持されます。
- **ハーフ クローズ**: 片方向の終了 (half-close) はそのまま相手側ソケットへ伝達されます。
- **途中での切断**: 一方の端の接続が途中で強制切断 (TCP のリセット) された場合は、もう一方の端の接続も強制切断として閉じ、正常な終了 (FIN) とは区別します。これにより、途中で切れたダウンロードなどが完了したように見えることを防ぎます。相手が強制切断を伝えない旧版の `backscratcher` では正常終了として伝わります。
- **相手が閉じた接続**: 一方の端が閉じた接続への書き込みは直ちに失敗し、受信済みデータを読み終えた時点で同時接続数の枠を解放します。
- **セッション切断時**: MCP セッションが切断されると、両端の待ち受けと確立中の全接続を即座に閉じます (自動再接続は行いません)。
- **MCP との共存**: 転送データと MCP メッセージ (ツール呼び出しと結果) は、同じ SSH の標準入出力を送ったバイト数で公平に共有します。`transfer_push` などのファイル転送は、転送データと同じくストリームで送るため、ストリームどうしで回線を分け合います。送信済みで相手からの読み取り報告が未着の量が 1[MiB] に達すると、書き込みは相手の報告を待ちます (ssh のパイプなどの回線手前のバッファーが大きなファイル転送で埋まり、窓の更新が待たされることを防ぐためです)。64[KiB] を超える MCP メッセージは 32[KiB] ごとに分割して送信し、ストリームごとの窓は 512[KiB] です。大きなファイル転送中でも転送接続が止まらず、転送データが多くても MCP 応答は止まりません。
- **遅い回線**: 書き込みは 30 秒間まったく進まない場合に限り、相手が読み取りを停止したものとしてセッションを閉じます。遅い回線で 1 メッセージの書き込みに 30 秒以上かかっても、進行している間はセッションを維持します。

## 検証済みの範囲

Table: 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| 書式解析、常設ローカル・リモート転送、SOCKS5 (IPv4・IPv6・ドメイン名・拒否応答・タイムアウト)、`forward_open`・`forward_close`・`forward_status` (ページング、`connections`、`closed` と終了理由)、IPv6 待ち受け、リモート待ち受けポート範囲制限、CIDR 拒否、拒否規則 (`--forward-local-deny-host`、`--forward-remote-deny-host`、`--forward-local-deny-private`: 名前・CIDR・ポートと許可への優先、常設転送のホスト名規則の起動時非照合、接続先での `deny_cidrs` 強制、`local_deny_hosts`・`remote_deny_hosts`・`local_deny_private`)、同時接続上限、強制切断の伝達、操作ログ (`forward_unlisten`) | 検証済 | 自動テスト (`internal/forward`)。CI (GitHub Actions: `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 macOS)) および Linux (WSL、`-race` を含む) |
| Podman コンテナーを接続先にした `session start` と `forward_open` のローカル・リモート転送 | 検証済 | 手元: WSL2 (Oracle Linux 8.10)。接続先: Podman 4.9.4 の `python:3-alpine` (Alpine 3.24、`--network none`)、`podman exec -i` で接続。ローカル転送で接続先 `127.0.0.1:8080`、リモート転送で手元 `127.0.0.1:18080` への HTTP 要求到達と `forward_status` の `connection established` |
| Windows 接続先での `session start` と `forward_open` のローカル・リモート転送 | 検証済 | Windows 11 Pro for Workstations (10.0.26300、amd64)。同一マシンの `backscratcher --mcp` を `session start` の `--` 以降で直接起動。ローカル転送で接続先 `127.0.0.1:8080`、リモート転送で手元 `127.0.0.1:18080` (接続先側は `exec_run` の `curl.exe`) への HTTP 要求到達と `forward_status` の `connection established` |
| SSH 経由の別マシン Windows 接続先での `session start` と `forward_open` のローカル・リモート転送 | 検証済 | 手元: WSL2。接続先: Hyper-V 仮想マシンの Windows 11 Enterprise (10.0.26300、amd64)、OpenSSH `sshd` (既定シェル cmd)、`ssh -T` で接続。ローカル転送で接続先 `127.0.0.1:8080` (PowerShell の `TcpListener`)、リモート転送で手元 `127.0.0.1:18080` (接続先側は `exec_run` の `Invoke-WebRequest`) への HTTP 要求到達と `forward_status` の `connection established` |
| MCP とデータの公平な送信および停滞書き込みの監視 | 検証済 | 自動テスト (`internal/channel` の `TestMCPAndDataShareTheLink`、`TestWriteStallWatch`、`TestWriterWaitsForAcks`、`TestLargeMessageInParts`、`TestStallWatchWithoutAcks`)。CI (GitHub Actions: `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 macOS)) |
| 遅い SSH 経路での MCP とデータの共存 | 検証済 | 手元: WSL2 (Oracle Linux 8.10、OpenSSH 8.0p1)。接続先: Podman 4.9.4 の Oracle Linux 10.3 コンテナー (OpenSSH 9.9p1)。`ProxyCommand` に双方向帯域制限中継を挟んだ `session start`。`scripts/measure-forward-share.sh` で、圧縮なし (`--compress off`) で 3 回ずつ計測。1[MiB/s] 回線で 16[MiB] のファイル 1 つの `transfer_push` が 37.7 秒で、その間に同方向のローカル転送が全バイト数の 59.0〜60.2% を運搬。無制限回線では 64[MiB] のファイル 1 つの `transfer_push` が 1.0 秒 (同負荷のローカル転送は 79.3〜94.4%) |
| 遅い SSH 経路での MCP 応答と大きな書き込み | 検証済 | 上と同じ手元の環境と帯域制限中継。接続先のコンテナーは Oracle Linux 10.2。1[MiB/s] 回線で 64[MiB] の `transfer_push` (`parallel` 4) 中の `backscratcher call fs_stat` 10 回は初回 1.3 秒、残り 9 回は 0.34 秒前後 (プロセス起動を含む)。32[KiB/s] 回線で 1[MiB] の `fs_write` が 26 秒で成功し、セッション維持 |
| arm64 Linux への SSH 経由の接続 (CI の `ubuntu-24.04-arm`、`ubuntu-latest` も同手順) | 検証済 | CI (`skills` ジョブの `ssh-e2e.test.sh`)。Docker Engine 上の Oracle Linux 10.3 コンテナーの sshd (OpenSSH 9.9p1) に、ランナーの OpenSSH 9.6p1 から `127.0.0.1` 公開ポートで接続。connect スキルの `detect.sh`、`deploy.sh`、`status.sh`、`probe.sh`、および `session start` 経由の `sys_get_info` (`arm64`)、`exec_run`、`fs_write`、`fs_read`、`transfer_push` (1[MiB]、SHA-256 一致)、`env_init` (次 `exec_run` への反映)、`forward_open` ローカル転送、HTTP プロキシ (コンテナーの `curl` から手元待ち受けへの 1 要求と `proxy_status` イベント)、`--remote-dns` の `getaddrinfo` (`getent ahosts`) と `dns_status` |
| Windows Server 2025 への SSH 経由の接続 (CI の `windows-latest`) | 検証済 | CI (`ssh-windows` ジョブの `ssh-windows.test.sh`)。`windows-latest` (Windows Server 2025 Datacenter、10.0.26100.33828) で OpenSSH サーバー (OpenSSH_for_Windows 9.5p2) を起動し、ランナーの管理者のテスト鍵を `administrators_authorized_keys` に登録。同ランナーの Git for Windows bash から OpenSSH クライアント (OpenSSH 10.6p1) で `127.0.0.1` に接続。`DefaultShell` を未設定 (cmd)、Windows PowerShell 5.1、PowerShell 7、Git for Windows bash に順に切り替え、それぞれで connect スキルの `detect.sh`、`deploy.sh`、`status.sh`、`probe.sh`、`uninstall.sh` と `session start` 経由の `sys_get_info`、`exec_run`、`fs_write`、`fs_read`、`env_init` (次 `exec_run` への反映)、`forward_open` ローカル転送 (手元待ち受けへの 1 要求) を実行 |
| macOS クライアントでの実機接続 (自動テスト以外)、arm64 Windows 実機への SSH 経由の接続 | 未検証 | なし |

## 制限

- 転送対象は TCP のみです (Unix ドメイン ソケットと UDP には対応していません)。
- 待ち受けソケットは両端ともループバック (`127.0.0.1` または `::1`) 限定ですが、接続時の認証はないため同一ホスト上の他ユーザーからも接続できます。
- リモート転送で `bridge` が宛先へ接続する際は直接 TCP 接続を行い、`HTTP_PROXY` や `HTTPS_PROXY` は経由しません。
- 接続先の読み取り専用 (`--allow-write` なし) と `--tools` はポート転送を制限しません。
- SOCKS5 は `CONNECT` コマンドのみに対応し、認証方式は `0x00` (認証なし) のみです (`BIND`、`UDP ASSOCIATE`、SOCKS4 / 4a は非対応)。
- ローカル転送と SOCKS5 の宛先には接続先が接続します。`--forward-local-deny-host` と `--forward-local-deny-private` の CIDR は `deny_cidrs` として接続先へ渡り、接続先が解決したアドレスと実際に接続するアドレスの両方で拒否します。ホスト名だけの拒否規則は `bridge` で解決した名前に適用され、接続先が別のアドレスへ解決し直した名前には適用されません。アドレスで確実に制限する場合は CIDR の拒否規則か接続先の `--allow-host` を使用します。既定ではプライベート アドレスもループバックも拒否しません。
- `connections` と `closed` のイベントのバイト数は `bridge` が中継したバイト数です。ローカル転送と SOCKS5 では、`bridge` が接続先へ送った後に宛先へ届く前に接続先側で失われたバイトも含みます。
- 実際の遅い SSH 経路では、転送データとファイル転送が、ストリームごとに回線を分け合います。ポート転送のデータが多い間は `transfer_push` がその分だけ遅くなります (検証済みの範囲の表の環境、1[MiB/s] 回線、圧縮なしで 16[MiB] のファイル 1 つに 37.7 秒。その間のローカル転送は全バイト数の約 60%)。回線手前に置く量の上限 (1[MiB]) と窓の大きさにより、速い回線の往復時間が長いほど 1 往復あたりの送信量が抑えられます。
- 受け取り側はストリームごとに窓の大きさ (512[KiB]) のバッファーを持ちます (最大 64 接続で 32[MiB])。プロトコルの版が違う `backscratcher` (v2 以前と v3 の混在など) とは接続できず、交渉時に更新を促すエラーで失敗します。
- 1 セッションあたりの上限は転送 (待ち受け) 16 件、同時接続数は全体 64 件です。うち 8 枠は `remote-dns` 専用に予約されるため、ポート転送・HTTP プロキシ・ファイル転送など非 DNS 種別の合計上限は 56 件 (さらにファイル転送は最大 16 件) です。MCP セッション切断時は全待ち受けと接続を閉じ、自動再接続は行いません。
