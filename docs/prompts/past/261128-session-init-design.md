<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-11-29 09:43:44 JST
最終更新エージェント: kiro
稼働 OS: Windows
上流文書: `261128-session-init-overview.md` (全体管理文書)、`261128-session-init-discussion.md` (検討用 Markdown、合意版: 版 4)、`261128-session-init-lightadr.md` (簡易 ADR)。いずれも削除されている場合があります。
下流文書: `261128-session-init-backlog.md` (残課題一覧)、`261128-session-init-validation.md` (検証記録)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキル (c-modernization-kit リポジトリの `app/general/.agents/skills/agree-before-implement/SKILL.md`) を読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認し、決定事項を簡易 ADR で、判断の経緯を検討用 Markdown の Q&A で確認します。存在しない場合は、この文書を単体の最終仕様として扱います。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 接続後の初期化処理 (セッション環境の取り込み) 最終仕様

版: 4

## 目的と前提

Windows や Linux の接続先で、接続後に MSVC Build Tools の環境 (`call vcvars64.bat`) や `source env.sh` などの初期化を 1 回実行し、それが設定した環境変数を以後のコマンド実行へ引き継げるようにします。現在の `exec_run` と `job_start` は、呼び出しのたびに新しいプロセスを起動するため、あるコマンドの中で実行した初期化の効果は、そのプロセスが終わると消えます。

- 方式は、初期化を 1 回だけ子プロセスで実行し、初期化の前後で変わった環境変数を接続先の `host-shell --mcp` のプロセスに保存して、以後の実行に適用する方式です。保存した状態を「セッション環境」と呼びます。
- 引き継ぐのは環境変数だけです。作業ディレクトリ、シェルの関数、alias、シェルのオプションは引き継ぎません。作業ディレクトリは従来どおり、呼び出しごとの `cwd` で指定します。
- セッション環境を適用するのは `exec_run` と `job_start` だけです。`exec_sudo` と管理ツール (`svc_*`、`log_query`、`proc_kill` など) には適用しません。
- セッション環境は、接続先の `host-shell --mcp` のプロセスごとに 1 つです。そのプロセスを使うすべての呼び出しで共有します。`host-shell session` を使う CLI での利用では、同じセッションを使う複数の `host-shell call` が 1 つのセッション環境を共有します。呼び出し元ごとには分けません。
- 初期化は、`env_init` による接続後の指定と、`host-shell --mcp` の `--init-shell`、`--init-command` による起動時の指定を使えます。起動時初期化は、MCP 接続を成立させた後にバックグラウンドで実行し、最初の応答を遅らせません。
- 対象は Windows と Linux の接続先です。MCP 経由と、CLI (`host-shell session` / `call`) 経由の両方で同じツールを使います。

> [!NOTE]
> 用語の「セッション」は、この仕様では 2 つの意味があります。「セッション環境」の「セッション」は、接続先の `host-shell --mcp` のプロセスが生きている間 (接続が続く間) を指します。CLI の `host-shell session` は、手元で常駐して接続を保つ中継のプロセスです。ツールの名前には「セッション」を使わず、混同を避けます。

## ツール

### 名前と分類

| ツール | 内容 | グループ | 注釈 |
| --- | --- | --- | --- |
| `env_init` | 初期化のコマンドを 1 回実行し、変わった環境変数をセッション環境として保存する | `exec` | `destructiveHint: true`、`openWorldHint: false` |
| `env_clear` | セッション環境を消去し、初期化なしの状態へ戻す | `exec` | `destructiveHint: false`、`idempotentHint: true`、`openWorldHint: false` |

Table: 追加するツール

> [!NOTE]
> 名前の付け方は、既存のツールと同じく「対象_動作」の 2 語にそろえます (`exec_run`、`job_start`、`fs_read`、`proxy_rules_update`、`sys_get_info`)。
>
> - 対象は `env` です。ツールが扱うのは「以後の実行に渡す環境変数」であり、`exec_run` の引数 `env` (その呼び出しだけの追加・上書き) と同じ名詞で結びつきます。`session` は CLI の `host-shell session` と紛らわしいため使いません。
> - 動作は、既存の動詞の語彙 (`run`、`start`、`stop`、`update`、`open`、`close`) に近い `init` (初期化) を使います。利用者の依頼の言葉 (接続後の初期化処理) にも合います。
> - 消去を別のツールにするのは、次の 3 つの理由からです。消去はコマンドを実行しないため、`--allow-command` や `--deny-command` の対象にしないほうが自然です。`host-shell call env_clear` のように、CLI のエージェントの許可設定でツールごとに許可を分けられます (`call` の直後にツール名を置く既存の規則に合います)。`exec_run` と `job_start` のように、引数の組み合わせで別の動作をするツールを増やしません。
> - 別の案として、`env_init` に `clear: true` の引数を加える形も考えられますが、上の 3 つの理由から採りません。
> - `env_clear` の注釈は、コマンドを実行せず、`host-shell` のメモリ上の状態を捨てるだけのため、`fs_mkdir` と同じ形 (`additive(true)` の再利用) にします。`--read-only` と `--confirm destructive` の判定は、`readOnlyHint` を持たないかどうかで決まるため、注釈の値に関わらず `env_init` と同じく適用されます。

`registerExec` で、`job_list` の後 (`exec_sudo` の前) に登録します。ツールの一覧の並びは登録順です。

### env_init

説明文 (`Description`、MCP のツール説明としてそのまま使います):

```text
Run a setup command once, such as MSVC vcvars64.bat or a site-specific .cmd wrapper (shell cmd, with call), ". ./env.sh" (sh or bash), or Enter-VsDevShell (powershell or pwsh), and keep the environment variables it adds, changes or removes as the session environment. exec_run and job_start then start every process with them until env_clear, the next env_init, or the end of this connection; exec_sudo and the admin tools do not use them. Each call starts from the host's original environment and replaces the previous session environment, so repeating a setup does not grow PATH; put several setup steps in one command line (for example call a.bat && call b.bat). Only variables carry over, not the working directory, shell functions or aliases. If the command exits non-zero, times out or is cancelled, nothing changes and exit_code, stdout and stderr are returned with applied false. The response lists the names, never the values, of the variables that changed. Use it when build tools such as cl, link, nmake or a cross compiler are not found on PATH, and ask the user which setup command to run before calling it.
```

`Title` は `Initialize session environment` です。

引数:

| 引数 | 型 | 必須 | 内容 |
| --- | --- | --- | --- |
| `command` | string | 必須 | 初期化のコマンド ライン。`shell` が解釈する。このコマンドが終了した時点の環境変数の変化を保存する |
| `shell` | string | | `command` を解釈するシェル。Windows は `cmd`、`powershell`、`pwsh`。Linux は `sh`、`bash`、`pwsh`。省略時は `sys_get_info` の `default_shell` (`exec_run` と同じ) |
| `cwd` | string | | 初期化のコマンドの作業ディレクトリ。省略時は `host-shell` の作業ディレクトリ。セッション環境には保存しない |
| `timeout_sec` | integer | | タイムアウト秒数。省略時は `--timeout`、上限は `--max-timeout` (`exec_run` と同じ) |
| `output_encoding` | string | | 標準出力・標準エラーの文字コード。省略時は `auto` (`exec_run` と同じ) |

Table: env_init の引数

引数の `jsonschema` の説明文 (英語):

| 引数 | 説明文 |
| --- | --- |
| `command` | `setup command line run in shell; the environment it leaves behind is kept (for example call "C:\\path\\to\\vcvars64.bat" for cmd, or . ./env.sh for sh or bash)` |
| `shell` | `shell for command: sh, bash or pwsh on Linux; cmd, powershell or pwsh on Windows (default: default_shell in sys_get_info); write command for this shell (vcvars64.bat needs cmd)` |
| `cwd` | `working directory of the setup command (default: server startup directory); not kept in the session environment` |
| `timeout_sec` | `timeout in seconds; kills the process tree on expiry and leaves the session environment unchanged` |
| `output_encoding` | `stdout/stderr encoding: auto (default), utf-8, system, or a charset name (shift_jis, euc-jp, utf-16le, ...)` |

Table: env_init の引数の説明文

> [!NOTE]
> 引数は `exec_run` の `CommandSpec` から、初期化に意味のあるものだけを選びます。`argv` は使いません。初期化のコマンドの後ろに書き出し役の呼び出しをつなぐため、シェルのコマンド ラインだけを受け付けます。`env` は使いません。初期化のプロセスは `host-shell` の元の環境から始め、呼び出しの `env` で与えた変数は比較の起点に入ってしまい、「変わった変数」として保存されないためです。初期化に必要な変数は、`command` の中で設定します。`stdin` は使いません (標準入力は閉じます)。

応答 (`EnvInitOutput`。`proc.Result` を埋め込み、`exec_run` と同じ項目を持ちます):

| 出力 | 型 | 内容 |
| --- | --- | --- |
| `exit_code` | integer | シェルの終了コード。初期化のコマンドが 0 以外で終わったときはその値。強制終了時は `-1` |
| `stdout`、`stderr` | string | 初期化のコマンドの出力 (`--redact` を適用)。書き出し役は何も出力しない (失敗時だけ標準エラーに 1 行) |
| `stdout_truncated`、`stderr_truncated`、`stdout_encoding`、`stderr_encoding`、`timed_out`、`cancelled`、`duration_ms` | `exec_run` と同じ | `exec_run` の出力と同じ |
| `applied` | boolean | セッション環境を置き換えた場合に `true` |
| `reason` | string | 置き換えなかった理由。`exit_code` (0 以外の終了コード)、`timed_out`、`cancelled`、`capture_failed` (終了コードは 0 だが環境変数を取得できなかった)。`applied` が `true` のときは省略 |
| `message` | string | 次の操作の手がかりとなる 1 文 (英語)。失敗時と、変わった変数がなかった場合に付く |
| `added`、`changed`、`removed` | string[] | 追加、変更、削除された環境変数の名前 (値は含めない)。`applied` が `true` のときだけ付き、空でも配列で返す。名前の昇順 |

Table: env_init の出力

> [!NOTE]
> 応答に削除された変数の名前 (`removed`) を含めます。理由は次のとおりです。削除は以後の実行に影響するため (例: 初期化が `X` を消した)、エージェントが結果を理解するのに必要です。名前は追加・変更と同じく秘密の値を含まず、値は含めないため、漏れる情報が増えません。

エラー:

- 実行を始める前に分かる誤りは、`isError: true` のツール エラーにします。`command` が空、未対応のシェル (`shell "x" is not supported on this OS (use ...)`)、`output_encoding` が不正、`--allow-command` などの制限違反 (`policy:` で始まる)、一時ディレクトリを作れない、書き出し役の実行ファイル (`os.Executable`) を取得できない、プロセスを起動できない。
- 初期化のコマンドが失敗した場合 (0 以外の終了コード、タイムアウト、中断、書き出しの失敗) は、ツール エラーにせず、通常の結果として `exit_code`、`stdout`、`stderr` を返します。`applied` は `false` で、セッション環境は変更しません (前回の状態のままです)。`exec_run` が 0 以外の終了コードを通常の結果として返すのと同じ扱いです。
- 呼び出しが中断された場合は、他のツールと同じく、結果に `cancelled: true` を付け、ラッパーが `cancelled:` で始まるエラーにします。

