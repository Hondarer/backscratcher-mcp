<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-06 19:52:33 JST
最終更新エージェント: kiro-cli (claude-opus-5.5) / 調整役 claude code セッション session_01KJc53TghejTcdM2Hgr8NEL
稼働 OS: Windows
上流文書: 261206-remediation-phase7-overview.md (全体管理文書)、261206-remediation-phase7-discussion.md (検討用 Markdown)、261206-remediation-phase7-lightadr.md (簡易 ADR)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認し、決定事項を簡易 ADR で、判断の経緯を検討用 Markdown の Q&A で確認します。存在しない場合は、この文書を単体の最終仕様として扱います。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261206 残課題対策 第 7 期 最終仕様

ファイル名: `261206-remediation-phase7-design.md`

## 目的と範囲

今ある環境 (CI、Hyper-V の仮想マシン test-bed、WSL 側の副エージェント、手元の Windows) で扱える 7 件の課題を対策します。確かめていない経路の不具合を見つけ、文書の検証済みの範囲を実際に合わせます。

Table: 対策する課題

| 課題 | 題名 | 変更の種類 | 主な対象 |
| --- | --- | --- | --- |
| BL-115 | 文書のリンクの検査 | 新しいテスト、記録のリンクの書き換え、規則 | `internal/doclinks/` (新規)、`docs/prompts/`、`AGENTS.md`、`docs/ja/development.md` |
| BL-122 | Windows の手元の `ssh` と設定ファイルの案内 | 文書 | `docs/ja/user-guide.md`、connect スキルの `SKILL.md` |
| BL-120 | ツールが作るディレクトリの権限 | 文書と確認 | `docs/ja/reference.md` |
| BL-100 | Windows の ownerdir の所有者の検査 | テスト | `internal/ownerdir/` |
| BL-109 | sudo のコマンドの終了の未検証の範囲 | テストと CI | `internal/server/`、`internal/proc/`、`.github/workflows/ci.yml`、`docs/ja/reference.md` |
| BL-110 | svc_control の未検証の操作 | テスト、CI、実機の確認 | `internal/tools/`、`.github/workflows/ci.yml`、`docs/ja/reference.md` |
| BL-121 | connect スキルの PowerShell 7 と ProxyJump の経路 | 実機の確認と文書 | test-bed、`docs/ja/user-guide.md`、connect スキルの `SKILL.md` |

どの課題も、remote-hands とスキルの動作は変えません。確認の結果、文書と違う動作や不具合が見つかった場合は、その課題の作業を止めてユーザーに確認します (直し方は新しい判断です)。

### 事実の表記

この文書の「読解」は、作成の時点のコードと文書を読んで確かめたこと (実行はしていません) です。「推定」は、確かめていない見込みで、作業の最初に確かめます。行番号は作成の時点のもので、作業の時点で読み直します。

### 作業の最初に確かめる前提

Table: 作業の最初に確かめる前提

| 前提 (推定) | 使う課題 | 確かめ方 | 外れた場合 |
| --- | --- | --- | --- |
| CI の ubuntu-latest は systemd で起動しており、`sudo -n systemctl` でシステム ユニットを操作できる | BL-110 | BL-110 のブランチの最初の push で、テストの前提の判定 (`systemctl is-system-running` が `running` か `degraded`) をログに出す | 作業を止めてユーザーに確認する |
| CI の ubuntu-latest の sudo の実装と版 (sudo か sudo-rs か) と、`Defaults use_pty`、`timestamp_timeout` が効くこと | BL-109 | CI の手順で `sudo --version` を出し、`sudo -l -U hstest` で設定の読み込みを確かめる | 効かない設定は、その項目を未検証として残し、ユーザーに確認する |
| 端末なしで起動した `exec_sudo` は、`use_pty` があってもコマンドを別のセッションに移さない (sudo の説明書の記述) | BL-109 | `use_pty` を加えた実行で、テストが root のコマンドの終了を確かめる | 文書の制限の記述を結果に合わせる前に、ユーザーに確認する |
| 利用者は自分の `sudo` のプロセスにシグナルを送れない (sudo が実 UID も root にする) | BL-109 (`left_running`) | `left_running` のテストが、kill の手段を差し替えた状態で `left_running: true` を得る | テストの作り方を見直す必要があるため、ユーザーに確認する |
| CI の windows-latest のテストのプロセスは、昇格した管理者で、`SeRestorePrivilege` を有効にできる | BL-100 | テストのログで、飛ばされたかどうかを見る | test-bed で同じテストのバイナリを実行する |
| test-bed の ssh のセッションは、昇格した管理者の権限で動く | BL-100、BL-110、BL-121 | `whoami /groups` に `S-1-16-12288` (High Mandatory Level) があるか | 作業を止めてユーザーに確認する |
| test-bed の sshd は TCP の転送を許す (`AllowTcpForwarding` の既定は `yes`) | BL-121 | `C:\ProgramData\ssh\sshd_config` の `AllowTcpForwarding` と、`ssh -o ProxyJump=test-bed ... 127.0.0.1` の接続 | ProxyJump の経路を未検証として残し、ユーザーに確認する |
| test-bed に PowerShell 7 は入っていない。`DefaultShell` の変更は、sshd を再起動せずに次の接続から効く | BL-121 | `where pwsh`、`reg query HKLM\SOFTWARE\OpenSSH /v DefaultShell`、変更後の `detect.sh` の 2 行目 | 入っている場合は、導入と削除の手順を省き、既存の PowerShell 7 を残す |
| test-bed の `LanmanServer` は動いていて、一時停止を受け付ける | BL-110 | `sc query LanmanServer` の `STATE` と `PAUSABLE` | 一時停止を受け付けるほかのサービスを、ユーザーに確認してから使う |
| Windows では、Go の `os.MkdirAll` は権限の指定を使わず、親フォルダーのアクセス許可を継承する | BL-120 | Go の `os.Mkdir` の Windows の実装 (`syscall.CreateDirectory` に渡す引数) を読む | 文書の Windows の記述を、読んだ内容に合わせる |
| GitHub の見出しのアンカーは、BL-115 の規則と同じに作られる | BL-115 | BL-115 の PR で、見本の見出しの GitHub の表示上のアンカーを確かめる | 規則と単体テストを GitHub の表示に合わせる |
| 検査の対象の文書は、字下げによるコード ブロック (4 文字の字下げ) にリンクの形の文字列を置いていない | BL-115 | 検査の最初の実行で、誤検出がないかを見る | 誤検出の箇所を、フェンスのコード ブロックに直す |

### 各課題に共通の要件

- 課題ごとに、`main` から 1 つのブランチを作り、1 ブランチで 1 課題、1 コミットとします。前の課題のマージが完了してから、次のブランチを更新後の `main` から作ります。
- 各ブランチは、`gh pr create` で PR を作り、CI (`ci.yml`) の全ジョブが成功した後、`gh pr merge --merge --delete-branch` でマージします。この一連の作業は、エージェントが行います。
- CI が失敗した場合は、同じブランチで修正して再度 push します。変更と無関係な既知の不安定なテスト (BL-108、BL-112、BL-118) による失敗に限り、失敗したジョブを再実行し、再発を残課題一覧に記録します。
- 文書は `docs/ja/` を先に編集し、同じコミットで `docs/en/` へ反映します。スキルの `SKILL.md` (英語) も同じコミットで更新します。文書には、現在の仕様、検証済みの範囲 (検証済 / 未検証、方法と環境)、制限だけを書きます。
- ファイルは UTF-8、BOM なし、LF で書きます。Go のコードは `gofmt` に従い、コメントは英語で書きます。
- コンパイルの確認は `go build ./...` か `go vet ./...` で行い、実行ファイルは `make build` か、リポジトリの外を指す `-o` で作ります。テストのバイナリ (`go test -c`) も、リポジトリの外 (`/tmp` など) に出力します。
- 動作を変える変更がないため、BL-100、BL-109、BL-110 のテストは、変更前のコードで成功すると見込みます。失敗した場合は、不具合が見つかったものとして作業を止め、ユーザーに確認します。BL-115 の検査のテストは、リンクを直す前の文書で失敗することを確かめます。
- 対策元の残課題一覧 (`261206-remediation-phase6-backlog.md`) の対象課題は、最終仕様の作成時に「対応中」に、各課題のマージと検証の完了時に「対応済み」に更新し、経緯と対処を記録します。

