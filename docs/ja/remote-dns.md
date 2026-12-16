# 接続元を使う名前解決 (remote-dns)

> [!NOTE]
> この文書が正本です。英訳は [../en/remote-dns.md](../en/remote-dns.md) にあります。内容が一致しない場合は日本語版が優先されます。

Linux/glibc の接続先で `getaddrinfo` を呼ぶプロセスの名前解決を、既存の MCP 接続を通じて接続元に中継します。通常ユーザーで利用でき、`/etc/resolv.conf`、`/etc/hosts` やサービス設定の変更は不要です。初期状態では無効です。アダプターを用意できない Linux の接続先 (C コンパイラーがない、musl など) では、起動を止めずにアダプターなしで続け、DNS サーバーと `/etc/resolv.conf` の書き換えで中継できます ([アダプターが働かない Linux の接続先](#アダプターが働かない-linux-の接続先))。Windows の接続先では、接続先のループバックで動く DNS サーバーを経由して中継します。こちらは OS の名前解決の設定変更 (管理者権限) が必要です ([Windows の接続先](#windows-の接続先))。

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

| ユース ケース | 使う機能 |
|---|---|
| 接続先に DNS がなく、プログラムが接続前に自分で名前解決する (例: Copilot CLI 内蔵の Web Fetch が `failed to lookup address information` で失敗する) | remote-dns |
| DNS も外向き通信もない接続先から Web にアクセスする | remote-dns と [クライアント経由 HTTP プロキシ](client-proxy.md) |
| code-server の拡張ホスト・エージェント ホスト (画面内の Copilot Chat など) でも接続元の名前解決を使う | 上記に加えて [code-server の専用コピー モード](#code-server-の拡張エージェント-ホストへの適用) |

Table: ユース ケース

HTTP プロキシに対応したプログラム (curl など) は、宛先のホスト名をプロキシに渡し、接続元側で名前解決されます。そのため、プロキシ経由の通信だけなら remote-dns は不要です。

## 有効化

クライアント側 (`bridge`) と接続先の両方で `--remote-dns` を指定します。接続先には名前解決用のアダプター (共有ライブラリ) が必要です。

| アダプターの用意 | 接続先の指定 | 条件 |
|---|---|---|
| スキル backscratcher-connect の `deploy.sh` が配置したもの (推奨) | `--remote-dns --remote-dns-library <表示されたパス>` | スキルの `bin/` にアダプターがあること (リリース アーカイブに同梱) |
| リリース アーカイブの `dist/libbackscratcher_dns-linux-<arch>.so` を手動で転送 | `--remote-dns --remote-dns-library <絶対パス>` | 接続先の CPU に合うもの |
| 接続先でのビルド | `--remote-dns` のみ | 接続先に `cc` と glibc 開発用ヘッダー |

Table: アダプターの用意

### スキルを使う場合

`deploy.sh` は、glibc の Linux 接続先に本体を配置するとき、対応するアダプターを同じディレクトリに `libbackscratcher_dns.so` として配置します。接続先で実際に `LD_PRELOAD` で読み込めるかを確認し、`dns adapter deployed: <絶対パス>` と表示します。スキルは、このパスを `--remote-dns-library` に指定した登録コマンドを示します。利用者がアダプターを用意する必要はありません。

```bash
backscratcher bridge --remote-dns -- \
  ssh -T target /tmp/backscratcher-1000/backscratcher --mcp --remote-dns \
    --remote-dns-library /tmp/backscratcher-1000/libbackscratcher_dns.so
```

### 手動で用意する場合

リリース アーカイブの `dist/` とスキル backscratcher-connect の `bin/` に、`libbackscratcher_dns-linux-amd64.so` と `libbackscratcher_dns-linux-arm64.so` があります。CI が AlmaLinux 8 (glibc 2.28) 上でビルドし、glibc 2.17 以前のシンボルだけを使うことを検査しています。接続先の CPU に合うものを転送し、絶対パスを `--remote-dns-library` に指定します。

ソースからビルドする場合は、接続先と同じ CPU アーキテクチャーかつ接続先以下のバージョンの glibc を持つ環境で `make dns-lib` を実行します。

`--remote-dns-library` を省略すると、接続先の `cc` で同梱の C ソースからセッション開始時にアダプターを作成します。

アダプターには版の印 (シンボル `backscratcher_dns_adapter_v2`) があります。`--remote-dns-library` に指定したライブラリにこの印がない場合 (別の版のソースから作ったものなど) は、読み込まずに起動時にエラーで停止します。`backscratcher` 本体と同じリリース アーカイブのアダプターを使ってください。

### 有効時の動作

- `exec_run` / `job_start` では、セッション環境とクライアント経由プロキシの自動設定の後に `LD_PRELOAD`、`BACKSCRATCHER_DNS_LIBRARY`、`BACKSCRATCHER_DNS_SOCKET` (`--remote-dns-fallback` の指定時は `BACKSCRATCHER_DNS_FALLBACK=1` も) が自動設定されます。これらの変数は、利用者が設定した値を上書きします。既存の `LD_PRELOAD` は保持します。ポリシーの `--unset-env` と、呼び出しの `env` による明示設定はその後に適用されます。
- `sys_get_info` の `remote_dns`、`remote_dns_library`、`remote_dns_socket`、`remote_dns_fallback` (`--remote-dns-fallback` の指定時だけ `true` として出力) で設定を確認できます。アダプターを用意できなかった場合は、`remote_dns_adapter_error` (理由) と、何も中継されない場合の `remote_dns_inactive` (`true`) が加わります。
- アダプターとソケットはセッションごとの非公開一時ディレクトリに置き、切断時に削除します。`--remote-dns-library` で指定した原本は削除しません。
- アダプターが働く場合、`exec_run` / `job_start` の環境に `GODEBUG=netdns=cgo` も加えます。cgo を使って作った Go のプログラムの名前解決が `getaddrinfo` を通り、アダプターが中継します。環境変数 `GODEBUG` (セッション環境、呼び出しの `env`、起動したプロセスの環境) がすでにあれば、末尾に `,netdns=cgo` を加えます。`GODEBUG` にすでに `netdns` がある場合は、利用者の指定を尊重して何も加えません。`CGO_ENABLED=0` で作った Go のプログラムには効きません ([名前解決の経路ごとの結果](#linux-での名前解決の経路ごとの結果))。
- bridge なしで `--remote-dns` 付きの接続先を起動すると、`bridge must enable --remote-dns` で停止します。
- アダプターを用意できない場合の動作は、[アダプターが働かない Linux の接続先](#アダプターが働かない-linux-の接続先) を参照してください。

### 解決する名前の許可と拒否

`bridge` の `--remote-dns-allow-host` と `--remote-dns-deny-host` は、接続元で解決して接続先へ返す名前を制限します。どちらも `--remote-dns` が必要です。値はホスト名の glob または CIDR と任意のポート (`HOST[:PORT]`、`CIDR[:PORT]`) で、カンマ区切りと複数指定ができます。宛先は名前解決のため、`unix:` の規則は起動時に拒否します。両方とも空のとき (既定) は、すべての名前とアドレスを返します。ループバック、プライベート アドレス、閉鎖網の固定 IP と、その名前も通ります。拒否は許可より優先します。

- ホスト名は、大文字と小文字、末尾の `.` を区別せずに比較します。
- ポートを付けない規則は、すべての問い合わせに一致します。ポートを付けた規則は、そのポートの glob が `53` に一致するときだけ一致します。`:53` は拒否または許可に使い、`:80` は名前解決には一致しません。
- 拒否のホスト名に一致した名前は、解決する前に拒否します。許可の規則に CIDR がなく、どの許可のホスト名にも一致しない名前も、解決する前に拒否します。
- 許可の規則がないか、許可のホスト名に一致した名前は、解決したあと、拒否の CIDR に入るアドレスを除いた残りを返します。許可のホスト名に一致せず、許可の規則に CIDR がある名前は、その CIDR に入り、拒否の CIDR に入らないアドレスだけを残します。使えるアドレスが残ればそのアドレスを返し、使えるアドレスが 1 つでもあり、すべて除かれたときは拒否します。
- IPv4 射影の IPv6 アドレス (`::ffff:10.0.0.1` など) は射影を外してから比較します。
- 拒否した問い合わせの、アダプターと `--remote-dns-listen` への応答は `ERR NONAME` です。Linux のアダプターは、これを `EAI_NONAME` として返します。`--remote-dns-fallback` を指定していると、アダプターはこの応答と、接続元が名前を知らない場合の応答を区別せず、接続先の `getaddrinfo` で引き直します。`--remote-dns-listen` の DNS サーバーはフォールバックせず、一方のアドレス ファミリーだけの `ERR NONAME` は NODATA、どのファミリーでもアドレスがない (`any` の問い合わせも `ERR NONAME`) ときは NXDOMAIN を返します。
- `dns_status` は、この拒否を `result` が `denied`、`reason` が `denied by host rules` として記録し、アドレスは出しません。接続先の `remote_dns_lookup` は `ERR NONAME` を `not_found` と `name not found` として記録します。
- 数値 IP、`localhost`、`AI_NUMERICHOST` は接続先の libc に委ねるため、この規則では制限しません。
- `--remote-dns` なしで指定すると、起動時に `--remote-dns-allow-host and --remote-dns-deny-host require --remote-dns` で停止します。

### 接続先の名前解決へのフォールバック

接続先の `/etc/hosts` や接続先の内部の DNS にだけある名前も引く場合は、接続先に `--remote-dns-fallback` (値なし) を加えます。

```bash
backscratcher bridge --remote-dns -- \
  ssh -T target /tmp/backscratcher-1000/backscratcher --mcp --remote-dns --remote-dns-fallback \
    --remote-dns-library /tmp/backscratcher-1000/libbackscratcher_dns.so
```

- アダプターは、接続元が `ERR NONAME` と答えた場合だけ、接続先の本来の `getaddrinfo` を元の引数で呼び、その結果を返します。ホスト規則による拒否も `ERR NONAME` なので、フォールバックを指定していると、拒否した名前を接続先で解決します。
- 接続元の時間切れと中継の失敗は、フォールバックせずに `EAI_AGAIN` で失敗します。
- 接続元が解決した名前は、接続先の `/etc/hosts` に別のアドレスがあっても、接続元の答えを使います。
- `--remote-dns` なしで指定した場合と、Linux 以外の接続先 (Windows など) で指定した場合は、起動時にエラーで停止します。
- `dns_status` と接続先の操作ログ `remote_dns_lookup` には、中継した問い合わせの結果を記録します。接続元が名前を知らないためフォールバックで解決した名前は、どちらも `not_found` として出ます。ホスト規則で拒否した名前は、`dns_status` では `denied` です。

## アダプターが働かない Linux の接続先

アダプターを作れない (`cc` や glibc のヘッダーがない、musl の環境など) か、`--remote-dns-library` の検査に通らない Linux の接続先では、起動を止めずにアダプターなしで続けます。理由は、標準エラーと接続先の操作ログ (`remote_dns_adapter_unavailable`) に 1 回だけ記録し、`sys_get_info` の `remote_dns_adapter_error` と、`bridge` の `dns_status` の `notice` に出します。

- `--remote-dns-listen` も指定していない場合は、何も中継されません。標準エラー、`dns_status` の `notice`、`sys_get_info` の `remote_dns_inactive` (`true`) で、remote-dns が働いていないことを示し、`exec_run` / `job_start` に remote-dns の環境変数 (`LD_PRELOAD`、`BACKSCRATCHER_DNS_*`、`GODEBUG`) を設定しません。
- `--remote-dns-listen` を指定した場合は、DNS サーバーだけで中継します。
- 新しいオプション `--remote-dns-require` (値を取りません。`--remote-dns` が必要) を指定すると、アダプターを用意できない場合に、従来どおり起動時にエラーで停止します。アダプターが必須の運用 (DNS サーバーや `/etc/resolv.conf` を使わない) で指定してください。
- `bridge` 側の `--remote-dns` の検査 (`bridge must enable --remote-dns`) は変わりません。musl 向けのアダプターは作りません。

### DNS サーバー (`--remote-dns-listen`)

`--remote-dns-listen` は、Linux の接続先でもアダプターの有無によらず使えます。ループバックのアドレスだけで待ち受け、A と AAAA の問い合わせを接続元へ中継します (Windows と同じ実装です。応答の内容は [Windows の接続先](#windows-の接続先) の「回答の内容」を参照)。アダプターが働く接続先でも、アダプターとは独立に使えます。ポート 53 以外 (例: `127.0.0.1:5353`) でも待ち受けられ、通常ユーザーで動きます。この場合 OS の名前解決は向かないため、プログラムごとに問い合わせ先を指定します ([root でない場合の回避](#root-でない場合の回避))。

### `/etc/resolv.conf` の書き換え (`--remote-dns-configure`)

```bash
backscratcher bridge --remote-dns -- \
  ssh -T target sudo /tmp/backscratcher-0/backscratcher --mcp --remote-dns \
    --remote-dns-listen 127.0.0.1:53 --remote-dns-configure
```

Linux の接続先で `--remote-dns-configure` を使う条件は、実効ユーザーが root であることと、`--remote-dns-listen` の待ち受けがポート 53 のループバックのアドレスであることです。満たさない場合は、起動時にエラーで停止します。コンテナーでは、通常 root で動くためそのまま使えます。

- **書き換えの内容**: `/etc/resolv.conf` の中身を、`nameserver <待ち受けのアドレス>` と、元のファイルの `search`、`domain`、`options` の行に書き換えます。元の `nameserver` の行は残しません。
- **置き換えずに書き換える理由**: ファイルを別のファイルで置き換える (rename する) のではなく、同じファイルの中身を書き換えます。コンテナーでは `/etc/resolv.conf` がバインド マウントされており、置き換えができないためです。`/etc/resolv.conf` がシンボリック リンクの場合は、リンク先のファイルを書き換えます。
- **元の中身の保存**: 書き換える前に、元の中身と、プロセス ID、書き換えた後の中身の要約 (SHA-256) を `/run/backscratcher/resolv-<プロセス ID>.json` に保存します。`/run/backscratcher` を作れない場合は、一時ディレクトリの `backscratcher-remote-dns/` に保存します。ディレクトリは所有者だけが書き込める非公開のものに限り、他のユーザーが書き込めるディレクトリは使いません。
- **元へ戻す処理**: 切断時に元の中身へ戻します。戻す前にファイルが自分の書いた中身 (要約が一致) のままかを確かめ、ほかから (DHCP クライアントや `resolvconf` など) 変えられていれば戻さずに、標準エラーと操作ログ (`remote_dns_note`) に記録します。
- **強制終了で残った変更**: 保存したプロセスが動いていない変更は、次に `--remote-dns-configure` で起動したときと、`backscratcher remote-dns cleanup` (root で実行) で戻します。Linux では見張りのプロセスは置きません。そのため、強制終了されると、次の起動か `remote-dns cleanup` まで書き換えたままです。残った `nameserver 127.0.0.1` に応答するものはないため、その間の名前解決は失敗します。動いている別の `backscratcher` の変更は、残して `rule <保存ファイル> is in use by backscratcher (pid N); left in place` を出します。
- **確認**: 行った変更は、`sys_get_info` の `remote_dns_configured` で確認できます。

> [!IMPORTANT]
> 書き換えている間は、接続先全体 (すべてのユーザーとサービス) の名前解決が接続元を通ります。`--remote-dns-configure` を指定する前に、変更内容 (`/etc/resolv.conf` の書き換え、接続先の `backscratcher` が強制終了されると次の起動か `remote-dns cleanup` まで残ること、接続先のプログラムの名前の問い合わせが接続元のネットワークに流れること) を利用者に示し、承諾を得てください。エージェントは承諾なしにこのオプションを付けてはいけません。

### Linux での名前解決の経路ごとの結果

| 経路 | アダプター (`LD_PRELOAD`) | `GODEBUG=netdns=cgo` | DNS サーバーと `/etc/resolv.conf` (root) |
|---|---|---|---|
| glibc の動的リンクのプログラム (`getaddrinfo`) | 中継する | 対象外 | 中継する |
| cgo を使って作った Go のプログラム | 中継する (`getaddrinfo` を通る) | 必要 (`exec_run` / `job_start` では自動で加える) | 中継する |
| `CGO_ENABLED=0` で作った Go のプログラム | 中継しない (自前のリゾルバー) | 効かない | 中継する (`/etc/resolv.conf` を直接読む) |
| musl (Alpine など) のプログラム | 使えない (アダプターは glibc 用) | 対象外 | 中継する |
| 静的リンクのプログラム | 中継しない (`LD_PRELOAD` は効かない) | 対象外 | `/etc/resolv.conf` を読む実装なら中継する |
| Node.js の `dns.lookup` | glibc 上では中継する | 対象外 | 中継する |
| Node.js の `dns.resolve*` | 中継しない (DNS サーバーへ直接問い合わせる) | 対象外 | 中継する (`/etc/resolv.conf` の `nameserver` を使う) |
| setuid のプログラム | 中継しない (`LD_PRELOAD` は無視される) | 対象外 | `/etc/resolv.conf` を読む実装なら中継する |

Table: Linux での名前解決の経路ごとの中継

`getaddrinfo` を通る経路は、DNS サーバーへ向けた `/etc/resolv.conf` でも中継されますが、`/etc/hosts` の名前とキャッシュ (`nscd`、`systemd-resolved`) は、`/etc/resolv.conf` より前に参照される場合があります。

### root でない場合の回避

`--remote-dns-configure` を使えない (root でない、ポート 53 を使えない) 場合は、`--remote-dns-listen 127.0.0.1:<ポート>` で DNS サーバーだけを動かし、プログラムごとに問い合わせ先を指定します。

- Node.js: `require("dns").setServers(["127.0.0.1:5353"])` の後の `dns.resolve*` と `dns.Resolver`。
- `dig`、`nslookup`: `dig @127.0.0.1 -p 5353 <名前>`、`nslookup -port=5353 <名前> 127.0.0.1`。
- Go: `net.Resolver{PreferGo: true, Dial: ...}` で `127.0.0.1:5353` へ接続する。

## Windows の接続先

Windows には `LD_PRELOAD` に当たる、プロセスごとに名前解決を差し替える仕組みがありません。そこで、接続先の `backscratcher` がループバック アドレスで DNS サーバーを動かし、A と AAAA の問い合わせを既存の MCP 接続で接続元へ中継します。OS の名前解決 (DNS Client サービス) をこのサーバーへ向けるには、管理者が NRPT (Name Resolution Policy Table、名前空間ごとに問い合わせ先の DNS サーバーを決める Windows の仕組み) に規則を追加します。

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

`--remote-dns-configure` は、起動時に次の設定を OS へ追加 (注入) し、終了時に削除 (除去) します。設定はどちらも揮発性で、ディスクには書き込みません。NRPT 規則は揮発性のレジストリ キー (メモリ上だけに置かれ、再起動で消えるキー) に、ルートは ActiveStore (再起動で消える領域) に置きます。永続するレジストリと永続するルートの保存先は変更しません。

| 設定 | 内容 | 終了時 |
|---|---|---|
| NRPT 規則 | 名前空間 `.` (すべての名前) の問い合わせ先を待ち受けアドレスにする。`DnsPolicyConfig` の下に揮発性キーとして作り、コメントは `backscratcher-remote-dns pid=<プロセス ID>`。`DnsPolicyConfig` キー自体がなければ、それも揮発性キーとして作る | 削除する (作った `DnsPolicyConfig` キーも、空なら削除する) |
| ループバックのデフォルト ルート | IPv4 のデフォルト ルートがない場合だけ、ループバック インターフェイスを次ホップにしたルート (メトリック 9999) を ActiveStore に追加する。既存のデフォルト ルート (デフォルト ゲートウェイ) があれば追加しない | 追加した場合だけ削除する |

Table: `--remote-dns-configure` が行う設定

設定がいつまで残るかは、終わり方によって変わります。

| 終わり方 | 設定の扱い |
|---|---|
| 正常終了、接続元の切断 (接続元の bridge や ssh の強制終了を含む) | 終了時に削除する |
| 接続先の `backscratcher` の強制終了 | 見張りのプロセス (下記) が、終了の直後に片付ける。見張りのプロセスを起動できなかった場合は、`backscratcher remote-dns cleanup`、次に `--remote-dns-configure` で起動したとき、または再起動で片付く。それまでは残り、残った規則の問い合わせ先には応答するものがないため、その間の名前解決はすぐ失敗する |
| 再起動、電源断 | 揮発性なので、すべて消える |

Table: 終わり方と設定の扱い

起動時に片付ける対象は、コメントが `backscratcher-remote-dns` (手動手順の規則を含む) か、動いていないプロセスの ID を持つ規則です。空の揮発性の `DnsPolicyConfig` キーと、メトリック 9999 のループバックのデフォルト ルートも片付けます。動いている別のセッションの規則があれば、起動時にエラーで停止します。行った設定は、`sys_get_info` の `remote_dns_configured` で確認できます。

> [!IMPORTANT]
> 揮発性であっても、設定がある間はマシン全体の名前解決に影響し、接続先のすべてのユーザーとサービスが対象になります。`--remote-dns-configure` を指定する前に、変更内容 (NRPT 規則、必要な場合のループバックのデフォルト ルート、接続先の `backscratcher` が強制終了されると次の起動か再起動まで残ること) を利用者に示し、承諾を得てください。見張りのプロセスを起動できない環境では、強制終了されると、`backscratcher remote-dns cleanup` か次の起動か再起動まで残ることも伝えてください。手動設定の手順で変更する場合も同じです。エージェントは承諾なしにこのオプションを付けたり、手動設定のコマンドを実行したりしてはいけません。

接続ユーザーが管理者で、昇格済みのセッションである必要があります。Windows の OpenSSH は、公開鍵認証の管理者には昇格済みのトークンを渡します。昇格していない場合は、起動時にエラーで停止します。

揮発性のキーの下には、永続するキーを作れません。そのため、backscratcher が `DnsPolicyConfig` キーを揮発性で作っている間は、管理者が `Add-DnsClientNrptRule` で永続する規則を追加できません。

#### 強制終了からの回復

- **見張りのプロセス**: 設定を追加した後、`backscratcher` は自身の実行ファイルを見張りのプロセスとして起動します。見張りのプロセスは `backscratcher` の終了を待ち、終了後にそのセッションの NRPT 規則が残っていれば削除します。ループバックのデフォルト ルートを追加していた場合は、動いている別の `backscratcher` が規則を持っていなければ、そのルートも削除します。空の揮発性の `DnsPolicyConfig` キーも削除し、名前解決のキャッシュを消去します。正常終了で設定が消えていれば、何もせずに終わります。見張りのプロセスは SSH のセッションの標準入出力を引き継がず、操作ログにも記録しません。
- **見張りのプロセスを起動できない場合**: `backscratcher` は、自身の子プロセスを自身の終了と一緒に終わらせるため、Job Object に入っています。見張りのプロセスはそこから離脱して起動します。外側の Job Object (sshd が作るものなど) が離脱を許さない場合は、見張りのプロセスを置かずに続行し、標準エラーに `remote DNS: the cleanup watcher could not leave the job object (<理由>); if backscratcher is killed, run "backscratcher remote-dns cleanup" as an administrator or restart Windows` を出します。設定そのものは行います。
- **手動の片付け**: 昇格済みの管理者の PowerShell で次を実行します。動いていない `backscratcher` の規則、空の揮発性の `DnsPolicyConfig` キー、(動いている `backscratcher` の規則がなければ) メトリック 9999 のループバックのデフォルト ルートを削除し、変更ごとに 1 行を出します。動いている `backscratcher` の規則は残し、`rule <サブキー> is in use by backscratcher (pid N); left in place` を出します。何もなければ `nothing to clean up` を出します。昇格していない場合と Windows 以外では、終了コード 1 で終わります。

```powershell
backscratcher.exe remote-dns cleanup
```

### 手順 (手動設定)

`--remote-dns-configure` を使わない場合は、利用者の承諾を得たうえで、管理者が設定します。`Add-DnsClientNrptRule` は永続する規則を作るため、ここでは揮発性のキーを直接作ります。

1. 自動設定と同じコマンドから `--remote-dns-configure` を除いて起動します。
2. 管理者権限の PowerShell で、揮発性の NRPT 規則を追加します。IPv4 のデフォルト ルートがない場合は、ループバックのデフォルト ルートも ActiveStore に追加します。`exec_run` からも実行できます。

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

`--remote-dns-configure` を指定しない場合、`backscratcher` は OS の設定を変えません。

### 名前解決の経路ごとの結果

| 名前解決の経路 | DNS サーバーのみ | NRPT 規則あり |
|---|---|---|
| OS の名前解決 (`getaddrinfo`。.NET の `Dns`、Node.js の `dns.lookup`、`curl.exe`、`ping`、Go の `net`) | 失敗する | 成功する。ただし IPv4 のデフォルト ルートが必要 (下記) |
| `Resolve-DnsName` | 失敗する | 成功する (デフォルト ルートは不要) |
| DNS サーバーへ自分で問い合わせるプログラム (Node.js の `dns.resolve4`) | ネットワーク アダプターに DNS サーバーが設定されていなければ成功する (127.0.0.1 を既定の問い合わせ先にするため) | 成功する |

Table: Windows での名前解決の経路

- **デフォルト ルート**: Windows の `getaddrinfo` は、IPv4 のデフォルト ルートがないと、回答を受け取っても `The requested name is valid, but no data of the requested type was found` (WSANO_DATA) を返します。デフォルト ゲートウェイがある接続先では、ルートの追加は不要で、NRPT 規則だけで足ります。ゲートウェイがない場合、追加するルートの次ホップはどこでもよく、ループバック インターフェイス、同じネットワーク (オンリンク)、転送を行わないホストのどれでも条件を満たします。ルートがある間は、外部への直接の接続が「ネットワークに到達できない」ですぐ失敗せず、約 21 秒待ってタイムアウトします。どのルートでも外部へは出られません。
- **回答の内容**: A と AAAA に答え、canonical name が問い合わせ名と異なる場合は CNAME を付けます。TTL は 30 秒です。その他の種別 (HTTPS、SVCB、PTR、MX など) には回答なし (NODATA) を返します。NXDOMAIN は、どのアドレス ファミリーでもアドレスがない名前に限って返します (IPv6 だけの名前を「存在しない」と OS にキャッシュさせないため)。
- **待ち受け**: ループバック アドレスだけを受け付けます。同じアドレスを別のセッションが使っている場合は、起動時に bind エラーで停止します。待ち受けは接続中だけで、切断時に閉じます。`sys_get_info` の `remote_dns_listen` で確認できます。
- **アクセス制御**: Linux の非公開ソケットと異なり、接続先のすべてのユーザーとサービスが問い合わせできます。NRPT 規則もマシン全体に適用されます。
- **OS のサービスの問い合わせ**: NRPT 規則がある間は、Windows Defender、Windows Update、テレメトリなど、OS のサービスの名前解決も接続元へ中継されます (例: `wdcp.microsoft.com`、`ctldl.windowsupdate.com`、`self.events.data.microsoft.com`)。中継されるのは名前解決だけで、通信そのものは接続先のネットワークに従います。接続元のネットワークに、接続先の OS が引く名前の問い合わせが流れることを、利用者の承諾を得る際に伝えてください。
- **`nslookup`**: NRPT 規則を使わず、ネットワーク アダプターの DNS サーバーに直接問い合わせます。DNS サーバーがない場合は既定のアドレス (`fec0:0:0:ffff::1`) に問い合わせて失敗します。確認するときは `nslookup <名前> 127.0.0.1` のように問い合わせ先を指定するか、`Resolve-DnsName` を使います。
- **ドットを含まない名前**: Windows の DNS クライアントは、ドットを含まない名前 (単一ラベルの名前) を、既定では DNS に問い合わせません。そのため、手元だけで解決できる単一ラベルの名前は、NRPT 規則があっても、OS の名前解決 (`ping` など) と既定の `Resolve-DnsName` では解決できません。`Resolve-DnsName -DnsOnly <名前>` と、末尾にドットを付けた `Resolve-DnsName <名前>.` では、中継されて解決できます (`ping` は、末尾にドットを付けても解決できません)。ドットを含む名前は、OS の名前解決でも中継されます。
- **切断後に規則が残った場合**: 問い合わせ先がないため、名前解決は待たずにすぐ失敗します。手動設定の手順 3 で削除するか、`--remote-dns-configure` で起動し直すか、再起動してください。
- **環境変数**: `exec_run` と `job_start` の環境変数は変更しません。OS 全体の設定で中継するため、code-server の拡張ホストのような子孫プロセスにも同じ経路が使われます。

## HTTP プロキシとの併用

名前解決は通信経路を作りません。外向き接続を持たない接続先で Web アクセスする場合は、[クライアント経由 HTTP プロキシ](client-proxy.md) も有効にします。

```bash
backscratcher bridge --remote-dns --proxy \
  --proxy-allow-host api.github.com:443 -- \
  ssh -T target /path/to/backscratcher --mcp --remote-dns --permit-proxy
```

code-server はこのセッションの `job_start` から起動します。すでに起動しているプロセスの環境は変わりません。追加の Python サービス、別の MCP セッション、リモート ポート転送は不要です。

DNS 問い合わせ自体には HTTP プロキシの許可・拒否リストを適用しません。名前の範囲は `--remote-dns-allow-host` と `--remote-dns-deny-host` で別に制限します。両方とも空のとき、`--remote-dns` は接続元から任意の名前を解決することへの許可です。HTTP/HTTPS の通信先は引き続きプロキシの許可・拒否リストで制限されます。名前解決に成功しても、未許可宛先への通信は 403 になります。

## code-server の拡張・エージェント ホストへの適用

VS Code は拡張ホスト・エージェント ホストの起動時に `LD_PRELOAD` を除去します。code-server の親プロセスにアダプターを設定しても、画面内の Copilot Chat や同梱の Copilot SDK (`copilot-runtime`) には届きません。Linux 向け code-server スキルの `start.sh` に、明示的に選択する専用コピー モードを用意しています。通常起動では元の配布物を使用します。

### 手順

1. 両端の `backscratcher` に `--remote-dns` を指定して起動します。Web アクセスを行う場合は、クライアント経由 HTTP プロキシと必要な宛先許可も指定します。
2. 接続先に code-server を導入します (導入済みで接続先の `<kit>/scripts/linux` が古い場合は、スキルの `scripts/linux` を転送して更新します。code-server 本体は導入済みの配布物をそのまま利用できます)。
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

`start.sh` は通常のユーザー データを使います。既存インスタンスと並行して確認する場合は、専用コピーの `bin/code-server` を別ポート・別 `--user-data-dir`・別 `--session-socket` で直接起動し、同じ有効化環境変数を渡してください。実行中のユーザー データ ディレクトリを共有しないでください。

停止は該当するジョブの `job_stop` と転送の `forward_close` で行います。通常版へ戻す場合は、次回 `start.sh` 起動時に `BACKSCRATCHER_CODE_SERVER_REMOTE_DNS` を指定しないか `0` にします。既存のプロセスの環境は変化しません。専用コピーはセッション終了後も残り、通常の code-server アンインストールで一緒に削除されます。

### 専用コピーの仕組み

初回は元のインストールと並ぶ `code-server-4.144.0-remote-dns-v1` に独立したコピーを作成します。コピー用に約 800 MiB (100 MiB 単位で切り上げた概算値) の空き領域が必要です。パッチ作成前に空き容量を検査し、コピー後に JavaScript の構文検査に通ってから正式なディレクトリ名へ配置します。元の配布物や実行中セッションは書き換えません。再起動時はコピーを再作成せず、マニフェストと変更後ハッシュを検証します。変更を検出した場合は拒否し、上書き修復しません。

対象は code-server 4.144.0 / VS Code 1.144.0 の公式 Linux amd64・arm64 配布物です。パッチ対象の 3 ファイルの SHA-256 と 4 箇所の置換対象文字列が一致する場合だけ適用します。未知の版や変更済みファイル、二重適用は拒否します。

```mermaid
flowchart LR
    Env["子プロセスの環境を作成"] --> Sanitize["VS Code の既存除去処理"]
    Sanitize --> Restore["明示選択したモードのみ<br/>セッションの DNS アダプターを再設定"]
    Restore --> Fork["拡張ホスト / IPC 子プロセスを起動"]
    Fork --> Load["動的ローダーがアダプターを読み込む"]
```

Figure: 専用コピーでの DNS アダプター再設定の流れ

`out/server-main.js`、`out/vs/workbench/api/node/extensionHostProcess.js`、`out/vs/platform/agentHost/node/agentHostMain.js` の子プロセス起動直前に処理を追加します。`NODE_OPTIONS` 等の除去は維持し、元の `LD_PRELOAD` 全体は復元しません。親から継承した `BACKSCRATCHER_DNS_LIBRARY` と `BACKSCRATCHER_DNS_SOCKET` を使い、同じセッションのアダプターだけを設定します。別セッションの値、所有者・権限が不適切な配置、シンボリック リンク、切断後のソケットは拒否します。

ブラウザー内の Web 拡張、独自 DNS API、拡張側が独自に除去する起動経路まではカバーしません。

## 診断

名前解決、環境変数の継承、HTTP プロキシの宛先許可を分けて確認します。

### dns_status (bridge)

`bridge` に `--remote-dns` を指定した場合だけ公開するツールです。接続先から届いた問い合わせの結果を、直近の 100 件まで返します。入力は `forward_status` と同じく `after_seq` と `max_events` (1〜100、既定 `20`) です。出力は `state` (`ready` または `disconnected`)、`notice` (接続先がアダプターなしで動いている場合に、その理由。remote-dns が働いていない場合はそのこと。それ以外は省略)、`allow_hosts` (`--remote-dns-allow-host` の規則。すべての名前を許可するときは省略)、`deny_hosts` (`--remote-dns-deny-host` の規則。指定がなければ省略)、`active_connections` (チャネルの開いているストリームの数。HTTP プロキシとポート転送を含む)、`next_seq`、`truncated`、`events` です。

イベントは問い合わせごとに 1 件で、`seq`、`time`、`name`、`family` (`any`、`ipv4`、`ipv6`。形式が不正で判別できなかった場合は省略)、`result`、`reason`、`addresses` (解決したアドレスの数。`resolved` の場合だけ)、`duration_ms` を持ちます。解決したアドレスそのものは記録しません。

| `result` | `reason` | 意味 |
| --- | --- | --- |
| `resolved` | `resolved` | 解決した |
| `not_found` | `name not found` | 名前がない |
| `failed` | `lookup timeout` | 3 秒の時間切れ |
| `failed` | `lookup failed` | ほかの失敗 |
| `denied` | `connection limit reached` | チャネルのストリームの上限 (64) による拒否 |
| `denied` | `denied by host rules` | `--remote-dns-allow-host` または `--remote-dns-deny-host` による拒否。アドレスは記録しない。呼び出し元への応答は `ERR NONAME` |
| `denied` | `invalid request` | 形の違う問い合わせ |

Table: dns_status の result と reason

- 記録するのは `bridge` の側で処理した結果です。接続先の `--remote-dns-fallback` で解決した名前も、接続元が名前を知らない場合は `not_found` として出ます。ホスト規則で拒否した名前は `denied` です。
- 接続先の操作ログには、接続先が受けた問い合わせのすべてを `remote_dns_lookup` として記録します。接続先でチャネルのストリームの上限に達し、`bridge` に届かなかった問い合わせも含みます。項目は `name`、`family`、`result`、`reason` です。接続先が見るのは中継の応答だけです。`ERR NONAME` (名前がない場合と、ホスト規則による拒否) は `not_found` と `name not found`、時間切れと中継できなかった問い合わせは `failed` と `lookup failed` として記録します。`bridge` の `dns_status` では、ホスト規則による拒否は `denied` と `denied by host rules`、時間切れは `failed` と `lookup timeout` です。

| 症状・確認方法 | 判断 |
|---|---|
| `getaddrinfo` 系のエラー (`failed to lookup address information`、`ENOTFOUND`、`EAI_AGAIN`) | 名前解決の失敗。`dns_status` で問い合わせが `bridge` に届いたかと結果の `reason` を確認する。届いていなければ、`sys_get_info.remote_dns`、`remote_dns_adapter_error` と `remote_dns_inactive`、対象プロセスへの `LD_PRELOAD` の継承を確認する |
| HTTP 403、`CONNECT tunnel failed, response 403` | プロキシの宛先拒否であり、DNS 障害ではない。`proxy_status` で拒否理由を確認する |
| `a transport-level failure (DNS, connection, or TLS handshake)` などの曖昧な表示 | この表示だけで DNS 障害と判断せず、`proxy_status` で実際の拒否理由を確認する |
| プロセスがアダプターを読み込んでいるか | 対象 PID の環境変数と `/proc/<pid>/maps` に `libbackscratcher_dns` があるかを確認する |
| フックを通った問い合わせ | 起動時に `BACKSCRATCHER_DNS_TRACE=1` を設定すると、ホスト名とアドレス ファミリーを標準エラーへ記録する。接続先の名前解決へフォールバックした問い合わせは、もう 1 行 `backscratcher-dns: fallback getaddrinfo <host> family=<n>` を記録する。code-server の専用コピー モードでは、`copilot-runtime` の記録が code-server の出力に `[CLI subprocess] backscratcher-dns: getaddrinfo <host> family=<n>` として現れる (エージェント ホストの中継分と合わせ、1 件の問い合わせが 2 行になる)。記録に時刻はないため、操作の前後で出力の差分を取って対応付ける |

Table: 診断の観点

確認には同じ許可済み URL (例: `https://api.github.com/zen`) を使い、HTTP 403 と名前解決失敗を分けてください。

## 検証済みの範囲

表の「OL10 コンテナー」は、Oracle Linux 10.2 / x86_64 / glibc 2.39 の Podman コンテナー (`--network none`、外部へのルートなし) に SSH で接続した環境です。

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| 名前解決の中継 (IPv4/IPv6、canonical name、サービス名、数値 IP、localhost、NXDOMAIN、`AI_NUMERICHOST`、中継不能時のエラー、24 件の並列問い合わせ、子プロセスへの継承) | 検証済 | 自動テスト、OL10 コンテナー |
| `dns_status` と `remote_dns_lookup` (解決、名前なし、時間切れ、失敗、上限の文字列。アダプターのソケットと Windows 用 DNS サーバーの両方の経路。`--remote-dns` なしの `bridge` に `dns_status` がないこと) | 検証済 | 自動テスト (`internal/remotedns`、`internal/bridge`) |
| `--remote-dns-allow-host` と `--remote-dns-deny-host` (両方空なら制限しない、拒否が許可より優先、ホスト名は解決前、CIDR は解決したアドレス、ポートなしはすべての問い合わせ、ポートを付けた規則は 53 だけ、`unix:` は拒否、`--remote-dns` が必要、`dns_status` の `allow_hosts` と `deny_hosts`、`denied` と `denied by host rules`、応答は `ERR NONAME`、IPv4 射影アドレスは射影を外して比較) | 検証済 | 自動テスト (`internal/remotedns`、`internal/bridge`) |
| 接続先の名前解決へのフォールバック (`--remote-dns-fallback`。接続元に名前がない場合に接続先の `/etc/hosts` の名前を解決、指定なしでは `EAI_NONAME`、利用者が設定した `BACKSCRATCHER_DNS_FALLBACK` では有効にならない、接続元の時間切れでは `EAI_AGAIN` のまま、接続元が解決した名前は接続元の答え、トレースの 1 行) | 検証済 | 自動テスト。CI の `dns-lib` ジョブ (amd64 と arm64 の、AlmaLinux 8 (glibc 2.28) のコンテナーと GitHub ランナーの glibc) |
| `--remote-dns-fallback` の起動オプションの検査 (`--remote-dns` なしでのエラー、Linux 以外の接続先でのエラー) | 検証済 | 自動テスト (CI の `ubuntu-latest`、`windows-latest`、`macos-latest`) |
| 接続先の内部の DNS サーバーだけにある名前のフォールバック (接続元が名前なしと答えた名前を、接続先の `/etc/resolv.conf` の `nameserver` で解決、指定なしでは `EAI_NONAME`) | 検証済 | 自動テスト。CI の `dns-lib` ジョブ (amd64 と arm64 の、AlmaLinux 8 (glibc 2.28) のコンテナー。テストの中の DNS サーバー) |
| `exec_run` と `job_start` のプロセスでの名前解決 | 検証済 | OL10 コンテナー |
| HTTP プロキシとの併用 (許可済み宛先への HTTPS 成功、未許可宛先の名前解決後の 403 拒否) | 検証済 | OL10 コンテナー |
| 切断時の後片付け (一時ディレクトリと実行中のジョブの回収) | 検証済 | 自動テスト、OL10 コンテナー |
| 接続先でのビルド (同梱ソースのコンパイルと読み込み) | 検証済 | OL10 コンテナー |
| ビルド済みアダプター (amd64・arm64 とも glibc 2.28 と新しい glibc での読み込みとフック動作) | 検証済 | CI (AlmaLinux 8 コンテナーと GitHub ランナー) |
| `deploy.sh` によるアダプターの配置 (配置、更新時の照合、読み込み確認、musl の除外、読み込めないアダプターの削除) | 検証済 | Podman コンテナー (Oracle Linux 10、Oracle Linux 8、Alpine) |
| 不正なアダプターの拒否 (形式・アーキテクチャー・版が合わないもの。版の印が `backscratcher_dns_adapter_v1` のもの) | 検証済 | 自動テスト |
| Copilot CLI (ターミナル) の内蔵 Web Fetch (remote-dns なしで失敗、ありで成功) | 検証済 | OL10 コンテナー、Copilot CLI 1.0.83 |
| Node.js (`dns.lookup()` の成功、`dns.resolve4()` の ECONNREFUSED 対象外挙動) | 検証済 | OL10 コンテナー |
| code-server の専用コピー モード (元ファイルの保持、変更済みファイルの拒否、構文エラー時の後片付け、無効時の既存動作、2 セッションの分離、危険な権限・リンク・期限切れソケットの拒否) | 検証済 | 自動テスト |
| 専用コピー モードの動作 (拡張ホスト・エージェント ホスト・同梱 `copilot-runtime` への読み込み、Chat が起動した Node 子プロセスの名前解決、ターミナルの Copilot CLI の Web Fetch、画面内 Copilot Chat の応答) | 検証済 | OL10 コンテナー、code-server 4.144.0 |
| 画面内 Copilot Chat の Copilot ハーネス (Copilot SDK): 内蔵 `web_fetch` で `copilot-runtime` がフック経由で名前解決し、プロキシ経由で HTTPS 成功 (取得 1 回につきトレース 1 件増加) | 検証済 | OL10 コンテナー、code-server 4.144.0、Chrome for Testing 148 からの画面操作 |
| 画面内 Copilot Chat の Local ハーネス (拡張ホストの通信は HTTP プロキシ経由で、フック経由の問い合わせは観測されない) | 検証済 | 同上 |
| 専用コピー モードの arm64 での動作 | 未検証 | アーカイブの検査のみ |
| SSH 経由の arm64 の Linux の接続先での名前解決の中継 (`getent ahosts` の解決と名前なし、`dns_status`) | 検証済 | CI (`skills` ジョブの `ssh-e2e.test.sh`。`ubuntu-24.04-arm` と `ubuntu-latest` の Docker Engine で動かす Oracle Linux 10 のコンテナーの sshd) |
| アダプターを用意できない場合の続行 (使えない `--remote-dns-library` での継続と、`sys_get_info` の `remote_dns_adapter_error`・`remote_dns_inactive`、標準エラーと操作ログへの記録、`dns_status` の `notice`、環境変数を設定しないこと。`--remote-dns-require` での起動時エラー。Linux 以外での `--remote-dns-require` のエラー。musl の検出) | 検証済 | 自動テスト (`internal/remotedns`、`cmd/backscratcher`。CI の `ubuntu-latest`、`ubuntu-24.04-arm`、`windows-latest`、`macos-latest`) |
| `GODEBUG=netdns=cgo` の追加 (既存の値への追記、セッション環境と呼び出しの `env` にある `netdns` の尊重、アダプターがない場合は加えないこと) | 検証済 | 自動テスト (`internal/remotedns`、`internal/tools`) |
| Linux での `--remote-dns-configure` と `remote-dns cleanup` (`/etc/resolv.conf` に見立てた一時ファイルへの同じファイルの書き換え、シンボリック リンクのリンク先、`search`・`options` の保持、元の中身の保存と復元、ほかから変えられた場合に戻さないこと、動いていないプロセスの変更の片付けと動いているプロセスの変更を残すこと、非公開でない保存先の拒否、root でない場合とポート 53 以外でのエラー) | 検証済 | 自動テスト (`internal/remotedns`。CI の `ubuntu-latest`、`ubuntu-24.04-arm`) |
| musl の接続先 (Alpine の `node:24-alpine` のコンテナー、`--network none`、root) で、`--remote-dns-listen 127.0.0.1:53` と `--remote-dns-configure` により、接続元だけが解決できる名前を `CGO_ENABLED=0` の Go のプログラム、Node.js の `dns.resolve4`、busybox の `nslookup` が解決すること、`sys_get_info` と `dns_status` の表示、終了後に `/etc/resolv.conf` が元に戻ること | 検証済 | `remote-dns-musl.test.sh`。CI の `skills` ジョブ (`ubuntu-latest` amd64、`ubuntu-24.04-arm` arm64、Docker Engine。CI のログの `ok   remote-dns:` の行)、Podman 4.9.4 のコンテナー (x86_64) |
| glibc の接続先で `--remote-dns-listen` と `--remote-dns-configure` により `/etc/resolv.conf` 経由で中継すること | 未検証 | なし (アダプター経由と、musl の接続先だけを確認) |
| setuid のプログラム | 未検証 | なし |
| CI にない Linux の配布物 (Debian、Ubuntu、Fedora、openSUSE など) での `--remote-dns-configure` | 未検証 | なし (CI は Oracle Linux 10、Debian 13、AlmaLinux 8、Alpine のコンテナーと GitHub ランナー) |
| systemd-resolved が管理する `/etc/resolv.conf` (スタブ リゾルバーへのシンボリック リンク)、NetworkManager や `resolvconf` がファイルを再生成する環境 | 未検証 | なし |
| `/etc/nsswitch.conf` の `hosts` に `dns` より前の項目がある接続先での優先順位、`nscd` のキャッシュ | 未検証 | なし |
Table: Linux の接続先での検証済みの範囲

Windows の接続先は、Windows 11 Enterprise (ビルド 26300、amd64) の Hyper-V 仮想マシンで検証しました。ネットワークは Internal スイッチだけで、DNS サーバーもインターネットへの経路もない状態です。接続元は Windows 11 (ビルド 26300) の `bridge` で、OpenSSH_for_Windows 9.5p2 の `sshd` を経由します。

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| DNS サーバーの応答 (UDP と TCP、CNAME、NXDOMAIN と NODATA の区別、他の種別への NODATA、不正な名前・ループバック以外の拒否、接続前の SERVFAIL、切断時の待ち受け解放) | 検証済 | 自動テスト (CI の `windows-latest` (Windows Server 2025)、`ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)) |
| `Resolve-DnsName -Server 127.0.0.1` (UDP と TCP、存在しない名前で `DNS name does not exist`) | 検証済 | Windows 11 仮想マシン |
| NRPT 規則による OS の名前解決 (規則とデフォルト ルートがあれば .NET、Node.js `dns.lookup`、`curl.exe`、`ping`、`net_check` が成功、なければ失敗・WSANO_DATA) | 検証済 | Windows 11 仮想マシン |
| Node.js `dns.resolve4` (NRPT 規則なしでの成功) | 検証済 | 同上 (code-server 4.144.0 同梱の Node.js) |
| HTTP プロキシとの併用 (`curl.exe --ssl-revoke-best-effort` で許可済み宛先への HTTPS 成功) | 検証済 | 同上 |
| 異常時 (同じアドレスでの 2 つ目のセッションの起動時停止、残存規則時の即時失敗) | 検証済 | 同上 |
| デフォルト ルートの次ホップ (ループバック、オンリンク、転送しないホストのいずれでも `getaddrinfo` が成功し外部へは出られない。直接接続は約 21 秒でタイムアウト) | 検証済 | 同上 |
| 設定の永続性 (再起動後に `Add-DnsClientNrptRule` は残存、揮発性キー・`DnsPolicyConfig`・ActiveStore のルートは消滅、DNS Client は追加・削除直後から追従) | 検証済 | 同上 |
| `--remote-dns-configure` (揮発性規則とループバック デフォルト ルートの追加、各ツールの名前解決、終了時・接続元強制終了時の削除、接続先強制終了後の次回起動時削除と再起動消滅、手動手順の永続規則の片付け、既存デフォルト ルート時のスキップ) | 検証済 | 同上 |
| 手動設定の手順 (揮発性の規則とルートの追加・削除、作成した `DnsPolicyConfig` キーの削除) | 検証済 | 同上 |
| 片付けの処理 (動いていないプロセスの規則の削除、動いているプロセスの規則を残すこと、ほかのコメントの規則に触れないこと、空の揮発性キーの削除、見張りのプロセスが自分のセッションの規則だけを消すこと)、Job Object から離脱した子プロセスが親の強制終了の後も動き続けて親の終了を検出すること、`remote-dns cleanup` の引数と Windows 以外でのエラー | 検証済 | 自動テスト (`internal/remotedns`、`internal/proc`、`cmd/backscratcher`)。CI (GitHub Actions の `windows-latest`。レジストリはテスト用の `HKCU` のキーを使い、実際の NRPT 規則、ルート、キャッシュの消去は差し替えて確認) |
| 実際の NRPT 規則とループバックのデフォルト ルートでの、強制終了後の見張りのプロセスによる片付けと `remote-dns cleanup`、sshd の Job Object の下での見張りのプロセスの離脱 | 未検証 | なし |
| 管理者でない接続ユーザー (Users、Power Users): DNS サーバー待ち受けと `Resolve-DnsName`・`dns.resolve4` は成功、`--remote-dns-configure` と手動手順は拒否され OS 設定は不変 | 検証済 | 同上 (Administrators に属さない接続ユーザー) |
| code-server の統合ターミナルから起動したプロセス (`--remote-dns-configure` 併用で Node.js `dns.lookup` と .NET が接続元経由で名前解決) | 検証済 | 同上 (code-server 4.144.0、ブラウザーから操作) |
| code-server のサーバー プロセス (拡張機能の別版インストールで `open-vsx.org` を接続元経由で名前解決) | 検証済 | 同上 |
| code-server の拡張ホスト (GitLens 19.5.0 が起動時に接続元経由で名前解決。専用コピー モード不要) | 検証済 | 同上 |
| `nslookup` (問い合わせ先未指定では失敗、`127.0.0.1` 指定で成功) | 検証済 | 同上 |
| Copilot CLI・Copilot Chat (Windows の接続先での動作) | 検証済 | Windows 11 の仮想マシン (デフォルト ゲートウェイあり) の backscratcher v20261208.1.0 を `--remote-dns-configure` で起動し、code-server 4.144.0 の画面内の Copilot Chat と Copilot CLI 1.0.123 (Windows 版。SHA-256 を GitHub の digest と照合) で、サインイン、応答、`https://example.com` の取得が成功。キャッシュを消して名前を解決する間、NIC 上の DNS の通信は 0 件 (`pktmon`)。Copilot CLI の Web Fetch はクライアント経由 HTTP プロキシを通った |
| IPv6 のみの環境での名前解決 | 未検証 | なし |
| Windows Server 実機、arm64 実機 (SSH 経由の接続先) | 未検証 | なし |

Table: Windows の接続先での検証済みの範囲

## 制限

- Windows の接続先の条件と制限は [Windows の接続先](#windows-の接続先) を参照してください。以下は Linux の接続先についての制限です。
- アダプターが中継するのは、Linux/glibc の接続先の `getaddrinfo` です。接続元は backscratcher が対応する各 OS です。musl (Alpine など)、静的バイナリ、特権実行 (setuid) で無視される `LD_PRELOAD`、独自 DNS 実装、`CGO_ENABLED=0` の Go のプログラム、Node.js の `dns.resolve*`、逆引き、`gethostbyname` はアダプターの対象外です。musl 向けのアダプターは作りません。これらは DNS サーバーと `--remote-dns-configure` (root) で中継できます ([Linux での名前解決の経路ごとの結果](#linux-での名前解決の経路ごとの結果))。
- `--remote-dns-configure` (Linux) は `/etc/resolv.conf` の中身だけを書き換えます。`/etc/hosts`、`/etc/nsswitch.conf`、`nscd` や `systemd-resolved` のキャッシュは変更しません。DHCP クライアント、NetworkManager、`resolvconf` などが `/etc/resolv.conf` を書き換える環境では、書き換えが上書きされることがあります。上書きされた場合、終了時に元へ戻しません。
- `--remote-dns-configure` (Linux) は、存在しない `/etc/resolv.conf` を作りません。ファイルがなければ起動時にエラーで停止します。元の `search`・`domain`・`options` 以外の行 (`sortlist` など) は、書き換えている間は使われません。
- `--remote-dns-configure` (Linux) で、強制終了後に残った変更は、次の起動か `remote-dns cleanup` まで残ります。見張りのプロセスはありません。プロセス ID が別のプロセスに再利用された場合は、開始時刻を比べて同じプロセスとみなされなければ片付けます。
- ブラウザー内で動作する Web 拡張機能の名前解決は、接続先のプロセスではないため対象外です。
- `getaddrinfo` を通らない名前解決 (プログラムが自分で DNS サーバーへ問い合わせるもの) は、remote-dns の対象外です。Copilot の SDK の `web_fetch` 以外の内部の処理と、拡張ホストの拡張機能が行う名前解決が、どちらに当たるかは確かめていません。
- `--remote-dns-allow-host` と `--remote-dns-deny-host` は既定で空です。空のままでは、ループバック、プライベート アドレス、閉鎖網の名前を拒否しません。規則は中継する名前解決だけに適用します。
- 数値 IP、`localhost`、`AI_NUMERICHOST` は接続先の libc に委ねます。`--remote-dns-fallback` を指定しない場合、それ以外の接続先固有の hosts エントリと、接続先の内部の DNS だけにある名前は引けません (接続元の名前解決に置き換わります)。
- `--remote-dns-fallback` を指定しても、接続元のネットワークに同じ名前がある場合は、接続元の答えが使われます。接続先の名前解決へ問い合わせるのは、接続元が `ERR NONAME` と答えた場合だけです。ホスト規則で拒否した名前も、この応答になるため、接続先で解決します。時間切れと中継の失敗は、接続先へ進みません。
- `--remote-dns-fallback` は、Linux の接続先のアダプターだけが対象です。Windows の接続先と、`--remote-dns-listen` の DNS サーバーへの問い合わせには使えません。
- 接続元は Go 標準リゾルバーを使用します。OS ごとの libc/NSS の全挙動を再現するものではありません。IPv4/IPv6、canonical name、サービス名の処理に対応しますが、完全な libc の代替ではありません。
- 接続先で同時に処理する問い合わせは、アダプターのソケットと DNS サーバーの合計で 64 件までです。超えた問い合わせは、UDP では捨て、TCP とアダプターのソケットでは接続を閉じます。拒否は接続先の操作ログに `remote_dns_limit` (件数 `count`。最初の 1 件は直ちに、以降は 1 分ごとと終了時にまとめて記録) として記録します。チャネルの同時ストリーム上限 64 枠のうち 8 枠は `remote-dns` 専用に予約されているため、HTTP プロキシ・ポート転送・ファイル転送が非 DNS 上限の 56 枠をすべて使用している状態でも最低 8 並列の名前解決を行えます (共有枠に空きがある場合は最大 64 並列まで使用可能)。全体上限 64 に達した問い合わせは、`bridge` の標準エラーに記録し、`dns_status` に `denied` と `connection limit reached` のイベントとして出します。
- 問い合わせの処理時間は約 3 秒に制限します。時間切れと中継不能時は、`--remote-dns-fallback` の指定にかかわらず、接続先 DNS にフォールバックせず失敗します。キャッシュは持ちません。ソケットは同じユーザーからは利用できます。
