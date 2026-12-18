<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-14 12:48:25 JST
最終更新エージェント: agy / セッション ID: eb5ba952-090c-469b-a339-0174750f8c8b
稼働 OS: Linux (WSL)
上流文書: `261214-backlog-iteration13-overview.md`、`261214-backlog-iteration13-discussion.md`、`261214-backlog-iteration13-lightadr.md` (削除あり)
下流文書: 実装成果物 (`internal/channel/`、`internal/bridge/`、`internal/clientproxy/`、`internal/forward/`、`internal/remotedns/`、`internal/session/`、`internal/server/`、`internal/cli/`、`cmd/backscratcher/`、`docs/ja/`、`docs/en/`)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `261214-backlog-iteration13-overview.md` の作業 WBS と照合し、第 2 ゲート承認後に本書に従って実装・検証を進めます。
-->

# 261214 残課題対策 13 最終仕様 (internal/channel プロトコル v3 生バイナリ フレーミング・ストリーム予約枠・キープ アライブ)

ファイル名: `261214-backlog-iteration13-design.md`

## 1. 目的・対象範囲・不変条件

### 1.1 目的

単一 SSH 標準入出力 (`ssh -T`) によるアクティブ通信のみでの疑似双方向多重化アーキテクチャーを維持しつつ、`internal/channel` のワイヤ プロトコルを JSON-RPC + Base64 (v2) から生 8-bit バイナリ フレーミング (**プロトコル v3**) へ刷新する。あわせて、同時ストリーム上限の種別別予約枠と無通信ハーフ オープン検知のためのキープ アライブを同一層へ統合し、転送帯域・耐障害性・接続信頼性を抜本的に高める。

### 1.2 対象範囲

1. **`BL-001` (`internal/channel` 生バイナリ フレーミング化: プロトコル v3)**:
    - v2 フォールバックを持たない破壊的移行。旧版 (v1/v2) 接続時は明確なエラー メッセージで両端バイナリ更新を案内する。
    - 直接接続のプレーン MCP JSON-RPC クライアント (`bridge` を介さない接続、または `--no-transfer` 単独のプレーン中継) との共存を、ターゲット側での先頭バイト自動判別により維持する。
    - 8 バイト先頭マジック + 16 バイト固定 Big-Endian ヘッダー + ハイブリッド符号化 (高頻度フレームは生バイナリ、低頻度制御フレームは JSON) を採用する。
2. **`BL-008` (`MaxStreams = 64` の種別別予約枠導入)**:
    - `KindDNS` 専用に 8 枠を専有予約 (非 DNS 合計上限 56 枠、`KindDNS` は専用 8 枠 + 共有枠の空きで最大 64 枠まで使用可能) し、さらに `KindTransfer` の同時上限を 16 枠に制限する。
3. **`BL-012` (チャネル層 `PING` / `PONG` キープ アライブ)**:
    - `bridge` (および `session start`) に `--keepalive` (既定 `30s`、`0` で無効化)・`--keepalive-timeout` (既定 `30s`) を追加し、既定で有効化する。ターゲット側は受信した `PING` に対して常に同一ノンスの `PONG` を即返答する。
4. **検証・性能計測・ドキュメント同期**:
    - 全単体・結合テストの v3 移植および新規テストの追加。
    - インプロセス帯域制限計測 (`TestShareOnSlowLink`) の更新・実行による Base64 撤廃効果および公平性の定量確認。
    - 日本語正本 (`docs/ja/`) と英語版 (`docs/en/`) の同時更新および `docsync_test.go` / `doclinks` 整合。

### 1.3 不変条件・制約

- **アーキテクチャー不変条件**: SFTP・`sshd` ポート転送は一切使用せず、単一 SSH stdio (`stdin`/`stdout`) のみで全機能 (MCP・`transfer`・`clientproxy`・`forward`・`remote-dns`) を運ぶ。
- **ビルド・依存制約**: `CGO_ENABLED=0` の単一静的バイナリ、`go.mod` への外部依存追加はゼロ (Go 標準ライブラリのみ)。
- **標準出力規律**: `--mcp` および `bridge` の標準出力はプロトコル通信専用とし、診断ログは `stderr` (`log`)、操作ログは `internal/audit` へ出力する。
- **文字コード・改行**: UTF-8 (BOM なし)、LF 改行 (`.cmd`/`.bat` を除く)、スキル配下スクリプトは ASCII のみ。

---

## 2. プロトコル v3 ワイヤ仕様 (BL-001)

### 2.1 先頭マジック (プリアンブル)

チャネル通信を開始する両端は、最初のフレームを書き込む前に固定 8 バイトのプリアンブルを送出する。

```text
Offset  Value (Hex)               ASCII / Meaning
0..4    0x00 0x42 0x53 0x43 0x48  "\x00BSCH" (先頭 NUL + BackScratcher CHannel)
5       0x03                      Wire Protocol Version = 3
6..7    0x00 0x00                 Reserved (must be 0x00, 0x00)
```

- 先頭バイト `0x00` は有効な JSON の開始文字 (`{`・空白・制御文字以外のトークン) になり得ないため、ターゲット側は 1 バイト先読みだけで v3 バイナリ チャネルと JSON-RPC (プレーン MCP / 旧版 v1・v2 チャネル) を確実に判別できる。