## BL-115 文書のリンクの検査

### 仕様

#### 検査の置き場所

- 新しいパッケージ `internal/doclinks/` を作ります。
    - `doc.go`: パッケージのコメントだけを置きます。リポジトリの文書のリンクを検査するテストのためのパッケージで、remote-hands が使うコードを持たないことを書きます。
    - `links_test.go`: Markdown の読み取り、見出しのアンカーの生成、リンク先の判定と、リポジトリの全体を検査する `TestRepositoryLinks` を置きます。
    - `slug_test.go`: アンカーの規則とリンクの取り出しの単体テストを置きます。
- 標準ライブラリだけを使います。`go test ./...` に含まれ、CI の `test` ジョブの ubuntu-latest、windows-latest、macos-latest で動きます。`ci.yml` は変えません。
- リポジトリの根は、パッケージのディレクトリから 2 つ上 (`../..`) とし、そこに `go.mod` があり、`module github.com/hondarer/remote-hands-mcp` の行を含むことを確かめます。違えば `t.Fatal` で終了します。
- 対象のファイルは、Git ではなくファイル システムから集めます。リリースのアーカイブ (`.git` がない) でも動くようにするためです。作業ツリーにある Git の管理外の `.md` (書きかけの記録など) も検査の対象になります。

#### 対象のファイル

Table: 検査の対象のファイル

| 対象 | 集め方 |
| --- | --- |
| `README.md`、`AGENTS.md` | リポジトリの根のファイル |
| `docs/` の下の `.md` | `docs/` を再帰的にたどる (`docs/README.md`、`docs/ja/`、`docs/en/`、`docs/prompts/current/`、`docs/prompts/past/` を含む) |
| 各スキルの `SKILL.md` | `.agents/skills/*/SKILL.md` (スキルの `bin/`、`packages/` の下はたどらない) |

`internal/tools/help/*.md` は対象にしません (読解: Markdown のリンクがありません)。

#### リンクの取り出し

各ファイルを 1 行ずつ読み、次の状態を持って処理します。行末の `\r` は取り除きます (Windows の作業ツリーが CRLF の場合のため)。

1. **前付け**: 1 行目が `---` の場合は、次の `---` の行までを飛ばします (`SKILL.md` の YAML の前付け)。
2. **HTML のコメント**: `<!--` から `-->` まで (複数行を含む) を飛ばします。記録の先頭のメタ情報はこれに当たります。
3. **フェンスのコード ブロック**: 行頭の空白 (幅は問わない。番号付きの箇条書きの中のフェンスがあるため) を除いた先頭が 3 つ以上の `` ` `` か `~` の行で始まり、同じ文字が同じ数以上だけ並び、ほかに空白しかない行で終わります。情報文字列 (`mermaid`、`{.bash caption="..."}` など) は問いません。中の行は、リンクとしても見出しとしても扱いません (例: `docs/ja/ssh-password.md:106` の `# 構成 B ...` はコード ブロックの中のシェルのコメントで、見出しではありません)。ファイルの終わりまで閉じないフェンスは、`ファイル:行: unclosed code fence` として失敗にします。
4. **字下げによるコード ブロック**: 扱いません。箇条書きの続きの行と区別できないためです。
5. **コード スパン**: 行の中で、N 個の `` ` `` の並びから、次の同じ N 個の並びまでを飛ばします。対応する並びがない場合は、ただの文字として扱います。`\` で始まる `\[`、`\]`、`` \` `` は、ただの文字として扱います。コード スパンは 1 行の中で閉じるものだけを扱います (読解: 対象の文書に複数行のコード スパンはないと見込みますが、推定のため最初の実行で確かめます)。
6. **インラインのリンク**: `[文言](リンク先)` と `![代わりの文](リンク先)` を取り出します。文言は入れ子の `[]` とコード スパンを含めます。リンク先は `<...>` で囲んだもの、または空白を含まず括弧の対応が取れた文字列で、後ろに空白を挟んだ題名 (`"..."`、`'...'`、`(...)`) を許します。
7. **扱わない記法**: 参照形式のリンクの定義 (`[名前]: 先`) と、HTML の `<a href=...>` は、コードの外にあれば `unsupported link syntax` として失敗にします (読解: いまは使われていません。使われたときに検査から漏れないようにするためです)。`<https://...>` の自動リンクは外部 URL として飛ばします。

#### リンク先の判定

Table: リンク先の判定

| リンク先 | 判定 |
| --- | --- |
| `scheme:` で始まる (`https:`、`http:`、`mailto:` など。`[A-Za-z][A-Za-z0-9+.-]*:`)、または `//` で始まる | 外部 URL として確かめない |
| `#` だけで始まる | 同じ文書の見出しのアンカーにあるか |
| それ以外 | パスと `#` 以降に分け、パスを `url.PathUnescape` で戻し、リンクを書いたファイルのディレクトリから解決する (`/` で始まる場合はリポジトリの根から。読解: いまは使われていません) |
| 空 (`()`) | 失敗 |

- 解決したパスがリポジトリの根の外に出る場合は失敗にします。
- パスは、ディレクトリの各要素を `os.ReadDir` の名前と大文字小文字まで比べて確かめます。Windows と macOS のファイル システムは大文字小文字を区別しないため、`os.Stat` だけでは GitHub で切れるリンクを見逃すためです。
- パスがディレクトリでもよいとします (読解: `docs/README.md` と `docs/prompts/past/README.md` にディレクトリへのリンクがあります)。ディレクトリに `#` 以降がある場合は失敗にします。
- リンク先が `.md` のファイルで `#` 以降がある場合は、そのファイルの見出しのアンカーにあるかを確かめます。比べるときは、`#` 以降を `url.PathUnescape` で戻し、大文字小文字まで一致することを求めます (読解: 対象の文書のアンカーへのリンクに英大文字はありません)。
- `.md` 以外のファイル (`.sh`、`.yml` など) の `#` 以降 (`#L10` など) は確かめず、ファイルがあることだけを確かめます。

#### 見出しのアンカーの規則

見出しは、行頭に 0〜3 個の空白、1〜6 個の `#`、空白 (または行末) が続く ATX 形式の行だけです。下線形式 (`===`、`---`) は扱いません (読解: 対象の文書に `===` の行はなく、`---` の行は前付けとコード ブロックの中だけです)。

アンカーは、GitHub の規則に合わせて、見出しの文から次の順で作ります。

