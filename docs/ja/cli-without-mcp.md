# MCP を登録できないエージェントからの CLI での利用

> [!NOTE]
> この文書が正本です。英訳は [../en/cli-without-mcp.md](../en/cli-without-mcp.md) にあります。内容が一致しない場合は日本語版が優先されます。

MCP サーバーを登録できないエージェントから、シェルのコマンドだけで `backscratcher` のツールを使う方法を説明します。  
接続元で `backscratcher session start` を起動しておくと、エージェントは `backscratcher call TOOL ...` と `backscratcher tools` で、MCP で登録した場合と同じツール (`exec_run`、`job_*`、`fs_*`、`transfer_*`、`forward_*` など) を呼び出せます。

```bash
backscratcher session start --detach -- ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
backscratcher tools
backscratcher call sys_get_info
backscratcher session stop
```

`exec_run` やジョブの例では、コマンド実行を許可した別のセッションを使います。権限を確認した上で、接続先に `--allow-write` を指定してください。

```bash
backscratcher session start --detach --session dev -- ssh -T target /tmp/backscratcher-1000/backscratcher --mcp --allow-write
backscratcher call exec_run --session dev command='uname -a'
backscratcher session stop --session dev
```

スクリプトから失敗を判定する場合は `backscratcher call sys_get_info --json-errors` を使います。終了コードと [エラーの分類](reference.md) を併せて確認してください。

> [!IMPORTANT]
> 使う前に、組織のポリシーがシェル経由での接続先の操作を許していることを確認してください。MCP を禁じる規則の趣旨は「MCP サーバーの登録の禁止」とは限らず、「エージェントから他の機械を操作することの禁止」である場合があります。その場合は、この方法も規則の趣旨に反します。

## 使いどころ

- 組織のポリシーやエージェントの設定で MCP サーバーの登録が無効になっているが、エージェントはシェルのコマンドを実行できる場合
- MCP に対応していないエージェントやスクリプトから、`backscratcher` のツールを使う場合

シェルを使えず、ファイルの読み書きしかできないエージェントは対象外です。

## 構成

```mermaid
flowchart LR
    A["エージェント<br/>(シェル)"] -->|"backscratcher call / tools<br/>(呼び出しごとのプロセス)"| C["backscratcher call"]
    C -->|"Unix ドメイン ソケット<br/>(MCP)"| S["backscratcher session<br/>(接続元で常駐)"]
    S -->|"標準入出力 (1 本の SSH)"| T["接続先<br/>backscratcher --mcp"]
```

Figure: セッションと CLI の構成

- **セッション** (`backscratcher session start`): 接続元で常駐し、接続先との接続を保ちます。中身は `backscratcher bridge` と同じで、ファイル転送、ポート転送、クライアント経由 HTTP プロキシ、名前解決の中継も同じように使えます。
- **CLI** (`backscratcher call`、`backscratcher tools`): エージェントがシェルから実行するたびに、ソケットでセッションに接続し、ツールを 1 回呼び出して終了します。

`backscratcher` の内部 (CLI とセッションの間、セッションと接続先の間) は MCP で通信します。  
接続先には、MCP で登録する場合と同じ `backscratcher --mcp` を配置します。