`message` の例 (`reason` ごと):

| `reason` | `message` |
| --- | --- |
| `exit_code` | `the setup command exited with code N, or the capture after it failed (see stderr); the session environment was not changed. Fix the command and call env_init again.` |
| `timed_out` | `the setup command timed out; the session environment was not changed. Raise timeout_sec or simplify the command.` |
| `cancelled` | `the call was cancelled; the session environment was not changed.` |
| `capture_failed` | `the setup command exited with code 0 but the environment was not captured (does it call exit, or end in a comment?); the session environment was not changed.` |
| (成功で変更なし) | `the setup command changed no variables; the session environment is now empty.` |

Table: message の例

### env_clear

説明文 (`Description`):

```text
Discard the session environment set by env_init so that exec_run and job_start start from the host's original environment again. Running commands and jobs keep the environment they started with. Succeeds with cleared false when there is nothing to clear.
```

`Title` は `Clear session environment` です。引数はありません。

| 出力 | 型 | 内容 |
| --- | --- | --- |
| `cleared` | boolean | セッション環境があり、消去した場合に `true`。もとから空だった場合は `false` (エラーにしない) |
| `variables` | integer | 消去した、追加・変更・削除の変数の合計数 |

Table: env_clear の出力

### セッション環境の確認

専用の確認ツールは設けません。`sys_get_info` の出力に、`session_env` を加えます。

```json
"session_env": {
  "state": "ready",
  "source": "env_init",
  "initialized": true,
  "shell": "cmd",
  "initialized_at": "2026-11-28T09:30:00+09:00",
  "added": ["INCLUDE", "LIB", "LIBPATH", "VCToolsInstallDir"],
  "changed": ["PATH"],
  "removed": []
}
```

| 出力 | 型 | 内容 |
| --- | --- | --- |
| `session_env.state` | string | 初期化の状態: `initializing`、`ready`、`failed` |
| `session_env.source` | string | 状態の起点: `startup` または `env_init`。初期化が始まる前は省略 |
| `session_env.initialized` | boolean | 現在のセッション環境スナップショットが空でない場合に `true` |
| `session_env.shell` | string | 成功した初期化に使ったシェル (`initialized` が `true` のときだけ) |
| `session_env.initialized_at` | string | 設定した時刻 (RFC 3339) (`initialized` が `true` のときだけ) |
| `session_env.added`、`changed`、`removed` | string[] | 現在のスナップショットに対応する名前の一覧 (`initialized` が `true` のときだけ) |

Table: sys_get_info の session_env

起動時初期化が設定されている場合、または `env_init` が公開されている場合に `session_env` を出力します。どちらにも該当しない場合は省略します。起動時初期化が設定されている場合は、`env_init` が非公開でも状態を確認できます。

> [!NOTE]
> 確認の手段を、ツールではなく `sys_get_info` の項目にする理由は 3 つです。`sys_get_info` はエージェントが最初に呼ぶツールで (`instructions` と `help_get` がそう案内している)、セッション環境があるかどうかを最初に知りたい場面 (CLI で複数の `host-shell call` が 1 つのセッション環境を共有する場合や、長い作業の途中で文脈を失った場合) に合います。ツールを増やさずに済み、`--tools` や `--confirm` の指定を増やしません。読み取り専用の情報なので、`readOnlyHint` を持つ既存のツールで扱えます。値は返さず、名前だけを返します。値が必要な場合は、`exec_run` で個別に確かめます (例: `echo %PATH%`)。
>
> 初期化に使ったコマンドは `session_env` に含めません。起動時初期化のコマンド文字列は操作ログにも記録しません。`env_init` の引数は、既存の `tool_call` 記録の規則に従います。

### 制限オプションの適用

`env_init` は `exec_run` と同じ分類 (コマンド実行) と同じ制限を適用します。`env_clear` は、ツールの公開範囲と確認の対象になりますが、コマンドを実行しないため、コマンドとファイルの場所の検査はありません。

