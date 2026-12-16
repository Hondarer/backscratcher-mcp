<!--
生成元: agree-before-implement スキル
文書種別: 検討用 Markdown (discussion)
最終更新日時: 2026-12-16 10:45:23 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261216-backlog-iteration21-overview.md`
下流文書: `261216-backlog-iteration21-lightadr.md`、`261216-backlog-iteration21-design.md`、`261216-backlog-iteration21-backlog.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。最新版を読み直し、上流の `overview.md` がある場合はその `← **CURRENT**` から、なければ未回答・未解決の Q から再開します。
-->

# 261216 残課題対策 21 検討

ファイル名: `261216-backlog-iteration21-discussion.md`

## 明確化のための確認項目

### Q-001 本案件の対象範囲

**Status**: 解決済み

**Question**

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の未着手課題のうち、本案件 (`261216-backlog-iteration21`) で対処する範囲をどれにしますか。複数の群を選んだ場合は、前案件と同じく群ごとのフェーズに分けて 1 案件で進めます。

**Context**

- **経緯と背景**: 前案件 `261215-backlog-iteration20` は `v20261216.0.0` で完了しました。未着手は優先度「中」12 件と「低」15 件です。影響するコードと検証手段がまとまる群は次のとおりです。

| 群 | 課題 | 主な影響対象 | 検証手段 |
| --- | --- | --- | --- |
| 導入スクリプトの改善 | `BL-039` `deploy.sh` の永続パスの優先、`BL-040` Windows の空白を含むユーザー名での初回導入の失敗、`BL-041` Linux の初回導入の SSH 接続の往復の削減 | `.agents/skills/backscratcher-connect/scripts/` | CI の SSH のテスト (`ssh-windows` のジョブは管理者の権限で動くため、空白を含む名前の利用者を作って試せる見込み)、スクリプトの検査 |
| 構造化データの照会 | `BL-017` JSON・YAML・INI・CSV の照会と抽出、`BL-018` SQLite の読み取り専用の照会 | `internal/tools/`、`go.mod` | 単体テスト・CI。`BL-018` は純 Go の SQLite のモジュール (バイナリが数 MiB 増える) が要る |
| 接続の継続と証跡 | `BL-010` Linux・macOS のパスワードの OS キーリング保存、`BL-011` クライアント側の監査ログ、`BL-013` SSH 切断時の自動再接続 | `internal/bridge/`・`session/`・`sshpass/`・`audit/` | 単体テスト・CI。再接続とキーリングは実機での確認が望ましい |
| クライアントの使い勝手 | `BL-036` `fs_copy`・`log_query`・`job_read` の進捗通知、`BL-037` 名前付きの接続先のプロファイル、`BL-038` 登録コマンドの生成 (`--args-b64`) | `internal/tools/`、`internal/cli/`、`.agents/skills/backscratcher-connect/` | 単体テスト・CI |
| VS Code の画面の通知の確認 | `BL-063` (接続先の agent host を 1.134.0 に固定すれば試験できる見込み) | 文書 (`docs/ja/vscode-remote-ssh.md`、`docs/en/`) の検証済みの範囲 | 実機 (WSLg の Linux 版 VS Code)。画面の確認にユーザーの操作が要る |
| CI の改善 | `BL-058` `internal/term` の Windows の単体テスト、`BL-059` テストのカバレッジ、`BL-060` Python スクリプトの静的検査、`BL-061` 上流のツールの版の固定 | `.github/workflows/`、`internal/term/` | CI |

Table: 本案件の候補課題

- **その他の課題**: 優先度「中」の `BL-016` (remote-dns の `LD_PRELOAD` が効かない環境) と、優先度「低」の `BL-049`〜`BL-057` (複数ホストの横断、MCP の Prompts・Resource Templates・Completions・Logging、バイナリの更新、CLI の出力整形・スキーマのキャッシュ・シェル補完)、`BL-062` (ファイルの分割) は、上の群に入れていません。G で指定できます。
- **影響**: 選んだ範囲で、最終仕様、委譲する作業、検証手段が決まります。

