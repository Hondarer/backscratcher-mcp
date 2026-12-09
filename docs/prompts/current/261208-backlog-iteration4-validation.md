<!--
文書種別: 検証の記録 (validation)
最終更新日時: 2026-12-10 06:45 JST
最終更新エージェント: claude code (back-main-wsl、session_01KJc53QAim6qMCffmtcktoD)
稼働 OS: Linux (WSL)
上流文書: 261208-backlog-iteration4-overview.md (全体管理文書)、261208-backlog-iteration4-design.md (最終仕様)
-->

# 261208 残課題対策 4 検証の記録

ファイル名: `261208-backlog-iteration4-validation.md`

この文書は、案件 `261208-backlog-iteration4` の検証のうち、手順や中継のプログラムを残す必要があるものを記録します。

## PR-08 遅い SSH の経路での計測 (BL-111、W-01)

最終仕様の 2.9 節の計測です。計測は 1 回です (LADR-008)。

### 環境

| 項目 | 値 |
| --- | --- |
| 手元 | WSL2 (Linux 6.18.58.1-microsoft-standard-WSL2、amd64、Oracle Linux 8.10)、OpenSSH_8.0p1 |
| 接続先 | Podman 4.9.4 の `localhost/skill-test:ol10` (Oracle Linux 10.2)、OpenSSH_9.9p1。`127.0.0.1:2233` で公開した sshd |
| backscratcher | `main` の `ff72cf9` を `make build` (`v20261208.1.0-13-gff72cf9`)。手元と接続先で同じバイナリー |
| 経路 | `ssh -T` の `ProxyCommand` に、下の中継 (`throttle.py`) を挟む |

Table: 計測の環境

### 中継のプログラム

標準入出力と TCP の接続の間を、両方向とも `--rate` (バイト毎秒) に抑えて運びます。向きごとのバイト数を、1 秒ごとと終了時に `--stats` のファイルへ書きます (`up` は手元から接続先、`down` は逆向き)。

```python
#!/usr/bin/env python3
"""Relay stdin/stdout to a TCP connection, limiting each direction to --rate bytes per second.
On exit, write the byte counts per direction to --stats."""
import argparse, os, selectors, signal, socket, sys, time, json

p = argparse.ArgumentParser()
p.add_argument("--rate", type=int, required=True)
p.add_argument("--stats", default="")
p.add_argument("host"); p.add_argument("port", type=int)
a = p.parse_args()

s = socket.create_connection((a.host, a.port))
s.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
inp, out = sys.stdin.buffer.raw, sys.stdout.buffer.raw
os.set_blocking(inp.fileno(), True)
CHUNK = 4096
# Token bucket per direction: up (stdin -> socket), down (socket -> stdout).
class Bucket:
    def __init__(self, rate):
        self.rate, self.tokens, self.t = rate, 0.0, time.monotonic()
    def take(self, n):
        while True:
            now = time.monotonic()
            self.tokens = min(self.rate * 0.05, self.tokens + (now - self.t) * self.rate)
            self.t = now
            if self.tokens >= n:
                self.tokens -= n
                return
            time.sleep((n - self.tokens) / self.rate)
up, down = Bucket(a.rate), Bucket(a.rate)
counts = {"up": 0, "down": 0}
for sig in (signal.SIGTERM, signal.SIGHUP, signal.SIGINT, signal.SIGPIPE):
    signal.signal(sig, lambda *_: sys.exit(0))
sel = selectors.DefaultSelector()
sel.register(inp, selectors.EVENT_READ, "up")
sel.register(s, selectors.EVENT_READ, "down")
open_dirs = 2
last_dump = 0.0
try:
    while open_dirs:
        for key, _ in sel.select():
            d = key.data
            n = min(CHUNK, max(1, int(a.rate * 0.05)))
            data = os.read(inp.fileno(), n) if d == "up" else s.recv(n)
            if not data:
                sel.unregister(key.fileobj); open_dirs -= 1
                if d == "up":
                    s.shutdown(socket.SHUT_WR)
                else:
                    out.close(); open_dirs = 0
                continue
            (up if d == "up" else down).take(len(data))
            if d == "up":
                s.sendall(data)
            else:
                v = memoryview(data)
                while v:
                    w = out.write(v); v = v[w:]
            counts[d] += len(data)
            now = time.monotonic()
            if a.stats and now - last_dump >= 1:
                last_dump = now
                with open(a.stats + ".tmp", "w") as f:
                    json.dump(dict(counts, t=time.time()), f)
                os.replace(a.stats + ".tmp", a.stats)
finally:
    if a.stats:
        with open(a.stats, "w") as f:
            json.dump(dict(counts, t=time.time()), f)
```

