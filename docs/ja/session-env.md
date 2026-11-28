# セッション環境

`env_init` は、セットアップ スクリプトが設定する環境変数を同じ `host-shell` セッションの後続コマンドへ引き継ぎます。Windows の MSVC Build Tools (`vcvars64.bat`) や、Linux プロジェクトの `env.sh` などを使う場合に利用します。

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

環境変数の記録には、`host-shell` 自身を使います。`host-shell` は、セットアップ コマンドと同じシェルの中から、その時点の環境変数をファイルに書き出す役 (書き出し役) として呼び出されます。標準出力を環境変数の搬送に使わないため、バナーや文字コードの影響を受けません。書き出し役は標準出力へ何も書かず、結果は所有者だけがアクセスできる一時ディレクトリ内の JSON ファイルに保存します。

比較の起点をシェルの起動後、セットアップ コマンドの直前に取るため、シェル起動時に追加される変数 (pwsh が `PATH` に追加する自身のディレクトリなど) は差分に入りません。自動設定されるプロキシや DNS の変数も初期化の前後で同じため、通常は差分に入りません。

## 使い方

### MCP

まず `sys_get_info` の `session_env` を確認します。既に初期化済みなら、同じ用途のセットアップを提案し直さず、保持中のシェルと変数名を確認します。セットアップ スクリプトを実行する前に利用者へどのスクリプトを使うか尋ね、パスを推測しないでください。

`env_init` には、現在のシェルで実行する `command` と任意の `shell`、`cwd`、`timeout_sec`、`output_encoding` を渡します。たとえば MSVC 用の一般的な配置では、`cmd` でバッチを呼びます。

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

PowerShell から MSVC の環境を設定する場合は、利用者の環境にある `Enter-VsDevShell` などの PowerShell 用初期化方法を確認します。`.bat` は `cmd` で実行し、`call` を付けます。

成功すると `applied: true` と、追加・変更・削除された環境変数名 (`added`、`changed`、`removed`) が返ります。値は応答にも `sys_get_info` にも含まれません。値を確かめる場合は `exec_run` で個別に読み取ります。

以後の `exec_run` と `job_start` はセッション環境を使います。`cwd`、シェル関数、alias、シェル オプションは引き継がれないため、必要な作業ディレクトリは各呼び出しの `cwd` で指定します。環境変数は現在の接続全体で共有されます。

### CLI

`host-shell session start` で接続を保ち、その同じセッションを選択した `host-shell call` から `env_init` を実行します。PowerShell の引用規則で JSON が壊れないよう、`--json -` と標準入力を使えます。

```powershell
@'
{"shell":"cmd","command":"call \"C:\\BuildTools\\VC\\Auxiliary\\Build\\vcvars64.bat\"","cwd":"C:\\src","timeout_sec":120}
'@ | host-shell call env_init --json -
@'
{"argv":["cl","/nologo","example.c"]}
'@ | host-shell call exec_run --json -
```

`host-shell call` は同じ名前のセッションを共有します。`host-shell session stop` でセッションを終了すると、保持した環境も破棄されます。CLI の開始・呼び出し手順は [MCP を登録できないエージェントからの CLI での利用](cli-without-mcp.md) を参照してください。

## 動作の規則

- 各 `env_init` は `host-shell` の元の環境から始め、成功時に前のセッション環境を置き換えます。セットアップを重ねる場合は 1 回の `env_init` の中で連結します。初期化を繰り返しても `PATH` は累積しません。
- セットアップが非 0 で終了、タイムアウト、キャンセル、または環境を書き出せなかった場合は、前のセッション環境を変更しません。終了コード、標準出力、標準エラー出力と理由を返します。
- セットアップがエラーを表示しても終了コード 0 で終われば成功として扱います。
- `env_clear` は保持中の差分を消去します。実行中のプロセスは起動時の環境を保ちます。
- `sys_get_info` は `env_init` が公開されている場合に `session_env` を返します。初期化の有無、使用したシェル、初期化時刻 (RFC 3339)、追加・変更・削除された名前を確認できます。

子プロセスの環境は次の順に組み立てます。

