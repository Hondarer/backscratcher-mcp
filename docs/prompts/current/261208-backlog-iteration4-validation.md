<!--
文書種別: 検証の記録 (validation)
最終更新日時: 2026-12-08 21:12 JST
最終更新エージェント: claude code (back-wsl、session_01KJc53TTm23iHoEaZWZ8FUL)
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