### 2.2 16 バイト固定フレーム ヘッダー (Big-Endian)

すべてのフレームは 16 バイト固定ヘッダー + `Length` バイトのペイロードで構成される。

```text
Offset  Size  Field     Type    Description
0       1     Type      uint8   フレーム種別 (2.3 節)
1       1     Flags     uint8   フレームフラグ (0x01 = FlagMore、frameMCPPart のみ許可。その他は 0)
2       2     Reserved  uint16  予約領域 (常に 0。非 0 はプロトコルエラー)
4       8     StreamID  uint64  ストリーム ID (チャネル全体フレームは 0、ストリームフレームは >0)
12      4     Length    uint32  ペイロード長 (バイト)
```

- 定数:
    - `version = 3`
    - `frameHeaderSize = 16`
    - `frameSize = 32 * 1024` (32 KiB。32 KiB チャンク時のヘッダー オーバーヘッドは 16 / 32768 = 0.049%)
    - `splitSize = 2 * frameSize` (64 KiB。これを超える MCP メッセージは `frameMCPPart` で 32 KiB ごとに分割送出)
    - `windowSize = 512 * 1024` (512 KiB / ストリーム)
    - `inFlightLimit = 1024 * 1024` (1 MiB)
    - `ackBytes = 32 * 1024` (32 KiB。`inFlightLimit` が小さい場合は `max(limit/4, 1)` との最小値)
    - `maxMessage = 64 << 20` (64 MiB、MCP メッセージ再構成上限)
    - `maxControlPayload = 24 * 1024` (24 KiB、JSON 制御フレーム上限)

### 2.3 フレーム種別とペイロード定義

| Type | 定数名 | 符号化 | StreamID | 許可 Flags | ペイロード仕様 | 上限長 |
| --- | --- | --- | --- | --- | --- | --- |
| `0x01` | `frameHello` | JSON | `0` | `0` | `{"version":3,"features":[...]}` | `24 KiB` |
| `0x02` | `frameReady` | 空 | `0` | `0` | なし (`Length == 0`) | `0` |
| `0x03` | `frameMCP` | 生バイナリ | `0` | `0` | `jsonrpc.EncodeMessage` の生 UTF-8 バイト列 (改行なし) | `64 MiB` (`maxMessage`) |
| `0x04` | `frameMCPPart` | 生バイナリ | `0` | `0` または `FlagMore (0x01)` | `jsonrpc.EncodeMessage` バイト列の分割断片 (最大 32 KiB、`FlagMore=0` が最終断片) | `32 KiB` (`frameSize`) |
| `0x05` | `frameOpen` | JSON | `> 0` | `0` | `{"kind":"...","host":"...","port":N,"forward":N,"deny_cidrs":[...]}` | `24 KiB` |
| `0x06` | `frameOpenResult` | 空 / JSON | `> 0` | `0` | 成功時は空 (`Length == 0`)、失敗時は `{"error":"<code>"}` | `24 KiB` |
| `0x07` | `frameData` | 生バイナリ | `> 0` | `0` | ストリームの生バイト列 (1..`32 KiB`、Base64 なし) | `32 KiB` (`frameSize`) |
| `0x08` | `frameWindow` | 生バイナリ | `> 0` | `0` | 4 バイト Big-Endian `uint32` (付与クレジット バイト数、`1..windowSize`) | `4` |
| `0x09` | `frameHalfClose` | 空 | `> 0` | `0` | なし (`Length == 0`) | `0` |
| `0x0A` | `frameClose` | 空 / JSON | `> 0` | `0` | 通常終了は空 (`Length == 0`)、異常切断時は `{"error":"aborted"}` | `24 KiB` |
| `0x0B` | `frameListen` | JSON | `0` | `0` | `{"forward":N,"bind":"127.0.0.1"\|"::1","port":N}` | `24 KiB` |
| `0x0C` | `frameListenResult` | JSON | `0` | `0` | `{"forward":N,"port":N,"error":"..."}` | `24 KiB` |
| `0x0D` | `frameUnlisten` | JSON | `0` | `0` | `{"forward":N}` | `24 KiB` |
| `0x0E` | `frameAck` | 生バイナリ | `0` | `0` | 8 バイト Big-Endian `uint64` (累計受信フレーム数、`ACK`/`PING`/`PONG` 除外) | `8` |
| `0x0F` | `frameReport` | JSON | `0` | `0` | `{"report":"limit"\|"auth_failed","id":N,"kind":"...","host":"...","port":N,"forward":N}` | `24 KiB` |
| `0x10` | `framePing` | 生バイナリ | `0` | `0` | 8 バイト Big-Endian `uint64` ノンス | `8` |
| `0x11` | `framePong` | 生バイナリ | `0` | `0` | 8 バイト Big-Endian `uint64` ノンス (受信 `PING` のエコー) | `8` |

### 2.4 厳格なプロトコル検証ルール

