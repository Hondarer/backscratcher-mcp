<!--
生成元: agree-before-implement スキル
文書種別: 検討用 Markdown (discussion)
最終更新日時: 2026-12-16 12:20:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261216-backlog-iteration23-overview.md`
下流文書: `261216-backlog-iteration23-lightadr.md`、`261216-backlog-iteration23-design.md`、`261216-backlog-iteration23-backlog.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。最新版を読み直し、上流の `overview.md` がある場合はその `← **CURRENT**` から、なければ未回答・未解決の Q から再開します。
-->

# 261216 残課題対策 23 検討

ファイル名: `261216-backlog-iteration23-discussion.md`

## 明確化のための確認項目

### Q-001 本案件の対象範囲

**Status**: 解決済み

**Question**

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の未着手課題のうち、本案件 (`261216-backlog-iteration23`) で対処する範囲をどれにしますか。複数の群を選んだ場合は、群ごとのフェーズに分けて 1 案件で進めます。

**Context**

- **経緯と背景**: 先行案件 `261216-backlog-iteration22` (接続の継続と証跡、クライアントの使い勝手) は実装中です。本案件はその後に続く案件として、計画を並行して進めます。未着手は優先度「中」1 件と「低」15 件です。影響するコードと検証手段がまとまる群は次のとおりです。

| 群 | 課題 | 主な影響対象 | 検証手段 |
| --- | --- | --- | --- |
| remote-dns の適用外の環境 | `BL-016` (優先度「中」) glibc の `LD_PRELOAD` が効かない環境 (musl の Alpine、静的リンク、Go の純粋なリゾルバー、Node.js の `dns.resolve*`、setuid) への緩和策 | `internal/remotedns/`、`cmd/dns-lib/`、`docs/ja/remote-dns.md`・`docs/en/` | CI のコンテナー (Alpine、Go、Node.js)。対策の形は版 2 の確認項目で決める |
| CI の改善 | `BL-058` `internal/term` の Windows の単体テスト、`BL-059` テストのカバレッジの計測、`BL-060` Python スクリプトの静的検査、`BL-061` 上流のツールの版の固定 (`govulncheck`、`PSScriptAnalyzer`) | `.github/workflows/`、`Makefile`、`internal/term/`、`docs/ja/development.md`・`docs/en/` | CI |
| MCP の機能 | `BL-050` Prompts による調査の手順、`BL-051` Resource Templates、`BL-052` Completions、`BL-053` Logging | `internal/server/` | 単体テスト・CI。クライアントごとの対応の差がある |
| CLI の改善 | `BL-055` `call` の出力の整形、`BL-056` スキーマの取得のキャッシュ、`BL-057` シェルの補完 | `internal/cli/`、`cmd/backscratcher/` | 単体テスト・CI |
| VS Code の画面の通知の確認 | `BL-063` (接続先の agent host を 1.134.0 に固定すれば試験できる見込み) | 文書 (`docs/ja/vscode-remote-ssh.md`、`docs/en/`) の検証済みの範囲 | 実機 (WSLg の Linux 版 VS Code)。画面の確認にユーザーの操作が要る |
| 保守 | `BL-054` バイナリの更新の補助と大きさの削減の検討、`BL-062` 大きな実装ファイルの分割 (振る舞いを変えない) | `cmd/backscratcher/`、`internal/bridge/`、`internal/tools/` | 単体テスト・CI |

Table: 本案件の候補課題

- **その他の課題**: 優先度「低」の `BL-049` (複数ホストの横断の調査。先行案件の `BL-037` のプロファイルを前提にする) は、上の群に入れていません。G で指定できます。
- **先行案件との重なり**: 先行案件は `internal/bridge/`・`internal/session/`・`cmd/backscratcher/` を変えます。`BL-062` (ファイルの分割) と CLI の改善は同じ場所にかかるため、本案件の実装は先行案件のマージの後に始めます。
- **影響**: 選んだ範囲で、最終仕様、委譲する作業、検証手段が決まります。

