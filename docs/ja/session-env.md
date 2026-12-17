# セッション環境

> [!NOTE]
> この文書が正本です。英訳は [../en/session-env.md](../en/session-env.md) にあります。内容が一致しない場合は日本語版が優先されます。

セッション環境は、セットアップ スクリプトが設定する環境変数を、同じ `backscratcher` セッションの後続コマンドへ引き継ぐ機能です。Windows の MSVC Build Tools (`vcvars64.bat`) や、Linux プロジェクトの `env.sh` などを使う場合に利用します。

セットアップは 2 通りの方法で指定できます。

- 接続後に、エージェントや利用者が `env_init` を呼ぶ。
- 管理者が、`backscratcher --mcp` の起動オプション (`--init-shell`、`--init-command`、`--init-timeout`) で指定する (起動時の初期化)。エージェントが `env_init` を呼び忘れても、接続直後からすべての `exec_run` と `job_start` にセッション環境が入ります。

## 仕組み

`env_init` は指定したシェルでセットアップ コマンドを 1 回実行します。コマンドの直前と直後に環境変数を記録し、その差分をセッション環境として保持します。環境全体ではなく差分を保存するため、以後のプロセスが持つ元の環境を保ちながらセットアップによる追加・変更・削除を適用できます。

```mermaid
flowchart LR
    A["env_init"] --> B["同じシェルで直前の環境を記録"]
    B --> C["セットアップ コマンド"]
    C --> D["同じシェルで変更後の環境を記録"]
    D --> E["環境変数の差分を保存"]
    E --> F["exec_run / job_start"]
    F --> G["基底環境に差分を適用"]
```

Figure: セッション環境の初期化と適用

環境変数の記録には、`backscratcher` 自身を使います。`backscratcher` は、セットアップ コマンドと同じシェルの中から、その時点の環境変数をファイルに書き出す役 (書き出し役) として呼び出されます。標準出力を環境変数の搬送に使わないため、バナーや文字コードの影響を受けません。書き出し役は標準出力へ何も書かず、結果は所有者だけがアクセスできる一時ディレクトリ内の JSON ファイルに保存します。

比較の起点をシェルの起動後、セットアップ コマンドの直前に取るため、シェル起動時に追加される変数 (pwsh が `PATH` に追加する自身のディレクトリなど) は差分に入りません。自動設定されるプロキシや DNS の変数も初期化の前後で同じため、通常は差分に入りません。

## 使い方

### MCP

まず `sys_get_info` の `session_env` を確認します。既に初期化済みなら、同じ用途のセットアップを提案し直さず、保持中のシェルと変数名を確認します。セットアップ スクリプトを実行する前に利用者へどのスクリプトを使うか尋ね、パスを推測しないでください。

`env_init` には、現在のシェルで実行する `command` と任意の `shell`、`cwd`、`timeout_sec`、`output_charset` を渡します。たとえば MSVC 用の一般的な配置では、`cmd` でバッチを呼びます。

```json
{"shell":"cmd","command":"call \"C:\\BuildTools\\VC\\Auxiliary\\Build\\vcvars64.bat\"","cwd":"C:\\src","timeout_sec":120}
```

各シェルでの書き方は次のとおりです。例は一般的なスクリプト名を使っています。実際に使うファイルは利用者に確認してください。

| `shell` | `command` の例 |
|---|---|
| `cmd` | `call "C:\BuildTools\VC\Auxiliary\Build\vcvars64.bat"` |
| `powershell` | `. .\env.ps1` |
| `pwsh` | `. ./env.ps1` |
| `sh` | `. ./env.sh` |
| `bash` | `. ./env.sh` |

Table: 各シェルでの command の例

PowerShell から MSVC の環境を設定する場合は、利用者の環境にある `Enter-VsDevShell` などの PowerShell 用初期化方法を確認します。`.bat` は `cmd` で実行し、`call` を付けます。

成功すると `applied: true` と、追加・変更・削除された環境変数名 (`added`、`changed`、`removed`) が返ります。値は応答にも `sys_get_info` にも含まれません。値を確かめる場合は `exec_run` で個別に読み取ります。

以後の `exec_run` と `job_start` はセッション環境を使います。`cwd`、シェル関数、alias、シェル オプションは引き継がれないため、必要な作業ディレクトリは各呼び出しの `cwd` で指定します。環境変数は現在の接続全体で共有されます。

### CLI

`backscratcher session start` で接続を保ち、その同じセッションを選択した `backscratcher call` から `env_init` を実行します。PowerShell の引用規則で JSON が壊れないよう、`--json -` と標準入力を使えます。

