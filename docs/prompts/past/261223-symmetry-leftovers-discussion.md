<!--
生成元: agree-before-implement スキル
文書種別: 検討用 Markdown (discussion)
最終更新日時: 2026-12-23 22:24:39 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53RvKPTnm897B22P7KU
稼働 OS: Windows
上流文書: `261223-symmetry-leftovers-overview.md` (削除あり)
下流文書: `261223-symmetry-leftovers-lightadr.md`、`261223-symmetry-leftovers-design.md`、`261223-symmetry-leftovers-backlog.md` (未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。最新版を読み直し、上流の `overview.md` がある場合はその `← **CURRENT**` から、なければ未回答・未解決の Q から再開します。
-->

# 261223 残課題 4 件の対処 検討

## 明確化のための確認項目

### Q-001 待つ間の接続のリセットを net_check でどう報告するか

**Status**

解決済み

**Question**

TLS 1.3 のサーバーがクライアント証明書を求め、判定を待つ間に接続がリセットされた場合に、`net_check` はどう報告しますか?

**Context**

- **経緯と背景**: TLS 1.3 では、サーバーがクライアント証明書を拒否したことは、ハンドシェイクが成功した後に分かります。このため `net_check` は、サーバーが証明書を求めた場合だけ、短い時間 (100 ミリ秒〜1 秒) 待ちます。待つ間に拒否の通知 (アラート) が届いた場合と、接続が普通に閉じられた場合はエラーになりますが、接続がリセットされた場合は成功になります。
- **再現の結果**: ハンドシェイクの直後にリセットするサーバーで、`net_check` は 40 回とも成功と報告しました。同じサーバーに `net_exchange` を使うと (`send` なし)、40 回とも証明書の拒否の可能性を示すエラーになりました。
- **根拠資料**: [internal/tools/net_tls.go](../../../internal/tools/net_tls.go) の `waitClientCertVerdict`、[docs/ja/tools.md](../../ja/tools.md) の `net_check`
- **影響**: A と B では、これまで成功だった結果の一部がエラーに変わります。対象は、証明書を求める TLS 1.3 のサーバーが、待つ間にリセットした場合だけです。どの案でも、時間切れ (何も届かない場合) は今までどおり成功で、`tls` の情報も残ります。

A の場合の `error` の例:

```text
connection reset by the server after the TLS handshake (the server may have rejected the client certificate): read: connection reset by peer
```

B の場合の `error` の例:

```text
connection reset by the server after the TLS handshake: read: connection reset by peer
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `error` に、`net_exchange` と同じ、証明書を拒否された可能性を示す文と OS のエラーを入れる
- ➖ B: `error` に、リセットされた事実と OS のエラーだけを入れる (証明書には触れない)
- ➖ C: 動作は変えず、成功と報告することを `docs/ja/tools.md` と `docs/en/tools.md` に書く
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda (対話での回答「回答は A, A」)  
回答日時: 2026-12-23 22:24:39 JST

**Recommendation**

推奨: A  
優先した基準: 誤った成功の報告をなくすことと、2 つのツールの一貫性  
理由: 待つ目的は証明書の拒否を見つけることなので、リセットを成功とすると目的に反します。`net_exchange` は同じ状況で A の文を返しており、文をそろえると結果を同じ方法で解釈できます。文は「可能性」の表現なので、リセットの原因が証明書でない場合でも誤りになりません。B は次に調べる対象が伝わらず、C は誤解を生む結果が残ります。

**Assessment**

`net_exchange` の現在の動作と一致し、矛盾はありません。時間切れ、アラート、正常な終了、データの受信の扱いは変えません。決定は LADR-002 に反映しました。

**Related**

- [Q-002](#q-002-送信する-net_exchange-の待つ間のリセットをどう報告するか)

### Q-002 送信する net_exchange の待つ間のリセットをどう報告するか

**Status**

解決済み

**Question**

`net_exchange` に `send` を指定した場合に、送信前の判定を待つ間に接続がリセットされたら、どう報告しますか?

**Context**

- **経緯と背景**: `net_exchange` も、送信の前に `net_check` と同じ処理で判定を待ちます。待つ間のリセットは見逃され、そのまま送信するため、送信のエラーになります。`BL-005` を再現したときに見つかりました。
- **再現の結果**: `send` を指定すると、40 回とも次の「現在」のエラーでした。`send` がない場合は、40 回とも証明書の拒否の可能性を示すエラーでした。
- **根拠資料**: [internal/tools/net_exchange.go](../../../internal/tools/net_exchange.go) の `netExchange`、[docs/ja/tools.md](../../ja/tools.md) の `net_exchange`
- **影響**: どの案でも、ツールの結果はエラーのままです。変わるのはエラーの文だけです。

現在のエラーの例 (B の場合はこのまま):

```text
send: write tcp 127.0.0.1:60730->127.0.0.1:60719: wsasend: An existing connection was forcibly closed by the remote host.
```

A の場合のエラーの例:

```text
connection reset by the server after the TLS handshake (the server may have rejected the client certificate): wsarecv: An existing connection was forcibly closed by the remote host.
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 送信せずに、`send` がない場合と同じ、証明書を拒否された可能性を示すエラーを返す
- ➖ B: 変えない (送信のエラーのままにする)
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda (対話での回答「回答は A, A」)  
回答日時: 2026-12-23 22:24:39 JST

**Recommendation**

推奨: A  
優先した基準: 一貫性と、変更量の少なさ  
理由: `send` の有無で、同じ原因のエラーの文が変わらなくなります。待つ処理は 2 つのツールで共有しているので、Q-001 が A なら、同じ変更で両方が直ります。B にすると、`net_exchange` だけ今の動作を残す分岐が必要です。待つ時間が過ぎた後のリセットは、A でも送信のエラーになる場合があります。

**Assessment**

Q-001 の A と同じ処理で実現でき、`docs/ja/tools.md` の `net_exchange` の現在の説明とも一致します。決定は LADR-003 に反映しました。

**Related**

- [Q-001](#q-001-待つ間の接続のリセットを-net_check-でどう報告するか)