**Answer**

選択方式: 複数選択 (選んだ群をフェーズに分けて進める。順序は補足に記載。記載がなければ表の順)

- ✅ A: (推奨) 導入スクリプトの改善の 3 件 (`BL-039`、`BL-040`、`BL-041`)
- ✅ B: (推奨) 構造化データの照会の 2 件 (`BL-017`、`BL-018`)
- ➖ C: 接続の継続と証跡の 3 件 (`BL-010`、`BL-011`、`BL-013`)
- ➖ D: クライアントの使い勝手の 3 件 (`BL-036`、`BL-037`、`BL-038`)
- ➖ E: VS Code の画面の通知の確認 (`BL-063`)
- ➖ F: CI の改善の 4 件 (`BL-058`〜`BL-061`)
- ➖ G: その他 (補足に対象課題を記載)
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 08:00:43 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

複数選択で A (推奨) と B (推奨) が選択されており、補足はありません。順序の記載がないため表の順とし、フェーズ 1 を導入スクリプトの改善 (`BL-039`、`BL-040`、`BL-041`)、フェーズ 2 を構造化データの照会 (`BL-017`、`BL-018`) として `LADR-002` へ反映しました。各課題の振る舞いは版 2 の確認項目 (Q-004〜Q-008) で決めます。

**Recommendation**

推奨: A と B (フェーズ 1 を A、フェーズ 2 を B)  
優先した基準: 利用者に見える不具合の解消、調査での価値、CI での検証のしやすさ、2 フェーズの並行。  
理由: A は導入の失敗 (Windows の空白を含むユーザー名) と、再起動でバイナリが消える問題を含み、利用の入口の不具合です。CI の `ssh-windows` のジョブは管理者の権限で動くため、空白を含む名前の利用者で試せる見込みです。B は `--read-only` の環境での設定ファイルと状態の DB の調査で、前案件までの調査ツールの延長です。両者は変更するファイルが重ならないため並行できます。`BL-018` の SQLite のモジュールの採否は、版 2 の確認項目で決めます。

### Q-002 推進体制と委譲方針

**Status**: 解決済み

**Question**

本案件の推進体制と作業の委譲方針をどうしますか。

**Context**