### 手順 1: 実現性の確認

- `ssh -o ProxyCommand='python3 throttle.py --rate 1048576 ... %h %p' ... 'true; ssh -V'` が成功した。
- 16[MiB] を `cat > /dev/null` へ送った時間は 16.2 秒。速度は 0.987[MiB/s] で、設定した速度の 99% (合格の範囲は 80% から 120%)。中継が数えたバイト数は、`up` が 16,798,305、`down` が 7,693。
- 結果: 合格。CI の `tc` への切り替えは不要。

### 手順 2: 計測

条件 1 (回線は両方向とも 1[MiB/s]):

- `session start --detach --forward-local-allow-host '*'` (接続先は `--permit-forward-local`)。`forward_open` で、手元の `127.0.0.1:19100` から、接続先の `127.0.0.1:9100` (受け取ったバイト数を数える `python3` のサーバー) へのローカル転送を作った。
- 64[MiB] のファイルの `transfer_push` (`parallel` は既定の 4) を始め、5 秒後から 34 秒間、ローカル転送へデータを送り続けた (転送と同じ向き)。
- 基準 1 (`fs_stat` の 10 回の応答がどれも 5 秒以内): 合格。応答時間は 0.285、0.879、0.887、0.899、0.899、0.901、0.912、0.896、0.902、0.894 秒 (`backscratcher call` の起動を含む)。
- 基準 2 (30 秒の間に、ローカル転送が、回線を通ったバイト数の 20% 以上を運ぶこと): 不合格。計測の窓 (中継で 40.1 秒) に、回線を通ったバイト数は 42,037,248 (1.000[MiB/s])、ローカル転送が宛先へ届けたバイト数は 2,725,376 (0.064[MiB/s])。割合は 6.5%。ローカル転送の接続は止まらなかった。
- `transfer_push` は 91.3 秒で成功し、両端の SHA-256 は一致した (`bf6263cc...0504`)。

条件 2 (回線は両方向とも 32[KiB/s]):

- 基準 3 (1 回の `fs_write` で 1[MiB] を書き、書き込みが成功し、セッションが閉じないこと): 合格。`fs_write` (base64) は 42.9 秒で成功し、`bytes_written` は 1,048,576、両端の SHA-256 は一致した。その後の `fs_stat` も成功し、セッションは残っていた。中継が数えたバイト数は、`up` が 1,404,653、`down` が 167,841。

### 結果と扱い

- 基準 2 を満たさなかったため、最終仕様の 2.9 節の 4 のとおり、`port-forward.md` の「実際の遅い SSH の経路での、MCP とデータの共存」の行を「未検証」とし、制限に、測った値と条件を書いた。基準 1 と基準 3 で確かめた範囲は、別の行として「検証済」にした。
- 対策 (送信の先読み) は、この案件の残課題一覧に追加する。BL-111 は「次フェーズへ転記」とする。
- 割合が低い理由は調べていない。`bridge` が公平に分けるのは、自身が SSH の標準入力へ書く順序であり、その先の `ssh` の送信のバッファーと TCP のバッファーには、先に書いたものが溜まる。ファイル転送の大きな書き込みが、それらのバッファーを占めることが原因の候補である。

## PR-19 ユーザーの確認 (M-01〜M-20)

2026-12-09 05:30〜07:35 JST に、ユーザーが Windows の VS Code とブラウザーから操作し、claude code が接続先の状態を確かめた。サインインに使ったアカウントとトークンは記録しない。

### 環境