1. 末尾の閉じの `#` の並び (前に空白があるもの) を除き、前後の空白を除きます。
2. 文に、リンク (`](`)、画像、HTML のタグがある場合は、`unsupported heading markup` として失敗にします (読解: いまは使われていません)。`` ` ``、`*` は次の 4 で取り除かれます。
3. Unicode の規則で英字を小文字にします (`strings.ToLower`)。
4. 次の文字だけを残し、ほかを取り除きます: 文字 (Unicode の L、`ー` などの Lm を含む)、結合文字 (M)、10 進の数字 (Nd) と文字の数字 (Nl)、連結の句読点 (Pc、`_` など)、`-` (U+002D)、空白 (U+0020)。取り除くものには、`-` と `_` 以外の ASCII の記号 (`()/.:,?!` など)、日本語の句読点と括弧 (`、`、`。`、`・`、`「`、`」`、`（`、`）`、`：`)、全角の空白 (U+3000)、丸数字などのほかの数字 (No)、絵文字があります。
5. 空白を 1 つずつ `-` に変えます。続く `-` はまとめません。
6. 同じ文書で同じアンカーが続く場合は、2 つ目から `-1`、`-2` を付けます。付けた結果がすでにあるアンカーと同じ場合は、番号を進めます。

注意の要る例と、単体テストに含める見出しは次のとおりです。

Table: アンカーの規則の例

| 見出し | アンカー | 注意点 | 出典 (読解) |
| --- | --- | --- | --- |
| `SSH の経路の確認` | `ssh-の経路の確認` | 英字の小文字化、空白 | `docs/ja/user-guide.md:239` |
| `ツールの選択 (--tools)` | `ツールの選択---tools` | 括弧を除き、空白と `--` が続いて `---` になる | `docs/ja/reference.md:144`、リンクは `:498` |
| `Remote - SSH 自身による取得` | `remote---ssh-自身による取得` | ` - ` が `---` になる | `docs/ja/vscode-remote-ssh.md:189`、リンクは `:146` |
| `code-server の拡張・エージェント ホストへの適用` | `code-server-の拡張エージェント-ホストへの適用` | `・` を除く (BL-088 で見つかった誤り) | `docs/ja/remote-dns.md:196` |
| `手元との転送 (bridge)` | `手元との転送-bridge` | 括弧を除く | `docs/ja/reference.md:1632` |
| `L1: job_read の画面の状態` | `l1-job_read-の画面の状態` | `:` を除き、`_` を残す | `docs/prompts/past/261031-todo-design.md:271` |
| `Q-013 docs/prompts past の行き先のないリンクの扱い` | `q-013-docsprompts-past-の行き先のないリンクの扱い` | `/` を除く | `docs/prompts/current/261206-remediation-phase7-discussion.md` |
| `経緯` が 2 回 | `経緯`、`経緯-1` | 重複の番号 | 記録の簡易 ADR (`### 経緯` が決定ごとにある) |

> [!NOTE]
> GitHub は見出しの `id` に `user-content-` を前に付けますが、`#` 以降を付けないアンカーへのリンクもその見出しに移動します。検査は前に付けない形で比べます。

#### 失敗の出力

`TestRepositoryLinks` は、すべての失敗を集めてから、リポジトリの根からの `/` 区切りのパスで並べ、`パス:行: [文言](リンク先): 理由` の形で 1 件 1 行に出し、最後に件数を出して失敗します。理由は `no such file`、`no such file (case differs: <実際の名前>)`、`no heading for #<アンカー>`、`outside the repository`、`empty link`、`anchor on a directory`、`unsupported link syntax`、`unsupported heading markup`、`unclosed code fence` のいずれかです。

#### docs/prompts の一度だけの書き換え

検査を加える PR で、検査が失敗するリンクをすべて直します。

- 正本の文書、`AGENTS.md`、`docs/prompts/current/`: 正しいリンク先に直します (通常の編集)。
- `docs/prompts/past/`: 次の順で扱い、リンクの記法の部分だけを書き換えます。本文のほかの文字は変えません。
    1. **ファイルがない場合**: Git の履歴の改名 (`git log --all -M --diff-filter=R --name-status --format=` から作る、古いパスから新しいパスへの対応。改名が続く場合はたどる) と、記録に書かれた既知の改名 (スキルの名前の `host-shell-*` から `remote-hands-*` への変更など) で、今の実体を探します。実体が `docs/prompts/past/` の外にあれば、リンク先をその実体への相対パスに直します。`#` 以降があれば、次の 2 で確かめます。
    2. **見出しがない場合 (ファイルはある)**: リンク先のファイルの今の見出しのうち、古いアンカーに当たるものを、アンカーの規則の誤り (BL-088 のような `-` の抜け) と、見出しの改名 (`git log -S'<見出しの文>' -- <ファイル>`) から探します。1 つに決まれば `#` 以降を直し、決まらなければ `#` 以降を除いてファイルへのリンクにします。
    3. **同じ文書の中のアンカーで見出しがない場合**: 2 と同じ方法で同じ文書の見出しを探し、決まらなければインライン コードにします (ファイルへのリンクにできないため)。
    4. **実体が見つからない場合**: リンクの記法をやめ、インライン コードにします。文言がコード スパン 1 つだけの場合、または文言がリンク先かそのファイル名と同じ場合は、`` `文言` `` だけにします。それ以外は、文言を残してリンク先をインライン コードで添えます (例: ``利用ガイド (`../ja/old-guide.md`)``)。
    5. 追跡した今の実体が `docs/prompts/past/` の中にある場合 (記録どうしの改名) は、4 のとおりインライン コードにし、PR の本文で別の表に示します。
- 書き換えの確認:
    - 書き換えの前に `TestRepositoryLinks` を実行し、失敗の件数と一覧を記録します (現在の文書で失敗することの確認)。
    - `git diff --word-diff` で、変わったのがリンクの部分だけであることを確かめます。
    - 付け替えたリンクは、すべて新しいリンク先を開き、内容が元のリンクの指していたものであることを確かめます。
- PR の本文には、次の表を載せます。第 3 ゲートでユーザーに示す成果物にも含めます。
    - 付け替えたリンク: ファイル:行、元のリンク先、新しいリンク先、根拠 (改名のコミットか既知の改名)
    - アンカーを直したリンクと、`#` 以降を除いたリンク: ファイル:行、元のアンカー、新しいアンカー (または除いたこと)、根拠
    - インライン コードにしたリンク: ファイル:行、元のリンク先、理由 (実体が見つからない、記録どうしの改名、など)
    - 書き換えの前と後の失敗の件数 (後は 0)

#### AGENTS.md の例外

`AGENTS.md` の Updating の節の「Records in `docs/prompts/past/` are snapshots. Do not update them to match the current state.」の項目に、次の趣旨の例外を英語で加えます。

- The only change allowed in `docs/prompts/past/` is fixing a link that the link check (`internal/doclinks`) reports: point it to the current file when the target was renamed or moved outside `docs/prompts/past/`, fix the anchor when the heading can be identified, and otherwise turn the link into inline code. Change nothing else.

記録を `docs/prompts/current/` から `docs/prompts/past/` へ移すときに切れるリンクは、今までどおり移す PR で直します。検査がそれを見つけます。

### テスト

- `slug_test.go`: 上の「アンカーの規則の例」の表のすべての見出しと、全角の空白、丸数字、絵文字、末尾の閉じの `#` を含む見出しを、表形式で確かめます。リンクの取り出しについて、コード スパン (1 個と 2 個の `` ` ``) の中のリンク、フェンス (`` ` `` と `~`、字下げしたもの、`{.bash caption="..."}` の情報文字列) の中のリンクと見出し、HTML のコメントの中のリンク、前付け、題名の付いたリンク、入れ子の `[]` の文言、画像、外部 URL が、それぞれ期待どおりに扱われること、閉じないフェンスが失敗になることを確かめます。
- `links_test.go` の `TestRepositoryLinks`: リポジトリの全体を検査します。書き換えの前の文書で失敗することを確かめ (変更前に失敗するテスト)、書き換えの後に 3 つの OS の CI で成功することを確かめます。

### 検証

