<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-12 22:30:16 JST
最終更新エージェント: claude code (session_01KJc53TY7DWduPCcQpmDeZB)
稼働 OS: Linux (WSL)
上流文書: `261212-backlog-iteration9-overview.md` (全体管理文書)、`261212-backlog-iteration9-discussion.md` (検討用 Markdown)、`261212-backlog-iteration9-lightadr.md` (簡易 ADR)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認し、決定事項を簡易 ADR で、判断の経緯を検討用 Markdown の Q&A で確認します。存在しない場合は、この文書を単体の最終仕様として扱います。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261212 残課題対策 9 最終仕様

ファイル名: `261212-backlog-iteration9-design.md`

この文書は、C-1 (シンボリック リンクの項目そのものを変える操作の許可の検査。前の案件の BL-189 を含む)、C-2 (Windows の Job Object の設定の失敗)、C-3 (パスワードが必要な `sudo` の後に残ったプロセス)、C-5 (中継 2 台の SSH 経路)、C-4 (内部の DNS サーバーへのフォールバック)、C-6 (`session logs` の `--tail` と `--follow`)、C-8 (帯域の狭い経路での転送の偏り) と、リリースの最終仕様です。第 1 章は共通の進め方、第 2 章から第 8 章は項目ごとの仕様、第 9 章はリリース、第 10 章は知見の反映計画、第 11 章は残課題一覧の扱いです。

確認で決まっていない細部のうち、既存の実装や規約から選べるものは、この文書が選んだ内容を「設計の選択」と書き、第 12 章に一覧にしています。行番号とコードの引用は `main` の `29b3b8b` のものです。作業の時点の行は、内容で探します。

## 1. 共通の進め方

### 1.1. 役割と委譲

作業の立案、管理、レビュー、マージは、まとめ役の claude code が行います。実装と調査は kiro-cli に委譲します。codex は使いません。

| 区分 | 担当 |
| --- | --- |
| PR の実装 (PR-01〜PR-07)、C-8 の計測の仕組みと原因の調査 (第 8 章) | kiro-cli (`kiro-cli chat --no-interactive --trust-all-tools --model auto`)。まとめ役がレビューする |
| CI の結果の確認、C-3 と C-8 の結果の分析、リリース (REL-01)、CI の失敗の手直し、commit と push | まとめ役の claude code |

Table: 担当

- モデルは `auto` (`kiro-cli chat --list-models` の既定) を使います。
- 委譲した作業の品質が悪い状態が続いたとまとめ役が判断した場合は、その作業 (1 つのブランチ) だけ `--model claude-opus-5.5` に切り替えます。次の作業は `auto` に戻します。切り替えたときは、判断の理由 (差し戻しの内容) を全体管理文書の経緯に書き、ユーザーに報告します。
- kiro-cli は、PR ごとの作業ツリーの中で、標準入力を閉じて (`< /dev/null`) 動かします。commit と push は、まとめ役が行います。
- kiro-cli への指示には、項目の ID、この文書の該当の節、受入条件、`AGENTS.md` の規約 (UTF-8 / LF、日本語版を先に編集して英語版へ同じコミットで反映、`go build` の出力の扱い、文書の規約)、`docs/ja/development.md` の設計上の約束を含めます。
- 実装は、PR ごとに `git worktree` で分けた作業ツリー (`/home/user/backscratcher-mcp-wt/it9-<短い名前>`) とブランチで行います。ブランチ名は、機能の追加が `feat/it9-<短い名前>`、修正が `fix/it9-<短い名前>`、テストと CI だけが `test/it9-<短い名前>` または `ci/it9-<短い名前>`、文書だけが `docs/it9-<短い名前>` です。
- この文書にない仕様の判断が必要になった場合は、作業を止め、検討用 Markdown に新しい Q を追加してユーザーに確認します。この文書が「Q で確認する」と書いた場合も同じです。
- 全体管理文書の作業 WBS、経緯、反映と検証の記録と、残課題一覧 (対策元とこの案件) は、PR の作成、マージ、確認のたびに、まとめ役が更新します。

### 1.2. Pull Request とマージ

- コミットと PR の題名は、既存の形 (`feat(<範囲>): ...`、`fix(<範囲>): ...`、`test(<範囲>): ...`、`ci: ...`、`docs(<範囲>): ...`) に合わせます。PR の説明には、項目の ID、変更の要約、受入条件ごとの確認の結果を記載します。
- まとめ役は、自身のレビューで指摘が残っていないことと、CI の全ジョブの成功を確かめてから、PR をマージします。CI の失敗が変更と無関係に見える場合も、失敗したテストの名前と出力を全体管理文書に記録してから、失敗したジョブを 1 回だけ再実行します。再び失敗した場合は、マージせずに原因を調べます。再実行で成功した失敗は、この案件の残課題一覧に追記します。
- 文書を変える PR は、プッシュの前に `go test ./cmd/backscratcher ./internal/doclinks` と `make check-encoding check-modes` を実行します。
- ツールの動作を変える PR は、ツールの説明、`help_get` の該当のトピック (`internal/tools/help/*.md`)、日英の文書を、同じ PR で更新します。
- 文書には、変更の前の動作と、作業の経緯を書きません。日本語版 (`docs/ja/`) を先に編集し、同じコミットで英語版 (`docs/en/`) へ反映します。
- 互換性に関わる変更は、2.4 節 (リンクの項目の許可の判定の変化) だけです。ほかに必要だと分かった場合は、作業を止めて Q を追加します。