| 項目 | 内容 |
| --- | --- |
| 手元 | Windows 11 の VS Code 1.149.0 (コミット `fd90a6deb021003d28f232fd2199a70348aa3d28`、x64) とブラウザー。WSL 2 (Oracle Linux 8.10) で `backscratcher` v20261208.1.0 (REL-01) の `session start` と `call` だけを使った (MCP なし) |
| 接続先 m-ol9 | WSL の Podman の Oracle Linux 9.8 のコンテナー (openssh-server、procps-ng)。利用者 `bstest`。手元の `127.0.0.1:2240` から `ssh -T` |
| 接続先 m-iso | 外部への経路がない内部ネットワーク (`podman network create --internal`) だけにつながる Oracle Linux 9.8 のコンテナー。2 つのネットワークにつながる踏み台のコンテナー m-bas を `ProxyCommand` (`ssh -W`) で経由する。外部の IP アドレスへの接続と名前解決ができないことを、`curl` と `getent` で確かめた |
| 接続先 test-bed | Hyper-V の Windows 11 (`desktop-7ol5r8o`)。デフォルト ゲートウェイあり (外部へ直接出られる) |
| code-server | 4.144.0 (Code 1.144.0)、表示言語 ja |

### 結果

| 番号 | 結果 | 内容 |
| --- | --- | --- |
| M-01 | 合格 | 統合ターミナルで `1`。サーバー本体、agent host (`--type=agentHost`)、拡張ホスト、ptyHost、`copilot-runtime`、CLI (`command-shell`)、ターミナルの bash の `/proc/<PID>/environ` に `BACKSCRATCHER_VSCODE_SKILL=1` |
| M-02 | 一部 | Copilot Chat の Agent のセッションと「新しい Copilot CLI セッション」のどちらでも、`code-<C> ... agent host` の supervisor は起動しなかった。Agent は agent host の下の `copilot-runtime`、Copilot CLI のセッションは ptyHost の下の `copilot` で動いた。supervisor がない状態の `status.sh` は終了コード 0、警告なし。supervisor がある場合の検査は未検証のまま |
| M-03 | 一部 | `update.mode` を `none` にして接続し直すと、配置した版のサーバーで接続した。VS Code のすべてのウィンドウを閉じる再起動はできず、更新の待機中の版が当たらないことは未確認。ユーザーはその後 `update.mode` を削除した |
| M-04 | 未検証 | 版の更新を求める通知は出なかった |
| M-05 | 合格 | `~/.vscode-server` を退避し、`start.sh --commit <C>` で起動。Remote - SSH がプロキシ経由で `update.code.visualstudio.com` と `vscode.download.prss.microsoft.com` から取得して接続した。`status.sh` は `pin in sshd config: <C>`、`unplaced: Stable-<C> ... (used by this skill, not placed by place.sh)` |
| M-06 | 合格 | 06:38 に m-iso の VS Code のウィンドウを閉じ、09:48 (3 時間 10 分の後) に、このスキルの VS Code のプロセスが 0 件、外部のプロセスが 0 件、`status.sh` が終了コード 0 であることを確かめた |
| M-07 | 未検証 | Linux と macOS の VS Code の機械がない。ユーザーの指示で、時間があるときに取り組む |
| M-08 | 合格 | フォルダー `/home/bstest` を開いた状態で、ターミナルの Copilot CLI の `/ide` が `Connected to Visual Studio Code`。フォルダーを開いていないと `No active IDE workspaces found.` |
| M-09 | 合格 | MCP なしで開いた転送で、ブラウザーの code-server が表示され、`.bashrc` の編集が接続先に保存された |
| M-10 | 合格 | MCP なしで開いた転送で、VS Code の Remote - SSH が接続し、ターミナルが使えた |
| M-11 | 合格 | code-server のターミナルで Copilot CLI 1.0.123 にサインインし、応答が返った。`proxy_status` に `api.github.com`、`api.individual.githubcopilot.com`、`proxy.individual.githubcopilot.com`、`telemetry.individual.githubcopilot.com` などが allowed で出た |
| M-12 | 合格 | test-bed の code-server で、Copilot Chat と Copilot CLI (Windows 版 1.0.123、SHA-256 `10aac74d...5f62` を GitHub の digest と照合) のサインイン、応答、`https://example.com` の取得が成功。名前解決は下記 |
| M-13 | 合格 | 2026-12-10 06:29 JST に、m-iso で `copilot -p "hello"` を実行し、再びサインインを求められずに `Hello! What would you like to work on?` が返った (終了コード 0)。サインイン (`~/.copilot/config.json` の更新は 2026-12-09 06:36 JST) から約 24 時間の後。WSL の再起動で止まっていた m-bas と m-iso を `podman start` で起動し直し (m-iso の内部ネットワークのアドレスは 10.89.0.3 に変わった)、REL-01 の `session start --proxy` (許可は `api.github.com:443`、`github.com:443`、`*.githubcopilot.com:443`、`*.individual.githubcopilot.com:443`。接続先は `--permit-proxy`) のセッションの `exec_run` で実行。ユーザーの許可を得て claude code が実行した。`proxy_status` のイベントの宛先は `api.github.com`、`api.individual.githubcopilot.com`、`exp.individual.githubcopilot.com`、`telemetry.individual.githubcopilot.com`、`github.com`、`cafe.github.com`、`release-assets.githubusercontent.com` (後の 2 つは許可の一覧にない)。実行の後、セッションを停止 |
| M-14 | 合格 | m-iso で、通常の TCP の `ssh` の経路と code-server のターミナルから、Copilot CLI にデバイス コードでサインインし、応答が返った |
| M-15 | 合格 | 同じ m-iso への 2 つ目の接続 (VS Code スキルの sshd、`iso2`) でサインインの状態が使え、1 つ目の接続 (`iso`) を `session stop` した後も応答が返った |
| M-16 | 合格 | Linux の code-server の Copilot Chat (GitHubCopilotChat/0.72.0) に Azure の BYOK でダミーを登録し、`chat.byokUtilityModelDefault` を `mainAgent` にして応答が返った。進行中の表示文を作る補助用の要求 2 件と本体の要求 (ツール 37 件) がダミーに届いた。キーは `Authorization: Bearer` |
| M-17 | 合格 | code-server のターミナルで `COPILOT_PROVIDERS_CONFIG`、`COPILOT_OFFLINE=true`、`NO_PROXY=127.0.0.1,localhost` を設定し、対話モードの Copilot CLI 1.0.123 (`--model dummyaz/dummy-gpt`) で応答が返った。要求は `copilot-agent-runtime/1.0.123`、`api-key` ヘッダー、ツール 23 件 |
| M-18 | 合格 | 2 つ目のモデル `dummy-small` を登録し、`chat.utilityModel` と `chat.utilitySmallModel` を `azure/dummy-small` にすると、補助用の要求 2 件が `deployments/dummy-small` に、本体の要求が `deployments/dummy-gpt` に届いた |
| M-19 | 未検証 | 実際の Azure OpenAI のリソースがない。ユーザーの指示で、時間があるときに取り組む |
| M-20 | 合格 | 下記の 4 つの CLI を m-iso に置き、それぞれサインインと応答が成功 |