- CI の `test` ジョブ (ubuntu-latest、windows-latest、macos-latest) で `TestRepositoryLinks` と単体テストが成功すること。
- GitHub の表示での規則の確認: PR の画面で、上の表の見出しのうち `docs/` にある 5 つ (`SSH の経路の確認`、`ツールの選択 (--tools)`、`Remote - SSH 自身による取得`、`code-server の拡張・エージェント ホストへの適用`、`手元との転送 (bridge)`) と、記録の重複する見出し 1 組について、GitHub が付けたアンカー (見出しの横のリンク) が規則と一致することを確かめ、PR の本文に記録します。

### 文書の更新

- `docs/ja/development.md` の「ソースの構成」に、`internal/doclinks/` (文書のリンクの検査。テストだけ) の行を加えます (今の `internal/ownerdir/` の行 `:71` の付近)。
- `docs/ja/development.md` の「CI」(`:178-`) に、`go test` が文書のリンクを検査すること、対象のファイル、確かめるもの (相対リンクの先のファイルとディレクトリ、見出しのアンカー。外部 URL は確かめない)、アンカーの規則の要点、失敗したときの直し方 (`docs/prompts/past/` は `AGENTS.md` の例外の手順) を書きます。
- `AGENTS.md` の例外 (上記)。
- 英語版 `docs/en/development.md` に同じ変更を反映します。

### 受入条件

- `internal/doclinks/` の単体テストと `TestRepositoryLinks` が、CI の 3 つの OS で成功する。
- 書き換えの前の文書で `TestRepositoryLinks` が失敗したこと (件数) が PR の本文に記録されている。
- `docs/prompts/past/` の変更がリンクの部分だけで、付け替え、アンカーの修正、インライン コードの一覧が PR の本文にある。
- GitHub の表示でのアンカーの確認の結果が PR の本文にある。
- `AGENTS.md` の例外と、開発ガイド (日本語版と英語版) の説明が書かれている。

## BL-122 Windows の手元の ssh と設定ファイルの案内

### 仕様

スクリプトの動作は変えず、案内を書きます。

#### 利用ガイド

`docs/ja/user-guide.md` の「SSH の経路の確認」(`:239`) の「接続先のシェルが余計な出力をしない」の後、「中継サーバーの認証」(`:260`) の前に、新しい節「Windows のクライアントの ssh と設定ファイル」を加え、次を書きます。

- 手元が Windows の場合、スキルのスクリプト (`remote.sh` など) は Git for Windows の `sh` で動き、そこから起動する `ssh` は Git for Windows の OpenSSH です。この `ssh` は `$HOME/.ssh/config` と `$HOME/.ssh/known_hosts` を読みます。`HOME` は、環境変数や Git for Windows の設定によって、Windows のユーザー プロファイル (`%USERPROFILE%`) と違うフォルダーになる場合があります。
- エージェントが起動する登録コマンドの `ssh` は、`PATH` で最初に見つかる `ssh` で、ふつうは Windows の OpenSSH (`C:\Windows\System32\OpenSSH\ssh.exe`) です。この `ssh` は `%USERPROFILE%\.ssh\config` と `%USERPROFILE%\.ssh\known_hosts` を読みます。
- 2 つが別のファイルを読むと、同じ Host 名でも、接続先、利用者、鍵、ProxyJump が変わり、スクリプトの確認は通っても登録した接続が失敗する (または逆) ことがあります。
- 確かめ方: Git for Windows の `sh` で `command -v ssh`、`echo "$HOME"`、`ssh -G <Host 名>` を、コマンド プロンプトか PowerShell で `where ssh`、`ssh -G <Host 名>` を実行し、`hostname`、`user`、`port`、`proxyjump`、`proxycommand`、`identityfile`、`userknownhostsfile` の行を比べます。
- そろえ方: Git for Windows の `HOME` をユーザー プロファイルにする (環境変数 `HOME` を `%USERPROFILE%` にする) か、Host の設定と known_hosts を両方のファイルにそろえます。

#### connect スキルの SKILL.md

`.agents/skills/remote-hands-connect/SKILL.md` の「Scripts」の節の `Jump host shells must be POSIX sh compatible.` (`:46`) の後に、英語で次の趣旨を加えます。

- On a Windows local machine the scripts run in the Git for Windows `sh`, whose `ssh` reads `$HOME/.ssh/config` ; the registration command usually runs the Windows OpenSSH `ssh`, which reads `%USERPROFILE%\.ssh\config`. Before the route check, compare `ssh -G <host>` from both. If they differ, show the user the difference and ask them to align the files or `HOME` (see "Checking the SSH route" in `docs/en/user-guide.md`); do not edit either file yourself.

### テスト

文書だけの変更のため、自動テストは加えません。リンクと新しい節のアンカーは、BL-115 の検査で確かめます。

### 検証

手元の Windows (調整役の環境) で、新しい節の確かめ方のコマンドを実行し、`ssh test-bed` を例に、2 つの `ssh` の版 (Git for Windows の OpenSSH と Windows の OpenSSH)、`HOME` と `%USERPROFILE%`、`ssh -G` の比べる行が、案内のとおりに読めることを確かめます。利用者の `~/.ssh/config` は変えません。結果 (版と、どちらの設定ファイルが読まれたか) を、新しい節の検証済みの範囲に書きます。

### 文書の更新

- `docs/ja/user-guide.md` と `docs/en/user-guide.md` (英語版の「Checking the SSH route」(`:238`) の対応する位置) に新しい節。
- `.agents/skills/remote-hands-connect/SKILL.md`。

### 受入条件

- 利用ガイド (日本語版と英語版) と connect スキルの `SKILL.md` に案内があり、手元の Windows での確認の結果が検証済みの範囲として書かれている。
- BL-115 の検査が成功する。

## BL-120 ツールが作るディレクトリの権限

### 仕様

ツールの動作は変えず、リファレンスを実際の動作に合わせます。

- 読解: `fs_write` の `make_dirs` (`internal/tools/files.go:592-596`)、`fs_mkdir` (`internal/tools/fsops.go:40`)、`fs_copy` と `fs_move` の `make_dirs` (`fsops.go:209-211`) は、ディレクトリを `os.MkdirAll(..., 0o755)` で作ります。`transfer_push` は、接続先の `fs_write` を `make_dirs: true` で呼びます (`internal/bridge/transfer.go:438-445`)。
- 読解: `mkdir(2)` は、指定した権限から umask の分を除いた権限で作ります。umask はビットを除くだけなので、期待する権限は、`umask 002` と `022` で `0755`、`027` で `0750`、`077` で `0700` です。BL-120 の対策元の記載の「`umask 002` では `775` になる」は、この読解と合わないため、確認で確かめます。
- 書き換える記述 (日本語版):

Table: BL-120 で書き換える記述

| 箇所 | 今の記述 | 新しい記述の趣旨 |
| --- | --- | --- |
| `docs/ja/reference.md:927` (`fs_write` の `make_dirs`) | 親ディレクトリが存在しない場合に権限 `0755` で作成する | 親ディレクトリが存在しない場合に作成する。Linux では `0755` から umask の分を除いた権限 (`umask 022` と `002` では `0755`、`077` では `0700`)。Windows では親フォルダーのアクセス許可を継承する |
| `:1024` (`fs_mkdir` の説明) | 親ディレクトリも権限 `0755` で再帰的に作成します | 親ディレクトリも同じ権限で再帰的に作成します (権限は `fs_write` の `make_dirs` と同じ) |
| `:1048` (`fs_move` の `make_dirs`)、`:1070` (`fs_copy` の `make_dirs`) | 親ディレクトリが存在しない場合に作成する | 権限は `fs_write` の `make_dirs` と同じであることを加える |
| `:1710` (`transfer_push` の手順 2) | 初回書き込み時にローカルの実行権限 `perm` を反映 | 親ディレクトリは `fs_write` の `make_dirs` で作られ、権限は接続先の umask に従うことを加える |