- 未知の `Type`、非 0 の `Reserved`、許可されていない `Flags`、`StreamID` 制約違反 (チャネル フレームで非 0、ストリーム フレームで 0)、またはペイロード長制約違反 (例: `frameWindow` で `Length != 4`、`frameAck`/`framePing`/`framePong` で `Length != 8`、`frameData` で `Length == 0` または `> frameSize`、`frameReady`/`frameHalfClose` で `Length != 0`) を受信した場合は、即座にプロトコル エラーとしてログ出力しセッションを閉じる。
- `frameMCPPart` の再構成は生バイト列の連結で行い、UTF-8 文字境界調整は不要となる (`jsonrpc.DecodeMessage` は最終断片 `FlagMore == 0` 受信時に実行)。`frameMCPPart` 受信途中に `frameMCP` を受信した場合、または `len(partial)+len(payload) > maxMessage` の場合はプロトコル エラーとしてセッションを閉じる。
- `ready` 完了前に `frameMCP`・`frameMCPPart`・`frameOpen`・`frameData`・`frameWindow`・`frameHalfClose`・`frameClose`・`frameReport` を受信した場合はプロトコル エラーとする (`frameListen`・`frameListenResult`・`frameUnlisten`・`frameReady`・`frameAck`・`framePing`・`framePong` は `hello` 完了後から受理する)。

---

## 3. ハンドシェイク・先頭バイト自動判別・旧版拒否

### 3.1 ターゲット側 (connectTarget) の判定フロー

ターゲットは `StreamTransport` (または `*mcp.IOTransport` / `*mcp.StdioTransport`) から生バイト ストリームを取得し、先頭 1 バイトを先読みする (`HTTPProxy` または `RemoteDNS` 許可時は 30 秒のネゴシエーション タイムアウトを設定)。

1. **先頭 1 バイト読み取りエラー / EOF**:
    - `HTTPProxy` または `RemoteDNS` が許可されている場合は既存の必須エラー (`"bridge must enable --remote-dns"` / `"bridge did not enable the HTTP proxy (--proxy) required by --permit-proxy"`) を返す。
    - それ以外は先頭エラーを再生するプレーン MCP 接続 (`&peeked`) を返す。
2. **先頭バイト == `0x00` (v3 バイナリ チャネル候補)**:
    - 残り 7 バイトを `io.ReadFull` で読み取る。
    - 先頭 5 バイトが `\x00BSCH` で 6 バイト目が `0x03` 以外の場合: `"unsupported channel wire version %d; update backscratcher on both ends"` で終了。
    - それ以外の不一致: `"invalid channel preamble; update backscratcher on both ends"` で終了。
    - 続く 1 フレームを読み取り、`frameHello` (`StreamID == 0`、`Version == 3`、許可された機能名のみ) であることを検証する。
    - 機能不一致時も含め (ブリッジ側へ不足オプションを通知するため)、ターゲットは 8 バイト `magicV3` + `frameHello` (`Version: 3`, `Features: t.opt.Features`) を書き込む。
    - `match(f.Features, t.opt.Features, false)` を検証し、不一致なら失敗して終了。
    - 交渉済み機能 (`negotiated(...)`) を確定し、`writer()`・`reader()` を起動して `frameReady` を待機する (`bridge` から `frameReady` を受信したら `frameReady` を返送して `ready` を閉じる)。
3. **先頭バイト != `0x00` (JSON-RPC 候補: プレーン MCP または旧版 v1/v2)**:
    - 先読みした 1 バイトを `io.MultiReader` で先頭に差し戻し、`&mcp.IOTransport{Reader: replayed, Writer: rawWriter}.Connect(ctx)` で最初の JSON-RPC メッセージを 1 件読み取る。
    - `req.Method` が `backscratcher/channel/` (v2) または `backscratcher/proxy/` (v1) で始まる場合:
        - 即座に終了し、`"peer uses an older channel protocol (v2 or earlier); update backscratcher on both ends"` を返す (v2 フォールバックなし)。
    - `HTTPProxy` または `RemoteDNS` が許可されている場合:
        - 既存の必須エラーを返す。
    - それ以外 (通常のプレーン MCP 接続):
        - 先頭の `msg` を再生する `&peeked{Connection: jsonConn, first: msg}` を返し、通常の MCP JSON-RPC サーバーとして動作を継続する。

### 3.2 ブリッジ側 (connectBridge) の手順

1. 30 秒のネゴシエーション タイムアウトを設定する。
2. 生バイト ストリームへ 8 バイト `magicV3` と `frameHello` (`Version: 3`, `Features: t.opt.Features`) を連続書き込み・フラッシュする。
3. ターゲットからの先頭 1 バイトを読み取る:
    - 読み取り失敗・タイムアウト時は既存の `noAnswer(...)` (両端バージョン一致を促すメッセージ付き) を返す。
    - 先頭バイト != `0x00` (旧版ターゲットが JSON-RPC エラー等を返した場合):
        - `"peer does not support channel protocol v3 (possibly an older backscratcher); update backscratcher on both ends"` を返す。
    - 先頭バイト == `0x00`: 残り 7 バイトの `magicV3` 検証 → `frameHello` 読み取り・`Version == 3`・機能一覧検証 → `match(t.opt.Features, f.Features, true)`。
