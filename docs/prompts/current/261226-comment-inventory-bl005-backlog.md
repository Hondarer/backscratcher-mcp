<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-26 11:55:10 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53RvKPTnm897B22P7KU
稼働 OS: Windows
上流文書: `261226-comment-inventory-bl005-overview.md`、`261226-comment-inventory-bl005-design.md`、`261226-comment-inventory-bl005-lightadr.md`
下流文書: なし
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。残課題を対策する場合は新規案件として開始し、このファイルは削除せず継続作業の進行に合わせて随時更新します。
-->

# 261226 残課題 BL-005 の実機確認 残課題一覧

## 案件の識別

案件名: 残課題 BL-005 の実機確認  
作成日: 2026-12-26  
整理状態: 整理済み

## 残課題一覧

Table: 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-001 | Windows で開始に失敗したサービスが処理中と返る | 作業中の発見 | 中 | 対応中 |

## BL-001 Windows で開始に失敗したサービスが処理中と返る

### 概要と問題点

- **現状の事象**: Windows の `svc_control` の `restart` で、サービスが開始の直後にエラーで終了しても、`wait_sec` の時間いっぱい待ち、エラーではなく `in_progress: true` を返します。`service.state` は `stopped` です。`start` も同じ関数 (`startService`) を使います。
- **本来あるべき姿**: 開始に失敗して停止したことがわかった時点で、サービスの終了コードを含むエラーを返します。

### 経緯と見送り理由

- **摘出契機**: IIS の `W3SVC` を、開始できない設定 (`sc.exe config W3SVC type= own`) にして `restart` を呼び出したときに見つけました。30.2[秒] 待って `in_progress: true` が返り、イベント ログ (Service Control Manager の 7024) には、開始に失敗した記録がありました。
- **今回の見送り理由**: この案件は確認と文書の更新だけを対象とし、製品のコードを変えないためです。
- **継続作業での経緯と対処**: 利用者の依頼により、この案件で対策します。

### 影響範囲とリスク

- **影響対象**: `internal/tools/admin_windows.go` の `startService` と `waitServiceState`
- **放置した場合のリスク**: エージェントが、開始に失敗したサービスを開始の途中と誤って判断します。

### 推奨される対応策

- **恒久対応案**: 開始を待つ間に状態が `stopped` に戻ったら、待つのをやめて、`Win32ExitCode` と `ServiceSpecificExitCode` を含むエラーを返します。開始の直後に終了するテスト用のサービスで確かめます。
- **参考情報**: `internal/tools/admin_svc_windows_test.go`