- **経緯と背景**: 前案件 `261215-backlog-iteration20` は [LADR-003](../past/261215-backlog-iteration20-lightadr.md#ladr-003-推進体制と委譲順序および事前承認) のとおり、本セッション (Claude Code) が推進・管理・レビュー・git 操作を担い、作業を `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲しました (`grok` は除外)。Fable による調査が必要な作業は `claude` を選び、委譲先の安全性オプション解除と git 操作を事前承認としました。
- **前案件の実績**: `kiro-cli` (`auto`) が 2 つのフェーズ (7 課題) のコードとドキュメントを、2 つの worktree で並行して担いました。本セッションのレビューで、CI で飛ばされていた実際の Docker のテストを動くように直し、macOS での CI の失敗 (未対応のツールと長い一時ディレクトリを前提にしたテスト) を 2 件直しました。PR はすべて CI 全 14 ジョブ通過でマージしました。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 前案件と同じ (推進・レビュー・git 操作は本セッション、委譲順序 `kiro-cli` → `claude`、Fable は `claude --model fable`、安全性オプション解除と git 操作は事前承認)
- ➖ B: 前案件と同じで、利用上限や委譲順序だけを変える (補足に記載)
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 08:00:43 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。前案件と同じ推進体制・委譲順序・事前承認を `LADR-003` へ反映しました。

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
- **本案件での注意点**: 推奨案の `BL-040` (Windows の空白を含むユーザー名) と `BL-041` (SSH の往復) は、CI の SSH のテストで確かめます。多段の SSH や MFA の環境は CI で再現できないため「未検証」と記載します。`BL-018` で外部のモジュールを加える場合は、`govulncheck` の通過とライセンスの確認を受入条件に含めます。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 前案件と同じ (単体テスト、ローカル `make check`、CI 全 14 ジョブ、日英ドキュメントと埋め込みヘルプの一致)。CI で確認できない環境の項目は「未検証」と記載する。完了後に GitHub Release を発行する (最終判断は第 3 ゲート)
- ➖ B: A と同じ検証で、GitHub Release は発行しない
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 08:00:43 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。前案件と同じ受入条件と、完了後のリリースを `LADR-004` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 実績ある受入条件の継続。  
理由: 前案件と同じ条件で品質を確かめられ、利用者へ配布する版が残ります。リリースの最終判断は第 3 ゲートで行えます。

### Q-004 BL-039 永続パスへの配置

**Status**: 解決済み

**Question**

再起動や `/tmp` の掃除で消えない場所へ接続先のバイナリを置く手段を、どの形にしますか。

**Context**

- **現状**: `deploy.sh` は既定で 2 つの候補を順に試します ([target.sh](../../../.agents/skills/backscratcher-connect/scripts/target.sh) の `default_paths`)。Linux は `/tmp/backscratcher-<uid>/backscratcher`、`.local/bin/backscratcher` (`$HOME` からの相対) の順です。Windows は `%TEMP%\backscratcher\backscratcher.exe`、`%LOCALAPPDATA%\Programs\backscratcher\backscratcher.exe` の順です。第 1 候補で配置に成功すると第 2 候補は使わないため、通常は消える場所に置かれます。`status.sh` と `uninstall.sh` も同じ 2 候補を見ます。
- **消える条件**: Linux の `/tmp` は、`systemd-tmpfiles` の定期削除 (多くの配布物で 10 日) と再起動 (tmpfs の場合) で消えます。Windows の `%TEMP%` は、ストレージ センサーやディスクのクリーンアップで消えることがあります。
- **各案の振る舞い**:

```text
案 A: deploy.sh・status.sh・uninstall.sh に --persistent を加え、第 2 候補 (永続パス) だけを使う
  deploy.sh --persistent host linux-amd64
    → deployed: .local/bin/backscratcher (version ..., sha256 ...)
  省略時の振る舞い (第 1 候補を先に試す) は変えない。REMOTE_PATH を明示した場合は --persistent を無視する

案 B: 既定の順序を入れ替え、永続パスを先に試す (オプションは加えない)
  既に /tmp に置いた接続先では、status.sh が 2 か所の一方を古い版として報告することがある

案 C: A と同じだが、永続パスを .local/bin ではなく .local/lib/backscratcher/backscratcher にする
  .local/bin を PATH に含む環境で backscratcher がコマンドとして見えるのを避ける。
  既存の第 2 候補 (.local/bin) の配置とは別の場所になる
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `--persistent` を加え、既存の第 2 候補 (Linux `.local/bin`、Windows `%LOCALAPPDATA%\Programs`) だけを使う
- ➖ B: 既定の順序を入れ替え、永続パスを先に試す
- ➖ C: `--persistent` を加え、永続パスを `.local/lib/backscratcher/` に変える
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 08:13:28 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。`--persistent` を加え、既存の第 2 候補だけを使う方針を `LADR-005` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 既存の配置との互換、変更の小ささ、両 OS での一貫性。  
理由: 永続パスは既定の第 2 候補として既にあり、`status.sh` と `uninstall.sh` もその場所を知っています。新しい場所 (C) を加えると 3 か所の扱いが要ります。B は省略時の振る舞いを変え、既に `/tmp` に置いた接続先で 2 か所に版が残ります。A は明示したときだけ振る舞いが変わります。

### Q-005 BL-040 空白を含む Windows のユーザー名

**Status**: 解決済み

**Question**

ユーザー名に空白を含む Windows の接続先 (例: `C:\Users\John Doe`) で、初回の導入を成功させる手段をどれにしますか。

**Context**

- **現状**: 配置先のパスは、POSIX のシェル、cmd、PowerShell のコマンドに引用せずに埋め込まれます。このため `safe_path` は英数字と `. _ / : ~ + @ - \` だけを許し、空白を含む `%TEMP%` と `%LOCALAPPDATA%` は 2 候補とも拒否されます。導入後に MCP クライアントへ登録するコマンド (`ssh host <path> --mcp`) にも同じパスが入ります。
- **8.3 形式の短い名前**: Windows は空白を含む名前に短い別名 (例: `C:\Users\JOHNDO~1`) を与えることがあります。システムのドライブでは既定で有効ですが、ボリュームの設定 (`fsutil 8dot3name`) で無効にされている場合は別名がありません。`%TEMP%` が既に短い名前で設定されていることもあります。
- **引用の難しさ**: 既定のシェルが cmd の場合は `"C:\Users\John Doe\...\backscratcher.exe" --mcp` で起動できます。PowerShell の場合は `& 'C:\...'` の形が要り、両者で書き方が違います (`detect.sh` は既定のシェルを報告します)。
- **CI での検証**: `ssh-windows` のジョブは管理者の権限で動くため、空白を含む名前のローカルの利用者を作り、その利用者で SSH 接続して導入を試せる見込みです。
- **各案の振る舞い**:

```text
案 A: 空白を含む候補は、既存の親ディレクトリ (%TEMP% や %LOCALAPPDATA%) を 8.3 形式の短い名前に変換して使う
  C:/Users/John Doe/AppData/Local/Temp → C:/Users/JOHNDO~1/AppData/Local/Temp/backscratcher/backscratcher.exe
  短い名前がない場合は、その候補を飛ばし、REMOTE_PATH の指定を求めるメッセージで終える

案 B: 空白を許し、既定のシェル (cmd / PowerShell) に応じて引用する
  deploy.sh・status.sh・uninstall.sh・probe.sh と、登録コマンドの例 (SKILL.md) をシェルごとに書き分ける

案 C: A を試し、短い名前がない場合は B に切り替える
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 8.3 形式の短い名前に変換して使い、短い名前がない場合は `REMOTE_PATH` の指定を求める
- ➖ B: 空白を許し、既定のシェルに応じて引用する
- ➖ C: A を試し、短い名前がない場合は B に切り替える
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 08:13:28 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。空白を含む候補を 8.3 形式の短い名前に変換し、短い名前がない場合は `REMOTE_PATH` の指定を求める方針を `LADR-006` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 引用の誤りによる事故の防止、変更の範囲、CI での検証のしやすさ。  
理由: A は、パスを引用せずに埋め込むという今の安全の前提を保ったまま、多くの環境 (システムのドライブの利用者のディレクトリ) で導入を成功させます。B は複数のスクリプトと登録コマンドの引用を、シェルごとに書き分ける必要があり、多段の SSH の中継ホストのシェルも絡みます。C は B の負担をすべて含みます。短い名前がない環境では、利用者が空白のないパスを指定できます。

### Q-006 BL-041 SSH の往復の削減

**Status**: 解決済み

**Question**

Linux の接続先への初回の導入で、SSH の接続の回数をどの手段で減らしますか。

**Context**

- **現状**: `detect.sh`・`deploy.sh`・`probe.sh` は、遠隔のコマンドごとに `remote.sh` で SSH 接続を開きます。Linux の初回の導入では、OS の判定 (1)、利用者 ID (1)、配置先の確認 (1)、転送 (1)、起動の確認 (1)、DNS アダプターの確認・転送・パス・読み込みの確認 (5)、MCP の応答の確認 (1) の計 11 回です。多段の SSH では、1 回ごとに経路のすべてのホストへ接続します。
- **各案の振る舞い**:

```text
案 A: スクリプトの中の遠隔のコマンドを集約する
  準備 (利用者 ID、配置先の確認、glibc の有無) を 1 回、転送 (バイナリと DNS アダプター) を 1 回、
  確認 (起動、DNS アダプターの読み込み、絶対パス) を 1 回にまとめる
  → OS の判定 1 + 導入 3 + MCP の確認 1 = 5 回程度。スクリプトの使い方 (引数と出力) は変えない
  CI の SSH のテストで、ssh の起動の回数を数えて上限を確かめる

案 B: OpenSSH の接続の共有 (ControlMaster) を一時的に有効にする
  BACKSCRATCHER_SSH_OPTS の既定に ControlMaster=auto・ControlPath・ControlPersist=60 を加える
  認証は 1 回になるが、共有されるのは最初のホストへの接続だけで、多段の SSH の先のホストへの接続は減らない。
  Windows の OpenSSH のクライアントでは使えない

案 C: A と B の両方
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) スクリプトの中の遠隔のコマンドを集約する (5 回程度)
- ➖ B: 接続の共有 (ControlMaster) を一時的に有効にする
- ➖ C: A と B の両方
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 08:13:28 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。スクリプトの中の遠隔のコマンドを集約する方針を `LADR-007` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 多段の SSH での効果、導入元の OS に依らないこと、検証のしやすさ。  
理由: 遅さと不安定さが最も大きい多段の SSH では、経路の全ホストへの接続の回数が効きます。それを減らせるのは A だけです。B は導入元が Windows の場合に使えず、`backscratcher ssh` (保存したパスワード) の経路との組み合わせの検証も要ります。A は CI で ssh の起動の回数を数えて確かめられます。

### Q-007 BL-017 構造化データの照会の文法

**Status**: 解決済み

**Question**

構造化データの照会のツールで、抽出の条件をどの文法で書く形にしますか。

**Context**

- **現状**: JSON や YAML の一部だけを取り出す手段は、`fs_read` で全体を読むか、`search_grep` で行を拾うかです。64 KiB の出力の上限があり、大きなファイルは何度も読み直す必要があります。
- **依存の量**: 下の増分は、最小のプログラムに加えて `-s -w` で作った Linux の amd64 のバイナリの差です。本体の既存のコードと共有する部分があるため、本体での増分はこれより小さくなる見込みです。今の本体は約 14.7 MB です。

| 依存 | 用途 | 増分 | ライセンス |
| --- | --- | --- | --- |
| `github.com/itchyny/gojq` v0.12.21 | jq の文法 (Go の実装) | 約 2.5 MB | MIT |
| `go.yaml.in/yaml/v3` v3.0.6 | YAML の読み込み | 約 0.75 MB | MIT と Apache-2.0 |

Table: 構造化データの照会の依存の候補

- **各案の振る舞い**:

```text
案 A: jq の文法 (gojq) で照会する 1 つのツール (fs グループ、読み取り専用)
  data_query { "path": "/etc/app/config.yaml", "query": ".spec.containers[] | {name, image}", "format": "auto" }
    → format: yaml、results: [{ "name": "web", "image": "nginx:1.27" }, ...]、truncated
  対応形式: JSON、JSONL (行ごとの値の列)、YAML (複数文書)、CSV・TSV (見出し行をキーにした配列)、INI (節をキーにした対象)
  format の省略時は拡張子と内容から判定する
  jq の環境変数の参照 ($ENV、env) とファイルの入力 (input、inputs) は使えなくし、時間と出力の上限で打ち切る

案 B: 独自の簡易な文法 (追加の依存はなし)
  data_query { "path": "...", "select": "spec.containers[*]", "where": [["name", "==", "web"]], "fields": ["name", "image"] }
  パス (ドット区切り、[n]、[*])、条件 (== != < > <= >= contains matches)、投影だけを持つ

案 C: A と同じだが、YAML に対応しない (go.yaml.in/yaml/v3 を加えない)
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) jq の文法 (gojq) で照会する `data_query` を加え、JSON・JSONL・YAML・CSV・TSV・INI に対応する
- ➖ B: 独自の簡易な文法にする (追加の依存なし)
- ➖ C: jq の文法にし、YAML には対応しない
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 08:13:28 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。jq の文法 (gojq) で照会する `data_query` を加え、6 つの形式に対応する方針を `LADR-008` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: AI エージェントが書き慣れた文法であること、表現力、調査での価値。  
理由: jq の文法は AI エージェントも利用者もよく知っており、独自の文法 (B) の説明と学習が要りません。集約・並べ替え・件数などもそのまま書けます。YAML は Kubernetes のマニフェストや多くのアプリの設定の形式で、C では主な用途を外します。gojq は環境変数とファイルの入力を既定で使えなくでき、時間で打ち切る手段を持ちます。