| オプション | `env_init` | `env_clear` |
| --- | --- | --- |
| `--tools` | `exec` グループに属する。ツール名 `env_init`、`env_clear` でも指定できる | 同じ |
| `--read-only` | `readOnlyHint` を持たないため公開しない | 同じ |
| `--confirm` | `exec`、`destructive`、`env_init` の指定で、呼び出しごとに利用者の確認を求める | `exec`、`destructive`、`env_clear` の指定で確認を求める |
| `--allow-command` | 起動するプログラムとして `shell` (省略時は既定シェル) を検査する。`exec_run` の `command` と同じ。シェル自体の許可が必要 | 対象外 |
| `--deny-command` | `command` の文字列を正規表現で検査する (書き出し役の呼び出しを連結する前の文字列) | 対象外 |
| `--allow-path`、`--allow-read-path` | `cwd` を読み取りとして検査する | 対象外 |
| `--unset-env` | 初期化のプロセスの環境と、セッション環境の適用の両方に適用する ([適用](#適用) を参照) | 対象外 |
| `--redact` | 応答の全文字列に適用する | 対象外 |

Table: 制限オプションの適用

- `--tools` で `env_init` だけを除外した場合 (`all,-env_init`)、`env_clear` は公開されたままですが、消去するものはありません。両方を除外する場合は `all,-env_init,-env_clear` と指定します。
- `PATH` の限界: セッション環境で `PATH` を変えると、`--allow-command` で許可した名前 (例: `cl`) が、別の場所の同じ名前のプログラムを指すことがあります。`exec_run` の `env` 引数でも起きることですが、セッション環境では以後のすべての実行に及びます。この点は制限の限界として、正本ドキュメントに記載します。`--allow-command` を指定していても `env_init` を無効にはしません。

## 環境の取得

### 書き出し役としての host-shell

初期化のコマンドの最後に、`host-shell` 自身を書き出し役として呼び、環境変数を一時ファイルへ書き出させます。Windows と Linux の両方で同じ実装を使います。初期化のコマンドを実行するプロセスの標準出力を読み取る方式 (`set` の出力、`env -0` の出力) は使いません。文字コード (OEM コード ページで表せない文字の欠落)、値に含まれる改行、初期化のバナーの混入、`env -0` の有無に左右されないようにするためです。

書き出し役は、`askpass.Serve` と同じ作りにします。

- 新しいパッケージ `internal/sessionenv` に `Serve() (ran bool, code int)` を置き、`cmd/host-shell/main.go` の `main` の先頭 (`askpass.Serve()` の直後。ログの設定の後、他のサブコマンドの判定より前) で呼びます。`ran` が `true` のとき、`main` は `code` で終了します。
- 書き出し役として動く条件は、次の 2 つを両方満たす場合です。
  - 環境変数 `HOST_SHELL_ENV_CAPTURE` が空でない (値は出力先のディレクトリの絶対パス)
  - コマンド ラインの引数が 1 つだけで、その値が `__capture-env-before` (初期化の直前の書き出し) または `__capture-env` (初期化の後の書き出し) である (`len(os.Args) == 2`)
- 隠しサブコマンドだけにも、環境変数だけにもしない理由は次のとおりです。環境変数だけで判定すると、初期化のコマンドの中で別の `host-shell` (例: 入れ子の `host-shell --mcp`) を起動した場合に、環境が引き継がれて誤って書き出し役になります。固定の 1 引数も要求すれば、`askpass.Serve` の「単一の引数を要求する」と同じ効果で誤作動を防げます。出力先のパスを環境変数で渡すのは、パスに空白、括弧、`%`、`^`、`&` などが含まれても、シェルごとの引用の規則に影響されないようにするためです。
- 書き出し役は、標準出力に何も書きません。診断は標準エラーに `host-shell env capture: <原因>` の 1 行を書き、終了コード 1 で終了します。成功時は 0 です。ログの初期化、操作ログ、ジョブ管理などは行いません (`main` の他の処理に入る前に終了します)。
- 書き出し役の実行ファイルのパスは、同じく環境変数 `HOST_SHELL_ENV_CAPTURE_EXE` で渡します (値は `os.Executable()`)。連結するコマンド ラインには、このパスを直接書かず、環境変数の展開 (`%VAR%`、`$VAR`、`$env:VAR`) で参照します。パスの引用の規則 (特に `cmd`) を避けるためです。
- `HOST_SHELL_ENV_CAPTURE` と `HOST_SHELL_ENV_CAPTURE_EXE` は、初期化のプロセスの環境にだけ追加します (`proc.Spec` の `Env`)。比較の対象外とし、セッション環境には入りません。

> [!NOTE]
> 初期化のコマンドが `HOST_SHELL_ENV_CAPTURE_EXE` を変更または削除する (`endlocal` などでも、外側の環境変数は残ります) と、書き出し役を呼べず、`capture_failed` になります。通常の初期化では起きません。

### 一時ファイルの場所と権限と削除

- `env_init` の呼び出しごとに、`os.MkdirTemp("", "host-shell-envcapture-")` でディレクトリを作ります (`exec_sudo` の `askpass.Env` と同じ流儀)。作成後に `ownerdir.Restrict` を呼び、本人だけが使える権限にします (Linux は 0700、Windows は本人だけの保護された DACL)。
- 書き出し役が、`HOST_SHELL_ENV_CAPTURE` のディレクトリの中に、`__capture-env-before` では `before.json`、`__capture-env` では `after.json` を、`O_WRONLY|O_CREATE|O_EXCL`、権限 0600 で作り、書き出します。
- `host-shell` は、初期化のプロセスが終了した後 (タイムアウト、中断で強制終了した後も含む) に読み取り、成功・失敗に関わらず `os.RemoveAll` でディレクトリを削除します。Windows で、強制終了した直後のプロセスがファイルを開いたままの場合に備え、削除は数回再試行します。削除できなかった場合は、標準エラー (`log` パッケージ) に診断を出します。
- 読み取りの上限は 8 MiB です。超えた場合は `capture_failed` とします。
- `host-shell` 自体が強制終了された場合は、ディレクトリが残ることがあります。残るのは本人だけが使える権限のディレクトリで、内容は本人のプロセスから見える環境変数です。次の起動での掃除は行いません。この点は文書の制限に記載します。

### JSON の形

```json
{
  "version": 1,
  "env": {
    "PATH": "C:\\Program Files\\...;C:\\Windows\\system32",
    "INCLUDE": "C:\\Program Files\\...",
    "JP": "日本語"
  },
  "skipped": 0
}
```

| フィールド | 型 | 内容 |
| --- | --- | --- |
| `version` | integer | 形式の版。現在は `1`。未知の版は `capture_failed` とする |
| `env` | object | 書き出し役のプロセスの環境変数。名前から値への対応 (UTF-8) |
| `skipped` | integer | UTF-8 として正しくない名前または値を持つため `env` に含めなかった変数の数 |

Table: 書き出しの JSON

- 値の改行、引用符、制御文字は、JSON の仕様どおりに表します。
- 名前が空の項目、`=` を含まない項目は含めません。UTF-8 として正しくない項目は含めず、`skipped` に数えます。`host-shell` 側は、比較の起点 (`before.json`) からも同じ条件で項目を除いて比較します。そのため、そのような変数は「変化なし」として扱われ、保存も削除もされません。
- 同じ名前が複数ある場合 (Linux の環境には重複がありうる) は、`os/exec` の `dedupEnv` と同じく、後の値を採用します。

### シェルごとの連結

初期化のコマンド C の前と後に、書き出し役の呼び出しをつなぎます。連結は `internal/proc` に置く関数 `WrapCapture(shell, line string) (string, error)` が行い、`exec_run` と同じ `shell` の起動の形 (`proc.Command`) へ渡します。初期化の直前の書き出し (`__capture-env-before`) は常に行い、失敗したら C を実行せずに終了コード 1 で終わります。初期化の後の書き出し (`__capture-env`) は、初期化のコマンドが成功 (終了コード 0) した場合にだけ行います。

| shell | OS | 連結したコマンド ライン |
| --- | --- | --- |
| `cmd` | Windows | `"%HOST_SHELL_ENV_CAPTURE_EXE%" __capture-env-before && C && "%HOST_SHELL_ENV_CAPTURE_EXE%" __capture-env` |
| `powershell`、`pwsh` | Windows、Linux (`pwsh`) | 直前の書き出しの行、改行、C、改行、下の PowerShell の断片 |
| `sh`、`bash` | Linux | 直前の書き出しの行、改行、C、改行、下の sh の断片 |

Table: 初期化のコマンドと書き出し役の連結

直前の書き出しの行は、PowerShell では `& $env:HOST_SHELL_ENV_CAPTURE_EXE __capture-env-before; if (-not $?) { exit 1 }`、sh では `"$HOST_SHELL_ENV_CAPTURE_EXE" __capture-env-before || exit 1` です。`cmd` では `&&` でつなぐため、直前の書き出しが失敗すると C は実行されません。

PowerShell の断片 (Windows PowerShell 5.1 には `&&` がないため、`$?` と `$LASTEXITCODE` で終了状態を確かめます。`powershellArgs` が末尾に付ける終了コードの決定処理の前に置くため、決定処理の規則 (`$?` が真なら 0、`$LASTEXITCODE` が 0 以外ならその値、それ以外は 1) は変わりません):

```powershell
$hostShellInitOk = $?; $hostShellInitCode = $LASTEXITCODE
if (-not $hostShellInitOk) { if ($hostShellInitCode) { exit $hostShellInitCode }; exit 1 }
& $env:HOST_SHELL_ENV_CAPTURE_EXE __capture-env
```

sh の断片 (`sh` と `bash`):

```sh
hs_status=$?; if [ "$hs_status" -ne 0 ]; then exit "$hs_status"; fi; "$HOST_SHELL_ENV_CAPTURE_EXE" __capture-env
```

- `cmd` では、行の末尾に `&& ...` を足すと、行全体の終了状態 (最後に実行したコマンドの終了コード) が 0 のときだけ書き出し役が実行されます。`a & b`、`a || b` のどの形でも、`&&` は最後のコマンドに結びつきます。`%HOST_SHELL_ENV_CAPTURE_EXE%` は、`cmd` が行を読んだ時点 (初期化のバッチが動く前) に展開されます。末尾が `rem` のコメントの場合は、連結した部分も無視されるため `capture_failed` になります (`cmd` は 1 行だけを受け付けるため、改行で分けられません)。バッチ ファイルは、`call` を付けても付けなくても、終了後に行の残り (書き出し役) が実行されます (`cmd /c` に渡した行の場合)。例とヘルプでは、バッチの中から呼ぶ場合と同じ書き方になるよう `call` を付けて示します。
- PowerShell と sh では、改行で分けるため、末尾がコメントでも連結が無視されません。`sh` の断片は、初期化の終了状態を変数に取り、0 以外ならその値で終了します。`if` の条件が偽のときに全体の終了コードが 0 になることを避けるためです。
- 初期化のコマンドが途中で `exit` した場合 (終了コード 0 でも) は、書き出し役を呼べず、`capture_failed` になります。`message` に原因の候補を示します。
- 連結に使うシェル名は、`exec_run` と同じ解決 (省略時は既定シェル) で決めます。未対応のシェルは、一時ディレクトリを作る前にエラーにします。

> [!NOTE]
> PowerShell の断片の `$?` の扱い、および `$LASTEXITCODE` との組み合わせは、Windows PowerShell 5.1、PowerShell 7 (Windows、Linux) のそれぞれで、初期化のコマンドが成功、失敗 (コマンドレットの失敗、ネイティブ コマンドの 0 以外の終了コード)、`exit N` の場合に期待どおりになるかを、テストで確かめます (実装時に確認)。

### 失敗時の扱い、タイムアウト、中断

次のいずれの場合も、セッション環境は変更せず、終了コード、標準出力、標準エラー出力を返します。

| 状況 | `reason` | 補足 |
| --- | --- | --- |
| 初期化のコマンドが 0 以外で終了した (書き出し役が失敗した場合を含む) | `exit_code` | 書き出し役は、初期化が失敗した場合は呼ばれない |
| タイムアウト | `timed_out` | `proc.Run` が、子孫のプロセスを含めて強制終了する。書き出し中だった場合のファイルは読まない |
| 呼び出しの中断 (クライアントのキャンセル、接続の切断) | `cancelled` | 同上 |
| 終了コードは 0 だが、ファイルがない、JSON が不正、版が未知、上限超過 | `capture_failed` | |

Table: 初期化の失敗

- タイムアウトの既定は `exec_run` と同じ (`--timeout`、上限は `--max-timeout`) です。進捗の通知 (1 秒ごと) とキャンセル時のプロセス ツリーの強制終了も `exec_run` と同じです (`watchOutput` と `d.progress` を使います)。
- 初期化のコマンドがエラーを出しても終了コード 0 で終わる場合 (バッチ ファイルに多い) は、成功として扱います。

## 差分の計算と保持

### 比較の起点

比較の起点は、初期化のコマンドを始める直前の環境です。具体的には、シェルの中で初期化のコマンドの直前に書き出し役が書いた `before.json` です。シェルの起動そのものが変える変数 (例: pwsh 7 が `PATH` に自分の場所を足す) は、起点と終点の両方に入るため、差分に出ません。

初期化のプロセスに渡す環境は、次の組み立てで作ります。

1. `host-shell` の環境 (`os.Environ()`)
2. プロキシと DNS の自動設定 (`d.Proxy.Environment`、`d.DNS.Environment`)
3. `--unset-env` による除外 (`d.Policy.FilterEnv`)

この組み立ては `procSpec` の `EnvFilter` をそのまま使い、セッション環境は含めません (書き出しのための 2 変数は `proc.Spec` の `Env` で加えます)。2 回目以降の初期化も、前回のセッション環境は適用せず、`host-shell` の元の環境から始めます。そのため、`vcvars64.bat` を繰り返しても `PATH` は重なって伸びません。

比較の終点は、初期化の後に書き出し役が書いた `after.json` です。

自動設定した変数 (`HTTP_PROXY`、`LD_PRELOAD` など) は、起点と終点の両方にあるため「変化なし」となり、セッション環境には入りません。

`proc.Command` の環境の組み立ては、`proc.Environment(spec Spec) []string` として切り出してあり、`env_init` の初期化のプロセスも同じ関数で組み立てます。

### 対象外にする変数

次の変数は、起点と終点の両方から取り除いて比較します。追加・変更・削除のどれにも数えず、保存せず、削除もしません。

| 対象外 | 理由 |
| --- | --- |
| 名前が `=` で始まる変数 (Windows の `=C:`、`=ExitCode` など) | シェルが持つ隠れた変数 |
| `PWD`、`OLDPWD`、`SHLVL`、`_` | シェルが自分で設定する (作業ディレクトリは呼び出しごとの `cwd` で決める) |
| `PSModulePath`、`PSExecutionPolicyPreference` | PowerShell が起動時に自分で設定する (`PSModulePath` は版ごとのモジュールの場所を足し、`-ExecutionPolicy Bypass` は `PSExecutionPolicyPreference` を設定する)。PowerShell 7 で初期化した値を Windows PowerShell 5.1 の子プロセスに渡すと、5.1 のモジュールの読み込みを妨げるため |
| `HOST_SHELL_ENV_CAPTURE`、`HOST_SHELL_ENV_CAPTURE_EXE` | 書き出しのために `host-shell` が加えた変数 |

Table: 比較の対象外にする変数

> [!NOTE]
> シェルの起動そのものが変える変数は、比較の起点を初期化の直前に取るため、この表に加える必要はありません。表の変数は、初期化のコマンドの中でも変わりうるもの (作業ディレクトリに連動する `PWD` など) と、他のシェルの子プロセスに渡すと害があるもの (`PSModulePath` など) です。何もしない初期化 (`cmd` は `ver >nul`、PowerShell は `$null`、sh は `:`) で差分が空になることを、各シェルのテストで確かめます。書き出しを直前にも行うことで、`env_init` 1 回あたり書き出し役の起動が 1 回増えます (Windows 11 の実測で約 30 ミリ秒)。

### 比較と Windows の大文字小文字

- 名前の比較は、Linux では大文字と小文字を区別します。Windows では区別しません (`strings.EqualFold`。`policy.envUnset` や `proc.hasKey` と同じ扱い)。
- Windows で、起点の `PATH` と終点の `Path` のように名前の大文字小文字だけが違う場合は、同じ変数として値を比べます。値が同じなら変化なしです。変わった場合の名前は、終点 (書き出し役) の表記で一覧と保存に使います。
- 値は、そのまま (大文字小文字、末尾の空白を含めて) 比べます。値が空の変数 (`set X=` ではなく `X=` と設定された空文字列) は、存在する変数として扱います。Windows の `set X=` は変数を削除するため、削除として扱います。

### 削除の扱い

- 起点にあり、終点にない変数は、削除として保存します (`removed`)。
- 削除も以後の実行に引き継ぎます。適用では、子プロセスの環境からその名前の変数を取り除きます (Windows は大文字小文字を区別しない)。

### 保持の形

セッション環境は、変更できない 1 つのスナップショットとして保持します。

```go
// Snapshot is immutable once stored.
type Snapshot struct {
    Set       map[string]string // added and changed variables
    Unset     []string          // removed variable names
    Added     []string          // sorted names, for responses and logs
    Changed   []string
    Removed   []string
    Shell     string
    CreatedAt time.Time
}
```

`sessionenv.Store` が、現在のスナップショットを `atomic.Pointer[Snapshot]` で持ちます。置き換えは新しいスナップショットへのポインターの差し替えで、読み取りはロックなしです。`Snapshot.Apply(base []string) []string` が、`base` から `Unset` と `Set` の名前を取り除き、`Set` を名前の昇順で末尾に足した新しいスライスを返します。

### mergeEnv の扱いと argv の解決

- `mergeEnv` (`Spec.Env`) は、追加・上書きだけを表す今のままにします。セッション環境の適用 (削除を含む) は、`Spec.EnvFilter` (環境変数のスライスを受け取り、スライスを返す関数) の段階で行うため、`mergeEnv` に削除を表す手段を足しません。
- argv の起動プログラムの解決を、子プロセスの環境の `PATH` で行うように変えます。Go の `exec.Command` は、`argv[0]` にパス区切りがない場合、`host-shell` 自身の `PATH` で実行ファイルを探します (子プロセスに渡す `cmd.Env` の `PATH` は使いません)。このままでは、セッション環境の `PATH` に `cl.exe` の場所を足しても、`argv: ["cl", ...]` では見つかりません。`proc.Command` で、`argv` のとき、組み立てた子プロセスの環境の `PATH` (Windows は `PATHEXT` も) を使って `argv[0]` を解決し、`cmd.Path` に設定して `cmd.Err` を消します。この変更は `env` 引数で `PATH` を渡した `argv` の呼び出しにも効きます。
- 解決できなかった場合のエラーは、今と同じ形 (`exec: "cl": executable file not found in %PATH%`) にします。Windows では、カレント ディレクトリを探さない (`exec.ErrDot` と同じ) 点も今と同じにします。

> [!NOTE]
> Go の `exec.Command` が親の `PATH` で解決する点と、`cmd.Err` を消して `cmd.Path` を差し替える方法は、実装時に使用する Go のバージョン (1.26 以降) で確かめます (実装時に確認)。`command` (シェルのコマンド ライン) では、シェル自身が子プロセスの環境の `PATH` で解決するため、この変更は不要です。

## 適用

### 組み込む位置

子プロセスの環境変数は、次の順に組み立てます。

```mermaid
flowchart LR
    A["host-shell の環境"] --> B["セッション環境<br/>(追加・変更・削除)"]
    B --> C["プロキシと DNS の自動設定"]
    C --> D["--unset-env"]
    D --> E["呼び出しの env 引数"]
```

Figure: 子プロセスの環境変数の組み立て順

- セッション環境は、`host-shell` の環境の直後、プロキシと DNS の自動設定の前に入れます。初期化の中で `HTTP_PROXY` や `LD_PRELOAD` を変えても、自動設定が優先されます。`--unset-env` に一致する変数は、初期化で持ち込まれても子プロセスに渡りません。呼び出しの `env` 引数が最後に勝つ点は変わりません。
- 実装は、`internal/tools/exec.go` に `withSessionEnv(spec proc.Spec) proc.Spec` を加えます。`procSpec` が作った `EnvFilter` を包み、呼び出しの時点のスナップショットを `Apply` したうえで、元の `EnvFilter` を呼びます。`procSpec` 自体は変えません。`procSpec` は管理ツール (`admin_host.go`、`admin_windows.go`) と `exec_sudo` (`system.go`) も使うため、そこへ入れるとそれらにも適用されてしまうからです。
- `procSpec` の `EnvFilter` は、プロキシ、DNS、`--unset-env` のどれもないとき `nil` です。`withSessionEnv` は、スナップショットが空でなければ、元が `nil` でも `EnvFilter` を設定します。スナップショットが空の場合は何もしません。

### 適用するツール

- `exec_run` と `job_start` だけに適用します。`execRun` と `jobStart` が、`d.commandSpec(...)` の結果を `d.withSessionEnv(...)` に通します。`pty` の `job_start` にも適用します (環境は `proc.Command` が組み立てた `cmd.Env` として、`internal/pty` に渡ります)。
- `env_init` が使う `commandSpec` には、通しません (比較の起点にセッション環境を含めないため)。
- `exec_sudo` には、適用しません。`sudo` は既定で環境変数を初期化し (`env_reset`)、`exec_sudo` には `env` 引数もありません。管理ツールは OS の決まったコマンドを起動するもので、ビルド ツールの環境を必要としません。

### 排他

- `env_init` と `env_clear` は、1 つずつ順番に実行します。`sessionenv.Store` が、1 要素のチャネルによる排他 (`Lock(ctx) (unlock func(), err error)`) を持ち、2 つ目は 1 つ目の完了を待ちます。待っている間に呼び出しが中断された場合は、待ちをやめて `cancelled` を返します。待ち時間には `timeout_sec` を数えません (待ちの上限は、先行する `env_init` のタイムアウトです)。
- `exec_run`、`job_start` などの他の実行は、待たせません。`withSessionEnv` が、呼び出しの時点のスナップショット (ポインターの読み取り) を取るだけで、初期化の排他は取りません。
- すでに動いている `exec_run` と `job_start` のプロセスは、起動の時点の環境で動き続け、後の初期化や消去の影響を受けません。初期化の完了後に起動したプロセスから、新しいセッション環境が使われます。
- セッション環境の読み書きの同期は、スナップショットのポインターの `atomic` な差し替えで行います。`env_init` の結果の反映 (差し替え) は、書き出しの読み取りとスナップショットの組み立てが終わった後に 1 回だけ行い、途中の状態は他の実行から見えません。

## 起動時の初期化

### 起動オプション

`host-shell --mcp` の起動時に初期化する場合は、次のオプションを使います。

| オプション | 型 | 内容 |
| --- | --- | --- |
| `--init-shell` | string | 初期化コマンドを解釈するシェル。`env_init` と同じ OS 別のシェルを指定。省略時は `exec_run` と同じ既定シェル |
| `--init-command` | string | 初期化コマンド ライン。`--init-shell` で指定したシェルが解釈 |
| `--init-timeout` | duration | 起動初期化の上限時間。省略時は `--timeout` の値を使い、`--max-timeout` を上限とする |

起動初期化を有効にするときは `--init-command` を指定します。`--init-shell` は省略でき、省略時は `exec_run` と同じ既定シェルを使います。`--init-command` なしで `--init-shell` だけを指定することはできません。コマンドの書き方は `env_init` と同じです。たとえば `cmd` のバッチには `call` を付け、`sh` または `bash` のスクリプトは現在のシェルで読み込みます。空白や引用符を含むコマンドは、起動先のシェルまで引数として保たれるように引用します。

```powershell
host-shell --mcp --init-shell cmd --init-command "call C:\tools\setup-msvc.cmd" --init-timeout 2m
```

### 接続後の実行と待機

MCP の接続が成立してチャネルが使えるようになった後、起動初期化をバックグラウンドで開始します。接続前やサーバー起動直後には実行しません。初期化の実行中でも `initialize`、`tools/list`、`sys_get_info`、ファイル、検索などの待機対象外のリクエストは処理します。`sys_get_info` は初期化の完了を待たず、現在の状態を返します。

> [!IMPORTANT]
> 起動初期化が終わるまで、`exec_run`、`job_start`、`env_init`、`env_clear` は処理を開始せずに待ちます。待機中は進捗を通知し、呼び出しのキャンセルで待機をやめられます。待機時間は各ツールの `timeout_sec` に数えません。初期化の待機と、各ツールの実行タイムアウトは別です。

起動初期化の処理自体は、クライアントとの接続に結び付いたバックグラウンド処理です。実装時に、待機中の呼び出しがキャンセルされた場合の初期化プロセスの寿命と、サーバー終了時の停止方法を確認します。

### 成功、失敗、回復

起動初期化は `env_init` と同じ比較・取得処理を使い、成功した差分を同じ 1 つのセッション環境に保存します。`env_init` は従来どおり `host-shell` の元の環境を比較の起点にしてスナップショットを置き換えます。起動初期化と `env_init` の結果を別々に積み重ねません。`env_clear` は同じスナップショットを消去します。

起動初期化が失敗した場合も接続は維持します。`exec_run` と `job_start` はコマンドを実行せず、初期化の失敗理由を含むエラーを返します。理由には終了コード、タイムアウト、書き出し失敗の別と、`--redact` を適用した標準エラーの要約を含めます。`sys_get_info`、ファイル、検索などの他のツールは利用できます。

起動初期化の失敗は、公開されている場合に `env_init` または `env_clear` で回復できます。成功した `env_init` はスナップショットを置き換え、`env_clear` はスナップショットを消去します。どちらも完了すると起動失敗状態を解除します。`env_init` が失敗した場合は、既存の初期化状態とスナップショットを変更しません。

### 制限と環境

起動時初期化は管理者が指定するサーバー設定として扱い、ツール呼び出しの制限を適用しません。`--allow-command`、`--deny-command`、`--allow-path`、`--allow-read-path`、`--read-only`、`--confirm`、`--tools` は起動初期化を拒否しません。子プロセスの環境を作るときは `--unset-env` を適用し、記録やエラーに出る出力には `--redact` を適用します。初期化コマンドが設定した環境は、通常のセッション環境の規則と同じく、以後の `exec_run` と `job_start` に適用します。

### 状態と確認

`sys_get_info` は起動初期化を待ちません。`session_env` は起動初期化が設定されている場合、または `env_init` が公開されている場合に表示します。`state` は `initializing`、`ready`、`failed` のいずれかです。`source` は `startup` または `env_init` で、初期化が始まる前は省略します。`initialized` は現在のスナップショットが空でないかを示します。初期化に使ったコマンドと環境変数の値は返しません。

起動がまだ進行中の場合は `state: initializing` と `source: startup` を返します。起動初期化の成功後は `state: ready`、失敗後は `state: failed` を返します。起動初期化を指定していない場合、または初期化が終わっている場合は `state: ready` です。`env_init` が成功するとスナップショットを置き換え、`source: env_init`、`state: ready` にします。`env_init` が失敗した場合はスナップショットと直前の状態を変えません。`env_clear` はスナップショットを消去し、起動失敗を解除して `state: ready` に戻します。消去後は `source` を省略します。`initialized` と変数名の配列は、実際に保持されているセッション環境を表します。

### 操作ログ

起動初期化の完了時に `session_env_init` を記録し、`source: startup`、シェル、成功・失敗、変数名または失敗理由を含めます。コマンド文字列と環境変数の値は記録しません。起動時初期化はツール呼び出しではないため `tool_call` 記録を作りません。

## 操作ログ

`tool_call` の記録 (呼び出しごとの名前と引数) に加えて、専用の記録を `d.Audit.Event` で残します。変わった変数の名前だけを残し、値は残しません。

| msg | 記録タイミング | フィールド |
| --- | --- | --- |
| `session_env_init` | 起動初期化または `env_init` の完了時 | `source` (`startup` または `env_init`)、`shell`、`result` (`applied` または `failed`)、`added`、`changed`、`removed` (名前の配列。`result` が `applied` のときだけ)、`reason` (`failed` のときだけ。終了コード、タイムアウト、中断、書き出し失敗) |
| `session_env_clear` | `env_clear` の完了時 | `cleared` (boolean)、`variables` (消去した変数の数) |

Table: 操作ログの記録 (追加分)

- 名前の並びは、応答と同じ (名前の昇順) です。
- 失敗した `env_init` も `result: failed` として残します。以後のコマンドがどの環境で動いたかを、ログから後で確かめられるようにするためです (失敗した場合は環境が変わっていない、と読めます)。
- `env_init` の `command` は、従来どおり `tool_call` の `args` に記録されます。起動時初期化のコマンド文字列は記録しません。どちらも環境変数の値は記録しません。

> [!NOTE]
> `session_env_clear` は、消去の事実を残す補助的な記録です。値は含まず、数だけを残します。

## エージェントへの案内

エージェントが、この用途 (接続後に MSVC Build Tools や `source env.sh` などの環境を取り込み、以後のビルドに使うこと) を利用者に提案できるように、MCP の案内 (`instructions`、`help_get`、ツールの説明、`sys_get_info`) とスキル (`SKILL.md`) を更新します。この節の英語の文は、そのまま実装に使える案です。

### instructions

`internal/tools/help.go` の `Instructions` の「Workflow」の一覧に、`env_init` が公開されている場合だけ表示する 1 項目を加えます (既存の `exec_run` と `job_start` の項目の後)。

```text
- Before proposing setup, check sys_get_info.session_env. If a startup environment is ready, use it; if it is initializing, the command tools wait for it; if it failed, explain the reason and use an exposed recovery tool. If no suitable environment is present, do not retry with cd/export in exec_run: ask the user which setup script to use, do not guess its path, and propose env_init. Call env_init only after the user agrees (for example shell cmd with call "C:\tools\vcvars64.bat", or bash with . ./env.sh). Then exec_run and job_start use that environment until env_clear, and sys_get_info shows session_env.
```

`exec_run` の項目 (`Each call spawns a new process: pass cwd and env instead of cd/export.`) の末尾に、`For setup scripts whose environment must persist, see env_init.` を足します。

### help_get の話題

話題の一覧 (`helpTopics`) は増やしません。既存の話題に、次のとおり記載します。

| 話題 | 記載内容 |
| --- | --- |
| `commands` | 新しい節 `env_init and env_clear`: 目的、使い方、シェルごとの例、置き換えと失敗時の扱い、適用するツール、`env_clear`。起動時初期化と `session_env.state` の確認も説明。「Choosing an execution tool」の表に 1 行を加える |
| `windows` | 新しい節 `Build tools (MSVC)`: `vcvars64.bat` や、利用者が用意した `cmd` 用のバッチは `shell: "cmd"` と `call` で取り込む。`Enter-VsDevShell` の例。見つけ方 (`vswhere`)。起動オプションで固定された環境を `sys_get_info` で確認する流れと、`cl` が見つからないときの提案 |
| `policy` | `--allow-command` と `PATH` の限界、`env_init` が `exec_run` と同じ制限を受けること、起動初期化にはツール呼び出し制限を適用せず `--unset-env` と `--redact` を適用すること |
| `overview` | 「Tools at a glance」の表に `env_init`、`env_clear` の行。「Recommended workflow」の 5 番に、まず `sys_get_info.session_env` の `state` を確認し、起動環境がない場合に初期化を提案する案内 |
| `limits` | 操作ログに `session_env_init` が残ること。`source: startup` を含め、名前または失敗理由だけで、起動コマンドと値を含めないこと |

Table: help_get の話題への記載

`commands` の新しい節の案 (英語):

````markdown
## env_init and env_clear

Each `exec_run` or `job_start` call is a separate process, so a setup script such as `vcvars64.bat` or `source env.sh` run inside one command does not affect the next call. `env_init` runs the setup command once and keeps the environment variables it adds, changes or removes (the session environment). `exec_run` and `job_start` then start every process with them, until `env_clear`, the next `env_init`, or the end of this connection. `exec_sudo` and the admin tools do not use them.

- `command` runs in `shell` (default: `default_shell` in `sys_get_info`) and must be written for it. Examples: `shell: "cmd"`, `command: "call \"C:\\Program Files\\...\\vcvars64.bat\""`; `shell: "bash"`, `command: ". ./env.sh"`; `shell: "powershell"` with `Enter-VsDevShell`.
- Each call starts from the host's original environment and replaces the previous session environment. Repeating a setup does not grow `PATH`. To combine setups, put them in one command line (`call a.bat && call b.bat`).
- Only environment variables carry over: not the working directory (pass `cwd` as usual), shell functions, aliases or shell options.
- If the command exits non-zero, times out or is cancelled, the session environment is unchanged and the result has `applied: false` with `exit_code`, `stdout` and `stderr`. Read them, fix the command, and call again. A batch file that exits 0 despite errors counts as success.
- A successful result lists the names (never the values) of the variables that were added, changed or removed. To check a value, run `exec_run` (for example `echo %PATH%` or `echo $PATH`). `sys_get_info` shows `session_env`.
- Ask the user before running an unfamiliar setup script, and do not guess its path: find it with `search_find` or ask. When the policy sets `--allow-command`, a changed `PATH` can make an allowed name point to another program.
- The environment is shared by every call that uses this host-shell connection (for example every `host-shell call` of one CLI session).
````

`windows` の新しい節の案 (英語):

````markdown
## Build tools (MSVC)

If `cl`, `link`, `nmake` or `msbuild` is not found, the MSVC environment is probably not set up in this connection. Do not run `vcvars64.bat` inside each `exec_run`: use `env_init` once, then build with `exec_run` or `job_start` in any shell or with `argv`.

- Find the installation with `"C:\Program Files (x86)\Microsoft Visual Studio\Installer\vswhere.exe" -latest -products * -property installationPath`; the script is `<path>\VC\Auxiliary\Build\vcvars64.bat` (`vcvarsall.bat x64` or `arm64` for other targets). Ask the user if the machine has its own wrapper script.
- `shell: "cmd"` is required for `.bat` and `.cmd` scripts: `command: "call \"<path>\\vcvars64.bat\""`. A call to another architecture replaces the previous one.
- From PowerShell, `Import-Module "<path>\Common7\Tools\Microsoft.VisualStudio.DevShell.dll"; Enter-VsDevShell -VsInstallPath "<path>" -SkipAutomaticLocation -DevCmdArguments "-arch=x64"` also works (`-SkipAutomaticLocation` keeps the working directory).
- The first run can take several seconds; set `timeout_sec` generously (for example 120).
- Pass the project directory as `cwd` of `exec_run`: the working directory set by the script is not kept.
````

### ツールの説明

`env_init` と `env_clear` の説明文は、[ツール](#ツール) に記載したとおりです。説明文に、エージェントが次の操作を判断できる情報 (使う場面、失敗時の扱い、`PATH` が重ならないこと、利用者に確認すること) を入れます。`exec_run` の説明文 (`Each call is a separate process (pass cwd and env; cd/export do not persist) ...`) の末尾にも、次の 1 文を足します。

```text
For a setup script whose environment must persist (for example vcvars64.bat or env.sh), use env_init.
```

### sys_get_info

`sys_get_info` に `session_env` を出します ([セッション環境の確認](#セッション環境の確認) を参照)。`SysGetInfoOutput` に、次のフィールドを加えます。

```go
SessionEnv *SessionEnvInfo `json:"session_env,omitempty" jsonschema:"session environment status (state and source), initialized flag, shell, initialized_at, and added, changed and removed variable names; never environment values"`
```

### スキル

`SKILL.md` は英語で書きます (リポジトリの規約)。

| スキル | 更新内容 |
| --- | --- |
| `host-shell-connect` | 「Presenting the registration command」の後に、起動オプションが含まれる場合は接続先シェル向けに引用して登録することを加える。新しい節 `Optional build tool environment` では、まず `sys_get_info.session_env` を確認し、起動環境がない場合だけ、利用者にスクリプトを尋ねて同意を得てから `env_init` を使う。起動オプション、`--allow-command` との関係、`probe.sh` が起動確認だけを行うことを説明する。「Report」には状態と変数名だけを記載する |
| `host-shell-cli` | 「Call tools」の後に新しい節 `Set up a build environment` を加える。`session start` の接続先へ起動オプションを渡す方法、`sys_get_info.session_env` を先に確認すること、同じセッションの `host-shell call` が環境を共有し `session stop` で消えること、`env_init`、`env_clear`、`--json -` の例、失敗時の読み方を書く。「Permissions」には、`env_init` は任意のコマンドを実行するため `Bash(host-shell call env_init:*)` を包括的に許可しない注意を書く |
| `host-shell-coding-agents`、`host-shell-code-server`、`host-shell-vscode-remote-ssh` | 変更しない。これらは接続先で `cl` などのビルド ツールを使う手順を持たず、`env_init` を必要としない。冒頭のツール名の読み替えの案内 (`host-shell call TOOL`) も、そのまま `env_init` に当てはまる |

Table: スキルの更新

`host-shell-connect` の `Optional build tool environment` の案 (英語):

````markdown
## Optional build tool environment

When the user wants to build on the target with a toolchain that needs a setup script (MSVC Build Tools on Windows, or a project's `env.sh` on Linux), first check `sys_get_info.session_env`. The server may already have a startup environment; if it does not, propose `env_init` after naming the shell and script and asking the user to approve it.

Propose it to the user instead of guessing a script path or running it on your own:

> `cl` is not on PATH on this Windows target. Visual Studio Build Tools is installed (found with vswhere). Shall I run `call "...\VC\Auxiliary\Build\vcvars64.bat"` with `env_init` (shell `cmd`)? Later `exec_run` calls, in any shell or with `argv`, will then see that environment until `env_clear`.

- The environment lives as long as the connection (one `host-shell --mcp` process) and is shared by every call that uses it. Startup initialization can be configured with `--init-shell`, `--init-command` and `--init-timeout`; `env_init` replaces it and `env_clear` removes it.
- Only environment variables carry over. Pass the project directory as `cwd` of `exec_run`.
- `env_init` runs an arbitrary command and is subject to the same restrictions as `exec_run`. Startup initialization is administrator-configured and does not use tool-call restrictions. Changing `PATH` can make an `--allow-command` name point to another program.
- `probe.sh` checks startup and options only. It does not wait for initialization; check `sys_get_info.session_env` after connection.
````

`host-shell-cli` の `Set up a build environment` の案 (英語):

````markdown
## Set up a build environment

Before proposing setup, check `sys_get_info.session_env`; a server startup environment may be initializing, ready, or failed. If it is absent or unsuitable, ask the user which setup script to use and call `env_init` only after the user agrees. Do not guess the script path.

```bash
host-shell call env_init --json - <<'EOF'
{"shell": "cmd", "command": "call \"C:\\Program Files (x86)\\Microsoft Visual Studio\\2022\\BuildTools\\VC\\Auxiliary\\Build\\vcvars64.bat\"", "timeout_sec": 120}
EOF
host-shell call exec_run argv=cl argv=/nologo argv=hello.c cwd='C:\work'
host-shell call env_clear
```

- Read `applied` in the result. `false` means nothing changed: read `exit_code`, `stdout` and `stderr`, fix the command and call again.
- The result lists variable names only. Use `host-shell call sys_get_info` (`session_env`) to see what is set, and `exec_run` to read a value.
- The environment is shared by every `host-shell call` of this session and ends with `host-shell session stop`. Starting `session start` again gives an empty one.
````

### 提案の場面

エージェントが利用者に初期化を提案する場面の例です (利用者の言語に合わせて表現します)。

| 場面 | 手がかり | 提案の内容 |
| --- | --- | --- |
| Windows の接続先で、C や C++ のビルドを頼まれた | `exec_run` で `cl` を実行すると `not recognized` や `executable file not found` になる。`where cl` が失敗する | 「`cl` が `PATH` にありません。この接続先には Visual Studio Build Tools があります (`vswhere` で確認)。`cmd` で `call "...\vcvars64.bat"` を `env_init` で取り込んでよいですか。以後の `exec_run` で、PowerShell、`cmd`、`argv` のどれでもビルドできます」 |
| 利用者が、独自の環境設定のバッチを持っていると言った | 利用者が場所を示した | 「示された `...\setup-env.cmd` を、`shell: "cmd"` の `env_init` (`call` 付き) で取り込みます。よろしいですか」。スクリプトのパスは推測せず、`search_find` で探すか利用者に尋ねる |
| Linux の接続先で、プロジェクトに `env.sh` や `setup_env.sh` がある | `make` が `cc` や特定のツールチェーンを見つけられない。リポジトリに環境設定のスクリプトがある | 「`env.sh` を `bash` の `env_init` で取り込めば、以後の `exec_run` と `job_start` で同じ環境が使えます。実行してよいですか」 |
| アーキテクチャーを切り替えたい | x64 の環境を取り込み済みで、arm64 のビルドを頼まれた | 「`vcvarsall.bat arm64` で `env_init` をやり直します (前の環境は置き換わります)」 |
| 取り込みに失敗した | `applied: false`。`stderr` にエラー | 結果を利用者に示し、原因の修正案 (パス、引数、シェル) を提案する。同じ呼び出しを繰り返さない |
| 環境を元に戻したい、別の用途の作業に移る | | 「初期化を取り消します (`env_clear`)」 |
| `--allow-command` が指定されている構成 | `sys_get_info` の `restrictions` に `Allowed programs` がある | `PATH` が変わると、許可した名前が別のプログラムを指しうることを伝えたうえで提案する |

Table: 初期化を提案する場面

- エージェントは、初期化のスクリプトを推測で選びません。スクリプトは任意のコマンドを実行するため、利用者に示して同意を得てから `env_init` を呼びます。`--confirm` が指定されている場合は、その確認が別に入ります。
- 起動環境は `sys_get_info` の `session_env.state` で確かめます。`initializing` なら提案を重ねず、`ready` なら保持された環境を使います。`failed` なら失敗理由を説明し、公開された `env_init` または `env_clear` による回復を案内します。

## テスト

CI の 3 OS (Ubuntu、Windows、macOS) の `go test ./...` で実行します。ワークフロー (`.github/workflows/ci.yml`) は変えません。

| ファイル | 確かめる内容 | 対象 OS |
| --- | --- | --- |
| `internal/sessionenv/diff_test.go` (新規) | 差分の計算: 追加、変更、削除。値が同じ変数は変化なし。対象外の変数 (`=C:`、`PWD`、`OLDPWD`、`SHLVL`、`_`、書き出しのための 2 変数) を、起点と終点の両方から除くこと。UTF-8 でない項目は変化なし。`Apply` の削除、置き換え、並び。Windows では名前の大文字小文字を区別せず、Linux では区別すること (`runtime.GOOS` で期待値を切り替える) | 全 OS |
| `internal/sessionenv/capture_test.go` (新規) | `Serve` の判定 (環境変数と固定の 1 引数の両方がないと動かない。入れ子の起動で誤作動しない)、`O_EXCL` と権限 0600、JSON の形 (改行、引用符、日本語、`skipped`)、失敗時の標準エラーと終了コード 1、標準出力に何も書かないこと。`TestMain` で `Serve` を呼ぶ (`internal/askpass/askpass_test.go` と同じ) | 全 OS |
| `internal/sessionenv/store_test.go` (新規) | スナップショットの置き換えと読み取りの競合 (`-race`)。排他 (`Lock`) の順番待ちと、待ちの中断 | 全 OS |
| `internal/proc/capture_test.go` (新規) | `WrapCapture` が、各シェル (`cmd`、`powershell`、`pwsh`、`sh`、`bash`) で期待する文字列を作ること。未対応のシェルのエラー。コマンドの末尾がコメントの場合の改行の有無 (文字列だけを検査し、OS に依存しない)。実際のシェルで、直前の書き出しの失敗時に C が実行されないこと、何もしない初期化 (pwsh を含む) で差分が空になること | 全 OS |
| `internal/proc/environment_test.go` (新規) | `Environment(spec)` が `EnvFilter` の結果を返し、`Command` の `cmd.Env` と一致すること。`argv` の解決が子プロセスの環境の `PATH` (Windows は `PATHEXT` も) で行われること。`env` で `PATH` を渡した `argv` の呼び出しが解決できること。見つからない場合のエラーの文言 | 全 OS (`PATHEXT` の部分は Windows) |
| `internal/tools/catalog_test.go` (更新) | カタログに `env_init`、`env_clear` があり、グループが `exec` であること。`env_init` が `readOnlyHint` を持たないこと | 全 OS |
| `internal/tools/session_env_test.go` (新規) | `withSessionEnv` が `exec_run` と `job_start` の経路にだけあること (`procSpec` を使う `exec_sudo` と管理ツールの環境にはセッション環境が入らない)。適用の順位 (セッション環境 → プロキシと DNS → `--unset-env` → `env` 引数) を、`Deps` を直接組み立てて確かめる。スナップショットが空の場合の `EnvFilter` | 全 OS |
| `internal/tools/help_env_test.go` (新規) | `Instructions` が、`env_init` の公開時だけ案内の 1 項目を含むこと。`--tools` で除外した場合は含まないこと。`commands`、`windows`、`policy`、`overview` の話題に `env_init` があること | 全 OS |
| `internal/server/session_env_test.go` (更新) | 結合テスト (インメモリ トランスポート)。共通の部分: 初期化のあとの `exec_run` (`command` と `argv`) と `job_start` (`pty` を含む) で環境変数が見えること。応答に名前だけがあり値がないこと。応答が `applied: true`。置き換え (2 回呼んでも `PATH` が重ならない)。削除 (起動前に `t.Setenv` した変数を初期化が削除)。失敗 (0 以外の終了コード、`exit 0` による途中終了、タイムアウト、キャンセル) でセッション環境が変わらず、終了コード、標準出力、標準エラーが返ること。キャンセルとタイムアウトの後に一時ディレクトリが残らないこと (`TMPDIR` / `TEMP` を一時ディレクトリへ向けて検査)。`env_clear`。`sys_get_info` の `session_env`。2 つの `env_init` の直列化 (遅い 1 つ目に 2 つ目が待つ。その間の `exec_run` は待たない)。初期化中のプロセスが、後の初期化の影響を受けないこと。呼び出しの `env` 引数がセッション環境に勝つこと | 全 OS (シェルは OS ごと) |
| `internal/server/session_env_unix_test.go` (新規、`!windows`) | `sh` と `bash` (`export`、`unset`、`. ./env.sh` 相当のスクリプト)、`pwsh` (ある場合) の初期化。`PWD`、`SHLVL`、`_`、`OLDPWD` が保存されないこと。日本語と改行を含む値の往復 (`bash`) | Linux、macOS |
| `internal/server/session_env_windows_test.go` (新規、`windows`) | `cmd` (`set`、`endlocal & set` の形のバッチ。`setlocal` で計算して `endlocal & set` で値を渡す自作のバッチ)、`powershell` (5.1)、`pwsh` (ある場合) の初期化。`call` の失敗 (`exit /b 1`)。`Path` と `PATH` の大文字小文字。`=C:` などの隠れた変数が保存されないこと。日本語の値の往復 (`powershell`、`pwsh`)。`pty` ジョブ (ConPTY) でセッション環境が子プロセスに渡ること。`PSModulePath` と `PSExecutionPolicyPreference` が保存されないこと。シェルの起動が変える変数の実測 (何もしない初期化には、行の残りをコメントにしない `ver >nul` を使う) | Windows |
| `internal/server/session_env_policy_test.go` (新規) | `--allow-command` (シェル自体が許可されていないと拒否)、`--deny-command` (連結前の文字列に一致)、`--allow-path` (`cwd`)、`--read-only` と `--tools` での非公開、`--confirm` での確認要求、`env_clear` の公開範囲。`--unset-env` の変数が初期化のプロセスに渡らないこと、初期化で持ち込んでも子プロセスに渡らないこと | 全 OS |
| `internal/server/session_env_audit_test.go` (新規) | 操作ログに `session_env_init` (名前だけ。値は含まない)、`session_env_clear` が残ること。失敗時は `result: failed` と `reason`。`tool_call` の記録はこれまでどおり | 全 OS |
| `internal/testutil/testutil.go` (更新) | `Main` で `askpass.Serve()` に加えて `sessionenv.Serve()` を呼ぶ。接続先を再起動するテスト バイナリが、書き出し役として動けるようにする | 全 OS |
| `internal/cli/` のテスト (更新) | CLI の `host-shell call env_init` のあとの `host-shell call exec_run` で環境が見えること、同じセッションの複数の `call` が共有すること。テスト バイナリを接続先として再起動する既存の仕組みが、書き出し役の `Serve` を呼べるようにする | 全 OS |
| `cmd/host-shell/` の起動オプション テスト (追加) | `--init-command` と省略可能な `--init-shell` の既定値、`--init-shell` 単独の拒否、対応するシェル、`--init-timeout` の既定値と上限、不正な指定の拒否 | 全 OS |
| `internal/server/session_env_startup_test.go` (新規) | インメモリ MCP 接続で、初期化が接続成立後に始まり、`sys_get_info` が待たずに `initializing`、`ready`、`failed` と `source` を返すこと。待機対象の 4 ツールが進捗を通知し、待ち時間を `timeout_sec` に数えず、キャンセルで待機をやめること。起動失敗時に `exec_run` と `job_start` が理由付きエラーを返し、公開された `env_init` の成功または `env_clear` で回復すること。ツール制限の除外、`--unset-env`、`--redact`、`source: startup` の監査記録とコマンド文字列の不記録を確認 | 全 OS |
| `.agents/skills/host-shell-connect/scripts/probe.sh` のテスト (追加) | 空白と引用符を含む起動引数を接続先シェル向けに引用して渡し、初期化の完了を待たず起動とオプションだけを確認すること | POSIX shell |

Table: 追加するテスト

- 結合テストで使う初期化のコマンドは、自作のバッチ ファイルとシェルのコマンドで、実際の `vcvars64.bat` や MSVC に依存しません。実機での確認は [受入検証](#受入検証) で行います。
- `--init-timeout` の解析・境界は起動オプションの単体テスト、待機、状態遷移、失敗回復と監査はインメモリ MCP 結合テストで確認します。
- Windows の実機テストは Windows の CI (`windows-latest`) と、この Windows PC の `go test` で実行します。
- `-race` を使う実行 (Linux) で、スナップショットの競合と排他を確かめます。

## 受入検証

自動テストに加えて、この Windows PC で実機の受入検証を行います。この PC には MSVC Build Tools と、`vcvars64.bat` に相当する `C:\tools\Add-VSBT-Env-x64.cmd` があります。このバッチは `cmd` 用で、`endlocal & set ...` により `PATH`、`INCLUDE`、`LIB`、`VCToolsInstallDir` などを呼び出し元へ渡します。この PC には sshd が導入されていないため、SSH は使いません。接続先は、`host-shell session start -- host-shell --mcp` として、この PC で直接起動します。

記録は `docs/prompts/current/261128-session-init-validation.md` に日本語で残します。書式は既存の検証記録 (`docs/prompts/past/261104-windows-target-validation.md`) に合わせます (実装時に確認)。

手順 (PowerShell で実行します。`$hs` は検証に使う `host-shell.exe` のパスです):

1. 準備: 実装後の `host-shell.exe` を用意します (この PC に Go と make があれば `make build`、なければ CI の成果物を使います)。`where.exe cl` がまだ見つからない状態の PowerShell を使います。すでに `cl` が `PATH` にある場合は、`PATH` から除いた環境でセッションを起動します (実装時に確認)。
2. 直接起動の確認: 次を実行し、接続できることを確かめます。動かない場合は、作業を止めて相談します。

   ```powershell
   & $hs session start --detach --name accept -- $hs --mcp --log-file "$env:TEMP\host-shell-accept\audit.log"
   & $hs call sys_get_info --session accept
   ```

   `os` が `windows`、`session_env.initialized` が `false` であることを記録します。
3. 取り込み前: `exec_run` (`shell` は `powershell`、`cmd`、`argv` の `["cl"]`) で `cl` を実行し、見つからない (0 以外の終了コード、またはエラー) ことを確かめます。
4. 取り込み: `C:\tools\Add-VSBT-Env-x64.cmd` は、改行が LF だけの場合に `cmd` が読み違えます。改行を CRLF にした一時コピー (`%TEMP%\host-shell-accept\Add-VSBT-Env-x64.cmd`。同じ場所に `vswhere.exe` と `vsbt` が必要な場合は、その場所へコピーする) を使います。元のファイルの改行が CRLF であることを確かめた場合は、元のファイルを使っても構いません。引用の問題を避けるため、`--json -` で渡します。

   ```powershell
   @'
   {"shell": "cmd", "command": "call \"%TEMP%\\host-shell-accept\\Add-VSBT-Env-x64.cmd\"", "timeout_sec": 120}
   '@ | & $hs call env_init --session accept --json -
   ```

   `command` の `%TEMP%` は `cmd` が展開します。展開した結果に空白が含まれる場合は、実際のパスに書き換えます。

   `applied` が `true`、`changed` に `PATH`、`added` に `INCLUDE`、`LIB`、`VCToolsInstallDir` などが含まれ、応答に値が含まれないことを確かめます。`sys_get_info` の `session_env` に同じ名前が出ることも確かめます。
5. ビルド: `fs_write` で作業ディレクトリ (`%TEMP%\host-shell-accept`) に `hello.c` を作り、`cwd` にそのディレクトリを指定して、次の 3 通りで `cl.exe` によるビルドと実行が成功することを確かめます。
   - `shell: "powershell"`: `cl /nologo hello.c; .\hello.exe`
   - `shell: "cmd"`: `cl /nologo hello.c && hello.exe`
   - `argv`: `["cl", "/nologo", "hello.c"]`、続けて `["hello.exe"]`
6. 置き換え: 手順 4 をもう 1 回実行し、`exec_run` で `PATH` の長さ (`$env:PATH.Length`) を取り、1 回目と同じであること (重ならないこと) を確かめます。
7. 失敗: `{"shell": "cmd", "command": "exit /b 1"}` で `env_init` を呼び、`applied` が `false`、`exit_code` が 1 であることと、手順 5 のビルドがまだ成功すること (セッション環境が変わらないこと) を確かめます。
8. 消去: `env_clear` を呼び、手順 3 と同じく `cl` が見つからない状態に戻ることを確かめます。
9. 操作ログ: `$env:TEMP\host-shell-accept\audit-*.log` に `session_env_init` と `session_env_clear` があり、名前だけで値 (`Microsoft Visual Studio` を含むパスなど) が含まれないことを確かめます。一時ディレクトリ `host-shell-envcapture-*` が `%TEMP%` に残っていないことも確かめます。
10. 後片付け: `& $hs session stop --name accept` で終了し、作業ディレクトリを削除します。

検証記録には、環境 (Windows のバージョン、CPU、`host-shell` のバージョンとコミット、`cl` のバージョン (`cl` の標準エラーの 1 行目)、PowerShell のバージョン)、各手順の結果 (検証済 / 未検証)、未検証の項目を残します。

検証済と書く範囲は、この検証で確かめたものに限ります。Linux の実機 (`source env.sh`)、arm64、SSH 経由の Windows の接続先、macOS の実機は、自動テストだけで確かめ、実機は未検証と書きます。

### 起動時初期化の受入検証

この Windows PC で、SSH を使わず接続先を直接起動し、起動初期化を指定して検証します。初期化コマンドには CRLF にした一時コピーのセットアップ バッチを使い、空白や引用符を含む起動引数が接続先のシェルで保たれることを確かめます。

1. MCP 接続成立後に初期化が始まり、`sys_get_info` が初期化を待たずに `state: initializing`、`source: startup` を返すことを確認します。
2. 初期化の完了前に送った `exec_run` が実行を待ち、初期化完了後に MSVC 環境で成功することを確認します。待機中の進捗と、待機時間が `timeout_sec` に含まれないことも確認します。
3. 起動時の環境で PowerShell、`cmd`、`argv` の各実行経路から `cl.exe` によるビルドと実行が成功することを確認します。
4. 初期化を失敗させ、`exec_run` と `job_start` が理由付きエラーを返し、`sys_get_info` が `state: failed` を示すことを確認します。公開されている `env_init` の成功または `env_clear` で回復し、実行を再開できることを確認します。
5. 監査記録に `session_env_init` と `source: startup`、名前または失敗理由があり、起動コマンド文字列と環境変数の値がないことを確認します。`probe.sh` はオプションを正しく渡し、初期化完了を待たずに起動確認だけで終了することを確認します。

結果は受入検証記録に残します。SSH の `authorized_keys` の `command=` で起動オプションを固定する構成は、この PC では検証しません。

## 正本ドキュメントへの反映計画

日本語版 (`docs/ja/`) を先に変更し、同じコミットで英語版 (`docs/en/`) に反映します。文書は最終仕様として書き、作業の経緯は書きません。

### 文書

| 文書 | 節 | 内容 |
| --- | --- | --- |
| `docs/ja/session-env.md`、`docs/en/session-env.md` (新規) | 全体 | ユース ケース、起動オプション (`--init-shell`、`--init-command`、`--init-timeout`)、仕組み (起動初期化、書き出し役、差分、適用)、手順 (MCP と CLI)、シェルごとの書き方、状態と待機、失敗と回復、置き換え、消去、共有範囲、適用順位、制限オプションと `PATH` の限界、操作ログ、エージェントへの案内、検証済の範囲、制限 (起動オプションの文字列がプロセスの一覧から見えるため秘密の値を書かないこと、`env_init` と `env_clear` が非公開の構成では起動初期化の失敗から回復できないことを含む) |
| `docs/ja/reference.md`、`docs/en/reference.md` | コマンド ライン オプション、目次、「制限 (方針)」の「ツールの選択 (--tools)」 | `--init-shell`、`--init-command`、`--init-timeout` の型、既定値、検査と起動時の動作を記載し、`exec` グループの表に `env_init`、`env_clear` を加える |
| | 「ファイルの場所」、「コマンド」 | 検査の対象の表に `env_init` の `cwd` を加え、コマンドの検査の節に `env_init` を加える |
| | 「環境変数 (--unset-env)」 | セッション環境にも適用すること、適用順位を書く |
| | 「制限の限界」 | `PATH` を変えると `--allow-command` の名前が別のプログラムを指しうること (`env` 引数でも同じ性質、セッション環境では以後のすべての実行に及ぶこと) |
| | 「エージェントへの案内」 | 4 層の表の `instructions` の行に、ビルド ツールの環境を取り込む案内を加える |
| | 「ツールの注釈」 | `env_init` (`destructiveHint: true`)、`env_clear` (`destructiveHint: false`、`idempotentHint: true`) |
| | 「ツール一覧」 | `env_init`、`env_clear` の行 (分類は「コマンド実行」)。`help_get` の topic の表の `commands`、`windows`、`policy` の内容 |
| | 「コマンド実行」の後に新しい節「セッション環境」 | `env_init` と `env_clear` の引数、出力、エラー、`message` の例 |
| | 「環境情報」の `sys_get_info` | 出力の表に `session_env` |
| | 「プロセスの起動と終了」の「環境変数と標準入力」 | 環境変数の組み立て順 (`host-shell` の環境、セッション環境、プロキシと DNS、`--unset-env`、`env`)、`argv` の解決に子プロセスの `PATH` を使うこと。新しい項「セッション環境の取り込み」に、書き出し役、一時ファイルの場所と権限、JSON の形、シェルごとの連結、比較の起点と対象外の変数、Windows の大文字小文字、失敗時の扱い |
| | 「操作ログ」 | 記録の表に `session_env_init`、`session_env_clear` |
| | 「制限事項」 | `env_init` が引き継ぐのは環境変数だけであること、強制終了時に一時ディレクトリが残りうること |
| `docs/ja/user-guide.md`、`docs/en/user-guide.md` | 「使い方」の「エージェントへの案内」、「Windows の接続先」 | `sys_get_info.session_env` を先に確認し、起動環境がない場合だけ `env_init` を提案する流れを加える。Windows の接続先で起動オプションを使う管理者設定、状態確認、MSVC Build Tools の取り込みを案内し、`session-env.md` へ案内する |
| `docs/ja/cli-without-mcp.md`、`docs/en/cli-without-mcp.md` | 「手順」 | `session start` の接続先コマンドに起動オプションを渡す例と、`host-shell call env_init` による接続後の指定を記載する。同じセッションの `call` で共有され `session stop` で消えること、「制限」に環境が呼び出し元ごとに分かれないことを記載 |
| `docs/ja/operations.md`、`docs/en/operations.md` | 「起動するコマンドの固定」、「制限のオプション」 | 起動時初期化の設定と `probe.sh` の役割を記載する。起動初期化にはツール呼び出し制限を適用せず、`--unset-env` と `--redact` を適用すること、`env_init` は `exec` グループの制限を受けることを区別して説明 |
| `docs/ja/development.md`、`docs/en/development.md` | 「ソースの構成」、「設定と実行時部品の分離」、「テスト」 | `internal/sessionenv/`、`internal/tools/env.go` と起動オプションの設定を加える。書き出し役の `Serve` を `main` の先頭で判定すること、接続後のバックグラウンド初期化と待機制御、状態の読み取りを説明する。接続先を再起動するテスト バイナリの `TestMain` で `Serve` を呼ぶこと |
| `README.md`、`docs/README.md` | 特長、文書の表 | 英語と日本語の順で、接続後の `env_init` と任意の起動時初期化 (セッション環境) の特長と `session-env.md` を加える |
| `.agents/skills/host-shell-connect/SKILL.md`、`.agents/skills/host-shell-cli/SKILL.md` | 登録と CLI の手順 | 起動オプションを接続先シェル向けに引用して渡す方法、`sys_get_info.session_env` の確認、`env_init` の提案と回復を説明する |
| `.agents/skills/host-shell-connect/scripts/probe.sh` | 起動確認 | 空白や引用符を含むオプションを接続先シェル向けに引用し、起動とオプションだけを確認する |

Table: 文書への反映

- 文書から `docs/prompts/` へのリンクは設けません。
- `session-env.md` の「検証済の範囲」は、受入検証と自動テストの結果に合わせて、実装後に書きます。検証していない事項 (Linux の実機、arm64、SSH 経由の Windows、macOS の実機) は 未検証 と記載します。

### コード コメント

リポジトリの規約に従い、コード コメントは英語で書きます。

| 対象 | 内容 |
| --- | --- |
| `internal/sessionenv` のパッケージ コメント | 差分を保持する理由、書き出し役を環境変数と固定の 1 引数の両方で判定する理由、パスを環境変数で渡す理由、対象外の変数 |
| `internal/proc/proc.go` の `Command` | `argv` の解決を子プロセスの `PATH` で行う理由 |
| `internal/proc/capture.go` | シェルごとの連結 (初期化の直前と後の書き出し) と、`cmd` の `&&` の結びつき、PowerShell の `$?`、sh の終了状態の扱い |
| `internal/tools/exec.go` の `withSessionEnv` | 環境変数の組み立て順と、`procSpec` に入れない理由 |
| `internal/tools/env.go` | 失敗時に変更しない理由、排他の範囲 |
| `cmd/host-shell/main.go` | `sessionenv.Serve` を先頭で判定する理由と、起動初期化オプションの検証 |
| `internal/server` の接続ライフサイクル | チャネル確立後に起動初期化を始め、対象ツールだけを待たせる理由 |

Table: コード コメント

### 知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| 初期化を 1 回実行して差分を保存する方式と、環境変数だけを引き継ぐ理由 (作業ディレクトリと関数は引き継げない) | `internal/sessionenv` のパッケージ コメント、`docs/ja/session-env.md` の仕組み |
| 書き出し役を環境変数と固定の 1 引数の両方で判定する理由 (入れ子の `host-shell` の誤作動の防止)、パスを環境変数で渡す理由 (引用の規則の回避) | `internal/sessionenv` のコード コメント、`docs/ja/reference.md` の「セッション環境の取り込み」 |
| `cmd` の `&&` が最後のコマンドに結びつくこと、Windows PowerShell 5.1 に `&&` がないこと | `internal/proc/capture.go` のコード コメント |
| `exec.Command` が親の `PATH` で `argv[0]` を解決すること | `internal/proc/proc.go` のコード コメント、`docs/ja/reference.md` の「環境変数と標準入力」 |
| 差分にして、自動設定した変数やシェルの変数を混ぜない理由 | `docs/ja/session-env.md` の動作の規則 |
| 環境変数の組み立て順 (セッション環境をプロキシと DNS の前に置く理由) | `internal/tools/exec.go` のコード コメント、`docs/ja/reference.md`、`docs/ja/client-proxy.md` と `docs/ja/remote-dns.md` の適用順位の記述 |
| MCP の初回応答を遅らせずに初期化を進める方法、待機対象の限定、状態と失敗回復 | 接続ライフサイクル、`docs/ja/session-env.md`、`docs/ja/reference.md` |
| 起動引数の引用と `probe.sh` の確認範囲 | `.agents/skills/host-shell-connect/scripts/probe.sh`、両スキル、`docs/ja/cli-without-mcp.md` |
| `PATH` を変えると `--allow-command` の名前が別のプログラムを指しうること | `docs/ja/reference.md` の「制限の限界」、`docs/ja/session-env.md`、`help_get` の `policy` |
| 標準出力の使い分け (書き出し役は標準出力に何も書かない) | `docs/ja/development.md` の設計上の約束の周辺 (必要に応じて) |

Table: 知見の反映計画

## 受入条件

- 差分の計算、書き出し役、シェルごとの連結、適用の順位、置き換え、失敗時の扱い、消去、排他、起動初期化の接続後開始と待機、状態表示、失敗回復、操作ログ、制限オプションの適用を確かめる自動テストが、CI の Ubuntu、Windows、macOS で成功すること。
- この Windows PC で SSH を使わず接続先を直接起動し、`--init-shell cmd --init-command ...` を指定して起動初期化を検証すること。初回 MCP 応答が初期化を待たないこと、初期化前に届いた実行が待つこと、MSVC `cl.exe` のビルド、失敗時の理由付きエラーと回復を確かめ、結果を受入検証記録に残すこと。
- エージェントがこの用途を利用者に提案できる記載が、MCP の案内 (`instructions`、`help_get`、ツールの説明、`sys_get_info`) とスキル (`host-shell-connect`、`host-shell-cli`) にあること。
- 正本ドキュメント (`docs/ja/` と `docs/en/`) に、機能の仕様、制限の限界 (`PATH` と `--allow-command`)、検証済の範囲 (検証済 / 未検証) が記載され、日本語版と英語版の内容が一致していること。
- 応答と操作ログに、環境変数の値が含まれないこと。

## 対象外と制限

- 起動初期化は `--init-shell` と `--init-command` で指定し、MCP 接続成立後に開始します。接続前の同期実行や初回応答の遅延は行いません。
- `probe.sh` は起動とオプションだけを確かめ、初期化の完了は待ちません。状態は接続後に `sys_get_info.session_env` で確かめます。
- この Windows PC での受入検証は直接起動で行います。SSH の `authorized_keys` の `command=` で起動オプションを固定する構成は検証しません。
- 作業ディレクトリ、シェルの関数、alias、シェルのオプション (`set -e` など)、export していない変数は引き継ぎません。
- `exec_sudo` と管理ツールには、セッション環境を適用しません。
- セッション環境を呼び出し元ごとに分けません。CLI の同じセッションの複数の `host-shell call` は、1 つのセッション環境を共有します。
- 初期化を重ね合わせる指定は設けません。重ねたい場合は、1 回の初期化に並べて書きます (`call a.bat && call b.bat`)。起動初期化、`env_init` とも、成功した結果で同じスナップショットを置き換えます。
- 応答と操作ログには、変数の値を含めません。`--redact` が判定できない秘密の値を含む変数も、名前だけが出ます。
- `PATH` の変更は `--allow-command` の限界です。`env` 引数でも起きる性質で、セッション環境では以後のすべての実行に及びます。
- 初期化のコマンドが、エラーを出しても終了コード 0 で終わる場合は、成功として扱い、その時点の環境を取り込みます。
- `host-shell` が強制終了された場合は、書き出しの一時ディレクトリが残ることがあります (本人だけが使える権限)。
- 実際の MSVC 環境の取り込みは CI では確かめず、この Windows PC での受入検証で確かめます。
- `--init-command` の文字列は、`host-shell` の起動引数として、同じ接続先の他のユーザーからもプロセスの一覧 (`ps`、タスク マネージャーなど) で見える場合があります。起動初期化のコマンドは、操作ログ、`sys_get_info`、エラーには出しません。秘密の値 (パスワード、トークンなど) は `--init-command` に直接書かず、設定ファイルや本人だけが読める環境変数、スクリプトの中から参照します。`env_init` の `command` は、従来どおり `tool_call` の `args` に記録されるため、同様に秘密の値を書きません。
- `--read-only` や `--tools` で `env_init` と `env_clear` が公開されていない構成では、起動初期化が失敗しても、接続中に回復する手段がありません。`exec_run` と `job_start` は理由付きエラーを返し続けます。回復するには、初期化コマンドか環境を直して `host-shell --mcp` を起動し直します。このような構成では、`sys_get_info` の `session_env.state` が `failed` でないことを、起動後に確かめます。
- 起動初期化が `--init-timeout` (省略時は `--timeout`) を超えても終わらない場合は、タイムアウトとして失敗扱いにします。待機中の `exec_run` などは、その時点まで待ちます。上限は `--max-timeout` です。
- 起動初期化の実行中に接続が閉じた場合は、初期化のプロセスを子孫を含めて強制終了し、一時ディレクトリを削除します。`host-shell` 自体が強制終了された場合の扱いは、上の一時ディレクトリの制限と同じです。
- 起動初期化と `env_init` は、同時には動きません。起動初期化の実行中は、`env_init` と `env_clear` も待機します。
- 起動初期化は、1 回の `host-shell --mcp` の起動につき 1 回だけ実行します。失敗後の自動再試行や、定期的な再実行はしません。
- 起動初期化の標準出力と標準エラーは、失敗時の理由の要約 (`--redact` を適用) 以外は返しません。出力を確かめたい場合は、`env_init` で同じコマンドを実行します。
- 起動初期化は、`--confirm` による利用者の確認の対象になりません (管理者が起動時に指定した設定のため)。確認が必要な構成では、起動オプションに初期化を指定しないでください。

## 実装時に確認する事項

実装時は次を確認します。実測や自動テストがこの仕様と異なる場合は、実装を止めて仕様を見直します。

- `--init-shell` と `--init-command` の組み合わせ、対応シェル、`--init-timeout` の値の形式、既定値と `--max-timeout` の上限。初期化コマンドなしで `--init-timeout` だけを指定した場合の CLI 検証も確認します。
- MCP チャネルの確立後に起動初期化を一度だけ始めること。`initialize`、`tools/list`、`sys_get_info` が初期化を待たないこと。
- 待機対象 4 ツールが初期化完了前に処理を始めないこと、進捗通知、待機が `timeout_sec` に含まれないこと、呼び出しのキャンセルで待機だけを中断して初期化処理が継続すること。
- 起動初期化のプロセスをクライアント要求の context から独立させ、接続先サーバーの終了時に停止すること。
- 初期化の成功、タイムアウト、非ゼロ終了、書き出し失敗に対する `exec_run` と `job_start` のエラー形と、標準エラー要約への `--redact` の適用。
- 起動初期化、`env_init`、`env_clear` 間の状態遷移と、`sys_get_info` の `state`、`source`、`initialized`、変数名一覧の整合。起動初期化だけが待機バリアであり、通常の `env_init` 中は既存のスナップショットを使うこと。
- 起動初期化の `session_env_init` 監査イベントに、`source: startup`、シェル、結果、名前または理由だけが入り、コマンド文字列を含まないこと。
- 起動時初期化コマンドの子プロセスに `--unset-env` が適用されること。ツール呼び出し制限と起動設定の区別。
- 空白、引用符、Windows パスを含む起動引数を `probe.sh` が接続先シェル向けに正しく引用し、初期化の完了を待たずに終了すること。
- この Windows PC での直接起動、初期化前からの `exec_run` の待機、MSVC ビルド、失敗と回復の受入検証。