4. `writer()`・`reader()` を起動し、`t.opt.Setup(ctx, c)` (常設リモート転送の `Listen`) を実行し、`frameReady` を送信してターゲットからの `frameReady` を待つ。
5. `ready` 完了後、`c.opt.Keepalive > 0` であれば `go c.watchKeepalive()` を起動する。

---

## 4. トランスポート層統合と API 設計

### 4.1 channel.StreamTransport と既存 mcp.Transport の統一

`channel.Client(base mcp.Transport, opt Options) mcp.Transport` および `channel.Target(base mcp.Transport, opt Options) mcp.Transport` の関数シグネチャを維持したまま、生バイト ストリームを取得する以下の仕組みを導入する。

```go
// StreamTransport opens a raw bidirectional byte stream for the v3 binary channel.
type StreamTransport interface {
    OpenStream(ctx context.Context) (io.ReadWriteCloser, error)
}
```

`channel` 内部のヘルパー `openStream(ctx context.Context, base mcp.Transport) (io.ReadWriteCloser, error)` は次の順で解決する:

1. `st, ok := base.(StreamTransport)` → `st.OpenStream(ctx)` を呼ぶ。
2. `ioT, ok := base.(*mcp.IOTransport)` → `ioT.Reader` と `ioT.Writer` をそのまま組む `ioStream` を返す (`Close` は `Writer.Close()` と `Reader.Close()` を適切に処理し、二重クローズ安全にする)。
3. `_, ok := base.(*mcp.StdioTransport)` → `os.Stdin` (クローズ時は閉じない) と `nopWriteCloser{os.Stdout}` の `ioStream` を返す。
4. 上記以外 (例: `mcp.NewInMemoryTransports()` のような JSON メッセージ専用トランスポート) → 明確なエラー `"channel transport requires a byte stream (StreamTransport, *mcp.IOTransport, or *mcp.StdioTransport)"` を返す。

### 4.2 テスト用パイプ ヘルパー channel.NewPipeTransports()

`internal/channel` に `NewPipeTransports() (mcp.Transport, mcp.Transport)` を提供する。

- 内部は 2 本の `io.Pipe()` (`a2bR/a2bW` と `b2aR/b2aW`) で双方向バイト ストリームを構成する。
- 返される各トランスポートは **`StreamTransport` と `mcp.Transport` の双方を実装** する:
    - `OpenStream(ctx)` は直接 `io.ReadWriteCloser` を返す (v3 チャネル用)。
    - `Connect(ctx)` は `&mcp.IOTransport{Reader, Writer}.Connect(ctx)` を返す (プレーン MCP テストや `--no-transfer` テストでもそのまま動作)。
- これにより、`internal/channel`・`internal/bridge`・`internal/clientproxy`・`internal/forward`・`internal/remotedns`・`internal/session`・`internal/server` の各テストで `mcp.NewInMemoryTransports()` を `channel.NewPipeTransports()` へ簡潔に置換できる。

### 4.3 bridge.Command (*process) の対応

`internal/bridge/bridge.go` の `*process` に `OpenStream(ctx context.Context) (io.ReadWriteCloser, error)` を実装する。

- `StdoutPipe()`・`StdinPipe()`・`cmd.Start()` を行い、`in := &processInput{Writer: p.meter.Wrap(stdin), stdin: stdin, cmd: p.cmd}` を生成し、`&processStream{r: stdout, w: in}` を返す。
- 既存の `Connect(ctx)` も引き続き保持し、`--no-transfer` 単独 (チャネル不使用のプレーン MCP 中継) では `mcp.IOTransport` として動作する。
- `processStream.Close()` は `in.Close()` (標準入力クローズ → 終了待機 → SIGTERM → SIGKILL) を 1 回だけ実行し、プロセス終了を確実に回収する。

### 4.4 cmd/backscratcher/main.go と TrackRequests の配置

ターゲット起動部 (`cmd/backscratcher/main.go`) のラップ順を次のように変更する:

```go
channelOptions.Meter = new(channel.Meter)
stdout := nopCloser{channelOptions.Meter.Wrap(os.Stdout)}
raw := &mcp.IOTransport{Reader: os.Stdin, Writer: stdout}
stdio := channel.TrackRequests(channel.Target(raw, channelOptions), channel.EOFOptions{Finish: cfg.FinishOnEOF})
```

- `channel.Target` が最下層で生 `os.Stdin`/`os.Stdout` (メーター付き) を直接読み書きする。
- `channel.TrackRequests` は `channel.Target` の上層に位置するため、プレーン MCP 接続 (`--finish-on-eof` 含む) でも v3 バイナリ チャネル接続でも同様に未応答リクエスト数を追跡できる。

---

## 5. 送信スケジューラ・インフライト制御・書き込み停滞監視

### 5.1 書き込みバッファリングと正確なワイヤ サイズ計上

- `Conn` は読み取り側に `bufio.Reader` (`64 KiB` バッファー)、書き込み側に `bufio.Writer` (`64 KiB` バッファー、または 1 フレームごとにヘッダー+ペイロードを一括出力して即時フラッシュ) を持つ。
    - 各フレームは 16 バイト固定ヘッダーとペイロードを単一バッファーまたは `bufio.Writer` 経由で書き込み、フレーム末尾で `Flush()` する (パイプ・SSH への過剰な小刻み `write` システム コールを防ぎつつ、低遅延を維持)。
