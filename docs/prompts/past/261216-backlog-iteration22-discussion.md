<!--
生成元: agree-before-implement スキル
文書種別: 検討用 Markdown (discussion)
最終更新日時: 2026-12-16 08:55:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261216-backlog-iteration22-overview.md`
下流文書: `261216-backlog-iteration22-lightadr.md`、`261216-backlog-iteration22-design.md`、`261216-backlog-iteration22-backlog.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。最新版を読み直し、上流の `overview.md` がある場合はその `← **CURRENT**` から、なければ未回答・未解決の Q から再開します。
-->

# 261216 残課題対策 22 検討

ファイル名: `261216-backlog-iteration22-discussion.md`

## 明確化のための確認項目

### Q-001 本案件の対象範囲

**Status**: 解決済み

**Question**

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の未着手課題のうち、本案件 (`261216-backlog-iteration22`) で対処する範囲をどれにしますか。複数の群を選んだ場合は、群ごとのフェーズに分けて 1 案件で進めます。

**Context**

- **経緯と背景**: 先行案件 `261216-backlog-iteration21` (導入スクリプトの改善と構造化データの照会の 5 課題) は実装中です。本案件はその後に続く案件として、計画を並行して進めます。未着手は優先度「中」7 件と「低」15 件です。影響するコードと検証手段がまとまる群は次のとおりです。

| 群 | 課題 | 主な影響対象 | 検証手段 |
| --- | --- | --- | --- |
| 接続の継続と証跡 | `BL-010` Linux・macOS の SSH のパスワードの OS キーリング保存 (今は権限で守った平文のファイル)、`BL-011` クライアント側 (`bridge`・`session`) の監査ログ、`BL-013` SSH 切断時の任意の自動再接続とセッション設定の再適用 | `internal/sshpass/`・`bridge/`・`session/`・`audit/`・`forward/`・`clientproxy/` | 単体テスト・CI (`ssh-e2e` で切断を起こせる)。キーリングは CI での確認が難しく、実機 (GNOME Keyring、macOS のキーチェーン) での確認が望ましい |
| クライアントの使い勝手 | `BL-036` `fs_copy`・`log_query`・`job_read` の進捗通知、`BL-037` 名前付きの接続先のプロファイル (設定ファイル)、`BL-038` 登録コマンドの生成 (`--args-b64`) | `internal/tools/`、`cmd/backscratcher/`、`internal/config/`、`.agents/skills/backscratcher-connect/` | 単体テスト・CI |
| VS Code の画面の通知の確認 | `BL-063` (接続先の agent host を 1.134.0 に固定すれば試験できる見込み) | 文書 (`docs/ja/vscode-remote-ssh.md`、`docs/en/`) の検証済みの範囲 | 実機 (WSLg の Linux 版 VS Code)。画面の確認にユーザーの操作が要る |
| CI の改善 | `BL-058` `internal/term` の Windows の単体テスト、`BL-059` テストのカバレッジ、`BL-060` Python スクリプトの静的検査、`BL-061` 上流のツールの版の固定 | `.github/workflows/`、`internal/term/` | CI |
| MCP の機能 | `BL-050` Prompts による調査の手順、`BL-051` Resource Templates、`BL-052` Completions、`BL-053` Logging | `internal/server/` | 単体テスト・CI。クライアントごとの対応の差がある |
| CLI の改善 | `BL-055` `call` の出力の整形、`BL-056` スキーマの取得のキャッシュ、`BL-057` シェルの補完 | `internal/cli/`、`cmd/backscratcher/` | 単体テスト・CI |

Table: 本案件の候補課題

- **その他の課題**: 優先度「中」の `BL-016` (remote-dns の `LD_PRELOAD` が効かない環境) と、優先度「低」の `BL-049` (複数ホストの横断)、`BL-054` (バイナリの更新)、`BL-062` (ファイルの分割) は、上の群に入れていません。G で指定できます。
- **先行案件との重なり**: `BL-038` は `.agents/skills/backscratcher-connect/` を変え、先行案件のフェーズ 1 と同じ場所です。本案件の実装は先行案件のマージ後に始めるため、衝突はありません。
- **影響**: 選んだ範囲で、最終仕様、委譲する作業、検証手段が決まります。

**Answer**

選択方式: 複数選択 (選んだ群をフェーズに分けて進める。順序は補足に記載。記載がなければ表の順)

