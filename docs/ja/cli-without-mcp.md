# MCP を登録できないエージェントからの CLI での利用

> [!NOTE]
> この文書が正本です。英訳は [../en/cli-without-mcp.md](../en/cli-without-mcp.md) にあります。内容が一致しない場合は日本語版が優先されます。

MCP サーバーを登録できないエージェントから、シェルのコマンドだけで `remote-hands` のツールを使う方法を説明します。手元で `remote-hands session start` を起動しておくと、エージェントは `remote-hands call TOOL ...` と `remote-hands tools` で、MCP で登録した場合と同じツール (`exec_run`、`job_*`、`fs_*`、`transfer_*`、`forward_*` など) を呼べます。

```bash
remote-hands session start --detach -- ssh -T target /tmp/remote-hands-1000/remote-hands --mcp
remote-hands tools
remote-hands call exec_run command='uname -a'
remote-hands session stop
```

> [!IMPORTANT]
> 使う前に、組織のポリシーがシェル経由での接続先の操作を許していることを確認してください。MCP を禁じる規則の趣旨は「MCP サーバーの登録の禁止」とは限らず、「エージェントから他の機械を操作することの禁止」である場合があります。その場合は、この方法も規則の趣旨に反します。

## 使いどころ

- 組織のポリシーやエージェントの設定で MCP サーバーの登録が無効になっているが、エージェントはシェルのコマンドを実行できる。
- MCP に対応していないエージェントやスクリプトから、`remote-hands` のツールを使う。

シェルを使えず、ファイルの読み書きしかできないエージェントは対象外です。

## 構成

```mermaid
flowchart LR
    A["エージェント<br/>(シェル)"] -->|"remote-hands call / tools<br/>(呼び出しごとのプロセス)"| C["remote-hands call"]
    C -->|"Unix ドメイン ソケット<br/>(MCP)"| S["remote-hands session<br/>(手元で常駐)"]
    S -->|"標準入出力 (1 本の SSH)"| T["接続先<br/>remote-hands --mcp"]
```

- **セッション** (`remote-hands session start`): 手元で常駐し、接続先との接続を保ちます。中身は `remote-hands bridge` と同じで、ファイル転送、ポート転送、クライアント経由 HTTP プロキシ、名前解決の中継も同じように使えます。
- **CLI** (`remote-hands call`、`remote-hands tools`): エージェントがシェルから実行するたびに、ソケットでセッションに接続し、ツールを 1 回呼んで終了します。
- `remote-hands` の内部 (CLI とセッションの間、セッションと接続先の間) は MCP で通信します。接続先には、MCP で登録する場合と同じ `remote-hands --mcp` を配置します。

セッションを終了すると接続先との接続が閉じます。MCP で登録した場合と同じく、接続先は開始したコマンドとジョブ、ポート転送、プロキシを片付けます。

## 手順

### 接続先の準備

接続先への配置と経路の確認は、MCP で登録する場合と同じです ([利用ガイド](user-guide.md))。`remote-hands-connect` スキルを使う場合は、最後の段階で「CLI で利用する」を選ぶと、`remote-hands-cli` スキルへ進みます。

手元の `remote-hands` は、`make dist` の `dist/` またはリリース アーカイブの手元の OS 用の実行ファイルを使います。

### セッションの開始

`remote-hands bridge` の登録コマンドの `bridge` を `session start` に置き換えます。`bridge` のオプションは `--` の前、接続先のオプションは `--mcp` の後に書きます。

前面で起動する (端末を占有し、Ctrl+C で終了します):

```bash
remote-hands session start -- ssh -T hop1 ssh -T target /tmp/remote-hands-1000/remote-hands --mcp
```

切り離して起動する (接続できた時点で状態を JSON で出力して戻ります):

```bash
remote-hands session start --detach -- ssh -T -o BatchMode=yes target /tmp/remote-hands-1000/remote-hands --mcp
```