### 1.3. 検証の環境

| 環境 | 用途 |
| --- | --- |
| WSL2 (Linux 6.18.58.1-microsoft-standard-WSL2、amd64、Oracle Linux 8.10) | `go vet`、`go test`、`make check-encoding check-modes`、文書のリンクの検査、C-5 と C-8 のコンテナーでの確認 (Podman)。Go は `go.mod` の `toolchain` の版 (go1.27.5) |
| GitHub Actions | PR の CI。Windows は `windows-latest`、macOS は `macos-latest` と `macos-26-intel`、arm64 の Linux は `ubuntu-24.04-arm`。C-3 は `sudo` ジョブ、C-4 は `dns-lib` ジョブ、C-5 は `skills` ジョブ |
| 手元の Windows (WSL のホスト) | C-2 の Windows のテスト (`GOOS=windows go test -c` で作ったテストのバイナリーを `$env:TEMP` で実行し、終わったら消す) |

Table: 検証の環境

- バイナリーが必要な検証では、`make build` (`dist/`)、または `-o` でリポジトリの外を指定した `go build` を使います。
- 手元の Windows の設定は変えません。

### 1.4. 作業の順序

「先行」の列が空の項目は、ほかの項目と並行して準備できます。同じファイルを変える PR は、先の PR のマージ後の `main` から、後の PR のブランチを作るか、リベースします。

| 順 | 番号 | 項目 | 内容 | 確認の方法 | 先行 |
| --- | --- | --- | --- | --- | --- |
| 1 | PR-01 | C-1 | リンクの項目そのものを変える操作の許可の検査 (第 2 章) | 自動テスト、CI (`windows-latest` を含む) | |
| 2 | PR-02 | C-2 | Job Object の設定の失敗の経路のテストと文書 (第 3 章) | 自動テスト、手元の Windows、CI | |
| 3 | PR-03 | C-3 | 呼び出しの終了後に残ったプロセスの、接続の終了時の観測 (第 4 章) | CI の `sudo` ジョブ | |
| 4 | PR-03b | C-3 | 残る場合の修正 (4.4 節。直し方は Q で決める) | 自動テスト、CI の `sudo` ジョブ | PR-03 |
| 5 | PR-04 | C-5 | 中継 2 台の経路の `--args-b64` の受け渡し (第 5 章) | `ssh-e2e.test.sh`、CI の `skills` ジョブ | |
| 6 | PR-05 | C-4 | 内部の DNS サーバーだけにある名前のフォールバック (第 6 章) | 自動テスト、CI の `dns-lib` ジョブ | |
| 7 | PR-06 | C-6 | `session logs` の `--tail` と `--follow` (第 7 章) | 自動テスト、CI | |
| 8 | PR-07 | C-8 | 帯域の偏りの計測の仕組み (第 8 章) | 計測の繰り返し (手元、コンテナー) | |
| 9 | PR-08 | C-8 | 原因に応じた修正 (8.4 節。直し方は Q で決める) | 計測の繰り返し、自動テスト、CI | PR-07 |
| 10 | REL-01 | リリース | この案件の変更を含むリリース (第 9 章) | アーカイブ、チェックサム、署名、版の報告 | PR-01〜PR-08 |

Table: 作業の順序

