# backscratcher 運用ガイド

> [!NOTE]
> この文書が正本です。英訳は [../en/operations.md](../en/operations.md) にあります。内容が一致しない場合は日本語版が優先されます。

`backscratcher` を安全に運用するための権限設計、制限オプション、ログ管理の手順を説明します。  
導入手順は [利用ガイド](user-guide.md)、各機能の詳細仕様は [リファレンス](reference.md) を参照してください。

## 目次

- [安全性の考え方](#安全性の考え方)
- [専用のユーザーと鍵](#専用のユーザーと鍵)
- [制限のオプション](#制限のオプション)
- [起動するコマンドの固定](#起動するコマンドの固定)
- [sudo の設定](#sudo-の設定)
- [エージェント側の承認](#エージェント側の承認)
- [操作ログの管理](#操作ログの管理)
- [更新](#更新)
- [運用前の確認項目](#運用前の確認項目)
- [検証済みの範囲](#検証済みの範囲)
- [制限](#制限)

## 安全性の考え方

`backscratcher` は既定で読み取り専用です。`--allow-write` を指定すると接続ユーザーの権限をそのまま行使できるため、`--allow-write` を指定して制限オプションなしでエージェントに公開すると、そのユーザーでの SSH ログインを許可するのと同じ権限を与えます。

実運用では次の 4 層を組み合わせて安全性を確保します。

Table: 安全性の層

| 層 | 手段 | 保護対象 |
|---|---|---|
| 接続先 OS | 専用ユーザー、ファイル権限、sudoers 規則 | 操作可能範囲の強制境界 |
| backscratcher | [制限のオプション](#制限のオプション) | 公開ツール、許可パス、許可コマンド、接続先ホスト、事前確認 |
| エージェント | 変更系ツールの実行前承認 | 意図しない変更操作の抑止 |
| 記録 | `backscratcher` の操作ログ | 実行された操作の監査・追跡 |

MCP ツールの検査と OS の権限境界の関係は次のとおりです。ターミナル内の CLI の操作は MCP ツールを経由しません。

```mermaid
flowchart TB
    Agent["手元のエージェント"] --> MCP["MCP ツール呼び出し"]
    subgraph Target["接続先 OS ユーザーの権限 / コンテナーの境界"]
        MCP --> Policy["backscratcher の制限・確認"]
        Policy --> Tool["許可されたツール処理"]
        Tool --> Resources["ファイル・プロセス・ネットワーク"]
        Tool -.-> Audit["操作ログ"]
        Terminal["code-server ターミナル内の CLI"] --> Resources
    end
```

Figure: MCP ツールの検査と OS の権限境界の関係

`backscratcher` は接続している間だけ動作し、切断時には起動したプロセスや待ち受けを可能な限り片付けて終了します ([接続中だけ動作する](user-guide.md#接続中だけ動作する))。`backscratcher` 自体は待ち受けポートを持たず常駐もしないため、利用していない間に、`backscratcher` を経由して接続先へ到達する経路を残しません。起動したプログラムが `backscratcher` から離れて動く場合は、そのプロセスが残ることがあります (例: [VS Code Remote - SSH の終了と削除](vscode-remote-ssh.md#終了と削除))。

## 専用のユーザーと鍵

接続先にエージェント専用ユーザーを作成し、最小限の権限を付与します。

- 調査用途では、ログやソースの読み取り権限だけを付与した一般ユーザーにします。
- 変更が必要なファイルやディレクトリにのみ、グループ権限または ACL で書き込みを許可します。
- 管理者権限を要する操作は [sudo の設定](#sudo-の設定) で対象コマンドを個別に許可します。

SSH 鍵もエージェント専用に作成し、他用途の鍵と分離します。鍵を失効させると、エージェントからの新しい接続を遮断できます。接続中のセッションは切れないため、別に切断してください。

```bash
ssh-keygen -t ed25519 -f ~/.ssh/id_backscratcher -C "backscratcher agent"
```

クライアントの `~/.ssh/config` で接続先ごとに専用鍵を指定します。

```text
Host target
    HostName 192.0.2.10
    User bsagent
    IdentityFile ~/.ssh/id_backscratcher
    IdentitiesOnly yes
    RequestTTY no
```

CodeBlock: `~/.ssh/config` (クライアント)

中継サーバーを経由する場合は、中継サーバー上の `~/.ssh/config` にも次段の接続設定を同様に記述します。

## 制限のオプション

`backscratcher` の起動オプションで、エージェントに許可する操作範囲を制限できます (既定は読み取り専用で、変更系のツールと書き込みの転送には `--allow-write` が必要です。その他の項目は、実行数の上限 (`--max-jobs`、`--max-exec`) を除き、未指定なら制限されません。全オプションは [リファレンスのオプション](reference.md#オプション)、方針の詳細は [制限 (方針)](reference.md#制限-方針) を参照してください)。

実行中のジョブとコマンドには、次の上限があります。未指定でも既定値が有効です。`0` を指定すると無制限になります。上限に達した呼び出しは待たず、直ちにエラーを返します。

- `--max-jobs` (既定 `32`): 実行中の `job_start` ジョブ (疑似端末のジョブを含む)。終了済みジョブは数えません。エラーは実行中のジョブを名前で示し、[`job_stop`](tools.md#job_stop) で止めるよう案内します ([`job_start`](tools.md#job_start))。
- `--max-exec` (既定 `16`): 実行中の `exec_run` と `exec_sudo`。調査ツールが内部で起動する固定コマンドは数えません。エラーは、実行中のコマンドが終わるまで待つか、実行中のジョブがあれば [`job_stop`](tools.md#job_stop) で止めるよう案内します ([`exec_run`](tools.md#exec_run))。

`env_init` は `exec` グループに属し、`exec_run` と同じ `--allow-command`、`--deny-command`、`--allow-path`、`--unset-env`、`--redact` の制限を受けます。既定の読み取り専用では非公開になります (`--allow-write` で公開します)。両方の環境ツールを公開しない場合は `--tools 'all,-env_init,-env_clear'` を指定します。

`--allow-command` を指定しても `env_init` は無効になりませんが、選択したシェル自体を許可する必要があります。また、`--allow-command` の間は `env` と `env_init` で `PATH` などの実行ファイルの探索と読み込みに関わる環境変数を変更できません ([許可コマンドと環境変数](#許可コマンドと環境変数) を参照)。起動時の初期化 (`--init-command`) は管理者の設定として扱い、ツール呼び出しの制限を適用せず、`--unset-env` と `--redact` だけを適用します。

Table: 制限のオプションの例

| 用途 | オプション指定例 |
|---|---|
| 障害調査のみ (変更禁止) | 指定なし (既定の読み取り専用) |
| ログと設定の読み取りのみ | `--tools files,search --allow-read-path /var/log --allow-read-path /etc/app` |
| 特定ディレクトリでの開発 | `--allow-write --tools files,search,exec --allow-path /srv/app --allow-command git,make,go,npm,node` |
| 変更操作の前に利用者確認を必須化 | `--confirm destructive` |
| 外部ネットワーク通信の禁止 | `--allow-host localhost,127.0.0.1,::1,unix:/var/run/*.sock` |
| ループバックとプライベート アドレスの拒否 (必要な場合だけ) | `--deny-private`。プロキシ経由で手元で解決できない宛先名も拒むときは `--deny-unresolved`。プロキシとローカル転送も拒むときは `bridge` に `--proxy-deny-private`、`--proxy-deny-unresolved`、`--forward-local-deny-private` |
| 機密情報の出力・継承の抑止 | `--redact --unset-env 'AWS_*,*TOKEN*,*SECRET*,*PASSWORD*'` |

制限オプションを使用する際は、次の点に留意してください。

- 制限はツール引数に対する検査です。`exec` グループ (`exec_run` など) を公開すると、起動されたコマンドから任意のファイルやネットワークへアクセスできます。アクセス先を厳密に制限するには、`--tools` で `exec` を除外するか、`--allow-command` で実行プログラムを限定します (シェル (`sh`、`powershell` など) や、ほかのコマンドを起動できるプログラム (`make`、`npm`、`node` など) を許可すると、任意のコマンドを実行できます)。
- 項目そのものを変える操作 (`fs_remove`、`fs_move`、`fs_copy` のコピー先、`fs_symlink`、`net_request_http` の `save_to`) では、末尾が区切り文字 (`/`、Windows では `\`) のシンボリック リンクのパスは拒否します。末尾の区切り文字は OS にリンク先をたどらせるためです。リンク自体を指定するときは、末尾の区切り文字を付けません。
- `--allow-host` の `unix:` の規則は、ソケットのパスをシンボリック リンクを解決した形でも照合します。許可したディレクトリの中のリンクから、外のソケットには接続できません。
- `--proxy-deny-host` などの拒否規則の CIDR は、ゾーン ID 付きの IPv6 アドレス (`fe80::1%eth0`) をゾーン ID を除いたアドレスとして判定し、アドレスとして解釈できない接続先は拒否します。
- `--deny-command` はコマンド ライン文字列の正規表現照合であり、表記を変えると回避できるため、誤操作防止の補助として使用しセキュリティ境界にはしないでください。
- `--confirm` はクライアントが MCP の elicitation に対応している必要があります (非対応クライアントでは対象ツールがすべてエラーになります)。確認の要求ごとに、サーバーが 1 回限りのトークン (有効期間 10 分) を発行して、ツール名と引数に結び付けます。使用済みまたは期限切れのトークンを付けて再送しても、確認済みとは扱わず、改めて利用者に確認します。回答に真偽値の `approve` がない場合は、承認とは扱わず拒否します。[シェルからの利用](cli-without-mcp.md#確認が必要なツール) では、前面で起動したセッションが利用者の端末で確認します。`backscratcher call` を実行するのはエージェント自身であるため、`backscratcher call` の側からの答えは受け付けません。
- `--redact` は既知パターンの機密情報のみを伏せ字化します。読み取らせたくない機密ファイルは OS のファイル権限で保護してください。伏せ字化はツールの出力に加えて、エラー メッセージにも適用します (たとえば `net_request_http` の `save_to` で、2xx 以外の応答の本文を含むエラー)。base64 で返す出力 (`fs_read`、`net_request_http`、`net_exchange`、Windows の `reg_read` の `REG_BINARY`) は伏せ字化できないため、内容が伏せ字化の対象に一致する場合は、base64 で返さずにエラーにします。`fs_read` の `content_encoding: base64` は、直接の呼び出し、`bridge`、`session` のいずれでもこの検査の対象です。テキストの形式で取得すると、伏せ字化したうえで返します。
- 読み取り専用 (`--allow-write` なし) と `--tools` は MCP ツールの公開範囲のみを制御し、[クライアント経由 HTTP プロキシ](client-proxy.md)、[ポート転送](port-forward.md)、[接続元を使う名前解決 (remote-dns)](remote-dns.md) の通信は制限しません。これらを有効にする場合は、`bridge` 側の宛先許可規則 (`--proxy-allow-host`、`--forward-local-allow-host`、`--forward-remote-allow-host`)、接続先の発信先制限 (`--allow-host`)、およびリモート転送の待ち受けポート制限 (`--forward-remote-allow-port`) を組み合わせて範囲を絞ってください。名前解決を絞る場合は `bridge` の `--remote-dns-allow-host` と `--remote-dns-deny-host` を使います。どちらも空のときは、接続元で任意の名前を解決します。必要な場合のみ `--remote-dns` を指定します。
- `--deny-private` (接続先)、`--proxy-deny-private` (`bridge` のプロキシ)、`--forward-local-deny-private` (`bridge` のローカル転送と SOCKS5) は、いずれも既定では無効です。指定しない限り、ループバック (`127.0.0.1`、`::1`)、リンク ローカル、プライベート アドレス、閉鎖網の固定 IP への接続は拒否しません。指定すると、[ネットワークの宛先](reference.md#ネットワークの宛先---allow-host) の 10 個の CIDR への接続を拒否し、許可したホスト名の解決先も含みます。拒否は許可より優先します。`exec_run` などで起動した子プロセスの接続は、`--deny-private` では制限しません。
- プロキシ経由で宛先名を手元で解決できないときも拒否する場合は、接続先では `--deny-private` と `--deny-unresolved` を併用し、`bridge` のプロキシでは `--proxy-deny-unresolved` を指定します。拒否範囲がなければ、どちらのオプションも何もしません。未指定のときは通し、監査の記録に `unresolved: denied ranges not checked` を残します。
- 指定したオプションを利用者やエージェントが解除できないよう、[起動するコマンドの固定](#起動するコマンドの固定) に従って接続先の `authorized_keys` 等で固定します。
- `--allow-path` や `--allow-command` で範囲を絞る場合は、接続先のディレクトリ構成、用意されている調査用コマンド、および照合用のソース コードを手元のワークスペースにも用意しておくと、エージェントが制限内で迷わず調査できます ([接続元に用意しておくと効果的な情報と資材](user-guide.md#接続元に用意しておくと効果的な情報と資材))。

## 許可コマンドと環境変数

`--allow-command` を指定している間は、許可した名前が指す実行ファイルをエージェントが差し替えられないよう、環境変数を次のとおり扱います。

- **呼び出しの `env` の拒否**: `exec_run` と `job_start` の `env` に、次の変数 (名前の大文字・小文字は区別しません) が含まれる呼び出しは、コマンドを起動せずに拒否します。`PATH`、`PATHEXT`、`LD_PRELOAD`、`LD_LIBRARY_PATH`、`LD_AUDIT`、`LD_DYNAMIC_WEAK`、`DYLD_INSERT_LIBRARIES`、`DYLD_LIBRARY_PATH`、`DYLD_FRAMEWORK_PATH`、`BASH_ENV`、`ENV`、`IFS`、`GIT_SSH_COMMAND`、`GIT_EXEC_PATH`、`NODE_OPTIONS`、`PYTHONPATH`、`PYTHONSTARTUP`、`PERL5OPT`、`RUBYOPT`、`COMSPEC`、`PSMODULEPATH`。これらは、コマンドの探索、動的ローダー、インタープリターの起動時の読み込みを変える変数です。
- **`env_init` の制限**: `env_init` のセットアップ コマンドが上記の変数を追加・変更・削除する場合は、`env_init` をエラーにします。そのときセッション環境は直前のまま変わりません。上記以外の変数は従来どおり反映できます。
- **`--init-command` は信頼する設定**: 起動時の初期化 (`--init-command`) は管理者の設定であり、上記の変数も変更できます。`--init-command` が変更した `PATH` は、基準の `PATH` (接続先のホストの `PATH` に `--init-command` の変更を加えたもの) になります。`--allow-command` の間は、`exec_run` と `job_start` の子プロセスの `PATH` は、`env_init` や `env_clear` を実行しても常にこの基準の `PATH` です。
- **`argv` の解決先の検証**: `argv` で起動するプログラムは、子プロセスの環境で解決した実行ファイルが、基準の `PATH` で同じ名前を解決した実行ファイルと同一のファイル (ハード リンクやシンボリック リンクを含め、OS が同じファイルと判定するもの) でなければ拒否します。

`--allow-command` は OS の権限境界ではありません。シェル (`sh`、`powershell` など) を許可すると、シェルの中で環境変数を自由に設定できます。詳細は [セッション環境](session-env.md#制限オプションと監査) を参照してください。

## 起動するコマンドの固定

接続先の `authorized_keys` に `command=` を設定すると、専用鍵で実行できるコマンドを `backscratcher` に固定できます。  
万一鍵が漏洩しても、`backscratcher` を介さない対話ログインやコマンドの実行を防ぎ、全操作を操作ログに記録できます。`command=` だけでは `sshd` のポート転送などを防げないため、次の例のように `no-port-forwarding`、`no-agent-forwarding`、`no-X11-forwarding`、`no-pty` を併記します。

> [!IMPORTANT]
> `backscratcher` の [クライアント経由 HTTP プロキシ](client-proxy.md)、[ポート転送](port-forward.md)、[接続元を使う名前解決 (remote-dns)](remote-dns.md) は `sshd` の転送機能を使用しないため、`no-port-forwarding` や `AllowTcpForwarding no` では制限されません。これらは接続先で `--permit-proxy`、`--permit-forward-local`、`--permit-forward-remote`、`--remote-dns` を指定した場合にのみ有効になります。許可しない場合は `command=` にこれらのオプションを含めないでください。

```text
command="/opt/backscratcher/backscratcher --mcp",no-pty,no-port-forwarding,no-agent-forwarding,no-X11-forwarding ssh-ed25519 AAAA... backscratcher agent
```

CodeBlock: `~bsagent/.ssh/authorized_keys` (Linux の接続先)

```text
command="C:/tools/backscratcher.exe --mcp",no-pty,no-port-forwarding,no-agent-forwarding,no-X11-forwarding ssh-ed25519 AAAA... backscratcher agent
```

CodeBlock: `C:\Users\bsagent\.ssh\authorized_keys` (Windows の接続先)

`command=` を設定するとクライアント側の指定コマンドは無視され、常に `backscratcher` が起動します (エージェント側の登録コマンドも `ssh -T target` だけで動作します)。  
[制限のオプション](#制限のオプション) も `command=` 内に記述することで、クライアント側から制限を外せなくなります。

```text
command="/opt/backscratcher/backscratcher --mcp --redact",no-pty,no-port-forwarding,no-agent-forwarding,no-X11-forwarding ssh-ed25519 AAAA... backscratcher agent
```

CodeBlock: `~bsagent/.ssh/authorized_keys` (読み取り専用に固定する例)

`--allow-write` を付けない `command=` は読み取り専用に固定します。書き込みを許す接続先は `command="/opt/backscratcher/backscratcher --mcp --allow-write --redact"` のように `--allow-write` を `command=` に含めます。読み取り専用の接続先へ `bridge` や `session start` で接続しても起動でき、`transfer_pull` は使えます。`transfer_push` などの書き込みの転送は、操作ごとに `the target is read-only (started without --allow-write), so transfers cannot <op>` のエラーで拒否されます。

`--read-only` は指定できません。指定すると、次のエラーで起動を中止します (終了コードは 2)。接続先の読み取り専用は既定なので、`--read-only` を取り除いてください。ファイルの変更、コマンドの実行、書き込みの転送が必要な接続先には `--allow-write` を指定します。

```text
--read-only was removed: the target is read-only by default; remove --read-only (use --allow-write to enable tools that change the target)
```

`no-pty` は SSH セッションへの PTY 割り当てを禁止する指定であり、`backscratcher` が `pty` ジョブ用に作成する疑似端末には影響しません。  
ビルド ツールの環境を接続ごとに用意する場合は、[起動時の初期化](session-env.md#起動時の初期化) のオプションも `command=` 内に記述できます。`command=` の値は接続先のログイン シェルが解釈するため、空白を含む値は二重引用符の中で引用します (`authorized_keys` の中の二重引用符は `\"` と書きます)。

```text
command="/opt/backscratcher/backscratcher --mcp --init-shell bash --init-command \". /opt/sdk/env.sh\"",no-pty,no-port-forwarding,no-agent-forwarding,no-X11-forwarding ssh-ed25519 AAAA... backscratcher agent
```

CodeBlock: `~bsagent/.ssh/authorized_keys` (起動時に初期化する例)

`--init-command` の文字列はプロセスの一覧で見えるため、秘密の値を含めないでください。読み取り専用 (`--allow-write` なし) や `--tools` で `env_init` と `env_clear` を公開しない構成では、初期化に失敗すると接続中に回復できません。

`--allow-write` を指定し、ほかの制限オプションを付けない場合、`backscratcher` 自身は接続ユーザーの権限で任意のコマンドを実行できます。権限の上限は OS ユーザーと sudoers で制御してください。

```text
command="/opt/backscratcher/backscratcher --mcp --permit-forward-remote --forward-remote-allow-port 15432",no-pty,no-port-forwarding,no-agent-forwarding,no-X11-forwarding ssh-ed25519 AAAA... backscratcher agent
```

CodeBlock: `~bsagent/.ssh/authorized_keys` (リモート転送だけを、待ち受けポート 15432 に限って許可する例)

ユーザー単位で固定する場合は `sshd_config` の `ForceCommand` も使用できます。

```text
Match User bsagent
    ForceCommand /opt/backscratcher/backscratcher --mcp
    DisableForwarding yes
    PermitTTY no
```

CodeBlock: `/etc/ssh/sshd_config` (Linux の接続先)

`DisableForwarding yes` は、TCP、Unix ドメイン ソケット、エージェント、X11 の転送をすべて無効にします。

## sudo の設定

`exec_sudo` は、sudoers に `NOPASSWD` 設定がなくても `password` 引数でパスワードを渡せば実行できます。パスワードは `sudo` が要求したときのみ askpass 経由で渡され、実行コマンドの標準入力や操作ログには含まれません ([ツール リファレンスの exec_sudo](tools.md#exec_sudo))。askpass は、`sudo` が問い合わせるたびにパスワードを 1 行ずつ渡し (最大 3 回)、コマンドの実行中にパスワードの写しを FIFO に溜めません。改行 (`\n`、`\r`) を含むパスワードは、実行前に拒否します。  
ただし、パスワード文字列はエージェントおよび LLM サービスを経由します。パスワードを入力せずに運用する場合は、sudoers に `NOPASSWD` 規則を設定して許可コマンドを限定します。  
なお、管理ツール (`proc_kill`、`svc_status`、`svc_control`、`log_query`) の `sudo` オプションはパスワード不要の `sudo -n` のみに対応します。

### コマンドを絞って許可する (推奨)

許可するコマンドを絶対パスで列挙します。

```text
bsagent ALL=(root) NOPASSWD: /usr/bin/systemctl status *, /usr/bin/systemctl restart nginx, /usr/bin/journalctl *
```

CodeBlock: `/etc/sudoers.d/bsagent`

> [!WARNING]
> sudoers の `*` は、任意の引数に一致します。また、`systemctl` と `journalctl` は端末があるとページャーを起動するため、版や設定によっては、ページャーから root のシェルを開けるおそれがあります。許可する操作をさらに絞る場合は、`*` を使わずに引数まで固定するか、`NOPASSWD: NOEXEC:` のように `NOEXEC` を加えて、許可したコマンドが別のコマンドを起動することを防ぎます (動的リンクのコマンドだけに働きます)。引数を固定すると、管理ツールの `sudo` オプションが使う引数と一致せず、拒否されることがあります。

エージェントには `exec_run` の `argv` で `sudo -n` を呼び出させます。

```json
{"argv": ["sudo", "-n", "/usr/bin/systemctl", "restart", "nginx"]}
```

`exec_sudo` ツールは内部で `sudo -n -- sh -c '<command>'` を実行するため、特定のコマンドのみを許可した sudoers 規則では使用できません。

### すべてのコマンドを許可する

`exec_sudo` を `NOPASSWD` で使用するには `sh` の実行許可が必要となり、実質的に全 root 権限を付与することになります。検証環境など影響範囲を許容できる場合に限定してください。

```text
bsagent ALL=(root) NOPASSWD: ALL
```

CodeBlock: `/etc/sudoers.d/bsagent`

sudoers ファイルは必ず `visudo -f /etc/sudoers.d/bsagent` で編集し、構文を検証してください。

## エージェント側の承認

変更を伴うツールには `destructiveHint`、読み取り専用ツールには `readOnlyHint` 注釈が付与されています ([ツール リファレンス](tools.md#ツールの注釈))。  
エージェント側で、少なくとも次のツールは実行前に利用者の承認を必須とするよう設定してください。

- `exec_run`、`job_start`、`job_write`、`job_stop`
- `fs_edit`、`fs_write`、`fs_chmod`、`fs_move`、`fs_copy`、`fs_symlink`、`fs_remove`
- `exec_sudo`、`env_init`
- `net_request_http`、`net_exchange` (接続先から外部へリクエストを送信できるため)
- `proc_kill`、`svc_control`、`reg_write`、`reg_delete`
- `transfer_push`、`transfer_pull`、`forward_close` (`bridge` 使用時)
- `proxy_rules_update` (`bridge` で `--proxy-allow-rule-updates` を指定した場合)

エージェント側で承認設定を行えない場合や、接続先管理者として承認を強制する場合は `--confirm destructive` を指定します。  
`fs_mkdir` は新規ディレクトリを作成するのみで既存データを変更しないため、`destructiveHint: false` としています。

Claude Code の承認設定例は [利用ガイド](user-guide.md#claude-code) を参照してください。  
読み取り専用ツールであっても機密ファイルを読み取れるため、読み取り可能な範囲は OS ユーザーの権限と `--allow-read-path` で制限してください。

## 操作ログの管理

### 保存先

操作ログの既定の基準パスは次のとおりです (`--log-file` で変更可能)。  
実際の出力ファイル名は、拡張子の直前にローカル日付を挿入した形式になります (例: `audit-2026-10-31.log`)。

Table: 操作ログの既定の基準パス

| OS | 既定の基準パス |
|---|---|
| Linux | `~/.local/state/backscratcher/audit.log` (`XDG_STATE_HOME` があればその下) |
| Windows | `%LOCALAPPDATA%\backscratcher\audit.log` |

操作ログは接続ユーザーの権限で書き込まれます。エージェント自身によるログ改ざんを防ぐには、外部のログ収集基盤へ転送してください。

### 日ごとの切り替えと保持

`backscratcher` は接続先のローカル日付ごとにログ ファイルを切り替え、当日分に加えて直近 5 日分を保持し、それより古いファイルを自動削除します (logrotate 等の設定は不要です)。  
当日のファイルが `--log-max-bytes` (既定 `52428800`、50 MiB。`0` は大きさの上限なし) に達すると、同じ日の連番 (`.1` から `.5`) へ切り替えます。連番は 1 日に 5 個までで、それを超えると、当日の分でも古いものから削除します。5 日を超えた日の連番も削除します。  
1 レコードごとにファイルを開いて追記・クローズするため、複数セッションが同時に書き込んでも行が混在しません。新しく作るログ ファイルは所有者だけが読める権限です。書き込みに失敗してもツール呼び出しは失敗せず、標準エラーへ警告を 1 分に 1 回まで出力します。  
5 日、または 1 日の上限 (現在のファイルと連番 5 個) を超えて保持する場合は、外部のログ収集基盤へ転送してください。

日付なしの `audit.log` は自動削除されないため、不要であれば手動で削除してください。

### 転送と監視

操作ログは 1 行 1 レコードの JSON Lines 形式であり、rsyslog (`imfile`) や Fluent Bit 等のログ収集基盤で `audit-*.log` をそのまま取り込めます。

`jq` による抽出例は次のとおりです。

```bash
# エラーになった呼び出し
jq -c 'select(.msg == "tool_call" and .is_error)' audit-*.log

# 変更を伴うツールの呼び出し
jq -c 'select(.tool | IN("exec_run", "exec_sudo", "job_start", "job_write", "job_stop", "env_init", "fs_edit", "fs_write", "fs_chmod", "fs_mkdir", "fs_move", "fs_copy", "fs_symlink", "fs_remove", "net_request_http", "net_exchange", "proc_kill", "svc_control", "reg_write", "reg_delete"))' audit-*.log

# 接続先に書き込む転送 (bridge の transfer_push など)
jq -c 'select(.msg | IN("transfer_push", "transfer_mkdir", "transfer_symlink", "transfer_remove"))' audit-*.log
```

### 記録される内容

コマンド ライン (`command`、`argv`) とファイル パスはそのまま記録されます。  
すべてのレコードに `session_id` と `pid` が記録され、`tool_call` には `call_id` も含まれます。エラーなく終了した `result` には、`exec_run`・`exec_sudo`・`env_init` なら `exit_code`、`net_request_http` なら `status`、`fs_write` なら `bytes_written`、`fs_edit` なら `replacements` が記録されます。  
書き込み内容 (`fs_write` の `content`、`reg_write` の `data`) は長さと SHA-256 ハッシュのみ、置換文字列 (`fs_edit` の `old_string`、`new_string`) と標準入力 (`stdin`、`job_write` の `input`) は文字数のみを記録します。`net_request_http` の URL は、ユーザー情報と、資格情報らしいクエリの値を伏せます。詳細は [リファレンスの操作ログ](reference.md#操作ログ) を参照してください。

### 接続元の監査ログ

`bridge` と `session` は、手元で処理する操作 (接続の開始・終了・切断・再接続、`transfer_push` と `transfer_pull`、ポート転送の開始と終了、`proxy_rules_update`、remote-dns の開始と終了、確認の答え) を、手元の監査ログに記録します。接続先の操作ログと役割を分けています。接続先に中継するだけのツールの呼び出しは、手元には記録せず、接続先の操作ログに残ります。

Table: 手元の監査ログの既定の基準パス

| OS | 既定の基準パス |
|---|---|
| Linux | `~/.local/state/backscratcher/bridge-audit.log` (`XDG_STATE_HOME` があればその下) |
| macOS | `~/Library/Logs/backscratcher/bridge-audit.log` |
| Windows | `%LOCALAPPDATA%\backscratcher\bridge-audit.log` |

`--log-file` で保存先を変え、`--log-max-bytes` で大きさの上限を変え、`--no-log` で記録を止めます。日ごとの切り替え、5 日の保持、連番、権限、書き込みの失敗の扱いは、接続先の操作ログと同じです。秘密の値は、接続先の `--redact` と同じ規則で伏せます。記録の項目と操作の一覧は [接続元の監査ログ](client.md#接続元の監査ログ) を参照してください。

## 更新

1. 新バージョンの実行ファイルを別名で接続先へ転送します ([利用ガイドの配置](user-guide.md#接続先への配置))。
2. SHA-256 ハッシュをローカルのファイルと照合します。
3. エージェントの MCP 接続を停止します (Windows では実行中の `backscratcher.exe` を上書きできません)。
4. 実行ファイルを置き換えます。
5. `--version` で新バージョンを確認し、エージェントの接続を再開します。

初期配置、入れ替え、削除は、既定の読み取り専用の接続先でも行えます。スキル backscratcher-connect の `deploy.sh` (初期配置と入れ替え) と `uninstall.sh` (削除) は、`remote.sh` を通して SSH のコマンドで接続先を操作し、MCP を通らないため、接続先の `--allow-write` の有無の影響を受けません。MCP のツール (`transfer_push`、`fs_remove` など) で `backscratcher` を入れ替える手順は、`--allow-write` を指定した接続先でだけ使えます。

スキル backscratcher-connect の `scripts/deploy.sh` は、転送、SHA-256 の照合、実行ファイルの置き換え、起動の確認を自動で行います (手順の 1、2、4 と、5 の版の確認)。接続の停止と再開は行いません。接続先のバイナリの SHA-256 がスキルの `bin/` のものと違う場合だけ送り直し、同じ場合は転送を省きます ([利用ガイドの配置](user-guide.md#接続先への配置))。

手元の `backscratcher` (bridge と session) も、接続先と同じ版に更新します。スキル backscratcher-connect の `bin/` を更新した場合は、そこから複製した実行ファイル (`~/.local/bin/backscratcher` など) も置き換えます。片方だけを更新すると、オプションやツールの入力が合わず、起動や呼び出しが失敗することがあります。特に、プロトコル v3 (生バイナリ フレーミング) と旧版 (プロトコル v2 以前) の組み合わせはチャネル交渉時にエラーで停止するため、両端を同時に更新する必要があります (チャネルを使わない直接の MCP 接続や `--no-transfer` 単独の中継はプレーンな JSON-RPC として継続動作します)。

bridge は、接続先との初期化のあとに、自分の版と接続先の版 (`--version` と同じ文字列) を比べます。違う場合は、次の 1 行を標準エラー (session の場合は session のログ) に出力し、エージェントへの案内 (`instructions`) の末尾にも同じ内容を加えます。動作は止めません。版は文字列が一致するかだけで比べ、どちらが新しいかは判定しません。

```text
backscratcher: version mismatch: bridge <bridge の版>, target <接続先の版>; update both to the same release
```

### 改名をまたぐ更新

製品名は 2 回変更されており、`host-shell` から `remote-hands` (タグ `v20261202.0.0` から)、`remote-hands` から `backscratcher` (タグ `v20261207.0.0` から) のいずれも旧名との互換はありません。旧名の版から `backscratcher` へ更新する場合は、次の対応表に従って両端と設定を切り替えます。

Table: 改名ごとの対応

| 項目 | host-shell (`v20261129.0.0` まで) | remote-hands (`v20261202.0.0`) | backscratcher (現在) |
| --- | --- | --- | --- |
| 実行ファイル名とリリースのアーカイブ名 | `host-shell` / `host-shell.exe`、`host-shell-mcp-<version>-bin.{tar.gz,zip}` | `remote-hands` / `remote-hands.exe`、`remote-hands-mcp-<version>-bin.{tar.gz,zip}` | `backscratcher` / `backscratcher.exe`、`backscratcher-mcp-<version>-bin.{tar.gz,zip}` |
| 環境変数の接頭辞 | `HOST_SHELL_*` | `REMOTE_HANDS_*` | `BACKSCRATCHER_*` |
| 操作ログの保存先 (Linux / Windows) | `$XDG_STATE_HOME/host-shell/audit.log` (既定 `~/.local/state/host-shell/audit.log`) / `%LOCALAPPDATA%\host-shell\audit.log` | `$XDG_STATE_HOME/remote-hands/audit.log` (既定 `~/.local/state/remote-hands/audit.log`) / `%LOCALAPPDATA%\remote-hands\audit.log` | `$XDG_STATE_HOME/backscratcher/audit.log` (既定 `~/.local/state/backscratcher/audit.log`) / `%LOCALAPPDATA%\backscratcher\audit.log` |
| セッションの状態の保存先 (Linux / Windows) | `$XDG_RUNTIME_DIR/host-shell/sessions` (未設定時は一時ディレクトリの `host-shell-<uid>/sessions`) / `%LOCALAPPDATA%\host-shell\sessions` | `$XDG_RUNTIME_DIR/remote-hands/sessions` (未設定時は一時ディレクトリの `remote-hands-<uid>/sessions`) / `%LOCALAPPDATA%\remote-hands\sessions` | `$XDG_RUNTIME_DIR/backscratcher/sessions` (未設定時は一時ディレクトリの `backscratcher-<uid>/sessions`) / `%LOCALAPPDATA%\backscratcher\sessions` |
| SSH パスワードの保存先 (Linux / Windows) | `~/.config/host-shell/ssh-passwords` (`$XDG_CONFIG_HOME` 優先) / `%AppData%\host-shell\ssh-passwords` | `~/.config/remote-hands/ssh-passwords` (`$XDG_CONFIG_HOME` 優先) / `%AppData%\remote-hands\ssh-passwords` | `~/.config/backscratcher/ssh-passwords` (`$XDG_CONFIG_HOME` 優先) / `%AppData%\backscratcher\ssh-passwords` |
| 接続先への既定の配置先 (connect スキルの `deploy.sh`) | Linux: `/tmp/host-shell-<uid>/host-shell`、`.local/bin/host-shell` / Windows: `%TEMP%/host-shell/host-shell.exe`、`%LOCALAPPDATA%/Programs/host-shell/host-shell.exe` | Linux: `/tmp/remote-hands-<uid>/remote-hands`、`.local/bin/remote-hands` / Windows: `%TEMP%/remote-hands/remote-hands.exe`、`%LOCALAPPDATA%/Programs/remote-hands/remote-hands.exe` | Linux: `/tmp/backscratcher-<uid>/backscratcher`、`.local/bin/backscratcher` / Windows: `%TEMP%/backscratcher/backscratcher.exe`、`%LOCALAPPDATA%/Programs/backscratcher/backscratcher.exe` |
| スキルの配置先 | `.agents/skills/host-shell-{connect,cli,code-server,vscode-remote-ssh,coding-agents}` | `.agents/skills/remote-hands-{connect,cli,code-server,vscode-remote-ssh,coding-agents}` | `.agents/skills/backscratcher-{connect,cli,code-server,vscode-remote-ssh,coding-agents}` |
| code-server スキルの導入先 (接続先) | `~/.local/lib/host-shell-code-server`、`~/.local/share/host-shell-code-server`、`~/.config/host-shell-code-server` | `~/.local/lib/remote-hands-code-server`、`~/.local/share/remote-hands-code-server`、`~/.config/remote-hands-code-server` | `~/.local/lib/backscratcher-code-server`、`~/.local/share/backscratcher-code-server`、`~/.config/backscratcher-code-server` |
| VS Code Remote - SSH スキルの導入先 (接続先) | `~/.local/share/host-shell-vscode-remote-ssh`、`~/.vscode-server/host-shell-cli` | `~/.local/share/remote-hands-vscode-remote-ssh`、`~/.vscode-server/remote-hands-cli` | `~/.local/share/backscratcher-vscode-remote-ssh`、`~/.vscode-server/backscratcher-cli` |
| MCP の登録名の例とヘルプのリソース URI | 例 `host-shell`、`host-shell://help/...` | 例 `remote-hands`、`remote-hands://help/...` | 例 `backscratcher`、`backscratcher://help/...` |
| 名前解決アダプターのファイル名 (配布物 / 接続先配置名) | `libhostshell_dns-linux-<arch>.so` / `libhostshell_dns.so` | `libremotehands_dns-linux-<arch>.so` / `libremotehands_dns.so` | `libbackscratcher_dns-linux-<arch>.so` / `libbackscratcher_dns.so` |
| チャネルのメソッドの接頭辞 (`version` は変わらず `1`) | `host-shell/channel/` | `remote-hands/channel/` | `backscratcher/channel/` |
| スキルの環境変数の略称 (code-server / VS Code Remote - SSH) | `HSCS_*` / `HSVR_*` | `HSCS_*` / `HSVR_*` | `BSCS_*` / `BSVR_*` |

改名をまたぐ更新は、次の手順で行います。

1. **両端の同時の更新**: チャネルのメソッドの接頭辞が異なるため、エージェント側 (`bridge` や `session`) と接続先 (`--mcp`) の片方だけを更新すると接続できません。実行中の MCP 接続と常駐セッションをすべて停止し、手元と接続先の両方に `backscratcher` の実行ファイル (Linux 接続先では名前解決アダプター `libbackscratcher_dns.so` を含む) を配置します。`authorized_keys` の `command=` や `sshd_config` の `ForceCommand` で起動コマンドを固定している場合は、パスと実行ファイル名も書き換えます。
2. **MCP の再登録**: エージェントから旧名の MCP サーバー登録を削除し、`backscratcher` の実行ファイルと新しい登録名で再登録します。エージェント側の承認設定やヘルプのリソース URI (`backscratcher://help/...`) を旧名で参照している設定も書き換えます。
3. **環境変数の変更**: 旧名 (`HOST_SHELL_*`、`REMOTE_HANDS_*`) やスキルの旧略称 (`HSCS_*`、`HSVR_*`) は読まれません。シェルの設定、MCP 登録設定、ラッパー スクリプト、CI などの環境変数を `BACKSCRATCHER_*`、`BSCS_*`、`BSVR_*` へ書き換えます。
4. **保存先の移動または再登録**:
    - **操作ログ**: 既存のログを引き継ぐ場合は、旧保存先の `audit-*.log` を新しい保存先へ移動し、外部のログ収集基盤 (rsyslog、Fluent Bit など) の取り込みパスも変更します。
    - **セッション**: 旧版の常駐セッションを停止し、`backscratcher session start` で起動し直します (状態ファイルとソケットは新しい保存先に作られるため、移動は不要です)。
    - **SSH パスワード**: Linux・macOS では旧保存先のファイル一式を新しい保存先へ移動する (権限を本人専用に保つ) か、`backscratcher ssh-pass set` で再登録します。Windows では DPAPI の保護に製品名を含むエントロピを使うため、旧保存先から移動したファイルは復号できません。`backscratcher ssh-pass set` で再登録してください。
5. **古い配置物の削除**: `backscratcher` での接続と動作を確認したあと、手元と接続先に残った旧名の配置物を削除します。対象は旧名の実行ファイル (`~/.local/bin/` や接続先の既定の配置先)、旧名の名前解決アダプター (`libhostshell_dns.so`、`libremotehands_dns.so`)、旧名のスキル ディレクトリ (`.agents/skills/host-shell-*`、`.agents/skills/remote-hands-*`)、旧名のセッション・パスワードの保存先、および code-server・VS Code Remote - SSH スキルの旧導入先ディレクトリです。

## 運用前の確認項目

- [ ] エージェント専用の OS ユーザーと SSH 鍵を作成した
- [ ] 専用ユーザーのファイル読み書き権限を確認した
- [ ] 必要な制限オプション (`--allow-write` の要否、`--tools`、`--allow-path` など) を決定した
- [ ] sudoers の許可対象を必要なコマンドのみに限定した
- [ ] `authorized_keys` の `command=` または `sshd_config` の `ForceCommand` で起動コマンドと制限オプションを固定した
- [ ] SSH の各段に `-T` を指定し、非対話シェルが標準出力へ不要な出力を行わないことを確認した
- [ ] エージェント側で変更系ツールの実行前承認を設定した
- [ ] 操作ログの保存先と、長期保持が必要な場合の外部転送を設定した

## 検証済みの範囲

Table: 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| 制限オプション (`--allow-write` の有無、`--tools`、`--allow-path`、`--allow-read-path`、`--allow-command`、`--deny-command`、`--allow-host`、`--unset-env`、`--confirm`、`--redact`) と操作ログ | 検証済 | 自動テスト (`internal/policy`、`internal/server`、`internal/audit`)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)) |
| `--deny-private` (既定は制限しない)、`--proxy-deny-private`、`--forward-local-deny-private`、`--remote-dns-allow-host`、`--remote-dns-deny-host`、`--log-max-bytes`、`fs_read` の base64 への `--redact` (経路によらない) | 検証済 | 自動テスト (`internal/policy`、`internal/audit`、`internal/clientproxy`、`internal/forward`、`internal/remotedns`、`internal/bridge`、`internal/tools`)。CI の行列は上の行と同じ |
| `--allow-command` の間の `env` と `env_init` の制限、`--init-command` の `PATH` を基準にした `argv` の解決先の検証、`--confirm` の 1 回限りのトークン、`--redact` のエラー メッセージと base64 出力への適用、`exec_sudo` の askpass の渡し方 | 検証済 | 自動テスト (`internal/policy`、`internal/proc`、`internal/askpass`、`internal/tools`、`internal/server`)。Linux (WSL2、amd64)、Go 1.27.5。Windows と macOS では未実行 |
| Windows の `reg_read` の `REG_BINARY` の base64 出力への `--redact` の適用 | 未検証 | Windows 向けのクロス コンパイルと静的検査のみ |
| パスワードが必要な `exec_sudo` (認証、タイムアウト、キャンセル、`use_pty` の有無) | 検証済 | CI (GitHub Actions の `ubuntu-latest`) |
| `authorized_keys` の `command=` や `sshd_config` の `ForceCommand` による起動コマンド固定 | 検証済 | Podman コンテナー (Oracle Linux 10.2、OpenSSH 9.9p1、backscratcher v20261208.0.0 linux-amd64) へ WSL2 から `ssh -T` と `session start --no-transfer` で接続。既定の読み取り専用 (`command=` は `--redact` も) に固定し、クライアントから別のオプションやコマンドを指定しても固定したコマンドで起動し、`fs_write`・`exec_run` が非公開で `fs_read` が使えることを確認 |
| 読み取り専用 (`--allow-write` なし) や `--tools` で `env_init` と `env_clear` を非公開にした構成での起動時の初期化失敗 | 検証済 | 自動テスト (インメモリの MCP 接続)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)) と Linux (WSL2) |
| `--max-jobs` (既定 32。実行中の `job_start`、疑似端末を含む、終了済みは除外) と `--max-exec` (既定 16。実行中の `exec_run`・`exec_sudo`、調査ツール内部の固定コマンドは除外)。`0` は無制限で、上限時は待たずにエラーを返す | 検証済 | 自動テスト (`internal/config`、`internal/jobs`、`internal/tools`、`cmd/backscratcher`)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)) |

## 制限

- 起動オプションによる制限はツール引数の検査であり、OS の権限境界ではありません。強固な境界は専用 OS ユーザー、ファイル権限、sudoers で設計してください。
- `--deny-command` はコマンド ライン文字列の正規表現照合であり表記の変更で回避できるため、セキュリティ境界にはなりません。
- `--confirm` は MCP の elicitation に対応したクライアント、または前面で起動した `backscratcher session` が必要です。
- `--redact` は既知パターンの機密情報のみを伏せ字化します。機密ファイルは OS のファイル権限で保護してください。
- `--allow-command` による環境変数の制限は、許可した名前が指す実行ファイルの差し替えを防ぐもので、OS の権限境界ではありません。シェルを許可した場合は、シェルの中で環境変数を設定できます。
- 読み取り専用と `--tools` は、クライアント経由 HTTP プロキシ、ポート転送、`remote-dns` の通信を制限しません。`--deny-private`、`--proxy-deny-private`、`--forward-local-deny-private`、`--remote-dns-allow-host`、`--remote-dns-deny-host` は既定では無効です。指定しない限り、ループバック、プライベート アドレス、閉鎖網の固定 IP、任意の名前解決を拒否しません。
- 操作ログは接続ユーザーの権限で書き込まれ、当日分と直近 5 日分、および `--log-max-bytes` (既定 50 MiB) を超えて切り替えた同じ日の連番 (`.1` から `.5`) を保持します。書き込みに失敗してもツール呼び出しは失敗しません。改ざん防止や長期保持には外部ログ収集基盤への転送が必要です。
- `exec_sudo` を `NOPASSWD` で使うには `sh` の実行許可が必要になり実質的に全 root 権限を与えます。管理ツールの `sudo` オプションは `sudo -n` のみに対応します。
