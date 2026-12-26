<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-26 12:56:36 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53RvKPTnm897B22P7KU
稼働 OS: Windows
上流文書: `261226-comment-inventory-bl005-overview.md`、`261226-comment-inventory-bl005-lightadr.md` (削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261226 残課題 BL-005 の実機確認 最終仕様

## 目的と範囲

自動テストだけで確かめていた次の 2 項目を実際の環境で確かめ、文書の「検証済みの範囲」を更新します。

- 停止に時間のかかる既存の Windows のサービスの、`svc_control` による再起動
- VS Code から開いた bash 以外のターミナルを、`backscratcher-vscode-remote-ssh` の `status.sh` と `cleanup.sh` が検出すること

この確認の中で見つけた、Windows の `svc_control` が開始に失敗したサービスを処理中と返す問題も直します。スキルのスクリプトは変えません。想定と違う動作を見つけた場合は、作業を止め、利用者に確認します。

## 確認の環境

Table: 確認の環境

| 役割 | 環境 |
| --- | --- |
| Windows の接続先、VS Code を動かす PC | 仮想マシン `test-bed` (Windows 11 Enterprise 10.0.26300、x64) |
| VS Code の接続先 | WSL2 の Podman のコンテナー (Oracle Linux 9.8、OpenSSH 9.9p1)。zsh、ksh、tmux と、一般ユーザーを加える |
| `backscratcher` | `main` (`9697b89`) からリポジトリの外にビルドしたもの |
| 仮想マシンの操作 | `tweezers` のセッション (利用者が開始したもの) |

ホストから `test-bed` へは SSH で接続します。鍵はこの確認のために作り、`test-bed` の管理者の公開鍵に加えます。利用者の既存の鍵と `~/.ssh/config` は使わず、変えません。

`test-bed` の VS Code からコンテナーへは、次の順に通ります。ホストのファイアウォールは変えません。

```mermaid
flowchart LR
    A["test-bed の VS Code"] -->|"127.0.0.1:42222"| B["SSH の逆方向の転送<br/>(ssh -R)"]
    B --> C["ホストの backscratcher の<br/>ポート フォワード"]
    C --> D["コンテナーのスキルの sshd<br/>(127.0.0.1:2222)"]
```

Figure: VS Code からコンテナーまでの経路

## 確認の内容

### サービスの再起動

対象は IIS の `W3SVC` です。Windows に含まれるサービスで、処理中の要求が終わるまで停止を待ちます。`test-bed` の `backscratcher` に SSH で接続し、`svc_control` を呼び出します。

Table: サービスの再起動の確認

| 条件 | 期待する結果 |
| --- | --- |
| 15[秒] かかる要求の処理中に、`wait_sec` を既定の 30 で `restart` | 停止を待ってから開始する。状態は `running` で、稼働時間のカウンターが 0 から数え直され、処理中だった要求は応答を返す |
| 15[秒] かかる要求の処理中に、`wait_sec: 3` で `restart` | 停止が終わらず、開始していないことを示すエラーを返す |
| 上のエラーの後 | `svc_status` が `stopping` から `stopped` に変わり、30[秒] 待っても自動では開始しない。`start` で `running` になる |

### ターミナルの検出

スキルの手順 1〜5 で、VS Code 1.151.1 と Remote - SSH 0.128.0 から接続します。VS Code の画面で、zsh と ksh のターミナルを開きます。

Table: ターミナルの検出の確認

| 対象 | 期待する結果 |
| --- | --- |
| VS Code から開いた zsh と ksh のターミナル | `status.sh` がこのスキルのプロセスとして数え、`cleanup.sh` が止める |
| VS Code のターミナルで開いた tmux の中の zsh | `cleanup.sh` の後も残る |
| VS Code を通さずに開いた zsh | `cleanup.sh` の後も残る |

## 開始に失敗したサービスの扱い

Windows の `svc_control` は、待っている間にサービスが止まっても気付かず、`wait_sec` の時間いっぱい待って `in_progress: true` を返します。止まったことがわかった時点で、待つのをやめるように直します。

Table: サービスが止まったときの結果

| 操作 | 条件 | 変更前 | 変更後 |
| --- | --- | --- | --- |
| `start`、`restart` | 0 以外の終了コードで止まった | `wait_sec` まで待って `in_progress` | すぐに、終了コードと、`log_query` で原因を調べる案内を含むエラー |
| `start`、`restart` | 終了コード 0 で止まった (仕事を終えて自分で終わるサービス) | 同上 | すぐに成功を返す。`service.state` は `stopped` |
| `start` | 停止の途中のサービスに実行し、そのまま止まった | 同上 | 開始していないことと、`start` をやり直すことを示すエラー |
| `pause`、`continue` | 目的の状態にならずに止まった | 同上 | すぐに、終了コードを含むエラー |

- `wait_sec` までに開始や停止が終わらない場合の `in_progress` と、`restart` の停止が終わらない場合のエラーは変えません。
- サービス固有の終了コードがある場合 (Windows の終了コード 1066)、エラーにはその値を示します。`svc_status` と `svc_control` の `properties` にも、`ServiceSpecificExitCode` として加えます。
- Linux の動作は変えません。

> [!NOTE]
> 終了コード 0 で止まった場合を成功とするのは、Linux で systemd の `Type=oneshot` のユニットを開始したときの結果と合わせるためです。止まったことは `service.state` でわかります。

変更するファイルは次のとおりです。

- **コード**: `internal/tools/admin_windows.go`、`internal/tools/admin.go` の引数と出力の説明、`internal/tools/help/admin.md`
- **テスト**: 状態の並びを与えて判定を確かめるテストと、実際のサービスのテスト (`admin_svc_windows_test.go`)。後者では、開始の直後にサービス固有の終了コードで終わるサービス、終了コード 0 で終わるサービス、停止の途中での `start` を加えます。実際のサービスのテストは、管理者で動く CI の windows-latest で実行します。
- **文書**: `docs/ja/tools.md` の `svc_status` と `svc_control` の説明と「検証済みの範囲」、および英語版
## テストでの Go のキャッシュの扱い

`internal/testutil` の `RunIsolated` は、テストが利用者のログに書き込まないように、環境変数 `XDG_STATE_HOME` と `LOCALAPPDATA`、macOS では `HOME` を一時ディレクトリに変えます。この影響で、テストの中の `go build` が使うキャッシュの既定の場所も変わります。

Table: 既定の設定で空になるキャッシュ

| OS | 空になるもの | 影響 |
| --- | --- | --- |
| macOS | モジュールとビルドのキャッシュ | モジュールを取得し直す。接続できないとテストが失敗する |
| Windows | ビルドのキャッシュ | すべてのパッケージをビルドし直す |
| Linux | なし | なし |

`RunIsolated` は、環境変数を変える前に `go env` で `GOCACHE` と `GOMODCACHE` の値を調べ、環境変数に設定します。どちらも設定済みのときと、`go` コマンドがないときは何もしません。利用者のログを一時ディレクトリに分ける動作は変えません。

変更するファイルは、`internal/testutil/testutil.go` と、新しいテスト `cmd/backscratcher/gocache_test.go` です。新しいテストは、2 つのキャッシュの場所が、テスト用の一時ディレクトリの外にあることを確かめます。製品の動作と文書は変わりません。
## 文書への反映

- `docs/ja/tools.md` の「`svc_control` の `restart` の、停止に時間のかかる既存の Windows のサービス」の行を `検証済` にし、方法と環境を書きます。
- `docs/ja/vscode-remote-ssh.md` の「VS Code から開いた zsh などのターミナルの検出」の行を `検証済` にし、確かめたシェルと環境を書きます。
- `docs/en/` の 2 つの文書に、同じ変更を同じコミットで入れます。

## 後片付け

- `test-bed` は、作業の前のチェックポイント `before-bl005-verify` に戻し、このチェックポイントを削除します。元からある 4 つのチェックポイントは変えません。電源は、作業の前と同じオフにします。
- ホストでは、この確認で作ったコンテナー、イメージ、鍵、実行ファイルを消します。
- `tweezers` のセッションの終了と、保存したアカウントの削除は、利用者が行います。

## 受入条件

1. 「確認の内容」の期待する結果が、すべて得られること。
2. 日本語版と英語版の記載が一致し、日本語の表記検査と `internal/doclinks` のテスト、CI が成功すること。
3. `test-bed` が作業の前の状態に戻り、この案件で作ったチェックポイントが残っていないこと。
4. 「開始に失敗したサービスの扱い」と「テストでの Go のキャッシュの扱い」の新しいテストが、変更前のコードで失敗し、変更後に成功すること。後者は、キャッシュの場所を環境変数で指定していない Windows と、CI の macOS で確かめる。
5. Windows と Linux の全テストと `make check`、CI が成功すること。

## 記録とリポジトリの操作

作業ブランチ `docs/bl005-real-machine` にコミットして push し、PR を作ります。`main` へのマージとブランチの削除は、成果物の承認の後に行います。

コードの変更は同じブランチに別のコミットで加え、PR #378 の題名と説明を合わせて直します。残課題が残らなければ、`261224-comment-inventory` とこの案件の記録を、マージの前に `docs/prompts/past/` へ移します。
