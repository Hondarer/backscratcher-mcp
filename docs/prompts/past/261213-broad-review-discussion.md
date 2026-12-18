<!--
生成元: agree-before-implement スキル
文書種別: 検討用 Markdown (discussion)
最終更新日時: 2026-12-13 22:50:30 JST
最終更新エージェント: agy / セッション ID: eb5ba952-090c-469b-a339-0174750f8c8b
稼働 OS: Linux (WSL)
上流文書: `261213-broad-review-overview.md` (削除あり)
下流文書: `261213-broad-review-lightadr.md`、`261213-broad-review-design.md`、`261213-broad-review-backlog.md` (未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。最新版を読み直し、上流の `overview.md` がある場合はその `← **CURRENT**` から、なければ未回答・未解決の Q から再開します。
-->

# 261213 広範レビューと改善 検討

ファイル名: `261213-broad-review-discussion.md`

## 明確化のための確認項目

### Q-001 今回案件で対処する対象範囲

**Status**

解決済み

**Question**

参考資料 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md)) で挙げた P0・P1・P2 の改善項目のうち、本案件 (`261213-broad-review`) でどこまでを実装・変更の対象とし、残りを残課題一覧 (`backlog.md`) として整理しますか。

**Context**

- **経緯と背景**: 広範レビューでは、①P0 (最優先のセキュリティ抜け穴と明確なバグ)、②P1 (一般的な調査ツール要件の拡充・監査ログ・転送性能)、③P2 (接続レジリエンス・運用体験・スキル/文書乖離・保守性) の計 3 階層にわたる多数の論点が抽出されました。すべてを 1 案件で一気に実装すると変更範囲が過大になり、設計議論・テスト・レビューの負荷が跳ね上がります。
- **根拠資料**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#推奨改善ロードマップ-優先度別)
- **各案の具体例**:

```text
案 A (推奨): 本案件では P0 (セキュリティ修正・明確なバグ修正) + 軽微な文書/スキル乖離修正を実装対象とし、
             P1・P2 は Q-008〜Q-013 の議論で採否と方針を合意したうえで backlog.md に優先度付きで起票する。
案 B:        本案件で P0 と、Q-008〜Q-011 で合意した P1 の一部または全部まで実装し、P2 は backlog.md へ送る。
案 C:        本案件では全項目の採否・方針整理と backlog.md の確定のみを行い、コード・文書変更は別案件に分ける。
```

**Answer**

選択方式: 単一選択

- ➖ A: (推奨) P0 (および軽微な乖離修正) を本案件で実装し、P1・P2 は合意方針とともに `backlog.md` へ整理する
- ✅ B: P0 に加えて P1 の合意項目も本案件で実装し、P2 を `backlog.md` へ整理する
- ➖ C: 本案件は全項目の議論・採否確定と `backlog.md` 作成に留め、実装は後続案件に分ける
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:33:37 JST

**Assessment**