- 英語版 `docs/en/reference.md` の対応する箇所 (`:926`、`:1023`、`:1047`、`:1069`、`:1709`) に同じ変更を反映します。
- Windows の記述は、作業の最初に確かめる前提 (Go の `os.Mkdir` の Windows の実装) の結果に合わせます。
- 確認の結果が `0755` の場合は、次の理由の記述も、実際の動作に合わせます。手順 (`transfer_push` の前に `umask 022` でディレクトリを作る) は変えません。この扱いは、第 2 ゲートでユーザーに確認します。
    - `.agents/skills/remote-hands-vscode-remote-ssh/SKILL.md:76` の「`transfer_push` would otherwise create `~/.local` and `~/.local/share` with mode `775`」
    - `docs/ja/vscode-remote-ssh.md:255` (と英語版 `:255`) の、新しく作るディレクトリが `775` になる旨の記述 (シェルの `mkdir` で作るディレクトリは `775` になり、remote-hands のツールが作るディレクトリは `0755` から umask を除いた権限になる、と書き分ける)
- 確認の結果が `0775` の場合は、読解と違う動作のため、作業を止めてユーザーに確認します。

### テスト

動作を変えないため、自動テストは加えません。

### 検証

WSL 側の副エージェントに、次を依頼します。依頼の内容は、着手時にユーザーに渡します。

1. `main` (この PR はコードを変えないため) の Linux amd64 の実行ファイルを、リポジトリの外 (`-o /tmp/rh-bl120/remote-hands` など) に作ります。
2. `localhost/oracle-linux-8` から一時コンテナーを作り (`podman run -d --name rh-bl120 localhost/oracle-linux-8 sleep infinity`)、利用者ごとのグループの利用者 (`useradd -m -U`) を作って、実行ファイルを置きます。
3. umask ごと (`002`、`022`、`027`) に、`remote-hands session start --detach -- podman exec -i --user <利用者> rh-bl120 sh -c 'umask <値> && exec <実行ファイル> --mcp --no-log'` で接続し、`remote-hands call` で次を行います。いずれも、まだないディレクトリを 2 段以上作ります。
    - `fs_write` (`make_dirs: true`)
    - `fs_mkdir`
    - `fs_copy` と `fs_move` (`make_dirs: true`)
    - `transfer_push` (手元のディレクトリを、まだない接続先のパスへ)
4. `exec_run` で `stat -c '%a %n'` を実行し、作られた各ディレクトリの権限を記録し、`remote-hands session stop` で切断します。
5. 結果 (umask ごとの権限の表)、Oracle Linux の版、Podman の版、remote-hands の版を報告し、一時コンテナーを削除します (`podman rm -f rh-bl120`)。イメージは消しません。

`podman exec` には `/etc/profile` の `umask 002` が効かないため、umask はコマンドで明示します。

### 文書の更新

- `docs/ja/reference.md` と `docs/en/reference.md` の上記の箇所。
- 確認の結果が `0755` で、第 2 ゲートで承認された場合は、VS Code スキルの `SKILL.md` と `docs/ja/vscode-remote-ssh.md` (と英語版) の理由の記述。
- 確認の結果 (方法と環境) は、リファレンスの記述に添えず、PR の本文と対策元の一覧に記録します。リファレンスには仕様だけを書きます。

### 受入条件

- リファレンス (日本語版と英語版) の 5 か所が、umask を除いた権限で作ることを書いている。
- 副エージェントの確認の結果 (umask ごとの権限) が PR の本文にあり、期待する権限と一致している。一時コンテナーが削除されている。

## BL-100 Windows の ownerdir の所有者の検査

### 仕様

コードは変えず、Windows の自動テストを加えます。

- 読解: `ownerOnly` (`internal/ownerdir/ownerdir_windows.go:120`) は、所有者が本人でも Administrators でもない場合に `belongs to another user (<アカウント名>)` を返し (`:129-131`)、`check` (`:78`) と `OpenPrivate` (`:99`) がそれを使います。`OpenTrusted` (`:158`) は、所有者が本人、Administrators、SYSTEM、TrustedInstaller 以外の場合に `it is owned by <アカウント名>` で拒否します。
- 新しいファイル `internal/ownerdir/owner_windows_test.go` を加えます。
    - `enableRestorePrivilege(t)`: プロセスのトークンを `TOKEN_ADJUST_PRIVILEGES|TOKEN_QUERY` で開き、`SeRestorePrivilege` を `AdjustTokenPrivileges` で有効にします。`ERROR_NOT_ALL_ASSIGNED` の場合は `t.Skip("needs SeRestorePrivilege (an elevated administrator)")` で飛ばします。`t.Cleanup` で元の状態に戻します。プロセス全体に効くため、このファイルのテストは `t.Parallel` を使いません。
    - `setOwner(t, path, sid)`: `windows.SetNamedSecurityInfo` (`OWNER_SECURITY_INFORMATION`) で所有者を書き換えます。`t.Cleanup` で所有者を本人に戻してから、`t.TempDir` の削除に任せます。
    - 所有者に使うアカウントは、どの Windows にもある `NT AUTHORITY\LOCAL SERVICE` (`S-1-5-19`) です。アカウントは作りません。
    - 既存の `sddl` (`restrict_windows_test.go:14`) は DACL だけを返すため、所有者と DACL の両方を返す補助関数を加え、拒否の前後で比べます。
- テストの内容:
    - `TestEnsureRefusesADirectoryOfAnotherOwner`: `existingDir(t)` (`restrict_windows_test.go:50`) で作ったフォルダーの所有者を `LOCAL SERVICE` にし、`Ensure` が `belongs to another user` と `LOCAL SERVICE` を含むエラーを返すこと、所有者と DACL が変わらないこと、`Verify` もエラーを返すことを確かめます。
    - `TestEnsureAcceptsAdministratorsAsOwner`: 所有者を Administrators (`S-1-5-32-544`) にしたフォルダーを `Ensure` が受け入れることを確かめます (拒否の判定の反対側)。
    - `TestOpenRefusesAFileOfAnotherOwner`: 本人だけを許す DACL のファイルの所有者を `LOCAL SERVICE` にし、`OpenPrivate` が `ErrBadPermissions` と `belongs to another user` を、`OpenTrusted` が `ErrBadPermissions` と `is owned by` を返すことを確かめます。

### テスト

上の 3 つです。動作を変えないため、変更前のコードで成功すると見込みます。

### 検証

- CI の windows-latest で実行し、ログで 3 つのテストが飛ばされずに成功したことを確かめます。
- 飛ばされた場合は、`GOOS=windows go test -c -o <リポジトリの外>/ownerdir.test.exe ./internal/ownerdir` で作ったテストのバイナリを test-bed へ送り、`ssh test-bed` で `ownerdir.test.exe -test.run "Owner" -test.v` を実行して結果を記録します。送ったファイルは削除します。

### 文書の更新

- `docs/ja/cli-without-mcp.md` の「検証済みの範囲」(`:242-`) に、Windows で、ほかの利用者が所有する既存のフォルダーを `REMOTE_HANDS_SESSION_DIR` に指定したときの拒否を、方法 (自動テスト) と環境 (CI の windows-latest、または test-bed の Windows 11 ビルド 26300.9974) とともに加えます。
- `docs/ja/ssh-password.md` の「検証済みの範囲」の保存先の行 (`:200`) に、Windows の保存先とファイルの所有者の検査を加えます。
- 英語版の対応する表に同じ変更を反映します。