### Q-008 BL-018 SQLite の照会

**Status**: 解決済み

**Question**

接続先の SQLite のデータベースを読み取り専用で調べるツールを、どの形にしますか。

**Context**

- **現状**: SQLite のファイルを調べるには、`transfer_pull` で手元へ取り出してから、別の道具で開く必要があります。接続先に `sqlite3` のコマンドがあるとは限りません。本体は `CGO_ENABLED=0` で作っており、C の SQLite は使えません。
- **ドライバーの候補**: 下の増分は Q-007 と同じ測り方です。どちらも `mode=ro` での読み取りを確認しました。

| ドライバー | 方式 | 増分 | ライセンス | SQLite の版 |
| --- | --- | --- | --- | --- |
| `modernc.org/sqlite` v1.64.0 | C のソースを Go へ変換 | 約 4.9 MB | BSD-3-Clause | 3.54.1 |
| `github.com/ncruces/go-sqlite3` v0.39.0 | Wasm を Go へ変換 | 約 6.5 MB | MIT | 3.55.0 |

Table: SQLite のドライバーの候補

- **読み取り専用の保証**: ファイルを `mode=ro` で開き、`PRAGMA query_only` を有効にします。`ATTACH` (別のファイルを開く) と拡張の読み込みは拒否し、`--allow-path` の検査を迂回させません。
- **各案の振る舞い**:

```text
案 A: modernc.org/sqlite を使う 1 つのツール (fs グループ、読み取り専用)
  sqlite_query { "path": "/var/lib/app/state.db" }
    → tables: [{ name, type (table / view / index), sql, row_count }]
  sqlite_query { "path": "...", "sql": "SELECT id, status FROM jobs WHERE status = ?", "params": ["failed"], "limit": 100 }
    → columns、rows、truncated
  WAL のファイルがある場合も、書き込まずに読める形で開く

案 B: A と同じツールで、github.com/ncruces/go-sqlite3 を使う

案 C: 接続先の sqlite3 のコマンドを内部で起動する (依存は加えない。コマンドがない接続先では使えない)

案 D: 本案件では実装せず、transfer_pull で取り出す手順をドキュメントに書く
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `modernc.org/sqlite` を使う `sqlite_query` を加える
- ➖ B: `github.com/ncruces/go-sqlite3` を使う `sqlite_query` を加える
- ➖ C: 接続先の `sqlite3` のコマンドを使う
- ➖ D: 実装せず、取り出す手順をドキュメントに書く
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 08:13:28 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。`modernc.org/sqlite` を使う `sqlite_query` を加える方針を `LADR-009` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 追加の量、利用の実績、接続先の環境に依らないこと。  
理由: `modernc.org/sqlite` は増分が小さく、`CGO_ENABLED=0` の Go のプログラムで広く使われています。C は多くのサーバーに `sqlite3` のコマンドがなく、使える場面が限られます。本体は約 14.7 MB から 20 MB 弱に増える見込みです。増分を避けたい場合は D を選べます。