- PR-03b と PR-08 は、調査の結果、直すものがない場合は作りません (欠番にします)。
- 検討文書 (この案件の文書と、対策元の残課題一覧の更新) は、ブランチ `docs/it9-start` (PR #258) に積みます。上の PR には数えません。

## 2. C-1 リンクの項目そのものを変える操作の許可の検査 (PR-01)

### 2.1. 目的と範囲

シンボリック リンク (Windows ではジャンクションを含む) の項目そのものを消す、置き換える、動かす、作る操作の書き込みの許可を、リンクを置くディレクトリ (解決したもの) とリンクの名前で検査します。リンク先では検査しません。

- 許可の外に置かれ、許可の内を指すリンクは、変えられなくなります (今は変えられます)。
- 許可の内に置かれ、許可の外を指すリンクは、変えられるようになります (今は拒否されます。前の案件の BL-189)。
- リンクを通る書き込み (リンクの指すファイルの内容への書き込み、権限の変更) は、今と同じく、リンク先で検査します。
- 読み取りの検査 (`CheckRead`) は変えません。

### 2.2. 検査の関数

`internal/policy` に、項目そのものの書き込みを検査する関数を加えます (設計の選択 1)。

```go
// CheckWriteEntry verifies that changing the directory entry pth itself (removing, replacing,
// renaming or creating it) is permitted. The parent directory is resolved, the final element is not.
func (p *Policy) CheckWriteEntry(pth string) error
```

- 判定するパスは、`filepath.Abs` の後、親のディレクトリを `resolveExisting` で解決したものに、最後の要素 (`filepath.Base`) を付けたものです。そのパスが `writeRoots` のどれかの下にある (`Within`) 場合に許可します。
- 最後の要素がリンクでない場合、判定の結果は `CheckWrite` と同じです。許可のルートそのもの (例: `--allow-path /srv/www` での `/srv/www`) は、今と同じく許可します。
- 拒否のエラーの文は、`CheckWrite` と同じ形 (`policy: write access to PATH is not allowed (allowed: ...)`) です。
- `writeRoots` がない場合 (制限なし) は、常に許可します。

### 2.3. 適用する操作

まとめ役が読んだ段階の、項目そのものを変える操作は次のとおりです。実装では、`internal/tools` と `internal/bridge` の `CheckWrite` の呼び出しと、`os.Remove`、`os.RemoveAll`、`os.Rename`、`os.Symlink` の呼び出しをすべて点検し、項目そのものを変える箇所に `CheckWriteEntry` を使います。点検で、表にない箇所が見つかった場合は、同じ規則で直し、PR の説明に記載します。

| 操作 | 今の検査 | 変更後の検査 |
| --- | --- | --- |
| `fs_remove` の `path` | `CheckWrite(path)` (`FsRemoveInput.PathArgs`) | `CheckWriteEntry(path)` |
| `fs_symlink` の `path` (作成と `overwrite`) | `CheckWrite(path)` | `CheckWriteEntry(path)` |
| `fs_move` の `source` と `destination` | `CheckWrite` を両方に | `CheckWriteEntry` を両方に |
| `fs_copy` の `destination` | `CheckWrite(destination)` | `CheckWriteEntry(destination)`。ディレクトリの複製で、転送先の中の項目を置き換える場合 (`overwrite`) も、項目そのものの規則で判断する (2.5 節) |
| `transfer_pull` のリンクの作成と置き換え (`pullLink`) | `CheckWrite(name)` | `CheckWriteEntry(name)` |
| `transfer_pull` の `delete` | `CheckWrite(filepath.Dir(name))` | `CheckWriteEntry(name)` (判定は同じで、関数をそろえる) |
| `transfer_pull` のファイルの書き込み (既存の項目を置き換える場合) | `CheckWrite(target)` | 書き込みが一時ファイルからの改名で項目を置き換える場合は `CheckWriteEntry(target)`。リンクを通して書く場合は `CheckWrite(target)` のまま |
| `transfer_push` の接続先の操作 (`fs_symlink`、`fs_remove`、ファイルの書き込み) | 接続先のツールの検査 | 接続先のツールの変更 (上の行) による。`bridge` の側の変更はない |
| `fs_write`、`fs_edit`、`fs_chmod`、`fs_mkdir` | `CheckWrite(path)` | 変えない。ただし、点検で、既存の項目を改名で置き換える処理が見つかった場合は、その処理を `CheckWriteEntry` にする |

Table: 適用する操作

- `PathArgs` は、読み取り、書き込み、項目の書き込みの 3 種類を返せるように、別のインターフェイス (例: `entryPathArgs`) を加えます (設計の選択 2)。`checkPolicy` は、それを持つ入力型では、項目の書き込みのパスを `CheckWriteEntry` で検査します。
- `fs_remove` の `recursive` でディレクトリを消す場合は、ディレクトリそのものを `CheckWriteEntry` で検査します。中の項目は、そのディレクトリの下にあるため、個別には検査しません (今と同じです)。

### 2.4. 互換性

- 許可の外に置かれ、許可の内を指すリンクを、`fs_remove`、`fs_symlink`、`fs_move`、`fs_copy`、転送で変える操作は、拒否されるようになります。
- 許可の内に置かれ、許可の外を指すリンクを、同じ操作で変えることは、許可されるようになります。リンク先は変わりません。
- 許可の規則を指定していない接続先 (既定) の動作は変わりません。

### 2.5. テスト

`internal/policy`、`internal/tools`、`internal/bridge` の自動テストに、次を加えます。Windows では、シンボリック リンクを作れない環境 (権限がない場合) は、今のテストと同じく SKIP にします。ジャンクションは、Windows で作れる場合に同じ表を確かめます。

| 場合 (許可は `www`) | 期待 |
| --- | --- |
| `CheckWriteEntry(etc/x)`、`etc/x -> www/y` | 拒否 |
| `CheckWriteEntry(www/out)`、`www/out -> etc` | 許可 |
| `CheckWriteEntry(www)` (ルートそのもの) | 許可 |
| `CheckWriteEntry(www/sub/new)`、`www/sub` は無い | 許可 (今の `CheckWrite` と同じ) |
| `CheckWriteEntry(lnk/new)`、`lnk -> etc` は許可の内に置かれたリンクで、その下の新しい項目 | 拒否 (親は解決する) |
| `fs_remove` で `etc/x` (許可の外のリンク) | 拒否され、リンクは残る |
| `fs_remove` で `www/out` (許可の外を指すリンク) | リンクだけ消え、`etc` の中身は変わらない |
| `fs_symlink` の `overwrite` で `etc/x` | 拒否 |
| `fs_move` の `source` が `etc/x`、`destination` が `www/z` | 拒否 |
| `fs_move` の `destination` が `etc/x` (既存のリンク) | 拒否 |
| `fs_copy` の `overwrite` で `destination` が `etc/x` | 拒否 |
| `fs_copy` の `overwrite` で `destination` が `www/out` | 許可され、リンクが通常のファイルに置き換わり、`etc` は変わらない |
| `fs_write` で `www/out/f` (`www/out -> etc`) | 拒否 (リンク先で検査。今と同じ) |
| `transfer_pull` の `delete` で、転送先の `www/out` (許可の外を指すリンク) | 消える |
| `transfer_pull` のリンクの置き換えで、転送先の `etc/x` | `error` の行 |

Table: C-1 のテスト

### 2.6. 文書

- `docs/ja/tools.md` と `docs/en/tools.md` の許可の規則の説明に、項目そのものを変える操作の判定 (リンクを置くディレクトリとリンクの名前) と、リンクを通る書き込みの判定 (リンク先) を書きます。前の案件で書いた非対称の記載 (`fs_remove` が許可の外を指すリンクを消せない) を、この規則に書き換えます。
- `docs/ja/client.md` と `docs/en/client.md`、`internal/tools/help/transfer.md` の、転送の `delete` とリンクの許可の記載を、同じ規則にそろえます。
- `fs_remove`、`fs_symlink`、`fs_move`、`fs_copy` のツールの説明 (スキーマ) は、許可の規則に触れている場合だけ直します。

### 2.7. 受入条件

- 2.5 節の表のテストが、CI の全ジョブで成功する。
- 2.3 節の点検の結果 (項目そのものを変える箇所と、変えた関数) が PR の説明にある。
- 2.6 節の文書が日英で更新され、リンクの検査が成功する。

## 3. C-2 Windows で Job Object の設定に失敗した場合 (PR-02)

### 3.1. 目的と範囲

Windows で、起動時に `backscratcher` 自身を Job Object に入れる処理 (`proc.KillChildrenOnExit`) が失敗した場合の、今の動作 (警告を出して起動を続ける) を保ち、文書とテストをその動作に合わせます。

### 3.2. 動作

- `cmd/backscratcher/main.go` の `run` は、`KillChildrenOnExit` の失敗を、標準エラー (ログ) に `warning: commands may outlive backscratcher if it is killed: <エラー>` と出して、起動を続けます (今と同じ)。
- 失敗の理由の文 (`create job object: ...`、`set job object limits: ...`、`assign backscratcher to the job object: ...`) は変えません。

### 3.3. テスト

- `main` の `run` が呼ぶ関数を、テストで差し替えられる変数 (例: `var killChildrenOnExit = proc.KillChildrenOnExit`) にします (設計の選択 3)。
- テストは、その変数を常に失敗する関数に差し替えて `run` の起動の部分を実行し、警告の 1 行が出ることと、起動が続く (サーバーが MCP の `initialize` に応える) ことを確かめます。OS を問わず実行します。
- `internal/proc` の Windows のテストに、`AssignProcessToJobObject` の失敗の経路を確かめるテストは加えません (既に Job Object に入ったプロセスでも、Windows 8 以降は入れ子の Job Object に入れるため、失敗を確実に起こす方法がないためです。設計の選択 4)。

### 3.4. 文書

- `docs/ja/development.md` と `docs/en/development.md` の、`backscratcher` 自体が強制終了された場合の表の Windows の行の「残留しうるケース」を、「Job Object の設定に失敗した場合 (起動時に `warning: commands may outlive backscratcher if it is killed` を出す)」に書き換えます。
- 同じ文書の検証済みの範囲に、失敗の経路の行 (警告と起動の継続。自動テスト) を加えます。

### 3.5. 受入条件

- 3.3 節のテストが、CI の全ジョブで成功する。
- 手元の Windows で、`cmd/backscratcher` のテストのバイナリーの該当のテストが成功する。
- 3.4 節の文書が日英で更新される。

## 4. C-3 パスワードが必要な sudo の後に残ったプロセス (PR-03、PR-03b)

### 4.1. 目的と範囲

パスワードが必要な `sudo` の接続先で、`exec_sudo` の呼び出しの終了後にプロセスグループに残った root のプロセスが、接続の終了時に終わるかを、CI の `sudo` ジョブで確かめます。残る場合は、原因を調べ、直し方を Q で確かめてから、この案件で直します。

### 4.2. 観測のテスト (PR-03)

- `internal/server` (今の `TestSudoConnectionEnd` と同じ `sudo_test.go`) に、テスト `TestSudoLeftoverAtConnectionEnd` を加えます (設計の選択 5)。
    1. パスワードが必要な利用者でサーバーを起動し、`exec_sudo` で、背景にプロセスを残してすぐ終わるコマンド (例: `sh -c 'sleep 300 & echo $!'`) を実行します。呼び出しは成功で終わります。
    2. 残したプロセスの PID が動いていることを確かめます。
    3. サーバーの標準入力を閉じて、接続を終了させます。
    4. 最大 10 秒、残したプロセスが終わるかを観測します。
    5. 観測した結果を `leftover-at-connection-end:` で始まる 1 行でログに出します (例: `leftover-at-connection-end: ended in 120ms`、`leftover-at-connection-end: still running after 10s (pid 1234)`)。
    6. 残った場合は、テストの最後に、パスワードありの `sudo -A` で `kill -KILL` して片付けます。
- PR-03 のテストは、観測を目的にし、プロセスが残っても失敗にしません (原因の調査のためです)。プロセスが残った場合も、終わった場合も、CI のログから `sudo` の種類 (sudo-rs、従来の sudo) と `use_pty` の有無ごとの結果を読みます。
- CI の `sudo` ジョブは、`TestSudoConnectionEnd` と同じく、このテストを各回で実行し、SKIP になった場合はジョブを失敗させます。

### 4.3. 結果の扱い

- 4 つの組み合わせ (sudo-rs と従来の sudo、`use_pty` の無効と有効) のすべてで終わった場合: 文書の未検証の行を検証済みに書き換え、制限の「残る場合があります」の文を、確かめた組み合わせに合わせて書き換えます。テストは、残った場合に失敗する形に変えます。PR-03b は作りません。
- 1 つでも残った場合: 原因 (呼び出しの終了後の終了が `sudo -n` のため、`timestamp_timeout=0` では認証に失敗すること、と考えています) をログで確かめ、直し方の候補を Q で確認してから PR-03b で直します。

### 4.4. 修正 (PR-03b)

直し方は [Q-022](261212-backlog-iteration9-discussion.md#q-022-c-3-sudo-の呼び出しの後に残ったプロセスの直し方) で決めました (A)。原因は、接続の終了時の後片付け (`internal/proc/groups_unix.go` の `killGroup`) が `sudo -n` を使い、パスワードを渡す仕組み (askpass の FIFO) が呼び出しの終わりに消えていることです。

- `password` を指定した `exec_sudo` の呼び出しが終わったとき、記録した root のグループにプロセスが残っていれば、パスワードを、そのグループの記録とともにメモリーにだけ保ちます (`proc.Elevation.Password`、`Groups.keepPassword`)。グループが空なら保ちません。
- 保っている間は、約 10 秒ごとにグループを調べ、空になっていれば記録とパスワードを捨てます。保っているパスワードがなくなれば、調べるのをやめます。
- 接続の終了時は、パスワードを保っているグループを、新しい askpass の FIFO を作って `sudo -A kill -KILL -- -<グループ>` で終了させ、FIFO を片付けます。保っていないグループは、今と同じく `sudo -n` で終了させます。
- PR-03 のテスト (`TestSudoLeftoverAtConnectionEnd`) を、残った場合に失敗する形に変えます。保つ処理と捨てる処理は、生存の判定と終了の関数を差し替えた単体テストで確かめます。

### 4.5. 文書

- `docs/ja/development.md` と `docs/en/development.md` の、sudo のコマンドの終了の検証状況の表の「呼び出しの終了後に残ったプロセスの、接続の終了時の終了」の行と、`exec_sudo` の制限の文を、結果に合わせて書き換えます。

### 4.6. 受入条件

- CI の `sudo` ジョブで、4 つの組み合わせの観測の 1 行がログに出る。
- 結果が全体管理文書の反映と検証の記録にある。
- 4.3 節のとおり、文書とテスト (と、必要なら PR-03b の修正) がそろう。

## 5. C-5 中継 2 台の SSH 経路の `--args-b64` の受け渡し (PR-04)

### 5.1. 目的と範囲

`--args-b64` の値が、中継 2 台の SSH 経路で、接続先に正しく渡ることを、Linux の POSIX のシェル (bash、zsh、dash) で確かめます。bash、zsh、dash 以外の POSIX のシェルは対象外で、文書に未検証と明記します。

### 5.2. 経路

`.agents/skills/backscratcher-connect/tests/ssh-e2e.test.sh` の、今の中継 1 台の経路 (同じコンテナーに別のアカウントで `127.0.0.1` へ入る) を延ばし、中継 2 台の経路を加えます (設計の選択 6)。

| コンテナー | 中継 1 (シェル) | 中継 2 (シェル) | 接続先 (シェル) |
| --- | --- | --- | --- |
| Oracle Linux 10 | `e2e-hop` (bash) | `e2e-hop2` (zsh、新しいアカウント) | `e2e-zsh` (zsh) |
| Debian 13 | `e2e-hop` (dash) | `e2e-hop2` (dash、新しいアカウント) | `e2e-dash` (dash) |

Table: 中継 2 台の経路

- 経路の指定は、スキルの `remote.sh` の中継の書式 (`hop1,hop2,target`) に従います。中継のアカウントの鍵と `known_hosts` は、今の `setup_hop` と同じく、テストの一時ディレクトリから入れます。
- `probe.sh` で、今の中継 1 台の経路と同じ値 (空白、引用符、`$`、改行を含む値) が、接続先で同じ値として届くことを確かめます。

### 5.3. 文書

- `docs/ja/reference.md` と `docs/en/reference.md` の検証済みの範囲の `--args-b64` の行を、次の 2 行に分けます。
    - 中継 2 台の経路 (bash から zsh を経て zsh、dash から dash を経て dash): 検証済 (`ssh-e2e.test.sh`、CI の `skills` ジョブと手元の Podman。環境は今の行と同じ書き方)。
    - bash、zsh、dash 以外の POSIX のシェルの接続先と中継: 未検証。
- 中継 3 台以上の経路は、文書の制限に、確かめた範囲が中継 2 台までであることを書きます (設計の選択 7)。

### 5.4. 受入条件

- 手元の Podman と CI の `skills` ジョブで、`ssh-e2e.test.sh` の中継 2 台の経路が成功する。
- 5.3 節の文書が日英で更新される。

## 6. C-4 内部の DNS サーバーだけにある名前のフォールバック (PR-05)

### 6.1. 目的と範囲

`--remote-dns-fallback` で、接続元が「名前がない」と答えた名前を、接続先の DNS サーバー (`/etc/resolv.conf` の `nameserver`) で解決できることを、自動テストで確かめます。IPv6 だけの環境は対象外で、文書の未検証の行を残します。

### 6.2. テスト

- `internal/remotedns` のテストに、`TestHookFallbackInternalDNS` を加えます (設計の選択 8)。
    - テストは、`127.0.0.1:53` (UDP と TCP) で、1 つの名前 (例: `backscratcher-internal.test`) にだけ A レコード (例: `198.51.100.8`) を答える DNS サーバーを、`golang.org/x/net/dns/dnsmessage` で動かします。ほかの名前は `NXDOMAIN` です。
    - アダプターを読み込んだプロセスで `getaddrinfo` を呼び、接続元 (テストの中の解決役) が「名前がない」と答えた場合に、`198.51.100.8` が返ることを確かめます。`--remote-dns-fallback` なしでは `EAI_NONAME` であることも確かめます。
    - 環境変数 `BACKSCRATCHER_TEST_DNS_RESOLVER=1` がない場合は SKIP にします。
- CI の `dns-lib` ジョブの AlmaLinux 8 のコンテナーの手順で、`/etc/resolv.conf` を `nameserver 127.0.0.1` に置き換え、`BACKSCRATCHER_TEST_DNS_RESOLVER=1` を渡し、テストの対象 (`HOOK_TESTS`) にこのテストを加えます。GitHub ランナーの glibc の手順では実行しません (ランナーの名前解決の設定を変えないためです)。
- SKIP になった場合にジョブを失敗させる検査を、今の `TestHookFallback` と同じ形で加えます。

### 6.3. 文書

- `docs/ja/remote-dns.md` と `docs/en/remote-dns.md` の検証済みの範囲の「接続先の内部の DNS サーバーだけにある名前のフォールバック」の行を、検証済 (自動テスト。CI の `dns-lib` ジョブの AlmaLinux 8 (glibc 2.28) のコンテナー。テストの中の DNS サーバー) に書き換えます。
- 「IPv6 のみの環境での名前解決」の行は、未検証のまま残します。

### 6.4. 受入条件

- CI の `dns-lib` ジョブ (amd64 と arm64) で、`TestHookFallbackInternalDNS` が成功する (SKIP でない)。
- 6.3 節の文書が日英で更新される。

## 7. C-6 `session logs` の `--tail` と `--follow` (PR-06)

### 7.1. 目的と範囲

`backscratcher session logs` に、末尾の行数の指定 `--tail N` と、追記を追い続ける `--follow` を加えます。短い形 (`-n`、`-f`) は加えません。

```text
backscratcher session logs [--session NAME] [--previous] [--tail N] [--follow]
```

### 7.2. `--tail N`

- ログの末尾の `N` 行を出します。行は改行 (`\n`) で区切ります。末尾に改行のない行も 1 行に数えます。ログが `N` 行以下なら、全体を出します (設計の選択 9)。
- `N` は 0 以上の整数です。0 は何も出しません (`--follow` と組み合わせると、追記だけを出します)。負の値と整数でない値は、使い方の誤り (終了コード 2) です。
- 指定しない場合は、今と同じく全体を出します。
- `--previous` と組み合わせられます (直前のログの末尾を出します)。
- 出力は、ログに書かれたバイトのままです (今と同じ)。

### 7.3. `--follow`

- ログを出した後 (`--tail` があればその分を出した後)、追記を出し続けます。
- セッションが終了したら、残りの追記を出して、終了コード 0 で終わります。セッションの終了は、`session status` と同じ方法 (セッションのソケットへの問い合わせ) で判定し、追記の確認と合わせて一定の間隔 (例: 200 ミリ秒) で確かめます (設計の選択 10)。
- 指定したセッションが動いていない場合は、今のログ (`--tail` の分) を出して、すぐに終了コード 0 で終わります。
- 割り込み (Ctrl+C) では、終了コード 5 (`cmdline.ExitInterrupted`) で終わります (設計の選択 11)。
- 追っている間に、ログの置き換え (`NAME.log` から `NAME.log.1` への改名) は起こりません (同じ名前のセッションが動いている間は、`session start --detach` が失敗するためです)。そのため、置き換えの扱いは設けません。
- `--follow` と `--previous` の同時の指定は、使い方の誤り (終了コード 2) です。
- ログがない場合は、今と同じく `no log of session "NAME"` で終了コード 1 です。
- Windows では、ログを削除を許す共有モードで開く今の `openLog` を使います。

### 7.4. テスト

`internal/session` の自動テスト (`logs_test.go`) に、次を加えます。

- `--tail` の 0、1、行数より多い値、末尾に改行のない行、負の値 (終了コード 2)、整数でない値 (終了コード 2)、`--previous` との組み合わせ。
- `--follow` で、追記が出ること、セッションの終了で残りを出して終了コード 0 で終わること、動いていないセッションですぐ終わること、`--previous` との組み合わせが終了コード 2 であること。
- 割り込みの終了コードは、割り込みを模した `context` の取り消しで確かめます (設計の選択 12)。

### 7.5. 文書

- `docs/ja/cli-without-mcp.md` と `docs/en/cli-without-mcp.md` の書式、説明、検証済みの範囲を更新し、制限の「追従 (`-f`) と行数の指定はありません」の文を消します。
- `docs/ja/client.md` と `docs/en/client.md` の書式と表の `session logs` の行を更新し、「追従と行数の指定はない」を消します。
- `backscratcher session logs --help` の使い方 (`logsUsage`) を更新します。
- `backscratcher-cli` スキルの手順に `session logs` の記載がある場合は、`--tail` と `--follow` を加えます。

### 7.6. 受入条件

- 7.4 節のテストが、CI の全ジョブ (`windows-latest` を含む) で成功する。
- 7.5 節の文書が日英で更新される。

## 8. C-8 帯域の狭い経路での転送の偏り (PR-07、PR-08)

### 8.1. 目的と範囲

帯域の狭い SSH の経路で、大きなファイル転送の最中に、ポート転送のデータが回線を等しく分け合わない (1[MiB/s] の回線で 6.5%) 現象を、繰り返し計測できる形にし、原因を特定します。直し方は、原因が分かった後に Q で決めてから直します。

### 8.2. 計測の仕組み (PR-07)

次の 2 つを用意します (設計の選択 13)。

1. **プロセス内の計測**: `internal/channel` に、帯域を抑えた回線 (今の `rateWriter` を使う) の上で、ファイル転送に相当するストリーム (並列 4) とポート転送に相当するストリーム (1) を同時に流し、各ストリームが運んだバイト数と、回線を通ったバイト数に対する割合を出すテストを加えます。環境変数 `BACKSCRATCHER_TEST_BANDWIDTH=1` がない場合は SKIP にし、CI では実行しません。結果は `share:` で始まる 1 行で出します。
2. **実際の SSH の経路での計測**: 手元の Podman の Oracle Linux 10 のコンテナーへの SSH の経路に、両方向の速度を抑える中継 (`ProxyCommand`) を挟み、`session start` の上で `transfer_push` (64[MiB]、`parallel` は 4) と、同じ向きにデータを送り続けるローカル転送を同時に動かして割合を出すスクリプトを、`scripts/` の下に置きます (例: `scripts/measure-forward-share.sh`)。今の検証済みの範囲の表の計測と同じ条件にします。

- どちらも、回線の速さ (例: 1[MiB/s]、256[KiB/s]) を引数で変えられるようにします。
- 計測の結果 (条件と割合) は、全体管理文書の反映と検証の記録に書きます。

### 8.3. 原因の調査

- プロセス内の計測で偏りが再現する場合は、`internal/channel` の送信の公平の仕組み (`Meter`、書き込みの順番) を調べます。再現しない場合は、SSH と OS のバッファー (チャネルの窓、ソケットの送信のバッファー) との関係を調べます。
- 調査で分かった原因と、直し方の候補 (効果と影響の見込み) を、検討用 Markdown の Q にしてユーザーに確認します。

### 8.4. 修正 (PR-08)

直し方は [Q-018](261212-backlog-iteration9-discussion.md#q-018-c-8-帯域の偏りの直し方) (B)、[Q-019](261212-backlog-iteration9-discussion.md#q-019-c-8-ストリームごとの窓の大きさ) (A)、[Q-020](261212-backlog-iteration9-discussion.md#q-020-c-8-旧版との接続での窓の扱い) (E)、[Q-023](261212-backlog-iteration9-discussion.md#q-023-c-8-上限の値) (C) で決めました。原因は、書き込みより下のバッファー (ssh のパイプなど) が大きなファイル転送で埋まり、公平の仕組みがその手前でしか働かないことと、ストリームごとの窓 (64[KiB]) が往復の時間に対して小さいことです。

- 受け取り側は、読み取ったメッセージの累計の数を `ack` フレームで送ります。前の `ack` から約 32[KiB] (上限の 4 分の 1 が小さければそれ) を読み取るごとに送ります。
- 書き込み側は、書いたメッセージの見積もりの大きさを記録し、相手が読み取ったと報告していない量が上限 (`inFlightLimit`、1[MiB]) に達すると、制御フレームと `ack` 以外の書き込みを止めて `ack` を待ちます。
- 32[KiB] を超える MCP のメッセージは、16[KiB] の `part` フレームに分けて送り、受け取り側が組み立てます。上限で待つ間も、ほかのストリームのフレームと `ack` が間に入れるようにするためです。
- 30 秒の停滞の監視は、上限で `ack` を待つ間も対象にし、`ack` の到着を進みと数えます。
- ストリームごとの窓は 512[KiB]、プロトコルの版は 2 にします。版 1 の相手とは `hello` で失敗します。
- 修正の後、8.2 節の両方の計測で割合を比べ、結果を全体管理文書と文書に記録します。

### 8.5. 文書

- `docs/ja/port-forward.md` と `docs/en/port-forward.md` の、検証済みの範囲の「実際の遅い SSH の経路での、MCP とデータの共存」の行と、制限の割合の文を、計測の結果に合わせて書き換えます。
- 計測のスクリプトの使い方を、`docs/ja/development.md` と `docs/en/development.md` に書きます。

### 8.6. 受入条件

- 8.2 節の両方の計測が、手元で繰り返し実行でき、結果の 1 行を出す。
- 原因と直し方が Q で決まり、決まった直し方の修正 (PR-08) と計測の結果が記録される。直すものがないと決まった場合は、その決定と計測の結果が記録される。

## 9. リリース (REL-01)

- この案件の PR (PR-01〜PR-08) のマージと、`main` の CI の成功の後に、1 回リリースします。C-1 だけを先にリリースすることはしません。
- 手順は前の案件と同じです。`gh release create vYYYYMMDD.N.N --target main --notes-file <ファイル>` で作り、`release.yml` がアーカイブと `SHA256SUMS` を添付します。タグが `main` の意図したコミットを指すことを確かめます。
- 確認: `sha256sum -c SHA256SUMS`、`gh attestation verify --format json` (`release.yml` のタグの参照)、linux-amd64 のバイナリーの `--version`。
- リリース ノートは英語と日本語で書き、C-1 の許可の判定の変化 (2.4 節) を互換性の注意として書きます。

## 10. 知見の反映計画

| 反映先 | 内容 |
| --- | --- |
| `internal/policy/policy.go` の `CheckWriteEntry` のコメント | 項目そのものの変更は、親を解決し、最後の要素を解決しないで判定すること。リンクを通る書き込みは `CheckWrite` を使うこと |
| `docs/ja/development.md` (と英語版) の設計上の約束 | 新しいツールで項目そのものを変える (消す、改名、置き換え、リンクの作成) パスは、`CheckWriteEntry` で検査する入力型にすること |
| `cmd/backscratcher/main.go` の `run` のコメント | Job Object の設定の失敗では起動を続け、子孫が残りうること |
| `internal/session` の `logs` のコメント | `--follow` がセッションの終了で終わるため、ログの置き換えが追跡の間に起こらないこと |
| `docs/ja/development.md` (と英語版) | C-8 の計測の仕組みの使い方 |

Table: 知見の反映計画

## 11. 残課題一覧の扱い

- この案件の残課題一覧 (`261212-backlog-iteration9-backlog.md`) は、見送りの決定や範囲外の気付きが生じた時点で作り、追記します。作業がすべて終わった後に、全体を再構築します。
- bash、zsh、dash 以外の POSIX のシェルは、文書の未検証の行で示し、残課題一覧には記録しません。
- 対策元の BL-189 (`261211-backlog-iteration8-backlog.md`) は、この文書を作った時点で「対応中」にし、PR-01 のマージの後に「対応済」にします。

## 12. 設計の選択

| 番号 | 内容 | 理由 |
| --- | --- | --- |
| 1 | 項目そのものの検査を、新しい関数 `CheckWriteEntry` にする | `CheckWrite` を変えると、リンクを通る書き込み (`fs_write` など) の判定も変わってしまうため |
| 2 | 項目の書き込みのパスを、別のインターフェイスで返す | 既存の `PathArgs` を持つ多くの入力型を変えずに済むため |
| 3 | `KillChildrenOnExit` をテストで差し替えられる変数にする | Windows で失敗を確実に起こす方法がなく、OS を問わず失敗の経路を確かめるため |
| 4 | `AssignProcessToJobObject` の失敗を Windows のテストで起こさない | 入れ子の Job Object が許されるため |
| 5 | C-3 の観測を、失敗にしないテストから始める | 結果に応じて直し方を Q で決めるため。結果の後に、残った場合に失敗する形にする |
| 6 | 中継 2 台の経路を、今のコンテナーのアカウントを増やして作る | 新しいコンテナーやネットワークが要らず、今の中継 1 台の経路と同じ仕組みで済むため |
| 7 | 中継 3 台以上を制限に書く | 中継 2 台で、中継の中のシェルの引用の入れ子が確かめられ、それ以上は同じ処理の繰り返しのため |
| 8 | 内部の DNS サーバーを、テストの中の DNS サーバーで代える | CI のコンテナーで外部の DNS サーバーを用意せずに、接続先の `getaddrinfo` の DNS の経路を確かめられるため |
| 9 | `--tail` の行は改行で区切り、末尾の改行のない行も数える | `tail -n` と同じ数え方のため |
| 10 | セッションの終了を、ソケットへの問い合わせで判定する | `session status` と同じ判定で、OS を問わないため |
| 11 | `--follow` の割り込みは終了コード 5 | `cmdline` の約束 (割り込みで作業が終わる前に止まった場合は 5) に合わせるため |
| 12 | 割り込みを `context` の取り消しで模す | テストでシグナルを送らずに、OS を問わず確かめるため |
| 13 | C-8 の計測を、プロセス内と実際の SSH の経路の 2 つにする | 原因が `internal/channel` の中か、SSH と OS のバッファーかを切り分けるため |
| 14 | C-3 で保ったパスワードを、約 10 秒ごとにグループを調べて捨てる | パスワードを保つ期間を、プロセスが残る間に近づけ、調べる負荷を小さく保つため |
| 15 | C-3 の終了済みのジョブへの `job_stop` は変えない | ジョブのグループは root として記録されず、`exec_sudo` の記録とは別のため (文書との食い違いは残課題 BL-190) |
| 16 | C-8 の `ack` は、バイト数ではなく読み取ったメッセージの数を送る | 回線上のバイト数を数えるには転送路ごとに読み取りを包む必要があり、メッセージの数なら両端で正確にそろうため。大きさは待つかどうかの判断にだけ使う |
| 17 | C-8 の大きな MCP のメッセージを 16[KiB] の `part` フレームに分ける | 1 回の書き込みで送ると、両端が `ack` を待って止まる場合があり、公平の仕組みもメッセージの間でしか働かないため |

Table: 設計の選択