### 受入条件

- 3 つのテストが、CI の windows-latest で飛ばされずに成功するか、test-bed で成功した記録がある。
- 2 つの文書 (日本語版と英語版) の検証済みの範囲が、方法と環境とともに更新されている。

## BL-109 sudo のコマンドの終了の未検証の範囲

### 仕様

コードは変えず、テストと CI の手順を加えます。

#### タイムアウトとキャンセル (パスワードあり)

- `internal/server/sudo_kill_test.go` の `TestSudoTimeoutKillsTheCommand` と `TestSudoCancelKillsTheCommand` を、次のどちらでも動くようにします。
    - 環境変数 `REMOTE_HANDS_TEST_SUDO_PASSWORD` があれば、`exec_sudo` に `password` を渡します (`sudo -A` の経路)。
    - なければ、今までどおり `needSudo` (`:39`) でパスワードなしの sudo を求めます。
- 後片付けの `killRoot` (`:47`) は、パスワードがある場合は `sudo -S -p ''` に標準入力でパスワードを渡して kill します。
- `TestSessionEndKillsWhatSudoLeft` は、パスワードなしの sudo のときだけ動かします。接続の終了時は `sudo -n` で kill するため、パスワードが必要な sudo ではコマンドが残ることがあり、これは文書に書いた制限です。

#### left_running

- 新しいファイル `internal/proc/sudo_unix_test.go` (`//go:build !windows`) に `TestSudoLeftRunning` を加えます。
    - sudo の起動: パスワードがあれば `sudo -A` と、テストが `t.TempDir` に作る権限 `0700` の askpass のスクリプト (パスワードを出力するだけ) を `SUDO_ASKPASS` で渡します。なければ `sudo -n` (使えなければ飛ばします)。
    - `proc.Run` に、`sudo ... -- sh -c 'echo $$; exec sleep 37'` と、`Timeout` 1 秒、kill の手段を何もしないコマンドに差し替えた `Elevate` (`&Elevation{Argv: []string{"false"}}`) を渡します。
    - 結果が `LeftRunning: true` で `PID` が 0 より大きく、呼び出しが約 5 秒 (1 秒と、`waitDelay` の 2 倍の 4 秒) で戻ることを確かめます。
    - 後片付けで、本当の手段 (`sudo -A` か `sudo -n`) の `kill -KILL -- -<PID>` でグループを終了させ、root の `sleep` がなくなるまで待ちます。

#### CI の手順

`.github/workflows/ci.yml` の「Test sudo with a password」(`:76-84`) を、次の内容に変えます。

1. `sudo --version | head -n 1` を出します。
2. 利用者 `hstest` を作り、sudoers の `/etc/sudoers.d/hstest` に `hstest ALL=(ALL) ALL` と `Defaults:hstest timestamp_timeout=0` を書き、`sudo visudo -c` で確かめます。`timestamp_timeout=0` は、kill の sudo が認証の記録を使わず、askpass を通ることを確かめるためです。
3. `go test -c` で `internal/server` と `internal/proc` のテストのバイナリを `/tmp` に作ります。
4. `hstest` で、`REMOTE_HANDS_TEST_SUDO_PASSWORD` を付けて、`server.test -test.run 'TestSudo(Password|TimeoutKillsTheCommand|CancelKillsTheCommand)$'` と `proc.test -test.run 'TestSudoLeftRunning$'` を実行します。
5. sudoers に `Defaults:hstest use_pty` を加え (`sudo visudo -c` で確かめる)、4 をもう一度実行します。

`TestSudoLeftRunning` は、ふつうの `Test` の手順 (パスワードなしの sudo) でも動きます。

### テスト

上のとおりです。動作を変えないため、変更前のコードで成功すると見込みます。`use_pty` を加えた実行で root のコマンドが残った場合は、文書の制限の記述と合わせる前に、ユーザーに確認します。

### 検証

CI の ubuntu-latest のログで、パスワードなしの `Test`、`hstest` のパスワードあり、`use_pty` ありの 3 つの実行で、対象のテストが飛ばされずに成功したこと、sudo の版を記録します。

### 文書の更新

- `docs/ja/reference.md` の「終了のさせ方」の sudo の段落 (`:1897`) と「sudo のコマンドの終了の検証状況」の表 (`:1899-1904`) を、結果に合わせて更新します。
    - パスワードが必要な `sudo` のタイムアウトとキャンセル (`sudo -A` での kill): 検証済 (自動テスト。CI の ubuntu-latest、sudo の版)
    - `use_pty` が有効な `sudo` での `exec_sudo` のタイムアウトとキャンセル: 検証済 (同上)
    - `left_running` を返すこと: 検証済 (自動テスト。kill の手段を差し替えたもの)
    - パスワードが必要な `sudo` での、接続の終了時の kill: 制限 (コマンドが残ることがある) のまま。未検証
    - `pty` のジョブから起動した `sudo` と `use_pty`: 未検証
- `docs/ja/development.md` の「CI」の表の `test (ubuntu-latest)` の行 (`:184`) の「`sudo` パスワード認証テスト」を、パスワードが必要な sudo の認証、終了、`use_pty` のテストに書き換えます。
- 英語版 (`docs/en/reference.md:1896-1903`、`docs/en/development.md`) に同じ変更を反映します。

### 受入条件

- CI の 3 つの実行で対象のテストが成功し、ログに sudo の版が出ている。
- リファレンスの検証状況の表 (日本語版と英語版) が、方法と環境とともに更新されている。

## BL-110 svc_control の未検証の操作

### 仕様

コードは変えず、Linux のテストと CI の設定を加え、Windows は test-bed で確かめます。

#### Linux のシステム ユニット

- `internal/tools/admin_svc_linux_test.go` に `TestSvcControlSystemUnit` を加えます。
    - 環境変数 `REMOTE_HANDS_TEST_SYSTEM_UNITS=1` のときだけ動きます。開発者の機械のユニットを変えないためです。ほかに、`sudo -n true` が成功し、`systemctl is-system-running` が `running` か `degraded` であることを求め、満たさなければ理由を付けて飛ばします。
    - テスト専用のユニットを 3 つ、`sudo -n install -m 0644` で `/run/systemd/system/` に置きます。名前は `remote-hands-test-<PID>-<役割>.service` です。
        - `run`: `Type=simple`、`ExecStart=/bin/sleep 300`
        - `fail`: `Type=oneshot`、`ExecStart=/bin/false`
        - `slow`: `Type=oneshot`、`ExecStartPre=/bin/sleep 5`、`ExecStart=/bin/true`
    - `d.svcControl` を `Sudo: true` で呼び、次を確かめます。
        1. `daemon-reload` がエラーなしで、`service` を返さない。
        2. `run` の `start` の後の状態が `running`。
        3. `run` の `mask` の後、`svc_status` で `LoadState` (または `UnitFileState`) が `masked`。`unmask` の後は `masked` でない。`stop` の後は `stopped`。
        4. `fail` の `start` が `systemctl start ... failed` のエラーになり、状態が `failed`。`reset-failed` の後は `stopped`。
        5. `slow` の `start` を `WaitSec: 1` で呼ぶと、エラーなしで `in_progress: true`、状態が `starting`。この経路では、時間切れで `sudo -n` の kill が `systemctl` を終了させます。
    - 後片付け (`t.Cleanup`): 3 つのユニットの `stop`、`unmask`、ファイルの削除、`daemon-reload`、`reset-failed` を `sudo -n systemctl` で行います。