- ✅ A: (推奨) 接続の継続と証跡の 3 件 (`BL-010`、`BL-011`、`BL-013`)
- ✅ B: (推奨) クライアントの使い勝手の 3 件 (`BL-036`、`BL-037`、`BL-038`)
- ➖ C: VS Code の画面の通知の確認 (`BL-063`)
- ➖ D: CI の改善の 4 件 (`BL-058`〜`BL-061`)
- ➖ E: MCP の機能の 4 件 (`BL-050`〜`BL-053`)
- ➖ F: CLI の改善の 3 件 (`BL-055`〜`BL-057`)
- ➖ G: その他 (補足に対象課題を記載)
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 08:31:23 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

複数選択で A (推奨) と B (推奨) が選択されており、補足はありません。順序の記載がないため表の順とし、フェーズ 1 を接続の継続と証跡 (`BL-010`、`BL-011`、`BL-013`)、フェーズ 2 をクライアントの使い勝手 (`BL-036`、`BL-037`、`BL-038`) として `LADR-002` へ反映しました。各課題の振る舞いは版 2 の確認項目 (Q-004〜Q-008) で決めます。

**Recommendation**

推奨: A と B (フェーズ 1 を A、フェーズ 2 を B)  
優先した基準: 残る優先度「中」の解消、利用者の運用での価値、CI での検証のしやすさ、2 フェーズの並行。  
理由: A と B は残る優先度「中」7 件のうち 6 件です。A は SSH の切断でセッションの状態 (環境の設定、ポート転送、プロキシの規則) が失われる問題と、手元に証跡が残らない問題を含み、長い調査の作業の安定に効きます。再接続と監査ログは CI の SSH のテストで確かめられます。B は長い操作の進捗と、長いコマンドラインの保守と登録の手間を減らします。A は `bridge`・`session` などの接続の部分、B はツールと CLI の設定の部分が中心で、並行できます。ただし `BL-037` (プロファイル) と `BL-013` (再接続) はどちらも `bridge` の起動の引数を扱うため、版 2 の確認項目で境界を決めます。`BL-010` のキーリングは、CI で確かめられない環境を「未検証」と記載します。

### Q-002 推進体制と委譲方針

**Status**: 解決済み

**Question**

本案件の推進体制と作業の委譲方針をどうしますか。

**Context**

