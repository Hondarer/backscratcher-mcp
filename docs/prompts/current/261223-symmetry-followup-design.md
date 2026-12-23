<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-23 20:13:46 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53RvKPTnm897B22P7KU
稼働 OS: Windows
上流文書: `261223-symmetry-followup-overview.md`、`261223-symmetry-followup-discussion.md`、`261223-symmetry-followup-lightadr.md` (削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261223 アドバイザリ対策 最終仕様

## 目的と範囲

`hyperv-tweezers-mcp` の作業から残されたアドバイザリの改善点に対応し、コード ブロックのキャプションを読む人に見える形に直します。あわせて、日本語の文書が従う規範を `AGENTS.md` に示し、キャプションの書き方が元に戻ることを自動検査で防ぎます。調査で見つかった文書の事実の誤り (`BL-002`) と、Windows での `triage` の不具合 (`BL-003`) も直します。

Table: 変更するファイル

| 対象 | 変更の内容 |
| --- | --- |
| `docs/ja/` と `docs/en/` の `operations.md`、`user-guide.md`、`session-env.md` | キャプションを `CodeBlock:` 行に変更 (日英で 28 か所) |
| `AGENTS.md` | キャプションの規則の追加、docsfw の規範に従う節の追加 |
| `docs/ja/development.md`、`docs/en/development.md` | キャプションの規則、文書の検査の説明 |
| `internal/doclinks/` | フェンスの書き方の検査とテスト |
| `docs/ja/` と `docs/en/` の 13 文書、`backscratcher-cli` の `SKILL.md`、`internal/bridge/reconnect.go` のコメント | 事実の誤りの修正 (`BL-002`) |
| `internal/tools/batch.go`、`internal/tools/help/admin.md`、`internal/server/batch_test.go`、`docs/ja/tools.md`、`docs/en/tools.md` | Windows での `triage` の修正 (`BL-003`) |
| `docs/prompts/` | アドバイザリの移動、案件の記録 |

次のものは変えません。

- `AGENTS.md` が定める記録の種類 (`<kind>`)。`advisory` は加えません。
- `docs/prompts/past/` の記録の内容。
- `backscratcher` の実行ファイルの動作のうち、`BL-003` 以外のもの。
- `BL-001` の調査で見つかった文章の問題。残課題 ([261223-symmetry-followup-backlog.md](261223-symmetry-followup-backlog.md)) として、次の案件で扱います。

## コード ブロックのキャプション

フェンスには言語名だけを書きます。キャプションは、ブロックの直後に空行を挟んだ `CodeBlock:` 行に書き、その後にも空行を置きます。ファイルのパスはインライン コードにし、かっこ書きの説明はその外に置きます。

````markdown
```text
command="C:/tools/backscratcher.exe --mcp",no-pty ssh-ed25519 AAAA... backscratcher agent
```

CodeBlock: `C:\Users\bsagent\.ssh\authorized_keys` (Windows の接続先)
````

- いまのキャプションの文言は変えません。コード ブロックの中身は、次の章の `BL-002` の修正だけを行います。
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

## 案件の記録

- アドバイザリ `261223-repo-symmetry-advisory.md` を `docs/prompts/past/` へ移します。内容は変えず、移動で切れる相対リンクがある場合だけ直します。案件の記録からアドバイザリへのリンクも付け替えます。
- 既存の日本語の文書を文章規範と照合した結果は、残課題 `BL-001`〜`BL-003` に記録します。文章の指摘 420 か所の一覧は、次の案件で使えるように `261223-symmetry-followup-validation.md` に残します。
- 案件の記録は、残課題が解決するか、ほかの残課題一覧に引き継がれるまで、`docs/prompts/current/` に置きます。

## 納め方とリリース

作業用のブランチ `fix/symmetry-followup` にすべての変更をまとめ、1 つの PR にします。成果物の承認の後に、ユーザーがマージします。

マージ後に GitHub の Release を公開します。バージョンは公開日の日付を使い、`vYYYYMMDD.0.0` とします (同じ日付のリリースがある場合は末尾の番号を上げます)。リリース ノートには、Windows での `triage` の修正と、文書の誤りの修正を書きます。実行ファイルの動作の変更は `triage` だけであることも書きます。

## 作業の順序と受入条件

検査を先に加え、いまの 28 か所が失敗として検出されることを確かめてから、キャプションを直します。検査が実際に働くことを、同じ作業の中で確認できるためです。その後に、規則の変更、`BL-003`、`BL-002` の順に進めます。

1. 検査を加えた時点で、28 か所だけが失敗になる。キャプションを直した後は、失敗が 0 件になる。
2. `caption=` を含むフェンスが正本の文書に残っていない。日英の `CodeBlock:` 行は 14 か所ずつで、位置と数が対応している。
3. キャプションの文言が、インライン コードの記号を除いて元と同じである。コード ブロックの中身の差分は、`BL-002` の表に挙げたものだけである。
4. GitHub の Markdown API と docsfw のフィルターの両方で、28 か所のキャプションがパスを欠かずに表示され、docsfw の警告が出ない。
5. `AGENTS.md` と開発ガイド (日英) のキャプションの規則が一致し、加えた URL がすべて開ける。
6. 変更した日本語の文書で、`text_style_jp.py --dry-run` の指摘が 0 件である。
7. `go vet ./...` と `go test ./...` が成功し、PR の CI が成功する。
8. アドバイザリが `past/` にあり、文書のリンクの検査が成功する。
9. `BL-002` の表のすべての箇所が日英で直っていて、直した内容がコード、ワークフロー、または一次資料と一致する。
10. `BL-003` の修正前は追加したテストが Windows で失敗し、修正後は成功する。Windows で実際に `triage` を呼び、5 件すべてが結果を返す。
11. マージ後に、Release にアーカイブと `SHA256SUMS` が添付される。この条件は、成果物の承認の後に確かめます。