- `.github/workflows/ci.yml` の `Test` の手順 (`:69-71`) に、`env: REMOTE_HANDS_TEST_SYSTEM_UNITS: ${{ runner.os == 'Linux' && '1' || '' }}` を加えます。`Race check` の手順には加えません。

#### Windows の pause と continue

- test-bed で、昇格した管理者の接続の remote-hands (bridge を挟んだ `remote-hands session` と `remote-hands call`) から、`svc_control` を `LanmanServer` に対して呼びます。
    1. 前の状態を `svc_status` で記録します (`running` を見込む)。
    2. `action: pause`、`wait_sec: 30`: エラーなしで、`in_progress` がなく、状態が `paused`。
    3. `action: continue`、`wait_sec: 30`: エラーなしで、状態が `running`。
    4. 最後に `svc_status` で `running` に戻っていることを確かめます。戻っていなければ `sc continue LanmanServer` で戻します。
- 自動テストは加えません。一時停止すると、その機械のファイル共有が止まるためです。

### テスト

`TestSvcControlSystemUnit` です。動作を変えないため、変更前のコードで成功すると見込みます。

### 検証

- CI の ubuntu-latest のログで、`TestSvcControlSystemUnit` が飛ばされずに成功したことを確かめ、systemd の版 (`systemctl --version` の 1 行目をテストのログに出す) を記録します。
- test-bed の Windows の結果 (Windows のビルド、OpenSSH の版、各操作の出力の状態) を記録します。

### 文書の更新

- `docs/ja/reference.md` の `svc_control` の節の出力の表 (`:1538`) の後に、検証状況の表を加えます。
    - Linux のシステム ユニット (`sudo: true`) の `start`、`stop`、`mask`、`unmask`、`reset-failed`、`daemon-reload` と、時間切れの `in_progress`: 検証済 (自動テスト。CI の ubuntu-latest、systemd の版)
    - Linux の `--user` の `daemon-reload`: 検証済 (自動テスト。CI の ubuntu-latest)
    - Windows の `pause` と `continue`: 検証済 (test-bed の Windows 11 ビルド 26300.9974、`LanmanServer`)
    - Windows の実際のサービスでの時間切れ (`in_progress`): 未検証
- `docs/ja/development.md` の「テスト」(`:165-`) に、システム ユニットを操作するテストは `REMOTE_HANDS_TEST_SYSTEM_UNITS=1` のときだけ動き、CI の ubuntu-latest で指定していることを書きます。
- 英語版 (`docs/en/reference.md` の `svc_control` の節 (`:1517-`)、`docs/en/development.md`) に同じ変更を反映します。

### 受入条件

- `TestSvcControlSystemUnit` が CI の ubuntu-latest で飛ばされずに成功し、ほかの OS と手元の `go test ./...` では飛ばされる。
- test-bed で `pause` と `continue` が成功し、`LanmanServer` が `running` に戻っている。
- リファレンスと開発ガイド (日本語版と英語版) が更新されている。

## BL-121 connect スキルの PowerShell 7 と ProxyJump の経路

### 仕様

スクリプトは変えず、test-bed で確かめ、利用ガイドとスキルの検証済みの範囲を更新します。

- 読解: `detect.sh` は、`DefaultShell` が `pwsh` (または `pwsh.exe`) なら `shell=powershell` を出します (`.agents/skills/remote-hands-connect/scripts/detect.sh:35-37`)。`ps_encode` の 1 行は、既定のシェルによらず Windows PowerShell 5.1 を起動します (`scripts/ps.sh:18`)。`probe.sh` は、`REMOTE_HANDS_PROBE_QUOTE=powershell` で単一引用符の引用を使います (`scripts/probe.sh:28`)。
- 推定: PowerShell 7.3 以降は、外部のプログラムへの引数の渡し方が Windows PowerShell 5.1 と違い、値の中の `"` の扱いが変わります。`probe.sh` の引用がどちらでも同じ値を渡すかは確かめていません。

### 検証 (test-bed)

手元の Windows の Git for Windows の `sh` から、connect スキルのスクリプトを実行します。手順の各段の出力 (版、判定、ハッシュ) を記録します。

1. 前の状態を記録します。
    - `reg query HKLM\SOFTWARE\OpenSSH /v DefaultShell` (未設定を見込む)、`where pwsh` (見つからないことを見込む)、`whoami /groups` の `S-1-16-12288`、`sshd_config` の `AllowTcpForwarding`、`%TEMP%\remote-hands` があるか。
2. PowerShell 7 を入れます。
    - 手元で、作業の時点の PowerShell 7 の安定版の MSI (`PowerShell-<版>-win-x64.msi`) を GitHub のリリースから取得し、SHA-256 をリリースの値と照合します。
    - test-bed へ送り (bridge を挟んだ `remote-hands session` の `transfer_push`、または利用ガイドの標準入力の手順)、`msiexec /i <MSI> /qn ADD_PATH=1 USE_MU=0 ENABLE_MU=0 /l*v <ログ>` で入れ、`pwsh -v` で版を記録します。
3. `DefaultShell` を PowerShell 7 にします。
    - `New-ItemProperty -Path HKLM:\SOFTWARE\OpenSSH -Name DefaultShell -Value 'C:\Program Files\PowerShell\7\pwsh.exe' -PropertyType String -Force`
4. 既定のシェルが PowerShell 7 の状態で、直接の経路 (`test-bed`) について確かめます。
    - `remote.sh test-bed true | od -c | head` (空、または標準エラーだけ)
    - `detect.sh test-bed`: 1 行目 `windows-amd64`、2 行目 `shell=powershell`
    - `deploy.sh test-bed windows-amd64`: 新しい配置 (`deployed`) と、2 回目の `up to date`
    - `REMOTE_HANDS_PROBE_QUOTE=powershell probe.sh test-bed <配置先>`: `OK:`。オプションに、空白を含む値 (`--init-command 'echo a b'`) と、`"` を含む値 (`--init-command 'echo "a b"'`) をそれぞれ付けた場合も `OK:`
5. 同じ状態で、ProxyJump の経路について確かめます。
    - `ssh -G test-bed` で `user` と `identityfile` を確かめ、`REMOTE_HANDS_SSH_OPTS='-o BatchMode=yes -o ProxyJump=test-bed -o HostKeyAlias=test-bed -o IdentityFile=<同じ鍵>'` を設定し、経路を `<利用者>@127.0.0.1` にします。
    - 4 と同じ `remote.sh`、`detect.sh`、`deploy.sh` (`up to date`)、`probe.sh` を実行します。
    - 登録の形での接続: `remote-hands session start --detach -- ssh -T -o BatchMode=yes -o ProxyJump=test-bed -o HostKeyAlias=test-bed <利用者>@127.0.0.1 <配置先> --mcp` の後、`remote-hands call sys_get_info` と `remote-hands call exec_run` (`command: ver`) が成功し、`session stop` で終わること。
6. `DefaultShell` を元に戻します。PowerShell 7 を削除する前に行います (先に削除すると、ssh の接続ができなくなるためです)。
    - `Remove-ItemProperty -Path HKLM:\SOFTWARE\OpenSSH -Name DefaultShell`
    - 新しい接続で `reg query HKLM\SOFTWARE\OpenSSH /v DefaultShell` が値なしになり、`detect.sh test-bed` の 2 行目が `shell=cmd` になることを確かめます。