### M-12 の名前解決

- 接続先の `backscratcher.exe` を `--remote-dns --remote-dns-listen 127.0.0.1:53 --remote-dns-configure` で起動した。`sys_get_info` の `remote_dns_configured` は揮発性の NRPT 規則 1 件。デフォルト ゲートウェイがあるため、ループバックのルートは追加されなかった。
- NRPT 規則は名前空間 `.` → `127.0.0.1`。アダプターの DNS サーバーの設定 (`172.20.240.1`) は変えていない。
- キャッシュを消して `www.iana.org` を解決する間、`pktmon` (コンポーネント `nics`、ポート 53 のフィルター) で記録した NIC 上の DNS の通信は 0 件で、名前は解決した。
- Copilot CLI の Web Fetch は、プロキシ経由 (`example.com` の allowed が 1 件)。Copilot Chat は、組み込みの取得ではなく PowerShell の `Invoke-WebRequest` で取得し、プロキシのイベントは出なかった。Windows PowerShell 5.1 の `Invoke-WebRequest` は `HTTPS_PROXY` を使わないため、HTTP の通信は test-bed のデフォルト ゲートウェイから直接出たと考えられる。名前解決は NRPT 規則で中継された。
- `dns_status` は REL-01 にないため使っていない。
- セッションの終了の後、NRPT 規則が 0 件で、code-server、node、copilot のプロセスが残らないことを確かめた。

### M-20 の配布元と照合

