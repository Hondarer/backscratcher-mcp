<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-08 06:40:00 JST
最終更新エージェント: claude code (back-wsl、session_01KJc53TTm23iHoEaZWZ8FUL)
稼働 OS: Linux (WSL)
上流文書: 261207-multi-agent-iteration2-overview.md (全体管理文書)、261207-multi-agent-iteration2-discussion.md (検討用 Markdown、合意版 1)、261207-multi-agent-iteration2-lightadr.md (簡易 ADR)、261207-multi-agent-remediation-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: 261207-multi-agent-iteration2-backlog.md (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。全体管理文書の再開手順に従ってください。この文書は承認された章 (群) の範囲でだけ、対象成果物の変更の根拠になります。各章の承認の状態は全体管理文書の「対象成果物と合意版」で確認してください。
-->

# 261207 複数エージェント対策 2 最終仕様

ファイル名: `261207-multi-agent-iteration2-design.md`

この文書は、対策元の残課題一覧の 7 件 (群 H、群 I) の対策の最終仕様です。第 1 章は両群に共通する進め方、第 2 章と第 3 章は群ごとの仕様で、承認は第 2 章と第 3 章の章ごとに受け付けます。第 1 章は、最初に承認された章とあわせて有効になります。

## 1. 共通の進め方

### 1.1. 役割と委譲

作業の立案、管理、レビューは claude code (back-wsl) が行い、実施は次の委譲先に依頼します (LADR-001)。課題ごとの委譲先は各章の表に記載します。

| 難易度 | 委譲先 | 起動の形 |
| --- | --- | --- |
| 低 | grok | `grok --always-approve` の非対話の実行 |
| 中 | codex (推論 medium) | `codex exec --sandbox workspace-write -c model_reasoning_effort=medium -C <作業ツリー>` |
| 高 | codex (推論 high) | `codex exec --sandbox workspace-write -c model_reasoning_effort=high -C <作業ツリー>` |
| 中・高の代わり | kiro-cli (モデル auto、claude-opus-5.5) | codex の利用が 5 時間の上限の約 80% に達した場合に使います。`kiro-cli chat --no-interactive --trust-all-tools --model <モデル>` |
| 文章 | agy (モデル gemini-4-neon-medium) | `agy -p --dangerously-skip-permissions --model gemini-4-neon-medium` |

- 委譲先への指示には、対象の課題 ID、この文書の該当節、受入条件、`AGENTS.md` の規約 (UTF-8 / LF、日本語版を先に編集して英語版へ同時に反映、`go build` の出力の扱い、文書の規約) を含めます。
- 委譲先は、課題ごとに `git worktree` で分けた作業ツリーとブランチで作業します。ブランチ名は `fix/bl-NNN-<短い名前>` (文書は `docs/bl-NNN-<短い名前>`) とします。
- 委譲先が受入条件を満たせなかった場合、または claude code のレビューで指摘がある場合は、同じ委譲先に手直しを依頼します。2 回の手直しで解消しない場合は、1 段上の委譲先 (低 → 中 → 高) に引き継ぎます。委譲先が時間切れなどで報告を残さずに終わった場合は、claude code が残った差分をレビューして仕上げます。
- 実施の途中で、この文書にない仕様の判断が必要になった場合は、作業を止め、検討用 Markdown に新しい Q を追加してユーザーに確認します。

### 1.2. Pull Request とマージ

- PR は課題ごとに作ります (LADR-004)。
- PR の説明には、課題 ID、変更の要約、受入条件ごとの確認の結果を記載します。
- claude code は、自身のレビューで指摘が残っていないことと、CI の全ジョブの成功を確かめてから、PR をマージします。CI の失敗が変更と無関係な既知の不安定なテスト (BL-129 など) による場合は、失敗したジョブを 1 回だけ再実行し、再び失敗した場合はマージせずに原因を調べます。
- 積み重ねた PR は作りません。先の PR のマージ後に、`main` から後の課題のブランチを作ります。

### 1.3. 検証の環境

| 環境 | 用途 |
| --- | --- |
| WSL2 (Linux 6.18.58.1-microsoft-standard-WSL2、amd64) | `go test`、`go test -race`、`go vet`、文書のリンクの検査。Go はモジュール キャッシュの Go 1.27.3 を `GOTOOLCHAIN=local` で使います |
| Windows 11 (back-win、非昇格) | Windows PowerShell 5.1 と PowerShell 7 でのスクリプトの確認 |
| Hyper-V の仮想マシン `test-bed` (Windows 10.0.26300、`sshd`、既定のシェルは cmd) | Windows の接続先への SSH の経路での検証。ROUTE は `test-bed` (`~/.ssh/config` の `ProxyCommand` でホストの中継を経由)。作業の前にチェックポイントを作ります |
| GitHub Actions | PR の CI (ubuntu、windows、macos)、リリースのワークフロー |

- back-win への依頼は、セッション間のメッセージで、実行するコマンドと期待する結果を示して行います。結果は全体管理文書の「反映と検証の記録」に残します。
- 負荷をかけた繰り返し実行は、`go test -race -count=1 ./internal/...` を 4 つ並行に動かしながら、対象のテストを `go test -race -count=N -cpu 1,2,4` で実行する形とします (この形で BL-129 が 90 回中 2 回再現しました)。

### 1.4. 作業の順序

同じファイルを変える課題は、次の順で進めます。それ以外は並行して進めます。

1. BL-130 (`docs/*/development.md` のテストの節) → BL-133 (`docs/*/development.md` の設計上の約束と、全文書の図)
2. BL-135 (`docs/*/operations.md`) → BL-133 (`docs/*/operations.md` の図)
3. BL-133 → BL-134 (`docs/*/user-guide.md`、`docs/*/port-forward.md` の検証済みの範囲)
4. BL-132 (確認用のプレリリース) は、この案件のほかの PR をすべてマージした後に行います。

## 2. 群 H この環境で完結する課題

### 2.1. 課題と委譲先

| 課題 ID | 内容 | 難易度 | 委譲先 | PR |
| --- | --- | --- | --- | --- |
| BL-129 | `TestWriteStallWatch` の間欠的な失敗 | 高 | codex (推論 high) | 1 つ |
| BL-131 | `install.ps1` の PowerShell 7 での失敗 | 中 | codex (推論 medium) | 1 つ |
| BL-133 | SKILL.md の見出しと図のキャプション | 文章 | agy | 1 つ |
| BL-135 | 例のユーザー名 `hsagent` | 低 | grok | 1 つ |

### 2.2. BL-129 TestWriteStallWatch

1. 1.3 の負荷をかけた形で `-count=30` (90 回) を実行し、失敗を再現します。失敗は `fair_test.go:151` (最初の `bridge.Write` が `io: read/write on closed pipe` を返す) です。
2. 失敗の時点の状況 (書き込みの経過時間、最後に進んだ時刻、停止の監視が発火したかどうか) を確かめます。必要であれば、テストの中だけで状況を記録する仕組み (テスト用のフック、`t.Logf`) を加えます。
3. 失敗を決定的に起こすテスト (遅延を差し込んで同じ失敗を起こすもの) か、記録した状況で原因を確かめられた場合は、原因を直し、同じ負荷の実行 (`-count=30`、90 回) で失敗しないことを確かめて完了とします。原因がテストの前提 (負荷の下で 2 MiB/s の書き込みが 300ms 以上止まらないこと) にある場合は、テストを直します。製品のコードに原因がある場合は、製品のコードを直します。テストの条件を緩める修正は、条件が厳しすぎることを原因として確かめた場合に限ります。
4. 原因を確かめられない場合は、失敗時の状況をテストのログに出す変更だけを入れ、この案件の残課題一覧に残します (LADR-006)。

> [!IMPORTANT]
> 読解だけで推定した原因の修正では、完了としません。

**受入条件**

- 上の 3 または 4 のどちらで終えたかと、その根拠 (再現の手順、実行の回数と結果) を PR に記載します。
- 3 で終えた場合、負荷をかけた 90 回の実行で失敗が 0 回であること。`go test -race ./internal/channel` (負荷なし) と `go vet ./...` が通ること。

### 2.3. BL-131 install.ps1 と PowerShell 7

対象は `.agents/skills/backscratcher-code-server/scripts/windows/common.ps1` と `install.ps1` です。

1. `Protect-BscsFile` を、Windows PowerShell 5.1 と PowerShell 7 の両方で動く方法に変えます。ACL の内容 (継承を外し、現在のユーザーだけに FullControl) は変えません。方法は `Set-Acl -LiteralPath`、または .NET の版に応じた呼び分け (5.1 は `[System.IO.File]::SetAccessControl`、7 は `[System.IO.FileSystemAclExtensions]::SetAccessControl` と `FileInfo`) のどちらかとし、両方の版で確かめたほうを採用します。
2. `install.ps1` は、`config.yaml` がすでにある場合も、内容を変えずに `Protect-BscsFile` を呼びます (「keeping the existing configuration」の出力は残します)。
3. 権限を設定できなかった場合は、エラーで終了します (現在と同じ)。
4. `Protect-BscsFile` の動作を確かめるテストを、`tests/` の既存の PowerShell のテスト (`engine-range.test.ps1`) と同じ形で加え、CI の windows-latest のジョブで実行します。テストは一時ディレクトリのファイルに対して、継承が外れていることと、アクセス規則が現在のユーザーの FullControl の 1 件だけであることを確かめます。
5. `SKILL.md` と `docs/ja/code-server.md` (英語版も) に PowerShell の版の記載があれば、5.1 と 7 の両方に対応することにそろえます。

**受入条件**

- back-win で、Windows PowerShell 5.1 と PowerShell 7 の両方について、新しいテストが通ること。
- back-win で、PowerShell 7 で `install.ps1` を実行し、`config.yaml` の ACL が本人だけになっていること (`Get-Acl` の結果を PR に記載)。導入済みの code-server がない場合は、`Protect-BscsFile` を既存の `config.yaml` の写しに対して呼ぶ形で確かめます。
- 既存の `config.yaml` (権限が継承のままのもの) に対して `install.ps1` の該当の処理を実行し、内容が変わらず、権限が本人だけになること。
- PSScriptAnalyzer の検査 (CI と同じ設定) で新しい指摘がないこと。CI の全ジョブが成功すること。

### 2.4. BL-133 SKILL.md の見出しと図のキャプション

1. 開発ガイド (`docs/ja/development.md` の「設計上の約束」、英語版も) に、次の 2 つの規則を加えます。
    - **図のキャプション**: Mermaid の図には、コード ブロックの直後に空行を挟んで `Figure: <図の内容>` の 1 行を付けます (表の `Table:` と同じ形)。
    - **SKILL.md の手順の見出し**: 文書の見出しには番号を付けません。例外として、`SKILL.md` の手順の見出しは、本文から「step 5.2」のように番号で参照するため、番号を付けます。
2. `docs/ja` と `docs/en` のすべての Mermaid の図 (日本語版で 16 文書、24 個) に `Figure:` のキャプションを付けます。キャプションは、図の直前の見出しや本文から図の内容を表す短い名詞句にし、英語版は日本語版の訳にします。`session-env.md` の既存の 2 個はそのままにします。
3. `SKILL.md` の番号付きの見出しは変えません。

**受入条件**

- `docs/ja` と `docs/en` で、` ```mermaid ` のブロックの数と、その直後の `Figure:` の行の数が一致すること (claude code が `grep` で確かめ、PR に記載)。
- 日本語版と英語版の図とキャプションの対応が一致すること。
- `go test ./internal/doclinks` と CI の全ジョブが成功すること。

### 2.5. BL-135 例のユーザー名

1. `docs/ja/operations.md` と `docs/en/operations.md` の `hsagent` を、すべて `bsagent` に変えます (各 12 か所。パス、`Match User`、`sudoers` のファイル名と内容を含む)。

**受入条件**

- `git grep -n hsagent -- ':!docs/prompts'` の結果が空であること。
- 変更が `hsagent` から `bsagent` への置き換えだけであること (`git diff --word-diff` で確かめる)。CI の全ジョブが成功すること。

## 3. 群 I 追加の環境を使う課題

### 3.1. 課題と委譲先

| 課題 ID | 内容 | 難易度 | 委譲先 | PR |
| --- | --- | --- | --- | --- |
| BL-130 | Windows の所有者のテスト | 低 | grok | 1 つ (開発ガイドへの記載がある場合) |
| BL-132 | リリースのワークフローの実動作 | - | claude code | なし (確認だけ。不具合があれば修正の PR) |
| BL-134 | Windows の接続先での connect スキルとポート転送 | 中 | claude code (検証)、agy (文書の表の更新) | 1 つ |
| BL-137 | Windows の接続先の出力の文字化け (BL-134 の検証で発見、Q-013) | 低 | grok | 1 つ (BL-134 の文書の PR より前) |

### 3.2. BL-130 Windows の所有者のテスト

1. CI の windows-latest のジョブで、`TestEnsureRefusesADirectoryOfAnotherOwner`、`TestEnsureAcceptsAdministratorsAsOwner`、`TestOpenRefusesAFileOfAnotherOwner` が SKIP ではなく PASS であることを、この案件の PR の CI のログで確かめ、全体管理文書の「反映と検証の記録」に残します。
2. 開発ガイド (`docs/ja/development.md` の「テスト」、英語版も) に、この 3 件は所有者を別の SID に変えるため非昇格の実行では SKIP になり、CI の windows-latest (管理者で実行) で実行されることを記載します。同じ内容の記載がすでにあれば、変更しません。

**受入条件**

- 上の 1 の記録があること。2 の記載が日本語版と英語版で一致し、CI の全ジョブが成功すること。

### 3.3. BL-132 リリースのワークフロー

1. この案件のほかの PR をすべてマージした後、`main` の先頭に `v20261208.0.0-rc.1` のタグを付け、プレリリースとして公開します (`gh release create v20261208.0.0-rc.1 --prerelease --target main`、ノートは確認用である旨の 1 行)。
2. `release.yml` の実行が成功すること、アセットに `-bin.tar.gz`、`-bin.zip`、`SHA256SUMS` があること、ダウンロードしたアセットで `sha256sum -c SHA256SUMS` が通ること、`gh attestation verify <アセット> --repo Hondarer/backscratcher-mcp` が通ることを確かめます。
3. 確かめた後、プレリリースとタグを削除します (`gh release delete v20261208.0.0-rc.1 --cleanup-tag`)。来歴の証明は GitHub に残ります。
4. 不具合が見つかった場合は、プレリリースとタグを削除してから、修正の PR (課題 ID は BL-132) を作り、マージ後に `-rc.2` で 1〜3 をやり直します。

**受入条件**

- 上の 2 の結果と、3 の削除を、全体管理文書の「反映と検証の記録」に残すこと。`gh release list` と `git ls-remote --tags origin` に `v20261208.0.0-rc.*` が残っていないこと。

### 3.4. BL-134 Windows の接続先での検証

作業の前に、`test-bed` のチェックポイントを作ります。

1. `bin/` の `windows-amd64` の実行ファイルを用意し (`make build` など)、ROUTE `test-bed` で次を順に実行します。
    1. `deploy.sh test-bed windows-amd64` → `status.sh test-bed` が `status: consistent` で終わること。
    2. `probe.sh test-bed <配置先>` が成功すること。
    3. `backscratcher` を接続先で動かしたまま (`bridge` で接続した状態)、`uninstall.sh test-bed` を実行し、実行中の `backscratcher.exe` が `failed:` になることを確かめます。接続を閉じてから、もう一度 `uninstall.sh test-bed` を実行し、配置物 (実行ファイル、`.new`、`VERSION`) が残らず、操作ログとセッションの状態が残ることを確かめます。
    4. もう一度 `deploy.sh` で配置し、接続して操作ログを作った後、`uninstall.sh --purge test-bed` で操作ログとセッションの状態も残らないことを確かめます。
2. 同じ接続先に `bridge` で接続し、`forward_open` のローカル転送 (WSL の待ち受け → `test-bed` の中の待ち受け) とリモート転送 (`test-bed` の待ち受け → WSL の待ち受け) で、データが往復することを確かめます。`test-bed` の中の待ち受けには、PowerShell の `TcpListener` などの一時的なものを使い、確認後に止めます。
3. 結果を、`docs/ja/user-guide.md` と `docs/ja/port-forward.md` (英語版も) の「検証済みの範囲」の表に反映します。環境は「Hyper-V の仮想マシンの Windows (10.0.26300)、OpenSSH の `sshd`、既定のシェルは cmd、WSL2 から SSH」と書きます。ホストの中継 (`ProxyCommand`) は検証の環境の都合のため、文書には書きません。確かめられなかった項目は `未検証` のまま残し、理由を本文に書きます。
4. 手順の中でスクリプトや製品の不具合が見つかった場合は、作業を止め、修正の範囲を Q で確認します。

**受入条件**

- 上の 1 と 2 の各手順の結果 (コマンドと要点の出力) を、全体管理文書の「反映と検証の記録」に残すこと。
- 文書の表の変更が日本語版と英語版で一致し、`go test ./internal/doclinks` と CI の全ジョブが成功すること。
- 検証の後、`test-bed` に検証で配置したもの (`backscratcher.exe`、一時的な待ち受け) が残っていないこと。

### 3.5. BL-137 Windows の接続先の出力の文字化け

1. `.agents/skills/backscratcher-connect/scripts/ps.sh` の `ps_encode` が先頭に加える行に、`[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)` を加えます。ほかのスキルに同じ `ps.sh` の複製がある場合は、共通の補助処理の正本 (開発ガイドの「スキル間で共有するシェルの補助処理」) を直し、複製へ反映します。
2. スクリプトのテスト (`tests/*.test.sh`) で `ps_encode` の出力を確かめているものがあれば、合わせて直します。

**受入条件**

- `test-bed` で、`backscratcher.exe` を動かしたままの `uninstall.sh test-bed` の `failed:` の理由が、手元で正しく読めること。日本語を含む名前のファイルを `--version` で確かめる経路など、ASCII 以外の文字を含む出力が正しく表示されること (確かめた内容を全体管理文書に記録)。
- `deploy.sh`、`status.sh`、`uninstall.sh`、`detect.sh` を `test-bed` で実行し、結果が変わらないこと。
- shellcheck、スクリプトのテスト、CI の全ジョブが成功すること。

## 4. 対策元の残課題一覧の更新

- 各課題の PR をマージした時点で、対策元 `261207-multi-agent-remediation-backlog.md` の該当の課題の状態を「解決済み」(BL-129 を 2.2 の 4 で終えた場合は「継続」) にし、「継続作業での経緯と対処」に PR の番号と結果を記載します。
- この案件の対象外の 23 件 (群 A、F、G) と、この案件の作業中に見つけた事項は、第 3 ゲートの前に、この案件の残課題一覧 (`261207-multi-agent-iteration2-backlog.md`) に転記します。BL-136 はすでに記録済みです。
