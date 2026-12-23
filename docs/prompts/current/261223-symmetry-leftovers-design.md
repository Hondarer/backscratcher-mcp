<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-23 22:24:39 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53RvKPTnm897B22P7KU
稼働 OS: Windows
上流文書: `261223-symmetry-leftovers-overview.md`、`261223-symmetry-leftovers-discussion.md`、`261223-symmetry-leftovers-lightadr.md` (削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261223 残課題 4 件の対処 最終仕様

## 目的と範囲

アドバイザリ対策の案件で残った `BL-004`〜`BL-007` の 4 件を直します。実行ファイルの動作の変更は、`BL-005` の `net_check` と `net_exchange` の報告だけです。`BL-004` では、ツールの説明とヘルプの文も変わります。

## 時間切れのジョブの signal の説明 (BL-004)

ジョブの動作は変えません。`timeout_sec` で止まったジョブに `signal` が付かないと読める 3 か所を、実際の動作に合わせます。`signal` が付くのは、時間切れの前に `job_stop` がシグナルを送っていた場合だけです。

Table: 直す文 (BL-004)

| 場所 | 直した後の文 |
| --- | --- |
| `internal/tools/help/jobs.md` の 69 行 | ``- `timed_out: true`: stopped by `timeout_sec` on `job_start`. `signal` is present only if `job_stop` sent one (such as `interrupt`) before the timeout; a later `job_stop` changes neither field.`` |
| `internal/tools/help/commands.md` の 37 行 (括弧の中) | ``stopped by `timeout_sec`; `signal` is present only if `job_stop` sent one before the timeout`` |
| `internal/tools/exec.go` の `job_stop` の説明の最後の文 | `A job that has already ended keeps its signal. After timeout_sec has stopped a job, job_stop leaves timed_out and signal unchanged.` |

`docs/ja/tools.md` と `docs/en/tools.md` は正しいため、変えません。時間切れの前に送ったシグナルが残ることを確かめるテストを、`internal/jobs/jobs_end_reason_test.go` に加えます。Windows では、このテストをスキップします。既存の `testEndSignal` と同じく、プロセス グループへのシグナルが `kill` しかないためです。

## 証明書の判定を待つ間のリセット (BL-005)

`internal/tools/net_tls.go` の `waitClientCertVerdict` を直します。この処理は `net_check` と `net_exchange` が共有しており、TLS 1.3 のサーバーがクライアント証明書を求めた場合だけ動きます。

Table: 待つ間の出来事と結果

| 待つ間の出来事 | 結果 | 変更 |
| --- | --- | --- |
| データが届いた | 成功 | なし |
| 何も届かず、待つ時間が過ぎた | 成功 | なし |
| 拒否のアラートが届いた | アラートを示すエラー | なし |
| 相手が正常に接続を閉じた | `connection closed by the server after the TLS handshake` | なし |
| 上のどれでもない読み取りエラー (リセットなど) | 証明書を拒否された可能性を示すエラー | あり |

エラーの文は、`net_exchange` が受信のときに返す文と同じです。最後は OS のエラーで、文面は OS によって異なります。

```text
connection reset by the server after the TLS handshake (the server may have rejected the client certificate): read: connection reset by peer
```

- **`net_check`**: 文を `error` に入れます。`tls` の情報は残します。
- **`net_exchange`**: `send` を送らずに、ツールのエラーとして返します。
- **文の共有**: 2 か所で同じ文を組み立てないように、共通の関数にします。

> [!NOTE]
> 待つ時間が過ぎた後のリセットは、対象にしません。`net_check` は成功のままで、`net_exchange` は送信のエラーになる場合があります。待つ時間は変えません。

ハンドシェイクの直後にリセットするサーバーを使い、次のテストを加えます。修正前のコードでは失敗することを確かめます。

- `net_check` が、上の文を `error` に入れ、`tls` の情報を残すこと
- `send` を指定した `net_exchange` が、上の文のエラーを返すこと

文書とヘルプには、次の内容を加えます。

- `docs/ja/tools.md` と `docs/en/tools.md` の `net_check`: 待つ間の読み取りエラーの場合の `error` の文
- 同じ文書の `net_exchange`: 送信の前に起きた場合は、`send` を送らずにこのエラーを返すこと
- `internal/tools/help/network.md` の `net_check`: リセットの場合も `error` に入ること

## 上限の記録のコメント (BL-006)

`internal/remotedns/resolver.go` の `register` のコメントを、次の内容に直します。動作は変えません。

```go
// A lookup refused at the stream limit of the bridge is logged and recorded. The target does not
// report the lookups it refuses at its own limit; they are only in its audit log.
```

## 版の更新後に残るもの (BL-007)

`.agents/skills/backscratcher-code-server/SKILL.md` の「After a version update」の最初の段落を、次の内容に直します。`docs/ja/code-server.md` の「版の更新」と同じ内容です。

```markdown
When `version.env` changes to a new code-server version, each target keeps the old installation (about 700 MiB) next to the new one, and `install` asks for another 768 MiB. Two more items can remain:

- The `-remote-dns-v1` copy of the old installation, if `start.sh` created one.
- The old release archive, if it was sent but `install` of that version did not succeed (a successful `install` deletes it).
```

## 受入条件

1. `BL-004` の 3 か所が、上の表の文になっている。時間切れの前に送ったシグナルが残ることを、Linux と macOS のテストで確かめている。
2. 待つ間にリセットされると、`net_check` の `error` に上の文が入り、`tls` の情報が残る。追加したテストが、修正前は失敗し、修正後は成功する。
3. 待つ間にリセットされると、`send` を指定した `net_exchange` が上の文のエラーを返す。追加したテストが、修正前は失敗し、修正後は成功する。
4. 待つ間の出来事のうち、「変更」が「なし」のものの結果が変わらない。既存のテストが成功する。
5. `docs/ja/tools.md`、`docs/en/tools.md`、`internal/tools/help/network.md` の説明が動作と一致し、日英の内容が同じである。
6. `BL-006` のコメントと `BL-007` の段落が、上の内容になっている。
7. この PC の `go vet ./...` と `go test ./...`、PR の CI の全ジョブが成功する。

## ブランチとリリース

ブランチ `fix/symmetry-leftovers` で作業し、アドバイザリ対策の PR #375 がマージされた後の `main` に向けて、新しい PR を作ります。この案件の変更は `v20261223.0.0` には含めません。リリースするかどうかは、成果物の承認のときに確認します。リリース ノートには、`net_check` と `net_exchange` の報告の変更を書きます。
