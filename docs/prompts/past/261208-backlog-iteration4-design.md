<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-08 19:52:20 JST
最終更新エージェント: claude code (back-wsl、session_01KJc53TTm23iHoEaZWZ8FUL。最終仕様の作成は副エージェント Fable 5.2)
稼働 OS: Linux (WSL)
上流文書: 261208-backlog-iteration4-overview.md (全体管理文書)、261208-backlog-iteration4-discussion.md (検討用 Markdown、合意版 1)、261208-backlog-iteration4-lightadr.md (簡易 ADR)、261208-backlog-iteration3-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: 261208-backlog-iteration4-backlog.md (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。全体管理文書の再開手順に従ってください。この文書は承認された章 (群) の範囲でだけ、対象成果物の変更の根拠になります。各章の承認の状態は全体管理文書の「対象成果物と合意版」で確認してください。
-->

# 261208 残課題対策 4 最終仕様

ファイル名: `261208-backlog-iteration4-design.md`

この文書は、対策元の残課題一覧の 14 件と、調査で見つけた 2 件 (BL-150、BL-151) の対策の最終仕様です。第 1 章は 6 つの群に共通する進め方、第 2 章から第 7 章は群ごとの仕様で、承認は第 2 章から第 7 章の章ごとに受け付けます (LADR-001)。第 1 章、第 8 章、第 9 章は、最初に承認された章とあわせて有効になります。

確認で決まっていない細部のうち、慣例から選べるものは、この文書が選んだ内容を「設計の選択」と書いています。一覧は第 10 章にあります。行番号は `main` の `cce23f3` のものです。作業の時点の行は、内容で探します。

## 1. 共通の進め方

### 1.1. 役割と委譲

作業の立案、管理、レビューは claude code (back-wsl) が行います。実装は、kiro-cli または claude code 自身が行います (LADR-001)。grok、agy、codex は使いません。

| 区分 | 担当 | 起動の形 |
| --- | --- | --- |
| 難易度が低または中の実装と、文書だけの PR | kiro-cli (モデル `auto`) | `kiro-cli chat --no-interactive --trust-all-tools --model auto "<指示>"` |
| 難易度が高の実装 | kiro-cli (モデル `claude-opus-5.5`) | `kiro-cli chat --no-interactive --trust-all-tools --model claude-opus-5.5 "<指示>"` |
| 検証が中心の作業 (podman、test-bed、計測、CI のログの確認、ユーザーの確認の準備と記録) と、その結果を書く文書の PR | claude code | なし |

Table: 担当

- 「kiro-cli では足りない」とは、同じ PR で 2 回の手直しを依頼しても、受入条件を満たせないか、claude code のレビューの指摘が解消しない場合です。`auto` で足りない場合は `claude-opus-5.5` に、`claude-opus-5.5` で足りない場合は claude code 自身の実装に切り替えます。切り替えは、全体管理文書に記録します。
- kiro-cli が、利用の上限や障害で使えない場合は、claude code が実装します。
- kiro-cli が、報告を残さずに終わった場合は、claude code が、残った差分をレビューして仕上げます。
- kiro-cli への指示には、対象の課題 ID、この文書の該当の節、受入条件、`AGENTS.md` の規約 (UTF-8 / LF、日本語版を先に編集して英語版へ同じコミットで反映、`go build` の出力の扱い、文書の規約) を含めます。
- 実装は、PR ごとに `git worktree` で分けた作業ツリーとブランチで行います。作業ツリーは、リポジトリの外 (`/home/user/backscratcher-mcp-wt/bl-NNN-<短い名前>`) に置きます。ブランチ名は、機能の追加が `feat/bl-NNN-<短い名前>`、修正が `fix/bl-NNN-<短い名前>`、文書だけが `docs/bl-NNN-<短い名前>`、CI とテストだけが `ci/bl-NNN-<短い名前>` です。
- 実施の途中で、この文書にない仕様の判断が必要になった場合は、作業を止め、検討用 Markdown に新しい Q を追加して、ユーザーに確認します。

### 1.2. Pull Request とマージ

- PR は課題ごとに作ります。1 つの課題を複数の PR に分ける場合と、複数の課題を 1 つの PR にまとめる場合は、1.4 節の表に記載します。この案件の PR は 19 個です。
- コミットと PR の題名は、既存の形 (`feat(<範囲>): ... (BL-NNN)`、`fix(<範囲>): ...`、`docs: ...`、`ci: ...`) に合わせます。
- PR の説明には、課題 ID、変更の要約、受入条件ごとの確認の結果を記載します。
- claude code は、自身のレビューで指摘が残っていないことと、CI の全ジョブの成功を確かめてから、PR をマージします。CI の失敗が、変更と無関係な不安定なテストによる場合は、失敗したジョブを 1 回だけ再実行し、再び失敗した場合は、マージせずに原因を調べます。
- 積み重ねた PR は作りません。先の PR のマージ後に、`main` から後の PR のブランチを作ります。
- ツールの引数、出力、起動オプションを変える PR は、スキーマの説明 (`jsonschema` のタグ)、`help_get` の該当のトピック (`internal/tools/help/*.md`)、日英の文書を、同じ PR で更新します。日本語版 (`docs/ja/`) を先に編集し、同じコミットで英語版 (`docs/en/`) に反映します。
- 文書には、変更の前の動作と、作業の経緯を書きません (`AGENTS.md` の文書の規約)。検証済みの範囲の状態の列は、「検証済」と「未検証」だけです。
- この案件の変更は、どれも引数、オプション、出力の項目の追加で、互換性のない変更はありません。互換性のない変更が必要だと分かった場合は、作業を止めて Q を追加します。

### 1.3. 検証の環境

| 環境 | 用途 |
| --- | --- |
| WSL2 (Linux 6.18.58.1-microsoft-standard-WSL2、amd64、Oracle Linux 8.10) | `go test`、`go test -race`、`go vet`、`make check-encoding`、文書のリンクの検査。Go は、モジュール キャッシュの Go 1.27.3 を `GOTOOLCHAIN=local` で使います |
| podman 4.9.4 (WSL2 の rootless) | sshd を動かすコンテナー (Oracle Linux 8、9、10) での、W-01、W-05、転送の再開の確認、ユーザーの確認の接続先 |
| GitHub Actions | PR の CI。`ubuntu-latest` (`ubuntu-26.04`、sudo-rs)、`ubuntu-24.04` (従来の sudo)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest`、`macos-26-intel` |
| Windows 11 (back-win、非昇格) | Windows の手元での確認。依頼は、claude code がセッション間のメッセージで行います |
| Hyper-V の仮想マシン `test-bed` (Windows 11) | W-13、W-15、W-17 と、W-23 のうち Windows の接続先が要る項目 (3.3 節) |
| ユーザーの VS Code、ブラウザー、アカウント | W-21、W-22、W-23 (3.4 節) |

Table: 検証の環境

- `test-bed` は、この案件では、いつ使ってもよいとの了承を得ています (LADR-001)。WSL の `~/.ssh/config` の `Host test-bed` で接続します。設定を変える場合は、変える前の値を記録し、項目ごとの確認の後に元へ戻します。変更と復元は、全体管理文書の「反映と検証の記録」に残します。
- バイナリーが必要な検証では、`make build` (`dist/`)、または `-o` でリポジトリの外を指定した `go build` を使います。リポジトリの直下で、1 つの main パッケージに対する `go build` は実行しません。
- CI のランナーでの実現性を、最初の実行で確かめる項目があります (第 10 章の確認事項)。確かめた結果は、全体管理文書に残します。実現できない場合は、作業を止めて Q を追加します。
- macOS の実機はありません。

### 1.4. 作業の順序

リリース (REL-01) を最初に行い、PR は次の表の順にマージします。「先行」の列が空の PR は、ほかの PR と並行して準備できます。同じファイルを変える PR は、先の PR のマージ後の `main` から、後の PR のブランチを作ります。

| 順 | 番号 | 課題 | 内容 | 担当 | 先行 |
| --- | --- | --- | --- | --- | --- |
| 0 | REL-01 | リリース | PR #185 までを含むリリース (1.5 節) | claude code | |
| 1 | PR-01 | BL-124、BL-150 (W-02、W-03) | `sudo` ジョブの `use_pty` の無効の実行、設定の確認、接続の終了時のテスト | kiro-cli (`claude-opus-5.5`) | |
| 2 | PR-02 | BL-119 (W-04)、BL-144 (W-07) | スキルのテストに Oracle Linux 9 と arm64 を加える | kiro-cli (`auto`) | PR-01 |
| 3 | PR-03 | BL-144 (W-06) | SSH 経由の接続と配置を、CI の amd64 と arm64 で動かす | kiro-cli (`claude-opus-5.5`) | PR-02 |
| 4 | PR-04 | BL-123 (W-12 の POSIX のシェル) | `probe.sh` のオプションの値が、そのまま届くことの確認 | kiro-cli (`auto`) | PR-03 |
| 5 | PR-05 | BL-145、BL-123 (W-10、W-11、W-12 の cmd と PowerShell) | CI の Windows Server への SSH 経由の接続と配置 | kiro-cli (`claude-opus-5.5`) | PR-04 |
| 6 | PR-06 | BL-146 (W-18) | kind のクラスターでの `kubectl` の接続 | kiro-cli (`auto`) | PR-05 |
| 7 | PR-07 | BL-119 (W-05) | VS Code スキルの手順の全体を、backscratcher のツールを通して確かめる | claude code | |
| 8 | PR-08 | BL-111、BL-151 (W-01) | 遅い SSH の経路での計測と、検証済みの範囲の行 | claude code | |
| 9 | PR-09 | BL-144、BL-145、BL-146 (W-16、W-19、W-20) | 閉じる項目の文書の整理 | kiro-cli (`auto`) | PR-03、PR-05 |
| 10 | PR-10 | BL-048 | `net_exchange` と `net_check` の TLS の引数 | kiro-cli (`auto`) | |
| 11 | PR-11 | BL-048 | `net_request_http` の `connect_to` | kiro-cli (`auto`) | PR-10 |
| 12 | PR-12 | BL-049 | 転送とプロキシの接続別の情報 | kiro-cli (`claude-opus-5.5`) | |
| 13 | PR-13 | BL-050 | `dns_status` と操作ログ | kiro-cli (`auto`) | PR-12 |
| 14 | PR-14 | BL-113 | ポート転送の拒否の規則 | kiro-cli (`auto`) | PR-12 |
| 15 | PR-15 | BL-051 | remote-dns のフォールバック | kiro-cli (`claude-opus-5.5`) | PR-13 |
| 16 | PR-16 | BL-045 | `transfer_push` の再開 | kiro-cli (`claude-opus-5.5`) | |
| 17 | PR-17 | BL-045 | `transfer_pull` の再開 | kiro-cli (`claude-opus-5.5`) | PR-16 |
| 18 | PR-18 | BL-123、BL-145 (W-13、W-15、W-17) | `test-bed` での確認の結果を文書に反映 | claude code | PR-09 |
| 19 | PR-19 | BL-119、BL-146、BL-147 (W-21〜W-23) | ユーザーの確認の結果を文書に反映 | claude code | PR-18 |
| 20 | REL-02 | リリース | この案件の変更を含むリリース (1.5 節) | claude code | PR-01〜PR-19 |

Table: 作業の順序

- 検討文書 (`docs/prompts/current/` のこの案件の 5 つの文書と、対策元の残課題一覧の更新) は、PR-01 の前に 1 つの PR でマージし、以後は、区切り (群の完了、第 3 ゲートの前) ごとに PR を作ります。上の 19 個には数えません。
- PR-18 と PR-19 の確認そのものは、順序にかかわらず、準備ができた時点で始めます。表の順は、文書の PR をマージする位置です。結果が早くそろった場合は、先にマージします。
- 第 2 ゲートで承認されなかった章の PR は、作りません。REL-02 は、承認された章の PR がすべてマージされた時点で作ります。

### 1.5. リリース

リリースは 2 回作ります (LADR-003)。

- **REL-01**: 第 2 ゲートの承認の後、製品のコードを変える PR をマージする前の `main` から作ります。PR #185 までの変更を含みます。
- **REL-02**: この案件の PR がすべてマージされた後、第 3 ゲートの前に作ります。
- **タグ**: 既存の形式 `vYYYYMMDD.N.N` です。日付は、リリースを作る日 (JST) です。その日付のタグがまだない場合は `vYYYYMMDD.0.0`、すでにある場合は、2 番目の数字を 1 つ上げます (2026-12-08 に作る場合は `v20261208.1.0`)。設計の選択です。
- **手順**: `gh release create <タグ> --target main --title <タグ> --notes-file <ノート>` で Release を公開します。ワークフロー (`release.yml`) がアーカイブと `SHA256SUMS` を添付します。完了の後、アーカイブを取得し、`sha256sum -c SHA256SUMS` と `gh attestation verify` で確かめます。
- **REL-01 のリリース ノート**: 先頭に、次の文を置きます。その後に、追加 (ジョブの `timed_out` と `job_stop` の `signal`、`sha256` と `expect_sha256`、`fs_read` の負の `offset`、`fs_chmod`、検索の `exclude` と `details`) を列挙します。

```text
Breaking change: `exclude_dirs` of `search_grep`, `search_find` and `fs_manifest` now adds to the default list (`.git`, `.hg`, `.svn`) instead of replacing it. A call such as `exclude_dirs: ["node_modules"]` no longer searches inside `.git`. To skip nothing, pass `exclude_dirs: []`. To search inside one of these directories, set `path` to that directory.
```

- **REL-02 のリリース ノート**: この案件で追加した引数、ツール、オプション、出力の項目を、PR ごとに列挙します。remote-dns の名前解決アダプターの印が `v2` になり、古い版で作ったライブラリを `--remote-dns-library` に指定すると起動エラーになることを、注意として書きます (6.2 節)。
- **受入条件**: Release にアーカイブ 2 つと `SHA256SUMS` があること。`sha256sum -c` と `gh attestation verify` が成功すること。リリース ノートの先頭が、上の内容であること (REL-01)。

### 1.6. ユーザーへの通知

ユーザーの操作が必要になった時点で、claude code がユーザーに通知します (LADR-008)。通知には、対象の項目 (W- の番号)、この文書の手順の場所、claude code が用意したもの (接続先、ポート、版) を書きます。

- 最初の通知は、REL-01 の完了と、3.4 節の準備ができた時点です。ユーザーは、実装の PR と並行して確認できます。
- 待ち時間のある項目 (既定の 3 時間) は、始める時刻と、claude code が結果を確かめる時刻を、通知に書きます。
- PR-17 のマージの時点で、まだ実施されていない項目がある場合は、残りの一覧を、もう一度通知します。第 3 ゲートの前に実施されなかった項目は、1 件の課題にまとめて、この案件の残課題一覧に残します。

## 2. 群 U この環境で実施する検証

### 2.1. 課題と担当

| 項目 | 元の課題 | 内容 | 難易度 | 担当 | PR |
| --- | --- | --- | --- | --- | --- |
| W-02、W-03 | BL-124、BL-150 | `sudo` ジョブの `use_pty` の無効の実行と、接続の終了時のテスト | 高 | kiro-cli (`claude-opus-5.5`) | PR-01 |
| W-04、W-07 | BL-119、BL-144 | スキルのテストの Oracle Linux 9 と arm64 | 低 | kiro-cli (`auto`) | PR-02 |
| W-06 | BL-144 | arm64 の Linux への、SSH 経由の接続と配置 | 高 | kiro-cli (`claude-opus-5.5`) | PR-03 |
| W-12 | BL-123 | `probe.sh` のオプションの値 | 中 | kiro-cli (`auto`) | PR-04、PR-05 |
| W-10、W-11 | BL-145、BL-123 | Windows Server への SSH 経由の接続と、既定のシェルが bash の場合 | 高 | kiro-cli (`claude-opus-5.5`) | PR-05 |
| W-18 | BL-146 | `kubectl` と Kubernetes | 中 | kiro-cli (`auto`) | PR-06 |
| W-05 | BL-119 | VS Code スキルの手順の全体 | 中 | claude code | PR-07 |
| W-01 | BL-111、BL-151 | 遅い SSH の経路での計測 | 高 | claude code | PR-08 |

Table: 群 U の項目

この章の PR は、製品の Go のコードを変えません。変えるのは、CI、テスト、スキルのスクリプト (`probe.sh` だけ)、文書の検証済みの範囲です。テストが製品の不具合を見つけた場合は、作業を止めて Q を追加します。

### 2.2. PR-01 sudo ジョブ (BL-124、BL-150)

1. **`use_pty` の無効の実行**: `sudo` ジョブの 1 回目の実行の sudoers に `Defaults:bstest !use_pty` を加えます。2 回目の実行では、この行を `Defaults:bstest use_pty` に置き換えます (追記ではなく、置き換えです)。
2. **設定の確認**: 各回のテストの前に、設定が効いていることを、動作で確かめる手順を置きます。
    - `timestamp_timeout=0`: 利用者 `bstest` で、パスワードを渡した `sudo -A true` の直後の `sudo -n true` が失敗すること。
    - `use_pty`: 疑似端末の中 (`script -qec` など) で、`sudo` の外と、`sudo` から起動したコマンドの中の端末の名前 (`tty`) を比べます。同じなら無効、違えば有効です。1 回目は無効、2 回目は有効であることを確かめます。
    - 手順は、確かめた結果 (`use_pty=off` などの 1 行) をログに出します。期待と違う場合は、ジョブを失敗させます。
3. **sudo-rs の扱い**: sudo-rs (`ubuntu-latest`) が `!use_pty` を受け付けない場合、または受け付けても無効にならない場合は、そのランナーでは 1 回目の実行を省き、文書の表に「sudo-rs では `use_pty` が有効の場合だけ」と書きます。この場合、Q は追加しません (設計の選択)。
4. **接続の終了時のテスト**: `internal/server/sudo_test.go` に、パスワードが必要な sudo のコマンド (`exec_sudo` で起動した、目印の付いた長い `sleep`) の実行中に、接続を終える (標準入力を閉じる) テストを加えます。接続の終了から 10 秒の間、目印のプロセスが残るかどうかを見ます。テストは、最後に、残ったプロセスを `sudo -A` で終了させます。
    - 最初の CI の実行で、2 つの環境 (sudo-rs、従来の sudo) と `use_pty` の有効と無効のそれぞれで、動作 (終了する、または残る) を観測します。
    - テストは、観測した動作を期待値として固定します。環境によって違う場合は、環境ごとの期待値にします。
    - 製品のコード (`internal/proc/groups_unix.go`) は変えません (LADR-008)。
5. **文書**: `docs/ja/development.md` と `docs/en/development.md` の「sudo」の節を、結果のとおりに書き換えます。
    - 検証済みの範囲の表: `use_pty` が無効の行と有効の行を、確かめた環境ごとに書きます。「sudo-rs が `timestamp_timeout` と `use_pty` を適用したかは、個別には確かめていない」の記述は、確かめた内容に置き換えます。「パスワードが必要な `sudo` での、接続の終了時の終了」の行は、「検証済」にし、方法と環境を書きます。
    - 制限: 「接続の終了時にコマンドが残る場合があります」の文を、確かめた動作 (残る条件、または残らないこと) に書き換えます。
    - CI の節: `sudo` ジョブの 2 回の実行の条件を書きます。

**変えるファイル**: `.github/workflows/ci.yml`、`internal/server/sudo_test.go`、`docs/ja/development.md`、`docs/en/development.md`。

**受入条件**

- `sudo (ubuntu-24.04)` のログに、1 回目は `use_pty` が無効、2 回目は有効であることの確認の行があること。
- `sudo (ubuntu-latest)` のログに、`use_pty` の確認の行があるか、1 回目の実行を省いた理由があること。
- 接続の終了時のテストが、両方のジョブで成功し、SKIP ではないこと。
- 開発ガイド (日英) の表と制限が、ログの結果と一致すること。
- CI の全ジョブが成功すること。
- このマージで、BL-124 と BL-150 を「解決済み」にします。コマンドが残ると分かった場合は、その結果を、マージの時点でユーザーに報告します。

### 2.3. PR-02 スキルのテストの Oracle Linux 9 と arm64 (W-04、W-07)

1. `skills` ジョブの、コンテナーで動かす 3 つの手順 (「VS Code Remote - SSH skill tests」「code-server skill tests」「connect skill tests」) の版の並びを、`8 9 10` にします。
2. コンテナーで動かす 3 つの手順と「Docker Engine connection」を、`ubuntu-24.04-arm` でも動かします。形は、`skills` ジョブの行列 (`os: [ubuntu-latest, ubuntu-24.04-arm]`) とし、静的な検査 (gofmt、Node のテスト、shellcheck、`resolve_extensions.py` のテスト) には `if: matrix.os == 'ubuntu-latest'` を付けます (設計の選択)。
3. 文書 (日英):
    - `development.md` の CI の節に、`skills` ジョブが 2 つのランナーで動くことと、コンテナーの版を書きます。
    - `vscode-remote-ssh.md`、`code-server.md`、`user-guide.md` の検証済みの範囲で、スキルのスクリプトの自動テストの環境を挙げている行に、Oracle Linux 9 と、arm64 (CI の `ubuntu-24.04-arm` の上のコンテナー) を加えます。該当の行がない文書には、「スキルのスクリプトの自動テスト」の行を加えます。
    - `vscode-remote-ssh.md` の「arm64 の接続先」、`code-server.md` の「Linux arm64 (aarch64) 接続先での実機動作」、`remote-dns.md` の「専用コピー モードの arm64 での動作」の「未検証」の行は、変えません (W-08)。

**変えるファイル**: `.github/workflows/ci.yml`、`docs/*/development.md`、`docs/*/vscode-remote-ssh.md`、`docs/*/code-server.md`、`docs/*/user-guide.md`。

**受入条件**

- `skills (ubuntu-latest)` と `skills (ubuntu-24.04-arm)` が成功し、ログに Oracle Linux 8、9、10 の 3 つのグループがあること。
- arm64 のジョブのログに、アーキテクチャー (`aarch64`) が出ること。
- 文書の行が、日英で一致すること。CI の全ジョブが成功すること。

### 2.4. PR-03 SSH 経由の接続と配置 (W-06)

1. `.agents/skills/backscratcher-connect/tests/ssh-e2e.test.sh` を加えます。引数は、ビルドした `backscratcher` のパスです。形は、既存の `docker-engine.test.sh` に合わせます。スクリプトは、次を順に行います。
    - Oracle Linux 10 に OpenSSH のサーバーを入れたイメージを作り、コンテナーの sshd を `127.0.0.1` の空きポートで公開します。接続の利用者と、テスト用の鍵は、スクリプトが一時ディレクトリに作ります。利用者の `~/.ssh` は読まず、変えません (`ssh -F` で一時の設定ファイルを指定します)。
    - connect スキルの `detect.sh`、`deploy.sh`、`status.sh`、`probe.sh` を、その経路で実行します。
    - `backscratcher session start` で `bridge` 経由のセッションを始め、`call` で次を呼びます: `sys_get_info` (アーキテクチャーが、ランナーと一致すること)、`exec_run`、`fs_write` と `fs_read`、`transfer_push` (1[MiB] のファイル。SHA-256 が一致すること)、`env_init` (設定した変数が、次の `exec_run` に見えること)、`forward_open` (ローカル転送で、コンテナーの中の待ち受けへ 1 回の要求が届くこと)、クライアント経由の HTTP プロキシ (コンテナーの中の `curl` が、プロキシを通して、手元の待ち受けへ 1 回の要求を送れること。`proxy_status` のイベントに出ること)。
    - `--remote-dns` を付けたセッションで、コンテナーの中の `getent hosts <名前>` が、手元で解決した結果を返すこと。コンテナーは外部の DNS に届かない設定にし、名前は、手元で結果が決まっているものを使います (選び方は、既存の `internal/remotedns` のテストに合わせます)。名前解決アダプターは、`dns-lib.yml` と同じ手段で、そのジョブの中でビルドします。
    - 最後に、セッション、コンテナー、一時ディレクトリを片付けます。
2. `skills` ジョブに、このスクリプトを動かす手順を加えます (`ubuntu-latest` と `ubuntu-24.04-arm` の両方)。
3. 文書 (日英): 次の行の「arm64 実機への SSH 経由の接続」の部分を切り出し、「arm64 の Linux への SSH 経由の接続 (CI の `ubuntu-24.04-arm`、Oracle Linux 10 のコンテナーの sshd、OpenSSH の版)」の「検証済」の行にします。確かめた範囲 (上の呼び出し) を、方法の列に書きます。行に残る部分 (macOS、Windows Server、Windows と macOS の arm64) は、「未検証」のまま残します。
    - `client-proxy.md:154`、`port-forward.md:197`、`session-env.md:164`、`reference.md:352`、`remote-dns.md:307`、`user-guide.md:714`
4. remote-dns の手順を、ジョブの中でビルドしたアダプターで動かせない場合は、その手順だけを省き、`remote-dns.md:307` の arm64 の部分は「未検証」のまま残します (設計の選択)。

**変えるファイル**: `.agents/skills/backscratcher-connect/tests/ssh-e2e.test.sh` (新規)、`.github/workflows/ci.yml`、`docs/*/development.md` (CI)、上の 6 つの文書 (日英)。

**受入条件**

- スクリプトが、`skills (ubuntu-latest)` と `skills (ubuntu-24.04-arm)` で成功すること。arm64 のログで、`sys_get_info` のアーキテクチャーが `arm64` であること。
- スクリプトが、WSL の podman でも成功すること (claude code が確かめます。コンテナーの実行のコマンドは、環境変数で `podman` に切り替えられる形にします)。
- `make check-modes` (スクリプトの実行権の検査) と shellcheck が成功すること。CI の全ジョブが成功すること。
- 文書の行が、日英で一致すること。

### 2.5. PR-04 probe.sh のオプションの値 (W-12 の POSIX のシェル)

1. `probe.sh` に、環境変数 `BACKSCRATCHER_PROBE_INFO=1` を加えます。設定した場合は、`initialize` と `tools/list` に続けて、`tools/call` の `sys_get_info` を送り、応答の本文を標準出力に出します。設定しない場合の動作と出力は、変えません (設計の選択)。
2. `ssh-e2e.test.sh` に、次の確認を加えます。`probe.sh` に、空白、`"`、`'`、`$`、`\` を含む値のオプション (`--allow-path` に、その文字を含むパス) を渡し、`BACKSCRATCHER_PROBE_INFO=1` の出力の `sys_get_info` に、同じ値が 1 文字も変わらずに出ること。
3. `tests/probe.test.sh` に、`BACKSCRATCHER_PROBE_INFO` の有無による、送る要求の違いのテストを加えます。
4. 文書 (日英): connect スキルの `SKILL.md` と `user-guide.md` の `probe.sh` の説明に、`BACKSCRATCHER_PROBE_INFO` を加えます。`user-guide.md` の検証済みの範囲に、「`probe.sh` のオプションの値 (空白や引用符を含むもの) が、そのまま届くこと (POSIX のシェル)」の「検証済」の行を加えます。

**変えるファイル**: `.agents/skills/backscratcher-connect/scripts/probe.sh`、`tests/probe.test.sh`、`tests/ssh-e2e.test.sh`、`SKILL.md`、`docs/*/user-guide.md`。

**受入条件**

- 上の確認が、`skills` ジョブの 2 つのランナーで成功すること。
- 値が変わって届く場合は、`probe.sh` の引用の不具合として、同じ PR で直します。直せない場合は、作業を止めて Q を追加します。
- スキルのスクリプトに、ASCII でない文字がないこと (`make check-encoding`)。CI の全ジョブが成功すること。

### 2.6. PR-05 Windows Server への SSH 経由の接続 (W-10、W-11、W-12)

1. CI に、ジョブ `ssh-windows` (`windows-latest`) を加えます (設計の選択: `skills-windows` とは別のジョブにします。理由: 失敗の切り分けと、再実行の単位を分けるため)。
2. ジョブは、次を行います。
    - OpenSSH のサーバーを有効にして起動します (入っていない場合は、`Add-WindowsCapability` で入れます)。版をログに出します。
    - テスト用の鍵を作り、ランナーの利用者の公開鍵として登録します (管理者の利用者の場合は `administrators_authorized_keys` と、その ACL)。
    - Git for Windows の bash から、`ssh` で `127.0.0.1` へ接続し、connect スキルの `detect.sh`、`deploy.sh`、`status.sh`、`probe.sh` と、`session start`、`call` (`sys_get_info`、`exec_run`、`fs_write` と `fs_read`、`env_init`、`forward_open`) を実行します。手順は、スクリプト `.agents/skills/backscratcher-connect/tests/ssh-windows.test.sh` にまとめます。
    - 既定のシェル (レジストリーの `HKLM\SOFTWARE\OpenSSH` の `DefaultShell`) を、未設定 (cmd)、Windows PowerShell 5.1、PowerShell 7、Git for Windows の bash の順に変えて、同じ手順を繰り返します。
    - 各シェルで、PR-04 と同じ値の確認を行います (`BACKSCRATCHER_PROBE_QUOTE` は、cmd、powershell、posix を、それぞれのシェルに合わせます)。
3. 既定のシェルが bash の場合の期待する結果は、「`detect.sh` が `shell=unknown (...)` を出し、`BACKSCRATCHER_PROBE_QUOTE=posix` で、配置と接続ができる」です。この結果にならない場合は、作業を止めて Q を追加します (文書に制限として書くか、スクリプトを直すかの判断が要るため)。
4. 文書 (日英):
    - `user-guide.md:712` の行から「Windows 接続先で既定シェルが bash などの場合」を切り出し、「検証済」の行にします。「中継のシェルが評価する入れ子の経路」は、「未検証」のまま残します (W-13)。
    - `user-guide.md:714` の行から「Windows Server 実機への SSH 経由の接続と配置手順」を切り出し、「Windows Server 2025 への SSH 経由の接続と配置 (CI の `windows-latest`、同じランナーの sshd、OpenSSH の版)」の「検証済」の行にします。
    - `client-proxy.md:154`、`port-forward.md:197`、`reference.md:352` の「Windows Server 実機への SSH 経由の接続」の部分と、`session-env.md:165` の行を、確かめた呼び出しの範囲で「検証済」にします。確かめていない機能 (クライアント経由のプロキシ、remote-dns、code-server) の行は、「未検証」のまま残します。
    - `user-guide.md` の検証済みの範囲に、「`probe.sh` のオプションの値 (cmd、PowerShell)」の行を加えます。
    - `development.md` の CI の節に、ジョブを加えます。

**変えるファイル**: `.github/workflows/ci.yml`、`.agents/skills/backscratcher-connect/tests/ssh-windows.test.sh` (新規)、`docs/*/user-guide.md`、`docs/*/client-proxy.md`、`docs/*/port-forward.md`、`docs/*/reference.md`、`docs/*/session-env.md`、`docs/*/development.md`。

**受入条件**

- `ssh-windows` が成功し、ログに、OpenSSH の版と、4 つの既定のシェルのそれぞれの結果があること。
- 文書の行が、ログの結果と、日英で一致すること。CI の全ジョブが成功すること。
- ランナーで OpenSSH のサーバーを起動できない場合、または既定のシェルを変えられない場合は、作業を止めて Q を追加します。

### 2.7. PR-06 kubectl と Kubernetes (W-18)

1. `.agents/skills/backscratcher-connect/tests/kubectl.test.sh` を加えます。形は `docker-engine.test.sh` に合わせます。kind でクラスターを作り、`tar` を持つイメージのポッドを起動し、`kubectl cp` で `backscratcher` を置き、`backscratcher bridge -- kubectl exec -i <ポッド> -- <パス> --mcp` (`docs/ja/container.md` の `kubectl` の書式) 経由で、`sys_get_info`、`exec_run`、`fs_read` を呼びます。最後に、クラスターを削除します。
2. `skills` ジョブ (`ubuntu-latest` だけ) に、このスクリプトを動かす手順を加えます。kind がランナーにない場合は、手順の中で、版を固定して取得し、SHA-256 を照合します。kind と Kubernetes の版を、ログに出します。
3. 文書 (日英): `container.md:116` の「`kubectl` (Kubernetes クラスター)」を、「検証済」にし、方法と環境 (CI の `ubuntu-latest`、kind の版、Kubernetes の版) を書きます。`development.md` の CI の節に、手順を加えます。

**変えるファイル**: `.agents/skills/backscratcher-connect/tests/kubectl.test.sh` (新規)、`.github/workflows/ci.yml`、`docs/*/container.md`、`docs/*/development.md`。

**受入条件**

- 手順が CI で成功し、ログに、kind と Kubernetes の版があること。
- 文書の行が、日英で一致すること。CI の全ジョブが成功すること。
- ランナーで kind のクラスターを作れない場合は、作業を止めて Q を追加します。

### 2.8. PR-07 VS Code スキルの手順の全体 (W-05)

claude code が、WSL の podman で確かめます。

1. Oracle Linux 9 と 10 のコンテナー (sshd、`umask 002` の、利用者ごとのグループの利用者) を起動します。
2. `make build` のバイナリーで、`backscratcher session start` (コンテナーの sshd への `ssh` の経路) のセッションを始めます。
3. `docs/ja/vscode-remote-ssh.md` の手順のとおりに、backscratcher のツールだけで進めます。
    - `transfer_push` で、キットと VS Code Server の配布物を置きます。
    - `job_start` で、`start.sh` を起動します。
    - `forward_open` で、スキルの sshd のポートへのローカル転送を開きます。
    - 転送したポートへ、`ssh` (VS Code のクライアントの代わり) で公開鍵で接続し、印 (`BACKSCRATCHER_VSCODE_SKILL=1`) がセッションに付くこと、`status.sh` が、そのセッションのプロセスを示すこと、`cleanup.sh` で止まることを確かめます。
4. 実行したコマンドと結果を、全体管理文書の「反映と検証の記録」に残します。
5. 文書 (日英): `vscode-remote-ssh.md` の検証済みの範囲に、「backscratcher の `transfer_push`、`job_start`、`forward_open` を通した手順の全体 (接続は `ssh` で代替)」の「検証済」の行を加え、環境 (Oracle Linux の版、OpenSSH の版、`umask 002`) を書きます。VS Code のクライアントからの接続の行は、変えません (W-21)。

**変えるファイル**: `docs/ja/vscode-remote-ssh.md`、`docs/en/vscode-remote-ssh.md`。

**受入条件**

- 2 つの版のコンテナーで、手順の全体が、文書のとおりに成功した記録があること。
- 文書の手順と実際が違った場合は、文書の誤りなら同じ PR で直し、スクリプトの不具合なら、作業を止めて Q を追加します。
- `go test ./internal/doclinks` が成功すること。

### 2.9. PR-08 遅い SSH の経路での計測 (W-01)

claude code が、WSL の podman で測ります。計測は 1 回です (LADR-008)。

1. **実現性の確認 (最初の手順)**: 帯域を絞る中継を、`ssh` の `ProxyCommand` に挟めることを確かめます。
    - 中継は、標準入出力と TCP の接続の間を、両方向とも、指定した速度 (バイト毎秒) に抑えて運ぶ、小さなプログラム (`python3`) です。向きごとの、運んだバイト数を、終了時にファイルへ書きます。リポジトリには入れません。本文は、案件の検証の記録 (`docs/prompts/current/261208-backlog-iteration4-validation.md`) に残します。
    - podman の sshd のコンテナー (Oracle Linux 10、OpenSSH 9.9p1) を、`127.0.0.1` のポートで公開し、`ssh -o ProxyCommand='python3 <中継> --rate 1048576 127.0.0.1 <ポート>'` で接続します。
    - 合格の条件: `ssh ... true` が成功すること。`ssh ... 'cat > /dev/null'` へ 16[MiB] を送った時間から求めた速度が、設定した速度の 80% から 120% の間であること。
    - **できない場合**: 作業を止め、Q を追加します。Q では、CI のランナー (`ubuntu-latest`) で、`tc` でループバックの帯域を絞って同じ計測を行う方法に変えるかを確認します。
2. **計測**: `make build` のバイナリーで、`ProxyCommand` を挟んだ `bridge` 経由のセッションを使います。
    - 条件 1: 回線は、両方向とも 1[MiB/s]。64[MiB] のファイルの `transfer_push` (`parallel` は既定の 4) の最中に測ります。
    - 基準 1: `fs_stat` を 10 回呼び、どれも 5 秒以内に応答すること。
    - 基準 2: `transfer_push` と同じ向きにデータを流し続けるローカル転送が、30 秒の間に、回線を通ったバイト数 (中継が数えた値) の 20% 以上を運ぶこと。
    - 条件 2 と基準 3: 回線を 32[KiB/s] にし、1 回の `fs_write` で 1[MiB] を書きます。書き込みが成功し、セッションが閉じないこと。
3. **文書 (日英)**: `port-forward.md` の検証済みの範囲に、次の 2 行を加えます (BL-151)。
    - 「MCP とデータの公平な送信と、進まない書き込みの監視 (自動テスト)」: 「検証済」。方法は、`internal/channel/fair_test.go` と CI の環境です。
    - 「実際の遅い SSH の経路での、MCP とデータの共存」: 3 つの基準をすべて満たした場合は「検証済」とし、条件、測った値、環境 (WSL、podman、OpenSSH の版) を書きます。
4. **基準を満たさなかった場合**: 2 行目は「未検証」とし、制限に、測った値と条件を書きます。対策 (送信の先読み) を、この案件の残課題一覧に加えます。結果は、マージの時点でユーザーに報告します。
5. 実現性の確認ができず、Q の回答で計測を行わないと決まった場合は、1 行目と、「未検証」の 2 行目だけを加えます。

**変えるファイル**: `docs/ja/port-forward.md`、`docs/en/port-forward.md`、`docs/prompts/current/261208-backlog-iteration4-validation.md` (新規。検証の記録)。

**受入条件**

- 実現性の確認の結果と、3 つの基準の測った値が、検証の記録にあること。
- `port-forward.md` の 2 行が、結果と、日英で一致すること。
- このマージで、BL-151 を「解決済み」にします。BL-111 は、基準を満たした場合に「解決済み」、満たさなかった場合に「次フェーズへ転記」にします。

## 3. 群 V 実施できない検証の扱い

### 3.1. 項目と担当

| 項目 | 元の課題 | 扱い | 担当 | PR |
| --- | --- | --- | --- | --- |
| W-08、W-09、W-14 | BL-144、BL-123、BL-145 | 閉じる (文書の「未検証」の行は残す) | claude code (記録だけ) | なし |
| W-16、W-19、W-20 | BL-145、BL-146 | 閉じる (文書の行を、制限の記述に置き換える) | kiro-cli (`auto`) | PR-09 |
| W-13、W-15、W-17 | BL-123、BL-145 | `test-bed` で実施 | claude code | PR-18 |
| W-21、W-22、W-23 | BL-119、BL-146、BL-147 | ユーザーが実施 | ユーザー (準備、記録、文書は claude code) | PR-19 |

Table: 群 V の項目

### 3.2. PR-09 閉じる項目の文書の整理

文書の「未検証」の行が正です。閉じる項目は、受け皿の課題から外します。

| 項目 | 文書の変更 (日英) |
| --- | --- |
| W-08 (arm64 での code-server の実際の動作、remote-dns の専用コピー モード、VS Code Remote - SSH の実際の接続) | 変えません |
| W-09 (Windows の arm64) | 変えません |
| W-14 (ほかの OpenSSH の版、Windows のドメイン ユーザー、IPv6 だけの環境) | 変えません |
| W-16 (確かめた 5 つ以外の HTTP クライアント) | `client-proxy.md:153` の行から「上記以外の HTTP クライアント」を除きます (`winget` の `--proxy` の部分は、W-15 の結果まで「未検証」のまま残します)。制限に、「動作を確かめたクライアントは、検証済みの範囲の表のとおりです。ほかの HTTP クライアントは、プロキシの環境変数または設定に従う限り使えますが、個別には確かめていません」を加えます |
| W-19 (Basic 以外の認証を求めるプロキシと、cntlm を挟む方法) | `client-proxy.md:151` の行を除き、制限に、「Basic 以外の認証 (NTLM など) を要求するインターネット向けプロキシには対応しません」を加えます (すでに同じ内容の制限がある場合は、行を除くだけです)。`ssh-proxy.md` の制限と、cntlm の方法の「未検証」の注記は、変えません |
| W-20 (Copilot の SDK の内部と、拡張ホストの拡張機能が直接行う名前解決) | `remote-dns.md:280` の行を除き、制限に、「`getaddrinfo` を通らない名前解決 (プログラムが自分で DNS サーバーへ問い合わせるもの) は、remote-dns の対象外です。Copilot の SDK の `web_fetch` 以外の内部の処理と、拡張ホストの拡張機能が行う名前解決が、どちらに当たるかは確かめていません」を加えます |

Table: 閉じる項目の文書の変更

**変えるファイル**: `docs/*/client-proxy.md`、`docs/*/remote-dns.md`。

**受入条件**

- 表のとおりの変更であること。日英が一致すること。`go test ./internal/doclinks` と CI の全ジョブが成功すること。
- 対策元の残課題一覧の BL-144、BL-145、BL-146 の「継続作業での経緯と対処」に、閉じた項目と理由を記載すること。

### 3.3. PR-18 test-bed での確認 (W-13、W-15、W-17)

claude code が、WSL から `ssh test-bed` で実施します。使うバイナリーは、REL-01 のリリースのものです。設定は、変える前の値を記録し、項目ごとの確認の後に元へ戻します (1.3 節)。

| 項目 | 手順 | 合格の条件 | 元へ戻すもの | 文書の行 |
| --- | --- | --- | --- | --- |
| W-13 入れ子の経路 | connect スキルの `detect.sh`、`deploy.sh`、`probe.sh` を、入れ子の経路 (`HOST1,HOST2`) で実行します。組み合わせは、(a) 中継が `test-bed` の WSL 2 (bash)、接続先が `test-bed` の Windows、(b) 中継が `test-bed` の Windows (既定のシェルは cmd と PowerShell)、接続先が `test-bed` の WSL 2 の sshd です。`probe.sh` には、PR-04 の値の確認を付けます | 2 つの組み合わせで、配置と `probe.sh` が成功し、値がそのまま届くこと | 配置したファイル、変えた既定のシェル | `user-guide.md:712` の「中継のシェルが評価する入れ子の経路」 |
| W-15 `winget` の `--proxy` | 昇格したセッションで `winget settings --enable ProxyCommandLineOptions` を実行します。クライアント経由のプロキシを有効にした `bridge` 経由のセッションで、`winget search <名前> --proxy http://127.0.0.1:<ポート>` を実行します | `winget` が成功し、`proxy_status` のイベントに、`winget` の宛先が `allowed` で出ること | `winget settings --disable ProxyCommandLineOptions` | `client-proxy.md:153` の「`winget` のプロキシの指定 (`--proxy`)」 |
| W-17 (a) 単一ラベルの名前 | `--remote-dns` と `--remote-dns-configure` を付けたセッションで、手元だけで解決できる、ドットを含まない名前を、`Resolve-DnsName <名前>` と `ping -n 1 <名前>` で引きます | 手元のアドレスが返ること。返らない場合は、その動作を制限に書きます | `--remote-dns-configure` の変更 (セッションの終了で戻ることを確かめます) | `remote-dns.md:306` |
| W-17 (b) 管理者でない接続ユーザーのパスワード認証 | `test-bed` に、管理者でないローカルの利用者を作り、パスワード認証 (`docs/ja/ssh-password.md` の方法) で、`detect.sh`、`deploy.sh`、`probe.sh`、`session start` と `exec_run` を実行します | すべて成功すること。成功しない操作がある場合は、その操作を制限に書きます | 作った利用者と、そのプロファイル、配置したファイル | `user-guide.md:714` の「管理者でない接続ユーザーのパスワード認証でのログオン」 |

Table: test-bed での確認

- 結果 (コマンド、出力の要点、Windows のビルド、OpenSSH の版) は、全体管理文書の「反映と検証の記録」に残します。
- 文書 (日英) は、合格した項目の行を「検証済」にし、方法と環境を書きます。合格しなかった項目は、確かめた動作を制限に書き、行を除きます。製品の不具合と考えられる場合は、作業を止めて Q を追加します。
- `test-bed` に、前提 (WSL 2 の sshd、昇格したセッション、`winget`) がない場合は、その項目を実施せず、「未検証」のまま、この案件の残課題一覧に残します。

**変えるファイル**: `docs/*/user-guide.md`、`docs/*/client-proxy.md`、`docs/*/remote-dns.md`。

**受入条件**

- 4 つの確認のそれぞれについて、結果と、元へ戻した記録があること。
- 文書の行が、結果と、日英で一致すること。`go test ./internal/doclinks` が成功すること。

### 3.4. PR-19 ユーザーが実施する確認 (W-21、W-22、W-23)

ユーザーが、次の手順で確かめます。手順の番号 (M-01〜M-20) は、この文書で付けたものです。claude code は、準備を行い、準備ができた時点でユーザーに通知します (1.6 節)。ユーザーは、結果 (合格、不合格、実施しない) を、項目の番号とともに、対話で claude code に伝えます。claude code が、全体管理文書に記録し、文書の行を書き換えます。

**共通の準備 (claude code)**

- 接続先: WSL の podman の、Oracle Linux 9 のコンテナー (sshd)。REL-01 のリリースの `backscratcher` と、VS Code スキル、code-server スキルを、文書の手順で配置します。ユーザーが、普段の接続先で確かめたい場合は、その接続先を使います。
- 手元: ユーザーの Windows の VS Code と、ブラウザー。Host ブロックは、`ssh-key.ps1 trust` の出力を、ユーザーが `~/.ssh/config` に加えます。
- Windows の接続先が要る項目 (M-12) は、`test-bed` を使います。

**W-21 VS Code の実際のクライアント** (`vscode-remote-ssh.md`)

| 番号 | 項目 | ユーザーの操作 | 合格の条件 |
| --- | --- | --- | --- |
| M-01 | 印の引き継ぎ (`:288`) | VS Code の Remote - SSH で、スキルの Host へ接続し、統合ターミナルで `echo $BACKSCRATCHER_VSCODE_SKILL` を実行します。接続したままにします | ターミナルに `1` が出ること。claude code が、VS Code Server と agent host の `/proc/<PID>/environ` に印があることを確かめます |
| M-02 | `status.sh` の supervisor の検査 | M-01 の接続のまま、Copilot Chat のエージェントのセッションを 1 つ始めます | claude code が `status.sh` を実行し、印のある supervisor だけが対象になること |
| M-03 | `update.mode` (`:182` の本文の注記) | VS Code の設定で `update.mode` を `none` にし、VS Code を再起動して、接続します | クライアントの版が変わらず、配置済みの版のサーバーで接続できること |
| M-04 | 接続中の版の更新要求 (`:274`) | 意図して起こす手順がありません。M-01〜M-08 の接続の間に、版の更新を求める通知が出た場合だけ、画面の文と、その後の動作を伝えます | 通知が出なかった場合は、「未検証」のまま残します |
| M-05 | `start.sh --commit` による接続 (`:276`) | VS Code の「バージョン情報」のコミットを claude code に伝えます。claude code が、配布物を置かずに `start.sh --commit <COMMIT>` を実行した後、接続します | Remote - SSH が、接続先でサーバーを取得して接続できること |
| M-06 | 既定の 3 時間 (`:293`) | `remote.SSH.reconnectionGraceTime` を既定のままにして接続し、VS Code のウィンドウを閉じて、時刻を claude code に伝えます | 閉じてから 3 時間 10 分の後に、claude code が `status.sh` で、サーバーが終了していることを確かめます |
| M-07 | `ssh-key.sh` (`:298`) | Linux または macOS で動く VS Code が要ります。その機械で `ssh-key.sh key <名前>` と `ssh-key.sh trust` を実行し、表示された Host ブロックで接続します | 接続できること。該当の機械がない場合は、「未検証」のまま残します |
| M-08 | Copilot CLI と VS Code の IDE 連携 (`:283`) | M-01 の接続の統合ターミナルで、Copilot CLI を起動し、`/ide` を実行します | VS Code と連携し、`still waiting on ide` の表示が続かないこと |

Table: W-21 の手順

**W-22 CLI での利用** (`cli-without-mcp.md:257`)

| 番号 | 項目 | ユーザーの操作 | 合格の条件 |
| --- | --- | --- | --- |
| M-09 | ブラウザーでの code-server の画面 | claude code が、`backscratcher session` と `call` だけ (MCP なし) で、code-server を起動し、ローカル転送を開きます。ユーザーが、通知された URL をブラウザーで開きます | 画面が表示され、ファイルを開いて編集できること |
| M-10 | 手元の VS Code からの接続 | claude code が、同じ方法で、VS Code スキルの sshd へのローカル転送を開きます。ユーザーが、Remote - SSH で接続します | 接続でき、ターミナルが使えること |
| M-11 | CLI 型のエージェントの認証と推論 | claude code が、同じ方法で、クライアント経由のプロキシを有効にします。ユーザーが、M-09 のターミナルで Copilot CLI にサインインし、1 つの質問を送ります | サインインと応答が成功し、`proxy_status` のイベントに宛先が出ること |

Table: W-22 の手順

**W-23 サインインや画面の操作が要る項目** (`coding-agents.md`、`remote-dns.md`)

| 番号 | 項目 | ユーザーの操作 | 合格の条件 |
| --- | --- | --- | --- |
| M-12 | Windows の接続先での、Copilot CLI と Copilot Chat の remote-dns (`remote-dns.md:304`) | `test-bed` の code-server (claude code が、`--remote-dns` を付けて用意します) を、ブラウザーで開き、Copilot Chat と Copilot CLI にサインインして、それぞれ 1 つの質問と Web Fetch を実行します | 応答が返り、接続先から外部の DNS への問い合わせなしで動くこと (claude code が確かめます) |
| M-13 | 認証の、有効期限の後の維持 (`coding-agents.md:206`) | サインインの翌日以降に、同じ接続先で `copilot -p "hello"` を実行します | 再びサインインを求められずに、応答が返ること |
| M-14 | 通常の TCP の SSH の経路 (`:211`) | claude code が、コンテナーの sshd への `ssh` の経路でセッションを用意します。ユーザーが、Copilot CLI にサインインし、1 つの質問を送ります | 接続先からの直接の通信を止めた状態で、応答が返ること |
| M-15 | 複数の接続 (`:212`) | claude code が、同じ接続先への 2 つ目の接続を用意します。ユーザーが、2 つ目の接続で Copilot CLI を起動し、1 つ目の接続を切った後に、もう一度質問を送ります | 2 つ目の接続で、サインインの状態が使え、1 つ目の切断の後も応答が返ること |
| M-16 | Linux の画面の中の Copilot Chat の補助用のモデル (`:231`) | claude code が、検証用の Azure OpenAI 形式のダミーのエンドポイントと、リモート転送を用意します。ユーザーが、code-server の設定で `chat.byokUtilityModelDefault` を `mainAgent` にし、チャットを 1 回送ります | 応答が返り、補助用の要求が、ダミーのエンドポイントに届くこと (claude code が、ダミーの記録で確かめます) |
| M-17 | code-server のターミナルでの、BYOK を使う対話モードの Copilot CLI (`:232`) | M-16 の環境の code-server のターミナルで、BYOK の環境変数を設定して `copilot` を起動し、1 つの質問を送ります | 応答が返り、要求が、ダミーのエンドポイントに届くこと |
| M-18 | `chat.utilityModel` と `chat.utilitySmallModel` (`:233`) | M-16 の環境で、2 つの設定に、登録した BYOK のモデルを指定し、チャットを 1 回送ります | 補助用の要求が、指定したモデルの名前で、ダミーのエンドポイントに届くこと |
| M-19 | 実際の Azure OpenAI (`:234`) | 実際の Azure OpenAI のリソースが要ります。M-16 のダミーの代わりに、実際のエンドポイントとキーを登録し、チャットを 1 回送ります | 応答が返ること。リソースがない場合は、「未検証」のまま残します |
| M-20 | agy、Claude Code、Codex、Grok の、配布元の照合、配置、認証、推論 (`:243`) | claude code が、4 つの CLI を、配布元のハッシュと照合して、接続先に配置します。ユーザーが、それぞれにサインインし、1 つの質問を送ります | 接続先からの直接の通信を止めた状態で、それぞれの応答が返ること。サインインしない CLI は、「未検証」のまま残します |

Table: W-23 の手順

- ダミーのエンドポイントは、`coding-agents.md` の BYOK の検証で使ったものと同じ形 (Chat Completions と Responses API に固定の文を返すサーバー) を、claude code が用意します。リポジトリには入れません。
- 認証の情報 (トークン、キー) は、ユーザーが、接続先の画面またはターミナルに直接入力します。claude code は、その値を、記録、文書、ログに書きません。確認の後、コンテナーは削除します。`test-bed` に残した認証の情報は、ユーザーの指示で削除します。
- 文書 (日英) は、合格した項目の行を「検証済」にし、方法と環境 (VS Code の版、拡張機能の版、CLI の版、接続先の OS) を書きます。不合格の項目は、製品の不具合と考えられる場合は、作業を止めて Q を追加し、それ以外は、確かめた動作を制限に書きます。実施しなかった項目の行は、変えません。
- 結果が出た順に、複数の PR に分けてマージしてもかまいません。その場合は、PR-19a、PR-19b のように数えます。

**変えるファイル**: `docs/*/vscode-remote-ssh.md`、`docs/*/cli-without-mcp.md`、`docs/*/coding-agents.md`、`docs/*/remote-dns.md`。

**受入条件**

- M-01〜M-20 のそれぞれについて、結果 (合格、不合格、実施しない) が、全体管理文書にあること。
- 文書の行が、結果と、日英で一致すること。`go test ./internal/doclinks` が成功すること。
- 実施しなかった項目は、1 件の課題にまとめて、この案件の残課題一覧に残すこと。

## 4. 群 P ネットワーク ツールの TLS の引数と接続先の指定

### 4.1. 課題と担当

| 課題 ID | 内容 | 難易度 | 担当 | PR |
| --- | --- | --- | --- | --- |
| BL-048 | `net_exchange` と `net_check` の `ca_cert`、`client_cert`、`client_key`、`server_name` | 中 | kiro-cli (`auto`) | PR-10 |
| BL-048 | `net_request_http` の `connect_to` | 中 | kiro-cli (`auto`) | PR-11 |

Table: 群 P の課題

`net_request_http` の `server_name`、STARTTLS、UDP は、実施しません (LADR-004)。対策元の BL-048 は、PR-11 のマージで「解決済み」にします。STARTTLS と UDP は、この案件の残課題一覧の BL-153 にあります。

### 4.2. PR-10 net_exchange と net_check の TLS の引数

**引数** (2 つのツールに、同じ名前と意味で加えます)

| 引数 | 型 | 意味 |
| --- | --- | --- |
| `ca_cert` | 文字列 | 接続先の PEM ファイルのパス。システムのルート証明書に加えて信頼します |
| `client_cert` | 文字列 | クライアント証明書の PEM ファイルのパス。`client_key` と組で指定します |
| `client_key` | 文字列 | クライアント証明書の秘密鍵の PEM ファイルのパス |
| `server_name` | 文字列 | SNI に送る名前と、証明書の検証に使う名前。省いた場合は、`host` (`net_check` ではターゲットのホスト) |

Table: 加える引数

**動作**

- 4 つの引数は、`tls: true` の場合だけ指定できます。`tls` が偽で指定した場合は、引数のエラーにします (設計の選択)。
- `client_cert` と `client_key` の片方だけを指定した場合は、引数のエラーにします (`net_request_http` と同じ)。
- 3 つのファイルの読み取りは、`net_request_http` と同じく、接続先のパスの許可規則で検査します (`PathArgs` に加えます)。
- `net_exchange`: `insecure` が偽の場合は、システムのルート証明書と `ca_cert` で、`server_name` (省いた場合は `host`) を検証します。`insecure` が真の場合は、検証を省きます (いまと同じ)。出力の TLS の情報の項目は、変えません。
- `net_check`: 検証に失敗しても接続をやめない動作は、変えません。`verified` と `verify_error` の判定に、`ca_cert` と `server_name` を使います。`server_name` と証明書は、1 回の呼び出しのすべてのターゲットに適用します。`insecure` は加えません。
- 実装は、TLS の引数を 1 つの構造体にまとめ、`net_request_http`、`net_exchange`、`net_check` が、同じ関数で `tls.Config` を作る形にします (`internal/tools/net_tls.go`)。`net_request_http` の引数と動作は、変えません。

**変えるファイル**: `internal/tools/net_tls.go`、`net_exchange.go`、`net_check.go`、`net_http.go` (共通の関数を使う形への変更だけ)、`internal/tools` のテスト、`internal/tools/help/network.md`、`docs/*/tools.md`。

**追加するテスト** (テストの中で、認証局、サーバー証明書、クライアント証明書を作ります)

- `net_exchange`: `ca_cert` を指定すると、`insecure` なしで成功すること。指定しないと、検証のエラーになること。
- `net_exchange`: クライアント証明書を求めるサーバーに、`client_cert` と `client_key` で成功し、なしでは失敗すること。
- `net_exchange` と `net_check`: `server_name` が証明書の名前と違う場合に、検証のエラー (`net_check` では `verified: false` と `verify_error`) になること。
- `net_check`: IP アドレスのターゲットが、`server_name` の名前の証明書を受け取り、`ca_cert` で `verified: true` になること。サーバーが受け取った SNI が、`server_name` であること。
- 引数のエラー (`tls` なし、片方だけ) と、パスの許可規則による拒否。

**受入条件**

- 上のテストが成功すること。`go vet ./...`、`make vet-cross`、`make test-race`、CI の全ジョブが成功すること。
- `help_get` の network のトピックと、日英の `tools.md` に、4 つの引数があること。ツールとオプションの一覧の一致を確かめる既存のテストが成功すること。
- 引数を省いた既存の呼び出しの結果が、変わらないこと (既存のテストが、変更なしで成功すること)。

### 4.3. PR-11 net_request_http の connect_to

**引数**: `connect_to` (文字列。`HOST:PORT`。IPv6 は `[::1]:443`)。

**動作**

- URL のホストとポート (ポートを省いた URL では、スキームの既定のポート) への TCP の接続を、`connect_to` の宛先へ向けます。SNI、証明書の検証、`Host` ヘッダーには、URL のホスト名を使います。
- リダイレクトで、ほかのホストまたはポートへ移った場合は、その宛先へ通常どおりに接続します。その場合の許可規則の検査は、通常の要求と同じです。
- 許可規則 (`--allow-host`) は、URL のホストではなく、実際に接続する宛先 (`connect_to` のホストとポート。名前の場合は、解決したアドレスも) に照合します (LADR-004)。
- `connect_to` を指定した呼び出しは、プロキシを通さずに直接接続します (環境変数のプロキシも使いません)。`proxy` に `none` 以外を指定した場合と、`unix_socket` を指定した場合は、引数のエラーにします。
- 形が `HOST:PORT` でない場合と、ポートが 1〜65535 でない場合は、引数のエラーにします。

**変えるファイル**: `internal/tools/net_http.go`、`internal/tools` のテスト、`internal/tools/help/network.md`、`docs/*/tools.md`。

**追加するテスト**

- 名前の証明書を持つテストのサーバーへ、URL を、その名前 (解決できない名前) にし、`connect_to` をサーバーのアドレスにして、`ca_cert` で `insecure` なしに成功すること。サーバーが受け取った SNI と `Host` が、URL の名前であること。
- 許可規則: 接続する宛先だけを許可した場合に成功し、URL のホストだけを許可した場合に拒否されること。
- リダイレクト先のホストへは、`connect_to` が適用されないこと。
- 引数のエラー (`proxy`、`unix_socket`、形)。

**受入条件**

- 上のテストが成功すること。`go vet ./...`、`make vet-cross`、`make test-race`、CI の全ジョブが成功すること。
- `help_get` と、日英の `tools.md` に、`connect_to` と、許可規則の照合の対象が書かれていること。
- このマージで、BL-048 を「解決済み」にします。

## 5. 群 R チャネル上の機能の診断と規則

### 5.1. 課題と担当

| 課題 ID | 内容 | 難易度 | 担当 | PR |
| --- | --- | --- | --- | --- |
| BL-049 | 転送とプロキシの接続別の情報 | 高 | kiro-cli (`claude-opus-5.5`) | PR-12 |
| BL-050 | remote-dns の診断手段 | 中 | kiro-cli (`auto`) | PR-13 |
| BL-113 | ポート転送の宛先の拒否の規則 | 中 | kiro-cli (`auto`) | PR-14 |

Table: 群 R の課題

### 5.2. PR-12 接続別の情報 (BL-049)

**出力の追加** (`forward_status` と `proxy_status`)

- `connections`: 開いている接続の配列です。項目は次のとおりです。

| 項目 | 意味 |
| --- | --- |
| `connection_id` | 接続の番号 (イベントの `connection_id` と同じ) |
| `forward_id`、`direction` | `forward_status` だけ。転送の番号と向き (`local`、`remote`、`socks`) |
| `host`、`port` | 宛先 |
| `opened` | 確立した時刻 (RFC 3339) |
| `age_ms` | 確立からの時間 |
| `idle_ms` | 最後に、どちらかの向きへデータが流れてからの時間 |
| `bytes_to_destination`、`bytes_from_destination` | 宛先へ向かったバイト数と、宛先から戻ったバイト数 |

Table: connections の項目

- 終了のイベント: 確立した接続が終わったときに、`events` に `result: "closed"` のイベントを 1 件加えます。確立のイベントと同じ `connection_id`、宛先の項目に加えて、`reason`、`duration_ms`、`bytes_to_destination`、`bytes_from_destination` を持ちます。
- `reason` は、次の固定の文字列です: `closed by peer` (どちらかの端の正常な終了)、`connection reset` (強制切断や、読み書きのエラー)、`idle timeout` (HTTP プロキシの無通信の時間制限)、`forward closed` (`forward_close` または転送の終了)、`session ended` (セッションの終了)。
- イベントの規則は、「確立または失敗で 1 件。確立した接続は、終了でもう 1 件」になります。失敗と拒否の接続に、終了のイベントはありません。
- 履歴の件数 (直近の 100 件)、`after_seq`、`max_events`、既存の項目の名前と意味は、変えません。常設の転送の接続も、対象です。
- 接続先の操作ログ (`forward_connect`、`proxy_connect`) は、変えません。
- `connections` は、同時接続数の上限 (64) を超えないため、打ち切りの項目は設けません (設計の選択)。

**実装の方針**: `channel.Relay` が、向きごとのバイト数と、最後にデータが流れた時刻を数え、終了の理由とともに、呼び出し元へ返す形にします。`bridge` の側の、転送の管理 (`internal/forward/bridge.go`) と、プロキシの入口 (`internal/clientproxy/gateway.go`) が、開いている接続の表を持ちます。数える処理は、中継の経路にロックを加えない形 (アトミックな加算) にします。

**変えるファイル**: `internal/channel/relay.go`、`connection.go` (コメントの規則)、`internal/forward/bridge.go`、`socks.go`、`spec.go`、`internal/clientproxy/gateway.go`、それぞれのテスト、`internal/tools/help` の該当のトピック、`docs/*/port-forward.md`、`docs/*/client-proxy.md`、`docs/*/development.md` (イベントの規則)。

**追加するテスト**: ローカル転送、リモート転送、SOCKS5、HTTP プロキシ (`CONNECT` と HTTP の要求) のそれぞれで、次を確かめます。

- 開いている間、`connections` に 1 件があり、両方向のバイト数が、送った量と一致すること。データを止めると、`idle_ms` が増えること。
- 終了の理由が、正常な終了、強制切断、`forward_close`、無通信 (HTTP プロキシ。テストでは時間制限を短くします) のそれぞれで、決めた文字列になること。
- 終了の後、`connections` から消え、`active_connections` が戻ること。
- `after_seq` で、確立のイベントの後から読むと、終了のイベントだけが返ること。

**受入条件**

- 上のテストと、`make test-race` が成功すること。CI の全ジョブが成功すること。
- 中継の速度が下がらないこと。`internal/channel` の既存のベンチマーク、または 1[GiB] のローカル転送の時間を、変更の前後で比べ、差が 5% 以内であることを、PR の説明に記載します (設計の選択)。
- 文書 (日英) とヘルプに、`connections`、終了のイベント、`reason` の一覧、イベントの規則が書かれていること。

### 5.3. PR-13 remote-dns の診断手段 (BL-050)

**`bridge` のツール `dns_status`** (`bridge` に `--remote-dns` を指定した場合だけ公開します)

- 入力: `after_seq`、`max_events` (`forward_status` と同じ意味と既定値)。
- 出力: `state`、`active_connections` (処理中の問い合わせの数)、`next_seq`、`truncated`、`events`。
- イベントの項目: `seq`、`time`、`name`、`family` (`any`、`ipv4`、`ipv6`)、`result`、`reason`、`addresses` (解決したアドレスの数。解決した場合だけ)、`duration_ms`。
- `result` と `reason` の組は、次のとおりです。

| `result` | `reason` |
| --- | --- |
| `resolved` | `resolved` |
| `not_found` | `name not found` |
| `failed` | `lookup timeout` (3 秒の時間切れ)、`lookup failed` (ほかの失敗) |
| `denied` | `connection limit reached` (ストリームの上限)、`invalid request` (形の違う問い合わせ) |

Table: dns_status の result と reason

- 解決したアドレスそのものは、記録しません。履歴は、直近の 100 件です。
- 記録するのは、`bridge` の側の結果です。接続先のフォールバック (第 6 章) で解決した名前は、`not_found` として出ます (設計の選択)。

**接続先の操作ログ**: 問い合わせごとのイベント `remote_dns_lookup` を加えます。項目は、`name`、`family`、`result`、`reason` (`dns_status` と同じ文字列。中継できなかった場合は `failed` と `lookup failed`) です。`remote_dns_limit` は、変えません。

**`bridge` の案内**: `--remote-dns` を指定した場合の初期化応答の案内に、`dns_status` を示す 1 行を加えます。

**変えるファイル**: `internal/remotedns/resolver.go` (履歴。`:23` のコメントも直します)、`target.go` (操作ログ)、`internal/bridge/bridge.go` (ツールの登録と案内)、テスト、`internal/tools/help` の該当のトピック、`docs/*/remote-dns.md` (「診断」と制限)、`docs/*/reference.md` (操作ログの表)、`docs/*/tools.md` または `docs/*/client.md` (`bridge` のツールの一覧のある文書)。

**追加するテスト**: 解決、名前なし、時間切れ、上限のそれぞれが、`dns_status` と操作ログに、決めた文字列で出ること。`--remote-dns` なしの `bridge` に、`dns_status` がないこと。Linux のアダプターの経路と、Windows の DNS サーバーの経路の両方で確かめます。

**受入条件**

- 上のテストと、`make test-race` が成功すること。CI の全ジョブ (`dns-lib` を含む) が成功すること。
- 文書 (日英) の、「remote-dns の状態を返すツールはありません」の記述が、`dns_status` の説明に置き換わっていること。操作ログの表に、`remote_dns_lookup` があること。

### 5.4. PR-14 ポート転送の拒否の規則 (BL-113)

- `bridge` のオプション `--forward-local-deny-host` と `--forward-remote-deny-host` を加えます。書式と、繰り返しの指定は、`--proxy-deny-host` と同じです。拒否は、許可より優先します。
- 対象は、許可の規則と同じです (`forward_open` で作る転送の宛先と、SOCKS5 の各接続の宛先)。起動オプションで指定した常設の転送には、照合しません。
- 拒否した `forward_open` は、許可の規則で拒否した場合と同じエラーにします。拒否した SOCKS5 の接続は、既存の `destination not allowed` (`side` は `bridge`) として、イベントに記録します。
- `forward_status` に、`local_deny_hosts` と `remote_deny_hosts` (文字列の配列) を加えます。
- 判定の方法は、プロキシの拒否の規則と同じです (規則に触れる可能性がある宛先を拒否します。`policy.Touches`)。ローカル転送と SOCKS5 では、宛先へ接続するのは接続先のため、CIDR の規則は、`bridge` の側で解決したアドレスで判定します。リモート転送では、`bridge` が実際に接続するアドレスも検査します。

**変えるファイル**: `internal/bridge/bridge.go`、`internal/forward/bridge.go`、`socks.go`、テスト、`internal/tools/help` の該当のトピック、`docs/*/port-forward.md` (オプション、`forward_status`、制限)、`docs/*/client.md`、`docs/*/reference.md` (オプションの一覧)。

**文書の制限に書くこと**: ローカル転送と SOCKS5 では、ホスト名で指定された宛先が、接続先の側で、拒否の範囲のアドレスに解決される場合を、拒否できないこと。アドレスで確実に制限する場合は、接続先の `--allow-host` を使うこと。

**追加するテスト**: 名前、CIDR、ポートの拒否と、拒否が許可 (`'*'` を含む) より優先すること。`forward_open` の両方向と、SOCKS5 で確かめます。常設の転送に照合しないこと。`forward_status` の 2 つの項目。

**受入条件**

- 上のテストと、`make test-race` が成功すること。CI の全ジョブが成功すること。
- オプションを指定しない場合の動作が、変わらないこと (既存のテストが、変更なしで成功すること)。
- 文書 (日英) とヘルプに、オプション、出力の項目、制限が書かれていること。

## 6. 群 S remote-dns のフォールバック

### 6.1. 課題と担当

| 課題 ID | 内容 | 難易度 | 担当 | PR |
| --- | --- | --- | --- | --- |
| BL-051 | 名前解決アダプターの、接続先のリゾルバーへのフォールバック | 高 | kiro-cli (`claude-opus-5.5`) | PR-15 |

Table: 群 S の課題

### 6.2. PR-15 フォールバック (BL-051)

- 接続先の起動オプション `--remote-dns-fallback` (値なし) を加えます。`--remote-dns` なしで指定した場合は、起動エラーにします。Windows の接続先で指定した場合も、起動エラーにします (Windows は、仕組みが違うため対象外です)。
- 指定した場合、名前解決アダプターは、手元が「名前がない」(`ERR NONAME`) と答えたときだけ、接続先の本来の `getaddrinfo` を、元の引数で呼び、その結果を返します。時間切れと中継の失敗 (`EAI_AGAIN`) は、いまと同じく失敗にします。
- 指定は、接続先が、子プロセスの環境変数 `BACKSCRATCHER_DNS_FALLBACK=1` でアダプターへ渡します (設計の選択)。この変数は、`BACKSCRATCHER_DNS_SOCKET` と同じく、利用者の指定を上書きします。
- `sys_get_info` に、`remote_dns_fallback` (真偽値。真の場合だけ出力) を加えます。
- アダプターの印を、`backscratcher_dns_adapter_v1` から `backscratcher_dns_adapter_v2` に上げます。接続先は、`v2` の印がないライブラリを、読み込まずに起動エラーにします (いまの検査と同じ形)。事前にビルドしたライブラリは、リポジトリにはありません。CI とリリースのワークフローが作ります。
- `BACKSCRATCHER_DNS_TRACE` の出力に、フォールバックした問い合わせであることが分かる 1 行を加えます。

**変えるファイル**: `internal/remotedns/assets/preload.c`、`native_linux.go`、`target.go`、接続先の起動オプションの定義 (`cmd/backscratcher` または `internal/server`)、`internal/tools/system.go`、`internal/remotedns` のテスト、`.github/workflows/dns-lib.yml` (テストの手順が要る場合)、`internal/tools/help` の該当のトピック、`docs/*/remote-dns.md` (使い方、制限、検証済みの範囲)、`docs/*/reference.md` (オプション)。

**文書の制限の書き換え**: 「接続先の `/etc/hosts` や内部の DNS だけにある名前を引けない」の制限は、「`--remote-dns-fallback` を指定しない場合」の記述にします。手元のネットワークに同じ名前がある場合に、手元の答えが使われることと、Windows の接続先では使えないことを、制限に書きます。

**追加するテスト** (`internal/remotedns` の、アダプターを読み込む既存のテストに加えます)

- オプションありで、手元が「名前がない」と答え、接続先の `/etc/hosts` だけにある名前が、解決できること。
- オプションなしでは、同じ名前が `EAI_NONAME` になること。
- オプションありでも、手元が時間切れの場合は、`EAI_AGAIN` のままで、フォールバックしないこと。
- 手元が解決した名前は、接続先の `/etc/hosts` に違うアドレスがあっても、手元の答えになること。
- `v1` の印のライブラリを、起動時に拒否すること。

**受入条件**

- 上のテストが、CI の `dns-lib` ジョブの、amd64 と arm64、AlmaLinux 8 (glibc 2.28) とランナーの glibc のすべてで成功すること。
- `go vet ./...`、`make vet-cross`、`make test-race`、CI の全ジョブが成功すること。
- オプションを指定しない場合の動作が、変わらないこと。
- 文書 (日英) とヘルプに、オプション、`sys_get_info` の項目、制限が書かれていること。検証済みの範囲に、フォールバックの行 (方法と環境) があること。

## 7. 群 T 転送の再開

### 7.1. 課題と担当

| 課題 ID | 内容 | 難易度 | 担当 | PR |
| --- | --- | --- | --- | --- |
| BL-045 | `transfer_push` の再開 | 高 | kiro-cli (`claude-opus-5.5`) | PR-16 |
| BL-045 | `transfer_pull` の再開 | 高 | kiro-cli (`claude-opus-5.5`) | PR-17 |

Table: 群 T の課題

再開は自動で行い、引数は加えません (LADR-007)。接続先のツールの入力と出力は、変えません。変えるのは `bridge` (`internal/bridge/transfer.go`) だけです。更新時刻の保持と簡易な比較、往復の削減、空のディレクトリとシンボリック リンクと余分なファイルの削除は、実施しません。この 3 つは、この案件の残課題一覧の BL-152 にあります。対策元の BL-045 は、PR-17 のマージで「解決済み」にします。

### 7.2. 共通の規則

- **部分ファイル**: 名前は、いまと同じ `<名前>.backscratcher-part` です。
- **部分ファイルを残す場合**: 呼び出しのキャンセルと、接続の切断 (チャネルまたは `ssh` の終了) で失敗した場合です。この場合、削除の呼び出しを行いません。
- **部分ファイルを削除する場合**: それ以外のエラー (書き込みまたは読み取りのエラー、最後の照合の不一致、改名の失敗) です。いまと同じです。
- **最後の照合**: 全体の SHA-256 の照合と、照合の後の改名は、変えません。再開したファイルも、全体を照合します。
- **出力**: `files[]` に、`resumed_bytes` (再開によって、送らずに済んだバイト数) を加えます。再開しなかったファイルでは、省きます。
- **変更のないファイルの判定**: 変えません (両端の全体の SHA-256)。

### 7.3. PR-16 transfer_push の再開

1. 送るファイルごとに、最初の単位を送る前に、接続先の部分ファイルの大きさと SHA-256 を、`fs_manifest` (部分ファイルのパスを指定) で取得します。部分ファイルがない場合は、いまと同じく、位置 0 から `mode: overwrite` で送ります。
2. 部分ファイルがある場合:
    - 大きさが 0、または手元のファイルより大きい場合は、位置 0 から送ります。
    - 手元のファイルの、先頭の同じ長さの SHA-256 を計算します。一致する場合は、その位置から、`fs_write` の `offset` で続きを送ります。一致しない場合は、位置 0 から送ります。
    - 大きさが手元のファイルと同じで、SHA-256 も一致する場合は、送らずに、最後の照合と改名へ進みます。
3. 部分ファイルの確認のための往復は、ファイルごとに 1 回です。往復を減らすため、ディレクトリの転送では、最初のマニフェストの取得で、部分ファイルも一覧に含めて調べる形にしてもかまいません (実装の判断)。
4. 取得した `fs_manifest` の呼び出しが、許可規則などで失敗した場合は、再開せずに、位置 0 から送ります。

**変えるファイル**: `internal/bridge/transfer.go`、`internal/bridge` のテスト、`internal/tools/help/transfer.md`、`docs/*/reference.md` (「手元との転送 (bridge)」)。

**追加するテスト** (途中で失敗する接続先に差し替えます)

- 途中で接続が切れた後の、同じ呼び出しが、続きから送ること。2 回目に送ったバイト数が、全体より少なく、`resumed_bytes` が、部分ファイルの大きさであること。転送の後のファイルの SHA-256 が、手元と一致すること。
- キャンセルでも、部分ファイルが残り、次の呼び出しが続きから送ること。
- 部分ファイルの先頭が、手元のファイルと一致しない場合 (手元のファイルを変えた場合) は、位置 0 から送り、結果が正しいこと。
- 部分ファイルが手元より大きい場合は、位置 0 から送ること。
- 書き込みのエラーでは、部分ファイルを削除すること。
- `parallel` が 2 以上で、複数のファイルのうち 1 つだけに部分ファイルがある場合。

**文書の制限に書くこと**: キャンセルまたは切断で終わった転送の部分ファイルが、接続先に残ること。同じファイルの次の転送が成功すると、置き換わること。転送をやめた場合は、利用者が削除すること。

**受入条件**

- 上のテストと、`make test-race` が成功すること。CI の全ジョブが成功すること。
- claude code が、podman の sshd のコンテナーへ、256[MiB] のファイルの `transfer_push` の途中で `ssh` を終了させ、次の `transfer_push` が続きから完了し、両端の SHA-256 が一致することを確かめること。結果は、全体管理文書に残します。
- 部分ファイルがない場合の、接続先への呼び出しの列が、ファイルごとの 1 回の確認を除いて、変わらないこと。

### 7.4. PR-17 transfer_pull の再開

1. 受け取るファイルごとに、手元の部分ファイルを調べます。ない場合は、いまと同じく、位置 0 から読みます。
2. 部分ファイルがある場合:
    - 長さが 0、または、マニフェストの大きさより大きい場合は、削除して、位置 0 から読みます。
    - それ以外は、その長さの位置から、`fs_read` の `offset` で続きを読み、部分ファイルに追記します。
3. 最後に、手元の部分ファイルの全体の SHA-256 を、マニフェストの値と照合します。一致しない場合は、部分ファイルを削除して、エラーにします (次の呼び出しは、位置 0 からになります)。
4. 手元の部分ファイルの先頭の確認は、行いません (設計の選択: 接続先に、先頭だけのハッシュを求める手段がなく、最後の全体の照合で、違う内容からの再開を検出できるため)。

**変えるファイル**: `internal/bridge/transfer.go`、`internal/bridge` のテスト、`internal/tools/help/transfer.md`、`docs/*/reference.md`。

**追加するテスト**

- 途中で接続が切れた後の、同じ呼び出しが、続きから読むこと。`resumed_bytes` が、部分ファイルの長さであること。結果の SHA-256 が、接続先と一致すること。
- キャンセルでも、部分ファイルが残ること。
- 部分ファイルの内容が違う場合 (接続先のファイルを変えた場合) は、最後の照合でエラーになり、部分ファイルが消え、次の呼び出しが、位置 0 から成功すること。
- 部分ファイルがマニフェストより大きい場合は、位置 0 から読むこと。

**文書の制限に書くこと**: キャンセルまたは切断で終わった転送の部分ファイルが、手元に残ること。接続先のファイルが、中断の後に変わった場合は、次の転送が 1 回エラーになり、その次の転送で、最初から受け取ること。

**受入条件**

- 上のテストと、`make test-race` が成功すること。CI の全ジョブ (Windows を含む) が成功すること。
- claude code が、podman の sshd のコンテナーから、256[MiB] のファイルの `transfer_pull` の途中で `ssh` を終了させ、次の `transfer_pull` が続きから完了し、両端の SHA-256 が一致することを確かめること。
- このマージで、BL-045 を「解決済み」にします。

## 8. 知見の反映計画

この案件で得た知見のうち、将来も必要なものを、次の正本へ反映します。各 PR に含めます。

| 知見 | 反映先 |
| --- | --- |
| `sudo` ジョブは、`use_pty` の無効と有効の 2 回を動かし、設定が効いていることを、動作で確かめる | 開発ガイドの CI の節と、sudo の表 (PR-01) |
| パスワードが必要な sudo での、接続の終了時の実際の動作 | 開発ガイドの sudo の制限 (PR-01) |
| `skills` ジョブは、amd64 と arm64 で動き、SSH 経由の接続と配置を、sshd のコンテナーで確かめる | 開発ガイドの CI の節 (PR-02、PR-03) |
| Windows の接続先の SSH の経路は、`ssh-windows` ジョブが、4 つの既定のシェルで確かめる | 開発ガイドの CI の節、`user-guide.md` (PR-05) |
| `probe.sh` の `BACKSCRATCHER_PROBE_INFO` | connect スキルの `SKILL.md`、`user-guide.md`、`probe.sh` の先頭のコメント (PR-04) |
| TLS の引数は、3 つのネットワーク ツールで同じ名前と意味を持ち、1 つの関数で `tls.Config` を作る | `tools.md`、`help/network.md`、`net_tls.go` のコメント (PR-10) |
| `connect_to` では、許可規則を、実際に接続する宛先に照合する | `tools.md`、`help/network.md`、`net_http.go` のコメント (PR-11) |
| 接続のイベントは、確立または失敗で 1 件、確立した接続は、終了でもう 1 件 | 開発ガイド、`port-forward.md`、`client-proxy.md`、`channel.ConnEvent` のコメント (PR-12) |
| remote-dns の失敗の原因は、`dns_status` と、操作ログの `remote_dns_lookup` で調べる | `remote-dns.md` の「診断」、`reference.md` (PR-13) |
| ポート転送の拒否の規則は、ローカル転送と SOCKS5 では、`bridge` の側の名前解決で判定する | `port-forward.md` の制限 (PR-14) |
| フォールバックは、手元が「名前がない」と答えた場合だけで、時間切れでは行わない。アダプターの印を変えたら、古いライブラリは拒否する | `remote-dns.md`、`preload.c` と `native_linux.go` のコメント (PR-15) |
| 部分ファイルは、キャンセルと切断では残し、ほかのエラーでは削除する。再開は、先頭の一致 (`transfer_push`) と、最後の全体の照合で守る | `reference.md`、`help/transfer.md`、`transfer.go` のコメント (PR-16、PR-17) |

Table: 知見の反映先

- 帯域を絞る中継のプログラムと、ダミーのエンドポイントは、1 回の検証のための道具のため、正本には反映しません。検証の記録に残します。

## 9. 残課題一覧の更新

### 9.1. 対策元の残課題一覧

対象は `261208-backlog-iteration3-backlog.md` です。

- **この文書の作成の時点**: 14 件の状態を「対応中」にし、「継続作業での経緯と対処」に、この文書の該当の節と、対策の方針を記載します。
- **PR のマージの時点**: 該当の課題の状態を、次の表のとおりにし、「継続作業での経緯と対処」に、PR の番号と結果を記載します。

| 課題 | 状態を変える時点 | 新しい状態 |
| --- | --- | --- |
| BL-124 | PR-01 のマージ | 解決済み |
| BL-111 | PR-08 のマージ | 解決済み (基準を満たさなかった場合と、計測を行わなかった場合は、案件の終わりに「次フェーズへ転記」) |
| BL-048 | PR-11 のマージ (PR-10 では経緯だけを追記) | 解決済み |
| BL-049、BL-050、BL-113、BL-051 | PR-12、PR-13、PR-14、PR-15 のマージ | 解決済み |
| BL-045 | PR-17 のマージ (PR-16 では経緯だけを追記) | 解決済み |
| BL-144 | PR-02、PR-03、PR-09 のマージ (W-06、W-07 の実施と、W-08、W-09 の記録) | 解決済み |
| BL-123 | PR-04、PR-05、PR-18 のマージ (W-10〜W-13 の実施と、W-09、W-14 の記録) | 解決済み |
| BL-145 | PR-05、PR-09、PR-18、PR-19 のマージ (W-10、W-11、W-15、W-17、M-12 の実施と、W-14、W-16 の記録) | 解決済み |
| BL-146 | PR-06、PR-09、PR-19 のマージ (W-18 の実施、W-19、W-20 の記録、W-23 の結果) | 解決済み |
| BL-119 | PR-02、PR-07、PR-19 のマージ (W-04、W-05 の実施と、W-21 の結果) | 解決済み |
| BL-147 | PR-19 のマージ (W-21、W-22 の結果) | 解決済み |

Table: 対策元の課題の状態の更新

- 受け皿の課題 (BL-119、BL-123、BL-144〜BL-147) は、含まれる項目のすべてが、実施、閉じる、または、この案件の残課題一覧への転記のいずれかになった時点で、「解決済み」にします。転記した項目がある場合は、転記先の課題 ID を記載します。
- 状態の語は、これまでの残課題一覧で使われている語 (「解決済み」「クローズ (対処不要)」「次フェーズへ転記」) を使います。
- 作業を止めて Q を追加した課題は、Q の解決まで「対応中」のままにします。
- **案件の終わり (第 3 ゲートの前)**: 対策元の全項目が、解決または転記で片付いた時点で、対策元の案件 (`261208-backlog-iteration3`) の記録を、`docs/prompts/past/` へ移します (`AGENTS.md` の規則)。

### 9.2. この案件の残課題一覧

対象は `261208-backlog-iteration4-backlog.md` です。作業中に気付いた事項を随時追記し、第 3 ゲートの前に再構築します。

| 項目 | 由来 | 扱い |
| --- | --- | --- |
| BL-150 | この案件の調査で摘出 | PR-01 で解決し、再構築の時点で除きます |
| BL-151 | この案件の調査で摘出 | PR-08 で解決し、再構築の時点で除きます |
| BL-152 (転送の、更新時刻による比較、往復の削減、空のディレクトリなど) | BL-045 のうち、実施しない範囲 | 残します |
| BL-153 (ネットワーク ツールの STARTTLS と UDP) | BL-048 のうち、実施しない範囲 | 残します |
| `test-bed` で実施できなかった項目 | 3.3 節 | 実施できなかった場合だけ、1 件にまとめて加えます |
| ユーザーが実施しなかった項目 | 3.4 節 | 実施しなかった項目がある場合だけ、1 件にまとめて加えます |
| 遅い経路での計測の対策 (送信の先読み) | 2.9 節 | 基準を満たさなかった場合だけ加えます |
| 作業中に見つかり、この案件で解決しなかった事項 | 随時 | 随時追記します |

Table: この案件の残課題

## 10. 設計の選択と確認事項

### 10.1. 設計の選択

確認で決まっていない細部について、この文書が選んだ内容です。第 2 ゲートの承認は、これらを含みます。変えたい点があれば、章の承認の際に指摘してください。

| 節 | 選んだ内容 |
| --- | --- |
| 1.1 | 難易度が低と中は kiro-cli の `auto`、高は `claude-opus-5.5`。2 回の手直しで解消しない場合に、上のモデル、次に claude code へ切り替える。検証が中心の PR は claude code が行う |
| 1.4 | PR は 19 個。BL-048 と BL-045 を、それぞれ 2 つに分ける |
| 1.5 | タグの日付は、リリースを作る日。同じ日付のタグがある場合は、2 番目の数字を上げる。Release は `gh release create` で公開する |
| 1.3、3.3 | `test-bed` で変えた設定は、項目ごとに元へ戻し、記録する |
| 1.6、3.4 | ユーザーへの最初の通知は、REL-01 と準備の完了の時点。確認は、REL-01 のリリースの版で行う |
| 2.2 | `use_pty` の確認は、疑似端末の中の端末の名前の比較で行う。sudo-rs が `!use_pty` を受け付けない場合は、文書に書いて、Q を追加しない。接続の終了時のテストは、観測した動作を期待値にする |
| 2.3 | `skills` ジョブを行列にし、静的な検査は `ubuntu-latest` だけで動かす |
| 2.4 | SSH 経由の確認を、1 つのスクリプト (`ssh-e2e.test.sh`) にまとめ、amd64 でも動かす。remote-dns の手順を動かせない場合は、その部分だけを「未検証」に残す |
| 2.5 | `probe.sh` に `BACKSCRATCHER_PROBE_INFO` を加える (設定しない場合の動作は変えない) |
| 2.6 | Windows の確認を、別のジョブ `ssh-windows` にする。remote-dns、クライアント経由のプロキシ、code-server は、このジョブの対象にしない |
| 2.9 | 中継のプログラムは、リポジトリに入れず、検証の記録に残す。実現性の合格の条件は、設定した速度の 80% から 120% |
| 3.2 | 閉じる項目のうち、W-16、W-19、W-20 は、行を除いて制限に書く。W-08、W-09、W-14 は、行を変えない |
| 4.2 | TLS の引数を、`tls` が偽で指定した場合は、エラーにする |
| 4.3 | `connect_to` を指定した呼び出しは、環境変数のプロキシも使わない。リダイレクト先には適用しない |
| 5.2 | `connections` に、打ち切りの項目を設けない。中継の速度の差を、5% 以内で確かめる |
| 5.3 | `dns_status` は、`bridge` の側の結果を記録する。フォールバックで解決した名前は、`not_found` と出る |
| 6.2 | フォールバックの指定を、環境変数 `BACKSCRATCHER_DNS_FALLBACK` でアダプターへ渡す。`sys_get_info` の項目は、真の場合だけ出す |
| 7.4 | `transfer_pull` は、部分ファイルの先頭を確かめず、最後の全体の照合で守る |

Table: 設計の選択

### 10.2. 確認事項

ユーザーの判断が必要で、この文書では決められなかった事項は、ありません。

第 2 ゲートで、特に見てほしい点は、次のとおりです。

- PR の数 (19 個) が、質問の時点の目安 (10〜15 個) より多いこと。
- kiro-cli に、利用の上限の目安を設けていないこと (指示がないため)。使えなくなった場合は、claude code が実装します。
- ユーザーの確認 (3.4 節の M-01〜M-20) の量。M-04 (意図して起こせない)、M-07 (Linux または macOS の VS Code が要る)、M-19 (実際の Azure OpenAI が要る) は、条件がそろわなければ「未検証」のまま残ります。M-06 は、3 時間の待ち時間があります。M-13 は、翌日以降の操作です。
- `test-bed` の設定を変えること (既定のシェル、`winget` の管理者の設定、利用者の追加、名前解決の設定)。項目ごとに、元へ戻します。
- リリースを 2 回作ること。REL-02 では、名前解決アダプターの印が変わります。

次の事項は、実施の中で、結果が期待と違った場合に、作業を止めて Q を追加します (この文書では、結果を仮定していません)。

- 帯域を絞る中継を、`ssh` の `ProxyCommand` に挟めない場合 (2.9 節。CI の `tc` を使う方法に変えるかを確認します)。
- `windows-latest` のランナーで、OpenSSH のサーバーを起動できない場合、既定のシェルを変えられない場合、既定のシェルが bash のときに、配置または接続ができない場合 (2.6 節)。
- `ubuntu-latest` のランナーで、kind のクラスターを作れない場合 (2.7 節)。
- `ubuntu-24.04-arm` のランナーで、コンテナーを動かせない場合、または arm64 でだけ失敗するテストがある場合 (2.3 節、2.4 節)。
- 検証のテストが、製品の不具合を見つけた場合 (第 2 章、第 3 章)。
- 機能の追加で、既存の引数、出力、既定の動作を変える必要があると分かった場合 (第 4 章から第 7 章)。
- kiro-cli と claude code のどちらでも、受入条件を満たせない場合。
