<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-06 13:46:09 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TghejTcdM2Hgr8NEL
稼働 OS: Windows
上流文書: 261206-remediation-phase6-overview.md (全体管理文書)、261206-remediation-phase6-discussion.md (検討用 Markdown)、261206-remediation-phase6-lightadr.md (簡易 ADR)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認し、決定事項を簡易 ADR で、判断の経緯を検討用 Markdown の Q&A で確認します。存在しない場合は、この文書を単体の最終仕様として扱います。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261206 残課題対策 第 6 期 最終仕様

ファイル名: `261206-remediation-phase6-design.md`

## 目的と範囲

通常の利用で問題になる 4 件の課題を対策します。

Table: 対策する課題

| 課題 | 題名 | 対象 |
| --- | --- | --- |
| BL-075 | connect スキルのスクリプトの堅牢性 | `.agents/skills/remote-hands-connect/scripts/` の `remote.sh`、`deploy.sh`、`probe.sh` |
| BL-074 | PowerShell が既定シェルの Windows と macOS の接続先 | 同じく `detect.sh`、`deploy.sh` |
| BL-066 | VS Code スキルが既存の VS Code Server を巻き込む | `.agents/skills/remote-hands-vscode-remote-ssh/scripts/linux/` |
| BL-054 | bridge と接続先の版ずれの検出 | `internal/bridge`、`internal/session` |

BL-102 (`deploy.sh` の Windows の分岐の検証) は、BL-074 の実機の検証に含めて確かめます。

## 作業の進め方

### ブランチとマージ

- 課題ごとに、`main` から `fix/bl-NNN-<要点>` のブランチを作り、1 ブランチで 1 課題、1 コミットとします。前の課題のマージが完了してから、次のブランチを更新後の `main` から作ります。
- 各ブランチは、`gh pr create` で PR を作り、CI (`ci.yml`) の全ジョブが成功した後、`gh pr merge --merge --delete-branch` でマージします。この一連の作業は、エージェントが行います。
- CI が失敗した場合は、同じブランチで修正して再度 push します。変更と無関係な既知の不安定なテスト (BL-108、BL-112、BL-118) による失敗に限り、失敗したジョブを再実行し、再発を残課題一覧に記録します。原因が仕様の判断を要する場合は、作業を止めてユーザーに確認します。
- 検討文書 (`docs/prompts/current/` の `261206-remediation-phase6-*`) と対策元の一覧の更新は、全課題のマージの後に `docs/remediation-phase6-records` のブランチで 1 回だけコミットし、同じ方法でマージします。

### 課題の順序

Table: 課題の順序

| 順 | 課題 | ブランチ | 実機の検証 |
| --- | --- | --- | --- |
| 1 | BL-075 | `fix/bl-075-connect-quoting` | なし (RHEL 系の事象は CI の Oracle Linux のコンテナーで再現する) |
| 2 | BL-074 | `fix/bl-074-windows-shell` | Hyper-V の仮想マシン (Windows の接続先) |
| 3 | BL-066 | `fix/bl-066-vscode-server-ownership` | Linux 側のエージェントによる一時コンテナー |
| 4 | BL-054 | `fix/bl-054-version-mismatch` | なし |

BL-075 を BL-074 より先にします。BL-074 で Windows 向けのコマンドを組み立て直すとき、BL-075 で決めた配置先のパスの検査を前提にできるためです。

### 各課題に共通の要件

- 動作を変える課題は、`docs/ja/` を先に編集し、同じコミットで `docs/en/` へ反映します。スキルの `SKILL.md` も同じコミットで更新します。
- 文書には、現在の最終的な仕様、検証状況 (検証済 / 未検証、方法と環境)、制限だけを書きます。
- ファイルは、UTF-8、BOM なし、LF で書きます。スキルのスクリプトは ASCII だけで書き、実行権限 (100755) を保ちます (CI の検査の対象です)。
- スクリプトの変更は、変わる動作を自動テストで確かめます。connect スキルのテストは、`cmd/remote-hands` の Go のテストから `tests/*.test.sh` を実行する既存の形 (`deploy_test.go`、`probe_test.go`) に合わせ、CI の 3 つの OS で動きます。VS Code スキルのテストは、CI の `skills` ジョブの Oracle Linux 8 と 10 のコンテナーで動く `tests/scripts.test.sh` に加えます。
- 現在の動作と違う結果を期待するテストは、変更前のスクリプトで失敗することを確かめます。
- `shellcheck` (CI の `skills` ジョブ) で警告が出ないようにします。

