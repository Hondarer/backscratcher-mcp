<!--
生成元: agree-before-implement スキル
文書種別: 検討用 Markdown (discussion)
最終更新日時: 2026-12-14 12:48:25 JST
最終更新エージェント: agy / セッション ID: eb5ba952-090c-469b-a339-0174750f8c8b
稼働 OS: Linux (WSL)
上流文書: `261214-backlog-iteration13-overview.md` (削除あり)
下流文書: `261214-backlog-iteration13-lightadr.md`、`261214-backlog-iteration13-design.md`、`261214-backlog-iteration13-backlog.md` (未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `261214-backlog-iteration13-overview.md` の作業 WBS と照合し、最新の未回答または未解決の Q から再開します。
-->

# 261214 残課題対策 13 検討

ファイル名: `261214-backlog-iteration13-discussion.md`

## 明確化のための確認項目

### Q-001 本案件の対象範囲と優先課題の選定

**Status**: 解決済み

**Question**

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の優先度「高」項目 (BL-001〜BL-009) および関連項目のうち、本案件 (`261214-backlog-iteration13`) の対象範囲をどれにしますか。

**Context**

[261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md) では、`BL-001` (`internal/channel` の生バイナリフレーミング化: プロトコル v3) が「次段実施予定・優先度: 高」として最上位に置かれています。さらに同じ `internal/channel` 層に属する `BL-008` (`MaxStreams` の DNS / Proxy / Forward / Transfer 種別別予約枠導入、優先度: 高) と `BL-012` (チャネル `ping` / `pong` による無通信ハーフオープン検知、優先度: 中) は、プロトコル v3 刷新と同時に設計・実装するとフレーム定義とスケジューラ改修を 1 度で済ませられます。

一方、セキュリティ・リソース保護・Windows 耐障害性の優先度「高」項目群 (`BL-002`〜`BL-007`・`BL-009`) を先に片付ける進め方も選べます。なお、選択肢 C を選ばれた場合は、次ターンでそれらの詳細設計 Q を追加します。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `BL-001` (`internal/channel` v3 生バイナリフレーミング化) を中心とし、同一層の `BL-008` (`MaxStreams` 種別別予約枠) および `BL-012` (チャネル `ping`/`pong` キープアライブ) も合わせて実施する
- ➖ B: `BL-001` (`internal/channel` v3 生バイナリフレーミング化) 単体のみを実施する
- ➖ C: `BL-001` より先に、その他の優先度「高」項目群 (`BL-002`〜`BL-009`: 上流プロキシ CIDR・`--confirm` TOCTOU・ジョブ上限/`Job.Write`/`job_read`・Windows NRPT・`MaxStreams`・`sshpass` 親プロセス検証) を実施する
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-14 12:40:16 JST

**Assessment**

単一選択で A が明確に選択されており、矛盾・懸念はありません。対象範囲を `BL-001` + `BL-008` + `BL-012` の 3 課題として確定し、`LADR-002` および対策元 `261213-broad-review-backlog.md` へ反映しました。新たに範囲へ含まれた `BL-008` の予約枠配分と `BL-012` の既定動作・オプションは [Q-007](#q-007-bl-008-maxstreams-の種別別予約枠と転送上限の配分) および [Q-008](#q-008-bl-012-ping--pong-キープアライブ-の既定動作と起動オプション) で具体化します。

**Recommendation**

推奨: A (設計統一優先・手戻り抑制優先)。`BL-001` はユーザーより次段実施予定として明記された最優先課題であり、同時に `internal/channel` のワイヤ形式とストリーム管理を刷新する機会に `BL-008` (`MaxStreams` 種別別予約枠) と `BL-012` (バイナリ `ping`/`pong` フレーム) を組み込むことで、プロトコル変更とテスト書き換えを 1 回に集約できます。

**Related**

- [261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md#bl-001-internalchannel-の生バイナリフレーミング化-プロトコル-v3)
- [261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md#bl-008-internalchannel-maxstreams-の種別別予約枠導入)
- [261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md#bl-012-接続キープアライブ-チャネル-ping-によるハーフオープン検知)

### Q-002 プロトコル v3 への移行方式と旧版 (v2) 互換性の扱い

**Status**: 解決済み

**Question**

`BL-001` を実施する場合、現行プロトコル v2 (JSON-RPC 通知上の Base64) との互換性をどのように扱いますか。

**Context**

現行の `internal/channel` ([transport.go](../../../internal/channel/transport.go)・[negotiation.go](../../../internal/channel/negotiation.go)) は `mcp.Transport` (改行区切り JSON-RPC) の上に載っているため、生 8-bit バイナリをそのまま流せません。v3 では `bridge` ⇔ ターゲット間の stdio パイプ (`io.Reader` / `io.Writer`) を直接フレーミング層で包みます。

```mermaid
flowchart LR
    Peer["接続元 (bridge または純粋 MCP クライアント)"] --> Peek["ターゲット先頭バイト判別"]
    Peek -- "v3 マジック (先頭 0x00)" --> V3["v3 生バイナリチャネル (MCP + Stream 多重化)"]
    Peek -- "'{' / 空白 + backscratcher/channel/*" --> Err["v2 旧版検出エラー (両端の更新を案内)"]
    Peek -- "'{' / 空白 + 通常 MCP JSON-RPC" --> Plain["通常 MCP stdio 接続 (bridge なし直接接続)"]
```

Figure: ターゲット側 stdio での先頭バイト自動判別と純粋 MCP 共存フロー

- **直接接続の純粋 MCP クライアント (`bridge` なし)**: JSON-RPC は必ず `{` (または空白文字 + `{`) で始まるため、v3 マジックの先頭を JSON で出現しない制御バイト (`0x00` 等) にすれば、先頭バイト 1 回の覗き見だけで完全に共存できます (`--finish-on-eof` の `TrackRequests` はチャネル層の上に配置します)。
- **旧版 v2 `bridge` / ターゲットとの接続**: 前案件 (`v20261214.0.0`) でも両端同時更新を前提とした破壊的移行を採用しています。v2 フォールバックを併存させると v2/v3 二重のワイヤ実装・フロー制御・テストを保守し続ける必要があります。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 破壊的移行とする (v2 フォールバックは持たず、旧版 v2 接続時は明確なエラーで両端更新を案内する。直接接続の純粋 MCP との共存は先頭バイト自動判別で維持する)
- ➖ B: 移行期間として v2 (JSON-RPC Base64) への自動フォールバックを併存させる
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-14 12:40:16 JST

**Assessment**

単一選択で A が明確に選択されており、`Q-001`・`Q-003` とも整合します。v2 フォールバックなしでの破壊的移行と純粋 MCP の先頭バイト自動判別共存を `LADR-003` へ反映しました。

**Recommendation**

推奨: A (保守性優先・実装簡潔性優先)。単一バイナリの両端同時配置 (`backscratcher-connect` スキルやバージョン不一致通知) が前提であり、`v20261214.0.0` と同様に v2 コードを撤去して v3 単一実装へ刷新する方が不具合と保守コストを最小化できます。

**Related**

- [Q-001](#q-001-本案件の対象範囲と優先課題の選定)
- [negotiation.go](../../../internal/channel/negotiation.go)

### Q-003 v3 生バイナリフレーミングのワイヤ形式と制御フレーム符号化

**Status**: 解決済み

**Question**

v3 生バイナリフレーミングにおいて、各フレームのペイロード符号化方式をどれにしますか。

**Context**

v2 で帯域・CPU ボトルネックとなっているのは、高頻度・大容量のストリームデータ (`data`: Base64 +33.3% 膨張 + JSON 化)、大型 MCP メッセージ分割 (`part`: JSON 文字列二重エスケープ)、および頻繁なフロー制御 (`window`・`ack`) です。一方、`hello`・`open`・`open_result`・`close`・`listen`・`listen_result`・`unlisten`・`ready` は接続・ストリーム開閉時のみ発生する低頻度フレームで、`Features`・`Host`・`DenyCIDRs` などの可変長フィールドを含みます。

案 A (ハイブリッド形式) のフレーム構造案:
- **セッション先頭マジック**: 8 バイト固定 (`\x00BSCH\x03\x00\x00`)
- **共通フレームヘッダー**: 16 バイト固定 (Big-Endian: `Type (1B)` | `Flags (1B)` | `Reserved (2B)` | `StreamID (8B)` | `Length (4B)`)
- **高頻度フレーム (生バイナリ)**:
  - `DATA`: 生バイト列そのまま (Base64・JSON ゼロ)
  - `MCP` / `MCP_PART`: 生 UTF-8 JSON-RPC バイト列そのまま (二重エスケープゼロ、`Flags` に `More` ビット)
  - `WINDOW`: 4 バイト `uint32` (クレジット増分)
  - `ACK`: 8 バイト `int64` (累積受信フレーム/バイト数)
  - `PING` / `PONG`: 8 バイト `uint64` ノンス (BL-012 採用時)
- **低頻度制御フレーム (JSON ペイロード)**:
  - `HELLO` / `OPEN` / `OPEN_RESULT` / `CLOSE` / `LISTEN` / `LISTEN_RESULT` / `UNLISTEN` / `READY`: 既存の `Frame` 構造体の JSON ペイロードを維持し、将来のフィールド追加 (`DenyCIDRs` 等) に対する拡張性と可読性を確保

案 B は制御フレームも含めてすべて独自バイナリ TLV でエンコードする方式で、わずかな制御バイト削減と引き換えにエンコーダ/デコーダの複雑さと拡張コストが増えます。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) ハイブリッド形式 (共通 16 バイト固定ヘッダー + 高頻度フレーム `DATA`/`MCP`/`MCP_PART`/`WINDOW`/`ACK`/`PING`/`PONG` は生バイナリ + 低頻度制御フレームのみ JSON ペイロード)
- ➖ B: 全フレーム (制御フレーム含む) を完全バイナリ TLV 符号化とする
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-14 12:40:16 JST

**Assessment**

単一選択で A が明確に選択されており、`Q-001`・`Q-002` とも整合します。ハイブリッド v3 ワイヤ形式を `LADR-003` へ反映しました。

**Recommendation**

推奨: A (性能確保と拡張性・保守性の両立)。データ転送・大型 MCP・フロー制御のオーバーヘッドは 16 バイト固定ヘッダー (32 KiB チャンクなら 0.05% 未満) へほぼゼロ化しつつ、低頻度制御フレームの可変長・将来拡張性を壊さず Go 標準ライブラリのみで簡潔に実装できます。

**Related**

- [Q-001](#q-001-本案件の対象範囲と優先課題の選定)
- [Q-002](#q-002-プロトコル-v3-への移行方式と旧版-v2-互換性の扱い)
- [protocol.go](../../../internal/channel/protocol.go)

### Q-004 性能検証・計測方法と目標基準

**Status**: 解決済み

**Question**

v3 生バイナリフレーミング化の効果検証として、どこまでを本案件の受入検証に含めますか。

**Context**

リポジトリには、帯域制限下の公平性・実効帯域を測るインプロセス計測 ([share_test.go](../../../internal/channel/share_test.go) の `TestShareOnSlowLink`) と、実 SSH コンテナー経由の計測スクリプト (`scripts/measure-forward-share.sh`) が既に存在します (`docs/ja/development.md` 参照)。また `internal/channel` の既存テスト (`channel_test.go`・`fair_test.go`・`flight_test.go`・`abort_test.go`・`transfer_test.go`) や `internal/bridge`・`internal/session` の結合テストを v3 パイプベースへ全面移植・通過させる必要があります。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 既存の全単体・結合テストの v3 移植および新規テスト追加に加え、インプロセス帯域制限計測 (`TestShareOnSlowLink` 更新および v3 実効スループット計測) で Base64 撤廃による帯域改善と公平性 (`forward` / `transfer` / MCP 共存) を定量確認し、ドキュメントの記述も実測値に合わせて更新する
- ➖ B: 機能・互換テスト (単体/結合/CI 全ジョブ) の通過のみとし、帯域ベンチマークや実測値の更新は行わない
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-14 12:40:16 JST

**Assessment**

単一選択で A が明確に選択されており、`Q-005` とも整合します。全テスト v3 移植・インプロセス帯域計測・ドキュメント更新を `LADR-004` へ反映しました。

**Recommendation**

推奨: A (検証の確実性優先)。`BL-001` の主目的は実効帯域の大幅改善 (Base64 +33.3% と二重 JSON 撤廃) と既存の公平性 (`inFlightLimit` / バイト公平スケジューラ) の維持であるため、インプロセス計測で改善効果と公平性の非劣化を数値で確認し、`docs/{ja,en}/development.md` の計測手順・記載も v3 実態と一致させることが不可欠です。

**Related**

- [Q-001](#q-001-本案件の対象範囲と優先課題の選定)
- [share_test.go](../../../internal/channel/share_test.go)

### Q-005 リリース方針と検証範囲

**Status**: 解決済み

**Question**

本案件の受入条件および完了後の GitHub Release 発行方針をどうしますか。

**Context**

`BL-001` は `bridge` ⇔ ターゲット間のワイヤプロトコルを v2 から v3 へ刷新する破壊的変更であり、Linux / Windows / macOS 全プラットフォームおよび `skills` / `ssh-windows` の E2E 検証が重要です。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) ローカル `make check` (`-race`・クロス OS `vet`・`doclinks`・`docsync`・`check-node`) および PR 上の GitHub Actions CI 全 14 ジョブ通過を受入条件とし、問題がなければ案件完了後に破壊的変更注記付きで GitHub Release を発行する
- ➖ B: ローカル `make check` および CI 全 14 ジョブ通過を受入条件とし、GitHub Release は本案件では発行しない
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-14 12:40:16 JST

**Assessment**

単一選択で A が明確に選択されており、`Q-004` とも整合します。検証範囲とリリース方針を `LADR-004` へ反映しました。

**Recommendation**

推奨: A (品質保証・一貫運用優先)。前案件 (`v20261214.0.0`) と同じく全 14 CI ジョブ通過を必須ゲートとし、問題がなければ破壊的変更注記付きでリリースして利用者が両端を揃えて更新できる状態を保つのが最も明確です。

**Related**

- [Q-002](#q-002-プロトコル-v3-への移行方式と旧版-v2-互換性の扱い)

### Q-006 推進体制・委譲方針・git 運用

**Status**: 解決済み

**Question**

本案件の推進体制、外部エージェントへの委譲方針、および git 操作の事前承認範囲をどうしますか。

**Context**

前案件 ([261213-broad-review-lightadr.md](../current/261213-broad-review-lightadr.md#ladr-008-推進体制と委譲優先度および運用事前承認) の LADR-008) では、Neon High (`agy`) が案件推進・管理・レビュー・git 操作を担い、作業委譲を「軽作業: `grok` → 複雑: `claude` (`sonnet` → `opus`、5 時間リミットの 9 割まで) → 枯渇時: `kiro-cli` (`auto` → `sonnet` → `opus`)」、安全性オプション解除およびブランチ作成〜PR・確認後マージの git 操作を事前承認として進めました。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 前案件 (`261213-broad-review` の LADR-008) と同一の推進体制・委譲優先度・安全性オプション解除・git 操作事前承認を踏襲する
- ➖ B: 今回は別の体制・委譲ルール・承認方針を指定する (補足に記載)
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-14 12:40:16 JST

**Assessment**

単一選択で A が明確に選択されており、矛盾・懸念はありません。前案件 LADR-008 と同一の推進体制・委譲優先度・安全性オプション解除・git 操作事前承認を `LADR-005` へ反映しました。

**Recommendation**

推奨: A (実績ある運用体制の継続)。前案件で 7 本の PR をすべて CI 全 14 ジョブ通過で完遂した体制をそのまま適用できます。5 時間リミット対策の起床タイマー等、今回特有の制約があれば補足へご記入ください。

**Related**

- [261213-broad-review-lightadr.md](../current/261213-broad-review-lightadr.md#ladr-008-推進体制と委譲優先度および運用事前承認)

### Q-007 BL-008 (MaxStreams) の種別別予約枠と転送上限の配分

**Status**: 解決済み

**Question**

`MaxStreams = 64` の同時ストリーム上限に対し、種別ごとの予約枠と上限の配分をどれにしますか。

**Context**

現行の `internal/channel` ([protocol.go](../../../internal/channel/protocol.go)) は `MaxStreams = 64` を `KindDNS`・`KindHTTP`・`KindConnect`・`KindForward`・`KindSOCKS`・`KindTransfer` の全種別で単一共有しています。そのため、大量の HTTP プロキシ接続や並列ファイル転送が発生すると `KindDNS` ストリームが `ErrLimit` (`CodeLimit`) で拒否され、ターゲット上の名前解決全体が失敗します。

- **案 A (推奨)**: `MaxStreams = 64` のうち **`KindDNS` 専用に 8 枠を予約** (非 DNS ストリームの合計上限を 56 枠とし、`KindDNS` は専用 8 枠に加えて共有枠の空きも使用可能) し、さらに **`KindTransfer` の同時上限を 16 枠** に制限します (`transfer_push`/`transfer_pull` の既定並列数は 4、最大 16 のため通常運用を妨げず、かつ異常な連続呼び出しでプロキシやポート転送を圧迫しない)。
- **案 B**: `KindDNS` 用の 8 枠予約のみを行い、`KindTransfer` には個別上限を設けません。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `KindDNS` 用に 8 枠を専有予約 (非 DNS 合計最大 56 枠) し、あわせて `KindTransfer` の同時上限を 16 枠に設定する
- ➖ B: `KindDNS` 用の 8 枠専有予約のみを行い (`KindTransfer` の個別上限は設けない)
- ➖ C: その他 (希望する枠配分を補足に記載)
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-14 12:45:33 JST

**Assessment**

単一選択で A が明確に選択されており、`Q-001` とも整合します。`MaxStreams = 64`、`ReservedDNSStreams = 8` (`MaxNonDNSStreams = 56`)、`MaxTransferStreams = 16` の種別別予約・上限配分を `LADR-006` および最終仕様書へ反映しました。

**Recommendation**

推奨: A (耐障害性優先・運用保護優先)。`KindDNS` の 8 枠保証により高負荷時でも名前解決の飢餓を防ぎつつ、`KindTransfer` を実用の最大並列数と同じ 16 枠までに制限することで、プロキシ・ポート転送用の余力を確実に残せます。

**Related**

- [Q-001](#q-001-本案件の対象範囲と優先課題の選定)
- [261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md#bl-008-internalchannel-maxstreams-の種別別予約枠導入)

### Q-008 BL-012 (ping / pong キープアライブ) の既定動作と起動オプション

**Status**: 解決済み

**Question**

チャネル層 `PING` / `PONG` キープアライブの既定動作 (既定で有効にするか、オプトインにするか) および CLI オプション構成をどれにしますか。

**Context**

現行の `internal/channel` には無通信時のハーフオープン検知がなく、NAT / ファイアウォールによるアイドル切断や経路断を次回ツール呼び出しまで検知できません。v3 の 16 バイト固定ヘッダーに `PING` / `PONG` (8 バイト ノンス) を組み込むと、無通信時に極めて低負荷 (24 バイト) で死活監視できます。

- **案 A (推奨)**: **既定で有効** とします。無通信が `--keepalive` (既定 `30s`、`0` で無効化) 続いたら `bridge` から `PING` を送信し、`--keepalive-timeout` (既定 `30s`) 以内に `PONG` または任意のフレームが返らなければ切断と判定してチャネルを閉じます。ターゲット側は受信した `PING` に対し常に `PONG` を即返答します (オプションは `bridge` 側のみで完結し、ターゲット側フラグは増やしません)。
- **案 B**: **既定は無効 (`0`)** とし、`bridge` に `--keepalive` を明示指定したときだけ有効にします (既存環境への影響ゼロを最優先)。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 既定で有効とする (`bridge` に `--keepalive` [既定 `30s`、`0` で無効]・`--keepalive-timeout` [既定 `30s`] を追加し、ターゲットは常に `PONG` 応答)
- ➖ B: 既定は無効 (`0`) とし、`bridge` に `--keepalive` を明示指定したときだけ有効にする
- ➖ C: その他 (希望する既定値・オプション名を補足に記載)
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-14 12:45:33 JST

**Assessment**

単一選択で A が明確に選択されており、`Q-001`・`Q-003` とも整合します。`bridge` / `session start` の既定有効キープアライブ (`--keepalive` 既定 `30s`、`--keepalive-timeout` 既定 `30s`、ターゲットは常に `PONG` 即返答) を `LADR-007` および最終仕様書へ反映しました。

**Recommendation**

推奨: A (接続信頼性優先・運用簡潔性優先)。無通信時のみ 30 秒ごとに 24 バイト送信する設計なら通信中・閉鎖環境への悪影響がなく、`--keepalive 0` で無効化もできるため、標準でハーフオープン検知と NAT アイドル維持の恩恵を受けられます。

**Related**

- [Q-001](#q-001-本案件の対象範囲と優先課題の選定)
- [Q-003](#q-003-v3-生バイナリフレーミングのワイヤ形式と制御フレーム符号化)
- [261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md#bl-012-接続キープアライブ-チャネル-ping-によるハーフオープン検知)