- すべてのフレームの正確なワイヤ バイト数は `wireSize = frameHeaderSize + len(payload)` で確定する。
- **`flight.go` (インフライト制御)**:
    - `flightAdd(wireSize)` と `counted(wireSize)` は従来の推定 `msgSize` ではなく **正確なワイヤ バイト数** を使用する。
    - 送信側 `c.sent[class]` も、`Meter` がある場合は `m.Written() - before`、ない場合も `int64(wireSize)` を加算し、常にバイト公平スケジューリングを行う。
    - `frameAck`・`framePing`・`framePong` はインフライト計算および `inFlightLimit` ゲートから除外する (`classImmediate`)。これによりゲート中・飽和時でも `ACK`・`PING`・`PONG` が確実に通過する。

### 5.2 送信優先度と公平性

`writer()` の送信優先順は以下の通り (既存 v2 の公平性不変条件を維持):

1. **即時フレーム (`frameAck`・`framePing`・`framePong`)**: `inFlightLimit` をバイパスして最優先送出。
2. **制御フレーム (`ctl`: `frameClose`・`frameOpenResult`・`frameListenResult`・`frameUnlisten`・`frameReport`)**: `inFlightLimit` をバイパスして送出 (インフライトには計上する、`maxControlBacklog = 4096`)。
3. **インフライトゲート**: `c.gated()` (`flightBytes >= limit`) の間は 1・2 のみ送出し、それ以外は `ackWake` / `wake` / `ctx.Done()` を待つ。
4. **データ クラス vs MCP クラスのバイト公平スケジュール**:
    - `classMCP` (`high` キュー: `frameMCP` / `frameMCPPart` / `frameOpen` / `frameListen` / `frameReady` / `frameHalfClose`) と `classData` (`frameWindow` → `frameData`) のうち、`c.sent[class]` が小さい方を送出する。
    - `fairLag = 1 MiB`、`dataGrace = 1ms`、`writeStall = 30s` (`watchWrites`) の制御を維持する。
- **MCP 分割送信 (`split`)**:
    - `jsonrpc.EncodeMessage(msg)` のバイト長が `splitSize` (`64 KiB`) を超える場合、`frameMCPPart` で `frameSize` (`32 KiB`) ずつの生バイト列へ分割し、最終断片以外へ `FlagMore` を立てる。`splitSize` 以下は `frameMCP` 1 フレームで送信する。

---

## 6. 種別別ストリーム予約枠と転送上限 (BL-008)

### 6.1 定数と枠配分

`internal/channel/protocol.go` に以下の定数を定義する:

```go
const (
    MaxStreams         = 64 // 全種別合計の同時ストリーム上限 (pending open 含む)
    ReservedDNSStreams = 8  // KindDNS 専用予約枠
    MaxNonDNSStreams   = MaxStreams - ReservedDNSStreams // 非 DNS 種別の合計上限 (56)
    MaxTransferStreams = 16 // KindTransfer の同時ストリーム上限
)
```

### 6.2 割当判定ロジック (canOpenLocked)

`stream` 構造体に `kind string` フィールドを追加し、`c.mu` ロック下で新しいストリーム登録 (`newStream(id uint64, kind string, established bool)`) 時に以下 3 条件をすべて満たす場合のみ許可する:

1. **総数上限**: `len(c.streams) < MaxStreams` (64)
2. **DNS 専有予約**: `kind != KindDNS` の場合、現在の非 DNS ストリーム数 `nonDNS < MaxNonDNSStreams` (56)。
    - `KindDNS` は専用 8 枠に加え、非 DNS 側が未使用の共有枠も使用できる (最大 64 枠)。
3. **転送上限**: `kind == KindTransfer` の場合、現在の `KindTransfer` ストリーム数 `transfers < MaxTransferStreams` (16)。

### 6.3 強制箇所と Limiter 整合

- **発信側 (`DialOptions`)**: `newStream(id, opt.Kind, false)` が上限超過を返した場合、`ErrLimit` (`CodeLimit`、`FromPeer(err) == false`) を返す。
- **着信側 (`handleOpen`)**: `newStream(f.ID, f.Kind, true)` が上限超過を返した場合、`bridge` 側なら `c.reportAll("limit", SideBridge, f)` を通知し、`frameOpenResult` に `CodeLimit` を載せて拒否する。
- **リスナー側 `channel.Limiter` (`internal/channel/connection.go`)**:
    - 既存の `NewLimiter(record func()) *Limiter` は既定上限 `MaxStreams` (64) を維持 (`remotedns` の DNS リスナー用)。
    - `NewLimiterMax(limit int, record func()) *Limiter` を追加し、`internal/clientproxy/target.go` および `internal/forward/bridge.go` のリスナーは `MaxNonDNSStreams` (56) を指定する。これにより、非 DNS 機能がリスナー段階で 56 件を超えて受け付け `Dial` 時に失敗する不整合を防ぐ。

---

## 7. チャネル層 PING / PONG キープ アライブ (BL-012)