セッションを終了すると接続先との接続が閉じます。  
MCP で登録した場合と同じく、接続先の `backscratcher` は、開始したコマンドとジョブ、ポート転送、プロキシを可能な限り終了させます ([接続中だけ動作する](user-guide.md#接続中だけ動作する))。

## 手順

### 接続先の準備

接続先への配置と経路の確認は、MCP で登録する場合と同じです ([利用ガイド](user-guide.md))。`backscratcher-connect` スキルを使う場合は、最後の段階で「CLI で利用する」を選ぶと、`backscratcher-cli` スキルへ進みます。

接続元の `backscratcher` には、接続元の OS 用の実行ファイルを使います。  
実行ファイルは、`make dist` で作る `dist/` か、リリース アーカイブに含まれています。

### セッションの開始

`backscratcher bridge` の登録コマンドの `bridge` を `session start` に置き換えます。`bridge` のオプションは `--` の前、接続先のオプションは `--mcp` の後に書きます。

フォアグラウンドで起動する場合 (`--detach` を付けない場合) は、次のように実行します。  
セッションは端末を占有し、Ctrl+C で終了します。

```bash
backscratcher session start -- ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
```

切り離して起動する場合は、`--detach` を付けて実行します。  
接続できた時点で、状態を JSON で出力して戻ります。

```bash
backscratcher session start --detach -- ssh -T -o BatchMode=yes target /tmp/backscratcher-1000/backscratcher --mcp
```

Table: セッションの起動の形

| 起動の形 | 使う場面 |
| --- | --- |
| フォアグラウンド | SSH のパスワードや多要素認証を端末で入力する経路。接続先が `--confirm` を使う場合 ([確認が必要なツール](#確認が必要なツール)) |
| `--detach` | 鍵認証、または [`backscratcher ssh-pass`](ssh-password.md) で保存したパスワードで接続できる経路。エージェントがセッションの開始から行う場合 |

切り離したセッションには端末がないため、パスワードの入力はできません。  
接続に失敗した場合は、セッションのログを標準エラーに出力して終了コード 1 で終了します。

切り離したセッションの出力は、セッションのディレクトリの `NAME.log` に記録されます。  
フォアグラウンドのセッションはログを作成しません。  
セッションが終了しても `NAME.log` は残ります。  
同じ名前で `session start --detach` を再び実行すると、既存の `NAME.log` を `NAME.log.1` へ改名してから新しい `NAME.log` を作成します。  
古い `NAME.log.1` は置き換えられ、直前のログが 1 つ残ります。  
改名に失敗した場合は `NAME.log` を切り詰めて開始を続けます。  
ログの内容は `backscratcher session logs` で読みます。

接続先への接続には、`--connect-timeout DURATION` (既定 `60s`、`0` で無制限) の時間制限があります。  
フォアグラウンドと `--detach` のどちらでも、時間内に接続できなければ `session "NAME" did not connect within DURATION` で終了します。  
接続中のセッションの状態は `connecting` です。  
接続中のセッションへの `backscratcher call` と `backscratcher tools` は、待たずに `session "NAME" is connecting to the target` のエラーで終了します (終了コード 4)。  
`backscratcher session stop` は、接続中のセッションも接続を取り消して終了させます。

`--reconnect` を付けると、接続の確立後に接続先との接続が切れたとき、セッションが `COMMAND` を起動し直します。  
その間の `session status` の `state` は `reconnecting` で、`call` は `target disconnected; reconnecting` を含むエラーで終了します。  
再接続で元に戻る状態と、ジョブのように戻らない状態は、[再接続](client.md#再接続---reconnect) を参照してください。

セッションは、接続元で処理する操作を [接続元の監査ログ](client.md#接続元の監査ログ) (`--log-file`、`--no-log`) に記録します。

コマンドが終わると、そのコマンドが起動したプロセスもすべて終了させるシェルを使うエージェントがあります。  
この場合、エージェントが `--detach` で開始したセッションも、開始に使ったコマンドとともに終了します。  
Codex の sandbox (`workspace-write`) がこの動作です。  
このようなエージェントを使う場合は、利用者が自分の端末でセッションを開始してください。

`session start` は `--profile NAME` を受け付けます。  
接続先ごとの `COMMAND` と `bridge` のオプションを書いたプロファイルを使うと、長いコマンドを繰り返さずに済みます ([接続先のプロファイル](client.md#接続先のプロファイル-profile))。  
`--detach` では、プロファイルを読み込んだ内容で切り離したセッションを起動します。

### ツールの一覧と使い方

```bash
backscratcher tools                        # ツール名と説明の最初の文
backscratcher tools --instructions         # 接続先の OS、シェル、文字コード、上限、有効な機能
backscratcher tools --schema fs_read      # 説明の全文と入力スキーマ (JSON)
backscratcher call help_get topic=commands # 接続先の詳しい説明
```

### ツールの呼び出し

`backscratcher call` の直後にツール名を書き、オプションと引数を続けます。

```bash
backscratcher call exec_run command='ls -la /var/log'
backscratcher call exec_run argv=sh argv=-c argv='echo "$HOME"'
backscratcher call fs_write path=/tmp/app.conf content=@app.conf
backscratcher call exec_run --json - <<'EOF'
{"command": "Get-ChildItem 'C:\\Program Files' | Select-Object -First 5", "shell": "powershell"}
EOF
```

Table: 引数の渡し方

| 形 | 意味 |
| --- | --- |
| `KEY=VALUE` | 入力スキーマの型に変換します。文字列はそのまま、整数・数値・真偽値 (`true`、`false`) はその型に、配列とオブジェクトは JSON として解釈します。文字列の配列は、同じキーを繰り返すと 1 要素ずつ追加します |
| `KEY=@FILE` | 接続元のファイルの内容を値にします。キーの型が文字列なら内容をそのまま、それ以外は JSON として解釈します。`@` で始まる文字列そのものは `@@` と書きます |
| `KEY=@-` | 標準入力の内容を値にします。扱いは `KEY=@FILE` と同じです。1 回の呼び出しで 1 つのキーだけに使え、`--json -` とは併用できません。`-` という名前のファイルは `@./-` と書きます |
| `KEY:=JSON` | 値を JSON として読み、入力スキーマの型 (配列、オブジェクト、数値、整数、真偽値、文字列) と照合します。`KEY:=@FILE` と `KEY:=@-` も使えます。同じキーでの `KEY=VALUE` との混在と、同じキーの `KEY:=` の繰り返しは、引数の誤りです |
| `--json FILE` | 引数全体を JSON オブジェクトとしてファイルから読みます。`-` は標準入力です。`KEY=VALUE` で同じキーを指定した場合は `KEY=VALUE` を優先します |

`KEY=@FILE` で渡すファイルは、UTF-8 のテキストに限ります。  
UTF-8 として不正なファイルは、送信せずに引数の誤り (終了コード 2) で拒否します。  
バイナリ ファイルは、`transfer_push` で送るか、base64 にして `content_encoding=base64` と渡してください。

入力スキーマにないキーや型に変換できない値は、ツールを呼び出さずにエラーにします (使えるキーを表示します)。  
`--json` と `KEY=VALUE` を合わせた引数は、送信の前にツールの入力スキーマ全体 (必須の引数、型、未知のキーなど) で検査します。  
検査器は、接続先の MCP サーバーと同じもの (`github.com/google/jsonschema-go`) です。  
合わない場合は、ツールを呼び出さずに理由を標準エラーに出力し、終了コード 2 で終了します。

JSON の数値は値のとおりに読み、整数は桁を落とさずに渡します。  
引用符を含む値 (PowerShell のコマンド、JSON、スクリプト) は、接続元のシェルの引用符の規則で壊れないよう `--json -` と標準入力で渡してください。

Table: backscratcher call のオプション

| オプション | 意味 |
| --- | --- |
| `--session NAME` | 使うセッション。省略時は環境変数 `BACKSCRATCHER_SESSION`、それもなければ `default`。複数回指定すると、複数のセッションで読み取りのツールを呼び出す ([複数のセッションでの呼び出し](#複数のセッションでの呼び出し)) |
| `--json FILE` | 引数全体を JSON オブジェクトとして読み込む (`-` は標準入力。詳細は上記の「引数の渡し方」) |
| `--quiet` | 進捗とログを標準エラーに出力しない |
| `--pretty` | 結果の JSON を、空白 2 つで字下げして出力する。HTML のエスケープはしない (`tools --schema` と同じ) |
| `--field KEY` | 構造化された結果の最上位のキー `KEY` の値だけを出力する。値が文字列なら引用符なしでそのまま出し、末尾に改行がなければ 1 つ加える。ほかの型は JSON で出力する (`--pretty` と併用すると字下げする) |

構造化された結果は、ツールが返した JSON を 1 行で標準出力に出力します。テキストだけの結果 (`help_get` など) は、テキストをそのまま出力します。  
MCP で登録した場合にエージェントが受け取る内容と同じです。  
進捗は標準エラーに出力します。

`--pretty` と `--field` は出力の形だけを変え、ツールの呼び出しと `--json` で渡す引数、進捗とログの出力は変えません。

```bash
backscratcher call sys_get_info --pretty                # 字下げした JSON
backscratcher call exec_run --field stdout command='uname -a'   # stdout の文字列だけ
backscratcher call fs_stat --field size path=/etc/hosts         # 数値は JSON のまま
```

`--field` は、結果にテキストだけがあり構造化された結果がない場合と、結果に `KEY` がない場合に、何も出力せず終了コード 1 で終了します。  
理由を標準エラーに出力し、キーがない場合は結果にある最上位のキーを示します。  
結果を受け取った後の失敗のため、使い方の誤り (終了コード 2) ではありません。  
ツールがエラーを返した場合は、`--field` を使わず、通常どおり内容を標準エラーに出力して終了コード 1 で終了します。

Table: backscratcher call の終了コード

| 終了コード | 意味 |
| --- | --- |
| 0 | 成功。`exec_run` が実行したコマンド自体の終了コードは、結果の `exit_code` で確認する |
| 1 | ツールがエラーを返した (内容を標準エラーに出力)。`--field` で、結果がテキストだけか、結果にキーがない |
| 2 | 使い方の誤り (未知のツール、入力スキーマに合わない引数を含む。ツールは呼び出さない) |
| 4 | セッションに接続できない、または呼び出しの途中でセッションか接続先との接続が切れた |
| 5 | 割り込みで中断 (接続先の処理はキャンセルされる) |

- `backscratcher call` を Ctrl+C で中断した場合や、エージェントのシェルの実行時間の上限でプロセスが終了させられた場合は、接続先の処理もキャンセルされます。
- 時間のかかる処理には、次のどちらかの方法を使ってください。
    - `job_start` で開始し、`job_read` の `wait_sec` (と `until`) を指定して接続先で待つ。
    - `exec_run` の `timeout_sec` を、エージェントのシェルの上限より短く指定する。
- 複数の `backscratcher call` を同時に実行できます。進捗は、要求した `backscratcher call` にだけ届きます。
- `transfer_push` と `transfer_pull` の接続元のパスは、`backscratcher call` を実行したディレクトリからの相対パスです。

### ツールの一覧の保持

セッションは、接続先から取得したツールの一覧 (`tools/list` の結果) を保持し、`call` と `tools` の問い合わせに保持した結果で答えます。  
接続先への問い合わせは、一覧を破棄した後の最初の問い合わせだけです。  
最初の一覧は、セッションが接続先へ接続したときに取得します。  
一覧は次のときに破棄し、次の問い合わせで取得し直します。

- 接続先が `notifications/tools/list_changed` を送ったとき
- 再接続したとき (`--reconnect`)

`call` と `tools` は常にセッション (`--session NAME`、環境変数 `BACKSCRATCHER_SESSION`、どちらもなければ `default`) を通すため、すべての呼び出しが保持の対象です。  
保持した結果で答えた場合も、`call` と `tools` の出力は、接続先へ問い合わせた場合と変わりません。  
保持した結果を使ったか、取得し直したか、破棄したかは、`session start --verbose` を指定したときだけ、セッションのログ (フォアグラウンドではセッションの標準エラー、`--detach` では `NAME.log`) に記録します。

### シェルの補完

`backscratcher completion bash|zsh|fish|powershell` は、そのシェルの補完のスクリプトを標準出力に出力します。  
シェルの指定がない場合と未知のシェルは、使い方の誤り (終了コード 2) です。  
候補は、スクリプトが呼び出す隠しサブコマンド `backscratcher __complete` が出力します。  
候補は次のとおりです。

Table: 補完の候補

| 位置 | 候補 |
| --- | --- |
| サブコマンド | `backscratcher` と `session` などの子コマンドの名前 |
| `-` で始まる語 | そのサブコマンドのオプション (`--session` など。各サブコマンドのヘルプに出るオプションと同じ) |
| `call` の直後、`tools` の引数 | ツールの名前 |
| `call TOOL` の後 | ツールの引数のキー (`KEY=`。指定済みのキーは除く) |

ツールの名前とキーは、`call` と同じ規則で選ぶセッションが動いていれば、そのセッションのツールの一覧から出力します。  
セッションは、`--session NAME`、環境変数 `BACKSCRATCHER_SESSION`、どちらもなければ `default` の順に選びます。  
`--session NAME` が複数ある場合は、最初のものを使います。  
セッションが動いていないか、0.4 秒以内に応答しない場合は、`backscratcher` に組み込まれたツールの一覧 (接続先のすべてのグループと OS のツールと、`bridge` が加えるツールの名前) から出力します。  
補完のためにセッションを開始することはありません。  
候補がない場合は、シェルのファイル名の補完に任せます。

各シェルでの読み込みの手順は次のとおりです。

Table: 補完の読み込み

| シェル | 手順 |
| --- | --- |
| bash | `~/.bashrc` に `source <(backscratcher completion bash)` を記述する |
| zsh | `~/.zshrc` の `compinit` の後に `source <(backscratcher completion zsh)` を記述する |
| fish | `backscratcher completion fish > ~/.config/fish/completions/backscratcher.fish` を 1 回実行する |
| PowerShell | `$PROFILE` に `backscratcher completion powershell \| Out-String \| Invoke-Expression` を記述する |

`backscratcher` が `PATH` にある必要があります。  
PowerShell の補完は `backscratcher` と `backscratcher.exe` に働きます。

### ビルド ツールの環境の取り込み

セットアップ スクリプトが設定する環境変数を複数の呼び出しで使うには、`backscratcher session start` の後、ビルドの前に同じセッションで `env_init` を呼び出します。  
PowerShell から JSON を渡す場合は `--json -` を使います。

```powershell
@'
{"shell":"cmd","command":"call \"C:\\BuildTools\\VC\\Auxiliary\\Build\\vcvars64.bat\"","cwd":"C:\\src","timeout_sec":120}
'@ | backscratcher call env_init --json -
@'
{"argv":["cl","/nologo","example.c"]}
'@ | backscratcher call exec_run --json -
```

同じ名前のセッションを使うすべての `backscratcher call` で環境を共有します。  
`env_init` は成功時に前の環境を置き換え、失敗時は前の環境を保ちます。  
消去するには `backscratcher call env_clear` を呼び出し、接続と環境を終了するには `backscratcher session stop` を使います。

セッションの開始時に取り込むには、`session start` の接続先コマンドの `--mcp` の後に [起動時の初期化](session-env.md#起動時の初期化) のオプション (`--init-shell`、`--init-command`) を加えます。  
最初の `exec_run` は初期化の完了を待ちます。  
`--init-shell` と `--init-command` の値は、経路上のすべてのシェルで 1 つの引数に保たれるように引用符で囲んでください。  
エージェントには、どのスクリプトを実行するかを利用者に確認し、パスを推測しないよう指示してください。  
詳細は [セッション環境](session-env.md) を参照してください。

### 複数のセッション

接続先ごとに名前を付けて開始し、`--session` または `BACKSCRATCHER_SESSION` で選びます。

```bash
backscratcher session start --detach --session web -- ssh -T web /tmp/backscratcher-1000/backscratcher --mcp
backscratcher session start --detach --session db -- ssh -T db /tmp/backscratcher-1000/backscratcher --mcp
backscratcher call fs_read --session web path=/etc/hosts
BACKSCRATCHER_SESSION=db backscratcher call sys_get_info
```

名前に使える文字は英数字、`.`、`_`、`-` で、長さは 1〜32 文字です。

#### 複数のセッションでの呼び出し

`backscratcher call` は `--session NAME` を複数回指定できます (`--session web --session db`)。  
`--session=web,db` のようにコンマで区切る書き方は受け付けません。  
この場合は、コンマを含む 1 つの名前として扱い、その名前のセッションがなければ終了コード 4 で終了します。  
複数回指定した場合、同じ名前の繰り返しと空の名前は、使い方の誤り (終了コード 2) です。

複数のセッションで呼び出せるのは、読み取りのツール (ツールの注釈 `readOnlyHint` が真のもの。`sys_get_info`、`fs_read`、`job_read` など) に限ります。  
書き込みや実行を伴うツールを複数のセッションで同時に呼び出すと、セッション名の指定の誤りや引数の誤りのまま、多くの接続先を一度に変更してしまうためです。  
読み取りは繰り返しても害がないため、横断して呼び出せます。  
接続先を変更するツールは、セッションを 1 つ指定して呼び出してください。  
`tools` の `--session` は 1 つだけです。

```bash
backscratcher call sys_get_info --session web --session db --pretty
backscratcher call fs_read --session web --session db --field content path=/etc/hosts
```

2 つ以上のセッションを指定した場合は、次の順に処理します。

1. **準備**: 各セッションへの接続、ツールの確認、引数の変換と検査を並列に行います。
2. **準備の結果の確認**: ツールがどれかのセッションにない場合、どれかのセッションで `readOnlyHint` が真でない場合、引数が入力スキーマに合わない場合は、どのセッションでもツールを呼び出さず、使い方の誤り (終了コード 2) で終了します。
3. **呼び出し**: すべてのセッションの準備ができた後に、セッションごとのツールの呼び出しを並列に行います。一部のセッションが失敗しても、ほかのセッションの呼び出しは止めません。
4. **出力**: 結果は、セッションの名前をキーとする 1 つの JSON オブジェクトとして、標準出力に 1 行で出力します (キーは名前順)。値は、1 つのセッションで呼び出したときに出力される JSON と同じです。結果にテキストだけがあり構造化された結果がない場合は、テキストの JSON 文字列です。失敗したセッション (ツールのエラーを含む) の値は `{"error": "..."}` です。

並列の処理、入出力、オプションは次のように扱います。

- **同時に処理する数**: 準備と呼び出しのどちらも 8 までで、これを超える分は空きを待ちます。
- **標準入力**: 標準入力から読む引数 (`--json -`、`KEY=@-`) は 1 回だけ読み、すべてのセッションで共有します。
- **進捗とログ**: 行の先頭にセッションの名前 (`[web] `) を付けて標準エラーに出力します。
- **`--pretty`**: オブジェクト全体を字下げします。
- **`--field KEY`**: 各セッションの値に適用します。文字列は、改行を加えずに JSON の文字列として入れます。キーのないセッションは `{"error": "..."}` になります。

Table: 複数のセッションでの backscratcher call の終了コード

| 終了コード | 意味 |
| --- | --- |
| 0 | すべてのセッションで成功 |
| 1 | どれかのセッションで失敗 (ツールのエラー、`--field` のキーがない場合、呼び出しの失敗)。成功したセッションの値も出力する |
| 2 | 使い方の誤り (ツールがないセッション、読み取りでないツール、引数の誤り)。どのセッションも呼び出さない。2 と 4 が同時に起きた場合は 2 |
| 4 | どれかのセッションがない、または接続できない。どのセッションも呼び出さない |
| 5 | 中断 |

### セッションの状態と終了

```bash
backscratcher session status [--session NAME]   # 状態を JSON で出力
backscratcher session list                   # 動作中のセッションを 1 行に 1 つ JSON で出力
backscratcher session stop [--session NAME]     # 終了を要求し、終了するまで待つ
backscratcher session logs [--session NAME] [--previous] [--tail N] [--follow]  # 切り離したセッションのログをそのまま出力
```

状態の JSON のフィールドは、クライアント サブコマンド リファレンスの [シェルからの利用](client.md#シェルからの利用-sessioncalltools) にある「セッションの状態の JSON」の表のとおりです。

`backscratcher session logs` は、切り離したセッションの `NAME.log` を記録されたとおりに標準出力へ出力します。  
セッションが動いていなくても読めます。  
`--previous` は直前のログ `NAME.log.1` を出力します。  
ログがない場合は、標準エラーに `no log of session "NAME"` (`--previous` では `no previous log of session "NAME"`) を出力して終了コード 1 で終了します。  
`--session` を省いたときの名前は、`status` と `stop` と同じです (`BACKSCRATCHER_SESSION`、なければ `default`)。

`--tail N` はログの末尾の `N` 行だけを出力します。  
行は改行 (`\n`) で区切り、末尾に改行のない行も 1 行に数えます (`tail -n` と同じ)。  
ログが `N` 行以下なら全体を出力します。  
`N` は 0 以上の整数で、負の値と整数でない値は使い方の誤り (終了コード 2) です。  
`--previous` と組み合わせられます。

`--follow` はログを出力した後 (`--tail` があればその分を出力した後)、追記を出力し続けます。  
セッションが終了したら、残りの追記を出力して終了コード 0 で終了します。  
終了は `session status` と同じくセッションのソケットへの問い合わせで判定し、約 200 ミリ秒ごとに追記の確認と合わせて確かめます。  
セッションが動いていない場合は、今のログを出力してすぐに終了コード 0 で終了します。  
セッションの状態を確かめられない場合 (`session status` が失敗する場合) は、そのエラーを標準エラーに出力して終了コード 1 で終了します。  
Ctrl+C では終了コード 5 で終了します。  
`--tail 0 --follow` は追記だけを出力します。  
`--follow` と `--previous` は同時に指定できません (使い方の誤り、終了コード 2)。

作業が終わったらセッションを終了してください。セッションは次のいずれかで終了します。

- `backscratcher session stop`
- フォアグラウンドのセッションでの Ctrl+C、または SIGTERM
- `--idle-timeout DURATION` を指定した場合、`backscratcher call` などの接続がない状態がその時間続いたとき (ポート転送やプロキシの通信は数えません)
- 接続先との接続の切断 (終了コード 4)

## 確認が必要なツール

接続先の `--confirm` で利用者の確認が必要なツールは、次のように扱います。

- フォアグラウンドで起動し、標準入力と標準エラーが端末であるセッションは、その端末に確認を表示します。`y` (または `yes`) で実行し、それ以外は拒否します (`backscratcher call` は終了コード 1)。呼び出しがキャンセルされた場合は、確認を取り下げます。

  ```text
  [backscratcher session default] backscratcher on target: allow fs_remove with {"path":"/tmp/x"}?
  Allow? [y/N]:
  ```

- 端末のないフォアグラウンドのセッションは、確認が必要なツールを実行せずにエラーを返します。
- 切り離したセッションは、確認が必要なツールの呼び出しを保留します。利用者は、別の端末で `backscratcher session approve [--session NAME]` を実行してください。フォアグラウンドのセッションと同じ表示で質問が出るため、`y` か `n` で答えます。
- 保留した呼び出しは、5 分以内に答えがない場合と、呼び出しがキャンセルされた場合に拒否します。`approve` を実行する前に保留した質問は、`approve` が接続した時点で表示します。
- `approve` は、標準入力と標準出力が端末でなければ終了コード 2 で終わります。1 つのセッションに対して同時に動かせる `approve` は 1 つです。
- 確認の答えは、フォアグラウンドのセッションの端末か、切り離したセッションに対する `session approve` の端末からだけ受け付けます。`backscratcher call` の側から渡された答えは、接続先へ渡しません。

`backscratcher call` を実行するのはエージェント自身です。CLI の側で確認を尋ねると、エージェントが自分の呼び出しを自分で承認できてしまうため、確認は利用者が見ている端末で行います。

## エージェントの許可設定

ツール名が `backscratcher call` の直後に来るため、エージェントの許可設定でツールごとに許可を分けられます。Claude Code の例:

```json
{
  "permissions": {
    "allow": [
      "Bash(backscratcher call fs_read:*)",
      "Bash(backscratcher call search_grep:*)",
      "Bash(backscratcher tools:*)"
    ]
  }
}
```

コマンド名で照合する許可設定は、エージェントが実行ファイルを変数に入れた場合や、1 回のシェルの呼び出しに複数のコマンドを並べた場合に一致しないことがあります。エージェントには、1 回の呼び出しで `backscratcher` のコマンドを 1 つだけ実行するよう指示してください。

## セッションの保存場所

ソケット (`NAME.sock`)、状態 (`NAME.json`)、切り離したセッションのログ (`NAME.log`)、直前のログ (`NAME.log.1`)、排他のためのロック (`NAME.lock`) は、次のディレクトリに配置します。  
セッションは開始から終了まで `NAME.lock` を排他ロックします。  
そのため、同じ名前のセッションを同時に 2 つ開始しても、1 つだけが動き、もう 1 つは「already running」で終了します。  
ロックはプロセスの終了で OS が解放するため、異常終了の後も片付けは不要です (`NAME.lock` のファイル自体は残ります)。  
環境変数 `BACKSCRATCHER_SESSION_DIR` で保存場所を変更できます。

Table: セッションの保存場所

| OS | ディレクトリ |
| --- | --- |
| Linux | `$XDG_RUNTIME_DIR/backscratcher/sessions`。`XDG_RUNTIME_DIR` がない場合は一時ディレクトリの `backscratcher-UID/sessions` |
| macOS | `/tmp/backscratcher-UID/sessions`。`XDG_RUNTIME_DIR` がある場合は、Linux と同じ |
| Windows | `%LOCALAPPDATA%\backscratcher\sessions` |

- **作成時の権限**: ディレクトリは、存在しない場合だけ、本人だけが使える権限で作ります (Linux・macOS は 0700、Windows は本人だけの保護された DACL)。
- **既存のディレクトリの検査**: 既存のディレクトリの権限は変更しません。`BACKSCRATCHER_SESSION_DIR` で指定したものも同じです。次のどちらかの場合は、使わずにエラーにします。
    - 他のユーザーが所有している。Windows では、所有者が本人または Administrators であることを確認します。
    - 他のユーザーに権限がある。Windows では、DACL が本人、SYSTEM、Administrators、作成者所有者のほかにアクセスを許可していないことを確認します。
- **Windows の既存のフォルダーを使う場合の準備**: 上位のフォルダーから継承する `Users` や `Authenticated Users` などの許可を外してください (例: `icacls <フォルダー> /inheritance:r /grant:r "%USERNAME%:(OI)(CI)F"`)。
- ソケットに接続できるのは本人のプロセスだけです。本人のプロセスであれば、どのプロセスもツールを呼べます。これは、本人が `ssh` で接続先を操作できることと同じ範囲です。
- Unix ドメイン ソケットのパスは 103 バイト以下である必要があります。`BACKSCRATCHER_SESSION_DIR` を指定せず、既定のディレクトリでのパスが長すぎる場合は、セッションの保存場所を `/tmp/backscratcher-UID/sessions` に切り替えます。状態とログも切り替え先に配置し、切り替え先のディレクトリは既定のディレクトリと同じ条件で検査します。Windows には切り替えがなく、パスが長すぎる場合はエラーです。
- 切り替え先でもパスが長すぎる場合と、`BACKSCRATCHER_SESSION_DIR` で指定したディレクトリでのパスが長すぎる場合は、エラーです。短いディレクトリを `BACKSCRATCHER_SESSION_DIR` に指定してください。

## トラブルシューティング

Table: トラブルシューティング

| 症状 | 対処 |
| --- | --- |
| `no session "NAME" is running` (終了コード 4) | `backscratcher session list` で動作中のセッションを確認し、セッションを開始するか、`--session` を正しく指定します。`NAME.log` がある場合は、`call`、`status`、`stop`、`tools` のエラー メッセージの末尾に、ログを読むコマンド `backscratcher session logs --session NAME` が表示されます |
| `session start --detach` がログを出力して終了コード 1 で戻る | ログは経路 (`ssh`) と接続先の出力です。経路と配置を [利用ガイド](user-guide.md) の手順で確認します |
| 切り離したセッションが途中で終了した | `backscratcher session logs --session NAME` でログを読みます。直前のログは `--previous` です |
| `this tool needs the user's confirmation, but this session cannot ask` | 接続先が `--confirm` を使っています。利用者が端末でセッションをフォアグラウンドで起動するか、`--detach` で起動して別の端末で `backscratcher session approve` を実行します |
| `this tool needs the user's confirmation, but nobody answered within 5m0s` | 切り離したセッションで `approve` が答えませんでした。利用者が別の端末で `backscratcher session approve` を実行してから、エージェントがツールを呼び出し直します |
| `socket path ... is too long` | ソケットのパスが、切り替え先 (`/tmp/backscratcher-UID/sessions`。Windows では切り替えがないため、既定のディレクトリ) でも長すぎるか、`BACKSCRATCHER_SESSION_DIR` で指定したディレクトリで長すぎます。`BACKSCRATCHER_SESSION_DIR` に短いディレクトリを指定します |
| `... is accessible to other users` | セッションのディレクトリの権限を 0700 にする (Windows は他のユーザーへの許可を外す) か、`BACKSCRATCHER_SESSION_DIR` で別のディレクトリを指定します |

## 検証済みの範囲

Table: 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| 単一・複数の `--json-errors` | 検証済 | 自動テスト (WSL、Oracle Linux 8.10、amd64、glibc 2.28、Go 1.27.5) |
| 引数の変換、セッションの開始・状態・一覧・停止、同じ名前のセッションの拒否、残ったソケットの片付け、ディレクトリの権限の確認、`--idle-timeout`、`--detach` (失敗時のログの出力を含む)、確認 (端末での承認・拒否・取り下げ、端末のないセッションでの拒否、MCP クライアントが渡した答えを渡さないこと)、複数の呼び出しの並行と進捗の届け先、キャンセル (割り込みとプロセスの終了)、接続先の切断、`--finish-on-eof`、終了コード | 検証済 | 自動テスト。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)) と Linux (WSL、Oracle Linux 8.10、go1.27.4、`-race` を含む) |
| `session logs` (終了後の `NAME.log`、`--previous`、`--tail`、`--follow`)、`NAME.log` から `NAME.log.1` への改名、動いていないセッションへの `call`・`status`・`stop`・`tools` の案内、状態の JSON の `log` | 検証済 | 自動テスト (`internal/session`、`internal/cli`)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)) と Linux (WSL、amd64、Go 1.27.3、`-race` を含む) |
| エージェントからの操作 (MCP なし、`backscratcher-cli` スキル): `--detach` での開始、`tools`、`exec_run`、`fs_write`・`fs_read`、`job_start`・`job_read`、`transfer_push`、`session stop` | 検証済 | 接続元は Linux (WSL、Oracle Linux 8.10、OpenSSH 8.0p1)、接続先は Oracle Linux 10.2 のコンテナー (Podman 4.9.4、OpenSSH 9.9p1、`ssh -T`)。Claude Code 2.1.326、GitHub Copilot CLI 1.0.112、Codex CLI 0.169.0 (sandbox の `workspace-write`。全段階を 1 回のシェルの呼び出しで実行)、Grok 1.0.77。いずれも `backscratcher` だけを許可する設定。agy 1.5.10 (承認を一律に省略する `--dangerously-skip-permissions`) |
| `code-server`、`VS Code Remote - SSH`、CLI 型 AI コーディング エージェントの各スキルの手順の `backscratcher call` での実行 (転送したポートへの HTTP 要求、転送したポートへの `ssh` での接続、クライアント経由 HTTP プロキシと名前解決の中継を含む) | 検証済 | 上記の Linux (WSL) とコンテナー。Claude Code 2.1.326 (MCP なし)。code-server 4.144.0、VS Code Server 1.146.0、grok 1.0.77 |
| ブラウザーでの code-server の画面、接続元の VS Code からの接続、CLI 型 AI コーディング エージェントの認証と推論 (CLI での利用) | 検証済 | 接続元は WSL2 (Oracle Linux 8.10) の backscratcher v20261208.1.0 の `session start` と `call` だけ (MCP なし)。接続先は Oracle Linux 9.8 のコンテナー (Podman、OpenSSH 9.9p1、`ssh -T`)。開いたローカル転送で、Windows 11 のブラウザーに code-server 4.144.0 の画面が表示され、ファイルの編集が接続先に保存された。VS Code 1.149.0 の Remote - SSH が VS Code スキルの sshd に接続し、ターミナルが使えた。クライアント経由 HTTP プロキシを有効にし、code-server のターミナルで Copilot CLI 1.0.123 にサインインして応答が返り、`proxy_status` に `api.github.com` などの許可の記録が出た |
| フォアグラウンドのセッションの端末での確認 (承認・拒否) | 検証済 | Linux (WSL) の疑似端末、および Windows 11 Pro for Workstations (ビルド 26300、PowerShell 7.7.0) の端末での対話入力 |
| 確認の表示の前に入力された内容 (先行入力) を承認として扱わないこと (Linux、macOS) | 検証済 | 自動テスト (疑似端末)。WSL2、CI の `ubuntu-latest`、`macos-latest` (`macos-26-arm64`、arm64) と `macos-26-intel` (amd64 の macOS) |
| 同上 (Windows) と、Enter だけでの拒否 | 検証済 | Windows 11 Pro for Workstations (10.0.26300.10075) の実際のコンソールでの対話入力 (Windows PowerShell 5.1 と、Windows Terminal 上の PowerShell 7.7.0) |
| Windows の接続元: `--detach` (エージェントのシェルの呼び出しをまたいだ利用)、`tools`、`call` (PowerShell のコマンド、`@FILE`、`--json -`、終了コード)、`status`・`list`・`stop`、セッションのディレクトリの ACL、Ctrl+C での終了 | 検証済 | Windows 11 Pro for Workstations (ビルド 26300、amd64)。接続先は同じ機械の `backscratcher.exe --mcp` |
| Windows の接続元: ほかのアカウントが所有する既存のフォルダーを `BACKSCRATCHER_SESSION_DIR` に指定したときの拒否 (フォルダーを変えないこと)、Administrators が所有するフォルダーの受け入れ | 検証済 | 自動テスト (`internal/ownerdir`)。所有者を書き換える権限 (`SeRestorePrivilege`) が要り、ない環境では飛ばす。CI (GitHub Actions の `windows-latest`、Windows Server 2025) と、Windows 11 (ビルド 26300.9974、amd64) の仮想マシンの昇格した管理者のセッション |
| Windows の接続元から ssh 経由の接続先: `--detach` での開始、`tools`、`call` (`exec_run`、日本語を含む `@FILE` の `fs_write`、`fs_read`)、`status`、`stop`、`--connect-timeout` の既定の 60 秒を過ぎた後の `call` | 検証済 | 接続元は Windows 11 Pro for Workstations (10.0.26300.10075、amd64、PowerShell 7.7.0、Git for Windows の OpenSSH 10.6p1)。接続先は Oracle Linux 10.2 のコンテナー (Podman 4.9.4、OpenSSH 9.9p1、`ssh -T`、鍵認証) |
| macOS の接続元 (自動テスト以外) | 未検証 | なし |
| `call --pretty`、`call --field` (文字列・数値・オブジェクト、キーがない場合、テキストだけの結果、ツールのエラー) | 検証済 | 自動テスト (`internal/cli`)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)、Go 1.27.5) |
| `tools/list` の保持 (2 回目の問い合わせで接続先へ送らないこと、`list_changed` と再接続の後に取得し直すこと、`--verbose` のログ) | 検証済 | 自動テスト (`internal/session`、`-race` を含む)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)、Go 1.27.5) |
| 補完 (`completion`、`__complete`) の候補の計算 (サブコマンド、オプション、ツールの名前、キー、動いているセッションの一覧、組み込みの一覧への切り替え) とスクリプトの出力 (ゴールデンのファイル) | 検証済 | 自動テスト (`internal/cli`、`cmd/backscratcher`)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)、Go 1.27.5) |
| bash の補完の読み込みと候補 | 検証済 | CI の `ubuntu-latest` と `ubuntu-24.04-arm` (arm64 の Linux)、`macos-latest` (`macos-26-arm64`、arm64) と `macos-26-intel` (amd64 の macOS。既定の bash 3.2)、`windows-latest` (Windows Server 2025) の Git Bash でスクリプト (`scripts/check-completion.sh`) が読み込んで確かめる。ログの `ok   completion bash` の行。環境変数 `BACKSCRATCHER_COMPLETION_REQUIRE` に bash を指定していて、bash がないと失敗する。Linux (WSL、Oracle Linux 8.10、amd64、bash 4.4.20) でも確認 |
| PowerShell の補完の読み込みと候補 | 検証済 | CI の `windows-latest` (Windows Server 2025) で、PowerShell 7 と Windows PowerShell 5.1 がスクリプト (`scripts/check-completion.ps1`) で確かめる。ログの `ok   completion powershell` の行。Linux (WSL、Oracle Linux 8.10、amd64) の PowerShell 7.6.6 でも確認 |
| zsh の補完の読み込みと候補 | 検証済 | CI の `ubuntu-latest` と `ubuntu-24.04-arm` (arm64 の Linux。`apt-get` で入れた zsh)、`macos-latest` (`macos-26-arm64`、arm64) と `macos-26-intel` (amd64 の macOS。macOS の zsh) でスクリプト (`scripts/check-completion.sh`) が確かめる。ログの `ok   completion zsh` の行。環境変数 `BACKSCRATCHER_COMPLETION_REQUIRE` に zsh を指定していて、zsh がないと失敗する |
| fish の補完の読み込みと候補 | 検証済 | CI の `ubuntu-latest` と `ubuntu-24.04-arm` (arm64 の Linux。`apt-get` で入れた fish) でスクリプト (`scripts/check-completion.sh`) が確かめる。ログの `ok   completion fish` の行。環境変数 `BACKSCRATCHER_COMPLETION_REQUIRE` に fish を指定していて、fish がないと失敗する |
| macOS の fish の補完、Windows の zsh と fish の補完 | 未検証 | なし |
| `session start` の既定の名前 (`BACKSCRATCHER_SESSION`)、`call` の `KEY:=JSON` (各型、型の不一致、`@FILE`、`@-`、混在のエラー、案内の表示) | 検証済 | 自動テスト (`internal/session`、`internal/cli`)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)、Go 1.27.5) |
| 複数の `--session` での `call` (2 つのセッションの結果の形、片方の失敗、`--pretty`、`--field`、標準入力の共有、読み取りでないツールとツールのないセッションを呼ばずに終了コード 2 とすること、セッションがない場合の終了コード 4、重複と空の名前、補完が最初の `--session` を使うこと) | 検証済 | 自動テスト (`internal/cli`、`-race` を含む)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)、Go 1.27.5)。接続先は、読み取り専用のツールと書き込むツールを備える小さな MCP サーバー |
| 複数の `--session` での `call` の、実機の複数の接続先 (SSH 経由) と、各シェルの補完での複数の `--session` | 未検証 | なし |
| 長いソケットのパスでの短いディレクトリへの切り替え、切り替え先でも超える場合と `BACKSCRATCHER_SESSION_DIR` で指定したディレクトリで超える場合のエラー、`session list` が両方のディレクトリを見ること | 検証済 | 自動テスト (`internal/session`)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)、Go 1.27.5) |
| `session approve` の承認・拒否・時間切れ (テストでは短縮)・呼び出しのキャンセル・2 つ目の `approve` (疑似端末) | 検証済 | 自動テスト (`internal/session`、疑似端末は `internal/pty`)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)、Go 1.27.5) |
| `session approve` の、端末でない場合の終了コード 2 | 検証済 | 自動テスト (`internal/session`)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)、Go 1.27.5) |
| Windows での `session approve` の対話入力 (ConPTY を含む) | 未検証 | なし (疑似端末を使うテストは Windows では省く) |
| `session start --profile` の誤りの終了コード (存在しない名前、未知のキー) | 検証済 | 自動テスト (`cmd/backscratcher`)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest`、`macos-26-intel`、Go 1.27.5) |
| `session start --detach --profile` によるセッションの開始と、エージェントからの利用 | 未検証 | なし |

## 制限

- シェルを使えないエージェントは対象外です。
- `session start --profile` で、プロファイルの `bridge` に書けるのは `bridge` のオプションです。`--session` と `--detach` などのセッションのオプションは、コマンド ラインに書きます。
- `backscratcher` の内部では MCP で通信します。MCP の通信そのものを禁じる環境では使えません。
- 確認が必要なツールは、フォアグラウンドで起動したセッションの端末か、切り離したセッションに対する別の端末での `session approve` でしか使えません。`approve` の端末の検査は、エージェントの `call` から誤って承認されることを防ぐためのものです。端末を偽装して `approve` を実行するプログラム、およびソケットに直接接続して `approve` の要求を送るプログラムは防げません。
- 切り離したセッションの確認の質問は、セッションのプロセスが保持します。セッションが終了すると、保留中の呼び出しは失敗します。
- `session approve` は、フォアグラウンドのセッションには使えません。フォアグラウンドのセッションは、起動した端末で尋ねます。
- 長いソケットのパスの切り替えは、Windows にはありません。パスが 103 バイトを超える場合はエラーになるため、`BACKSCRATCHER_SESSION_DIR` に短いディレクトリを指定してください。
- `KEY:=JSON` の型の検査は、入力スキーマの `type` だけを見ます。ほかの制約 (`enum` など) は、呼び出し前の入力スキーマ全体の検査で確かめます。
- 確認 (`--confirm`) は `backscratcher` を通る操作に対するものです。シェルを使えるエージェントが `ssh` で接続先を直接操作することは、この仕組みでは防げません (MCP で登録した場合も同じです)。
- 切り離したセッションは、対話的な認証 (パスワードの入力、多要素認証) を使えません。
- セッション環境はセッション内の呼び出し元全員で共有され、呼び出し元ごとには分かれません。
- `backscratcher session logs` は、ログの内容をそのまま出力します。直前のログは 1 世代 (`NAME.log.1`) だけ残します。
- 複数の `--session` で呼べるのは、読み取りのツールだけです。8 を超えるセッションは、8 ずつ順に処理します。結果のキーの並びは名前順で、指定した順ではありません。1 つのセッションの失敗でほかのセッションの呼び出しを取り消すことはありません。`tools` は 1 つのセッションだけを扱います。
- `--field` が扱うのは、構造化された結果の最上位のキーだけです。入れ子のキーは指定できません。
- 保持するのは `tools/list` の結果だけです。ツールの呼び出しの結果は保持しません。再接続で接続先のツールの一覧が変わっていた場合は、再接続を打ち切ります。
- 補完の bash のスクリプトは、行を空白で単語に分けます。引用符で囲んだ空白を含む語は、1 語として扱いません。
- 補完は `cmd.exe` に対応しません。`--session` の値やファイル名の候補は出さず、候補がない場合はシェルのファイル名の補完に任せます。
- 補完の組み込みのツールの一覧には、`bridge` が加えるツールの引数のキーを含めません (名前だけです)。接続先が `--tools` で絞っていても、セッションが動いていなければ全ツールの名前を出します。
