<!--
生成元: agree-before-implement スキル
文書種別: 検討用 Markdown (discussion)
最終更新日時: 2026-12-16 17:29:31 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261216-backlog-iteration25-overview.md`
下流文書: `261216-backlog-iteration25-lightadr.md`、`261216-backlog-iteration25-design.md` (未作成)、`261216-backlog-iteration25-backlog.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。最新版を読み直し、上流の `overview.md` がある場合はその `← **CURRENT**` から、なければ未回答・未解決の Q から再開します。
-->

# 261216 残課題対策 25 検討

ファイル名: `261216-backlog-iteration25-discussion.md`

## 明確化のための確認項目

本案件の対象は、ユーザーの指示 (「作業内容としてユーザーが介在しなくていいものは全部処置したい」) により、未着手課題のうち画面の操作が要る `BL-063` を除く 5 課題 (`BL-049`〜`BL-053`) に決めました ([LADR-002](261216-backlog-iteration25-lightadr.md#ladr-002-本案件の対象範囲とフェーズ))。回答の往復を減らすため、推進体制、検証範囲と、各課題の振る舞いの確認項目を 1 回にまとめています。

### Q-001 推進体制と委譲方針

**Status**: 解決済み

**Question**

本案件の推進体制と作業の委譲方針をどうしますか。

**Context**

- **経緯と背景**: 先行案件 `261216-backlog-iteration22`〜`261216-backlog-iteration24` は、本セッション (Claude Code) が推進・管理・レビュー・git 操作を担い、作業を `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲し、安全性オプションの解除と git 操作 (ブランチ作成、コミット、push、PR 作成、確認後の `main` マージ) を事前承認として進めました。
- **前案件の実績**: `261216-backlog-iteration24` では、`kiro-cli` (`auto`) が 2 つのフェーズ (5 課題) を並行して担いました。本セッションのレビューと CI のログの確認で、`-race` の遅いビルドで補完の候補がすべて捨てられる時間の上限の誤りを見つけて直しました。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 前案件と同じ (推進・レビュー・git 操作は本セッション、委譲順序 `kiro-cli` → `claude`、Fable は `claude --model fable`、安全性オプション解除と git 操作は事前承認)
- ➖ B: 前案件と同じで、利用上限や委譲順序だけを変える (補足に記載)
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-16 17:27 (ファイルへの記入。対話で「書いた」と通知)

**Assessment**

推奨の A が選ばれ、矛盾や不明点はありません。[LADR-003](261216-backlog-iteration25-lightadr.md#ladr-003-推進体制と委譲順序および事前承認) に反映しました。

**Recommendation**

推奨: A  
優先した基準: 実績ある運用の継続。  
理由: 前案件の体制で、並行の委譲を含めて全 PR を CI 全 14 ジョブ通過で完遂しています。各エージェントの利用残量が変わっている場合は、B を選んで補足に記載してください (推奨案は利用残量を把握していません)。

### Q-002 検証範囲とリリース方針

**Status**: 解決済み

**Question**

本案件の受入条件 (検証範囲) とリリース方針をどうしますか。

**Context**

- **経緯と背景**: 前案件は、追加した単体テストの通過、ローカルの `make check`、PR 上の CI 全 14 ジョブの通過、日英ドキュメントと埋め込みヘルプの一致を受入条件とし、CI で確認できない項目はドキュメントに「未検証」と記載して、完了後に GitHub Release を発行しました。
- **本案件での注意点**: MCP の Prompts、Resource Templates、Completions、Logging は、クライアントごとに対応の差があります。CI では Go の MCP クライアントで確かめ、各クライアント (Claude Code、VS Code など) での表示と操作は「未検証」と記載します。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 前案件と同じ (単体テスト、ローカル `make check`、CI 全 14 ジョブ、日英ドキュメントと埋め込みヘルプの一致)。CI で確認できない環境の項目は「未検証」と記載する。完了後に GitHub Release を発行する (最終判断は第 3 ゲート)
- ➖ B: A と同じ検証で、GitHub Release は発行しない
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-16 17:27 (ファイルへの記入。対話で「書いた」と通知)

**Assessment**

推奨の A が選ばれ、矛盾や不明点はありません。[LADR-004](261216-backlog-iteration25-lightadr.md#ladr-004-検証範囲とリリース方針) に反映しました。

**Recommendation**

推奨: A  
優先した基準: 実績ある受入条件の継続。  
理由: 前案件と同じ条件で品質を確かめられ、利用者へ配布する版が残ります。リリースの最終判断は第 3 ゲートで行えます。

### Q-003 BL-050 調査の手順 (Prompts) の範囲

**Status**: 解決済み

**Question**

MCP の Prompts として、どの調査の手順を提供しますか。

**Context**

- **現状**: 接続先の `backscratcher --mcp` は Prompts を公開していません。ツールの使い方は `help_get` のトピックと、Resources (`backscratcher://help/...`、`bridge` が中継) で提供しています。
- **各案の振る舞い**:

```text
案 A: 課題の 4 つ (CPU の高負荷、ディスクの逼迫、ネットワークの疎通の切り分け、サービスの起動の失敗) を
      Prompts として登録する。引数 (サービスの名前、宛先のホストなど) を取り、使うツールの手順を返す。
      有効なツール (--tools、--read-only) で使えない手順は登録しない。bridge は prompts/list と
      prompts/get を中継する
案 B: A に加えて、ログのエラーの調査とメモリーの逼迫の 2 つ
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 課題の 4 つの手順
- ➖ B: A に加えて、ログのエラーとメモリーの逼迫
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-16 17:27 (ファイルへの記入。対話で「書いた」と通知)

**Assessment**

推奨の A が選ばれ、矛盾や不明点はありません。[LADR-005](261216-backlog-iteration25-lightadr.md#ladr-005-bl-050-調査の手順-prompts) に反映しました。

**Recommendation**

推奨: A  
優先した基準: 課題で挙げた範囲、保守の手間。  
理由: 手順の本文はツールの名前と引数に依存するため、ツールが変わるたびに保守が要ります。まず課題の 4 つで始め、使われ方を見て増やすのが安全です。

### Q-004 BL-051 Resource Templates の範囲

**Status**: 解決済み

**Question**

どの Resource Templates を提供しますか。

**Context**

- **現状**: ヘルプのトピックは、固定の Resources (`backscratcher://help/TOPIC`) としてすでに一覧に出ています。接続先のファイルを MCP の Resources として読む手段はありません。
- **各案の振る舞い**:

```text
案 A: backscratcher://file/{path} を加える。fs_read と同じ処理 (ポリシー、パスの検査、大きさの上限、伏せ字、
      操作ログ) で読み、テキストは text、それ以外は blob で返す。ヘルプは今の固定の Resources のまま
案 B: A に加えて、backscratcher://log/{name} (log_query の既定の範囲の読み取り)
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `backscratcher://file/{path}` だけ
- ➖ B: A に加えて、ログの読み取りのテンプレート
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-16 17:27 (ファイルへの記入。対話で「書いた」と通知)

**Assessment**

推奨の A が選ばれ、矛盾や不明点はありません。[LADR-006](261216-backlog-iteration25-lightadr.md#ladr-006-bl-051-resource-templates) に反映しました。

**Recommendation**

推奨: A  
優先した基準: 既存の処理の再利用、安全の検査の一貫。  
理由: ファイルの読み取りは `fs_read` の処理をそのまま使えるため、ポリシーと伏せ字と記録の検査が一致します。ログはフィルターや範囲の引数が多く、URI のテンプレートに合いません。

### Q-005 BL-052 Completions の範囲

**Status**: 解決済み

**Question**

MCP の Completions (`completion/complete`) で、どの候補を出しますか。

**Context**

- **現状**: Completions はありません。MCP の Completions は、Prompts の引数と Resource Templates の変数の候補を出す仕組みで、ツールの引数には使いません。
- **各案の振る舞い**:

```text
案 A: backscratcher://file/{path} の path にディレクトリーの中身 (ポリシーで読めるものだけ、上限 100 件) を、
      Prompts の引数のうち値が決まっているもの (候補の一覧) を出す
案 B: A に加えて、サービスの名前の引数に、接続先のサービスの一覧 (systemd のユニット、Windows のサービス) を出す
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) ファイルのパスと、値の決まった引数
- ➖ B: A に加えて、サービスの名前
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-16 17:27 (ファイルへの記入。対話で「書いた」と通知)

**Assessment**

推奨の A が選ばれ、矛盾や不明点はありません。[LADR-007](261216-backlog-iteration25-lightadr.md#ladr-007-bl-052-completions) に反映しました。

**Recommendation**

推奨: A  
優先した基準: 応答の速さ、OS の差の少なさ。  
理由: サービスの一覧は、OS ごとにコマンドを動かす必要があり、補完のたびに時間がかかります。サービスの名前は、Prompts の本文で一覧のツール (`svc_list` など) を最初に使う手順にすれば足ります。

### Q-006 BL-053 Logging の通知の範囲

**Status**: 解決済み

**Question**

接続先から MCP の Logging (`notifications/message`) で、どの事象を通知しますか。

**Context**

- **現状**: 接続先は Logging の通知を送っていません (`bridge` は接続先の通知をクライアントへ中継し、再接続の警告は自分で送ります)。MCP では、クライアントが `logging/setLevel` で水準を指定するまで、サーバーは通知を送りません (使っている SDK もこの動作)。
- **各案の振る舞い**:

```text
案 A: 警告と診断の事象 (ポリシーによる拒否、上限への到達、伏せ字の適用、remote-dns の不調、ジョブの異常な終了) を、
      warning と info の水準で、伏せ字を適用して通知する
案 B: A に加えて、すべてのツールの呼び出しを debug の水準で通知する
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 警告と診断の事象
- ➖ B: A に加えて、すべての呼び出しを debug で
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-16 17:27 (ファイルへの記入。対話で「書いた」と通知)

**Assessment**

推奨の A が選ばれ、矛盾や不明点はありません。[LADR-008](261216-backlog-iteration25-lightadr.md#ladr-008-bl-053-logging-の通知) に反映しました。

**Recommendation**

推奨: A  
優先した基準: エージェントのコンテキストの節約、記録の重複のなさ。  
理由: すべての呼び出しは操作ログに残るため、B は通知が多くなり、クライアントがそれを会話に含めるとコンテキストを消費します。A は、エージェントが次の行動を決めるのに役立つ事象に絞ります。

### Q-007 BL-049 複数ホストの横断の形

**Status**: 解決済み

**Question**

複数の接続先へ同じ読み取りのツールを実行して集める仕組みを、どの形にしますか。

**Context**

- **現状**: 1 つの `bridge` と 1 つのセッションは、1 つの接続先に固定されています。接続先ごとの起動方法は、プロファイル (`profiles/NAME.json`、先行案件の `BL-037`) で名前を付けられます。
- **各案の振る舞い**:

```text
案 A: backscratcher call --session A --session B ... TOOL KEY=VALUE のように、call に複数のセッションを
      指定できるようにし、並列に呼んで {"A": 結果, "B": 結果} の JSON で出す。読み取りのツール
      (annotations の readOnlyHint が真) だけを許す。セッションは利用者が先に開始しておく
案 B: backscratcher fanout --profile A --profile B -- TOOL KEY=VALUE で、プロファイルから接続を開き、呼び出し、
      閉じる (セッションを要しない)
案 C: MCP のツール (bridge の multi_call など) としてエージェントから使えるようにする
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `call` に複数の `--session`
- ➖ B: プロファイルから接続を開く `fanout`
- ➖ C: MCP のツールとして提供
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-16 17:27 (ファイルへの記入。対話で「書いた」と通知)

**Assessment**

推奨の A が選ばれ、矛盾や不明点はありません。[LADR-009](261216-backlog-iteration25-lightadr.md#ladr-009-bl-049-複数ホストの横断) に反映しました。

**Recommendation**

推奨: A  
優先した基準: 既存の仕組み (セッション、`call` の引数の検査、BL-056 のツールの一覧の保持) の再利用、安全。  
理由: A は `call` の引数の変換と検査をそのまま使い、接続の管理はセッションに任せられます。B は呼び出しのたびに接続を開くため遅く、パスワードの入力が要る経路で止まります。C は 1 つの `bridge` が複数の接続先を持つ設計になり、変更が大きくなります。読み取りのツールだけに限ることで、複数の接続先を一度に変える誤操作を防ぎます。
