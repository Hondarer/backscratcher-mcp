<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-23 21:36:36 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53RvKPTnm897B22P7KU
稼働 OS: Windows
上流文書: `261223-symmetry-followup-overview.md`、`261223-symmetry-followup-discussion.md`、`261223-symmetry-followup-lightadr.md` (削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261223 アドバイザリ対策 最終仕様

## 目的と範囲

`hyperv-tweezers-mcp` の作業から残されたアドバイザリの改善点に対応し、コード ブロックのキャプションを読む人に見える形に直します。あわせて、日本語の文書が従う規範を `AGENTS.md` に示し、キャプションの書き方が元に戻ることを自動検査で防ぎます。調査で見つかった文書の事実の誤り (`BL-002`) と、Windows での `triage` の不具合 (`BL-003`) も直します。既存の日本語の文書も、文章規範に沿うように直します (`BL-001`)。検証の中で見つかった、Windows でのパスワード入力の中断の不具合 (`BL-008`) も直します。

Table: 変更するファイル

| 対象 | 変更の内容 |
| --- | --- |
| `docs/ja/` と `docs/en/` の `operations.md`、`user-guide.md`、`session-env.md` | キャプションを `CodeBlock:` 行に変更 (日英で 28 か所) |
| `AGENTS.md` | キャプションの規則の追加、docsfw の規範に従う節の追加 |
| `docs/ja/development.md`、`docs/en/development.md` | キャプションの規則、文書の検査の説明 |
| `internal/doclinks/` | フェンスの書き方の検査とテスト |
| `docs/ja/` と `docs/en/` の 13 文書、`backscratcher-cli` の `SKILL.md`、`internal/bridge/reconnect.go` のコメント | 事実の誤りの修正 (`BL-002`) |
| `internal/tools/batch.go`、`internal/tools/help/admin.md`、`internal/server/batch_test.go`、`docs/ja/tools.md`、`docs/en/tools.md` | Windows での `triage` の修正 (`BL-003`) |
| `docs/ja/` の 17 文書、`README.md`、`docs/README.md` | 文章の指摘への対応と、用語の統一 (`BL-001`) |
| `docs/en/` の対応する文書 | `BL-001` で構成や内容を変えた箇所の反映 |
| `internal/term/prompt_windows.go`、`internal/term/term_windows_test.go`、`docs/ja/development.md`、`docs/en/development.md` | Windows でのパスワード入力の中断の修正、テスト、テストの説明 (`BL-008`) |
| `docs/prompts/` | アドバイザリの移動、案件の記録 |

次のものは変えません。

- `AGENTS.md` が定める記録の種類 (`<kind>`)。`advisory` は加えません。
- `docs/prompts/past/` の記録の内容。見出しの変更で切れるリンクだけは、新しい見出しに付け替えます。
- `backscratcher` の実行ファイルの動作のうち、`BL-003` と `BL-008` 以外のもの。
- エラー メッセージや `--help` などの、実行ファイルとスクリプトが出力する文。

## コード ブロックのキャプション

フェンスには言語名だけを書きます。キャプションは、ブロックの直後に空行を挟んだ `CodeBlock:` 行に書き、その後にも空行を置きます。ファイルのパスはインライン コードにし、かっこ書きの説明はその外に置きます。

````markdown
```text
command="C:/tools/backscratcher.exe --mcp",no-pty ssh-ed25519 AAAA... backscratcher agent
```

CodeBlock: `C:\Users\bsagent\.ssh\authorized_keys` (Windows の接続先)
````

- いまのキャプションの文言は変えません。コード ブロックの中身は、`BL-002` と `BL-001` で挙げる修正だけを行います。
- docsfw の相互参照用のラベル (`{#lst:...}`) は付けません。GitHub では文字のまま表示されるためです。
- キャプションのないコード ブロックには、新しくキャプションを付けません。

> [!NOTE]
> パスをインライン コードにするのは、`\` を含むパスの表示を保つためです。そのまま書くと、GitHub では `\.` の `\` が消え、docsfw では `\Users` などが TeX の命令と解釈されてパスの大半が消えます。

## AGENTS.md の規則

`Section template` の `Captions` の項目を、次の内容に置き換えます。

```markdown
- **Captions**: place `Table: <caption text>` on the line before a table, separated by a blank line. Place `Figure: <caption text>` on the line after a Mermaid code block, separated by a blank line. When a code block needs a caption, place `CodeBlock: <caption text>` on the line after it, separated by a blank line, and write file paths in the caption as inline code. A code fence holds only the name of the language.
```

`Section template` の節の後に、次の節を加えます。規範の内容は写しません。

```markdown
### Style

Japanese text follows the rules of [Hondarer/pub_markdown](https://github.com/Hondarer/pub_markdown) (docsfw), which are maintained there: [writing](https://github.com/Hondarer/pub_markdown/blob/main/docs/japanese-technical-writing-guideline.md), [notation](https://github.com/Hondarer/pub_markdown/blob/main/docs/text_style_jp.md), [table captions](https://github.com/Hondarer/pub_markdown/blob/main/docs/table-caption.md), and [captions of figures and code blocks](https://github.com/Hondarer/pub_markdown/blob/main/docs/codeblock-caption.md). Where they differ from the rules of this repository, the rules of this repository take precedence: for example, the `検証済みの範囲` and `制限` headings, and the numbered step headings in `SKILL.md`.

If you have a copy of that repository, run `python bin/text_style_jp.py --dry-run FILE` in it on each Japanese document that you changed, and review what it reports before you apply it with `--in-place`. When SudachiPy is missing, the tool tries to install it for the current user on its first run. CI does not run this tool.
```

## 開発ガイドの規則

日本語版を先に変え、同じ変更を英語版へ反映します。

- 「表と図のキャプション」の項目を「キャプション」に改め、`CodeBlock:` 行の書き方、パスをインライン コードにすること、フェンスには言語名だけを書くことを加えます。
- 「文書のリンクの検査」の節に、次の章の検査の対象、失敗の条件、失敗の形、直し方を加えます。見出しは変えません。
- ソース構成の `internal/doclinks/` の説明に、フェンスの検査を加えます。

## フェンスの書き方の自動検査

`internal/doclinks` のテストに検査を加えます。CI では、いまのリンクの検査と同じく `test` ジョブで動きます。

- **対象**: 正本の文書 (`docs/ja/`、`docs/en/`、`README.md`、`docs/README.md`、`.agents/skills/*/SKILL.md`)。`AGENTS.md` と `docs/prompts/` は対象にしません。
- **合格の条件**: フェンスの開始行に書かれた文字列が、空か、1 つの言語名であること。言語名は、英数字で始まり、英数字と `+`、`#`、`_`、`.`、`-` だけでできた語とします。
- **失敗の例**: `{.json caption="..."}`、`text:Sample.txt`、`json title=x`。
- **失敗の形**: `パス:行: code fence with more than a language name: <書かれた文字列>`。
- **見ないもの**: ブロック引用の中のフェンス。いまの読み取り処理がフェンスとして扱わないためです。

テストでは、合格と失敗の例、対象外の文書では失敗しないこと、字下げしたフェンスと `~~~` のフェンスも調べることを確かめます。

## 文書の事実の誤り (BL-002)

日本語版を先に直し、英語版の対応する箇所に同じ誤りがあれば同じ内容で直します。文章の見直しは行わず、誤りに関わる文だけを変えます。行番号は `b1c6b58` の日本語版のものです。

Table: 直した後の内容

| 場所 | 直した後の内容 |
| --- | --- |
| `code-server.md` 59、64 行、`vscode-remote-ssh.md` 73、77 行 | 接続先のオプションの表とコマンド例に `--allow-write` を加える |
| `code-server.md` 195、213、252 行 | `--proxy-allow-host` のカンマ区切りの説明を直す。ソケットの場所は、`/tmp` のフォルダーか `$XDG_RUNTIME_DIR` のファイルのどちらかとする。導入後のキットに配布アーカイブが残らず、本体の再導入には転送し直しが必要なことを書く |
| `reference.md` 180、577 行 | 既定は読み取り専用で、`--allow-write` だけを指定すると全ツールを公開すると書く。macOS はローカル側のサブコマンドに対応し、接続先には対応しないと書く |
| `remote-dns.md` 61、210、460 行 | 印のないアダプターは読み込まずに続行し、`--remote-dns-require` を指定した場合だけ起動エラーになると書く。強制終了の後に設定が残るのは、見張りのプロセスを起動できない環境に限る。逆引きは DNS サーバーでも中継しないと書く |
| `port-forward.md` 124、181 行 | バージョンの違いは警告、チャネルのプロトコルの版の違いは起動エラーと書き分ける。`deny_cidrs` は「一致する」と拒否すると直す (英語版の 181 行は正しい) |
| `operations.md` 54、64 行 | プロセスは可能な限り片付けると書き、残る例へリンクする。鍵の失効で遮断できるのは新しい接続で、接続中のセッションは別に切断すると書く |
| `operations.md` 85、102、110、174 行 | 実行数の上限には既定値があること、開発用の例の `--allow-write`、`make` や `node` などの許可でも任意のコマンドを実行できること、既定は読み取り専用であることを書く |
| `operations.md` 137、185 行 | ポート転送を防ぐのは `command=` ではなく、併記する `no-port-forwarding` などであると書く。`sshd_config` の例は、転送の 2 行を `DisableForwarding yes` に置き換える |
| `operations.md` 201 行 | 例は変えず、`*` が任意の引数に一致すること、ページャーから root のシェルを開けるおそれ、引数の固定と `NOEXEC` による対策を注意として加える |
| `operations.md` 232、251、259、275、309 行 | `proxy_rules_update` と `forward_close`、`XDG_STATE_HOME`、連番は 1 日 5 個までであること、変更系のツールをそろえた抽出条件、`deploy.sh` による置き換えを加える |
| `user-guide.md` 52、131、589、596 行 | ポート転送を使わないのは入れ子の `ssh` の構成に限る。カーネル 3.2 以降は対応範囲とし、未検証の環境へリンクする。転送の単位は 256 KiB、引数は `content_encoding: base64` とする |
| `client.md` 242、316 行 | `exec_start` を `job_start` に、約 80 MiB/s を約 78 MiB/s に直す |
| `cli-without-mcp.md` 133、360、460 行 | `encoding=base64` を `content_encoding=base64` に直す。確認には `session approve` でも答えられると書く。引数の表に `KEY:=JSON` の行を加える |
| `container.md` 23 行 | 必要なコマンドに `cut`、`sed`、`df`、`tail`、`tr` を加える |
| `ssh-proxy.md` 259 行 | 検証済とし、方法を CI (`windows-latest`、`macos-latest`、`macos-26-intel`) の自動テストとする |
| `tools.md` 85、1407、1657 行 | 続きを読む引数がない 5 つのツールを表に加える。一致テキストの長さは `max_line_bytes` (既定 500) とする。`oom_events` は、上限に達して割り当てに失敗しそうになった回数とする |
| `development.md` 73、144、323、376、378、419、758、764 行 | ツール名と割合、6 つのパッケージ、CI のテスト、ランナーでのビルド、3 つのジョブ、3 つの依存モジュール、connect スキルと code-server スキルのテストの説明を、いまのコードに合わせる |

- `backscratcher-cli` の `SKILL.md` の `encoding=base64` も直します。
- `internal/bridge/reconnect.go` のコメントの `exec_start` を `job_start` に直します。動作は変わりません。

> [!NOTE]
> OpenSSH、sudoers、カーネルの動作に関わる箇所は、[sshd(8)](https://man.openbsd.org/sshd.8)、[sshd_config(5)](https://man.openbsd.org/sshd_config.5)、[sudoers](https://www.sudo.ws/docs/man/sudoers.man/)、[cgroup v2](https://docs.kernel.org/admin-guide/cgroup-v2.html) の説明に基づきます。実機では確かめていません。

## Windows での triage (BL-003)

`batch_call` の `preset: "triage"` は、Windows の接続先では `log_query` に `priority: "error"` を渡します。Windows 以外では、いまと同じ `err` を渡します。

- `log_query` が受け付ける値は変えません。Windows で `err` を直接指定した場合は、いまと同じくエラーになります。
- `TestBatchCallTriage` で、Windows の `log_query` が結果を返すことも確かめます。
- `docs/ja/tools.md`、`docs/en/tools.md` の triage の表と、`help_get` の説明 (`internal/tools/help/admin.md`) に、Windows では `error` を渡すことを書きます。

## Windows でのパスワード入力の中断 (BL-008)

Windows の端末でパスワードを入力するとき (`backscratcher ssh-pass set`、`backscratcher connect`、`ssh` からの問い合わせ) に Ctrl+C を押すと、文書のとおりに終わらず、プロセスが強制終了される場合があります。`TestPromptPasswordInterruptedOnConPTY` がこの PC で失敗する原因です。

Ctrl+C を押すと、入力の読み取りの終了と、Ctrl+C のイベントが別々に届きます。この PC で測った 20 回では、すべて読み取りの終了が先に届き、イベントは 0.5〜1.1 ミリ秒後に届きました。いまの `PromptLine` は、読み取りが終わるとすぐに戻り、イベントの受け取りをやめます。その後に届いたイベントを受け取るものがないため、Windows の既定の動作でプロセスが終了します (終了コード `0xC000013A`)。

- `PromptLine` は、何も読み取らずに読み取りが終わった場合に、イベントを最長 1 秒待ってから戻ります。イベントが届けば、すぐに戻ります。
- 修正後は、文書のとおり `password input was interrupted` を出力し、終了コード 5 で終わります (`ssh` からの問い合わせでは 1)。文書のこの説明は変えません。
- Ctrl+Z と Enter で入力を終えた場合は、イベントが届かないため、戻るまでに 1 秒かかります。結果はいまと同じ中断の扱いです。
- Linux と macOS の動作、入力した行の扱い、端末の設定を元に戻す処理は変えません。
- 既存のテストに加えて、Ctrl+Z で終えた場合のテストを追加し、開発ガイドのテストの一覧に書きます。

## 文章の指摘への対応 (BL-001)

指摘の一覧は [261223-symmetry-followup-validation.md](261223-symmetry-followup-validation.md) にあります。420 か所から、対応済みの事実の指摘 50 か所を除いた 370 か所を、重要度の低いものも含めて扱います。一覧で「ほか」とした、同じ文書の同じ形の箇所も合わせて直します。

### 直し方

- 仕様の意味、条件、数値、オプション名を変えません。一覧の「直し方」は案として扱い、本文とコードで確かめてから直します。
- 動作主や条件を補う場合は、コードか文書で確かめられるものだけを補います。
- 読者に求める操作は「〜してください」、ツールの動作は「〜します」と書き分けます。エージェントが行うことは、主語に「エージェント」と書きます。
- 1 つの項目や表のセルに複数の話題がある場合は、項目、表、段落に分けます。
- 同じ説明が複数の箇所にある場合は、詳しい説明を 1 か所に残し、ほかは要点とリンクにします。
- 途中で文書の事実の誤りが見つかった場合は、コードに合わせて直し、一覧に加えます。実行ファイルの動作を変える必要がある場合は、直さずに残課題に記録します。

次のものは直しません。直さない指摘には、一覧に理由を書きます。

- 60 字を超える文の機械的な分割。
- 探しやすさのための名詞の見出しを、結論を含む見出しに変えること。
- 「置く」「書く」などの動詞と、短い丸括弧の一律の置き換え。
- 誤解を防ぐための否定文の書き換え。
- `README.md` と `docs/README.md` の文書の一覧の重複。`README.md` は最初に読まれる文書で、単独で文書を選べる必要があるためです。
- `AGENTS.md` と開発ガイドの、節とキャプションの規則の重複。読む人が違い、両方に同じ規則を書くためです。

### 用語

Table: そろえる用語

| 指すもの | 使う語 | 置き換える語 |
| --- | --- | --- |
| エージェントと `bridge` を動かすマシン | 接続元 | クライアント、手元、ローカル |
| 接続先での処理を「手元」と書いた箇所 | 接続先 | 手元 |
| 操作する人 | 利用者 | ユーザー |
| OS のアカウント | ユーザー | 利用者 |
| 接続先の `backscratcher` が書くログ | 操作ログ | 監査ログ、監査の記録 |
| `bridge` と `session` が書くログ | 接続元の監査ログ | 手元の監査ログ |
| 端末を占有する起動 | フォアグラウンド | 前面 |
| 入力を使わずに消すこと、出力から行を落とすこと | 破棄する、除外する | 捨てる |

- `README.md` と利用ガイドの最初の箇所で、「接続元」を「エージェントを動かすマシン」と説明します。
- 次の語は変えません: 「クライアント経由 HTTP プロキシ」、「接続元を使う名前解決 (remote-dns)」、「ローカル転送」、「リモート転送」、「MCP クライアント」、文書名の「クライアント サブコマンド リファレンス」。
- 「SSH クライアント」「DNS クライアント」のようなプログラムの種類と、「リンク ローカル」「ローカル日付」のような別の意味の語も変えません。MCP の相手のプログラムを単に「クライアント」と書いた箇所は、「MCP クライアント」にします。
- 「版」と「バージョン」のように、上の表にない語の混在は、指摘のある文書の中でそろえます。

### 見出しとリンク

用語の統一で、次の 5 つの見出しを変えます。ほかの既存の見出しは変えません。内容を分けるための小見出しは加えます。

Table: 変える見出し

| 文書 | いまの見出し | 変えた後の見出し |
| --- | --- | --- |
| `client.md` | 手元との転送 (bridge) | 接続元との転送 (bridge) |
| `client.md`、`operations.md` | 手元の監査ログ | 接続元の監査ログ |
| `user-guide.md` | 手元に用意しておくと効果的な情報と資材 | 接続元に用意しておくと効果的な情報と資材 |
| `user-guide.md` | Windows のクライアントの ssh と設定ファイル | Windows の接続元の ssh と設定ファイル |

この repo の中のリンクはすべて付け替えます。外部からこの 5 つの見出しへ張られたリンクは、文書は開けますが、見出しの位置へ移動しなくなります。

### 構成を変える主な箇所

Table: 構成を変える主な箇所

| 文書 | 変更の内容 |
| --- | --- |
| `tools.md` | ツール別の上限、`net_exchange` と `net_check` の出力を表にする。`search_grep` のスキップの条件と前後行の説明を、続きの取得の節から出力の説明へ移す。`fs_move` などの `--allow-path` の共通の規則を 1 か所にまとめる |
| `development.md` | 引数の命名規則、`skills` ジョブの検査、スキルのテストを表にする。長い規約を子の項目に分ける。本文の途中にある 3 つの検証の表を「検証済みの範囲」へ移す |
| `user-guide.md` | 自動配置の実行例を配置の節の先頭に置く。配置先の選び方を OS などで分ける。`probe.sh` と更新の手順に見出しを付ける。終了の詳細を「仕組み」から後ろへ移す |
| `client.md` | 表の長いセルを、書式ごと、起動方法ごとの表と段落に分ける。圧縮の使い分けの目安を計測の結果の前に置く |
| `operations.md` | 確認、伏せ字、宛先の制限の説明を分け、通信の種類とオプションの対応を表にする。改名の対応表を整理する |
| `remote-dns.md`、`port-forward.md`、`client-proxy.md`、`reference.md` | 規則の判定、拒否の理由、記録の項目を表や項目に分ける。「制限」と本文の重複をまとめる |
| `vscode-remote-ssh.md`、`code-server.md` | 初回の登録を番号付きの手順にする。版の固定が保たれる条件を先に示す。対象と対象外を分ける |
| `cli-without-mcp.md`、`coding-agents.md`、`ssh-password.md`、`container.md` | 手順と動作の説明を分ける。コピーして実行できないコマンド例を直す |

コード ブロックと図の中は、マシンの呼び方、`ssh-password.md` のコマンドの行に付いた注釈、`coding-agents.md` の図の矢印の文だけを変えます。

### 英語版

日本語版で、構成 (表、項目、段落、節の位置)、補った条件や動作主、削った重複を変えた箇所を、同じ内容で反映します。日本語の言い回しや用語だけの直しでは、英語版を変えません。英語版の見出しは変えません。ただし、日本語版に加えた小見出しは英語版にも加えます。

### 確かめ方

文書ごとに分担して直し、直した担当とは別の担当が、変更前と変更後を比べて意味の変化がないことを確かめます。また、文書ごとに、オプション名、引数名、数値、URL の増減をスクリプトで一覧にし、増減の理由をすべて確かめます。

## 案件の記録

- アドバイザリ `261223-repo-symmetry-advisory.md` を `docs/prompts/past/` へ移します。内容は変えず、移動で切れる相対リンクがある場合だけ直します。案件の記録からアドバイザリへのリンクも付け替えます。
- 文章規範と照合した指摘 420 か所の一覧は、`261223-symmetry-followup-validation.md` に残します。指摘ごとに、直したか、直さなかった理由を書き加えます。
- 残課題がなくなった場合は、残課題一覧を削除します。
- 案件の記録は、残課題が解決するか、ほかの残課題一覧に引き継がれるまで、`docs/prompts/current/` に置きます。

## 納め方とリリース

作業用のブランチ `fix/symmetry-followup` にすべての変更をまとめ、1 つの PR (#375) にします。成果物の承認の後に、ユーザーがマージします。

マージ後に GitHub の Release を公開します。バージョンは公開日の日付を使い、`vYYYYMMDD.0.0` とします (同じ日付のリリースがある場合は末尾の番号を上げます)。リリース ノートには、Windows での `triage` の修正、Windows でのパスワード入力の中断の修正、文書の誤りの修正、日本語の文書の用語と構成の見直しを書きます。実行ファイルの動作の変更は、この 2 つの修正だけであることも書きます。

## 作業の順序と受入条件

検査を先に加え、いまの 28 か所が失敗として検出されることを確かめてから、キャプションを直します。検査が実際に働くことを、同じ作業の中で確認できるためです。その後に、規則の変更、`BL-003`、`BL-002`、`BL-001`、`BL-008` の順に進めます。1〜10 番の条件は、`BL-001` の後にも成り立つことを確かめ直します。

1. 検査を加えた時点で、28 か所だけが失敗になる。キャプションを直した後は、失敗が 0 件になる。
2. `caption=` を含むフェンスが正本の文書に残っていない。日英の `CodeBlock:` 行は 14 か所ずつで、位置と数が対応している。
3. キャプションの文言が、インライン コードの記号を除いて元と同じである。コード ブロックの中身の差分は、`BL-002` の表と「文章の指摘への対応」に挙げたものだけである。用語の統一による文言の差は認める。
4. GitHub の Markdown API と docsfw のフィルターの両方で、28 か所のキャプションがパスを欠かずに表示され、docsfw の警告が出ない。
5. `AGENTS.md` と開発ガイド (日英) のキャプションの規則が一致し、加えた URL がすべて開ける。
6. 変更した日本語の文書で、`text_style_jp.py --dry-run` の指摘が 0 件である。
7. `go vet ./...` と `go test ./...` が成功し、PR の CI が成功する。
8. アドバイザリが `past/` にあり、文書のリンクの検査が成功する。
9. `BL-002` の表のすべての箇所が日英で直っていて、直した内容がコード、ワークフロー、または一次資料と一致する。
10. `BL-003` の修正前は追加したテストが Windows で失敗し、修正後は成功する。Windows で実際に `triage` を呼び、5 件すべてが結果を返す。
11. 指摘 370 か所のすべてに、対応の結果 (直した、または直さなかった理由) が記録されている。
12. 日本語の文書に、接続元のマシンを指す「クライアント」「手元」「ローカル」が残っていない。残った用例の一覧が、「用語」で変えないとしたものだけである。
13. 直した担当とは別の担当の確認で、意味の変化が残っていない。オプション名、引数名、数値、URL の増減の理由がすべて分かっている。
14. 日本語版と英語版の 17 文書で、見出しの数と階層、表の数、コード ブロックの数が一致している (`BL-001` に着手する前は、すべて一致している)。
15. `BL-008` の修正前はこの PC で `TestPromptPasswordInterruptedOnConPTY` が失敗し、修正後は繰り返し実行しても成功する。Windows の疑似コンソールで実際の `backscratcher ssh-pass set` を Ctrl+C で止めると、メッセージを出力して終了コード 5 で終わり、パスワードを保存しない。
16. マージ後に、Release にアーカイブと `SHA256SUMS` が添付される。この条件は、成果物の承認の後に確かめます。