| CLI | 版 | 配布元 | 照合 |
| --- | --- | --- | --- |
| agy | 1.5.26 | `https://antigravity.google/cli/install.sh` が読む `.../manifests/linux_amd64.json` の URL (`storage.googleapis.com/antigravity-public/antigravity-cli/1.5.26-.../cli_linux_x64.tar.gz`) | manifest の SHA-512 と一致。アーカイブの SHA-256 は `d89c1b6b...90b0` |
| Claude Code | 2.1.332 | `storage.googleapis.com/claude-code-dist-.../claude-code-releases/2.1.332/linux-x64/claude` (`stable` が指す版) | 同じ場所の `manifest.json` の `linux-x64` の SHA-256 `a2df1f41...d026` と一致 |
| Codex | 0.174.0 | GitHub `openai/codex` の `rust-v0.174.0` の `codex-package-x86_64-unknown-linux-musl.tar.gz` | GitHub の digest `c354d087...1013` と一致 |
| Grok | 1.0.106 | `https://x.ai/cli/grok-1.0.106-linux-x86_64` (`https://x.ai/cli/stable` が指す版) | 公式のハッシュは公開されていない (`.sha256` は 404、公式のインストーラーも照合しない)。取得したファイルの SHA-256 `73e6e0dc...a1cd` を記録しただけ |

- 接続先でも同じ SHA-256 を確かめ、`~/.local/share/backscratcher-coding-agents/<CLI>/<版>/` に置いて `--version` が返ることを確かめた。
- 認証の方法: agy はブラウザーでの Google のサインイン、Claude Code は URL とコードの貼り付け、Codex は `codex login --device-auth`、Grok はデバイスのサインインの画面。
- プロキシで許可した宛先は、各社の認証と API の宛先。観測した allowed の宛先: agy は `oauth2.googleapis.com`、`www.googleapis.com`、`daily-cloudcode-pa.googleapis.com`、`aicode.googleapis.com`、`play.googleapis.com`。Codex は `auth.openai.com`、`chatgpt.com`、`ab.chatgpt.com`。Grok は `auth.x.ai`、`cli-chat-proxy.grok.com`、`grok.com`、`storage.googleapis.com`。Claude Code の宛先は、`proxy_status` のイベントの保持件数 (直近 100 件) を超えたため残っていない。
- 拒否された宛先 (応答には影響なし): agy の自動更新サーバー、`lh3.googleusercontent.com`、`www.gstatic.com`。Codex の `*.oaiusercontent.com`、`api.mixpanel.com`。Claude Code の `mcp-proxy.anthropic.com`、`http-intake.logs.us5.datadoghq.com`。Grok の `x.ai`。
- Codex の画面に `2 warnings` が出たが、内容は確認していない。

### 確認で見つかったこと

| 内容 | 扱い |
| --- | --- |
| Windows の PATH の先頭に Git for Windows の `ssh.exe` があると、Remote - SSH がそれを使い、そのホーム (`C:\ProgramData\...`) の `~/.ssh/config` を読むため、`Could not resolve hostname` で接続できない。`remote.SSH.path` に `C:\Windows\System32\OpenSSH\ssh.exe` を指定すると接続した | 残課題に追加 |
| VS Code の「新しい Copilot CLI セッション」が接続先に Copilot CLI を入れるときに、`gh.io`、`raw.githubusercontent.com`、`release-assets.githubusercontent.com` (いずれも 443) が要る。VS Code スキルの許可の一覧にない | 残課題に追加 |
| agent host の supervisor が起動する条件が、1.149.0 では作れなかった | 残課題に追加 |
| code-server のターミナルとプロセスに `NO_PROXY` がなく、接続先の `127.0.0.1` への http の要求がプロキシに送られて 403 になる (M-17 は `NO_PROXY` を手で設定して通した)。VS Code スキルの `start.sh` は `NO_PROXY` を設定する | 残課題に追加 |
| Grok は公式のハッシュを公開していない | 文書の反映 (M-20 の行) で書く |
| Windows の接続先の Copilot Chat がターミナルのコマンドで取得すると、HTTP がプロキシを通らない場合がある | 残課題に追加 (文書の制限の候補) |
| `proxy_status` の `events` は、`after_seq` を省くと古いほうから返り、最新を見るには `after_seq` でたどる | 仕様のとおり。記録だけ |
| M-03 の再起動の部分、M-02 の supervisor、M-04、M-07、M-19 | 残課題に追加 (時間があるときに取り組む) |