```mermaid
flowchart LR
    A["host-shell の環境"] --> B["セッション環境"]
    B --> C["プロキシと DNS の自動設定"]
    C --> D["--unset-env"]
    D --> E["呼び出しの env"]
```

Figure: 子プロセスの環境変数の適用順

セッション環境は `exec_run` と `job_start` (疑似端末を含む) に適用します。`exec_sudo` と管理ツール、`env_init` 自身には適用しません。後から適用されるプロキシと DNS の設定が優先され、`--unset-env` に一致する変数は取り除かれます。呼び出しの `env` は最後に適用されます。

初期化の差分では、`=` で始まる名前、`PWD`、`OLDPWD`、`SHLVL`、`_`、`HOST_SHELL_ENV_CAPTURE`、`HOST_SHELL_ENV_CAPTURE_EXE`、`PSModulePath`、`PSExecutionPolicyPreference` を無視します。比較は Linux では大文字小文字を区別し、Windows では区別しません。無効な UTF-8 を含む項目は変更なしとして扱います。追加・変更・削除の名前はソートして返します。

## 制限オプションと監査

`env_init` は `exec_run` と同じ制限を受けます。`--allow-command` ではシェル自体が許可されている必要があり、`--deny-command` は書き出し役を連結する前のコマンド文字列を検査します。`--allow-path` と `--allow-read-path` は `cwd` を読み取りパスとして検査します。`--unset-env` は初期化プロセスにも、その後の子プロセス環境にも適用されます。`--read-only` では `env_init` と `env_clear` は公開されません。

セッション環境によって `PATH` を変更すると、`--allow-command` で許可した名前 (例: `cl`) が別の場所にある同名の実行ファイルを指す場合があります。これは `exec_run` の `env` による `PATH` の変更にもある性質で、セッション環境では後続のすべての実行に及びます。`--allow-command` は OS の権限境界ではありません。

操作ログには `session_env_init` と `session_env_clear` が記録されます。初期化の記録にはシェル、成否、変数名または失敗理由が含まれます。環境変数の値は記録しません。ただし、初期化コマンド自体は通常の `tool_call` 引数として記録されるため、秘密の値をコマンド文字列に含めないでください。

## 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
|---|---|---|
| 自動テスト (Windows) | 検証済 | Windows 11 x86_64 で `go test ./...` を実行。Windows PowerShell 5.1 と pwsh 7.7 のセッション環境テストを含む |
| 自動テスト (Linux) | 検証済 | Linux/amd64 向けテスト バイナリ (`CGO_ENABLED=0`) を WSL 上の Oracle Linux 8 x86_64 で実行 |
| CI (Ubuntu、Windows、macOS) | 未検証 | GitHub Actions の 3 OS マトリックスによる検証 |
| 実際の MSVC 環境の取り込み | 検証済 | Windows 11 (x64) の実機で、接続先を SSH なしで直接起動 (`host-shell session start -- host-shell --mcp`)。MSVC の環境を設定する `cmd` 用のバッチ (改行は CRLF) を `env_init` で取り込み、MSVC 19.50 の `cl.exe` で `powershell`、`cmd`、`argv` の 3 通りのビルドと実行、再初期化、失敗時の維持、`env_clear`、操作ログに値が残らないことを確認 |
| Linux 実機からの SSH 接続 | 未検証 | Linux 実機から SSH 接続して `source env.sh` を取り込む検証 |
| arm64 | 未検証 | arm64 環境での実機検証 |
| Windows 接続先への SSH 接続 | 未検証 | SSH 経由の Windows 接続先での実機検証 |
| macOS 実機 | 未検証 | macOS 実機での検証 |

## 制限

- 引き継ぐのは環境変数だけです。作業ディレクトリ、関数、alias、シェル オプション、export していないシェル変数は引き継ぎません。
- セッション環境は接続単位で共有され、呼び出し元ごとには分かれません。
- `exec_sudo` と管理ツールには適用しません。
- `host-shell` が強制終了された場合、一時ディレクトリが残ることがあります。ディレクトリは所有者だけが使える権限で作成されます。
