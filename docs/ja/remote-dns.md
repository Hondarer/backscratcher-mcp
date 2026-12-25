# 接続元を使う名前解決 (remote-dns)

> [!NOTE]
> この文書が正本です。英訳は [../en/remote-dns.md](../en/remote-dns.md) にあります。内容が一致しない場合は日本語版が優先されます。

Linux/glibc の接続先で `getaddrinfo` を呼び出すプロセスの名前解決を、既存の MCP 接続を通じて接続元に中継します。通常ユーザーで利用でき、`/etc/resolv.conf`、`/etc/hosts`、サービス設定の変更は不要です。初期状態では無効です。

アダプターを用意できない Linux の接続先 (C コンパイラがない、musl など) では、起動を止めずにアダプターなしで続行し、DNS サーバーと `/etc/resolv.conf` の書き換えで中継できます ([アダプターが働かない Linux の接続先](#アダプターが働かない-linux-の接続先))。Windows の接続先では、接続先のループバックで動く DNS サーバーを経由して中継します。Windows では OS の名前解決設定の変更 (管理者権限) が必要です ([Windows の接続先](#windows-の接続先))。

```mermaid
flowchart LR
    Process["接続先: exec_run / job_start<br/>code-server と継承する子プロセス"] --> Hook["LD_PRELOAD<br/>getaddrinfo"]
    Hook --> Socket["セッション専用 Unix ソケット<br/>所有者のみアクセス可"]
    Socket --> Channel["既存の MCP / SSH 接続<br/>DNS 専用チャネル"]
    Channel --> Resolver["接続元: Go 標準リゾルバー"]
    Resolver --> DNS["接続元の DNS / hosts"]
```

Figure: Linux 接続先での名前解決の中継経路

## ユース ケース

Table: ユース ケース

| ユース ケース | 使う機能 |
|---|---|
| 接続先に DNS がなく、プログラムが接続前に自分で名前解決する (例: Copilot CLI 内蔵の Web Fetch が `failed to lookup address information` で失敗する) | remote-dns |
| DNS も外向き通信もない接続先から Web にアクセスする | remote-dns と [クライアント経由 HTTP プロキシ](client-proxy.md) |
| code-server の拡張ホスト・エージェント ホスト (画面内の Copilot Chat など) でも接続元の名前解決を使う | 上記に加えて [code-server の専用コピー モード](#code-server-の拡張エージェント-ホストへの適用) |

HTTP プロキシに対応したプログラム (curl など) は、宛先のホスト名をプロキシに渡し、接続元側で名前解決されます。そのため、プロキシ経由の通信だけなら remote-dns は不要です。

## 有効化

接続元の `bridge` と接続先の両方で `--remote-dns` を指定します。接続先には名前解決用のアダプター (共有ライブラリ) が必要です。

Table: アダプターの用意

| アダプターの用意 | 接続先の指定 | 条件 |
|---|---|---|
| スキル backscratcher-connect の `deploy.sh` が配置したもの (推奨) | `--remote-dns --remote-dns-library <表示されたパス>` | スキルの `bin/` にアダプターがあること (リリース アーカイブに同梱) |
| リリース アーカイブの `dist/libbackscratcher_dns-linux-<arch>.so` を手動で転送 | `--remote-dns --remote-dns-library <絶対パス>` | 接続先の CPU に合うもの |
| 接続先でのビルド | `--remote-dns` のみ | 接続先に `cc` と glibc 開発用ヘッダー |

### スキルを使う場合

`deploy.sh` は、glibc の Linux 接続先に本体を配置するとき、対応するアダプターを同じディレクトリに `libbackscratcher_dns.so` として配置します。接続先で実際に `LD_PRELOAD` で読み込めるかを確認し、`dns adapter deployed: <絶対パス>` と表示します。スキルは、このパスを `--remote-dns-library` に指定した登録コマンドを示します。利用者がアダプターを用意する必要はありません。

```bash
backscratcher bridge --remote-dns -- \
  ssh -T target /tmp/backscratcher-1000/backscratcher --mcp --remote-dns \
    --remote-dns-library /tmp/backscratcher-1000/libbackscratcher_dns.so
```

### 手動で用意する場合

リリース アーカイブの `dist/` とスキル backscratcher-connect の `bin/` に、`libbackscratcher_dns-linux-amd64.so` と `libbackscratcher_dns-linux-arm64.so` があります。CI が AlmaLinux 8 (glibc 2.28) 上でビルドし、glibc 2.17 以前のシンボルだけを使うことを検査しています。接続先の CPU に合うものを転送し、絶対パスを `--remote-dns-library` に指定します。

ソースからビルドする場合は、接続先と同じ CPU アーキテクチャーかつ接続先以下のバージョンの glibc を持つ環境で `make dns-lib` を実行します。`--remote-dns-library` を省略すると、接続先の `cc` で同梱の C ソースからセッション開始時にアダプターを作成します。

アダプターにはバージョンの印 (シンボル `backscratcher_dns_adapter_v3`) があります。`--remote-dns-library` に指定したライブラリにこの印がない場合 (別のバージョンのソースから作成したものなど) は、読み込まず、アダプターなしで続行します。`--remote-dns-require` を指定した場合は、起動時にエラーで停止します。`backscratcher` 本体と同じリリース アーカイブのアダプターを使ってください。

### 有効時の動作

- `exec_run` と `job_start` では、セッション環境とクライアント経由プロキシの自動設定の後に `LD_PRELOAD`、`BACKSCRATCHER_DNS_LIBRARY`、`BACKSCRATCHER_DNS_SOCKET` (`--remote-dns-fallback` の指定時は `BACKSCRATCHER_DNS_FALLBACK=1` も) が自動設定されます。これらの変数は利用者の設定値を上書きしますが、既存の `LD_PRELOAD` は保持します。ポリシーの `--unset-env` と呼び出しの `env` による明示設定はその後に適用されます。
- `sys_get_info` の `remote_dns`、`remote_dns_library`、`remote_dns_socket`、`remote_dns_fallback` (`--remote-dns-fallback` 指定時のみ `true`) で設定を確認できます。アダプターを用意できなかった場合は、`remote_dns_adapter_error` (理由) と、何も中継されない場合の `remote_dns_inactive` (`true`) が加わります。
- アダプターとソケットはセッションごとの非公開一時ディレクトリに配置し、切断時に削除します。`--remote-dns-library` で指定した原本は削除しません。
- アダプターが動作する場合、`exec_run` と `job_start` の環境に `GODEBUG=netdns=cgo` も加えます。これにより、cgo を使ってビルドした Go プログラムの名前解決が `getaddrinfo` を通り、アダプターが中継します。環境変数 `GODEBUG` (セッション環境、呼び出しの `env`、起動したプロセスの環境) がすでにあれば末尾に `,netdns=cgo` を加え、すでに `netdns` を含む場合は利用者の指定を尊重して変更しません。`CGO_ENABLED=0` でビルドした Go プログラムには効果がありません ([Linux での名前解決の経路ごとの結果](#linux-での名前解決の経路ごとの結果))。
- `bridge` なしで `--remote-dns` 付きの接続先を起動すると、`bridge must enable --remote-dns` で停止します。
- アダプターを用意できない場合の動作は [アダプターが働かない Linux の接続先](#アダプターが働かない-linux-の接続先) を参照してください。

### 解決する名前の許可と拒否

`bridge` の `--remote-dns-allow-host` と `--remote-dns-deny-host` は、接続元で解決して接続先へ返す名前を制限します。どちらも `--remote-dns` が必要で、値はホスト名の glob または CIDR と任意のポート (`HOST[:PORT]`、`CIDR[:PORT]`) をカンマ区切りまたは複数指定で渡します。宛先は名前解決のため、`unix:` の規則は起動時に拒否します。

両方とも空のとき (既定) は、すべての名前とアドレスを返します。ループバック、プライベート アドレス、閉鎖網の固定 IP とその名前も通過します。

規則を指定した場合は、名前ごとに次の表のとおり扱います。拒否は許可より優先します。

Table: 規則の状態と返すアドレス

| 規則の状態 | 返すアドレス |
|---|---|
| 拒否のホスト名に一致する | 解決前に拒否する |
| 許可規則がない、または許可ホスト名に一致する | 拒否 CIDR に入るアドレスを除いた残り |
| 許可ホスト名に一致せず、許可規則に CIDR がある | 許可規則の CIDR に入り、拒否 CIDR に入らないアドレス |
| 許可ホスト名に一致せず、許可規則に CIDR がない | 解決前に拒否する |

解決で得た 1 つ以上のアドレスがすべて除かれた場合は、拒否します。

- ホスト名は、大文字と小文字、末尾の `.` を区別せずに比較します。
- ポートを付けない規則はすべての問い合わせに一致し、ポートを付けた規則はそのポートの glob が `53` に一致するときのみ一致します (`:53` は名前解決に一致し、`:80` は一致しません)。
- IPv4 射影の IPv6 アドレス (`::ffff:10.0.0.1` など) は射影を外してから比較します。
- 拒否した問い合わせに対して、アダプターと `--remote-dns-listen` への応答は `ERR NONAME` です。
- Linux のアダプターは `ERR NONAME` を `EAI_NONAME` として返します。`--remote-dns-fallback` を指定した場合は、接続元が名前を知らない場合と区別せず、拒否した名前も接続先の `getaddrinfo` で再解決します。
- `--remote-dns-listen` の DNS サーバーはフォールバックしません。片方のアドレス ファミリーだけの `ERR NONAME` には NODATA を返します。どのファミリーでもアドレスがない (`any` 問い合わせも `ERR NONAME`) ときは NXDOMAIN を返します。
- 拒否した問い合わせの記録は [dns_status (bridge)](#dns_status-bridge) を参照してください。
- 数値 IP、`localhost`、`AI_NUMERICHOST` は接続先の libc に委ねるため、これらの規則では制限しません。
- `--remote-dns` なしで指定すると、起動時に `--remote-dns-allow-host and --remote-dns-deny-host require --remote-dns` で停止します。

### 接続先の名前解決へのフォールバック

接続先の `/etc/hosts` や内部 DNS にだけある名前も解決する場合は、接続先に `--remote-dns-fallback` (値なし) を加えます。

```bash
backscratcher bridge --remote-dns -- \
  ssh -T target /tmp/backscratcher-1000/backscratcher --mcp --remote-dns --remote-dns-fallback \
    --remote-dns-library /tmp/backscratcher-1000/libbackscratcher_dns.so
```

- アダプターは、接続元が `ERR NONAME` と答えた場合のみ、接続先の本来の `getaddrinfo` を元の引数で呼び出してその結果を返します。ホスト規則による拒否も `ERR NONAME` となるため、フォールバック指定時は拒否した名前も接続先で解決します。
- 接続元の時間切れと中継の失敗ではフォールバックせず、`EAI_AGAIN` で失敗します。
- 接続元が解決した名前は、接続先の `/etc/hosts` に別のアドレスがあっても接続元の回答を使います。
- `--remote-dns` なしで指定した場合と、Linux 以外の接続先 (Windows など) で指定した場合は、起動時にエラーで停止します。
- `dns_status` と接続先の操作ログ `remote_dns_lookup` には、フォールバックの結果ではなく、中継した問い合わせの結果を記録します ([dns_status (bridge)](#dns_status-bridge))。

## アダプターが働かない Linux の接続先

アダプターを用意できない (`cc` や glibc ヘッダーがない、musl 環境など) か、`--remote-dns-library` の検査に通らない Linux の接続先では、起動を止めずにアダプターなしで続行します。理由は標準エラーと接続先の操作ログ (`remote_dns_adapter_unavailable`) に 1 回だけ記録し、`sys_get_info` の `remote_dns_adapter_error` と、`bridge` の `dns_status` の `notice` に出力します。

- `--remote-dns-listen` も指定していない場合は何も中継されません。標準エラー、`dns_status` の `notice`、`sys_get_info` の `remote_dns_inactive` (`true`) で動作していないことを示し、`exec_run` / `job_start` に remote-dns の環境変数 (`LD_PRELOAD`、`BACKSCRATCHER_DNS_*`、`GODEBUG`) を設定しません。
- `--remote-dns-listen` を指定した場合は、DNS サーバーだけで中継します。
- オプション `--remote-dns-require` (値なし、`--remote-dns` 必須) を指定すると、アダプターを用意できない場合に起動時にエラーで停止します。DNS サーバーや `/etc/resolv.conf` を使わずアダプターを必須とする運用で指定してください。
- アダプターを用意できない場合も、`bridge` 側に `--remote-dns` がなければ、`target requires remote DNS; start the bridge with --remote-dns` のエラーで接続に失敗します。
- musl 向けのアダプターは作成しません。

### DNS サーバー (--remote-dns-listen)

`--remote-dns-listen` は、Linux の接続先でもアダプターの有無によらず使えます。ループバックのアドレスだけで待ち受け、A と AAAA の問い合わせを接続元へ中継します (Windows と同じ実装です。応答の内容は [Windows の接続先](#windows-の接続先) の「回答の内容」を参照)。

アダプターが動作する接続先でも、アダプターとは独立して使えます。ポート 53 以外 (例: `127.0.0.1:5353`) でも待ち受けられ、通常ユーザーで動きます。この場合、OS の名前解決には使われないため、プログラムごとに問い合わせ先を指定します ([root でない場合の回避](#root-でない場合の回避))。

### /etc/resolv.conf の書き換え (--remote-dns-configure)

```bash
backscratcher bridge --remote-dns -- \
  ssh -T target sudo /tmp/backscratcher-0/backscratcher --mcp --remote-dns \
    --remote-dns-listen 127.0.0.1:53 --remote-dns-configure
```

Linux の接続先で `--remote-dns-configure` を使うには、実効ユーザーが root であり、`--remote-dns-listen` の待ち受けがポート 53 のループバック アドレスであることが条件です。満たさない場合は起動時にエラーで停止します。コンテナーでは通常 root で動くためそのまま利用できます。

- **書き換えの内容**: `/etc/resolv.conf` の中身を、`nameserver <待ち受けのアドレス>` と元のファイルの `search`、`domain`、`options` の行に書き換えます。元の `nameserver` の行は残しません。
- **置き換えずに書き換える理由**: コンテナーでは `/etc/resolv.conf` がバインド マウントされており rename による置き換えができないため、同じファイルの中身を書き換えます。シンボリック リンクの場合はリンク先のファイルを書き換えます。
- **元の中身の保存**: 書き換え前に、元の中身、プロセス ID、書き換え後の要約 (SHA-256) を `/run/backscratcher/resolv-<プロセス ID>.json` に保存します。`/run/backscratcher` を作れない場合は一時ディレクトリの `backscratcher-remote-dns/` を使います (所有者だけが書き込める非公開ディレクトリに限定)。
- **元へ戻す処理**: 切断時に、ファイルの要約が書き込んだ内容と一致することを確認してから元の中身へ戻します。DHCP クライアントや `resolvconf` などによって変更されていた場合は戻さずに、標準エラーと操作ログ (`remote_dns_note`) に記録します。
- **強制終了で残った変更**: 保存ファイルに記録したプロセス ID のプロセスがすでに終了している変更は、次回の `--remote-dns-configure` 起動時と `backscratcher remote-dns cleanup` (root で実行) で元へ戻します。Linux には見張りプロセスがないため、強制終了されると次の起動か `remote-dns cleanup` まで書き換えたままになり、残った `nameserver 127.0.0.1` に応答するものがないため名前解決が失敗します。
- **稼働中の別の `backscratcher` の変更**: 元へ戻さずに残します。`backscratcher remote-dns cleanup` は `state file <保存ファイル> is in use by backscratcher (pid N); left in place` を出力します。
- **確認**: 行った変更は `sys_get_info` の `remote_dns_configured` で確認できます。

> [!IMPORTANT]
> 書き換えている間は、接続先全体 (すべてのユーザーとサービス) の名前解決が接続元を通ります。`--remote-dns-configure` を指定する前に、次の点を利用者に示し、承諾を得てください。
>
> - `/etc/resolv.conf` を書き換えること
> - 接続先の `backscratcher` が強制終了されると、書き換えが次の起動か `remote-dns cleanup` まで残ること
> - 接続先のプログラムの名前の問い合わせが、接続元のネットワークに流れること
>
> エージェントは承諾なしにこのオプションを付けてはいけません。

### Linux での名前解決の経路ごとの結果

Table: Linux での名前解決の経路ごとの中継

| 経路 | アダプター (`LD_PRELOAD`) | `GODEBUG=netdns=cgo` | DNS サーバーと `/etc/resolv.conf` (root) |
|---|---|---|---|
| glibc の動的リンクのプログラム (`getaddrinfo`) | 中継する | 対象外 | 中継する |
| cgo を使って作った Go のプログラム | 中継する (`getaddrinfo` を通る) | 必要 (`exec_run` / `job_start` では自動で加える) | 中継する |
| `CGO_ENABLED=0` で作った Go のプログラム | 中継しない (自前のリゾルバー) | 効果がない | 中継する (`/etc/resolv.conf` を直接読む) |
| musl (Alpine など) のプログラム | 使えない (アダプターは glibc 用) | 対象外 | 中継する |
| 静的リンクのプログラム | 中継しない (`LD_PRELOAD` は効果がない) | 対象外 | `/etc/resolv.conf` を読む実装なら中継する |
| Node.js の `dns.lookup` | glibc 上では中継する | 対象外 | 中継する |
| Node.js の `dns.resolve*` | 中継しない (DNS サーバーへ直接問い合わせる) | 対象外 | 中継する (`/etc/resolv.conf` の `nameserver` を使う) |
| setuid のプログラム | 中継しない (`LD_PRELOAD` は無視される) | 対象外 | `/etc/resolv.conf` を読む実装なら中継する |

`getaddrinfo` を通る経路は、DNS サーバーへ向けた `/etc/resolv.conf` でも中継されますが、`/etc/hosts` の名前とキャッシュ (`nscd`、`systemd-resolved`) は `/etc/resolv.conf` より前に参照される場合があります。

### root でない場合の回避

`--remote-dns-configure` を使えない (root でない、ポート 53 を使えない) 場合は、`--remote-dns-listen 127.0.0.1:<ポート>` で DNS サーバーだけを動かし、プログラムごとに問い合わせ先を指定します。

- Node.js: `require("dns").setServers(["127.0.0.1:5353"])` の後の `dns.resolve*` と `dns.Resolver`。
- `dig`、`nslookup`: `dig @127.0.0.1 -p 5353 <名前>`、`nslookup -port=5353 <名前> 127.0.0.1`。
- Go: `net.Resolver{PreferGo: true, Dial: ...}` で `127.0.0.1:5353` へ接続する。

## Windows の接続先

Windows には `LD_PRELOAD` に相当するプロセスごとの名前解決の差し替え機構がありません。そのため、接続先の `backscratcher` がループバック アドレスで DNS サーバーを動かし、A と AAAA の問い合わせを既存の MCP 接続で接続元へ中継します。OS の名前解決 (DNS Client サービス) をこのサーバーへ向けるには、管理者が NRPT (Name Resolution Policy Table、名前空間ごとに問い合わせ先の DNS サーバーを決める Windows の仕組み) に規則を追加します。

```mermaid
flowchart LR
    Process["接続先のプロセス<br/>getaddrinfo / .NET / curl"] --> Client["Windows DNS Client<br/>NRPT 規則 '.' → 127.0.0.1"]
    Client --> Stub["backscratcher の DNS サーバー<br/>127.0.0.1:53 (UDP / TCP)"]
    Stub --> Channel["既存の MCP / SSH 接続<br/>DNS 専用チャネル"]
    Channel --> Resolver["接続元: Go 標準リゾルバー"]
```

Figure: Windows 接続先での名前解決の中継経路

### 手順 (自動設定)

両端に `--remote-dns` を指定し、接続先には待ち受けアドレスを `--remote-dns-listen` で、OS の設定の自動化を `--remote-dns-configure` で指定します。Windows の接続先で `--remote-dns-listen` を省略すると、起動時にエラーで停止します。

```bash
backscratcher bridge --remote-dns -- \
  ssh -T target C:/Users/alice/AppData/Local/Temp/backscratcher/backscratcher.exe \
    --mcp --remote-dns --remote-dns-listen 127.0.0.1:53 --remote-dns-configure
```

`--remote-dns-configure` は、起動時に次の設定を OS へ追加し、終了時に削除します。どちらの設定も揮発性でディスクには書き込まれず、永続するレジストリと永続ルート保存先は変更しません (NRPT 規則は再起動で消える揮発性レジストリ キー、ルートは ActiveStore に配置します)。

Table: `--remote-dns-configure` が行う設定

| 設定 | 内容 | 終了時 |
|---|---|---|
| NRPT 規則 | 名前空間 `.` (すべての名前) の問い合わせ先を待ち受けアドレスにする。`DnsPolicyConfig` の下に揮発性キーとして作成し、コメントは `backscratcher-remote-dns pid=<プロセス ID>`。`DnsPolicyConfig` キー自体がなければ、それも揮発性キーとして作成する | 削除する (作成した `DnsPolicyConfig` キーも空なら削除する) |
| ループバックのデフォルト ルート | IPv4 のデフォルト ルートがない場合だけ、ループバック インターフェイスを次ホップにしたルート (メトリック 9999) を ActiveStore に追加する。既存のデフォルト ルート (デフォルト ゲートウェイ) があれば追加しない | 追加した場合だけ削除する |

設定がいつまで残るかは、終了のしかたによって異なります。

Table: 終わり方と設定の扱い

| 終わり方 | 設定の扱い |
|---|---|
| 正常終了、接続元の切断 (接続元の bridge や ssh の強制終了を含む) | 終了時に削除する |
| 接続先の `backscratcher` の強制終了 | 見張りプロセス (下記) が終了の直後に片付ける。見張りプロセスを起動できなかった場合は、`backscratcher remote-dns cleanup`、次の `--remote-dns-configure` 起動時、または再起動で片付く。それまでは残り、残った規則の問い合わせ先に応答するものがないため、その間の名前解決はすぐ失敗する |
| 再起動、電源断 | 揮発性なので、すべて消える |

起動時には、コメントが `backscratcher-remote-dns` だけの規則 (手動手順で追加した規則) と、コメントのプロセス ID の `backscratcher` がすでに終了している規則を片付けます。空の揮発性の `DnsPolicyConfig` キーと、メトリック 9999 のループバックのデフォルト ルートも片付けます。稼働中の別セッションの規則があれば起動時にエラーで停止します。行った設定は `sys_get_info` の `remote_dns_configured` で確認できます。

> [!IMPORTANT]
> 揮発性であっても、設定がある間はマシン全体の名前解決に影響し、接続先のすべてのユーザーとサービスが対象になります。`--remote-dns-configure` を指定する前に、次の点を利用者に示し、承諾を得てください。手動設定の手順で変更する場合も同じです。
>
> - NRPT 規則と、必要な場合はループバックのデフォルト ルートを追加すること
> - 見張りプロセスを起動できない環境では、強制終了されると、設定が `backscratcher remote-dns cleanup`、次の起動、再起動のいずれかまで残ること
>
> エージェントは承諾なしにこのオプションを付けたり、手動設定のコマンドを実行したりしてはいけません。

`--remote-dns-configure` を使うには、接続ユーザーが管理者で、セッションが昇格済みである必要があります。Windows の OpenSSH は、公開鍵認証の管理者には昇格済みのトークンを渡します。昇格していない場合は起動時にエラーで停止します。

揮発性キーの下には永続キーを作れないため、backscratcher が `DnsPolicyConfig` キーを揮発性で作っている間は、管理者が `Add-DnsClientNrptRule` で永続規則を追加できません。

#### 強制終了からの回復

- **見張りプロセス**: 設定を追加した後、`backscratcher` は自身の実行ファイルを見張りプロセスとして起動します。見張りプロセスは `backscratcher` の終了を待ち、そのセッションの NRPT 規則が残っていれば削除し、空の揮発性 `DnsPolicyConfig` キーがあれば削除します。ループバックのデフォルト ルートを追加していた場合は、稼働中の別 `backscratcher` が規則を持っていなければルートも削除します。いずれかを削除したときは、名前解決キャッシュを消去します。正常終了で設定が削除済みなら何もしません。SSH セッションの標準入出力は引き継がず、操作ログにも記録しません。
- **見張りプロセスを起動できない場合**: `backscratcher` は子プロセスを自身の終了と同時に終わらせるため Job Object に入っており、見張りプロセスはそこから離脱して起動します。外側の Job Object (sshd が作るものなど) が離脱を許さない場合は、見張りプロセスなしで続行し、標準エラーに `remote DNS: the cleanup watcher could not leave the job object (<理由>); if backscratcher is killed, run "backscratcher remote-dns cleanup" as an administrator or restart Windows` を出力します。設定そのものは行います。
- **手動の片付け**: 昇格済みの管理者の PowerShell で次を実行します。停止済みの `backscratcher` の規則、空の揮発性 `DnsPolicyConfig` キー、(稼働中の `backscratcher` の規則がなければ) メトリック 9999 のループバックのデフォルト ルートを削除し、変更ごとに 1 行出力します。稼働中の規則は残して `rule <サブキー> is in use by backscratcher (pid N); left in place` を出力し、対象がなければ `nothing to clean up` を出力します。昇格していない場合は、終了コード 1 で終わります。

```powershell
backscratcher.exe remote-dns cleanup
```

### 手順 (手動設定)

`--remote-dns-configure` を使わない場合は、利用者の承諾を得たうえで管理者が設定します。`Add-DnsClientNrptRule` は永続規則を作るため、ここでは揮発性キーを直接作成します。

1. 自動設定と同じコマンドから `--remote-dns-configure` を除いて起動します。
2. 管理者権限の PowerShell で、揮発性の NRPT 規則を追加します。IPv4 のデフォルト ルートがない場合は、ループバックのデフォルト ルートも ActiveStore に追加します (`exec_run` からも実行可能)。

   ```powershell
   $base = 'SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig'
   $rw = [Microsoft.Win32.RegistryKeyPermissionCheck]::ReadWriteSubTree
   $vol = [Microsoft.Win32.RegistryOptions]::Volatile
   $hklm = [Microsoft.Win32.Registry]::LocalMachine
   $p = $hklm.OpenSubKey($base, $true)
   if (-not $p) { $p = $hklm.CreateSubKey($base, $rw, $vol); $p.SetValue('backscratcher-remote-dns', 'volatile parent') }
   $k = $p.CreateSubKey('{5f0c8b8e-6d1a-4c2e-9b7a-686f73747368}', $rw, $vol)
   $k.SetValue('Version', 2, 'DWord'); $k.SetValue('ConfigOptions', 8, 'DWord')
   $k.SetValue('GenericDNSServers', '127.0.0.1'); $k.SetValue('IPSECCARestriction', ''); $k.SetValue('DisplayName', '')
   $k.SetValue('Name', [string[]]@('.'), 'MultiString'); $k.SetValue('Comment', 'backscratcher-remote-dns')
   $k.Close(); $p.Close()
   $lo = (Get-NetIPAddress -AddressFamily IPv4 -IPAddress 127.0.0.1).InterfaceIndex
   if (-not (Get-NetRoute -AddressFamily IPv4 -DestinationPrefix 0.0.0.0/0 -ErrorAction SilentlyContinue)) {
     New-NetRoute -DestinationPrefix 0.0.0.0/0 -InterfaceIndex $lo -NextHop 0.0.0.0 -RouteMetric 9999 -PolicyStore ActiveStore | Out-Null
   }
   Clear-DnsClientCache
   ```

3. 使い終わったら、規則と追加したルートを削除します。

   ```powershell
   $base = 'SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig'
   $hklm = [Microsoft.Win32.Registry]::LocalMachine
   $p = $hklm.OpenSubKey($base, $true)
   if ($p) {
     $p.DeleteSubKey('{5f0c8b8e-6d1a-4c2e-9b7a-686f73747368}', $false)
     $made = $p.GetValue('backscratcher-remote-dns') -eq 'volatile parent'
     $empty = $p.SubKeyCount -eq 0
     $p.Close()
     if ($made -and $empty) { $hklm.DeleteSubKey($base) }
   }
   $lo = (Get-NetIPAddress -AddressFamily IPv4 -IPAddress 127.0.0.1).InterfaceIndex
   Get-NetRoute -AddressFamily IPv4 -DestinationPrefix 0.0.0.0/0 -InterfaceIndex $lo -ErrorAction SilentlyContinue |
     Where-Object RouteMetric -eq 9999 | Remove-NetRoute -Confirm:$false
   Clear-DnsClientCache
   ```

`--remote-dns-configure` を指定しない場合、`backscratcher` は OS の設定を変更しません。

### 名前解決の経路ごとの結果

Table: Windows での名前解決の経路

| 名前解決の経路 | DNS サーバーのみ | NRPT 規則あり |
|---|---|---|
| OS の名前解決 (`getaddrinfo`。.NET の `Dns`、Node.js の `dns.lookup`、`curl.exe`、`ping`、Go の `net`) | 失敗する | 成功する。ただし IPv4 のデフォルト ルートが必要 (下記) |
| `Resolve-DnsName` | 失敗する | 成功する (デフォルト ルートは不要) |
| DNS サーバーへ自分で問い合わせるプログラム (Node.js の `dns.resolve4`) | ネットワーク アダプターに DNS サーバーが設定されていなければ成功する (127.0.0.1 を既定の問い合わせ先にするため) | 成功する |

- **デフォルト ルート**: Windows の `getaddrinfo` は、IPv4 のデフォルト ルートがないと回答を受け取っても `The requested name is valid, but no data of the requested type was found` (WSANO_DATA) を返します。デフォルト ゲートウェイがある接続先ではルートの追加は不要で、NRPT 規則だけで足ります。ゲートウェイがない場合、追加するルートの次ホップはループバック インターフェイス、同じネットワーク (オンリンク)、転送を行わないホストのいずれでも条件を満たします。
- **追加したルートがある間の動作**: 外部への直接接続は、「ネットワークに到達できない」ですぐ失敗せず、約 21 秒待ってタイムアウトします。どの次ホップのルートでも、外部へは出られません。
- **回答の内容**: A と AAAA に答え、canonical name が問い合わせ名と異なる場合は CNAME を付けます (TTL は 30 秒)。その他の種別 (HTTPS、SVCB、PTR、MX など) には回答なし (NODATA) を返します。NXDOMAIN は、どのアドレス ファミリーでもアドレスがない名前に限って返します (IPv6 だけの名前を「存在しない」と OS にキャッシュさせないため)。
- **待ち受け**: ループバック アドレスだけを受け付けます。同じアドレスを別セッションが使っている場合は起動時に bind エラーで停止します。待ち受けは接続中のみで切断時に閉じ、`sys_get_info` の `remote_dns_listen` で確認できます。
- **アクセス制御**: Linux の非公開ソケットと異なり、接続先のすべてのユーザーとサービスが問い合わせできます。NRPT 規則もマシン全体に適用されます。
- **OS のサービスの問い合わせ**: NRPT 規則がある間は、Windows Defender、Windows Update、テレメトリなど OS サービスの名前解決も接続元へ中継されます (例: `wdcp.microsoft.com`、`ctldl.windowsupdate.com`、`self.events.data.microsoft.com`)。中継されるのは名前解決だけで通信そのものは接続先のネットワークに従いますが、利用者の承諾を得る際に接続先の OS の問い合わせが接続元のネットワークに流れることを伝えてください。
- **`nslookup`**: NRPT 規則を使わず、ネットワーク アダプターの DNS サーバーに直接問い合わせます。DNS サーバーが未設定の場合は、既定アドレス `fec0:0:0:ffff::1` へ問い合わせて失敗します。確認時は `nslookup <名前> 127.0.0.1` のように問い合わせ先を指定するか、`Resolve-DnsName` を使ってください。
- **ドットを含まない名前**: ドットを含まない単一ラベルの名前は、NRPT 規則があっても、OS の名前解決 (`ping` など) と既定の `Resolve-DnsName` では中継されません。Windows の DNS クライアントが、単一ラベルの名前を既定で DNS に問い合わせないためです。接続元だけで解決できる単一ラベルの名前は、`Resolve-DnsName -DnsOnly <名前>` か、末尾にドットを付けた `Resolve-DnsName <名前>.` で解決できます。`ping` は末尾にドットを付けても解決できません。ドットを含む名前は OS の名前解決でも中継されます。
- **切断後に規則が残った場合**: 問い合わせ先がないため、名前解決は待たずにすぐ失敗します。手動設定の手順 3 で削除するか、`--remote-dns-configure` で起動し直すか、再起動してください。
- **環境変数**: `exec_run` と `job_start` の環境変数は変更しません。OS 全体の設定で中継するため、code-server の拡張ホストのような子孫プロセスにも同じ経路が使われます。

## HTTP プロキシとの併用

名前解決は通信経路を作りません。外向き接続を持たない接続先で Web アクセスする場合は、[クライアント経由 HTTP プロキシ](client-proxy.md) も有効にします。

```bash
backscratcher bridge --remote-dns --proxy \
  --proxy-allow-host api.github.com:443 -- \
  ssh -T target /path/to/backscratcher --mcp --remote-dns --permit-proxy
```

code-server を使う場合は、このセッションの `job_start` で起動してください。すでに起動しているプロセスの環境は変わりません。追加の Python サービス、別の MCP セッション、リモート ポート転送は不要です。

DNS 問い合わせ自体には HTTP プロキシの許可・拒否リストを適用せず、名前の範囲は `--remote-dns-allow-host` と `--remote-dns-deny-host` で別に制限します (両方空のときは接続元から任意の名前を解決できます)。HTTP / HTTPS の通信先は引き続きプロキシの許可・拒否リストで制限されるため、名前解決に成功しても未許可宛先への通信は `403` になります。

## code-server の拡張・エージェント ホストへの適用

VS Code は拡張ホスト・エージェント ホストの起動時に `LD_PRELOAD` を除去します。そのため、code-server の親プロセスにアダプターを設定しても、画面内の Copilot Chat や同梱の Copilot SDK (`copilot-runtime`) には届きません。Linux 向け code-server スキルの `start.sh` には、明示的に選択する専用コピー モードを用意しています (通常起動では元の配布物を使用します)。

### 手順

1. 両端の `backscratcher` に `--remote-dns` を指定して起動します。Web アクセスを行う場合は、クライアント経由 HTTP プロキシと必要な宛先許可も指定します。
2. 接続先に code-server を導入します。導入済みで接続先の `<kit>/scripts/linux` が古い場合は、スキルの `scripts/linux` を転送して更新します。code-server 本体は導入済みの配布物をそのまま利用できます。
3. `job_start` で環境変数 `BACKSCRATCHER_CODE_SERVER_REMOTE_DNS: "1"` を指定して `start.sh` を起動します。`<kit>` は配置したキットの絶対パスです。

   ```json
   {
     "argv": ["bash", "<kit>/scripts/linux/start.sh"],
     "env": {
       "BACKSCRATCHER_CODE_SERVER_REMOTE_DNS": "1",
       "CODE_SERVER_WORKSPACE": "/absolute/path/to/workspace"
     }
   }
   ```

`start.sh` は通常のユーザー データを使います。既存インスタンスと並行して確認する場合は、専用コピーの `bin/code-server` を別ポート・別 `--user-data-dir`・別 `--session-socket` で直接起動し、同じ有効化環境変数を渡してください。実行中のユーザー データ ディレクトリは共有しないでください。

停止は該当ジョブの `job_stop` と転送の `forward_close` で行います。通常版へ戻す場合は、次回 `start.sh` 起動時に `BACKSCRATCHER_CODE_SERVER_REMOTE_DNS` を指定しないか `0` にします (既存プロセスの環境は変わりません)。専用コピーはセッション終了後も残り、通常の code-server アンインストールで一緒に削除されます。

### 専用コピーの仕組み

初回は元のインストールと並ぶ `code-server-4.144.0-remote-dns-v1` に独立したコピーを作成します。コピー用に約 800 MiB (100 MiB 単位で切り上げた概算値) の空き領域が必要です。パッチ作成前に空き容量を検査し、コピー後に JavaScript の構文検査に通ってから正式なディレクトリ名へ配置します。元の配布物や実行中セッションは書き換えません。再起動時はコピーを再作成せず、マニフェストと変更後ハッシュを検証し、変更を検出した場合は拒否して上書き修復しません。

対象は code-server 4.144.0 / VS Code 1.144.0 の公式 Linux amd64・arm64 配布物です。パッチ対象の 3 ファイルの SHA-256 と 4 箇所の置換対象文字列が一致する場合だけ適用します。未知のバージョンや変更済みファイル、二重適用は拒否します。

```mermaid
flowchart LR
    Env["子プロセスの環境を作成"] --> Sanitize["VS Code の既存除去処理"]
    Sanitize --> Restore["明示選択したモードのみ<br/>セッションの DNS アダプターを再設定"]
    Restore --> Fork["拡張ホスト / IPC 子プロセスを起動"]
    Fork --> Load["動的ローダーがアダプターを読み込む"]
```

Figure: 専用コピーでの DNS アダプター再設定の流れ

専用コピーの `lib/vscode/out/server-main.js`、`lib/vscode/out/vs/workbench/api/node/extensionHostProcess.js`、`lib/vscode/out/vs/platform/agentHost/node/agentHostMain.js` の子プロセス起動直前に処理を追加します。`NODE_OPTIONS` 等の除去は維持し、元の `LD_PRELOAD` 全体は復元しません。親から継承した `BACKSCRATCHER_DNS_LIBRARY` と `BACKSCRATCHER_DNS_SOCKET` を使い、同じセッションのアダプターだけを設定します。別セッションの値、所有者・権限が不適切な配置、シンボリック リンク、切断後のソケットは拒否します。

ブラウザー内の Web 拡張、独自 DNS API、拡張側が独自に除去する起動経路まではカバーしません。

## 診断

名前解決、環境変数の継承、HTTP プロキシの宛先許可を分けて確認します。

### dns_status (bridge)

`bridge` に `--remote-dns` を指定した場合だけ公開するツールです。接続先から届いた問い合わせの結果を、直近の 100 件まで返します。

- **入力**: `forward_status` と同じく `after_seq` と `max_events` (1〜100、既定 `20`。`0` は省略と同じ)。
- **出力**: `next_seq`、`truncated` と、次の表の項目。

Table: dns_status の出力

| 項目 | 内容 |
| --- | --- |
| `state` | `ready` または `disconnected` |
| `notice` | アダプターなしで動作している理由、または remote-dns が動作していない旨。それ以外は省略 |
| `allow_hosts` | `--remote-dns-allow-host` の規則。全許可時は省略 |
| `deny_hosts` | `--remote-dns-deny-host` の規則。未指定時は省略 |
| `active_connections` | チャネルの開いているストリーム数。HTTP プロキシとポート転送を含む |
| `events` | 問い合わせのイベント (下記) |

イベントは問い合わせごとに 1 件で、`seq`、`time`、`name`、`family` (`any`、`ipv4`、`ipv6`。形式不正で判別不能時は省略)、`result`、`reason`、`addresses` (解決したアドレス数。`resolved` のみ)、`duration_ms` を持ちます。解決したアドレス自体は記録しません。`--remote-dns-listen` の DNS サーバーは、A または AAAA の問い合わせが `ERR NONAME` になると `any` の問い合わせを追加で行うため、DNS の 1 つの問い合わせでイベントが 2 件になります。

Table: dns_status の result と reason

| `result` | `reason` | 意味 |
| --- | --- | --- |
| `resolved` | `resolved` | 解決した |
| `not_found` | `name not found` | 名前がない |
| `failed` | `lookup timeout` | 3 秒の時間切れ |
| `failed` | `lookup failed` | ほかの失敗 |
| `denied` | `connection limit reached` | チャネルのストリームの上限 (64) による `bridge` での拒否 |
| `denied` | `denied by host rules` | `--remote-dns-allow-host` または `--remote-dns-deny-host` による拒否。アドレスは記録しない。呼び出し元への応答は `ERR NONAME` |
| `denied` | `invalid request` | 形の違う問い合わせ |

- `dns_status` が記録するのは `bridge` 側で処理した結果です。接続先の `--remote-dns-fallback` で解決した名前も、接続元が名前を知らない場合は `not_found` として記録されます。
- 接続先の操作ログには、接続先が中継しようとした問い合わせをすべて `remote_dns_lookup` として記録します。チャネルのストリーム上限で `bridge` に届かなかったものも含みます。項目は `name`、`family`、`result`、`reason` です。
- 接続先が受け取るのは中継の応答だけのため、同じ問い合わせでも、2 つの記録の `result` と `reason` が次の表のとおり異なる場合があります。

Table: dns_status と remote_dns_lookup の記録の対応

| 事象 | `dns_status` の記録 | `remote_dns_lookup` の記録 |
| --- | --- | --- |
| 接続元に名前がない (応答は `ERR NONAME`) | `not_found`、`name not found` | `not_found`、`name not found` |
| ホスト規則による拒否 (応答は `ERR NONAME`) | `denied`、`denied by host rules` | `not_found`、`name not found` |
| 時間切れ | `failed`、`lookup timeout` | `failed`、`lookup failed` |
| 中継不能で `bridge` に届かない | 記録しない | `failed`、`lookup failed` |
| チャネルのストリームの上限による `bridge` での拒否 | `denied`、`connection limit reached` | `denied`、`connection limit reached` |
| チャネルのストリームの上限による接続先での拒否 | 記録しない | `denied`、`connection limit reached` |

Table: 診断の観点

| 症状・確認方法 | 判断 |
|---|---|
| `getaddrinfo` 系のエラー (`failed to lookup address information`、`ENOTFOUND`、`EAI_AGAIN`) | 名前解決の失敗。`dns_status` で問い合わせが `bridge` に届いたかと結果の `reason` を確認する。届いていなければ、`sys_get_info.remote_dns`、`remote_dns_adapter_error` と `remote_dns_inactive`、対象プロセスへの `LD_PRELOAD` の継承を確認する |
| HTTP `403`、`CONNECT tunnel failed, response 403` | プロキシの宛先拒否であり、DNS 障害ではない。`proxy_status` で拒否理由を確認する |
| `a transport-level failure (DNS, connection, or TLS handshake)` などの曖昧な表示 | この表示だけで DNS 障害と判断せず、`proxy_status` で実際の拒否理由を確認する |
| プロセスがアダプターを読み込んでいるか | 対象 PID の環境変数と `/proc/<pid>/maps` に `libbackscratcher_dns` があるかを確認する |
| フックまたは `--remote-dns-listen` の DNS サーバーを通った問い合わせ | 起動時に `BACKSCRATCHER_DNS_TRACE=1` を設定すると、ホスト名とアドレス ファミリー (DNS サーバーではレコードの種別) を標準エラーへ記録する (下記) |

`BACKSCRATCHER_DNS_TRACE=1` の記録は、次のように読んでください。

- アダプターの記録は、問い合わせを送る前に書きます。応答のない問い合わせや、失敗した問い合わせも記録に残ります。値が空の場合は記録しません。
- `--remote-dns-listen` の DNS サーバーは、`backscratcher` 自身の環境変数に従い、問い合わせごとに応答の内容を `remote DNS: <種別> <名前> -> <応答コード> answers=<件数> truncated=<真偽>` の形で記録します。値が空の場合は記録しません。
- フォールバックした問い合わせは、もう 1 行 `backscratcher-dns: fallback getaddrinfo <host> family=<n>` を記録します。
- code-server 専用コピー モードでは、`copilot-runtime` の記録が code-server の出力に `[CLI subprocess] backscratcher-dns: getaddrinfo <host> family=<n>` として現れます。エージェント ホストの中継分と合わせ、1 件につき 2 行です。
- 記録に時刻はないため、操作前後の差分で対応付けてください。

確認には同じ許可済み URL (例: `https://api.github.com/zen`) を使い、HTTP `403` と名前解決失敗を分けてください。

## 検証済みの範囲

表の「OL10 コンテナー」は、Oracle Linux 10.2 / x86_64 / glibc 2.39 の Podman コンテナー (`--network none`、外部へのルートなし) に SSH で接続した環境です。

Table: Linux の接続先での検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| 名前解決の中継 (IPv4/IPv6、canonical name、サービス名、数値 IP、localhost、NXDOMAIN、`AI_NUMERICHOST`、中継不能エラー、24 並列、子プロセス継承) | 検証済 | 自動テスト、OL10 コンテナー |
| `dns_status` と `remote_dns_lookup` (解決・名前なし・時間切れ・失敗・上限の文字列、アダプター ソケットと Windows DNS サーバーの両経路、`--remote-dns` なし `bridge` で `dns_status` 非公開) | 検証済 | 自動テスト (`internal/remotedns`、`internal/bridge`) |
| `--remote-dns-allow-host`・`--remote-dns-deny-host` (空時は無制限、拒否優先、ホスト名は解決前、CIDR は解決後、ポートなしは全一致・ポート付きは 53 のみ、`unix:` 拒否、`--remote-dns` 必須、`dns_status` の `allow_hosts`/`deny_hosts`/`denied`/`denied by host rules`、`ERR NONAME`、IPv4 射影の解除比較) | 検証済 | 自動テスト (`internal/remotedns`、`internal/bridge`) |
| `--remote-dns-fallback` (接続元に名前がない場合に `/etc/hosts` を解決、指定なしで `EAI_NONAME`、利用者設定の `BACKSCRATCHER_DNS_FALLBACK` で無効、時間切れで `EAI_AGAIN`、接続元で解決時は接続元の答え、トレース行) | 検証済 | 自動テスト。CI `dns-lib` ジョブ (amd64・arm64、AlmaLinux 8 (glibc 2.28) コンテナーと GitHub ランナーの glibc) |
| `--remote-dns-fallback` 起動オプション検査 (`--remote-dns` なし、Linux 以外のエラー) | 検証済 | 自動テスト (CI: `ubuntu-latest`、`windows-latest`、`macos-latest`) |
| 接続先内部 DNS のみの名前のフォールバック (接続元が名前なしのとき `/etc/resolv.conf` の `nameserver` で解決、指定なしで `EAI_NONAME`) | 検証済 | 自動テスト。CI `dns-lib` ジョブ (amd64・arm64、AlmaLinux 8 (glibc 2.28) コンテナー、テスト内 DNS サーバー) |
| `exec_run` と `job_start` のプロセスでの名前解決 | 検証済 | OL10 コンテナー |
| HTTP プロキシとの併用 (許可宛先への HTTPS 成功、未許可宛先の解決後 `403` 拒否) | 検証済 | OL10 コンテナー |
| 切断時の後片付け (一時ディレクトリと実行中ジョブの回収) | 検証済 | 自動テスト、OL10 コンテナー |
| 接続先でのビルド (同梱ソースのコンパイルと読み込み) | 検証済 | OL10 コンテナー |
| ビルド済みアダプター (amd64・arm64 とも glibc 2.28 と新しい glibc での読み込みとフック動作) | 検証済 | CI (AlmaLinux 8 コンテナーと GitHub ランナー) |
| `deploy.sh` によるアダプター配置 (配置、更新時の照合、読み込み確認、musl 除外、読込不能アダプターの削除) | 検証済 | Podman コンテナー (Oracle Linux 10、Oracle Linux 8、Alpine) |
| 不正なアダプターの拒否 (形式・アーキテクチャー・バージョン不一致、`backscratcher_dns_adapter_v2`) | 検証済 | 自動テスト |
| Copilot CLI (ターミナル) の内蔵 Web Fetch (remote-dns なしで失敗、ありで成功) | 検証済 | OL10 コンテナー、Copilot CLI 1.0.83 |
| Node.js (`dns.lookup()` 成功、`dns.resolve4()` の `ECONNREFUSED` 対象外挙動) | 検証済 | OL10 コンテナー |
| code-server 専用コピー モード (元ファイル保持、変更済み拒否、構文エラー後の後片付け、無効時の既存動作、2 セッション分離、危険な権限・リンク・期限切れソケットの拒否) | 検証済 | 自動テスト |
| 専用コピー モードの動作 (拡張ホスト・エージェント ホスト・同梱 `copilot-runtime` への読み込み、Chat 起動の Node 子プロセス名前解決、ターミナル Copilot CLI Web Fetch、画面内 Copilot Chat 応答) | 検証済 | OL10 コンテナー、code-server 4.144.0 |
| 画面内 Copilot Chat の Copilot ハーネス (Copilot SDK): 内蔵 `web_fetch` が `copilot-runtime` でフック経由名前解決しプロキシ経由で HTTPS 成功 (取得 1 回につきトレース 1 件増加) | 検証済 | OL10 コンテナー、code-server 4.144.0、Chrome for Testing 148 からの画面操作 |
| 画面内 Copilot Chat の Local ハーネス (拡張ホスト通信は HTTP プロキシ経由、フック問い合わせは未観測) | 検証済 | 同上 |
| 専用コピー モードの arm64 での動作 | 未検証 | アーカイブの検査のみ |
| SSH 経由の arm64 Linux 接続先での名前解決中継 (`getent ahosts` の解決と名前なし、`dns_status`) | 検証済 | CI (`skills` ジョブの `ssh-e2e.test.sh`、`ubuntu-24.04-arm` と `ubuntu-latest` の Docker Engine 上の Oracle Linux 10 コンテナーの sshd) |
| アダプター用意不可時の続行 (使えない `--remote-dns-library` での継続、`sys_get_info` の `remote_dns_adapter_error`・`remote_dns_inactive`、標準エラーと操作ログ記録、`dns_status` の `notice`、環境変数未設定、`--remote-dns-require` の起動時エラー、Linux 以外のエラー、musl 検出) | 検証済 | 自動テスト (`internal/remotedns`、`cmd/backscratcher`。CI: `ubuntu-latest`、`ubuntu-24.04-arm`、`windows-latest`、`macos-latest`) |
| `GODEBUG=netdns=cgo` 追加 (既存値への追記、セッション環境と呼び出し `env` の `netdns` 尊重、アダプターなしで非追加) | 検証済 | 自動テスト (`internal/remotedns`、`internal/tools`) |
| Linux での `--remote-dns-configure` と `remote-dns cleanup` (`/etc/resolv.conf` 相当一時ファイルの同一ファイル書き換え、シンボリック リンク先、`search`・`options` 保持、元内容の保存と復元、他所変更時の非復元、停止済み変更の片付けと稼働中変更の維持、非公開でない保存先の拒否、非 root とポート 53 以外のエラー) | 検証済 | 自動テスト (`internal/remotedns`。CI: `ubuntu-latest`、`ubuntu-24.04-arm`) |
| musl 接続先で `--remote-dns-listen 127.0.0.1:53`・`--remote-dns-configure` により `CGO_ENABLED=0` Go・Node.js `dns.resolve4`・busybox `nslookup` が接続元限定の名前を解決、`sys_get_info`/`dns_status` 表示、終了後の `/etc/resolv.conf` 復元 | 検証済 | `remote-dns-musl.test.sh`。Alpine `node:24-alpine` コンテナー (`--network none`、root)。CI `skills` ジョブ (`ubuntu-latest` amd64、`ubuntu-24.04-arm` arm64、Docker Engine、CI ログの `ok   remote-dns:` 行)、Podman 4.9.4 コンテナー (x86_64) |
| glibc 接続先での `--remote-dns-listen` と `--remote-dns-configure` による `/etc/resolv.conf` 経由中継 | 未検証 | なし (アダプター経由と musl 接続先のみ確認) |
| setuid プログラム | 未検証 | なし |
| CI にない Linux 配布物 (Debian、Ubuntu、Fedora、openSUSE など) での `--remote-dns-configure` | 未検証 | なし (CI は Oracle Linux 10、Debian 13、AlmaLinux 8、Alpine のコンテナーと GitHub ランナー) |
| systemd-resolved 管理の `/etc/resolv.conf` (スタブ リゾルバーへのシンボリック リンク)、NetworkManager や `resolvconf` の再生成環境 | 未検証 | なし |
| `/etc/nsswitch.conf` の `hosts` で `dns` より前の項目がある場合の優先順位、`nscd` キャッシュ | 未検証 | なし |

Windows の接続先は、Windows 11 Enterprise (ビルド 26300、amd64) の Hyper-V 仮想マシンで検証しました。ネットワークは Internal スイッチのみで、DNS サーバーもインターネットへの経路もありません。接続元は Windows 11 (ビルド 26300) の `bridge` で、OpenSSH_for_Windows 9.5p2 の `sshd` を経由します。

Table: Windows の接続先での検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| DNS サーバー応答 (UDP/TCP、CNAME、NXDOMAIN と NODATA の区別、他種別への NODATA、不正名・ループバック以外の拒否、接続前 SERVFAIL、切断時の解放) | 検証済 | 自動テスト (CI: `windows-latest` (Windows Server 2025)、`ubuntu-latest`、`ubuntu-24.04-arm` (arm64 Linux)) |
| `Resolve-DnsName -Server 127.0.0.1` (UDP/TCP、存在しない名前で `DNS name does not exist`) | 検証済 | Windows 11 仮想マシン |
| NRPT 規則による OS 名前解決 (規則とデフォルト ルートありで .NET、Node.js `dns.lookup`、`curl.exe`、`ping`、`net_check` 成功、なしで失敗・WSANO_DATA) | 検証済 | Windows 11 仮想マシン |
| Node.js `dns.resolve4` (NRPT 規則なしで成功) | 検証済 | 同上 (code-server 4.144.0 同梱 Node.js) |
| HTTP プロキシとの併用 (`curl.exe --ssl-revoke-best-effort` で許可宛先への HTTPS 成功) | 検証済 | 同上 |
| 異常時 (同一アドレスの 2 セッション目の起動時停止、残存規則時の即時失敗) | 検証済 | 同上 |
| デフォルト ルートの次ホップ (ループバック、オンリンク、転送しないホストのいずれでも `getaddrinfo` 成功・外部不通、直接接続は約 21 秒でタイムアウト) | 検証済 | 同上 |
| 設定の永続性 (再起動後に `Add-DnsClientNrptRule` 残存、揮発性キー・`DnsPolicyConfig`・ActiveStore ルート消滅、DNS Client は追加・削除直後から追従) | 検証済 | 同上 |
| `--remote-dns-configure` (揮発性規則とループバック デフォルト ルートの追加、各ツールの解決、終了時・接続元強制終了時の削除、接続先強制終了後の次回起動時削除と再起動消滅、`Add-DnsClientNrptRule` で手動で追加した永続規則 (コメントが `backscratcher-remote-dns` だけのもの) の片付け、既存デフォルト ルート時のスキップ) | 検証済 | 同上 |
| 手動設定手順 (揮発性の規則・ルート・作成 `DnsPolicyConfig` キーの追加と削除) | 検証済 | 同上 |
| 片付け処理 (停止済みプロセスの規則削除、稼働中規則の維持、他コメントの非干渉、空の揮発性キー削除、見張りプロセスによる自セッション規則のみの削除)、Job Object 離脱子プロセスの親終了検出、`remote-dns cleanup` の引数と Windows・Linux 以外のエラー | 検証済 | 自動テスト (`internal/remotedns`、`internal/proc`、`cmd/backscratcher`)。CI (GitHub Actions `windows-latest`。レジストリはテスト用 `HKCU` キー、実際の NRPT 規則・ルート・キャッシュ消去は差し替えて確認)。Windows・Linux 以外のエラーは `macos-latest` と `macos-26-intel` |
| 実際の NRPT 規則・ループバック デフォルト ルートでの強制終了後の見張りプロセスによる片付けと `remote-dns cleanup`、sshd の Job Object 下での離脱 | 未検証 | なし |
| 非管理者の接続ユーザー (Users、Power Users): DNS サーバー待ち受け・`Resolve-DnsName`・`dns.resolve4` は成功、`--remote-dns-configure` と手動手順は拒否・OS 設定不変 | 検証済 | 同上 (Administrators に属さない接続ユーザー) |
| code-server 統合ターミナルからの起動プロセス (`--remote-dns-configure` 併用で Node.js `dns.lookup` と .NET が接続元経由で解決) | 検証済 | 同上 (code-server 4.144.0、ブラウザー操作) |
| code-server サーバー プロセス (拡張機能の別バージョンのインストールで `open-vsx.org` を接続元経由で解決) | 検証済 | 同上 |
| code-server 拡張ホスト (GitLens 19.5.0 が起動時に接続元経由で解決、専用コピー モード不要) | 検証済 | 同上 |
| `nslookup` (問い合わせ先未指定で失敗、`127.0.0.1` 指定で成功) | 検証済 | 同上 |
| Copilot CLI・Copilot Chat (Windows 接続先での動作) | 検証済 | Windows 11 仮想マシン (デフォルト ゲートウェイあり)、backscratcher v20261208.1.0 (`--remote-dns-configure`)、code-server 4.144.0 の画面内 Copilot Chat、Copilot CLI 1.0.123 (Windows 版、SHA-256 を GitHub digest と照合) でサインイン・応答・`https://example.com` 取得が成功。キャッシュ消去後の名前解決中は NIC 上の DNS 通信 0 件 (`pktmon`)。Copilot CLI の Web Fetch はクライアント経由 HTTP プロキシを通過 |
| IPv6 のみの環境での名前解決 | 未検証 | なし |
| Windows Server 実機、arm64 実機 (SSH 経由の接続先) | 未検証 | なし |

## 制限

- Windows の接続先に固有の条件と制限は [Windows の接続先](#windows-の接続先) も参照してください。
- アダプターが中継するのは Linux / glibc 接続先の `getaddrinfo` のみです (接続元は backscratcher が対応する各 OS)。musl (Alpine など)、静的バイナリ、setuid で無視される `LD_PRELOAD`、独自 DNS 実装、`CGO_ENABLED=0` の Go プログラム、Node.js の `dns.resolve*`、`gethostbyname`、逆引きはアダプターの対象外で、musl 向けのアダプターは作成しません。
- アダプターの対象外の経路のうち、逆引き以外は DNS サーバーと `--remote-dns-configure` (root) で中継できます ([Linux での名前解決の経路ごとの結果](#linux-での名前解決の経路ごとの結果))。DNS サーバーが中継するのは A と AAAA だけのため、逆引きは中継できません。
- `--remote-dns-configure` (Linux) は `/etc/resolv.conf` の中身のみを書き換え、`/etc/hosts`、`/etc/nsswitch.conf`、`nscd` や `systemd-resolved` のキャッシュは変更しません。DHCP クライアント、NetworkManager、`resolvconf` などがファイルを書き換える環境では上書きされる場合があり、その際は終了時に元へ戻しません。
- `--remote-dns-configure` (Linux) は存在しない `/etc/resolv.conf` を作成せず、なければ起動時にエラーで停止します。元の `search`・`domain`・`options` 以外の行 (`sortlist` など) は書き換え中は使われません。
- `--remote-dns-configure` (Linux) では、強制終了後に変更が残ります ([`/etc/resolv.conf` の書き換え](#etcresolvconf-の書き換え---remote-dns-configure))。プロセス ID が別プロセスに再利用された場合は、開始時刻を比較して同じプロセスとみなされなければ片付けます。
- ブラウザー内の Web 拡張機能の名前解決は、接続先のプロセスではないため対象外です。
- `getaddrinfo` を通らない名前解決 (プログラムが自分で DNS サーバーへ問い合わせるもの) は、アダプターの対象外です。Copilot SDK の `web_fetch` 以外の内部処理と、拡張ホストの拡張機能が行う名前解決がどちらに当たるかは未確認です。
- 既定では、名前もアドレスも拒否しません。`--remote-dns-allow-host` と `--remote-dns-deny-host` の規則は、中継する名前解決のみに適用します ([解決する名前の許可と拒否](#解決する名前の許可と拒否))。
- `--remote-dns-fallback` を指定しない場合、接続先固有の hosts エントリと内部 DNS のみにある名前は解決できません。
- `--remote-dns-fallback` 指定時も、接続元のネットワークに同じ名前があれば接続元の答えが使われます。接続先の名前解決を使う条件は [接続先の名前解決へのフォールバック](#接続先の名前解決へのフォールバック) を参照してください。
- `--remote-dns-fallback` は Linux 接続先のアダプターのみが対象であり、Windows の接続先と `--remote-dns-listen` の DNS サーバーへの問い合わせには使えません。
- 接続元は Go 標準リゾルバーを使用するため、OS ごとの libc / NSS の全挙動を再現するものではありません (IPv4 / IPv6、canonical name、サービス名に対応しますが、完全な libc の代替ではありません)。
- 接続先で同時に処理する問い合わせは、アダプターのソケットと DNS サーバーの合計で 64 件までです。超過分は UDP では破棄し、TCP とアダプターのソケットでは接続を閉じます。拒否は接続先の操作ログに `remote_dns_limit` (`count` 付き。最初の 1 件は直ちに、以降は 1 分ごとと終了時にまとめて記録) として記録されます。
- チャネルの同時ストリームの上限は、ほかの機能との合計で 64 枠です。うち 8 枠は `remote-dns` 専用に予約されているため、非 DNS 上限の 56 枠がすべて使用中でも最低 8 並列の名前解決を行えます (空き共有枠を含め最大 64 並列)。
- 全体上限 64 に達したときの問い合わせは、接続先または `bridge` が拒否します。`bridge` が拒否した場合は、`bridge` の標準エラーに記録し、`dns_status` に `denied` と `connection limit reached` のイベントを出力します。接続先が拒否した場合は、接続先の操作ログだけに記録します ([dns_status (bridge)](#dns_status-bridge))。
- 問い合わせの処理時間は約 3 秒に制限します。時間切れと中継不能時は、`--remote-dns-fallback` の指定にかかわらず失敗します。
- キャッシュは保持しません。
- アダプターのソケットは、同じユーザーから利用できます。