### 7.1 internal/channel 設定と定数

`internal/channel/protocol.go` および `internal/channel/options.go`:

```go
const (
    DefaultKeepalive        = 30 * time.Second
    DefaultKeepaliveTimeout = 30 * time.Second
)
```

`channel.Options` に以下を追加:

- `Keepalive time.Duration`: 無通信後に `framePing` を送信する間隔 (`bridge` 側のみ有効、`0` で無効)。
- `KeepaliveTimeout time.Duration`: `framePing` 送信後にピアからの応答 (`framePong` または任意のフレーム) を待つ上限 (`Keepalive > 0` かつ `<= 0` の場合は `DefaultKeepaliveTimeout` を適用)。

### 7.2 状態遷移と送受信動作

1. **受信時刻の記録**: `Conn` は `lastRecv atomic.Int64` (UnixNano) と `recvNotify chan struct{}` (バッファー 1) を持ち、`reader()` が任意の有効フレームを受信するたびに `lastRecv.Store(nowNano())` および非ブロッキングで `recvNotify` へ通知する。
2. **ターゲット側 (および双方向 `PING` 応答)**:
    - `reader()` が `framePing` (8 バイト ノンス) を受信すると、即座に同一 8 バイト ノンスを載せた `framePong` を優先送信スロットへ積んで `c.notify()` する (複数 `PING` が重なった場合も最新の応答を落とさないようキュー化または小リング バッファー管理し、`inFlightLimit` をバイパス)。
    - `reader()` が `framePong` (8 バイト ノンス) を受信すると、形式検証のみ行い、`lastRecv` 更新を通じて待機中のキープ アライブ監視へ生存を伝える。
3. **ブリッジ側監視ゴルーチン (`watchKeepalive`)**:
    - `c.bridge && c.opt.Keepalive > 0` の場合、`ready` 完了後に起動する。
    - `lastRecv` を開始時刻で初期化する。
    - ループ:
        1. `elapsed := time.Since(time.Unix(0, c.lastRecv.Load()))` を計算し、`elapsed < interval` なら `interval - elapsed` だけタイマー待機 (`c.ctx.Done()` で終了)。
        2. `elapsed >= interval` に達したら単調増加ノンス `seq++` を採番し、`sentAt := nowNano()` を記録して `framePing` を優先送信キューへ積む。
        3. `timeout` タイマーを開始し、以下のいずれかを待つ:
            - `recvNotify` を受信し `c.lastRecv.Load() >= sentAt`: 生存確認完了、タイマー停止して手順 1 へ戻る。
            - `c.ctx.Done()`: セッション終了済みのため終了。
            - `timeout` 満了: `log.Printf("client channel: keepalive timed out after %v without response; closing the session", timeout)` を出力し、`c.Close()` を呼んで終了する。

### 7.3 bridge / session start CLI オプション

`internal/bridge/bridge.go`:

- `Options` に `Keepalive time.Duration`、`KeepaliveTimeout time.Duration` を追加。
- `AddFlags` に以下を登録 (`backscratcher bridge` および `backscratcher session start` の両方で利用可能):
    - `--keepalive` (duration, default `30s`): `"send channel ping after this idle duration (0 disables keepalive)"`
    - `--keepalive-timeout` (duration, default `30s`): `"close the session if no frame arrives within this duration after a keepalive ping"`
- バリデーション (`bridge.Open` および `AddFlags`):
    - `--keepalive < 0` → エラー (`"--keepalive must not be negative"`)
    - `--keepalive-timeout < 0` → エラー (`"--keepalive-timeout must not be negative"`)
    - `--keepalive > 0` かつ `--keepalive-timeout == 0` を CLI で明示指定された場合 → エラー (`"--keepalive-timeout must be positive when --keepalive is enabled"`。Go 構造体直呼び出しで `Keepalive > 0 && KeepaliveTimeout == 0` の場合は `DefaultKeepaliveTimeout` にフォールバックするため、フラグ側で 0 以下を検証する)。
- チャネル接続時 (`len(channelOptions.Features) > 0`):
    - `channelOptions.Keepalive = opt.Keepalive`
    - `channelOptions.KeepaliveTimeout = opt.KeepaliveTimeout`
- `--no-transfer` 単独で他機能も無効な場合 (`len(channelOptions.Features) == 0`):
    - 従来通りプレーン MCP 中継となりチャネルは張られないため、キープ アライブは動作しない (ドキュメントに明記)。

---

## 8. テスト移植・新規テスト・性能計測計画

### 8.1 既存テストの v3 移植

`mcp.NewInMemoryTransports()` を使用していたチャネル結合箇所を `channel.NewPipeTransports()` へ移行する:

- `internal/channel/`: `channel_test.go`、`control_test.go`、`flight_test.go`、`abort_test.go`、`transfer_test.go`、`deny_cidr_test.go` (`fair_test.go`・`share_test.go` は `*mcp.IOTransport` ベースのため、生バイナリ化と `frameSize = 32 KiB` への追従を確認)
- `internal/bridge/`: `bridge_test.go`、`forward_test.go`、`proxy_test.go`、`transfer_stream_test.go` (`TestBridgeNoTransferNeedsNoChannel` はプレーン MCP 互換テストとして維持)
- `internal/clientproxy/`: `proxy_test.go` (上限テストを `MaxNonDNSStreams = 56` へ整合)
- `internal/forward/`: `forward_test.go`、`private_test.go` (上限テストを `MaxNonDNSStreams = 56` へ整合)
- `internal/remotedns/`: `remotedns_test.go`、`stub_test.go` (`status_test.go` の `MaxStreams = 64` テストは `KindDNS` 共有枠利用によりそのまま通過)
- `internal/session/`: `session_test.go` (`logs_test.go` の `*mcp.StdioTransport` はそのまま v3 自動対応)
- `internal/server/`: `bridge_limits_test.go` (`sudo_test.go` の `TrackRequests` ラップ順を `main.go` に合わせて更新)
- `internal/cli/`: `cli_test.go` (`*mcp.StdioTransport` で自動対応)

### 8.2 新規追加するテスト

1. **v3 フレーミング単体・異常系テスト (`internal/channel/framing_test.go` 等)**:
    - 全 17 フレーム種別のラウンド トリップおよび境界値 (`frameData` 1B / 32 KiB、`frameMCP` / `frameMCPPart` 32 KiB 超・マルチバイト UTF-8 / エスケープ文字、`frameWindow`、`frameAck`、`framePing`/`framePong`)。
    - 不正プリアンブル、未知のワイヤ バージョン (`\x00BSCH\x04\x00\x00`)、非 0 `Reserved`、不正 `Flags`、不正 `StreamID`、ペイロード長超過・不足の拒否。
    - **旧版 v2 / v1 拒否テスト**: ターゲットが `backscratcher/channel/hello` (v2) や `backscratcher/proxy/hello` (v1) を受信したときに更新案内エラーで終了すること、およびブリッジが非 `\x00` 応答を受信したときに v3 非対応エラーを返すこと。
    - **プレーン MCP 共存テスト**: 先頭 `{` および先頭空白付き `{` のプレーン MCP `initialize` が `channel.Target` を透過して動作し、`TrackRequests` (`--finish-on-eof` 有効/無効) も正常動作すること。
2. **`BL-008` ストリーム予約枠・転送上限テスト (`internal/channel/limits_test.go` 等)**:
    - 非 DNS (`KindForward` / `KindHTTP` / `KindConnect` / `KindSOCKS`) が 56 枠で `ErrLimit` となること。
    - 非 DNS が 56 枠すべて埋まった状態でも、`KindDNS` が専用 8 枠をすべて開ける (合計 64 枠) こと。
    - 他種別が空いている状態で `KindDNS` が 64 枠まで開けること。
    - `KindTransfer` が 16 枠で `ErrLimit` となり、17 本目が拒否されても他種別 (`KindForward`・`KindDNS`) の空き枠が残ること。
    - 着信側 (`handleOpen`) でも同様に `CodeLimit` が返却・報告されること。
3. **`BL-012` キープ アライブ テスト (`internal/channel/keepalive_test.go` + `internal/bridge/`)**:
    - 正常系: 無通信時に `PING` → `PONG` が往復し、複数周期にわたりセッションが維持されること。
    - 通常トラフィック抑制: `Keepalive` 間隔未満の間隔で通常フレームを受信している間は切断されず、応答受信でタイマーがリセットされること。
    - 異常系 (ハーフ オープン検知): ピアの読み書きを停止 (ブラック ホール化) したとき、`Keepalive + KeepaliveTimeout` 程度でセッションが自動クローズされること。
    - 無効化: `Keepalive = 0` (`--keepalive 0`) のとき `PING` が送出されず無通信で閉じないこと。
    - ゲート中動作: `inFlightLimit` で送信ゲート中でも `PING` / `PONG` が通過すること。
    - CLI フラグ検証: `bridge` / `session start` の `--keepalive`・`--keepalive-timeout` 既定値 (`30s`/`30s`)、`0` 指定、負数拒否。

### 8.3 インプロセス帯域・公平性計測 (TestShareOnSlowLink)

`internal/channel/share_test.go` を v3 実態に合わせて更新・拡張する:

- 既存の `KindForward` vs 大型 MCP メッセージ (4 並列) 共存計測に加え、現在の実装実態 (`KindTransfer` 4 並列ストリーム vs `KindForward` 1 ストリーム) および v3 生バイナリ実効スループット (回線帯域に対するペイロード実効効率 ~99%+) を `BACKSCRATCHER_TEST_BANDWIDTH=1 go test ./internal/channel -run TestShareOnSlowLink -v -count=1` で計測し、実測値をドキュメントへ反映する。

---

## 9. ドキュメント更新範囲

日本語版 (`docs/ja/`) を先に更新し、同一 PR 内で英語版 (`docs/en/`) へ完全同期する (`AGENTS.md` のドキュメント方針および `cmd/backscratcher/docsync_test.go`・`internal/doclinks` に準拠):