| 起動の形 | 使う場面 |
| --- | --- |
| 前面 | SSH のパスワードや多要素認証を端末で入力する経路。接続先が `--confirm` を使う場合 ([確認が必要なツール](#確認が必要なツール)) |
| `--detach` | 鍵認証、または [`remote-hands ssh-pass`](ssh-password.md) で保存したパスワードで接続できる経路。エージェントがセッションの開始から行う場合 |

Table: 起動の形

切り離したセッションには端末がないため、パスワードの入力はできません。接続に失敗した場合は、セッションのログを標準エラーに出力して終了コード 1 で戻ります。

接続先への接続には、`--connect-timeout DURATION` (既定 `60s`、`0` で無制限) の時間制限があります。前面と `--detach` のどちらでも、時間内に接続できなければ、`session "NAME" did not connect within DURATION` で終わります。接続中のセッションの状態は `connecting` です。接続中のセッションへの `remote-hands call` と `remote-hands tools` は、待たずに `session "NAME" is connecting to the target` のエラーで終わります (終了コード 4)。`remote-hands session stop` は、接続中のセッションも、接続を取り消して終了させます。

エージェントのシェルが、コマンドの終了時にそのコマンドが起動したプロセスをすべて終了させる場合は、エージェントが `--detach` で開始したセッションも、そのコマンドとともに終了します。Codex の sandbox (`workspace-write`) がこの動作です。この場合は、利用者が自分の端末でセッションを開始してください。

### ツールの一覧と使い方

```bash
remote-hands tools                        # ツール名と説明の最初の文
remote-hands tools --instructions         # 接続先の OS、シェル、文字コード、上限、有効な機能
remote-hands tools --schema exec_run      # 説明の全文と入力スキーマ (JSON)
remote-hands call help_get topic=commands # 接続先の詳しい説明
```

### ツールの呼び出し

`remote-hands call` の直後にツール名を書き、オプションと引数を続けます。

```bash
remote-hands call exec_run command='ls -la /var/log'
remote-hands call exec_run argv=sh argv=-c argv='echo "$HOME"'
remote-hands call fs_write path=/tmp/app.conf content=@app.conf
remote-hands call exec_run --json - <<'EOF'
{"command": "Get-ChildItem 'C:\\Program Files' | Select-Object -First 5", "shell": "powershell"}
EOF
```

| 形 | 意味 |
| --- | --- |
| `KEY=VALUE` | 入力スキーマの型に変換します。文字列はそのまま、整数・数値・真偽値 (`true`、`false`) はその型に、配列とオブジェクトは JSON として解釈します。文字列の配列は、同じキーを繰り返すと 1 要素ずつ追加します |
| `KEY=@FILE` | 手元のファイルの内容を値にします。キーの型が文字列なら内容をそのまま、それ以外は JSON として解釈します。`@` で始まる文字列そのものは `@@` と書きます。ファイルは UTF-8 のテキストに限ります。UTF-8 として不正なファイルは、送信せずに引数の誤り (終了コード 2) で拒否します。バイナリ ファイルは `transfer_push` で送るか、base64 にして `encoding=base64` と渡します |
| `KEY=@-` | 標準入力の内容を値にします。扱いは `KEY=@FILE` と同じです。1 回の呼び出しで 1 つのキーだけに使え、`--json -` とは併用できません。`-` という名前のファイルは `@./-` と書きます |
| `--json FILE` | 引数全体を JSON オブジェクトとしてファイルから読みます。`-` は標準入力です。`KEY=VALUE` で同じキーを指定した場合は `KEY=VALUE` を優先します |

Table: 引数の渡し方

入力スキーマにないキーや、型に変換できない値は、ツールを呼ばずにエラーにします (使えるキーを表示します)。`--json` と `KEY=VALUE` を合わせた引数は、送信の前に、ツールの入力スキーマ全体 (必須の引数、型、未知のキーなど) で検査します。検査器は、接続先の MCP サーバーと同じもの (`github.com/google/jsonschema-go`) です。合わない場合は、ツールを呼ばずに理由を標準エラーに出力し、終了コード 2 で終わります。JSON の数値は値のとおりに読み、整数は桁を落とさずに渡します。引用符を含む値 (PowerShell のコマンド、JSON、スクリプト) は、手元のシェルの引用符の規則で壊れないよう `--json -` と標準入力で渡してください。

| オプション | 意味 |
| --- | --- |
| `--session NAME` | 使うセッション。省略時は環境変数 `REMOTE_HANDS_SESSION`、それもなければ `default` |
| `--json FILE` | 上記 |
| `--quiet` | 進捗とログを標準エラーに出力しない |

Table: remote-hands call のオプション

結果は、ツールが返した JSON を 1 行で標準出力に出力します。MCP で登録した場合にエージェントが受け取る内容と同じです。進捗は標準エラーに出力します。

| 終了コード | 意味 |
| --- | --- |
| 0 | 成功。`exec_run` が実行したコマンド自体の終了コードは、結果の `exit_code` で確認します |
| 1 | ツールがエラーを返した (内容を標準エラーに出力) |
| 2 | 使い方の誤り (未知のツール、入力スキーマに合わない引数を含む。ツールは呼ばない) |
| 4 | セッションに接続できない、または呼び出しの途中でセッションか接続先との接続が切れた |
| 5 | 割り込みで中断した (接続先の処理はキャンセルされます) |

Table: remote-hands call の終了コード

- `remote-hands call` を Ctrl+C で中断した場合や、エージェントのシェルの実行時間の上限でプロセスが終了させられた場合は、接続先の処理もキャンセルされます。時間のかかる処理は、`job_start` で開始して `job_read` の `wait_sec` (と `until`) で接続先で待つか、`exec_run` の `timeout_sec` をシェルの上限より短く指定してください。
- 複数の `remote-hands call` を同時に実行できます。進捗は、要求した `remote-hands call` にだけ届きます。
- `transfer_push` と `transfer_pull` の手元のパスは、`remote-hands call` を実行したディレクトリからの相対パスです。

### ビルド ツールの環境の取り込み

セットアップ スクリプトが設定する環境変数を複数の呼び出しで使うには、`remote-hands session start` の後、ビルドの前に同じセッションで `env_init` を呼びます。PowerShell から JSON を渡す場合は `--json -` を使います。

```powershell
@'
{"shell":"cmd","command":"call \"C:\\BuildTools\\VC\\Auxiliary\\Build\\vcvars64.bat\"","cwd":"C:\\src","timeout_sec":120}
'@ | remote-hands call env_init --json -
@'
{"argv":["cl","/nologo","example.c"]}
'@ | remote-hands call exec_run --json -
```

同じ名前のセッションを使うすべての `remote-hands call` で環境を共有します。`env_init` は成功時に前の環境を置き換え、失敗時は前の環境を保ちます。消去するには `remote-hands call env_clear` を呼び、接続と環境を終了するには `remote-hands session stop` を使います。セッションの開始時に取り込むには、`session start` の接続先コマンドの `--mcp` の後に [起動時の初期化](session-env.md#起動時の初期化) のオプション (`--init-shell`、`--init-command`) を加えます。最初の `exec_run` は初期化の完了を待ちます。値は経路上のすべてのシェルで 1 つの引数に保たれるように引用してください。どのスクリプトを実行するか利用者に確認し、パスを推測しないでください。詳細は [セッション環境](session-env.md) を参照してください。

### 複数のセッション

接続先ごとに名前を付けて開始し、`--session` または `REMOTE_HANDS_SESSION` で選びます。

```bash
remote-hands session start --detach --session web -- ssh -T web /tmp/remote-hands-1000/remote-hands --mcp
remote-hands session start --detach --session db -- ssh -T db /tmp/remote-hands-1000/remote-hands --mcp
remote-hands call fs_read --session web path=/etc/hosts
REMOTE_HANDS_SESSION=db remote-hands call exec_run command=uptime
```

名前に使える文字は英数字、`.`、`_`、`-` で、長さは 1〜32 文字です。

### セッションの状態と終了

```bash
remote-hands session status [--session NAME]   # 状態を JSON で出力
remote-hands session list                   # 動作中のセッションを 1 行に 1 つ JSON で出力
remote-hands session stop [--session NAME]     # 終了を要求し、終了するまで待つ
```

状態の JSON のフィールドは、リファレンスの [シェルからの利用](reference.md#シェルからの利用-sessioncalltools) にある「セッションの状態の JSON」の表のとおりです。

作業が終わったらセッションを終了してください。セッションは次のいずれかで終了します。

- `remote-hands session stop`
- 前面のセッションでの Ctrl+C、または SIGTERM
- `--idle-timeout DURATION` を指定した場合、`remote-hands call` などの接続がない状態がその時間続いたとき (ポート転送やプロキシの通信は数えません)
- 接続先との接続の切断 (終了コード 4)

## 確認が必要なツール

接続先の `--confirm` で利用者の確認が必要なツールは、次のように扱います。

- 前面で起動し、標準入力と標準エラーが端末であるセッションは、その端末に確認を表示します。`y` (または `yes`) で実行し、それ以外は拒否します (`remote-hands call` は終了コード 1)。呼び出しがキャンセルされた場合は、確認を取り下げます。

  ```text
  [remote-hands session default] remote-hands on target: allow fs_remove with {"path":"/tmp/x"}?
  Allow? [y/N]:
  ```

- 切り離したセッションと端末のないセッションは、確認が必要なツールを実行せずにエラーを返します。
- 確認の答えはセッションの端末からだけ受け付けます。`remote-hands call` やソケットの側から渡された答えは、接続先へ渡しません。

`remote-hands call` を実行するのはエージェント自身です。CLI の側で確認を尋ねると、エージェントが自分の呼び出しを自分で承認できてしまうため、確認は利用者が見ている端末で行います。

## エージェントの許可設定

ツール名が `remote-hands call` の直後に来るため、エージェントの許可設定でツールごとに許可を分けられます。Claude Code の例:

```json
{
  "permissions": {
    "allow": [
      "Bash(remote-hands call fs_read:*)",
      "Bash(remote-hands call search_grep:*)",
      "Bash(remote-hands tools:*)"
    ]
  }
}
```

コマンド名で照合する許可設定は、エージェントが実行ファイルを変数に入れた場合や、1 回のシェルの呼び出しに複数のコマンドを並べた場合に一致しないことがあります。エージェントには、1 回の呼び出しで `remote-hands` のコマンドを 1 つだけ実行するよう指示してください。

## セッションの保存場所

ソケット (`NAME.sock`)、状態 (`NAME.json`)、切り離したセッションのログ (`NAME.log`)、排他のためのロック (`NAME.lock`) は、次のディレクトリに置きます。セッションは、開始から終了まで `NAME.lock` を排他ロックし、同じ名前のセッションを同時に 2 つ開始した場合も、1 つだけが動き、もう 1 つは「already running」で終わります。ロックはプロセスの終了で OS が解放するため、異常終了の後も片付けは不要です (`NAME.lock` のファイル自体は残ります)。環境変数 `REMOTE_HANDS_SESSION_DIR` で変更できます。

| OS | ディレクトリ |
| --- | --- |
| Linux | `$XDG_RUNTIME_DIR/remote-hands/sessions`。`XDG_RUNTIME_DIR` がない場合は一時ディレクトリの `remote-hands-UID/sessions` |
| macOS | `/tmp/remote-hands-UID/sessions` (`XDG_RUNTIME_DIR` がない場合) |
| Windows | `%LOCALAPPDATA%\remote-hands\sessions` |

Table: セッションの保存場所

- ディレクトリは本人だけが使える権限で作ります (Linux・macOS は 0700、Windows は本人だけの保護された DACL)。作成するのは、存在しないディレクトリだけです。既存のディレクトリ (`REMOTE_HANDS_SESSION_DIR` で指定したものを含む) は、権限を変更せず、他の利用者の所有である場合、または他の利用者に権限がある場合は、使わずにエラーにします。Windows では、所有者が本人 (または Administrators) で、DACL が本人、SYSTEM、Administrators、作成者所有者のほかにアクセスを許可していないことを確認します。Windows の既存のフォルダーを指定する場合は、上位のフォルダーから継承する `Users` や `Authenticated Users` などの許可を外してください (例: `icacls <フォルダー> /inheritance:r /grant:r "%USERNAME%:(OI)(CI)F"`)。
- ソケットに接続できるのは本人のプロセスだけです。本人のプロセスであれば、どのプロセスもツールを呼べます。これは、本人が `ssh` で接続先を操作できることと同じ範囲です。
- Unix ドメイン ソケットのパスは 103 バイト以下である必要があります。長すぎる場合は、`REMOTE_HANDS_SESSION_DIR` に短いディレクトリを指定してください。

## トラブルシューティング

| 症状 | 対処 |
| --- | --- |
| `no session "NAME" is running` (終了コード 4) | `remote-hands session list` で動作中のセッションを確認し、セッションを開始するか、`--session` を正しく指定します |
| `session start --detach` がログを出力して終了コード 1 で戻る | ログは経路 (`ssh`) と接続先の出力です。経路と配置を [利用ガイド](user-guide.md) の手順で確認します |
| 切り離したセッションが途中で終了した | セッションのディレクトリの `NAME.log` を確認します |
| `this tool needs the user's confirmation, but this session cannot ask` | 接続先が `--confirm` を使っています。利用者が端末でセッションを前面で起動します |
| `socket path ... is too long` | `REMOTE_HANDS_SESSION_DIR` に短いディレクトリを指定します |
| `... is accessible to other users` | セッションのディレクトリの権限を 0700 にする (Windows は他の利用者への許可を外す) か、`REMOTE_HANDS_SESSION_DIR` で別のディレクトリを指定します |

Table: トラブルシューティング

## 検証済みの範囲

| 項目 | 方法・環境 | 状態 |
| --- | --- | --- |
| 引数の変換、セッションの開始・状態・一覧・停止、同じ名前のセッションの拒否、残ったソケットの片付け、ディレクトリの権限の確認、`--idle-timeout`、`--detach` (失敗時のログの出力を含む)、確認 (端末での承認・拒否・取り下げ、端末のないセッションでの拒否、クライアントが渡した答えを渡さないこと)、複数の呼び出しの並行と進捗の届け先、キャンセル (割り込みとプロセスの終了)、接続先の切断、`--finish-on-eof`、終了コード | 自動テスト。CI (GitHub Actions の ubuntu-latest、windows-latest、macos-latest) と Linux (WSL、Oracle Linux 8.10、go1.27.4、`-race` を含む) | 検証済 |
| エージェントからの操作 (MCP なし、`remote-hands-cli` スキル): `--detach` での開始、`tools`、`exec_run`、`fs_write`・`fs_read`、`job_start`・`job_read`、`transfer_push`、`session stop` | 手元は Linux (WSL、Oracle Linux 8.10、OpenSSH 8.0p1)、接続先は Oracle Linux 10.2 のコンテナー (Podman 4.9.4、OpenSSH 9.9p1、`ssh -T`)。Claude Code 2.1.326、GitHub Copilot CLI 1.0.112、Codex CLI 0.169.0 (sandbox の `workspace-write`。全段階を 1 回のシェルの呼び出しで実行)、Grok 1.0.77。いずれも `remote-hands` だけを許可する設定。agy 1.5.10 (承認を一律に省略する `--dangerously-skip-permissions`) | 検証済 |
| `code-server`、`VS Code Remote - SSH`、CLI 型 AI コーディング エージェントの各スキルの手順の `remote-hands call` での実行 (転送したポートへの HTTP 要求、転送したポートへの `ssh` での接続、クライアント経由 HTTP プロキシと名前解決の中継を含む) | 上記の Linux (WSL) とコンテナー。Claude Code 2.1.326 (MCP なし)。code-server 4.144.0、VS Code Server 1.146.0、grok 1.0.77 | 検証済 |
| ブラウザーでの code-server の画面、手元の VS Code からの接続、CLI 型 AI コーディング エージェントの認証と推論 (CLI での利用) | なし | 未検証 |
| 前面のセッションの端末での確認 (承認・拒否) | Linux (WSL) の疑似端末。Windows 11 Pro for Workstations (ビルド 26300、PowerShell 7.7.0) の端末で利用者が操作 | 検証済 |
| Windows の手元: `--detach` (エージェントのシェルの呼び出しをまたいだ利用)、`tools`、`call` (PowerShell のコマンド、`@FILE`、`--json -`、終了コード)、`status`・`list`・`stop`、セッションのディレクトリの ACL、Ctrl+C での終了 | Windows 11 Pro for Workstations (ビルド 26300、amd64)。接続先は同じ機械の `remote-hands.exe --mcp` | 検証済 |
| Windows の手元: ほかのアカウントが所有する既存のフォルダーを `REMOTE_HANDS_SESSION_DIR` に指定したときの拒否 (フォルダーを変えないこと)、Administrators が所有するフォルダーの受け入れ | 自動テスト (`internal/ownerdir`)。所有者を書き換える権限 (`SeRestorePrivilege`) が要り、ない環境では飛ばす。CI (GitHub Actions の windows-latest) と、Windows 11 (ビルド 26300.9974、amd64) の仮想マシンの昇格した管理者のセッション | 検証済 |
| Windows の手元から ssh 経由の接続先 | なし | 未検証 |
| macOS の手元 (自動テスト以外) | なし | 未検証 |

Table: 検証状況

## 制限

- シェルを使えないエージェントは対象外です。
- `remote-hands` の内部では MCP で通信します。MCP の通信そのものを禁じる環境では使えません。
- 確認が必要なツールは、前面で起動したセッションでしか使えません。
- 確認 (`--confirm`) は `remote-hands` を通る操作に対するものです。シェルを使えるエージェントが `ssh` で接続先を直接操作することは、この仕組みでは防げません (MCP で登録した場合も同じです)。
- 切り離したセッションは、対話的な認証 (パスワードの入力、多要素認証) を使えません。
- セッション環境はセッション内の呼び出し元全員で共有され、呼び出し元ごとには分かれません。