## 課題ごとの仕様

### BL-075 connect スキルのスクリプトの堅牢性

#### 経路の要素 (remote.sh)

- 経路のすべての要素 (中継、接続先、コンテナーの名前) について、先頭が `-` のものを拒否します。標準エラーに `remote.sh: route element must not start with -: <要素>` と出し、終了コード 2 で終了します。コンテナーの要素 (`podman:NAME` など) は、`NAME` の部分を調べます。
- 2 番目以降の中継の名前は、前の中継のシェルが評価する文面へ、`q` (POSIX の単一引用符) で引用して埋め込みます。名前に使える文字は制限しません。

#### 配置先のパス (deploy.sh)

- 配置先のパス (`REMOTE_PATH` と既定の配置先の両方) は、次の条件をすべて満たす場合だけ使います。満たさないパスは、`skipped <パス>: the path may contain only letters, digits and . _ / : ~ + @ -` (Windows の接続先では `\` も含めて示す) と出して、そのパスを使いません。
    - 文字は `A-Z`、`a-z`、`0-9`、`.`、`_`、`/`、`:`、`~`、`+`、`@`、`-` だけです。Windows の接続先 (`TYPE` が `windows-*`) では、`\` も使えます。
    - 先頭が `-` ではありません。`rm` や `mkdir` へのオプションとして解釈されないようにするためです。
- 今まで受け付けていた、空白と引用符の拒否 (`deploy.sh:176`) は、この検査に置き換えます。
- 既定の Windows の配置先は、`%TEMP%` と `%LOCALAPPDATA%` を展開した値で検査します。利用者名に使えない文字が含まれる場合、既定の配置先は使えません。その場合、`SKILL.md` の案内に従って、利用者に配置先を尋ねます。

> [!NOTE]
> パスを引用で守らず、使える文字を限定する理由は、パスを埋め込む箇所が 10 か所あり、POSIX のシェル、cmd、PowerShell の 3 種類の文面にまたがるためです。使える文字だけのパスは、どの文面でも引用なしで安全に扱えます。

#### 一時ファイル (probe.sh)

- 標準エラーを受ける一時ファイルは、`mktemp` で作り、`trap` で終了時に削除します。名前を予測できる `${TMPDIR:-/tmp}/remote-hands-probe.$$` は使いません。

#### グループが書き込めるディレクトリ (deploy.sh の safe_dir)

- 配置先の親ディレクトリについて、次のように判定します。
    - シンボリック リンクは拒否します (今までどおり)。
    - 所有者が本人でも root でもなければ拒否します (今までどおり)。
    - ほかの利用者が書き込めれば (`o+w`) 拒否します (今までどおり)。
    - グループが書き込める (`g+w`) 場合は、ディレクトリのグループが本人の主グループ (`id -g`) で、かつ主グループの名前が利用者名と同じ (`id -gn` と `id -un` が等しい) ときだけ受け入れます。それ以外は拒否します。
- 実装の前に、CI と同じ Oracle Linux のコンテナーで、`umask 002` の利用者が作った `~/.local/bin` が今の判定で拒否されることを再現します。

#### 文書

- connect スキルの `SKILL.md` の失敗の一覧に、配置先のパスの拒否と、`unsafe directory` の各文面と対処を加えます。
- `docs/ja/user-guide.md` などの、`deploy.sh` の配置先と `remote.sh` の経路を説明する箇所に、パスに使える文字と経路の要素の制限を書きます。

#### テスト

- 新しい `tests/remote.test.sh`: `ssh` をスタブに置き換え、2 番目以降の中継の名前が引用されて渡ること (`hop1,'t;x'` などで `x` が実行されないこと)、先頭が `-` の要素で終了コード 2 になることを確かめます。`cmd/remote-hands` に、このテストを実行する Go のテストを加えます。
- `tests/deploy.test.sh` に、使えない文字と先頭の `-` を含むパスの拒否、利用者ごとのグループのディレクトリの受け入れ、それ以外のグループが書き込めるディレクトリの拒否を加えます。グループの判定は、`ls -ldn` と `id` をスタブで置き換えて確かめます。
- `tests/probe.test.sh` で、一時ファイルが残らないことを確かめます。

### BL-074 Windows の既定のシェルと macOS の接続先

#### Windows 向けのコマンドの送り方

- `detect.sh` と `deploy.sh` は、Windows の接続先へのコマンドを、すべて `powershell -NoProfile -NonInteractive -EncodedCommand <BASE64>` の 1 行で送ります。`<BASE64>` は、PowerShell のスクリプトを UTF-16LE にして Base64 にしたものです。この 1 行は、sshd の既定のシェルが cmd でも PowerShell でも同じ意味になります。
- スクリプトの組み立ては、`deploy.sh` の中の 1 つの関数 (`ps_encode`) にまとめます。手元では `iconv` と `base64` を使います。この 2 つは、Linux、macOS、Git for Windows にあります。
- PowerShell のスクリプトに埋め込む値 (配置先のパス、ハッシュ、大きさ) は、BL-075 の検査を通った値、または数字と 16 進の文字だけの値なので、単一引用符の中にそのまま置けます。
- 標準入力の受け取り (`recv_ps`) は、今の処理をそのまま使います。

#### OS の判定 (detect.sh)

- `uname -sm` の結果が `Darwin` で始まる場合は、`macOS targets are not supported: remote-hands runs on macOS only as the local bridge` と出して終了コード 1 で終了します。
- Windows の判定は、`-EncodedCommand` で `$env:OS` と `$env:PROCESSOR_ARCHITECTURE` を調べます。
- Windows の接続先では、2 行目に、sshd の既定のシェル (`shell=cmd` または `shell=powershell`) を出力します。既定のシェルは、レジストリの `HKLM:\SOFTWARE\OpenSSH` の `DefaultShell` から判定し、値がなければ `cmd` とします。1 行目は今までどおり、型 (`windows-amd64` など) だけです。

#### 文書

- connect スキルの `SKILL.md` から、既定のシェルを cmd に変えるよう利用者に頼む案内を削除します。`detect.sh` の 2 行目の値を、`probe.sh` の `REMOTE_HANDS_PROBE_QUOTE` に使うことを書きます。
- macOS の接続先に対応していないことを、`SKILL.md` と文書の対応環境の記載に書きます。

#### テスト

- `tests/deploy.test.sh` に、`ps_encode` の出力を復号すると元のスクリプトに戻ることを確かめるテストを加えます。
- `detect.sh` のテスト (新しい `tests/detect.test.sh`) で、`remote.sh` のスタブが返す出力に応じて、Linux、Windows (2 行目のシェル)、macOS (エラー) の判定を確かめます。
- 実機の検証: Hyper-V の仮想マシン (Windows 11、OpenSSH for Windows) で、既定のシェルが cmd の場合と PowerShell の場合のそれぞれについて、次を確かめます。仮想マシンへの接続の情報と、既定のシェルの切り替えの方法は、着手時にユーザーに確認します。
    - `detect.sh` の判定と、2 行目のシェルの値
    - `deploy.sh` の新しい配置、2 回目の `up to date`、転送の途中で接続を切った場合に配置済みの実行ファイルが置き換わらず `.new` が残らないこと (BL-102)
    - `probe.sh` の成功

### BL-066 VS Code スキルと利用者の VS Code Server の見分け

#### 見分け方

- スキルの sshd (`start.sh` が生成する設定) は、`SetEnv` で、セッションに環境変数 `REMOTE_HANDS_VSCODE_SKILL=1` を渡します。この変数は、そのセッションから起動された VS Code Server、agent host、ターミナルのシェルに引き継がれ、親プロセスから切り離された後も残ります。
- `common.sh` に、次の 2 つの関数を加えます。どちらも、コマンド ラインが `~/.vscode-server/` で始まる本人のプロセス (今の `HSVR_PROC_PATTERN`) を対象にします。
    - `skill_pids`: `/proc/<PID>/environ` に `REMOTE_HANDS_VSCODE_SKILL=1` があるプロセス
    - `other_pids`: それ以外のプロセス (利用者が普段の Remote - SSH で起動したものなど)
- スキルが配置した版は、`place.sh` が書くラッパー `~/.vscode-server/code-<C>` (`VSCODE_CLI_INITIAL_AH_VERSION` を含むもの。今の `wrapped`) があることで見分けます。

> [!NOTE]
> 親プロセスをたどる方法は使いません。VS Code Server は、接続が切れた後も残るように親プロセスから切り離されるため、スキルの sshd にたどり着けないためです。

#### 各スクリプトの動作

- `start.sh`: `other_pids` が空でなければ、何も止めずに終了します (終了コード 1)。標準エラーに `VS Code Server started outside this skill is running (PIDs ...); close those VS Code windows and run start.sh again` と出し、各プロセスのコマンド ラインを示します。止めるためのオプションは設けません。空であれば、今までどおり `cleanup.sh` を実行して sshd を起動します。
- `cleanup.sh`: `skill_pids` のプロセスだけを止めます。一時ディレクトリの `code-*` と `vscode-*` の削除は、今までどおり、本人の VS Code Server のプロセス (スキルのものも、それ以外も) が 1 つも残っていないときだけ行います。
- `cleanup.sh --purge`: 次のどれかに当たれば、何も消さずに終了します (終了コード 1)。当たったものを標準エラーに示します。当たらなければ、今までどおり `~/.vscode-server` とスキルのデータを消します。
    - `other_pids` が空でない
    - スキルが配置していない版 (ラッパーのない `cli/servers/Stable-*`) がある
- `place.sh --prune COMMIT`: スキルが配置した版のうち、`COMMIT` 以外のもの (`Stable-*`、ラッパーの `code-*`、`remote-hands-cli/code-*`) だけを消します。スキルが配置していない版は残します。消す版のディレクトリから動いているプロセスがあれば、何も消さずに終了します。

#### 文書

- `docs/ja/vscode-remote-ssh.md` の `cleanup.sh` の対象、削除、版の更新の節と、VS Code スキルの `SKILL.md` の対応する箇所を、上の動作に書き換えます。`start.sh` が利用者の VS Code Server を見つけて終了した場合の対処 (普段の VS Code の接続を閉じてから起動し直す。以前の版のスキルが起動したサーバーも、印がないため同じ扱いになる) を書きます。
- `docs/ja/development.md` の `cleanup.sh` の説明 (今の 332 行目付近) を、環境変数の印による見分けに書き換えます。

#### テスト

- `tests/scripts.test.sh` に、偽の VS Code Server のプロセス (コマンド ラインが `~/.vscode-server/` で始まる `sleep` など) を、印の環境変数あり・なしで起動して、次を確かめます。
    - `start.sh` は、印のないプロセスがあれば、それを止めずに終了コード 1 で終了する
    - `cleanup.sh` は、印のあるプロセスだけを止める
    - `cleanup.sh --purge` は、印のないプロセスか、ラッパーのない版があれば、何も消さない
    - `place.sh --prune` は、ラッパーのない版を残す
- 実機の検証: Linux 側のエージェントに依頼し、そのマシンのホーム ディレクトリの下の oracle-linux-container を使ってこの作業用の一時コンテナーを作り、その中で次を確かめ、最後にコンテナーを削除します。依頼の内容は、着手時にユーザーに渡します。
    - スキルの sshd 経由で VS Code から接続したとき、VS Code Server、agent host、ターミナルのシェルの `/proc/<PID>/environ` に印があり、接続を切った後も残ること
    - 普段の Remote - SSH (コンテナーの sshd に直接) で起動した VS Code Server がある状態で、`start.sh` が止めずに終了すること
    - `cleanup.sh` が、スキルの VS Code Server だけを止め、普段の接続が切れないこと
    - `place.sh --prune` と `cleanup.sh --purge` が、普段の接続の版とデータを消さないこと

### BL-054 bridge と接続先の版の違いの通知

- bridge は、接続先との初期化の後に、自分の版 (`internal/version` の `Version`) と接続先の版 (初期化の応答の `serverInfo.version`) を比べます。文字列が違えば、次の 2 か所で知らせ、動作は続けます。
    - bridge の標準エラー (session の場合は session のログ) に `remote-hands: version mismatch: bridge <版>, target <版>; update both to the same release` と 1 行出す
    - MCP の初期化の応答の案内 (`instructions`) の末尾に、同じ内容を、エージェントが利用者に伝えるべきこととして加える
- 版の比較は文字列の一致だけで行い、どちらが新しいかは判定しません。開発中のビルド (`dev`) でも同じ扱いです。
- 転送の入力スキーマによる起動時の拒否は、今までどおりです。
- 文書:
    - `docs/ja/operations.md` の「更新」の節に、手元の bridge (複製したものを含む)、スキルの `bin/`、接続先の `remote-hands` をそろえて更新する手順と、版が違うときの通知を書きます。
    - `docs/ja/reference.md` の bridge の説明に、版が違うときの通知を書きます。
    - connect スキルの `SKILL.md` の、bridge の複製を勧める箇所 (今の 225 行目付近) に、スキルを更新したら複製も更新することを書きます。
- テスト: `internal/bridge` のテストで、接続先の版が違う場合に案内と標準エラーに通知が出ること、同じ場合に出ないことを確かめます。

### 新規 A VS Code スキルのデータのディレクトリの権限 (LADR-009)

BL-066 の検証で判明し、ユーザーの判断で範囲に加えた課題です。ブランチは `fix/vscode-skill-strictmodes` です。

#### 各スクリプトの動作

- `common.sh` に、`StrictModes` が調べるディレクトリ (データのディレクトリ `~/.local/share/remote-hands-vscode-remote-ssh` からホーム ディレクトリまで) を検査する関数を加えます。所有者が本人でも root でもないもの、グループかその他が書き込めるものを返します。
- `authorize.sh` と `start.sh` は、データのディレクトリと `sshd` のディレクトリを `700` にします (スキルだけが使うディレクトリのため)。
- `start.sh` は、そのうえで親のディレクトリ (`~/.local/share`、`~/.local`、ホーム ディレクトリ) を検査し、問題があれば sshd を起動せずに終了コード 1 で終了します。標準エラーに、ディレクトリと理由、`chmod go-w <ディレクトリ>` の案内を出します。権限は変えません。検査は、cleanup.sh を実行する前に行います。
- `StrictModes yes` は変えません。

#### SKILL.md の手順

- 手順 3 (送信と配置) の `transfer_push` の前に、`exec_run` で `sh -c 'umask 022 && mkdir -p "$HOME/.local/share/remote-hands-vscode-remote-ssh" && chmod 700 "$HOME/.local/share/remote-hands-vscode-remote-ssh"'` を実行します。`transfer_push` が親のディレクトリを `umask 002` で `775` に作るのを防ぐためです。
- 手順 5 で `start.sh` が権限の問題で終了した場合は、表示されたディレクトリと案内を利用者に示し、利用者の了承を得てから `chmod go-w` を実行します。

#### 文書

- `docs/ja/vscode-remote-ssh.md` の内側の sshd の設定と、終了の扱いの節に、`StrictModes` が調べるディレクトリと、`start.sh` の終了と対処を書きます。

#### テスト

- `tests/scripts.test.sh` に、`~/.local` をグループが書き込める状態にすると `start.sh` が sshd を起動せずに終了すること、データのディレクトリが `775` でも `start.sh` が `700` に直すことを加えます。
- 実機の検証: 副エージェントの一時コンテナー (Oracle Linux 8) で、`umask 002` の利用者について、SKILL.md の手順 (`umask 022` での作成、`authorize.sh`、`start.sh`) の後に、スキルの sshd へ公開鍵で接続できることと、`~/.local` が `775` の場合に `start.sh` が案内を出して終了することを確かめます。

### 新規 B status.sh の警告の対象 (LADR-010)

BL-066 の検証で判明し、ユーザーの判断で範囲に加えた課題です。新規 A と同じブランチで変更します。

- `status.sh` は、ラッパーのない版 (`Stable-*`) を、印のあるプロセス (`skill_pids`) が使っている場合だけ、今までの警告 (`has no CLI`、`not a place.sh wrapper`) にします。使っていない場合は `other: Stable-<C> version=<版> (not placed by place.sh)` と表示し、警告にしません。
- agent host の supervisor の版の検査と、ラッパーのない版のサーバーが動いていることの警告は、印のあるプロセスだけを対象にします。
- 文書: `docs/ja/vscode-remote-ssh.md` の普段の接続との見分けの表の `status.sh` の行と、VS Code スキルの `SKILL.md` の `status.sh` の説明を更新します。
- テスト: 印のないプロセスが使うラッパーのない版では警告せず終了コード 0、印のあるプロセスが使う場合は警告して終了コード 1 になることを確かめます。

## 知見の反映計画

Table: 知見の反映計画

| 知見 | 反映先 | 課題 |
| --- | --- | --- |
| スキルのスクリプトが接続先のシェルの文面へ埋め込む値は、引用するか、使える文字を限定して検査する。経路の要素とパスは、先頭の `-` を拒否する | `docs/ja/development.md` の設計上の約束 (スキル) | BL-075 |
| Windows の接続先へのコマンドは `-EncodedCommand` で送り、sshd の既定のシェルに依存させない | `docs/ja/development.md` の設計上の約束 (スキル)、`deploy.sh` の `ps_encode` のコメント | BL-074 |
| VS Code スキルは、sshd が渡す環境変数の印で自分のプロセスを見分け、印のないプロセスとラッパーのない版には触れない | `docs/ja/development.md` のスキルの説明、`common.sh` のコメント | BL-066 |
| bridge と接続先は同じリリースにそろえて更新する。版が違えば bridge が知らせる | `docs/ja/operations.md` の「更新」 | BL-054 |

## 範囲外と残課題

- 対策元の 48 件のうち、範囲外の 44 件 (BL-102 は BL-074 の検証の結果で扱いを決める) は、この案件の残課題一覧 (`261206-remediation-phase6-backlog.md`) へ転記します。
- 実装中に判明した範囲外の事項と、検証できなかった範囲 (macOS の接続先の実機など) は、同じ残課題一覧に記録します。

## 全体の受入条件

- 4 本の PR がすべてマージされ、課題のブランチが削除されている。CI の全ジョブが成功する。
- 変わる動作を確かめるテストが加えられ、現在の動作と違う結果を期待するテストは変更前のスクリプトまたはコードで失敗したことが記録されている。
- BL-074 の Windows の実機の検証 (既定のシェルが cmd と PowerShell の両方。BL-102 の範囲を含む) と、BL-066 の一時コンテナーでの検証が行われ、結果が文書の検証済みの範囲に書かれている。検証できなかった範囲は「未検証」として書かれ、残課題一覧に記録されている。BL-066 の検証に使った一時コンテナーが削除されている。
- 知見の反映計画の各項目が、正本の文書またはコード コメントに書かれている。
- 対策元の一覧の対象 4 件 (と BL-102) の状態と対処が記録され、範囲外の項目が、この案件の残課題一覧へ転記されている。