B (P0 に加えて P1 の合意項目も本案件で実装し、P2 を `backlog.md` へ整理する) が選ばれました。対象範囲の基準は確定しました ([LADR-002](261213-broad-review-lightadr.md#ladr-002-本案件の対象範囲と-p2-項目の扱い))。P1 項目を本案件で実装することになったため、実装に必要な詳細仕様・境界 (Q-005 の P1 部分、Q-009 の新規ツール設計、Q-003/Q-004/Q-010/Q-011 の細部、実施分割・体制) を版 2 の Q-015〜Q-021 で明確化します。

**Recommendation**

推奨: A  
優先した基準: リスク低減の即時性とレビュー・検証粒度の適正化を優先しました。  
理由: P0 のポリシー回避・伏せ字漏れ・明確なバグは早期に修正して安全性を確保する価値が高く、変更範囲も局所的で検証しやすい一方、P1 の新規ツール追加や転送方式見直しは個別の設計議論と段階的な検証が適しているためです。

**Related**

- [261213-broad-review-advisory.md](261213-broad-review-advisory.md#推奨改善ロードマップ-優先度別)

### Q-002 末尾スラッシュ不整合による削除回避の対処

**Status**

解決済み

**Question**

Unix 環境で `CheckWriteEntry` と `fs_remove` の末尾 `/` 解釈が食い違うことによる `--allow-path` および `protectedPath` の回避問題について、どのように対処しますか。

**Context**

- **経緯と背景**: [policy.go](../../../internal/policy/policy.go#L280-L296) の `CheckWriteEntry` は `filepath.Abs` で末尾 `/` を落として `os.Lstat` するため、`/allowed/link -> /outside` に対して `/allowed/link/` を渡すとリンク自体の操作として許可されます。しかし [fsops.go](../../../internal/tools/fsops.go#L221-L234) は未正規化の `in.Path` をそのまま `os.Lstat`・`removeTree` に渡すため、POSIX の仕様でリンク先が追従され、`recursive: true` で許可外ディレクトリや `/`・`$HOME` 配下を再帰削除できてしまいます。
- **根拠資料**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#ポリシー強制の抜け穴とバイパス)、[policy.go](../../../internal/policy/policy.go#L280-L296)、[fsops.go](../../../internal/tools/fsops.go#L221-L234)
- **各案の具体例**:

```text
案 A (推奨): CheckWriteEntry 対象 (fs_remove / fs_move / fs_copy 宛先 / fs_symlink / save_to) で
             検査済み・正規化済みパス (末尾区切り除去、またはリンクに対する末尾区切り拒否) を一貫使用し、
             fs_remove がシンボリックリンクを追従しないよう修正する。テストも追加する。
案 B:        fs_remove のみ absPath(in.Path) を使うよう局所修正し、CheckWriteEntry や他ツールは変更しない。
案 C:        コードは変更せず、仕様・制限として運用ガイドに注意書きを追加するのみ (仕様容認)。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `CheckWriteEntry` とエントリ操作系ハンドラー全体で末尾パス区切りの扱いを一貫化・修正する
- ➖ B: `fs_remove` のみ正規化パスを使うよう局所修正する
- ➖ C: 仕様容認とし、文書に制限を追記するのみとする
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:33:37 JST

**Assessment**

A (推奨案) が選ばれました。`CheckWriteEntry` およびエントリ操作系ハンドラー全体で末尾パス区切りの扱いを一貫化し、`fs_remove` がシンボリック リンクを追従しないよう修正します ([LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針))。残懸念はありません。

**Recommendation**

推奨: A  
優先した基準: セキュリティ境界の一貫性と再発防止を優先しました。  
理由: 末尾 `/` の不整合は `fs_remove` だけでなく `net_request_http` の `save_to` 等のエントリ操作全般に波及する構造的な問題であり、共通の正規化・拒否ルールで塞ぐ方が横展開の抜け漏れを防げるためです。

**Related**

- [Q-001](#q-001-今回案件で対処する対象範囲)

### Q-003 コマンド制限と環境変数上書きの対処

**Status**

解決済み

**Question**

`--allow-command` 有効時に `exec_run` / `job_start` の `env` 引数で `PATH` や `LD_PRELOAD` 等を上書きして別バイナリ・任意コードを実行できる問題について、どのように対処しますか。

**Context**

- **経緯と背景**: [policy.go](../../../internal/policy/policy.go#L391-L406) はベース名指定 (`argv: ["git"]`) をグロブ一致のみで許可する一方、[proc.go](../../../internal/proc/proc.go#L92-L115) は `in.Env` をマージした後の環境変数で `lookupPath` を実行します。また `in.Env` は `--unset-env` (`EnvFilter`) の後にマージされるため、書込可能ディレクトリに偽の許可名バイナリを置いて `env: {"PATH": "..."}` や `LD_PRELOAD` を渡すと `--allow-command` を回避できます。
- **根拠資料**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#ポリシー強制の抜け穴とバイパス)、[policy.go](../../../internal/policy/policy.go#L391-L406)、[proc.go](../../../internal/proc/proc.go#L92-L115)
- **各案の具体例**:

```text
案 A (推奨): --allow-command 有効時は in.Env による PATH / PATHEXT / LD_PRELOAD / LD_LIBRARY_PATH /
             DYLD_* 等の実行解決に影響する環境変数上書きを禁止し、さらに lookupPath 後の実バイナリを
             ホスト本来の PATH 解決結果と os.SameFile で照合する。
             (セッション環境 env_init との整合性も整理し、運用ガイドへ明記する)
案 B:        実行バイナリパスの os.SameFile 照合 (PATH 上書き防止) のみ実装し、LD_PRELOAD 等の制御は
             --unset-env 運用に委ねる。
案 C:        コードは変更せず、運用ガイドに env 引数経由の制限回避に関する注意書きを追加するのみ。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `--allow-command` 有効時に `in.Env` による危険変数上書き禁止と解決済みパスの `os.SameFile` 照合を行う
- ➖ B: `PATH` 上書き防止 (`os.SameFile` 照合) のみ実装し、他の環境変数は現状維持とする
- ➖ C: 仕様容認とし、運用ガイドに注意書きを追記するのみとする
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:33:37 JST

**Assessment**

A (推奨案) が選ばれました ([LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針))。基本方針は確定しましたが、既存のセッション環境 (`--init-command` / `env_init`) による意図的な `PATH` 変更との境界条件を [Q-019](#q-019-コマンド制限とセッション環境の-path-照合基準) で確認します。

**Recommendation**

推奨: A  
優先した基準: `--allow-command` ポリシーの実効性確保を優先しました。  
理由: `PATH` だけでなく `LD_PRELOAD` 等も上書きできる状態では、`isPathProgram` による防御意図が容易に破られるためです。ただし `env_init` で意図的に `PATH` を変えるユース ケースとの兼ね合いは仕様として明確に切り分けます。

**Related**

- [Q-001](#q-001-今回案件で対処する対象範囲)

### Q-004 伏せ字検査バイパスとエラー文漏れの対処

**Status**

解決済み

**Question**

`bridge` / `session` 経由で `fs_read(content_encoding="base64")` の `--redact` 検査と出力上限が無効化される問題、およびツール エラー (`err.Error()`) に `--redact` が適用されない問題について、どのように対処しますか。

**Context**

- **経緯と背景**:
    1. [files.go](../../../internal/tools/files.go#L317-L322)・[files.go](../../../internal/tools/files.go#L611-L627) の `fromBridge(req)` は `ClientInfo.Name == "backscratcher-bridge"` のみを見ているため、`bridge` / `session` 経由の通常エージェント呼び出しでも `screen = false` となり、`--redact` 検査と `MaxOutputBytes` 制限が完全にスキップされます (直接接続でもクライアント名偽装で回避可能)。
    2. [tools.go](../../../internal/tools/tools.go#L246-L254) はエラー時に `d.Proxy.Mask` のみ適用し `d.Policy.RedactString` を呼ばないため、`net_request_http` の `save_to` 非 2xx エラー本文やコマンド エラー出力に機密がそのまま返ります。
    3. `net_request_http` / `net_exchange` / `reg_read` の Base64 出力にも事前スクリーニングがありません。
- **根拠資料**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#ポリシー強制の抜け穴とバイパス)、[files.go](../../../internal/tools/files.go#L317-L322)、[tools.go](../../../internal/tools/tools.go#L246-L254)
- **各案の具体例**:

```text
案 A (推奨): 1) bridge の内部転送 (transfer_pull/push) とエージェント中継呼び出しを区別し、
                エージェント経由の fs_read(base64) には常に screen=true と出力上限を強制する。
             2) tools.go のエラー返却経路に d.Policy.RedactString を適用する。
             3) net_request_http / net_exchange / reg_read の Base64 出力にも事前スクリーニングを追加する。
案 B:        上記 1) と 2) のみ修正し、3) の他ツール Base64 スクリーニングは残課題とする。
案 C:        コードは変更せず、運用ガイドに --redact の限界として追記するのみ。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `fromBridge` 経路分離、エラー文への `RedactString` 適用、他ツール Base64 事前検査のすべてを修正する
- ➖ B: `fromBridge` 経路分離とエラー文への `RedactString` 適用のみ修正し、他ツール Base64 は残課題とする
- ➖ C: 仕様容認とし、文書に制限を追記するのみとする
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:33:37 JST

**Assessment**

A (推奨案) が選ばれました ([LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針))。Q-011 の A (`transfer_pull` への `redactOutput` 干渉解消) とも整合します。`bridge` 内部転送とエージェント中継を分離する具体的なプロトコル方式と旧版ターゲットとの互換性を [Q-018](#q-018-内部ファイル転送とエージェント中継の分離方式) で確認します。

**Recommendation**

推奨: A  
優先した基準: `--redact` ポリシーの抜け漏れ解消を優先しました。  
理由: `bridge` は標準推奨構成であり、その標準構成で `fs_read(base64)` の伏せ字が無効化されている状態と、エラー本文が伏せ字を素通りする状態は、利用者の期待する防御水準と大きく乖離しているためです。

**Related**

- [Q-001](#q-001-今回案件で対処する対象範囲)
- [Q-011](#q-011-ファイル転送性能と伏せ字干渉の対処)

### Q-005 ネットワーク制御と SSRF 対策の対処範囲

**Status**

解決済み

**Question**

ネットワーク制御に関して指摘された ①`HostRules.DenyControl` の IPv6 ゾーン ID による fail-open、②`MatchUnix` のシンボリック リンク未解決、③`forward` / `clientproxy` における CIDR・DNS Rebinding およびデフォルト SSRF 保護 (プライベート・ループバック・IMDS IP 拒否) の不在、④`remotedns` のホスト制限不在について、どの範囲まで対処しますか。

**Context**

- **経緯と背景**:
    - [hosts.go](../../../internal/policy/hosts.go#L242-L259) の `DenyControl` は `net.ParseIP` を使うため `fe80::1%eth0` 等で `ip == nil` となり許可側へ倒れます (`SplitHostPort` 失敗時も同様)。
    - [hosts.go](../../../internal/policy/hosts.go#L278-L287) の `MatchUnix` はリンク解決を行わないため許可パターン配下のリンクから許可外ソケットへ接続可能です。
    - [forward/bridge.go](../../../internal/forward/bridge.go#L497-L500) は bridge 側 DNS で CIDR 判定した後に未解決ホスト名をターゲットへ送るため、ターゲット側の名前解決結果が異なる場合に CIDR 拒否を迂回されます。また `clientproxy` / `forward` / `--allow-host` にプライベート/IMDS IP の既定拒否オプションや `remotedns` の許可リストがありません。
- **根拠資料**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#ポリシー強制の抜け穴とバイパス)、[hosts.go](../../../internal/policy/hosts.go#L242-L287)
- **各案の具体例**:

```text
案 A (推奨): 明確な抜け穴である ① IPv6 ゾーン ID (netip.ParseAddr + fail-closed) と
             ② MatchUnix のリンク解決を先行修正 (P0) し、
             ③ SSRF 保護オプション・forward のターゲット側 CIDR 連携と ④ remotedns 許可リストは
             設計を伴う拡張として P1/backlog で扱う。
案 B:        ①〜④ のすべてを本案件 (または同一フェーズ) で一括設計・実装する。
案 C:        ① の IPv6 ゾーン ID fail-open のみ修正し、②〜④ は現状維持とする。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) IPv6 ゾーン ID (fail-closed 化) と `MatchUnix` のリンク解決を先行修正し、SSRF 保護・`forward` 連携・`remotedns` 制限は P1 として別途設計する
- ➖ B: ①〜④ のすべてを一括で設計・実装対象とする
- ➖ C: IPv6 ゾーン ID の fail-open 修正のみ行い、他は現状維持とする
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:33:37 JST

**Assessment**

A (推奨案) が選ばれました ([LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針))。P0 部分 (IPv6 ゾーン ID の `netip.ParseAddr` + fail-closed 化、`MatchUnix` のリンク解決) は確定しました。Q-001 で B (P1 も本案件で実装) が選ばれたため、P1 部分の SSRF 保護・`forward` CIDR 連携・`remotedns` 制限を本案件に含めるかおよびその既定動作・オプション仕様を [Q-015](#q-015-ssrf-保護と-forward-および-remotedns-制限の扱い) で確認します。

**Recommendation**

推奨: A  
優先した基準: 既存ポリシー仕様に反する明確な不具合の即時修正と、新規オプション設計の分離を優先しました。  
理由: ①と②は既存の `--deny-host` / `unix:` 規則を直接破る不具合であり既存互換性を損なわずに直せますが、③と④は新しい CLI オプションや既定挙動の変更を含むため独立して設計合意する方が安全なためです。

**Related**

- [Q-001](#q-001-今回案件で対処する対象範囲)

### Q-006 認証情報管理の強化方針

**Status**

解決済み

**Question**

認証情報管理に関して指摘された ①`routeproxy` の `--password-file` が `ownerdir.OpenTrusted` を使用している点、②`askpass` FIFO へ 3 回分一括書込している点、③`sshpass` の Linux/macOS 平文保存と親プロセス未検証、および ④`--confirm` トークンのリプレイ・`approve` 欠落時 fail-open について、どの範囲まで対処しますか。

**Context**

- **経緯と背景**:
    - [passwordfile.go](../../../internal/routeproxy/passwordfile.go#L20) は `OpenTrusted` (`0644` 等の他ユーザー読み取りを許容) を使っています。`OpenPrivate` (`0600` 限定) に変えると既存の緩い権限のファイルは拒否されるようになります。
    - [askpass_unix.go](../../../internal/askpass/askpass_unix.go#L45-L55) は FIFO に 3 回分のパスワードを事前投入するため、成功後も 2〜3 個が実行中ずっと滞留します。
    - [policy.go](../../../internal/tools/policy.go#L80-L94) の `--confirm` はノンスなし HMAC かつ `approve` 欠落時に fail-open です。
    - [protect_other.go](../../../internal/sshpass/protect_other.go#L6)・[askpass.go](../../../internal/sshpass/askpass.go#L146-L184) の OS キーリング連携は CGO なし単一バイナリ方針との設計判断を要します。
- **根拠資料**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#認証情報管理の強化ポイント)、[passwordfile.go](../../../internal/routeproxy/passwordfile.go#L19-L24)、[askpass_unix.go](../../../internal/askpass/askpass_unix.go#L45-L55)
- **各案の具体例**:

```text
案 A (推奨): ① routeproxy の OpenPrivate 化 (エラー時に権限修正方法を案内)、
             ② askpass FIFO の 1 回ずつオンデマンド供給化、
             ④ --confirm のワンタイム化 + approve 欠落時 fail-closed 化を先行修正し、
             ③ sshpass の OS キーリング対応・親プロセス検証は P2/backlog で検討する。
案 B:        ① と ④ のみ先行修正し、② (askpass FIFO) と ③ (sshpass) は残課題とする。
案 C:        ①〜④ すべてを本案件で一括対応する。
案 D:        既存ファイルの互換性優先で ① は警告のみとし、④ のみ修正する。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `routeproxy` の `OpenPrivate` 化、`askpass` オンデマンド供給、`--confirm` 厳格化を先行修正し、`sshpass` 強化は P2 へ送る
- ➖ B: `routeproxy` の `OpenPrivate` 化と `--confirm` 厳格化のみ先行修正し、`askpass` と `sshpass` は残課題とする
- ➖ C: ①〜④ すべてを一括で対応する
- ➖ D: `routeproxy` は互換性優先で現状維持 (または警告のみ) とし、`--confirm` のみ修正する
- ➖ E: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:33:37 JST

**Assessment**

A (推奨案) が選ばれました ([LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針))。`routeproxy` の `OpenPrivate` 化、`askpass` のオンデマンド供給化、`--confirm` のワンタイム化・fail-closed 化を本案件で実装し、`sshpass` の OS キーリング対応・親プロセス検証は `261213-broad-review-backlog.md` (BL-001) へ記録します。残懸念はありません。

**Recommendation**

推奨: A  
優先した基準: `CGO_ENABLED=0` の設計規約との整合性と、実リスクに対する改修コスト対効果を優先しました。  
理由: `routeproxy`・`askpass`・`--confirm` は標準ライブラリのみで安全に修正できる一方、`sshpass` の OS キーリング連携は Linux (Secret Service / D-Bus) や macOS Keychain との連携方式を別途検討する必要があるためです。

**Related**

- [Q-001](#q-001-今回案件で対処する対象範囲)

### Q-007 既知バグ群とツール注釈欠落の対処

**Status**

解決済み

**Question**

レビューで確認された明確なバグ・不整合 6 件について、どのように対処しますか。

**Context**

- **経緯と背景**: 以下の 6 件は仕様上の意図と実装が明確に食い違っている箇所です。
    1. `log_query` の `timeout_sec`: [admin.go](../../../internal/tools/admin.go#L306) で `in.TimeoutSec` を設定しても、内部コマンド実行 ([admin_host.go](../../../internal/tools/admin_host.go#L21-L23)、[admin_windows.go](../../../internal/tools/admin_windows.go#L316-L320)) が `DefaultTimeout` (60s) 固定で打ち切られる。
    2. `cmdline.parseInterleaved`: [cmdline.go](../../../internal/cmdline/cmdline.go#L158-L174) で `flag.FlagSet.Parse` が `--` を消費するため、`--` 以降の 2 つ目以降のハイフン始まり引数がフラグと誤認される。
    3. `job_read` の `until`: [exec.go](../../../internal/tools/exec.go#L401-L403) で `wait_sec` 省略時に `until` がエラーにもならず黙って無視される。
    4. `fs_read` の `sha256` 二重読込レース: [files.go](../../../internal/tools/files.go#L327-L333) で本文読取後にファイルを再読込してハッシュ計算しており、同時更新時に本文とハッシュが不整合になり得る。
    5. `uninstall.sh` の Windows ディレクトリ削除: [uninstall.sh](../../../.agents/skills/backscratcher-connect/scripts/uninstall.sh#L123-L136) で削除失敗が握り潰され終了コード 0 になる。
    6. Bridge ツールの `Annotations` 欠落: [forward.go](../../../internal/bridge/forward.go#L40-L46) の `forward_open` / `forward_close` で `Annotations` が `nil`、他の bridge 状態ツールでも `OpenWorldHint` が未設定。
- **根拠資料**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#確認された明確なバグと意図しない挙動)
- **各案の具体例**:

```text
案 A (推奨): 上記 1〜6 の全件を回帰テスト付きで修正する。
案 B:        1〜5 の動作バグのみ修正し、6 (MCP Annotations) は後回しにする。
案 C:        対象を個別に選定する (下の欄に採用・見送り対象を記載)。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 1〜6 の全件を回帰テスト付きで修正する
- ➖ B: 1〜5 の動作バグのみ修正し、6 (`Annotations`) は残課題とする
- ➖ C: 個別に採否を分ける (下の欄に具体内容を記載)
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:33:37 JST

**Assessment**

A (推奨案) が選ばれました。指摘した 6 件のバグ・不整合すべてを本案件で回帰テスト付きで修正します ([LADR-004](261213-broad-review-lightadr.md#ladr-004-既知バグとスキル文書乖離およびテスト補強))。残懸念はありません。

**Recommendation**

推奨: A  
優先した基準: 修正コストの低さと信頼性・MCP 準拠性の向上を優先しました。  
理由: いずれも原因と修正方針が明確で変更規模が小さく、単体テストで確実に回帰防止できるため、まとめて解消する方が効率的です。

**Related**

- [Q-001](#q-001-今回案件で対処する対象範囲)

### Q-008 既存調査ツールの情報拡充と上限統一

**Status**

解決済み

**Question**

既存調査ツールの改善案 (①`sys_get_info` のメモリ・loadavg・uptime・OS distro・時刻追加、②`proc_list` の CPU 時間・スレッド数・ソート追加、③`disk_list` の inode・ro/rw 追加と `df` 準拠率、④`fs_read` の行単位末尾読み `tail_lines`、⑤`fs_edit` の unified diff 出力、⑥全一覧ツールの `--max-output` 統一、⑦`search_grep` の行長指定・並列化・トークン削減) を採用しますか。

**Context**

- **経緯と背景**: `proc_list` ([processes_linux.go](../../../internal/tools/processes_linux.go#L29-L37)、[processes_windows.go](../../../internal/tools/processes_windows.go#L73-L76)) や `disk_list` ([admin_linux.go](../../../internal/tools/admin_linux.go#L460-L481)) は OS からすでに取得済みの有用フィールドを破棄しています。また `--read-only` 環境では `exec_run` が使えないため、既存ツールから得られる基礎メトリクスや `tail -n`・`diff` の充実が調査効率に直結します。一覧系ツール間の `--max-output` 未適用不統一も、出力肥大化によるエージェントのコンテキスト圧迫原因になります。
- **根拠資料**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#既存ツールの欠落と出力設計の改善)
- **各案の具体例**:

```text
案 A (推奨): ①〜⑦ のすべてを P1 改善項目として採用する (後方互換を保つフィールド追加・任意引数追加を原則とする)。
案 B:        変更負荷の小さい ①②③④⑥ (基礎情報追加・tail_lines・上限統一) のみ採用し、
             ⑤ (fs_edit diff) と ⑦ (search_grep 構造変更) は見送る。
案 C:        既存ツールの出力スキーマ変更は極力避け、上限統一 (⑥) のみ採用する。
案 D:        いずれも不要 (見送り)。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) ①〜⑦ のすべてを後方互換の拡張として採用する
- ➖ B: ①②③④⑥ に絞って採用し、⑤・⑦ は見送る
- ➖ C: ⑥ (`--max-output` 上限統一) のみ採用する
- ➖ D: すべて見送る
- ➖ E: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:33:37 JST

**Assessment**

A (推奨案) が選ばれました。①〜⑦ すべてを後方互換を保つ拡張として本案件 (Q-001=B) で実装します ([LADR-005](261213-broad-review-lightadr.md#ladr-005-調査ツールの拡充と上限統一))。残懸念はありません。

**Recommendation**

推奨: A  
優先した基準: `--read-only` 環境での調査実用性とエージェントのトークン効率を優先しました。  
理由: 既存スキーマへ任意フィールド・任意引数を追加する形であれば後方互換性を維持でき、特に OS からすでに取得済みの情報露出と `tail_lines`・`--max-output` 統一は費用対効果が非常に高いためです。

**Related**

- [Q-001](#q-001-今回案件で対処する対象範囲)
- [Q-009](#q-009-読み取り専用向け新規調査ツールの採否)

### Q-009 読み取り専用向け新規調査ツールの採否

**Status**

解決済み

**Question**

世間一般の調査ツール要件とのギャップとして挙げた新規ツール・機能群のうち、`backscratcher-mcp` として導入を検討したい項目をすべて選んでください。

**Context**

- **経緯と背景**: 現在 48 ツールを提供していますが、`--read-only` / `--tools -exec` 運用では平文・圧縮ログ ファイル、アクティブ TCP 接続、ファイル差分、アーカイブ、構造化データの調査手段がありません。一方でツール数を無制限に増やすと MCP の `tools/list` スキーマが肥大化し、エージェントのツール選択精度やトークン消費に影響します。既存ツールの拡張で吸収するか新規ツールを設けるかの設計方針を決める前段として、採用したい機能領域を確認します。
- **根拠資料**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)
- **各案の具体例**:

```text
A (推奨): 平文ログ・圧縮ローテーションログ (.gz 等) の検索・tail 対応 (log_query 拡張または専用ツール)
B (推奨): アクティブネットワーク接続一覧 (ss -tanp 相当) およびルーティング・DNS 設定取得
C (推奨): 2 ファイル比較・unified diff 生成 (fs_diff)
D:        アーカイブ (.tar.gz / .zip / .gz) の展開なし一覧・閲覧・検索
E:        構造化データ (JSON / JSONL / YAML / SQLite) のクエリ・パス抽出
F:        プロセス深掘り (オープン FD 一覧・CWD・cgroup 等、lsof 相当)
G:        読み取り系バッチ取得 / MCP Prompts による障害調査プレイブック
H:        新規ツールは追加しない (既存ツールの拡張または exec_run 運用とする)
```

**Answer**

選択方式: 複数選択

- ✅ A: (推奨) 平文ログ・圧縮ローテーション ログ (`.gz` 等) の検索・tail 対応
- ✅ B: (推奨) アクティブ接続一覧 (`ss` 相当)・ルーティング・DNS 設定確認
- ✅ C: (推奨) ファイル差分比較 (`fs_diff`)
- ✅ D: アーカイブ (`.tar.gz` / `.zip` / `.gz`) の閲覧・検索
- ➖ E: 構造化データ (JSON / JSONL / YAML / SQLite) のクエリ・抽出
- ✅ F: プロセス詳細・オープン FD 一覧 (`lsof` 相当)
- ➖ G: 読み取り系バッチ取得および MCP `Prompts` (調査プレイブック)
- ➖ H: 新規ツール・機能は追加しない
- ➖ I: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:33:37 JST

**Assessment**

A・B・C・D・F の 5 領域が選ばれ、E (構造化データ) と G (読み取りバッチ・MCP `Prompts`) は不採用となりました ([LADR-005](261213-broad-review-lightadr.md#ladr-005-調査ツールの拡充と上限統一))。E・G は見送りとして記録します。Q-001=B により A・B・C・D・F を本案件で実装するため、ツール構成・圧縮形式・OS 対応範囲の具体仕様を [Q-016](#q-016-ログおよびアーカイブと差分ツールの-api-構成と対応形式) と [Q-017](#q-017-ネットワーク診断およびプロセス深掘りツールの-api-構成と-os-範囲) で確認します。

**Recommendation**

推奨: A、B、C  
優先した基準: 障害調査の初動での利用頻度と、ツール数肥大化の抑制バランスを優先しました。  
理由: ログ調査 (特に `.gz` ローテーション ログ)、アクティブ接続 (`ESTABLISHED` / `TIME_WAIT` / `CLOSE_WAIT`)、設定ファイル差分比較は本番障害調査のほぼ毎回で必要となり、`--read-only` 下で代替が利かないためです。D〜G は有用ですがツール数・依存サイズ増の観点で必要性を個別に選ぶのが適切です。

**Related**

- [Q-001](#q-001-今回案件で対処する対象範囲)
- [Q-008](#q-008-既存調査ツールの情報拡充と上限統一)

### Q-010 監査ログ強化の採用範囲

**Status**

解決済み

**Question**

監査ログ (`internal/audit/`) に関して指摘された改善点 (①`session_id` / `pid` / `SSH_CONNECTION` 等の相関情報追加、②`exit_code` / HTTP `status` 等の結果要約追加、③`RegWriteInput` / `NetCheckInput` / URL クエリ / 追加ヘッダーのマスク漏れ修正と `--redact` 連動、④サイズ上限ローテーションと Windows ACL 保護、⑤クライアント側 `bridge` / `session` での構造化監査ログ) について、どこまで採用しますか。

**Context**

- **経緯と背景**: 現行の監査ログ ([audit.go](../../../internal/audit/audit.go#L79-L133)) は複数セッションが同一ファイルに追記されてもセッション識別子が付かず、`exec_run` が非 0 終了しても `is_error: false` となるため失敗コマンドを識別できません。また `reg_write` の書き込み値や `net_check` の URL 認証情報が平文で記録される漏れがあり、1 日あたりのサイズ上限や Windows ACL 保護もありません。
- **根拠資料**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#監査ログ-internalaudit-の実用性ギャップ)、[audit.go](../../../internal/audit/audit.go#L79-L133)
- **各案の具体例**:

```text
案 A (推奨): ターゲット側監査ログの ①〜④ を採用し、⑤ (クライアント側監査ログ) は別設計 (P2/backlog) とする。
案 B:        ①〜⑤ すべて (クライアント側監査ログ含む) を採用する。
案 C:        セキュリティ直結の ③ (マスク漏れ修正 + --redact 連動) のみ採用し、スキーマ・ローテーションは現状維持。
案 D:        すべて見送る。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) ターゲット側監査ログの ①〜④ を採用し、⑤ (クライアント側監査ログ) は P2 として別途設計する
- ➖ B: ①〜⑤ すべて (クライアント側監査ログ含む) を採用する
- ➖ C: ③ (マスク漏れ修正と `--redact` 連動) のみ採用する
- ➖ D: すべて見送る
- ➖ E: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:33:37 JST

**Assessment**

A (推奨案) が選ばれました ([LADR-006](261213-broad-review-lightadr.md#ladr-006-監査ログおよびファイル転送の改善方針))。①〜④ を本案件で実装し、⑤ (クライアント側監査ログ) は `261213-broad-review-backlog.md` (BL-002) へ記録します。④のサイズ上限の既定値・オプション化および書き込み失敗時の挙動を [Q-020](#q-020-監査ログのサイズ上限と書き込み失敗時の挙動) で確認します。

**Recommendation**

推奨: A  
優先した基準: 既存の運用監視・フォレンジック実用性の底上げと、設計規模の適正化を優先しました。  
理由: ①〜④ は既存 `internal/audit` の自然な拡張として一貫して実装でき、特にマスク漏れ修正と `session_id` / `exit_code` 追加は実運用の監査品質を大きく高めます。⑤は出力先・オプション設計が独立するため切り出すのが明快です。

**Related**

- [Q-001](#q-001-今回案件で対処する対象範囲)
- [Q-004](#q-004-伏せ字検査バイパスとエラー文漏れの対処)

### Q-011 ファイル転送性能と伏せ字干渉の対処

**Status**

解決済み

**Question**

`transfer_push` / `transfer_pull` に関して指摘された ①`--permit-proxy` 併用時に全 1.33 MiB Base64 チャンクへ `redactOutput` が走り負荷・破損リスクを生む問題、②`fs_manifest` に `exclude` が伝わらず `node_modules` や `.git` まで全量 SHA-256 計算する問題、③1 ファイル内 Stop-and-Wait およびチャンク毎の Open/Close・二重 JSON 変換のボトルネックについて、どのように対処しますか。

**Context**

- **経緯と背景**:
    - [server.go](../../../internal/server/server.go#L44) で `--permit-proxy` が `pol.AddSecret` を呼ぶため、プロキシ有効環境では常に `d.Policy.Redacting() == true` となり、[tools.go](../../../internal/tools/tools.go#L248-L250) が `transfer_pull` の全 Base64 チャンク文字列を走査します。
    - [transfer.go](../../../internal/bridge/transfer.go#L1113) は `exclude_dirs: []` で `fs_manifest` を呼ぶため、`exclude` 指定時でもターゲット側で不要ディレクトリの全ファイル ハッシュを計算します。
    - 単一ファイル転送は 1 MiB 毎の RTT 律速であり、チャネル有効時はさらに 32 KiB 単位の `part` 分割と二重 JSON エスケープが発生します。
- **根拠資料**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)、[transfer.go](../../../internal/bridge/transfer.go#L696-L721)、[transfer.go](../../../internal/bridge/transfer.go#L1110-L1120)
- **各案の具体例**:

```text
案 A (推奨): ① (内部転送チャンクへの誤った redactOutput 適用解消。Q-004 の経路分離と整合させる) と
             ② (fs_manifest への exclude 伝達) を優先実施し、
             ③ (専用ストリーム化・パイプライン転送化) はプロトコル設計を伴うため次段 (backlog) とする。
案 B:        ①〜③ すべて (専用バイナリストリーム転送またはパイプライン化含む) を採用する。
案 C:        ① (redactOutput 干渉解消) のみ実施し、②・③ は見送る。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) ① (`redactOutput` 干渉解消) と ② (`fs_manifest` の `exclude` 伝達) を優先採用し、③ (転送方式の抜本改修) は別設計とする
- ➖ B: ①〜③ すべてを採用する
- ➖ C: ① のみ採用し、②・③ は見送る
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:33:37 JST

**Assessment**

A (推奨案) が選ばれました ([LADR-006](261213-broad-review-lightadr.md#ladr-006-監査ログおよびファイル転送の改善方針))。①と②を本案件で実装し、③ (専用バイナリ ストリーム化・パイプライン転送) は `261213-broad-review-backlog.md` (BL-003) へ記録します。①の具体的な分離方式は Q-004 とあわせて [Q-018](#q-018-内部ファイル転送とエージェント中継の分離方式) で確認します。

**Recommendation**

推奨: A  
優先した基準: 実運用でのデータ破損リスク回避と、小さい変更量での大きな性能改善を優先しました。  
理由: ①は破損バグ予防かつ Q-004 の経路分離と同時に綺麗に対処でき、②は `fs_manifest` 引数拡張だけで大規模リポジトリ転送のボトルネックを大きく改善できるためです。

**Related**

- [Q-001](#q-001-今回案件で対処する対象範囲)
- [Q-004](#q-004-伏せ字検査バイパスとエラー文漏れの対処)

### Q-012 接続信頼性と運用体験の優先テーマ

**Status**

解決済み

**Question**

信頼性・運用体験 (DX)・リソース管理に関して指摘された改善テーマのうち、優先的に取り組むべき (または残課題として明確に保持したい) 項目をすべて選んでください。

**Context**

- **経緯と背景**: 広範レビューでは機能追加以外に、日常的な運用・長時間調査・多段 SSH 環境での安定性を左右する複数の課題が挙がっています。これらは設計規模がそれぞれ異なるため、今後のロードマップや `backlog.md` での優先付けの基準を確認します。
- **根拠資料**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)、[261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)
- **各案の具体例**:

```text
A (推奨): 接続キープアライブ (無通信ハーフオープン検知) と任意自動再接続
B (推奨): 名前付きターゲット・プロファイル設定ファイル管理と登録コマンドビルダー
C (推奨): リソース保護 (同時実行・アクティブジョブ上限、Job.Write タイムアウト詰まり解消、job_read イベント駆動化)
D (推奨): デプロイ改善 (deploy.sh の永続パス優先オプション、SSH 往復削減、Windows 空白ユーザー名パス対応)
E (推奨): Windows --remote-dns-configure 異常終了時の NRPT 残留リスク対策と clientproxy のタイムアウト/DNS ストリーム予約枠改善
F:        session start の $BACKSCRATCHER_SESSION 統一・ソケット長制約緩和・CLI 出力整形 (--pretty/--raw) とシェル補完
G:        いずれも当面は対応しない (見送り)
```

**Answer**

選択方式: 複数選択

- ✅ A: (推奨) 接続キープ アライブと任意自動再接続
- ✅ B: (推奨) 名前付きターゲット・プロファイル設定ファイル管理
- ✅ C: (推奨) リソース保護 (`exec`/`job` 同時実行上限、`Job.Write` / `job_read` 改善)
- ✅ D: (推奨) デプロイ改善 (永続パス優先・SSH 往復削減・Windows 空白パス対応)
- ✅ E: (推奨) Windows NRPT 残留対策および `clientproxy` タイムアウト・DNS ストリーム予約枠
- ➖ F: CLI / `session` 使い勝手改善 (`$BACKSCRATCHER_SESSION` 統一・出力整形・補完)
- ➖ G: 当面は対応しない
- ➖ H: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:33:37 JST

**Assessment**

A・B・C・D・E (推奨案と一致) が選ばれ、F (CLI / `session` 使い勝手改善) は不選択となりました ([LADR-002](261213-broad-review-lightadr.md#ladr-002-本案件の対象範囲と-p2-項目の扱い))。Q-001=B に従い、A〜E は P2 課題として `261213-broad-review-backlog.md` (BL-004〜BL-008) に記録します。残懸念はありません。

**Recommendation**

推奨: A、B、C、D、E  
優先した基準: 本番・閉鎖環境での障害リスク低減 (Windows DNS 不能・無制限ジョブ・`/tmp` 消失) と複数サーバー運用の実用性を優先しました。  
理由: 特に C・E は障害誘発リスクに直結し、A・B・D は日常的に複数ホストへ接続する調査ツールとしての継続利用ハードルを大きく下げるためです。

**Related**

- [Q-001](#q-001-今回案件で対処する対象範囲)

### Q-013 スキルや文書の乖離修正とテスト補強

**Status**

解決済み

**Question**

スキル・ドキュメントの軽微な乖離修正 (①`resolve_extensions.py` の `curl` / 3 回リトライ / `ALL_PROXY` 統一、②`backscratcher-vscode-remote-ssh/SKILL.md` への PR #276 知見反映、③`backscratcher-connect/SKILL.md` の `kubectl` 検証済み反映、④`reference.md` の SDK 版 `v1.9.0` 更新、⑤`fetch.sh` の JSON 解析堅牢化・`status.sh` の `set -eu` 追加) および未テスト パッケージ (`internal/cmdline`、`internal/config`、`internal/procfs`) の単体テスト追加をどのように扱いますか。

**Context**

- **経緯と背景**:
    - [backscratcher-code-server/SKILL.md](../../../.agents/skills/backscratcher-code-server/SKILL.md) (76 行目) の記述と [resolve_extensions.py](../../../.agents/skills/backscratcher-code-server/scripts/lib/resolve_extensions.py#L68-L70) の実装 (`urllib` 直接利用) が食い違っています。
    - [backscratcher-vscode-remote-ssh/SKILL.md](../../../.agents/skills/backscratcher-vscode-remote-ssh/SKILL.md)、[backscratcher-connect/SKILL.md](../../../.agents/skills/backscratcher-connect/SKILL.md)、[docs/ja/reference.md](../../ja/reference.md) に古い記述が残っています。
    - `internal/cmdline` (213 行)・`internal/config` (146 行)・`internal/procfs` (60 行) には直接の単体テスト ファイルがありません。
- **根拠資料**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)
- **各案の具体例**:

```text
案 A (推奨): 文書・スキルの乖離修正 (①〜⑤) と主要パッケージ (cmdline / config) の単体テスト追加を
             本案件 (P0 修正と同じタイミング) に含めて早期に片付ける。
             (CI のカバレッジ計測・ツール版固定・肥大ファイル分割は backlog とする)
案 B:        文書記述の修正 (②③④) のみ本案件に含め、スクリプト改修 (①⑤) とテスト追加は残課題とする。
案 C:        すべて残課題一覧へ登録し、本案件では扱わない。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 乖離修正 (①〜⑤) と `cmdline` / `config` 等の単体テスト追加を本案件に含める
- ➖ B: 文書記述の修正 (②③④) のみ本案件に含め、スクリプト改修とテスト追加は残課題とする
- ➖ C: すべて残課題一覧へ登録し、別案件で扱う
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:33:37 JST

**Assessment**

A (推奨案) が選ばれました ([LADR-004](261213-broad-review-lightadr.md#ladr-004-既知バグとスキル文書乖離およびテスト補強))。①〜⑤の乖離修正と `internal/cmdline`・`internal/config`・`internal/procfs` の単体テスト追加を本案件に含め、CI のカバレッジ計測・ツール版固定・肥大ファイル分割は `261213-broad-review-backlog.md` (BL-009〜BL-010) へ記録します。残懸念はありません。

**Recommendation**

推奨: A  
優先した基準: 仕様と実装の即時一致および `cmdline` バグ修正 (Q-007) との相乗効果を優先しました。  
理由: いずれも小規模で独立性が高く、`cmdline` の `--` バグ修正と同時に単体テストを整えることで保守性を確実に底上げできるためです。

**Related**

- [Q-001](#q-001-今回案件で対処する対象範囲)
- [Q-007](#q-007-既知バグ群とツール注釈欠落の対処)

### Q-014 検証範囲とリリースの扱い

**Status**

解決済み

**Question**

本案件でコードや文書を変更する場合の受入条件 (検証範囲) と、GitHub Release 発行の扱いをどのようにしますか。

**Context**

- **経緯と背景**: このリポジトリでは `make check` (`vet` / `test` / `test-race` / `gofmt` / `shellcheck` / `govulncheck` / 文字コード・実行権限検査)、`go test ./internal/doclinks`、`go test ./cmd/backscratcher` (文書とコードの同期検査)、および GitHub Actions のマルチ OS CI を備えています。またセキュリティ修正を含む場合はリリース発行の要否を事前に合意しておく必要があります。
- **根拠資料**: [docs/ja/development.md](../../ja/development.md#ci)
- **各案の具体例**:

```text
案 A (推奨): 変更箇所の単体・結合テスト追加 + ローカル make check 通過 + PR 上の CI 全ジョブ通過を受入条件とし、
             GitHub Release 発行の要否は実装範囲の確定後 (または第 3 ゲート前後) に判断する。
案 B:        上記検証に加えて、P0 セキュリティ修正を含むためマージ後に GitHub Release 発行まで本案件に含める。
案 C:        ローカルの make check および対象テスト通過までを受入条件とし、リリースは行わない。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) テスト追加・`make check`・CI 全ジョブ通過を受入条件とし、リリース要否は範囲確定後に判断する
- ➖ B: 上記検証に加え、マージ後の GitHub Release 発行まで本案件に含める
- ➖ C: ローカルのテストおよび `make check` までを受入条件とし、リリースは行わない
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: 問題がなければ、案件終了後に Release 予定。

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:33:37 JST

**Assessment**

A (推奨案) が選ばれ、補足として「問題がなければ、案件終了後に Release 予定。」との方針が示されました ([LADR-007](261213-broad-review-lightadr.md#ladr-007-検証範囲とリリース方針))。テスト追加・`make check`・CI 全ジョブ通過を受入条件とし、問題なければ案件終了後に GitHub Release を発行する前提で進めます。大規模実装に伴う PR 分割・作業体制は [Q-021](#q-021-実装の段階分割と作業体制) で確認します。

**Recommendation**

推奨: A  
優先した基準: 検証品質の担保と、対象範囲 (Q-001) に応じた柔軟なリリース判断を優先しました。  
理由: Q-001 でコード変更を含めない案 (案 C) が選ばれた場合はリリース自体が不要になる一方、P0 セキュリティ修正を含む場合はマルチ OS CI 通過まで確認したうえでリリース判断できるためです。

**Related**

- [Q-001](#q-001-今回案件で対処する対象範囲)
- [Q-021](#q-021-実装の段階分割と作業体制)

### Q-015 SSRF 保護と forward および remotedns 制限の扱い

**Status**

解決済み

**Question**

[Q-001](#q-001-今回案件で対処する対象範囲) で P1 の合意項目も本案件で実装する方針が決まりました。[Q-005](#q-005-ネットワーク制御と-ssrf-対策の対処範囲) の P1 部分 (①プライベート・ループバック・IMDS IP を拒否する SSRF 保護、②`forward` ローカル転送のターゲット側 CIDR 検査連携、③`remotedns` のホスト許可・拒否リスト) について、本案件でどのように設計・実装しますか。

**Context**

- **経緯と背景**: `backscratcher` の設計規約 ([docs/ja/development.md](../../ja/development.md)) では「既定は無制限・明示指定のみ制限」としています。またローカル転送の主要用途である `code-server` や `VS Code Remote - SSH` はターゲットの `127.0.0.1` へ接続するため、プライベート・ループバック IP を既定で拒否すると既存ユース ケースが壊れます。一方、外部向けプロキシや汎用ネットワーク調査では明示スイッチによる SSRF 保護や `remotedns` の宛先制御が強く望まれます。
- **根拠資料**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#ポリシー強制の抜け穴とバイパス)、[docs/ja/development.md](../../ja/development.md)
- **各案の具体例**:

```text
案 A (推奨): 「既定は無制限・明示指定のみ制限」の規約を維持し、本案件で以下をすべて追加する。
             1) ターゲット (--deny-private) および bridge (--proxy-deny-private / --forward-local-deny-private) の
                明示フラグ (127.0.0.0/8, ::1/128, 169.254.0.0/16, fe80::/10, 10.0.0.0/8, 172.16.0.0/12,
                192.168.0.0/16, fc00::/7 を一括拒否。ホスト名一致時も含めダイヤル直前の解決済み IP で強制)。
             2) bridge の --forward-local-deny-host / --forward-local-deny-private の CIDR 規則を
                チャネル経由でターゲット側へ伝達し、ターゲット側ダイヤル時にも強制する。
             3) bridge に --remote-dns-allow-host / --remote-dns-deny-host を追加する。
案 B:        上記 1)〜3) は新規オプション体系が大きくなるため本案件からは外し、P0 部分 (IPv6 ゾーン ID と
             MatchUnix) のみ本案件で実装し、1)〜3) は backlog.md へ送る。
案 C:        上記 1) のプライベート/IMDS 拒否を clientproxy のみ既定で有効 (破壊的変更、明示フラグで解除) とし、
             2)・3) も合わせて実装する。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 既定無制限の規約を維持しつつ、明示フラグによる SSRF 保護・`forward` ターゲット側 CIDR 連携・`remotedns` ホスト制限を本案件で実装する
- ➖ B: SSRF 保護・`forward` 連携・`remotedns` 制限は本案件から外して `backlog.md` へ送り、本案件は IPv6 ゾーン ID と `MatchUnix` のみとする
- ➖ C: `clientproxy` ではプライベート/IMDS 拒否を既定有効とし、2)・3) と合わせて本案件で実装する
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: 閉鎖環境、固定 IP、静的経路のユース ケースは本プロダクトの特徴であり、特徴は維持されるようにする。

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:46:09 JST

**Assessment**

A (推奨案) が選ばれ、補足として「閉鎖環境、固定 IP、静的経路のユース ケースは本プロダクトの特徴であり、特徴は維持されるようにする。」との要件が明示されました。既定無制限を維持したうえで明示フラグ (`--deny-private` / `--proxy-deny-private` / `--forward-local-deny-private`、`forward` ターゲット側 CIDR 連携、`--remote-dns-allow-host` / `--remote-dns-deny-host`) を本案件で実装します ([LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針))。残懸念はありません。

**Recommendation**

推奨: A  
優先した基準: 既存の設計規約 (既定無制限・既存構成との後方互換) と、セキュリティ強化の即効性を優先しました。  
理由: 既定挙動を変えずに明示オプションでプライベート/IMDS 拒否・`forward` ターゲット側 CIDR 強制・`remotedns` 制限を提供すれば、`code-server` 等の既存運用を壊さずに厳格な運用要件を満たせるためです。

**Related**

- [Q-001](#q-001-今回案件で対処する対象範囲)
- [Q-005](#q-005-ネットワーク制御と-ssrf-対策の対処範囲)

### Q-016 ログおよびアーカイブと差分ツールの API 構成と対応形式

**Status**

解決済み

**Question**

[Q-009](#q-009-読み取り専用向け新規調査ツールの採否) で採用が決まった ①平文・圧縮ローテーション ログ検索/tail、②ファイル差分比較 (`fs_diff`)、③アーカイブ閲覧・検索について、ツール構成と対応圧縮形式をどのように設計しますか。

**Context**

- **経緯と背景**: 新規ツールを増やしすぎると MCP の `tools/list` スキーマが肥大化する一方、既存ツールに異なる概念を詰め込みすぎると引数が複雑になります。また `go.mod` の依存を増やさず `CGO_ENABLED=0` の単一バイナリを軽量に保つ観点では、Go 標準ライブラリ (`compress/gzip`, `archive/tar`, `archive/zip`) のみで `.gz`・`.tar`・`.tar.gz`/`.tgz`・`.zip` をすべて追加依存なしでサポートできます (`.zst` や `.xz` に対応するには外部ライブラリ追加が必要)。
- **根拠資料**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)、[go.mod](../../../go.mod)
- **各案の具体例**:

```text
案 A (推奨): 役割が明快な 4 つの読み取り専用ツールを追加し、圧縮形式は Go 標準ライブラリのみ
             (.gz, .tar, .tar.gz/.tgz, .zip。外部依存追加なし) とする。
             - fs_diff (files グループ): 2 ファイル比較・unified diff 生成 (context 行数・文字コード自動対応)
             - log_read_file (admin グループ): 平文ログおよび .gz ローテーションログ群の tail_lines・grep・
               時刻範囲・複数ファイル横断検索 (pager/出力上限・--allow-read-path 適用)
             - archive_list (files グループ): .tar / .tar.gz / .tgz / .zip 内エントリ一覧 (pager・glob 絞り込み)
             - archive_read (files グループ): アーカイブ内エントリのテキスト/行範囲読取およびパターン検索
               (.gz 単体ファイルも読取可、展開サイズ上限による zip bomb 防止付き)
案 B:        ツール数をさらに絞るため、fs_diff と log_read_file の 2 ツールのみ新設し、
             アーカイブ閲覧・検索は 1 ツール (archive_inspect: mode="list"|"read"|"grep") に集約する
             (対応形式は標準ライブラリのみ)。
案 C:        案 A の構成に加え、外部ライブラリを追加して .zst / .xz 圧縮形式にも対応する。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `fs_diff`・`log_read_file`・`archive_list`・`archive_read` の 4 ツールを新設し、対応形式は Go 標準ライブラリのみ (`.gz` / `.tar` / `.tar.gz` / `.zip`) とする
- ➖ B: `fs_diff`・`log_read_file`・`archive_inspect` (一覧/読取/検索を 1 ツールに統合) の 3 ツール構成とし、対応形式は Go 標準ライブラリのみとする
- ➖ C: 案 A の構成に加え、外部ライブラリを導入して `.zst` / `.xz` にも対応する
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:46:09 JST

**Assessment**

A (推奨案) が選ばれました。`fs_diff`・`log_read_file`・`archive_list`・`archive_read` の 4 ツールを Go 標準ライブラリのみ (外部依存追加なし) で本案件にて実装します ([LADR-005](261213-broad-review-lightadr.md#ladr-005-調査ツールの拡充と上限統一))。残懸念はありません。

**Recommendation**

推奨: A  
優先した基準: `fs_list` / `fs_read` と揃った直感的なツール命名、AI エージェントの引数指定ミス防止、および外部依存ゼロの維持を優先しました。  
理由: `archive_list` / `archive_read` は既存の `fs_list` / `fs_read` と完全に対称で学習コストが低く、モード切替による排他引数の複雑さを避けられます。また Go 標準ライブラリだけで実務の 9 割以上のログ・アーカイブ形式をカバーでき、バイナリ肥大や脆弱性面を増やしません。

**Related**

- [Q-001](#q-001-今回案件で対処する対象範囲)
- [Q-009](#q-009-読み取り専用向け新規調査ツールの採否)

### Q-017 ネットワーク診断およびプロセス深掘りツールの API 構成と OS 範囲

**Status**

解決済み

**Question**

[Q-009](#q-009-読み取り専用向け新規調査ツールの採否) で採用が決まった ①アクティブ接続一覧 (`ss` 相当)・ルーティング・DNS 設定確認、②プロセス詳細・オープン FD 一覧 (`lsof` 相当) について、ツール構成と OS ごとの実装範囲をどのように設計しますか。

**Context**

- **経緯と背景**: 既存ツールには `net_list_listeners` (Linux `/proc/net` + Windows `netstat`/`tasklist`)、`net_list_interfaces`、`proc_list` があります。新規に取得したい情報のうち、アクティブ接続・ルーティング・DNS 設定・プロセス FD/CWD/cgroup は Linux では `/proc` 直接読取で外部コマンド不要かつ高速に実装できます。Windows ではアクティブ接続・ルーティング・DNS 設定は Win32 API または標準コマンド (`netstat`/`route`/`ipconfig` 等) で取得可能ですが、オープン FD (`lsof` 相当のハンドル列挙) は非昇格・CGO なし環境では取得制約が大きくなります。
- **根拠資料**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)、[listen_linux.go](../../../internal/tools/listen_linux.go)、[processes_linux.go](../../../internal/tools/processes_linux.go)、[processes_windows.go](../../../internal/tools/processes_windows.go)
- **各案の具体例**:

```text
案 A (推奨): 以下の 3 つの読み取り専用ツールを追加し (いずれも --max-output / pager 対応)、OS 差は明示する。
             - net_list_connections (net グループ): アクティブ TCP/UDP 接続一覧 + 状態別サマリ (ESTABLISHED,
               TIME_WAIT 等) + フィルタ (state/port/pid)。Linux は /proc/net 直接読取、Windows は既存方式準拠。
             - net_get_config (net グループ): ルーティングテーブル + DNS リゾルバ設定 (/etc/resolv.conf,
               /etc/hosts または Windows IP 設定・hosts)。Linux・Windows 両対応。
             - proc_inspect (admin グループ): 指定 PID の詳細 (CPU 時間、メモリ詳細 RSS/VSZ/Swap、スレッド数、
               CWD、実行バイナリパス、cgroup、オープン FD・ソケット一覧)。
               Linux は /proc/<pid> で全項目対応。Windows は取得可能な項目 (実行パス・CPU/メモリ・スレッド・
               コマンドライン・親子関係等) を返し、オープン FD 一覧は未対応 (unsupported 旨を明示) とする。
               (Linux/Windows 以外の OS は既存管理ツールと同様に非対応エラーを返す)
案 B:        net_list_connections を新設せず、既存 net_list_listeners に include_active 引数を追加して統合し、
             net_get_config と proc_inspect の 2 ツールのみ新設する (OS 範囲は案 A と同じ)。
案 C:        proc_inspect は Linux 専用ツール (exec_sudo と同様の OS 限定登録) とし、Windows では登録しない。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `net_list_connections`・`net_get_config`・`proc_inspect` の 3 ツールを新設し、Windows の `proc_inspect` は取得可能項目を返しつつ FD のみ制限明示とする
- ➖ B: アクティブ接続は既存 `net_list_listeners` の引数拡張で統合し、`net_get_config` と `proc_inspect` の 2 ツールのみ新設する
- ➖ C: `net_list_connections`・`net_get_config` は両 OS 対応、`proc_inspect` は Linux 専用ツールとして登録する
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:46:09 JST

**Assessment**

A (推奨案) が選ばれました。`net_list_connections`・`net_get_config`・`proc_inspect` の 3 ツールを新設し、Windows の `proc_inspect` は取得可能項目を返しつつ FD のみ制限明示とします ([LADR-005](261213-broad-review-lightadr.md#ladr-005-調査ツールの拡充と上限統一))。残懸念はありません。

**Recommendation**

推奨: A  
優先した基準: 単一責務によるエージェントのツール選択精度と、Windows ターゲットでの実用性を優先しました。  
理由: `net_list_listeners` (待ち受けサービス把握) と `net_list_connections` (大量になり得るアクティブ接続と状態集計) は出力構造とページング要件が異なるため分離する方が明快です。また `proc_inspect` は Windows でも実行パス・メモリ・CPU 時間・スレッド数の個別深掘りに有用なため、FD のみ制限明示で両 OS 提供する方が統一感があります。

**Related**

- [Q-001](#q-001-今回案件で対処する対象範囲)
- [Q-009](#q-009-読み取り専用向け新規調査ツールの採否)

### Q-018 内部ファイル転送とエージェント中継の分離方式

**Status**

解決済み

**Question**

[Q-004](#q-004-伏せ字検査バイパスとエラー文漏れの対処) と [Q-011](#q-011-ファイル転送性能と伏せ字干渉の対処) を同時に満たすため、`bridge` 内部の `transfer_push` / `transfer_pull` 呼び出しと、エージェントからの通常 `fs_read(base64)` / `fs_manifest` 中継呼び出しをどのように分離しますか (旧版ターゲットとの互換性の扱いを含む)。

**Context**

- **経緯と背景**: 現状は [files.go](../../../internal/tools/files.go#L621-L627) の `fromBridge(req)` が `ClientInfo.Name == "backscratcher-bridge"` のみで判定しているため、①`bridge` 経由の通常エージェント呼び出しでも `--redact` と出力上限が外れる、②直接接続でもクライアント名偽装で回避できる、③`--permit-proxy` 時に `transfer_pull` の全 Base64 チャンクに `redactOutput` が走ってしまう、という 3 つの問題が絡み合っています。
- **根拠資料**: [files.go](../../../internal/tools/files.go#L317-L322)、[bridge.go](../../../internal/bridge/bridge.go#L576-L596)、[transfer.go](../../../internal/bridge/transfer.go#L55-L112)
- **各案の具体例**:

```text
案 A (推奨): 多重化チャネルのネゴシエーション時 (またはチャネル有効セッション) に、bridge 内部転送専用の
             認証済み内部経路 (例: チャネル確立時にターゲットと共有するセッション内シークレットを
             MCP リクエストの _meta に付与、または内部専用 RPC。bridge の relayTools はエージェント由来の
             _meta を必ず剥離) を設ける。
             - 通常の fs_read / fs_manifest 呼び出しは、bridge 経由か直接接続かを問わず常に
               screen=true・MaxOutputBytes 制限・redactOutput を適用する。
             - 内部転送専用経路 (transfer_pull / transfer_push 自身) のみ TransferChunkBytes・
               exclude 伝達・redactOutput 非適用を許可する (ただし --allow-read-path / --allow-path は従来どおり適用)。
             - 旧版ターゲット (新方式未対応) へ接続した bridge は、既存の fs_read / fs_manifest 呼び出しへ
               自動フォールバックして互換性を維持する。
案 B:        案 A と同じ分離機構を導入するが、旧版ターゲットへのフォールバックは行わず、
             バージョン不一致として転送機能のみ無効化 (更新を案内) する。
案 C:        bridge の relayTools 側でエージェントの fs_read(base64) に対してサイズ上限のみ強制し、
             ターゲット側の判定方式は変えない (※直接接続での ClientInfo.Name 偽装対策にはならない)。
```

**Answer**

選択方式: 単一選択

- ➖ A: (推奨) チャネル確立セッションに紐づく認証済み内部転送経路を新設して通常中継と完全分離し、旧版ターゲットへは自動フォールバックで互換維持する
- ➖ B: 認証済み内部転送経路を新設し、旧版ターゲットでは転送機能を無効化してバイナリ更新を促す
- ➖ C: bridge 側中継フィルターのみ追加する (直接接続時のクライアント名偽装対策は見送り)
- ✅ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: より良い伝送方式があれば破壊的に移行してよい。ただし、SSH によるアクティブ通信のみで議事双方向通信を行うという目的機能を失わないことが条件。

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:46:09 JST

**Assessment**

D (その他) と補足「より良い伝送方式があれば破壊的に移行してよい。ただし、SSH によるアクティブ通信のみで議事双方向通信を行うという目的機能を失わないことが条件。」が示され、具体的な採用方式を [Q-022](#q-022-ファイル転送の新伝送方式と破壊的移行の選択) で確認した結果、`internal/channel` 常時有効化＋`KindTransfer` 専用ストリーム転送への破壊的移行 (案 A) で確定しました ([LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針)、[LADR-006](261213-broad-review-lightadr.md#ladr-006-監査ログおよびファイル転送の改善方針))。残懸念はありません。

**History**

- 2026-12-13 22:46:09 JST: 補足条件に基づく具体的伝送方式を確認するため未解決とし、Q-022 を追加
- 2026-12-13 22:50:30 JST: Q-022 で案 A が確定したため解決済みへ更新

**Recommendation**

推奨: A  
優先した基準: セキュリティの完全性 (直接接続・`bridge` 経由ともに偽装不可) と段階更新時の運用互換性を優先しました。  
理由: 内部転送とエージェント中継をプロトコル境界で明確に分離すれば、Q-004 (伏せ字バイパス防止) と Q-011 (`--permit-proxy` 時の `transfer_pull` 破損・負荷防止) を単一の綺麗な仕組みで同時に解決でき、旧版ターゲットへのフォールバックで更新過渡期も壊れません。

**Related**

- [Q-004](#q-004-伏せ字検査バイパスとエラー文漏れの対処)
- [Q-011](#q-011-ファイル転送性能と伏せ字干渉の対処)
- [Q-022](#q-022-ファイル転送の新伝送方式と破壊的移行の選択)

### Q-019 コマンド制限とセッション環境の PATH 照合基準

**Status**

解決済み

**Question**

[Q-003](#q-003-コマンド制限と環境変数上書きの対処) で `--allow-command` 有効時の `in.Env` 上書き禁止と解決済みパスの `os.SameFile` 照合を採用しましたが、セッション環境 (`--init-command` および `env_init`) によって `PATH` が変更されている場合の照合基準をどのようにしますか。

**Context**

- **経緯と背景**: `backscratcher` のセッション環境機能 ([docs/ja/session-env.md](../../ja/session-env.md)) は、MSVC `vcvars64.bat` やプロジェクトの `env.sh` を実行して `PATH` を拡張し、後続の `exec_run` / `job_start` からビルド ツールを呼ぶ用途を公式にサポートしています (`internal/server/session_env_test.go` 等で検証済み)。ここで `--allow-command` 適用時に「常にプロセス起動時の OS `PATH` のみ」を照合基準にすると、`--init-command` で管理者が設定したツールチェーン (`cl.exe` 等) まで拒否されてしまいます。
- **根拠資料**: [docs/ja/session-env.md](../../ja/session-env.md)、[exec.go](../../../internal/tools/exec.go#L175-L192)、[env.go](../../../internal/tools/env.go#L230-L263)
- **各案の具体例**:

```text
案 A (推奨): 1) exec_run / job_start の in.Env 引数による危険変数 (PATH / PATHEXT / LD_PRELOAD /
                LD_LIBRARY_PATH / DYLD_* 等) の上書きは --allow-command 有効時に一律拒否する。
             2) 実行バイナリの PATH 照合基準は「起動時の OS PATH + 管理者指定 --init-command で確立した
                セッション環境 PATH」とする。
             3) エージェント自身が実行する env_init については、--allow-command 有効時に PATH 等の
                危険変数変更を反映しない (またはエラーで拒否し、運用ガイドに明記する)。
案 B:        in.Env 引数による危険変数上書き拒否 + 照合基準は「起動時の OS PATH のみ」に固定する
             (--allow-command と --init-command による PATH 追加は非両立とする)。
案 C:        in.Env 引数による危険変数上書きのみ拒否し、--init-command と env_init の両方の PATH 変更は
             既存仕様どおりそのまま許可する。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `in.Env` での危険変数上書きを禁止し、`--init-command` (管理者指定) の `PATH` は許可しつつ、エージェント実行の `env_init` による `PATH` 等変更は `--allow-command` 下では制限する
- ➖ B: 照合基準を常に起動時の OS `PATH` のみに固定する (`--init-command` での `PATH` 追加とも非両立)
- ➖ C: `in.Env` による危険変数上書きのみ禁止し、`--init-command`・`env_init` の `PATH` 変更は従来どおり許可する
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:46:09 JST

**Assessment**

A (推奨案) が選ばれました。`--allow-command` 有効時は `in.Env` での危険変数上書きを禁止し、`--init-command` (管理者指定) で確立した `PATH` は許可しつつ、エージェント実行の `env_init` による危険変数変更を制限します ([LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針))。残懸念はありません。

**Recommendation**

推奨: A  
優先した基準: 管理者の意図するビルド環境初期化 (`--init-command`) との両立と、エージェント起点の制限回避 (`in.Env`・`env_init`) の確実な遮断を優先しました。  
理由: `--init-command` は起動オプションとして管理者が信頼して指定する設定であり、`env_init` と `in.Env` はエージェント側入力であるため、信頼境界で明確に切り分けるのが最も合理的かつ既存テストとも整合するためです。

**Related**

- [Q-003](#q-003-コマンド制限と環境変数上書きの対処)

### Q-020 監査ログのサイズ上限と書き込み失敗時の挙動

**Status**

解決済み

**Question**

[Q-010](#q-010-監査ログ強化の採用範囲) で採用が決まったターゲット側監査ログのサイズ上限ローテーションについて、既定のサイズ上限・世代管理および書き込み失敗時の挙動をどのように設定しますか。

**Context**

- **経緯と背景**: 現行の [audit.go](../../../internal/audit/audit.go#L18-L162) は `<base>-YYYY-MM-DD<ext>` 形式で日次ファイルを作成し過去 `keepDays = 5` 日分を保持しますが、1 日あたりのファイル サイズ上限がなく、またディスク満杯等で書き込みに失敗しても `slog.JSONHandler` 内でエラーが無視されます。
- **根拠資料**: [audit.go](../../../internal/audit/audit.go#L18-L162)、[docs/ja/reference.md](../../ja/reference.md)
- **各案の具体例**:

```text
案 A (推奨): 1 ファイルの上限を既定 50 MiB (--log-max-bytes で変更可、0 で無制限) とし、
             上限到達時は同日内で連番ローテーション (<base>-YYYY-MM-DD.1<ext> 等、最大 5 世代保持・
             全体も 5 日分保持ルールを維持)。
             書き込み失敗時はツール実行自体は止めず、stderr へレート制限付きで警告ログを出力する。
案 B:        サイズ上限・ローテーションは案 A と同じとし、書き込み失敗時は監査欠落を防ぐため
             ツール実行をエラー終了させる (fail-closed)。
案 C:        1 ファイル上限を固定 10 MiB (オプション追加なし・同日最大 5 世代) とし、
             書き込み失敗時は stderr 警告のみで継続する。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 既定 50 MiB (`--log-max-bytes` で調整可)・同日連番最大 5 世代ローテーションとし、書込失敗時は stderr へレート制限付き警告を出して継続する
- ➖ B: ローテーション仕様は案 A と同じとし、書込失敗時はツール実行をエラー終了させる (fail-closed)
- ➖ C: 固定 10 MiB・オプション追加なし・同日最大 5 世代とし、書込失敗時は stderr 警告のみで継続する
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:46:09 JST

**Assessment**

A (推奨案) が選ばれました。既定 50 MiB (`--log-max-bytes` で調整可、0 で無制限)・同日連番最大 5 世代ローテーション、書込失敗時は stderr へレート制限付き警告を出して継続する仕様で確定します ([LADR-006](261213-broad-review-lightadr.md#ladr-006-監査ログおよびファイル転送の改善方針))。残懸念はありません。

**Recommendation**

推奨: A  
優先した基準: ディスク枯渇防止と障害調査時の可用性維持 (調査ツールがログ書込失敗で突然使えなくなる事態の回避) を優先しました。  
理由: 障害対応でターゲットのディスクが逼迫しているまさにその場面で調査ツールが使えなくなると本末転倒なため、上限ローテーションで自身のディスク消費を確実に抑えつつ、書込失敗時は stderr で可視化して継続するのが運用上安全です。

**Related**

- [Q-010](#q-010-監査ログ強化の採用範囲)

### Q-021 実装の段階分割と作業体制

**Status**

解決済み

**Question**

本案件は P0 (セキュリティ修正・バグ 6 件・スキル/文書乖離・テスト補強) と P1 (既存ツール 7 拡張・新規調査ツール群・監査ログ強化・転送改善・SSRF 保護拡張) を含む大規模な変更になります。実装・PR の区切り方と作業体制をどのように進めますか。

**Context**

- **経緯と背景**: 変更対象は `internal/policy`・`internal/proc`・`internal/audit`・`internal/tools`・`internal/bridge`・`internal/channel`・`internal/forward`・`internal/remotedns`・`internal/routeproxy`・`internal/askpass`・`internal/cmdline`・`.agents/skills`・`docs/{ja,en}` とリポジトリ全域に及びます。1 回の巨大な PR にまとめると差分レビューや CI 切り分けが困難になりますが、複数の論理フェーズ (複数 PR または段階コミット) に分けると、段階ごとに CI 全ジョブ (Linux/Windows/macOS・`sudo`・`skills`) の通過を確認しながら安全に進められます。また、現在のエージェント (`agy`) が直接実装・検証まで担うか、一部作業を他エージェントへ委譲するかも事前に確認しておきます。
- **根拠資料**: [docs/ja/development.md](../../ja/development.md#ci)
- **各案の具体例**:

```text
案 A (推奨): 本案件 (261213-broad-review) の最終仕様 (design.md) 内で実装を 3〜4 段階の PR (またはコミット群) に
             分割し、各段階でテスト・CI 通過を確認しながら順次マージする。作業はこのセッションの agy が
             主導して直接実装する (必要に応じてサブエージェントで並列調査・検証)。
             - 段階 1: P0 セキュリティ・ポリシー修正 + 既知バグ 6 件 + スキル/文書乖離 + 基礎単体テスト
             - 段階 2: 監査ログ強化 + 転送改善 (内部転送分離・exclude 伝達) + SSRF 保護/連携 (Q-015 合意分)
             - 段階 3: 既存調査ツール拡張 (Q-008) + 新規調査ツール群 (Q-009 合意分) + 日英ドキュメント/テスト完成
案 B:        単一ブランチ・単一 PR 内で上記段階ごとにコミットを分けて実装し、最後にまとめて PR レビュー・CI 通過とする
             (作業は agy が直接実施)。
案 C:        段階分割の方針は案 A と同じとし、実装作業の一部を外部エージェント (grok / kiro-cli / claude code 等)
             へ委譲する (委譲先と条件は下の補足欄に記載)。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 3 段階の PR に分割して各段階で CI 通過を確認しながら順次進め、作業は `agy` が直接実装する
- ➖ B: 単一 PR 内で段階的にコミットしてまとめて検証・マージし、作業は `agy` が直接実装する
- ➖ C: 外部エージェントへ実装を委譲する (委譲先・条件を下の欄に記載)
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: 主導するエージェント、利用するサブエージェントは design 承認時に決定する。

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:46:09 JST

**Assessment**

A (3 段階の PR 分割で各段階の CI 通過を確認しながら順次進める方針) が選ばれ、補足として「主導するエージェント、利用するサブエージェントは design 承認時に決定する。」との条件が明示されました ([LADR-007](261213-broad-review-lightadr.md#ladr-007-検証範囲とリリース方針))。3 段階 PR 分割の方針は確定し、担当エージェント・サブエージェント構成は第 2 ゲート (`design.md` 承認) 時に決定します。残懸念はありません。

**Recommendation**

推奨: A  
優先した基準: 大規模変更のレビュー容易性、CI (特に Windows / `sudo` / `skills`) での早期不具合検出、および P0 セキュリティ修正の確実な先行着地を優先しました。  
理由: 段階 1 でセキュリティ・バグ修正を先にグリーンにして着地させることで、後続の P1 機能追加と切り離して確実に検証・ロールバック可能な状態を保てます。

**Related**

- [Q-001](#q-001-今回案件で対処する対象範囲)
- [Q-014](#q-014-検証範囲とリリースの扱い)

### Q-022 ファイル転送の新伝送方式と破壊的移行の選択

**Status**

解決済み

**Question**

[Q-018](#q-018-内部ファイル転送とエージェント中継の分離方式) の補足で「SSH によるアクティブ通信のみで疑似双方向通信を行う目的機能を失わないことを条件に、より良い伝送方式への破壊的移行を容認する」とご回答いただきました。単一 SSH stdio 上の疑似双方向通信を維持したうえで、どの伝送方式を採用しますか。

**Context**

- **経緯と背景**: 現行の `internal/channel` ([protocol.go](../../../internal/channel/protocol.go#L45-L60)) は、単一 SSH stdio 上で MCP JSON-RPC と双方向ストリーム (`KindDNS`、`KindHTTP`、`KindConnect`、`KindForward`、`KindSOCKS`) を多重化していますが、`--proxy` / `--forward-*` / `--remote-dns` が無効なときは起動されず、`transfer_push` / `transfer_pull` は MCP ツール (`fs_read` / `fs_write` の 1 MiB Base64 Stop-and-Wait) を経由しています。破壊的移行が許容されたことで、`fromBridge` 特例を全廃しつつ、ファイル転送のアーキテクチャー自体を大幅に簡素化・高速化する選択肢が現実的になりました。
- **根拠資料**: [Q-018](#q-018-内部ファイル転送とエージェント中継の分離方式)、[Q-011](#q-011-ファイル転送性能と伏せ字干渉の対処)、[protocol.go](../../../internal/channel/protocol.go#L16-L60)、[transfer.go](../../../internal/bridge/transfer.go#L696-L721)
- **各案の具体例・比較**:

```text
案 A (推奨): internal/channel を bridge ⇔ ターゲット間で常時有効化し、ファイル転送専用ストリーム
             (機能 "file_transfer"、ストリーム種別 KindTransfer) へ破壊的移行する (JSON-RPC/Base64 多重化は維持)。
             - 単一 SSH stdio の疑似双方向通信をそのまま維持 (SFTP・ポート転送不要)。
             - transfer_push / transfer_pull は MCP の fs_read / fs_write を一切経由せず、KindTransfer 上で
               1 ファイル 1 Open の連続ストリーミング送受信 (512 KiB ウィンドウ・16 KiB フレーム・再開対応) を行う。
             - 通常の fs_read / fs_manifest から fromBridge 特例を全廃し、常に screen=true・出力上限・redactOutput を適用。
             - 副次効果: Q-004 (伏せ字バイパス)、Q-011 (redactOutput 干渉と exclude 伝達)、および BL-003
               (Stop-and-Wait・チャンク毎 Open/Close・二重 JSON 変換のボトルネック) を一挙に根本解消できる。
             - 旧版ターゲットとのフォールバックは持たず、ネゴシエーション不一致時はバイナリ更新を案内して転送無効化。
             - 既存の internal/channel フロー制御 (inFlightLimit・バイト公平) とテスト資産をそのまま活用できる。

案 B:        案 A の KindTransfer に加え、internal/channel 自体のワイヤプロトコルも生 8-bit バイナリ
             フレーミング (プロトコル v3: Base64 +33% と二重 JSON エスケープを撤廃) へ破壊的刷新する。
             - 単一 SSH stdio の疑似双方向通信は維持しつつ、ポート転送・プロキシ・ファイル転送すべての
               実効帯域を最大化する (生 SSH に近い帯域)。
             - ただし、bridge なしの直接接続 (純 JSON-RPC) と bridge あり接続 (バイナリ多重化) の
               ストリーム判別・ハンドシェイク再設計と、internal/channel 全体 (約 4,900 行) の全面改修・
               再検証が必要となり、段階 2 の実装・リスク規模が大きく膨らむ。

案 C:        ファイル転送は現行の fs_read / fs_write ベースを維持し、チャネル上の認証済み内部経路のみ
             新設して旧版フォールバックを廃止する (最小変更の破壊的移行)。
             - BL-003 (Stop-and-Wait 等の性能ボトルネック) は引き続き残課題のまま据え置く。
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `internal/channel` を常時有効化し、ファイル転送専用ストリーム (`KindTransfer`) による連続ストリーミング転送へ破壊的移行する (BL-003 も本案件で同時解消)
- ➖ B: `KindTransfer` に加え、`internal/channel` のワイヤ プロトコル自体も生バイナリ フレーミング (Base64 撤廃) へ破壊的刷新する
- ➖ C: 現行の `fs_read` / `fs_write` ベースを維持しつつ認証済み内部経路へ破壊的移行する (BL-003 は残課題のまま)
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 22:50:30 JST

**Assessment**

A (推奨案) が選ばれました。単一 SSH stdio 上の疑似双方向通信を維持したまま、`internal/channel` を `bridge` ⇔ ターゲット間で常時有効化し、ファイル転送専用ストリーム (`KindTransfer` / 機能 `file_transfer`) による連続ストリーミング転送へ破壊的移行します。これにより Q-004 (`fromBridge` 全廃)、Q-011 (`redactOutput` 干渉解消・`exclude` 伝達)、および BL-003 (Stop-and-Wait 解消) を本案件で同時解消します ([LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針)、[LADR-006](261213-broad-review-lightadr.md#ladr-006-監査ログおよびファイル転送の改善方針))。残懸念はありません。

**Recommendation**

推奨: A  
優先した基準: 単一 SSH stdio 疑似双方向通信の維持、セキュリティと性能の同時根本解決、および改修リスクの適正バランスを優先しました。  
理由: 案 A は既存の `internal/channel` のフロー制御・バイト公平スケジューラ・テスト基盤をそのまま活かしつつ、Q-004 (`fromBridge` 廃止)・Q-011 (`redactOutput` 干渉解消)・BL-003 (Stop-and-Wait とチャンク毎 Open/Close 解消) を一挙に解決でき、費用対効果と安定性が最も高いためです。案 B の生バイナリ フレーミング化は、必要であれば後続案件で独立に `internal/channel` v3 として取り組む方が安全です。

**Related**

- [Q-018](#q-018-内部ファイル転送とエージェント中継の分離方式)
- [Q-004](#q-004-伏せ字検査バイパスとエラー文漏れの対処)
- [Q-011](#q-011-ファイル転送性能と伏せ字干渉の対処)