| ドキュメント (`docs/ja/` & `docs/en/`) | 更新内容 |
| --- | --- |
| `client.md` | `bridge` のオプション表へ `--keepalive` (既定 `30s`、`0` で無効)・`--keepalive-timeout` (既定 `30s`) を追加 (`docsync_test.go` 整合)。v3 生バイナリ チャネル・`--no-transfer` 時の扱い・`KindTransfer` 上限 16 枠・旧版 v2 との非互換 (両端更新必須) を記載 |
| `development.md` | `internal/channel/` のプロトコル説明を v3 (8B マジック、16B 固定ヘッダー、32 KiB 生バイナリ フレーム、64 KiB 超の `MCP_PART` 分割、正確なワイヤ バイトでのインフライト管理、`KindDNS` 8 枠予約・`KindTransfer` 16 枠上限、`PING`/`PONG` キープ アライブ) へ書き換え。インプロセス帯域計測の記述を v3 実測値へ更新 |
| `port-forward.md` | 同時接続数上限の記述を「合計 64 枠、うち `remote-dns` 用 8 枠を専有予約 (非 DNS 合計最大 56 枠)、ファイル転送は最大 16 枠」へ更新 |
| `client-proxy.md` | 構成図の `"SSH stdio / JSON / Base64"` を `"SSH stdio / Binary Framing (v3)"` へ更新、同時接続数上限 (非 DNS 56 枠) を整合 |
| `remote-dns.md` | `KindDNS` の 8 枠専有予約 (他種別飽和時でも最低 8 並列の名前解決を保証、共有枠空き時は最大 64 枠) を記載 |
| `code-server.md` | `transfer_push` の Base64 1.33 倍の注記を v3 生バイナリ伝送に合わせて更新 |
| `operations.md` | 更新手順・バージョン互換欄へプロトコル v3 移行時の両端同時更新要件を明記 (検証済み範囲テーブル更新) |

---

## 10. 受入条件・作業計画・推進体制

### 10.1 受入条件

1. `internal/channel` がプロトコル v3 (8B マジック + 16B 固定ヘッダー + ハイブリッド符号化) で動作し、データ転送・大型 MCP で Base64 および二重 JSON エスケープが完全に撤廃されていること。
2. 直接接続のプレーン MCP JSON-RPC および `--no-transfer` 単独中継が引き続き動作し、旧版 v1/v2 接続時は明確な更新案内エラーで終了すること。
3. `MaxStreams = 64` に対し `KindDNS` 8 枠専有予約 (非 DNS 最大 56 枠)・`KindTransfer` 最大 16 枠が両端およびリスナー側で一貫して機能すること。
4. `--keepalive` (既定 `30s`、`0` で無効)・`--keepalive-timeout` (既定 `30s`) による `PING`/`PONG` キープ アライブが `bridge` および `session start` で動作し、無応答時に自動切断されること。
5. ローカルで `make check-modes check-encoding check-gofmt vet test test-race check-node` がすべて通過すること。
6. `BACKSCRATCHER_TEST_BANDWIDTH=1 go test ./internal/channel -run TestShareOnSlowLink -v -count=1` により、v3 実効帯域効率と公平性の非劣化を定量確認し、ドキュメントが実測と整合していること。
7. GitHub Actions CI 全 14 ジョブ (`linux`/`windows`/`macos`、`skills`、`ssh-windows` 等) がすべて通過し、`main` へマージされていること。
8. 上記すべてに問題がなければ、破壊的変更 (v2 → v3: 両端バイナリ更新必須) の注記付きで GitHub Release を発行すること。

### 10.2 作業計画・推進体制

- **推進体制**: Neon High (`agy`) が案件管理・設計・レビュー・検証・git / PR / リリース操作を担当。実装の並列・集中作業は優先度に従い外部エージェント (軽作業: `grok`、複雑作業: `claude` `sonnet` → `opus` [5 時間リミット 9 割まで]、枯渇時: `kiro-cli`) へ隔離ワーク ツリーで委譲する。安全性オプション解除およびブランチ作成〜PR・確認後マージの git 操作は事前承認済み。
- **PR 分割計画**:
    1. **PR 1 (計画文書)**: `docs/prompts/current/261214-backlog-iteration13-*.md` + `261213-broad-review-backlog.md` 更新。
    2. **PR 2 (実装・テスト・性能計測・ドキュメント)**:
        - Track A: `internal/channel/` v3 ワイヤ実装 + `BL-008` 予約枠 + `BL-012` キープ アライブ + 全チャネル単体/新規テスト + `share_test.go` 更新。
        - Track B: `internal/bridge/`・`cmd/backscratcher/`・`internal/clientproxy/`・`internal/forward/`・`internal/remotedns/`・`internal/session/`・`internal/server/`・`internal/cli/` の統合とテスト移植。
        - Track C: `docs/ja/` および `docs/en/` の同期更新と実測値反映。
        - (v3 はパッケージ横断の破壊的変更のため、Track A/B/C を 1 本の統合ブランチで一貫検証・単一 PR でマージし、`main` が常に完全動作・全テスト通過する状態を保つ。)
    3. **PR 3 (案件クローズ)**: `261213-broad-review-backlog.md` の `BL-001`・`BL-008`・`BL-012` 完了反映および `261214-backlog-iteration13-overview.md` 完了記録、続いて GitHub Release 発行。