**Answer**

選択方式: 複数選択 (選んだ群をフェーズに分けて進める。順序は補足に記載。記載がなければ表の順)

- ✅ A: (推奨) remote-dns の適用外の環境 (`BL-016`)
- ✅ B: (推奨) CI の改善の 4 件 (`BL-058`〜`BL-061`)
- ➖ C: MCP の機能の 4 件 (`BL-050`〜`BL-053`)
- ➖ D: CLI の改善の 3 件 (`BL-055`〜`BL-057`)
- ➖ E: VS Code の画面の通知の確認 (`BL-063`)
- ➖ F: 保守の 2 件 (`BL-054`、`BL-062`)
- ➖ G: その他 (補足に対象課題を記載)
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 12:09:31 JST (ファイルへの記入。対話で「回答した」と通知)

**Assessment**

複数選択で A と B (いずれも推奨) が選択され、順序の補足はありません。フェーズ 1 を A (`BL-016`)、フェーズ 2 を B (`BL-058`〜`BL-061`) とする対象範囲を `LADR-002` へ反映しました。各課題の詳しい振る舞いは版 2 の確認項目 (Q-004〜Q-007) で決めます。

**Recommendation**

推奨: A と B (フェーズ 1 を A、フェーズ 2 を B)  
優先した基準: 残る優先度「中」の解消、CI の安定、CI での検証のしやすさ、2 フェーズの並行。  
理由: A は残る唯一の優先度「中」の課題で、remote-dns が黙って効かない環境 (Alpine のコンテナー、Go や Node.js のプログラム) を利用者に知らせるか補う対策です。対策の範囲 (検出と警告、Go・Node.js の環境設定の補助、DNS のフォワーダー) は版 2 の確認項目で決めます。B は上流のツールの更新で CI が突然壊れる危険をなくし、カバレッジの把握と Windows の端末の処理のテストを加えます。A は `internal/remotedns/` と文書、B は CI と `internal/term/` が中心で、変更が重ならず並行できます。

### Q-002 推進体制と委譲方針

**Status**: 解決済み

**Question**

本案件の推進体制と作業の委譲方針をどうしますか。

**Context**

