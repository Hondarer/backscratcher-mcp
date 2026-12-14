<!--
生成元: agree-before-implement スキル
文書種別: 簡易 ADR (lightadr)
最終更新日時: 2026-12-14 12:48:25 JST
最終更新エージェント: agy / セッション ID: eb5ba952-090c-469b-a339-0174750f8c8b
稼働 OS: Linux (WSL)
上流文書: `261214-backlog-iteration13-overview.md`、`261214-backlog-iteration13-discussion.md` (削除あり)
下流文書: `261214-backlog-iteration13-design.md`、`261214-backlog-iteration13-backlog.md` (未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の決定事項の記録として扱います。
-->

# 261214 残課題対策 13 簡易 ADR

ファイル名: `261214-backlog-iteration13-lightadr.md`

この文書は、検討で得られた事実、ユーザーの選択とコメント、および現時点で有効な決定事項をまとめた簡易 ADR (Architectural Decision Record) です。

## 決定事項一覧

| 決定 ID | 題名 | 最終更新日 | 源泉 |
| --- | --- | --- | --- |
| [LADR-001](#ladr-001-案件の起点と対策元残課題一覧) | 案件の起点と対策元残課題一覧 | 2026-12-14 | 対話での指示 |
| [LADR-002](#ladr-002-本案件の対象範囲) | 本案件の対象範囲 | 2026-12-14 | [Q-001](261214-backlog-iteration13-discussion.md#q-001-本案件の対象範囲と優先課題の選定) |
| [LADR-003](#ladr-003-プロトコル-v3-の破壊的移行とハイブリッド-ワイヤ形式) | プロトコル v3 の破壊的移行とハイブリッド ワイヤ形式 | 2026-12-14 | [Q-002](261214-backlog-iteration13-discussion.md#q-002-プロトコル-v3-への移行方式と旧版-v2-互換性の扱い)、[Q-003](261214-backlog-iteration13-discussion.md#q-003-v3-生バイナリフレーミングのワイヤ形式と制御フレーム符号化) |
| [LADR-004](#ladr-004-性能検証および検証範囲とリリース方針) | 性能検証および検証範囲とリリース方針 | 2026-12-14 | [Q-004](261214-backlog-iteration13-discussion.md#q-004-性能検証計測方法と目標基準)、[Q-005](261214-backlog-iteration13-discussion.md#q-005-リリース方針と検証範囲) |
| [LADR-005](#ladr-005-推進体制と委譲優先度および-git-事前承認) | 推進体制と委譲優先度および git 事前承認 | 2026-12-14 | [Q-006](261214-backlog-iteration13-discussion.md#q-006-推進体制委譲方針git-運用) |
| [LADR-006](#ladr-006-maxstreams-の種別別予約枠と転送上限の配分) | `MaxStreams` の種別別予約枠と転送上限の配分 | 2026-12-14 | [Q-007](261214-backlog-iteration13-discussion.md#q-007-bl-008-maxstreams-の種別別予約枠と転送上限の配分) |
| [LADR-007](#ladr-007-チャネル-ping--pong-キープアライブの既定動作と起動オプション) | チャネル `PING` / `PONG` キープアライブの既定動作と起動オプション | 2026-12-14 | [Q-008](261214-backlog-iteration13-discussion.md#q-008-bl-012-ping--pong-キープアライブ-の既定動作と起動オプション) |

## LADR-001 案件の起点と対策元残課題一覧

決定者: Tetsuo Honda  
最終更新日: 2026-12-14

### 背景と課題

前案件 `261213-broad-review` の完了および `v20261214.0.0` リリースを受け、`docs/prompts/current/261213-broad-review-backlog.md` に整理された全 63 件の残課題のうち優先すべき項目から新たな継続案件を開始する必要がありました。

### 得られた事実

- 現在の `docs/prompts/current/` には `261213-broad-review-*.md` のみが配置されており、[261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md) に全 63 件 (`BL-001`〜`BL-063`) が整理済みです。
- 最上位の `BL-001` (`internal/channel` の生バイナリフレーミング化: プロトコル v3) は前案件でユーザーから次段実施予定として明記指示されており、優先度「高」として計 9 件 (`BL-001`〜`BL-009`) が登録されています。
- 現行の `internal/channel` (`main` `cfbd03c`) は `mcp.Transport` (改行区切り JSON-RPC) の上で v2 (`backscratcher/channel/*` 通知 + Base64) として動作しています。

### 決定

- 本案件を `261214-backlog-iteration13` として起票し、`agree-before-implement` スキルに従って [261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md) を対策元とする前提合意から開始します。
- 具体的な対象範囲 (`BL-001` + 関連チャネル課題か、`BL-001` 単体か、他の優先度「高」項目群か) および詳細仕様は [261214-backlog-iteration13-discussion.md](261214-backlog-iteration13-discussion.md) の Q&A で合意します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-14 12:15 | 対話での指示 (Tetsuo Honda) | スキルをリロードし、優先すべき案件を新規開始 | 「新たな案件を始める。スキルをリロードし、優先すべき案件を開始」 | 新規に決定 |

## LADR-002 本案件の対象範囲

決定者: Tetsuo Honda  
最終更新日: 2026-12-14

### 背景と課題

[261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md) には優先度「高」を含む全 63 件の残課題があり、本案件 (`261214-backlog-iteration13`) で実施する範囲を確定する必要がありました。

### 得られた事実

- `BL-001` (`internal/channel` 生バイナリフレーミング化: プロトコル v3)、`BL-008` (`MaxStreams` 種別別予約枠)、`BL-012` (チャネル `ping`/`pong` キープアライブ) はいずれも `internal/channel` 層に属します。

### 決定

- 本案件の対象範囲は `BL-001`、`BL-008`、`BL-012` の 3 課題とします。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-14 12:40 | [Q-001](261214-backlog-iteration13-discussion.md#q-001-本案件の対象範囲と優先課題の選定) (Tetsuo Honda) | A: `BL-001` を中心とし、`BL-008` および `BL-012` も合わせて実施する | なし | 新規に決定 |

## LADR-003 プロトコル v3 の破壊的移行とハイブリッド ワイヤ形式

決定者: Tetsuo Honda  
最終更新日: 2026-12-14

### 背景と課題

現行 v2 チャネルは `mcp.Transport` (改行区切り JSON-RPC) の上で Base64 符号化を行っているため、生バイナリ化 (v3) に伴う移行方式・純粋 MCP との共存方法・フレーム符号化方式を確定する必要がありました。

### 得られた事実

- 直接接続の純粋 MCP クライアントは先頭が `{` (または空白 + `{`) の JSON-RPC を送信します。
- v2 の帯域・CPU 負荷は大半が `DATA`・`MCP_PART`・`WINDOW`・`ACK` に集中しており、制御フレーム (`HELLO`・`OPEN`・`CLOSE`・`LISTEN` 等) は低頻度かつ可変長フィールドを含みます。

### 決定

- プロトコル v3 へ破壊的に移行し、v2 フォールバックは持ちません (旧版 v2 接続時は明確なエラーで両端更新を案内)。直接接続の純粋 MCP JSON-RPC との共存は、ターゲット側での先頭バイト自動判別 (v3 マジック先頭 `0x00` と JSON `{`/空白の識別) により維持します。
- ワイヤ形式はハイブリッド方式 (8 バイト先頭マジック + 16 バイト固定ヘッダー + 高頻度フレーム `DATA`/`MCP`/`MCP_PART`/`WINDOW`/`ACK`/`PING`/`PONG` は生バイナリ + 低頻度制御フレームのみ JSON ペイロード) を採用します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-14 12:40 | [Q-002](261214-backlog-iteration13-discussion.md#q-002-プロトコル-v3-への移行方式と旧版-v2-互換性の扱い) (Tetsuo Honda) | A: 破壊的移行 + 純粋 MCP 先頭バイト自動判別共存 | なし | 新規に決定 |
| 2026-12-14 12:40 | [Q-003](261214-backlog-iteration13-discussion.md#q-003-v3-生バイナリフレーミングのワイヤ形式と制御フレーム符号化) (Tetsuo Honda) | A: 16B 固定ヘッダー + 高頻度生バイナリ + 低頻度制御 JSON のハイブリッド形式 | なし | ワイヤ形式を補足 |

## LADR-004 性能検証および検証範囲とリリース方針

決定者: Tetsuo Honda  
最終更新日: 2026-12-14

### 背景と課題

プロトコル v3 刷新の効果と回帰を検証する基準および案件完了後のリリース方針を確定する必要がありました。

### 得られた事実

- リポジトリにはインプロセス帯域制限計測 ([share_test.go](../../../internal/channel/share_test.go)) とマルチ OS の 14 ジョブ CI が整備されています。

### 決定

- 既存の単体・結合テストの v3 全面移植と新規テスト追加に加え、インプロセス帯域制限計測 (`TestShareOnSlowLink` 更新および実効スループット計測) で Base64 撤廃による帯域改善と公平性を定量確認し、ドキュメントも実測値に合わせて更新します。
- ローカル `make check` (`-race`・クロス OS `vet`・`doclinks`・`docsync`・`check-node`) および PR 上の GitHub Actions CI 全 14 ジョブ通過を受入条件とし、問題がなければ案件完了後に破壊的変更注記付きで GitHub Release を発行します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-14 12:40 | [Q-004](261214-backlog-iteration13-discussion.md#q-004-性能検証計測方法と目標基準) (Tetsuo Honda) | A: 全テスト v3 移植 + インプロセス帯域計測 + ドキュメント更新 | なし | 新規に決定 |
| 2026-12-14 12:40 | [Q-005](261214-backlog-iteration13-discussion.md#q-005-リリース方針と検証範囲) (Tetsuo Honda) | A: `make check` + CI 全 14 ジョブ通過 + 完了後 GitHub Release 発行 | なし | リリース方針を補足 |

## LADR-005 推進体制と委譲優先度および git 事前承認

決定者: Tetsuo Honda  
最終更新日: 2026-12-14

### 背景と課題

本案件の実装推進体制・外部エージェント委譲優先度・安全性オプションおよび git 操作の事前承認範囲を確定する必要がありました。

### 得られた事実

- 前案件 ([261213-broad-review-lightadr.md](../current/261213-broad-review-lightadr.md#ladr-008-推進体制と委譲優先度および運用事前承認) の LADR-008) の体制で 7 本の PR とリリースを完遂しています。

### 決定

- 前案件 LADR-008 と同一体制を踏襲します (Neon High / `agy` が推進・管理・レビュー・git 操作を担当。作業委譲は 軽作業: `grok` → 複雑: `claude` `sonnet`/`opus` 5 時間リミット 9 割まで → 枯渇時: `kiro-cli` `auto`/`sonnet`/`opus`。委譲先の安全性オプション解除およびブランチ作成〜PR・確認後 `main` マージの git 操作を事前承認)。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-14 12:40 | [Q-006](261214-backlog-iteration13-discussion.md#q-006-推進体制委譲方針git-運用) (Tetsuo Honda) | A: 前案件 LADR-008 と同一体制を踏襲 | なし | 新規に決定 |

## LADR-006 MaxStreams の種別別予約枠と転送上限の配分

決定者: Tetsuo Honda  
最終更新日: 2026-12-14

### 背景と課題

現行 `internal/channel` は `MaxStreams = 64` を全ストリーム種別で単一共有しており、プロキシ・ポート転送・ファイル転送の同時接続が増えると `KindDNS` が上限で拒否され名前解決が飢餓する問題 (`BL-008`) がありました。

### 得られた事実

- `transfer_push` / `transfer_pull` の並列数は既定 4、最大 16 です。
- `clientproxy`・`forward`・`remotedns` のリスナー側でも `channel.Limiter` により同時接続数を制限しています。

### 決定

- 同時ストリーム総上限 `MaxStreams = 64` を維持したまま、**`KindDNS` 用に 8 枠を専有予約** (`ReservedDNSStreams = 8`、非 DNS 合計上限 `MaxNonDNSStreams = 56`、`KindDNS` は専用 8 枠に加えて共有枠の空きも使用可能で最大 64 枠) とします。
- あわせて **`KindTransfer` の同時上限を 16 枠** (`MaxTransferStreams = 16`) に制限します。
- これらの上限は `DialOptions` (発信側) と `handleOpen` (着信側) の双方で強制し、`clientproxy` / `forward` のリスナー側 `Limiter` も非 DNS 上限 (56) へ整合させます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-14 12:45 | [Q-007](261214-backlog-iteration13-discussion.md#q-007-bl-008-maxstreams-の種別別予約枠と転送上限の配分) (Tetsuo Honda) | A: `KindDNS` 8 枠専有予約 (非 DNS 最大 56 枠) + `KindTransfer` 最大 16 枠 | なし | 新規に決定 |

## LADR-007 チャネル PING / PONG キープアライブの既定動作と起動オプション

決定者: Tetsuo Honda  
最終更新日: 2026-12-14

### 背景と課題

現行 `internal/channel` には無通信時のハーフオープン検知機能がなく、NAT / ファイアウォールのアイドル切断や経路断を次回ツール呼び出しまで検知できませんでした (`BL-012`)。

### 得られた事実

- v3 バイナリフレームでは `PING` / `PONG` (16B ヘッダー + 8B ノンス = 24B) を `inFlightLimit` をバイパスする優先フレームとして極低負荷で往復できます。
- `bridge.Options.AddFlags` のフラグは `backscratcher bridge` と `backscratcher session start` で共有されます。

### 決定

- チャネル層 `PING` / `PONG` キープアライブを **既定で有効** とします。
- `bridge` (および `session start`) に `--keepalive` (既定 `30s`、`0` で無効化) および `--keepalive-timeout` (既定 `30s`) を追加します。ターゲット側には新オプションを追加せず、受信した `PING` に対して常に同一ノンスの `PONG` を即返答します。
- 無通信時間が `--keepalive` に達したときだけ `bridge` から `PING` を送信し、`--keepalive-timeout` 以内に `PONG` または任意のフレームを受信できなければ切断と判定してセッションを閉じます。なお `--no-transfer` のみでチャネル自体を張らないプレーン MCP 中継モードではキープアライブは動作しません。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-14 12:45 | [Q-008](261214-backlog-iteration13-discussion.md#q-008-bl-012-ping--pong-キープアライブ-の既定動作と起動オプション) (Tetsuo Honda) | A: 既定有効 (`--keepalive` 既定 `30s`、`--keepalive-timeout` 既定 `30s`、ターゲットは常に `PONG` 応答) | なし | 新規に決定 |