7. 既定のシェルが未設定 (cmd) の状態で、5 の ProxyJump の経路を、`REMOTE_HANDS_PROBE_QUOTE=cmd` でもう一度確かめます。
8. PowerShell 7 を削除し、後片付けをします。
    - `msiexec /x <MSI> /qn /l*v <ログ>` で削除し、`where pwsh` で見つからないこと、`C:\Program Files\PowerShell\7` がないことを確かめます。空の `C:\Program Files\PowerShell` が残れば削除します。
    - 送った MSI とログを削除します。
    - この作業で配置した remote-hands を削除します。1 で `%TEMP%\remote-hands` がなかった場合はフォルダーごと、あった場合は元の状態 (配置済みの版) に戻します。
    - 最後に 1 と同じ項目を記録し、前の状態と同じであることを確かめます。

この手順の 4、5、7 のどれかが失敗した場合は、後片付け (6、8) を済ませてから作業を止め、ユーザーに確認します。

### テスト

スクリプトを変えないため、自動テストは加えません。

### 文書の更新

- `docs/ja/user-guide.md:217` (と英語版 `:217`) の検証済みの範囲に、既定のシェルが PowerShell 7 (版) の場合と、ProxyJump の経路 (test-bed 自身を中継にした `127.0.0.1` への接続。既定のシェルが PowerShell 7 と cmd の場合) を加えます。Windows Server、arm64、ほかの OpenSSH の版、既定のシェルが bash などの場合、シェルが評価する入れ子の中継は、未検証のままと書きます (`:219` の記述と合わせます)。
- `.agents/skills/remote-hands-connect/SKILL.md` の「Scripts」の表の `detect.sh` の行 (`:36`) と、「Detecting the target environment」(`:170`) に、`shell=powershell` が Windows PowerShell と PowerShell 7 (`pwsh`) の両方を表すことを書きます。`"` を含む値の確認で 5.1 と 7 の違いが見つかった場合は、作業を止めてユーザーに確認します。

### 受入条件

- 4、5、7 の確認がすべて成功し、版とともに記録されている。
- test-bed が前の状態 (`DefaultShell` が未設定、PowerShell 7 がない、この作業の配置物がない) に戻っていることが記録されている。
- 利用ガイド (日本語版と英語版) と connect スキルの `SKILL.md` が更新されている。

## 作業の順序と PR

Table: 作業の順序

| 順 | 課題 | ブランチ | 実機・副エージェント |
| --- | --- | --- | --- |
| 1 | BL-115 | `fix/bl-115-doc-link-check` | なし |
| 2 | BL-122 | `docs/bl-122-windows-ssh-config` | 手元の Windows |
| 3 | BL-120 | `docs/bl-120-mkdir-umask` | WSL 側の副エージェントの一時コンテナー |
| 4 | BL-100 | `fix/bl-100-ownerdir-owner-test` | CI で飛ばされた場合だけ test-bed |
| 5 | BL-109 | `fix/bl-109-sudo-kill-tests` | なし |
| 6 | BL-110 | `fix/bl-110-svc-control-tests` | test-bed (`LanmanServer`) |
| 7 | BL-121 | `docs/bl-121-connect-pwsh-proxyjump` | test-bed (PowerShell 7 の導入と削除) |

- BL-115 を最初にします。以後の PR の文書の変更が、リンクの検査で確かめられるためです。
- 文書だけの BL-122 と BL-120 を次にします。BL-122 の案内は、BL-121 で手元のスクリプトの `ssh` の設定を確かめるときにも使います。
- BL-109 と BL-110 は、どちらも `ci.yml` の Linux の手順を変えるため、続けて順に行い、衝突を避けます。
- BL-121 を最後にします。test-bed の既定のシェルを変え、PowerShell 7 を入れて消すため、ほかの課題の test-bed での確認 (BL-100 の予備、BL-110 の Windows) を先に済ませます。
- 検討文書 (`docs/prompts/current/` の `261206-remediation-phase7-*`) と対策元の一覧の更新は、全課題のマージの後に `docs/remediation-phase7-records` のブランチで 1 回だけコミットし、同じ方法でマージします。記録を `past/` へ移す場合は、BL-115 の検査で切れるリンクを同じ PR で直します。

## 知見の反映計画

Table: 知見の反映計画

| 知見 | 反映先 | 課題 |
| --- | --- | --- |
| 文書のリンクは `go test` の `internal/doclinks` が検査する。確かめるのは相対リンクの先とアンカーで、外部 URL は確かめない。アンカーは GitHub の規則 (小文字化、文字・数字・`_`・`-`・空白以外を除く、空白を `-`、重複に `-1`) で作る | `docs/ja/development.md` の「CI」と「ソースの構成」、`internal/doclinks/doc.go` と `links_test.go` のコメント | BL-115 |
| `docs/prompts/past/` で許す変更は、検査が報告したリンクの修正 (今の実体への付け替え、アンカーの修正、インライン コード) だけ | `AGENTS.md` の Updating | BL-115 |
| 手元が Windows の場合、スクリプトの `ssh` (Git for Windows) と登録コマンドの `ssh` (Windows の OpenSSH) は別の設定ファイルを読みうる | `docs/ja/user-guide.md`、connect スキルの `SKILL.md` | BL-122 |
| ツールが作るディレクトリの権限は `0755` から umask を除いたもの | `docs/ja/reference.md` | BL-120 |
| 機械の設定を変えるテスト (システム ユニット) は、環境変数を指定したときだけ動かす | `docs/ja/development.md` の「テスト」 | BL-110 |
| パスワードが必要な sudo、`use_pty`、`left_running` の終了の検証の範囲 | `docs/ja/reference.md` の「終了のさせ方」 | BL-109 |

個々の課題の検証の結果 (版、ログの要点) は、PR の本文と対策元の一覧に記録し、正本の文書には検証済みの範囲 (方法と環境) だけを書きます。

## 範囲外と残課題

- 対策元の 47 件のうち、範囲外の 40 件 (BL-119、BL-101 を含む) は、この案件の残課題一覧 (`261206-remediation-phase7-backlog.md`) へ転記します。
- 対策する課題のうち、この案件で確かめない範囲も、残課題一覧に記録します。
    - BL-121: Windows Server、arm64、ほかの OpenSSH の版、既定のシェルが bash などの場合、シェルが評価する入れ子の中継 (WSL などを中継にする経路)。
    - BL-109: パスワードが必要な sudo での接続の終了時の kill (制限)、`pty` のジョブから起動した sudo と `use_pty`。
    - BL-110: Windows の実際のサービスでの時間切れ (`in_progress`)。
    - BL-115: 外部 URL の検査、正本の文書から `docs/prompts/` へのリンクの禁止 (`AGENTS.md` の規則) の機械的な検査。
- 作業中に判明した範囲外の事項は、判明した時点で同じ残課題一覧に記録します。

## 全体の受入条件

- 7 本の PR がすべてマージされ、課題のブランチが削除されている。CI の全ジョブが成功する。
- BL-115 の検査が、書き換えの前の文書で失敗し、書き換えの後に CI の 3 つの OS で成功する。`docs/prompts/past/` の書き換えの一覧が PR の本文にある。
- BL-100、BL-109、BL-110 のテストが、対象の環境で飛ばされずに成功している (BL-100 は CI か test-bed)。
- BL-120 の副エージェントの確認、BL-110 の Windows と BL-121 の test-bed での確認が行われ、結果が文書の検証済みの範囲 (または PR の本文) に書かれている。確かめられなかった範囲は「未検証」として書かれ、残課題一覧に記録されている。
- test-bed が作業の前の状態に戻り (`DefaultShell` が未設定、PowerShell 7 がない、作業の配置物がない)、副エージェントの一時コンテナーが削除されている。
- 知見の反映計画の各項目が、正本の文書、`AGENTS.md`、またはコード コメントに書かれている。
- 対策元の一覧の対象 7 件の状態と対処が記録され、範囲外の項目が、この案件の残課題一覧へ転記されている。