```powershell
@'
{"shell":"cmd","command":"call \"C:\\BuildTools\\VC\\Auxiliary\\Build\\vcvars64.bat\"","cwd":"C:\\src","timeout_sec":120}
'@ | backscratcher call env_init --json -
@'
{"argv":["cl","/nologo","example.c"]}
'@ | backscratcher call exec_run --json -
```

`backscratcher call` は同じ名前のセッションを共有します。`backscratcher session stop` でセッションを終了すると、保持した環境も破棄されます。CLI の開始・呼び出し手順は [MCP を登録できないエージェントからの CLI での利用](cli-without-mcp.md) を参照してください。

### 起動時の初期化

`backscratcher --mcp` の起動オプションでセットアップを指定すると、接続ごとに 1 回、自動で初期化します (接続先の全オプションは [リファレンスのオプション](reference.md#オプション) を参照してください)。

| オプション | 内容 |
|---|---|
| `--init-command` | セットアップ コマンド ライン。指定すると起動時の初期化が有効になる。書き方は `env_init` の `command` と同じ |
| `--init-shell` | `--init-command` を解釈するシェル。Windows は `cmd`、`powershell`、`pwsh`、Linux は `sh`、`bash`、`pwsh`。省略時は既定のシェル |
| `--init-timeout` | 初期化の上限時間 (例: `2m`)。省略時は `--timeout`。`--max-timeout` を超える値は `--max-timeout` に切り詰める |

Table: 起動時の初期化のオプション

`--init-shell` と `--init-timeout` は、`--init-command` なしでは指定できません。

```powershell
backscratcher --mcp --init-shell cmd --init-command "call C:\tools\setup-msvc.cmd" --init-timeout 2m
```

空白や引用符を含む値は、`backscratcher args encode` で作った `--args-b64` で渡します。`--args-b64` の値は英数字、`-`、`_` だけからなるため、接続先で `backscratcher` を起動するまでに通るすべてのシェル (各 `ssh -T` の中継と接続先のログイン シェル) で、種類によらず同じ値として届きます (規則は [オプションを Base64 で渡す (--args-b64)](reference.md#オプションを-base64-で渡す---args-b64) を参照してください)。

ローカルで、渡すオプションを `--` の後に並べて `backscratcher args encode` を実行します。値は、ローカルのシェルの規則で引用します。

```console
$ backscratcher args encode -- --init-shell cmd --init-command 'call "C:\tools\setup dir\env.cmd"'
WyItLWluaXQtc2hlbGwiLCJjbWQiLCItLWluaXQtY29tbWFuZCIsImNhbGwgXCJDOlxcdG9vbHNcXHNldHVwIGRpclxcZW52LmNtZFwiIl0
```

出力された 1 行を、接続先のコマンド ラインの `--args-b64` の値にします。引用の要らないオプション (`--init-timeout 2m` など) は、`--args-b64` と並べてそのまま書けます。MCP クライアントの JSON 設定では、`args` の要素として渡します。

```{.json caption=".vscode/mcp.json"}
{
  "servers": {
    "backscratcher": {
      "type": "stdio",
      "command": "C:/Users/alice/AppData/Local/Programs/backscratcher/backscratcher.exe",
      "args": ["bridge", "--", "ssh", "-T", "hop1", "ssh", "-T", "target", "C:/Users/alice/AppData/Local/Temp/backscratcher/backscratcher.exe", "--mcp", "--init-timeout", "2m", "--args-b64", "WyItLWluaXQtc2hlbGwiLCJjbWQiLCItLWluaXQtY29tbWFuZCIsImNhbGwgXCJDOlxcdG9vbHNcXHNldHVwIGRpclxcZW52LmNtZFwiIl0"]
    }
  }
}
```

`backscratcher args decode` に値を渡すと、各オプションを JSON の文字列の表記で 1 行に 1 つ表示します。値が意図どおりかを確かめられます。

> [!IMPORTANT]
> 値を `--args-b64` を使わずに直接書く場合は、途中のすべてのシェルで 1 つの引数として保たれるように引用します。sshd の既定のシェルが Windows PowerShell 5.1 の接続先と、Windows PowerShell 5.1 からネイティブ コマンドの引数として渡す場合は、値の中の二重引用符が子プロセスに残らないため、`\"` と書きます (例: `--init-command 'call \"C:\tools\setup dir\env.cmd\"'`)。

初期化は、クライアントが接続して最初の要求 (通常は `initialize`) が届いた後に、バックグラウンドで始まります。MCP の最初の応答は初期化を待ちません。

- 初期化が終わるまで、`exec_run`、`job_start`、`env_init`、`env_clear` は処理を始めずに待ちます。待っている間は進捗を通知し、呼び出しのキャンセルで待機だけをやめられます (初期化は続きます)。待ち時間は各ツールの `timeout_sec` に数えません。
- `sys_get_info`、ファイル、検索などの他のツールは待たずに動きます。
- 成功すると、`env_init` と同じ 1 つのセッション環境に保存します。後の `env_init` はそれを置き換え、`env_clear` は消去します。
- 失敗 (非 0 の終了、タイムアウト、書き出しの失敗) しても接続は保たれます。`exec_run` と `job_start` はコマンドを実行せず、失敗の理由 (`--redact` を適用した標準エラーの要約を含む) をエラーで返します。成功する `env_init`、または `env_clear` で回復します。失敗した `env_init` は状態を変えません。
- 接続が閉じたときに初期化が終わっていなければ、初期化のプロセスを子孫ごと止め、一時ディレクトリを削除します。
- 初期化は起動 1 回につき 1 回です。自動の再試行はしません。

`sys_get_info` の `session_env` で状態を確認できます。

| 項目 | 内容 |
|---|---|
| `state` | `initializing` (起動時の初期化の実行中)、`failed` (起動時の初期化が失敗し、まだ回復していない)、`ready` (それ以外) |
| `source` | 現在の状態の起点。`startup` または `env_init`。初期化がまだない場合と `env_clear` の後は省略 |
| `initialized` | セッション環境が空でない場合に `true` |

Table: sys_get_info の session_env の項目

## 動作の規則

- 各 `env_init` は `backscratcher` の元の環境から始め、成功時に前のセッション環境を置き換えます。セットアップを重ねる場合は 1 回の `env_init` の中で連結します。初期化を繰り返しても `PATH` は累積しません。
- セットアップが非 0 で終了、タイムアウト、キャンセル、または環境を書き出せなかった場合は、前のセッション環境を変更しません。終了コード、標準出力、標準エラー出力と理由を返します。
- セットアップがエラーを表示しても終了コード 0 で終われば成功として扱います。
- `env_clear` は保持中の差分を消去します。実行中のプロセスは起動時の環境を保ちます。
- `sys_get_info` は、`env_init` が公開されている場合、または起動時の初期化が指定されている場合に `session_env` を返します。状態 (`state`、`source`)、初期化の有無、使用したシェル、初期化時刻 (RFC 3339)、追加・変更・削除された名前を確認できます。

子プロセスの環境は次の順に組み立てます。

```mermaid
flowchart LR
    A["backscratcher の環境"] --> B["セッション環境"]
    B --> C["プロキシと DNS の自動設定"]
    C --> D["--unset-env"]
    D --> E["呼び出しの env"]
```

Figure: 子プロセスの環境変数の適用順

セッション環境は `exec_run` と `job_start` (疑似端末を含む) に適用します。`exec_sudo` と管理ツール、`env_init` 自身には適用しません。後から適用されるプロキシと DNS の設定が優先され、`--unset-env` に一致する変数は取り除かれます。呼び出しの `env` は最後に適用されます。

初期化の差分では、`=` で始まる名前、`PWD`、`OLDPWD`、`SHLVL`、`_`、`BACKSCRATCHER_ENV_CAPTURE`、`BACKSCRATCHER_ENV_CAPTURE_EXE`、`PSModulePath`、`PSExecutionPolicyPreference` を無視します。比較は Linux では大文字小文字を区別し、Windows では区別しません。無効な UTF-8 を含む項目は変更なしとして扱います。追加・変更・削除の名前はソートして返します。

## 制限オプションと監査

`env_init` は `exec_run` と同じ制限を受けます。`--allow-command` ではシェル自体が許可されている必要があり、`--deny-command` は書き出し役を連結する前のコマンド文字列を検査します。`--allow-path` と `--allow-read-path` は `cwd` を読み取りパスとして検査します。`--unset-env` は初期化プロセスにも、その後の子プロセス環境にも適用されます。既定の読み取り専用では `env_init` と `env_clear` は公開されません (`--allow-write` で公開します)。

起動時の初期化は、管理者が起動時に指定する設定として扱い、ツール呼び出しの制限 (`--tools`、`--allow-write`、`--confirm`、`--allow-command`、`--deny-command`、`--allow-path`、`--allow-read-path`) を適用しません。`--unset-env` は初期化のプロセスと後続の子プロセスに適用し、`--redact` は失敗の理由に適用します。

`--allow-command` を指定している間は、`env_init` のセットアップ コマンドが `PATH`、`PATHEXT`、`LD_PRELOAD`、`LD_LIBRARY_PATH` などの実行ファイルの探索と読み込みに関わる変数 (一覧は [許可コマンドと環境変数](operations.md#許可コマンドと環境変数)) を追加・変更・削除すると、`env_init` はエラーになり、セッション環境は直前のままです。`exec_run` と `job_start` の `env` で同じ変数を指定した呼び出しも拒否します。起動時の初期化 (`--init-command`) は管理者の設定として信頼し、その `PATH` の変更は基準の `PATH` として使います。`argv` で起動するプログラムは、基準の `PATH` で同じ名前を解決した実行ファイルと同じファイルでなければ拒否します。`--allow-command` は OS の権限境界ではありません。シェルを許可した場合は、シェルの中で `PATH` を変更できます。

操作ログには `session_env_init` と `session_env_clear` が記録されます。初期化の記録には起点 (`source`: `startup` または `env_init`)、シェル、成否、変数名または失敗理由が含まれます。環境変数の値は記録しません。起動時の初期化のコマンド文字列も記録しません。ただし、`env_init` のコマンドは通常の `tool_call` 引数として記録されるため、秘密の値をコマンド文字列に含めないでください。

## 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
|---|---|---|
| 自動テスト (Windows) | 検証済 | Windows 11 x86_64 で `go test ./...` を実行。Windows PowerShell 5.1 と pwsh 7.7 のセッション環境テストを含む |
| 自動テスト (Linux) | 検証済 | Linux/amd64 向けテスト バイナリ (`CGO_ENABLED=0`) を WSL 上の Oracle Linux 8 x86_64 で実行 |
| CI (Ubuntu、Windows、macOS) | 検証済 | GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS) で `go test ./...` を実行。`ubuntu-latest` は `go test -race ./...` も実行 |
| 起動時の初期化 (自動テスト) | 検証済 | Windows 11 x86_64 の `go test ./...` で、インメモリの MCP 接続による接続後の開始、待機、状態、失敗と回復、制限、操作ログを確認。起動オプションの解析と `probe.sh` の引用も確認 |
| 空白や引用符を含む起動オプションの `--args-b64` での受け渡し (自動テスト) | 検証済 | `go test ./cmd/backscratcher` で、`backscratcher args encode` の出力を `--args-b64` に渡すと、空白、`"`、`'`、`$`、`\`、改行、非 ASCII を含む `--init-command` などの値が元に戻ることを確認。WSL2 (Oracle Linux 8.10、amd64)、Go 1.27.4 |
| 起動時の初期化 (実機) | 検証済 | Windows 11 (x64) の実機で、接続先を SSH なしで直接起動 (`backscratcher session start -- backscratcher --mcp --init-shell cmd --init-command ...`)。名前に空白を含むディレクトリに置いた MSVC の `cmd` 用バッチ (改行は CRLF) を指定し、`sys_get_info` が待たずに `initializing` を返すこと、初期化前に届いた `exec_run` が待って MSVC 19.44 の `cl.exe` でビルドできること (`powershell`、`cmd`、`argv`)、失敗時の理由付きエラー (`--redact` 適用)、`env_init` と `env_clear` による回復、操作ログ、`probe.sh` が初期化を待たないことを確認 |
| `authorized_keys` の `command=` での固定 | 検証済 | Podman コンテナー (Oracle Linux 10.2、OpenSSH 9.9p1、backscratcher v20261208.0.0 linux-amd64) へ WSL2 から `ssh -T` で接続し、`authorized_keys` の `command=` と `sshd_config` の `ForceCommand` で起動オプション (`--allow-write` や `--redact` 等) を固定できることを確認 |
| `env_init` と `env_clear` が非公開の構成での失敗 | 検証済 | 自動テスト (インメモリの MCP 接続)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)) と Linux (WSL2) |
| 実際の MSVC 環境の取り込み | 検証済 | Windows 11 (x64) の実機で、接続先を SSH なしで直接起動 (`backscratcher session start -- backscratcher --mcp`)。MSVC の環境を設定する `cmd` 用のバッチ (改行は CRLF) を `env_init` で取り込み、MSVC 19.50 の `cl.exe` で `powershell`、`cmd`、`argv` の 3 通りのビルドと実行、再初期化、失敗時の維持、`env_clear`、操作ログに値が残らないことを確認 |
| Linux 接続先への SSH 接続 | 検証済 | Podman コンテナー (Oracle Linux 10.2、OpenSSH 9.9p1、backscratcher v20261208.0.0 linux-amd64) へ WSL2 から `ssh -T` で接続。`env_init` による環境変数の追加と `PATH` の変更、`exec_run` と `job_start` への反映、`env_clear` による消去、および接続終了 (`session stop`) 後の再接続で環境が残らないことを確認 (Linux 実機は未検証) |
| arm64 の Linux への SSH 経由の接続 (CI の `ubuntu-24.04-arm`、Oracle Linux 10 のコンテナーの sshd、OpenSSH 9.9p1) | 検証済 | CI (`skills` ジョブの `ssh-e2e.test.sh`)。`ubuntu-24.04-arm` の Docker Engine で動かす Oracle Linux 10.3 のコンテナーの sshd (OpenSSH 9.9p1) に、ランナーの OpenSSH 9.6p1 のクライアントから `127.0.0.1` に公開したポートで接続。connect スキルの `detect.sh`、`deploy.sh`、`status.sh`、`probe.sh` の実行と、`session start` 経由の `sys_get_info` (アーキテクチャーが `arm64`)、`exec_run`、`fs_write` と `fs_read`、`transfer_push` (1[MiB]、SHA-256 の一致)、`env_init` (次の `exec_run` への反映)、`forward_open` のローカル転送、クライアント経由の HTTP プロキシ (コンテナーの `curl` から手元の待ち受けへの 1 回の要求と、`proxy_status` のイベント)、`--remote-dns` での `getaddrinfo` (`getent ahosts`) と `dns_status`。`ubuntu-latest` (amd64) でも同じ手順を実行 |
| arm64 の Windows 実機への SSH 経由の接続 | 未検証 | arm64 の Windows での実機検証 |
| Windows Server 2025 への SSH 経由の接続 (CI の `windows-latest`、同じランナーの sshd、OpenSSH_for_Windows 9.5p2) | 検証済 | CI (`ssh-windows` ジョブの `ssh-windows.test.sh`)。`windows-latest` (Windows Server 2025 Datacenter、10.0.26100.33828) で OpenSSH のサーバー (OpenSSH_for_Windows 9.5p2) を起動し、ランナーの管理者の利用者のテスト用の鍵を `administrators_authorized_keys` に登録して、同じランナーの Git for Windows の bash から、Git for Windows の OpenSSH のクライアント (OpenSSH 10.6p1) で `127.0.0.1` に接続。sshd の既定のシェル (`DefaultShell`) を、未設定 (cmd)、Windows PowerShell 5.1、PowerShell 7、Git for Windows の bash の順に変え、それぞれで connect スキルの `detect.sh`、`deploy.sh`、`status.sh`、`probe.sh`、`uninstall.sh` の実行と、`session start` 経由の `sys_get_info`、`exec_run`、`fs_write` と `fs_read`、`env_init` (次の `exec_run` への反映)、`forward_open` のローカル転送 (手元の待ち受けへの 1 回の要求) |
| macOS 実機 | 未検証 | macOS 実機での検証 |

Table: セッション環境の検証済みの範囲

## 制限

- 引き継ぐのは環境変数だけです。作業ディレクトリ、関数、alias、シェル オプション、export していないシェル変数は引き継ぎません。
- セッション環境は接続単位で共有され、呼び出し元ごとには分かれません。
- `exec_sudo` と管理ツールには適用しません。
- `backscratcher` が強制終了された場合、一時ディレクトリが残ることがあります。ディレクトリは所有者だけが使える権限で作成されます。
- `--init-command` の文字列は `backscratcher` の起動引数なので、同じ接続先の他の利用者からプロセスの一覧 (`ps`、タスク マネージャーなど) で見える場合があります。秘密の値 (パスワード、トークンなど) は `--init-command` に直接書かず、スクリプトの中や本人だけが読めるファイルから参照してください。
- 読み取り専用 (`--allow-write` なし) や `--tools` で `env_init` と `env_clear` が公開されていない構成では、起動時の初期化が失敗すると、接続中に回復する手段がありません。`exec_run` と `job_start` はエラーを返し続けます。セットアップか起動オプションを直して `backscratcher --mcp` を起動し直してください。このような構成では、接続後に `session_env.state` が `failed` でないことを確かめます。
- 起動時の初期化は `--confirm` による利用者の確認の対象になりません。確認を求めたい場合は、起動オプションを使わず `env_init` を使ってください。
- 起動時の初期化の標準出力と標準エラー出力は、失敗時の理由の要約以外は返しません。出力を確かめたい場合は、同じコマンドを `env_init` で実行します。
- `probe.sh` (`backscratcher-connect` スキル) は起動オプションが受け付けられることだけを確かめ、初期化の完了は待ちません。