- **経緯と背景**: 先行案件 `261216-backlog-iteration21` は [LADR-003](261216-backlog-iteration21-lightadr.md#ladr-003-推進体制と委譲順序および事前承認) のとおり、本セッション (Claude Code) が推進・管理・レビュー・git 操作を担い、作業を `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲しました (`grok` は除外)。Fable による調査が必要な作業は `claude` を選び、委譲先の安全性オプション解除と git 操作を事前承認としました。
- **前案件の実績**: `261215-backlog-iteration20` では、`kiro-cli` (`auto`) が 2 つのフェーズ (7 課題) を 2 つの worktree で並行して担い、本セッションのレビューで CI で飛ばされていたテストと macOS での失敗を直しました。先行案件 `261216-backlog-iteration21` も同じ体制で実装中です。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 前案件と同じ (推進・レビュー・git 操作は本セッション、委譲順序 `kiro-cli` → `claude`、Fable は `claude --model fable`、安全性オプション解除と git 操作は事前承認)
- ➖ B: 前案件と同じで、利用上限や委譲順序だけを変える (補足に記載)
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 08:31:23 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。先行案件と同じ推進体制・委譲順序・事前承認を `LADR-003` へ反映しました。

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
- **本案件での注意点**: 推奨案の `BL-013` (再接続) は、CI の SSH のテストで sshd を止めて再開する形で確かめます。`BL-010` (キーリング) は、CI のランナーに Secret Service (D-Bus) やログインのキーチェーンがないため、CI で確認できない環境を「未検証」と記載します。キーリングのために外部のモジュールを加える場合は、`govulncheck` の通過とライセンスの確認を受入条件に含めます。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 前案件と同じ (単体テスト、ローカル `make check`、CI 全 14 ジョブ、日英ドキュメントと埋め込みヘルプの一致)。CI で確認できない環境の項目は「未検証」と記載する。完了後に GitHub Release を発行する (最終判断は第 3 ゲート)
- ➖ B: A と同じ検証で、GitHub Release は発行しない
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 08:31:23 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。先行案件と同じ受入条件と、完了後のリリースを `LADR-004` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 実績ある受入条件の継続。  
理由: 前案件と同じ条件で品質を確かめられ、利用者へ配布する版が残ります。リリースの最終判断は第 3 ゲートで行えます。

### Q-004 BL-010 SSH のパスワードの保存先

**Status**: 解決済み

**Question**

Linux と macOS で、`backscratcher ssh-pass` が保存する SSH のパスワードを、どこに保存する形にしますか。

**Context**

- **現状**: Windows は DPAPI (利用者ごとの暗号化) で保存します。Linux と macOS は、利用者だけが読める権限のファイルに平文で保存します ([protect_other.go](../../../internal/sshpass/protect_other.go))。同じ利用者の権限で動くプログラムや、バックアップからは読めます。
- **OS のキーリング**: macOS はキーチェーン (`security` のコマンド)、Linux のデスクトップは Secret Service (GNOME Keyring、KWallet。D-Bus の API。`secret-tool` のコマンドもある) です。Linux のサーバーや WSL では Secret Service がないことが多くあります。
- **パスワードの受け渡し**: `security add-generic-password -w PASSWORD` はパスワードをコマンドラインに載せ、`ps` で見えます。`security -i` (標準入力から命令を読む) と `secret-tool store` (標準入力からパスワードを読む) は載せません。
- **各案の振る舞い**:

```text
案 A: OS 付属のコマンドを使う (追加の依存なし)
  macOS: security -i に標準入力で命令を渡してキーチェーンへ保存・取得
  Linux: secret-tool (libsecret-tools) で Secret Service へ保存・取得
  使えない場合 (コマンドがない、Secret Service が応答しない) は今の権限で守ったファイルに保存し、
  保存のときに「平文のファイルに保存した」と標準エラーに出す
  ssh-pass list・remove は両方の保存先を見る

案 B: Go のモジュールで D-Bus の Secret Service を直接呼ぶ (Linux)。macOS は A と同じ
  secret-tool がなくても使えるが、外部のモジュール (D-Bus の実装) が増える

案 C: 実装せず、ドキュメントで SSH の鍵の認証を勧める
```

**Answer**

選択方式: 単一選択

- ➖ A: (推奨) OS 付属のコマンド (macOS `security`、Linux `secret-tool`) を使い、使えない場合は今のファイルに保存して警告する
- ➖ B: Linux は Go のモジュールで D-Bus を直接呼ぶ
- ➖ C: 実装せず、SSH の鍵の認証を勧める
- ✅ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: 現状のままでの一定のセキュリティは担保されている。このままの運用でよい。

回答者: Tetsuo Honda  
回答日時: 2026-12-16 08:43:43 JST (ファイルへの記入。対話で「記入済」と通知)

**Assessment**

単一選択で D (その他) が選択されており、補足は「現状のままでの一定のセキュリティは担保されている。このままの運用でよい。」です。`BL-010` は実装せず、今の保存 (Windows は DPAPI、Linux と macOS は利用者だけが読める権限のファイル) のまま運用する決定として `LADR-005` へ反映しました。対策元残課題一覧の `BL-010` は「対応不要」とします。

**Recommendation**

推奨: A  
優先した基準: 追加の依存のなさ、パスワードをコマンドラインに載せないこと、キーリングのない環境で今と同じく使えること。  
理由: macOS ではキーチェーンが常にあり、平文の保存をなくせます。Linux のデスクトップでは `secret-tool` が多くの配布物で入れられます。B は Linux のデスクトップだけのために依存を加えます。キーリングのないサーバーや WSL では今と同じ動作になり、そのことを利用者に知らせます。

### Q-005 BL-011 クライアント側の監査ログ

**Status**: 解決済み

**Question**

`bridge` と `session` が手元で行う操作の記録 (監査ログ) を、どの範囲と既定で残しますか。

**Context**

- **現状**: 接続先の `backscratcher --mcp` は、ツールの呼び出しを既定で操作ログ (JSON Lines、日ごとの切り替え、5 日の保持) に記録します ([運用ガイド](../../ja/operations.md#操作ログの管理))。手元の `bridge`・`session` には記録がありません。手元で処理する操作 (`transfer_push`・`transfer_pull`、ポートの転送、プロキシの規則の更新、remote-dns、接続の開始と終了、確認の答え) は、接続先の記録に残らないか、接続先の権限で書き換えられる場所にだけ残ります。
- **各案の振る舞い**:

```text
案 A: 手元で処理する操作だけを、接続先と同じ形式と保持の規則で既定で記録する
  保存先: Linux ~/.local/state/backscratcher/bridge-audit.log、macOS ~/Library/Logs/backscratcher/bridge-audit.log、
          Windows %LOCALAPPDATA%\backscratcher\bridge-audit.log (--log-file で変更、--no-log で無効)
  記録: 時刻、セッションの名前、接続先 (COMMAND の要約)、操作、引数 (秘密の値は伏せる)、結果、所要時間
  中継するだけのツールの呼び出しは記録しない (接続先が記録する)

案 B: A と同じ内容だが、既定では記録しない (--log-file を指定した場合だけ)

案 C: A に加えて、中継するすべてのツールの呼び出しも記録する (接続先の記録と二重になる)
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 手元で処理する操作だけを、接続先と同じ形式と保持の規則で、既定で記録する
- ➖ B: A と同じ内容で、既定では記録しない
- ➖ C: 中継するすべてのツールの呼び出しも記録する
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 08:43:43 JST (ファイルへの記入。対話で「記入済」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。手元で処理する操作だけを接続先と同じ形式と保持の規則で既定で記録する方針を `LADR-006` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 接続先と同じ考え方 (既定で記録)、記録の重複のなさ、証跡が接続先から隔てられていること。  
理由: 接続先は既定で記録するため、手元も既定で記録すると、両方を合わせて操作の全体が残ります。中継するだけの呼び出しは接続先に残るため、C は記録が二重になり、手元の記録が大きくなります。B では、証跡が要る場面で有効にし忘れることがあります。

### Q-006 BL-013 SSH の切断時の再接続

**Status**: 解決済み

**Question**

SSH の接続が切れた場合の `bridge` と `session` の振る舞いを、どの形にしますか。

**Context**

- **現状**: 接続先との接続が切れると、`bridge` と `session` は終了コード 4 で終わります。`env_init` の環境、ポートの転送、プロキシの規則、remote-dns の設定は失われ、MCP のクライアントはサーバーの再起動が要ります。接続先で動いていたジョブ (`exec_start` など) は、接続先のプロセスの終了とともに終わります。
- **再適用できる状態**: 手元にある設定 (ポートの転送の待ち受け、プロキシの規則、remote-dns) と、`env_init` の取得した環境 (接続先へ再び送る) です。接続先で動いていたジョブは戻りません。
- **各案の振る舞い**:

```text
案 A: --reconnect を指定した場合だけ、自動で再接続して状態を再適用する
  COMMAND (ssh ...) を待ち時間を延ばしながら起動し直す (1 秒から 30 秒まで倍に。--reconnect-timeout、既定 5 分)
  再接続の間のツールの呼び出しは、待たずに「再接続中」のエラーを返す
  再接続の後、env_init の環境、プロキシの規則、ポートの転送 (接続先で待ち受けるもの)、remote-dns を再適用する
  失われたジョブは、job_list などで「接続の切断で終了」と分かるようにする
  再接続の開始・成功・失敗をログ (と BL-011 の監査ログ) に記録する。時間切れで今と同じく終了コード 4

案 B: 既定で A の再接続をする (--no-reconnect で無効)

案 C: 再接続はするが、状態は再適用しない (利用者がツールで設定し直す)
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `--reconnect` を指定した場合だけ、自動で再接続して状態を再適用する
- ➖ B: 既定で再接続する
- ➖ C: 再接続するが、状態は再適用しない
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 08:43:43 JST (ファイルへの記入。対話で「記入済」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。`--reconnect` を指定した場合だけ再接続して状態を再適用する方針を `LADR-007` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 既存の利用者の振る舞いを変えないこと、MFA などで再接続が失敗し続ける環境への配慮、状態の一貫性。  
理由: 再接続は、パスワードや MFA の入力を伴う経路では成功しないことがあり、既定で有効にすると (B)、切断の報告が最大 5 分遅れます。状態を再適用しない C では、切断の前と後でツールの前提 (環境やプロキシ) が黙って変わります。A は、明示した利用者に、切断の前と同じ状態を戻します。

### Q-007 BL-037 接続先のプロファイル

**Status**: 解決済み

**Question**

接続先の経路と起動のオプションを名前を付けて保存する仕組みを、どの形にしますか。

**Context**

- **現状**: `bridge` と `session start` には、経路 (`ssh -T ... target /path/backscratcher --mcp`)、手元のオプション (`--permit-proxy`、`--permit-forward-*`、`--remote-dns` など)、接続先のオプション (`--allow-path`、`--allow-command` など) を毎回すべて書きます。MCP のクライアントの登録にも同じ長いコマンドが入ります。
- **BL-013 との関係**: プロファイルには `--reconnect` (Q-006) も書けるようにします。
- **各案の振る舞い**:

```text
案 A: プロファイルごとに 1 つの JSON のファイル (手元の設定のディレクトリ)
  Linux ~/.config/backscratcher/profiles/NAME.json、macOS ~/Library/Application Support/backscratcher/profiles/、
  Windows %APPDATA%\backscratcher\profiles\
  { "command": ["ssh", "-T", "hop1", "ssh", "-T", "target", "/tmp/backscratcher-1000/backscratcher", "--mcp"],
    "bridge": ["--permit-proxy", "--reconnect"], "target": ["--allow-path", "/srv/app"] }
  backscratcher bridge --profile NAME、backscratcher session start --profile NAME
  コマンドラインのオプションはプロファイルの後に加わる (同じ単一の値のオプションはコマンドラインが優先)
  backscratcher profile list / show NAME (表示だけ。作成と編集はファイルで行う)
  target のオプションは --args-b64 で接続先へ渡す

案 B: A と同じだが、すべてのプロファイルを 1 つのファイル (profiles.json) に書く

案 C: A に加えて、profile add・remove のコマンドで作成と削除をする
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) プロファイルごとに 1 つの JSON のファイル、`--profile NAME`、`profile list`・`show`
- ➖ B: すべてのプロファイルを 1 つのファイルに書く
- ➖ C: A に加えて、作成と削除のコマンドを持つ
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 08:43:43 JST (ファイルへの記入。対話で「記入済」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。プロファイルごとの JSON のファイル、`--profile NAME`、`profile list`・`show` の方針を `LADR-008` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 共有と複製のしやすさ、壊れた場合の影響の小ささ、実装の小ささ。  
理由: 1 つのファイルが 1 つの接続先なので、複製や共有、削除がファイルの操作で済みます。1 つのファイルの書き損じが、ほかの接続先に影響しません。作成のコマンド (C) は、経路とオプションをコマンドラインで書くことになり、ファイルを直接書くより手間が減りません。

### Q-008 BL-038 登録コマンドの生成

**Status**: 解決済み

**Question**

コーディング エージェントへの登録コマンドを組み立てる仕組みを、どの形にしますか。

**Context**

- **現状**: `backscratcher-connect` スキルは、登録コマンドと設定の例 (Claude Code の `claude mcp add`、`.vscode/mcp.json` など) を AI エージェントが手で組み立てて利用者に示します ([SKILL.md](../../../.agents/skills/backscratcher-connect/SKILL.md))。空白や引用符を含む接続先のオプションは `backscratcher args encode` で `--args-b64` に変えますが、登録コマンドへの埋め込みは手作業です。エージェントごとに書き方 (コマンド、JSON、TOML) が違います。
- **各案の振る舞い**:

```text
案 A: backscratcher register サブコマンドが、登録のコマンドや設定を表示する (実行はしない)
  backscratcher register --agent claude|codex|copilot|vscode|agy --name backscratcher-target [--bridge-opts ...] -- ssh -T ... --mcp
  backscratcher register --agent vscode --name backscratcher-target --profile NAME
    → --profile の場合は「bridge --profile NAME」を登録するだけの短い形
  接続先のオプションのうち、空白や引用符などを含むものは --args-b64 にする
  表示の形はエージェントごと (シェルのコマンド、JSON の断片、TOML の断片)。手元の OS のシェルに合わせて引用する

案 B: スキルのスクリプト (register.sh) で組み立てる (POSIX のシェル)

案 C: 実装せず、SKILL.md の例を増やす
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `backscratcher register` サブコマンドで表示する (`--profile` にも対応)
- ➖ B: スキルのスクリプトで組み立てる
- ➖ C: 実装せず、`SKILL.md` の例を増やす
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-16 08:43:43 JST (ファイルへの記入。対話で「記入済」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。`backscratcher register` サブコマンドで表示する方針を `LADR-009` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 引用の正しさ、手元の OS (Windows を含む) に依らないこと、プロファイル (Q-007) との一体性。  
理由: 本体のサブコマンドは、`args encode` と同じ実装で引用でき、POSIX のシェルのない Windows の手元でも使えます。プロファイルを使えば、登録は `bridge --profile NAME` だけの短い形になり、長いコマンドの保守が要りません。スクリプト (B) は Windows の手元で動かず、引用の規則を別に持つことになります。