- **経緯と背景**: 先行案件 `261216-backlog-iteration22` は [LADR-003](261216-backlog-iteration22-lightadr.md#ladr-003-推進体制と委譲順序および事前承認) のとおり、本セッション (Claude Code) が推進・管理・レビュー・git 操作を担い、作業を `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲しました (`grok` は除外)。Fable による調査が必要な作業は `claude` を選び、委譲先の安全性オプション解除と git 操作を事前承認としました。
- **前案件の実績**: `261216-backlog-iteration21` では、`kiro-cli` (`auto`) が 2 つのフェーズ (5 課題) を 2 つの worktree で並行して担いました。本セッションのレビューと CI のログの確認で、CI で飛ばされていたテストを動かし、短い名前のパスで PowerShell のファイル操作が失敗する不具合を見つけて直しました。先行案件 `261216-backlog-iteration22` も同じ体制で実装中です。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 前案件と同じ (推進・レビュー・git 操作は本セッション、委譲順序 `kiro-cli` → `claude`、Fable は `claude --model fable`、安全性オプション解除と git 操作は事前承認)
- ➖ B: 前案件と同じで、利用上限や委譲順序だけを変える (補足に記載)
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 12:09:31 JST (ファイルへの記入。対話で「回答した」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。前案件と同じ推進体制、委譲順序、事前承認を `LADR-003` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 実績ある運用の継続。  
理由: 前案件の体制で、並行の委譲を含めて全 PR を CI 全 14 ジョブ通過で完遂しています。各エージェントの利用残量が変わっている場合は、B を選んで補足に記載してください (推奨案は利用残量を把握していません)。

### Q-003 検証範囲とリリース方針

**Status**: 解決済み

**Question**

本案件の受入条件 (検証範囲) とリリース方針をどうしますか。

**Context**

- **経緯と背景**: 前案件は、追加した単体テストの通過、ローカルの `make check`、PR 上の CI 全 14 ジョブの通過、日英ドキュメントと埋め込みヘルプの一致を受入条件とし、CI で確認できない項目はドキュメントに「未検証」と記載して、完了後に GitHub Release を発行しました。
- **本案件での注意点**: 推奨案の `BL-016` は、Alpine (musl)・Go・Node.js の接続先を CI のコンテナーで再現して確かめます。setuid のプログラムや、root の権限が要る対策 (`/etc/resolv.conf` の書き換えなど) は、CI で確認できる範囲を版 2 の確認項目で決めます。`BL-061` の版の固定は、更新の手順を文書に書くことを受入条件に含めます。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 前案件と同じ (単体テスト、ローカル `make check`、CI 全 14 ジョブ、日英ドキュメントと埋め込みヘルプの一致)。CI で確認できない環境の項目は「未検証」と記載する。完了後に GitHub Release を発行する (最終判断は第 3 ゲート)
- ➖ B: A と同じ検証で、GitHub Release は発行しない
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 12:09:31 JST (ファイルへの記入。対話で「回答した」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。前案件と同じ受入条件とリリース方針を `LADR-004` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 実績ある受入条件の継続。  
理由: 前案件と同じ条件で品質を確かめられ、利用者へ配布する版が残ります。リリースの最終判断は第 3 ゲートで行えます。

### Q-004 BL-016 remote-dns が効かない Linux の環境への対策

**Status**: 解決済み

**Question**

Linux の接続先で、remote-dns の `LD_PRELOAD` のアダプターが効かない環境に、どこまで対策しますか。

**Context**

- **現状**: Linux の接続先は、起動時に glibc 向けのアダプターを `cc` で作り (`--remote-dns-library` で用意したものも可)、`exec_run`・`job_start` に `LD_PRELOAD` を設定して `getaddrinfo` を手元へ中継します ([remote-dns](../../ja/remote-dns.md#有効時の動作))。アダプターを作れない接続先 (Alpine の musl など) では、`--remote-dns` を付けた接続先は起動時にエラーで止まります。起動できても、静的リンクのプログラム、Go の純粋なリゾルバー (`CGO_ENABLED=0` で作った多くの Go のプログラム)、Node.js の `dns.resolve*`、setuid のプログラムは `getaddrinfo` を通らないか `LD_PRELOAD` を無視するため、黙って接続先の DNS で名前を引きます。
- **使える仕組み**: 接続先には、手元へ中継する DNS サーバー (`--remote-dns-listen`、ループバックだけで待ち受け) がすでにあります。Windows の接続先では、これを OS の DNS の設定に向けて (`--remote-dns-configure`) 使っています。Linux では、このサーバーもアダプターと併せてしか使えず、OS の設定の自動化はありません。
- **各案の振る舞い**:

```text
案 A: 検出と案内、Go の補助
  - アダプターを作れない接続先は、止まる代わりに remote-dns を無効にして起動し、理由を sys_get_info と
    dns_status に出す (--remote-dns-require で今のまま止めることもできる)
  - exec_run・job_start に GODEBUG=netdns=cgo を加え、cgo を使う Go のプログラムを getaddrinfo へ向ける
  - 対象外のプログラム (静的リンク、Node.js の dns.resolve*、setuid) の見分け方と回避の方法を文書にまとめる

案 B: A に加えて、Linux で DNS サーバーを単独で使えるようにする
  - --remote-dns-listen を、アダプターなし (musl の接続先など) でも使えるようにする
  - 接続先が root で動く場合、--remote-dns-configure で /etc/resolv.conf を DNS サーバーへ向け、
    切断時に元へ戻す (コンテナーの接続先を想定。ほかのプロセスの名前解決も手元を通る)
  - これで musl、静的リンク、Go の純粋なリゾルバー、Node.js の dns.resolve* も中継できる
  - root でない場合は、プログラムごとに DNS サーバーを指定する方法を文書で案内する

案 C: B に加えて、musl 向けのアダプターを作る (Alpine で LD_PRELOAD による中継)

案 D: 文書の整理だけ (対象外の環境の見分け方と回避の方法)
```

- **検証**: A と B は、CI のコンテナー (Alpine、Go の静的バイナリ、Node.js) で確かめられます。B の `/etc/resolv.conf` の書き換えは、CI のコンテナーの中を root で動かして確かめます。setuid のプログラムは、CI では確かめず「未検証」と記載します。

**Answer**

選択方式: 単一選択

- ➖ A: 検出と案内、Go の補助
- ✅ B: (推奨) A に加えて、Linux で DNS サーバーを単独で使えるようにする (root の場合は `/etc/resolv.conf` の自動設定)
- ➖ C: B に加えて、musl 向けのアダプターを作る
- ➖ D: 文書の整理だけ
- ➖ E: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 12:16:00 JST (ファイルへの記入。対話で「回答した」と通知)

**Assessment**

単一選択で B (推奨) が選択されており、補足はありません。検出と案内、Go の補助、Linux での DNS サーバーの単独の利用、root の場合の `/etc/resolv.conf` の自動設定を `LADR-005` へ反映しました。

**Recommendation**

推奨: B  
優先した基準: 黙って効かない状態をなくすこと、対象の広さ、既存の仕組みの再利用。  
理由: A だけでは、musl や Node.js などで名前解決を手元へ向ける手段がありません。B は Windows の接続先で使っている DNS サーバーを Linux でも単独で使えるようにするため、新しい中継の仕組みは要らず、コンテナーの接続先 (root で動くことが多い) では、プログラムの種類によらず中継できます。`/etc/resolv.conf` の書き換えは接続先全体に効くため、明示の指定 (`--remote-dns-configure`) があるときだけ行います。C の musl のアダプターは、musl の内部の作りに依存して保守の負担が大きく、B で同じ環境を覆えます。

### Q-005 BL-059 テストのカバレッジの計測

**Status**: 解決済み

**Question**

テストのカバレッジを、どの形で計測して示しますか。

**Context**

- **現状**: `Makefile` と CI に、カバレッジの計測はありません。CI の `test` ジョブは `ubuntu-latest`、`ubuntu-24.04-arm`、`windows-latest`、`macos-latest` で `go test` を実行しています。
- **各案の振る舞い**:

```text
案 A: make cover を加え、CI の test (ubuntu-latest) で計測して、パッケージごとの率と全体の率を
      ジョブの要約 (Job Summary) に出す。率の下限は設けない
案 B: A に加えて、全体の率が決めた下限を下回ると CI を失敗させる
案 C: A に加えて、外部のサービス (Codecov など) へ送り、推移を見る
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `make cover` と CI のジョブの要約への出力 (下限なし)
- ➖ B: A に加えて、下限を下回ると CI を失敗させる (下限の値は補足に記載)
- ➖ C: A に加えて、外部のサービスへ送る
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 12:16:00 JST (ファイルへの記入。対話で「回答した」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。`make cover` と CI のジョブの要約への出力 (下限なし) を `LADR-006` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 外部への送信のなさ、CI の安定。  
理由: 率を見えるようにするのが課題の目的で、要約への出力で足ります。下限 (B) は、OS ごとに動くテストが違うこのリポジトリでは率が揺れやすく、関係のない変更で CI が落ちる原因になります。C は外部のサービスへの登録と秘密の値の管理が増えます。

### Q-006 BL-060 Python のスクリプトの静的検査

**Status**: 解決済み

**Question**

同梱するスキルの Python のスクリプトを、どの道具で検査しますか。

**Context**

- **現状**: Python のファイルは `.agents/skills/backscratcher-code-server/` の 2 つ (`scripts/lib/resolve_extensions.py`、`tests/engine-range.test.py`) です。シェルのスクリプトは `shellcheck`、PowerShell は `PSScriptAnalyzer` で検査していますが、Python には検査がありません。
- **各案の振る舞い**:

```text
案 A: python3 -m py_compile (構文の検査) と、版を固定した ruff check (既定の規則) を、
      CI の skills ジョブと make check-python に加える (手元に ruff がなければ飛ばす。CI では必須)
案 B: python3 -m py_compile だけ (新しい道具を入れない)
案 C: A に加えて、型の検査 (mypy) も行う
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `py_compile` と版を固定した `ruff check`
- ➖ B: `py_compile` だけ
- ➖ C: A に加えて `mypy`
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 12:16:00 JST (ファイルへの記入。対話で「回答した」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。`py_compile` と版を固定した `ruff check` を `LADR-007` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: シェルや PowerShell と同じ水準の検査、道具の少なさ。  
理由: `py_compile` は構文の誤りしか見つけません。`ruff` は 1 つの実行ファイルで、未使用の変数や未定義の名前などを見つけ、`shellcheck` と同じ位置付けになります。ファイルは 2 つだけで、型の注釈もないため、`mypy` は効果に比べて設定の手間が大きくなります。

### Q-007 BL-061 上流のツールの版の固定と更新の方法

**Status**: 解決済み

**Question**

CI で使う上流のツールの版を、どう固定し、どう更新しますか。

**Context**

- **現状**: CI は `govulncheck` を `go install golang.org/x/vuln/cmd/govulncheck@latest` で、`PSScriptAnalyzer` を `Install-Module PSScriptAnalyzer` (版の指定なし) で入れています。Go のモジュールと GitHub Actions は、Dependabot ([.github/dependabot.yml](../../../.github/dependabot.yml)) が週に 1 回、更新の PR を作ります。Q-006 で `ruff` を加える場合は、その版も固定の対象です。
- **各案の振る舞い**:

```text
案 A: govulncheck を go.mod の tool の指定 (go tool govulncheck) にし、Dependabot の gomod の更新に含める。
      PSScriptAnalyzer と ruff は、ワークフローで版を指定する (-RequiredVersion、pip install ruff==X.Y.Z)。
      Dependabot が扱えない 2 つの更新の手順を docs/ja/development.md・docs/en/ に書く
案 B: 3 つともワークフローで版を指定し、更新の手順を文書に書く (Dependabot には任せない)
```

- **A の影響**: `go.mod` に `tool golang.org/x/vuln/cmd/govulncheck` と、その依存のモジュール (`golang.org/x/vuln` など) が加わります。配布するバイナリには含まれません (`go build` の対象にならない)。手元の `make check` も同じ版を使うようになります。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `govulncheck` は `go.mod` の `tool` で Dependabot が更新、`PSScriptAnalyzer` と `ruff` はワークフローで版を指定し、更新の手順を文書に書く
- ➖ B: 3 つともワークフローで版を指定し、更新の手順を文書に書く
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 12:16:00 JST (ファイルへの記入。対話で「回答した」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。`govulncheck` を `go.mod` の `tool` にし、`PSScriptAnalyzer` と `ruff` をワークフローで固定する方針を `LADR-008` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 版の固定と更新の手間の少なさ、手元と CI の一致。  
理由: `govulncheck` は脆弱性のデータベースの読み方が変わることがあり、更新を続ける必要があります。`tool` の指定にすると、既存の Dependabot の週ごとの PR で更新され、手元の `make check` も CI と同じ版になります。Dependabot が扱えない `PSScriptAnalyzer` と `ruff` だけを、文書の手順で更新します。
