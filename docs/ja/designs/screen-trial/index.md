# 画面の2つの候補の比較

Status: Draft

> 注記: このページは、選んだあとの記録である。
>
> 1. Maintainerは、Godotのネイティブアプリ（候補B）を選んだ（[#154](https://github.com/cloveclovedev/airship/issues/154)、[技術要素](../../requirements/technology.md)）。下の比較は、その選択の記録である。
> 2. [#155](https://github.com/cloveclovedev/airship/issues/155)で、`internal/kiosk`、`screen-trial/browser`、`cmd/screen-trial`、`scripts/test-kiosk.sh`、Godotの時計の候補の名前を消した。
> 3. 候補Aのコマンドは、Aのコードを持つ最後のコミットでだけ動く。そのコミットは`c000477`で、Aのコードをすべて持つ。時計のコマンド（`internal/kiosk`と`scripts/test-kiosk.sh`）は、`b94c14f`でも動く。

v0.1の時計を、kioskブラウザ（候補A）とGodotのネイティブアプリ（候補B）の両方で作った。このページは、[技術要素](../../requirements/technology.md)の「比べる観点」のうち開発機で測れるものを、数字と使ったコマンドで並べる。ホームサーバで確かめたことは、[ホームサーバで確かめること](#ホームサーバで確かめること)の表にある。このページは比べただけで、選んでいない。選んだのはMaintainerで、結果は[技術要素](../../requirements/technology.md)にある。

時計のほかに、光とぼかしの表現を比べる試作（[#63](https://github.com/cloveclovedev/airship/issues/63)）も両方で作った。描いた間取りは[表現の試作に描く間取り](floor-plan.md)にある。

## 要件

- [常時表示の画面](../../requirements/display/index.md)
  - `AIR-DISPLAY-001` 縦置きの1600×2560に合わせる
  - `AIR-DISPLAY-002` 時計を表示する
  - `AIR-DISPLAY-003` 表示が止まっていることが分かる
  - `AIR-DISPLAY-004` 画面が止まったら利用者に知らせる
  - `AIR-DISPLAY-005` 動かしていないポインタを隠す
- [デプロイ](../../requirements/deploy/index.md)
  - `AIR-DEPLOY-001` イメージはCIで作る

## 全体像

候補Bは、[ソースコード全体構成](../../architecture/overview.md)の`godot/`にあたる。Bは、`internal/screen`の`/ws`にWebSocketでつながる。Bの試験のコマンドは`scripts/test-godot.sh`で、Bの書き出しは`scripts/export-godot.sh`である。候補Aのコードは、上の注記のとおり消した。Aは`internal/kiosk`にあり、同じ`/ws`につながった。Aの試験のコマンドは`scripts/test-kiosk.sh`だった。

## 測った環境

| 項目 | 値 |
|---|---|
| 日付 | 2026-12-07 |
| コミット | `8c1d129` |
| 開発機 | macOS 27.0.1、Apple Silicon（`darwin/arm64`） |
| 道具 | Go 1.27.4、Godot 4.7.2（`4.7.2.stable.official.ed1daf0bf`）、Google Chrome 158.0.8127.108、Node.js 26.14.0 |

時間は、Bのビルドの手順の4を除いて、1回だけ測った。Bの4は3回測った。Bの4は、このページを足したブランチで測った。`8c1d129`との違いは文書だけである。ビルドのキャッシュ（`GOCACHE`）は空の場所を指し、Goのモジュールのキャッシュは既にあった。ホームサーバでの時間は、これと違ってよい。

上の表の日付とコミットは、ビルドの手順の時間のものである。[#60](https://github.com/cloveclovedev/airship/issues/60)の変更のあとの数字（行数と試験の数）は、次の環境で測った。開発機と道具は上と同じである。

| 項目 | 値 |
|---|---|
| 日付 | 2026-12-08 |
| コミット | `df87857` |
| 測った数字 | 「作りやすさ」の行数、「CIで要る手順」の試験の数 |

`df87857`のあと、`internal/kiosk`、`godot/`、`scripts/`は変わった。たとえば[#102](https://github.com/cloveclovedev/airship/issues/102)は、Aにポインタを隠すファイルを足した。[#103](https://github.com/cloveclovedev/airship/issues/103)は、Bにポインタを隠すファイルを足した。行数と試験の数は測り直しておらず、`df87857`の数字のままである。

## 比べた結果

各セルは、測った数字か結果と、それを出したコマンドである。CIの行はCIで動かしておらず、どのセルも「not run」である。CIの行には、開発機で動かした結果だけを書く。

| 観点 | A: kioskブラウザ | B: Godotのネイティブアプリ |
|---|---|---|
| ビルドの手順 | 1. `gh repo clone cloveclovedev/airship`: 13.8秒（AとBで共通）<br>2. `go build -o airship ./cmd/airship`: 2.8秒。ページのファイルは`embed`でバイナリに入るので、ほかの手順は要らない<br>3. `AIRSHIP_PORT=18093 ./airship`: `/readyz`が200を返すまで0.73秒<br>4. `"Google Chrome" --headless --screenshot --window-size=1440,2560 http://127.0.0.1:18093/`: 0.6秒で1440×2560のPNGが出た<br>クローンのあと、画面が出るまで合わせて約4.1秒。画面を出すのに要る道具はGoとブラウザで、JavaScriptの試験にはNode.jsも要る | 1. クローンはAと同じ<br>2. バックエンドの`go build`と起動はAの2と3と同じ（2.8秒と0.73秒）。Bもバックエンドにつながるためである<br>3. `godot --headless --path godot --import`: 1.5秒。`godot/.godot/`に3.9 MBのキャッシュができる<br>4. `godot --path godot --write-movie <dir>/m.png --quit-after 10 -- --backend=ws://127.0.0.1:18093/ws`: 0.9秒で1440×2560のPNGが10枚出た（3回で0.88秒から0.90秒）。最後のフレームには、帯がなく、下端に`backend 22:32:31`が出た。3で起動したバックエンドにつながった<br>クローンのあと、画面が出るまで合わせて約5.9秒。要る道具はGoとGodot 4.7.2のエディタ。書き出したバイナリは作っていない（下のCIの行） |
| CIで要る手順（not run） | 今の`.github/workflows/go.yml`は、`gofmt`、`go build ./...`、`go vet ./...`、`go test -race ./...`を動かす。ページは`embed`でバイナリに入るので（[embed](https://pkg.go.dev/embed)）、`go build`とイメージのビルドがページも含む。`Dockerfile`は`internal`をまるごとコピーする<br>足りない手順は、JavaScriptの試験の2つ。<br>1. `actions/setup-node`でNode.js 18.15以降を入れる（[actions/setup-node](https://github.com/actions/setup-node)）<br>2. `scripts/test-kiosk.sh`。`internal/kiosk/test/*.test.mjs`を`node --test`で動かす（[Node.js Test runner](https://nodejs.org/api/test.html)）。試験の失敗、読み込めないファイル、試験が1つもないとき、`node`がないときに終了コード1で終わる<br>開発機の結果: `scripts/test-kiosk.sh`は56の試験がすべて通り、終了コード0で終わった | 足りない手順は3つ。どれも[#60](https://github.com/cloveclovedev/airship/issues/60)が足したスクリプトを呼ぶ。<br>1. `scripts/export-godot.sh <出力のパス>`。Godot 4.7.2のLinux版のエディタと書き出しのテンプレートをダウンロードし、スクリプトに固定したSHA-256で確かめる。取り込みのあと、`godot/export_presets.cfg`のプリセット`Linux`で、`.pck`を入れた1つの実行ファイルを書き出す。Linux（x86_64）だけで動き、GPUも秘密の値も要らない（[Exporting for Linux](https://docs.godotengine.org/en/stable/tutorials/export/exporting_for_linux.html)、[Command line tutorial、Exporting](https://docs.godotengine.org/en/stable/tutorials/editor/command_line_tutorial.html#exporting)）<br>2. `scripts/test-godot.sh`。プロジェクトを取り込み、`res://tests/run_tests.gd`を動かす。Godot 4.7.2を環境変数`GODOT`で指す。Godotはスクリプトを読み込めなくても終了コード0で終わるので、スクリプトは出力の`SCRIPT ERROR:`と行`<n> checks, 0 failures`も見て、終了コード1で終わる<br>3. 1で書き出した1つのファイルを成果物に置く。ワークフローの変更はMaintainerのPull Requestで行う<br>開発機の結果: `scripts/test-godot.sh`は198の確認がすべて通り、終了コード0で終わった。`scripts/export-godot.sh`はmacOSでは止まるので、開発機では動かしていない |
| 起動のしかた | バックエンド: `./airship`。ポートは`config/airship.toml`の8080で、環境変数`AIRSHIP_PORT`で替えられる<br>画面: ブラウザで`http://<バックエンド>/`を開く。ページは自分のホストの`/ws`につなぐので、引数は要らない<br>結果: 上の4のコマンドで、0.6秒で時計が出た。ホームサーバでのkioskの引数は、home-infraで決める | バックエンド: `AIRSHIP_PORT=18080 ./airship`<br>画面（開発機）: `godot --path godot -- --backend=ws://127.0.0.1:18080/ws`。`--backend`を省くと、既定値の`ws://127.0.0.1:8080/ws`につなぐ。先に`--import`が要る<br>画面（ホームサーバ）: `scripts/export-godot.sh`が書き出した1つの実行ファイルを、`<出力のパス> -- --backend=ws://127.0.0.1:<ポート>/ws`で動かす。ポートはhome-infraが決める。`--backend`は`--`のあとに置く。アプリは`OS.get_cmdline_user_args()`で`--`のあとの引数だけを読むので、`--`がないと既定値の`ws://127.0.0.1:8080/ws`につなぐ<br>ウィンドウ: `project.godot`の`display/window/size/mode=3`（`Window.MODE_FULLSCREEN`。排他的全画面ではない）なので、引数なしで枠のない全画面で開く（[#70](https://github.com/cloveclovedev/airship/issues/70)）。Godotの`--windowed`は、このプロジェクトのウィンドウを変えない。開発でウィンドウで開くときは、gitが無視する`godot/override.cfg`で`window/size/mode=0`を上書きする<br>ログ: 帯が出たときと消えたときに1行ずつ、途絶ごとに2行だけ書き、再接続のたびには書かない（[#71](https://github.com/cloveclovedev/airship/issues/71)）。最初の接続が開くまで帯が出るので、起動のたびにも同じ2行（`unreachable (closed)`と`reachable`）を書く。行の形は`godot/README.md`にある<br>結果: 上の4のコマンドで、0.9秒で10フレームが出て、バックエンドにつながった。これは`8c1d129`で測った。そのころの`project.godot`は全画面を指定しておらず、ふつうのウィンドウで開いた（[#53](https://github.com/cloveclovedev/airship/pull/53)のレビュー） |
| 日本語の表示 | 結果: 日付の曜日（`（水）`）と`接続が切れています`が、Noto Sans JPで出た（[画面の写真](#画面の写真)の上の2枚）<br>フォントに要った手順:<br>1. OTFファイルとライセンス文を`internal/kiosk/static/fonts/`に置く<br>2. `clock.css`の`@font-face`でフォントを指定する<br>コマンド: 時計の写真は`"Google Chrome" --headless --screenshot --virtual-time-budget=3000 --window-size=1600,2560 http://127.0.0.1:18093/`。帯の写真は、DevToolsでビューポートを1600×2560にし、バックエンドを止めて3秒後に撮った | 結果: 日付の曜日（`（月）`）と`接続が切れています`が、Noto Sans JPで出た（[画面の写真](#画面の写真)の下の2枚）<br>フォントに要った手順:<br>1. OTFファイルとライセンス文を`godot/fonts/`に置く<br>2. `main.tscn`のラベルにフォントを指定する<br>3. `godot --headless --path godot --import`を動かす。取り込まないと既定のフォントで出る（[#53](https://github.com/cloveclovedev/airship/pull/53)の「Effort notes」）<br>コマンド: 時計の写真は`godot --path godot --write-movie <dir>/clock.png --quit-after 10`、帯の写真は`godot --path godot --write-movie <dir>/notice.png --quit-after 300 -- --backend=ws://127.0.0.1:9/ws`。ほかに`godot --headless --path godot --script res://tests/run_tests.gd`が、ラベルのフォントのパスを確かめる |
| 作りやすさ | 8ファイル、841行。コマンドは`wc -l $(git ls-files -- internal/kiosk ':!*.otf' ':!*/OFL.txt' ':!*.import' ':!*.uid')`<br>内訳: コード400行（`handler.go` 101、`clock.css` 70、`clock.js` 50、`connection.js` 159、`clock.html` 20）、試験441行（`handler_test.go` 135、`clock.test.mjs` 22、`connection.test.mjs` 284）。ほかに`cmd/airship/main.go`に2行<br>試験のスクリプト: 50行。コマンドは`wc -l scripts/test-kiosk.sh`<br>「Effort notes」（[#50](https://github.com/cloveclovedev/airship/pull/50)、[#52](https://github.com/cloveclovedev/airship/pull/52)）: 試験のパスを`ServeMux`が整えて、307を返した。フォントのファイルを自分でダウンロードした。DevToolsのポートが、ほかのプロセスと重なった。接続が切れたときの写真は、DevToolsで撮った<br>#60のPull Request（[#77](https://github.com/cloveclovedev/airship/pull/77)、[#78](https://github.com/cloveclovedev/airship/pull/78)、[#80](https://github.com/cloveclovedev/airship/pull/80)）には「Effort notes」の節がない。その「Design」から、手間のかかった点を挙げる: 試験のないファイルを、Nodeは通った試験1つと数えた（#77）。Nodeの偽のタイマーは`performance.now()`を進めないので、偽物を`connect(env)`に渡した（#78）。`setInterval`の上限（2147483647ミリ秒）を超える間隔は、すぐに何度も動くので断った（#80） | 9ファイル、1337行。コマンドは`wc -l $(git ls-files -- godot ':!*.otf' ':!*/OFL.txt' ':!*.import' ':!*.uid')`<br>内訳: コード469行（`clock.gd` 28、`connection.gd` 157、`main.gd` 125、`main.tscn` 101、`project.godot` 29、`export_presets.cfg` 29）、試験691行（`tests/run_tests.gd`）、`README.md` 175行、`.gitignore` 2行<br>試験と書き出しのスクリプト: 176行（`test-godot.sh` 49、`export-godot.sh` 127）。コマンドは`wc -l scripts/test-godot.sh scripts/export-godot.sh`<br>「Effort notes」（[#53](https://github.com/cloveclovedev/airship/pull/53)、[#55](https://github.com/cloveclovedev/airship/pull/55)）: `_ready`が`_initialize`の中で動かず、試験が仮の文字を見た。取り込みなしで既定のフォントのまま試験が通った。浮動小数点と`String`の`==`で、headlessの実行がデバッガで止まった。読み込めない試験のスクリプトが終了コード0で終わった。接続に失敗するたびに、エンジンが警告を出す<br>#60のPull Request（[#77](https://github.com/cloveclovedev/airship/pull/77)、[#79](https://github.com/cloveclovedev/airship/pull/79)、[#81](https://github.com/cloveclovedev/airship/pull/81)、[#85](https://github.com/cloveclovedev/airship/pull/85)、[#86](https://github.com/cloveclovedev/airship/pull/86)、[#89](https://github.com/cloveclovedev/airship/pull/89)）には「Effort notes」の節がない。その「Design」から、手間のかかった点を挙げる: 読み込めない試験のスクリプトを、出力を読んで見つけた（#77）。沈黙を数え始める時を、接続が開いた時にした。開くのは`_connect`より遅いからである（#79）。`Timer`ノードが試験で早く動いた（300ミリ秒に289ミリ秒）ので、`Time.get_ticks_msec()`で数えた（#81）。手元の`override.cfg`で試験が変わらないよう、試験は`project.godot`を`ConfigFile`で読む（#85）。再接続のたびのエンジンの警告を、`Engine.print_error_messages`で止めた（#86）。書き出しでは、Godotのデータを自己完結モードで1つのディレクトリにまとめ、試験を書き出しから外した（#89） |

コードと試験だけを足すと、Aは841行、Bは1160行である。Bの合計の1337行は、Aにない`README.md`（175行）と`.gitignore`（2行）を含む。Bのコードの469行は、書き出しのプリセット`export_presets.cfg`（29行）を含む。スクリプトは合計に含まない（Aは50行、Bは176行）。

行数は、フォント、ライセンス文、`.import`ファイル、`.uid`ファイルを数えない。`.uid`ファイルはGodotが作るファイルである（[UID changes coming to Godot 4.4](https://godotengine.org/article/uid-changes-coming-to-godot-4-4/)）。Bの`main.tscn`と`project.godot`は、Godotのテキスト形式のファイルで、数に含む。

## 何もしていないときのCPUとメモリ

2つの候補を、ウィンドウを出してローカルのバックエンドにつなぎ、入力なしで600秒動かした。`scripts/measure-idle.sh`が10秒ごとに60回測った。2つの測定は同時に動かした。

| 値（600秒、60回） | A: kioskブラウザ | B: Godotのネイティブアプリ |
|---|---|---|
| CPU（%）の平均 | 1.50 | 0.89 |
| CPU（%）の最大 | 7.60 | 1.10 |
| メモリ（MiB）の平均 | 626.6 | 263.3 |
| メモリ（MiB）の最大 | 782.3 | 264.6 |

| 項目 | 値 |
|---|---|
| 日付 | 2026-12-07、14:05:54Z（UTC）から600秒 |
| コミット | `c3186ce`。このコミットの`scripts/measure-idle.sh`で測った。画面とバックエンドのコードは`682bdd3`と同じで、違いはこのスクリプトと文書だけである |
| 機械 | 開発機（Mac18,5、Apple M6、12コア、メモリ32 GB）。ホームサーバではない |
| OS | macOS 27.0.1（26A434） |
| 版 | Google Chrome 158.0.8127.108、Godot 4.7.2（`4.7.2.stable.official.ed1daf0bf`）、Go 1.27.4 |

使ったコマンドは次のとおりである。どれもリポジトリのルートで動かした。

```sh
AIRSHIP_PORT=18080 go run ./cmd/airship
# A
"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --app=http://127.0.0.1:18080/ --window-size=1440,2560 --user-data-dir=/tmp/airship-43/chrome-idle --no-first-run --no-default-browser-check
scripts/measure-idle.sh /tmp/airship-43/chrome-idle 600
# B
godot --headless --path godot --import
godot --path godot -- --backend=ws://127.0.0.1:18080/ws
scripts/measure-idle.sh "godot --path godot" 600
```

数字の読み方:

- CPUは、10秒の間にプロセスが使ったCPU時間を、10秒で割った値である。100%がCPUの1コアにあたる。`ps`の`%cpu`は使わない。Linuxでは、`%cpu`はプロセスが始まってからの平均だからである。
- CPU時間は、macOSでは`ps`の`time`（0.01秒の単位）から読む。Linuxの`ps`の`time`は秒の単位しかないので、Linuxでは`/proc/<pid>/stat`の`utime`と`stime`から読む。
- 2回の測定の間に終わったプロセスのCPU時間は、数に入らない。短いプロセスが多いと、CPUの値は小さく出る。
- メモリは、プロセスごとの常駐メモリ（`ps`の`rss`）の合計である。Aは複数のプロセスで動く。プロセスどうしで共有するページはプロセスごとに数えるので、Aの値は実際に使う量より大きく出る。
- Aのパターンは`--user-data-dir`のディレクトリで、そのChromeのすべてのプロセスに当たる。
- 測定は、どちらの候補も起動の約30秒後に始めた。
- 測定の間、開発機ではほかのプロセスも動いていた。ロードアベレージ（1分）は、測定の前に2.08、後に1.79だった。
- このページの測った値（時間、CPU、メモリ、行数、試験の数）は、画面の大きさが1440×2560のときに測った。そのあと[#105](https://github.com/cloveclovedev/airship/issues/105)で、Bのビューポートを1600×2560にした。値は測り直していない。

## 画面の写真

写真はどれも1600×2560である。Bの写真の撮り方は、写真を加えたPull Request（[#53](https://github.com/cloveclovedev/airship/pull/53)と[#55](https://github.com/cloveclovedev/airship/pull/55)）にある。Bの写真は、[#105](https://github.com/cloveclovedev/airship/issues/105)で同じ撮り方のまま1600×2560で撮り直した。Aの写真は、[#106](https://github.com/cloveclovedev/airship/issues/106)で1600×2560で撮り直した。Aの撮り方は「日本語の表示」の行にある。時計の写真では、バックエンドの時刻の行が出るまで`--virtual-time-budget=3000`で待った。帯の写真は、[#52](https://github.com/cloveclovedev/airship/pull/52)と同じくDevToolsで撮った。写真は、バックエンドの時刻の行に候補の名前を足した[#104](https://github.com/cloveclovedev/airship/issues/104)より古い。そのため、写真の行には名前がなく、`backend 18:20:15`の形である。

| 候補 | 時計 | 接続が切れたとき |
|---|---|---|
| A: kioskブラウザ | ![候補Aの時計](screenshots/browser-clock.png) | ![候補Aの、接続が切れたときの画面](screenshots/browser-notice.png) |
| B: Godotのネイティブアプリ | ![候補Bの時計](screenshots/godot-clock.png) | ![候補Bの、接続が切れたときの画面](screenshots/godot-notice.png) |

## 2つの候補で同じもの

| 項目 | 内容 | 出どころ |
|---|---|---|
| メッセージ`time` | バックエンドは、接続ごとに`{"type":"time","unix_ms":<整数>}`を1秒ごとに送る。どちらの画面も、`time`と`hello`のほかのメッセージを無視する | `internal/screen/handler.go`の`timeInterval` |
| メッセージ`hello`と`alive` | バックエンドは、接続が開いたら最初に`{"type":"hello","alive_interval_ms":<n>}`を送る。どちらの画面も、`hello`から1間隔あとから、そのWebSocketで`n`ミリ秒ごとに`{"type":"alive"}`をテキストメッセージで送る。2つ目の`hello`は間隔を置き換える。`alive_interval_ms`が正の整数でない`hello`は、何も始めない。WebSocketが閉じたら送るのをやめ、新しい接続は自分の`hello`を待つ。受ける間隔の上限だけが違う。Aは`setInterval`の上限の2147483647ミリ秒、Bは2^53ミリ秒である。[#168](https://github.com/cloveclovedev/airship/issues/168)が、この2つのメッセージを消した。[#167](https://github.com/cloveclovedev/airship/pull/167)が`AIR-DISPLAY-004`（止まったら知らせる）を廃止したためである | [画面の生存確認の設計](../screen-heartbeat/index.md)、`internal/kiosk/static/connection.js`、`godot/connection.gd` |
| 時刻と日付の形 | 時刻は24時間制の`18:20`、日付は`2026年12月7日（月）`で、どちらも日本時間（`Asia/Tokyo`）である。下端の小さな行に、最後に受けたバックエンドの時刻と候補の名前を出す。Aは`backend 18:20:15 Chrome`、Bは`backend 18:20:15 Godot`である。名前は各候補の定数1つの決まった文字で、Aはブラウザを調べない。最初の`time`を受けるまで、行は空のままである。名前は、Maintainerが表示の上で2つの候補を見分けるためのもので、画面の技術が決まったら外す | `internal/kiosk/static/clock.js`、`internal/kiosk/static/connection.js`の`candidateName`、`godot/clock.gd`、`godot/connection.gd`の`CANDIDATE_NAME` |
| 接続が切れたときの表示 | WebSocketが開いていない間、上端の帯に`接続が切れています`を出す。時計は進み続ける。2秒ごとに接続し直す。開いたWebSocketで5秒メッセージが来ないときも帯を出し、次のメッセージで消す（Bはメッセージの代わりに種類を問わないパケットで数える）。黙っている間もWebSocketは開いたままで、接続し直さない。経過時間は単調な時計で測る。Aは`performance.now()`で1秒ごとに、Bは`Time.get_ticks_msec()`で毎フレーム測る。この規則は、`docker pause`のようにTCPの接続が残ったままバックエンドが止まったときにも帯を出すためである。ただしBは、`--backend`の値を`connect_to_url`がすぐ断るとき（`ws://`か`wss://`で始まらないなど）、エラーを1度出し、帯を出したまま接続し直さない（`godot/main.gd`） | `internal/kiosk/static/connection.js`、`godot/connection.gd` |
| フォントとライセンス | Noto Sans JP Regular（4,533,028バイト）を、SIL Open Font License 1.1の文と一緒に置く。2つのファイルは同じ内容で、リポジトリに2つ入っている（`shasum`で同じ値） | [notofonts/noto-cjk](https://github.com/notofonts/noto-cjk)、[Sans/LICENSE](https://github.com/notofonts/noto-cjk/blob/main/Sans/LICENSE) |
| 見た目 | 黒の背景に白の文字で、中央にそろえる。時刻は400 px、日付は96 px | `internal/kiosk/static/clock.css`、`godot/main.tscn` |
| ポインタ | 画面はポインタを隠して始まる。ポインタが動くとすぐに出し、最後に動いてから3秒（定数で、設定ではない）で隠す。Aの規則: テンプレートが`<html>`にクラス`pointer-hidden`を付け、`clock.css`がこのクラスの要素に`cursor: none`を与える。`pointermove`でクラスを外し、最後の`pointermove`から3000ミリ秒でクラスを付け直す。Bの規則: `main.gd`が`_ready`で`Input.mouse_mode`を`MOUSE_MODE_HIDDEN`にする。`_input`で`InputEventMouseMotion`を受けたら`MOUSE_MODE_VISIBLE`にし、最後の動きから3000ミリ秒（`pointer.gd`の`IDLE_SECONDS`）で`MOUSE_MODE_HIDDEN`に戻す。違い: 1. 隠し方は、AはCSSの`cursor: none`で、Bはウィンドウのマウスモードである。2. 動きの印は、Aは`pointermove`で、Bは`InputEventMouseMotion`（マウスかペン）で、相対の動き（`relative`）がゼロのものは数えない。3. 隠す時は、Aは`setTimeout`で決め、Bは毎フレーム`Time.get_ticks_msec()`で測る。そのためBは3000ミリ秒から1フレーム以内に隠す。4. 試験は、Aは偽の`<html>`のクラスを見る。Bのヘッドレスの表示サーバはマウスモードを持たないので、Bの試験はシーンが`Input`に与えたモード`pointer_mode`を見る | `internal/kiosk/static/pointer.js`、`godot/pointer.gd`、`godot/main.gd` |
| 試験のコマンド | 候補ごとに1つで、引数も秘密の値も要らない。Aは`scripts/test-kiosk.sh`、Bは`scripts/test-godot.sh`である。どちらも、試験の失敗、読み込めないスクリプト、試験が1つもないとき、道具がないときに終了コード1で終わる | `README.md`の「Run the tests of the screen」 |

## 表現の試作の場面

![表現の試作の部品と、比べるページの場面の節](trial-media.svg)

図の元ファイル: [trial-media.puml](trial-media.puml)

図の流れのとおり、2つの候補は同じ間取りと絵から同じ場面を描き、このページの場面の節がその写真と動画を並べる。作りやすさとCPUとメモリの数字は、[作りやすさ](#作りやすさ)と[CPUとメモリ](#cpuとメモリ)にある。ホームサーバで測る行は、[ホームサーバで確かめること](#ホームサーバで確かめること)の表の最後の4行である。

場面は、[表現の試作に描く間取り](floor-plan.md)の住まいを右下から見下ろした絵である。照明の品は、トイレの`toilet_light`と洗面所の`powder_room_light`の2つで、クリックで点けたり消したりする。比べるのは、照明の光と、焦点の面から離れたもののぼかしである。開き方と描き方は、候補ごとのREADMEにある。

場面の明るさは、住まいの照明だけで出す。住まいの照明は、照明の品2つと、ほかの照明（`scene.json`の`fixed_lights`）である。2つの候補はどちらも`fixed_lights`を読み、それぞれの照明を普段の状態（`on`）で描く。どの照明も届かないところは暗い。Bには弱い環境光（`room.gd`の`AMBIENT_ENERGY`が0.15）もあり、どちらの候補でも照明のない部屋は暗いが黒ではない。照明の場所と普段の状態は、[表現の試作に描く間取り](floor-plan.md)の「照明」にある。

| 候補 | 開くコマンド（リポジトリのルートで） | 説明 |
|---|---|---|
| A: ブラウザのページ | `go run ./cmd/screen-trial`が出すURLをChromeで開く | `screen-trial/browser/README.md` |
| B: Godotのアプリ | `godot --headless --path screen-trial/godot --import`のあと`godot --path screen-trial/godot` | `screen-trial/godot/README.md` |

2つの候補で同じもの:

| 項目 | 内容 | 出どころ |
|---|---|---|
| 間取りとカメラ | 部屋、壁、ドア、窓、家具、犬、照明の品2つの形と位置、カメラの向きと焦点 | `screen-trial/art/scene.json` |
| ほかの照明 | 照明の品でない住まいの照明の形、位置、色、明るさ、普段の状態。クリックでも2つのオプションでも変わらない | `scene.json`の`fixed_lights` |
| 絵 | 仮のピクセルアートの絵 | `screen-trial/art/textures/*.png` |
| フェード | 消えた状態と点いた状態の間を、`fade_ms`（600ミリ秒）で移る | `scene.json`の`fade_ms` |
| 2つのオプション | 2つの照明を点けて始める（Aは`?lights=on`、Bは`--lights=on`）。2つの照明を一緒に一定の間隔で点けたり消したりする（Aは`?toggle-every=<ms>`、Bは`--toggle-every=<ms>`） | 候補ごとのREADME |

### 写真

写真はどれも1600×2560である。照明の作り直し（[#133](https://github.com/cloveclovedev/airship/issues/133)）のあとの照明で撮った。照明の品が消えている写真では、トイレと洗面所が暗く、照明のないバルコニーも暗い。ほかの部屋は普段点いている照明で明るい。Bの写真には、照明が作る影がある。Aは影を描かず、それぞれの照明の光をその部屋だけに届ける。

| 候補 | 照明が消えている | 照明が点いている |
|---|---|---|
| A: ブラウザのページ | ![候補Aの場面、照明が消えている](screenshots/scene-browser-off.png) | ![候補Aの場面、照明が点いている](screenshots/scene-browser-on.png) |
| B: Godotのアプリ | ![候補Bの場面、照明が消えている](screenshots/scene-godot-off.png) | ![候補Bの場面、照明が点いている](screenshots/scene-godot-on.png) |

### 動画

動画は、ループするアニメーションPNG（APNG）で、大きさは400×640である。1つの動画は、照明が2つとも消えた状態（1秒）、点くフェード、点いた状態（1秒）、消えるフェードの順に進む。どちらのフェードも、100ミリ秒ごとの6コマ（600ミリ秒）である。

| 候補 | 照明が点いて消える |
|---|---|
| A: ブラウザのページ | ![候補Aの場面で、照明が点いて消える動画](videos/scene-browser-fade.png) |
| B: Godotのアプリ | ![候補Bの場面で、照明が点いて消える動画](videos/scene-godot-fade.png) |

### 撮ったコマンド

写真と動画は、どれも日付が2026-12-11（Asia/Tokyo）、コミットが`d8f5686`である。開発機と道具は「測った環境」の表と同じである。下のコマンドは、リポジトリのルートで、`sh`か`bash`で動かす。動かす前に、下の`apng.py`を`/tmp/apng.py`に保存し、別の端末で`go run ./cmd/screen-trial -addr 127.0.0.1:18095`を動かしておく。

```sh
CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
OUT=docs/ja/designs/screen-trial
mkdir -p /tmp/scene-a/small /tmp/scene-b/off /tmp/scene-b/on /tmp/scene-b/fade/small
# Aの写真
"$CHROME" --headless --screenshot="$OUT/screenshots/scene-browser-off.png" --window-size=1600,2560 --virtual-time-budget=3000 http://127.0.0.1:18095/browser/
"$CHROME" --headless --screenshot="$OUT/screenshots/scene-browser-on.png" --window-size=1600,2560 --virtual-time-budget=3000 "http://127.0.0.1:18095/browser/?lights=on"
# Bの写真: f00000009.pngを使う
godot --headless --path screen-trial/godot --import
godot --path screen-trial/godot --write-movie /tmp/scene-b/off/f.png --quit-after 10
godot --path screen-trial/godot --write-movie /tmp/scene-b/on/f.png --quit-after 10 -- --lights=on
cp /tmp/scene-b/off/f00000009.png "$OUT/screenshots/scene-godot-off.png"
cp /tmp/scene-b/on/f00000009.png "$OUT/screenshots/scene-godot-on.png"
# Aの動画のコマ: 2000ミリ秒ごとに点けたり消したりし、仮想の時間の長さを変えて1枚ずつ撮り、400×640に縮める
A="1900 2100 2200 2300 2400 2500 2600 3000 4100 4200 4300 4400 4500 4600"
for b in $A; do
  "$CHROME" --headless --screenshot=/tmp/scene-a/b$b.png --window-size=1600,2560 --virtual-time-budget=$b "http://127.0.0.1:18095/browser/?toggle-every=2000"
  sips -Z 640 /tmp/scene-a/b$b.png --out /tmp/scene-a/small/b$b.png
done
# Bの動画のコマ: 10コマ毎秒で50コマを書き、使うコマを400×640に縮める
godot --path screen-trial/godot --write-movie /tmp/scene-b/fade/f.png --fixed-fps 10 --quit-after 50 -- --toggle-every=2000
B="19 20 21 22 23 24 25 26 40 41 42 43 44 45"
for n in $B; do
  sips -Z 640 /tmp/scene-b/fade/f000000$n.png --out /tmp/scene-b/fade/small/f000000$n.png
done
# 下のapng.pyを/tmp/apng.pyに保存して、コマをつなぐ
S=/tmp/scene-a/small
python3 /tmp/apng.py "$OUT/videos/scene-browser-fade.png" $S/b1900.png:1000 $S/b2100.png:100 $S/b2200.png:100 $S/b2300.png:100 $S/b2400.png:100 $S/b2500.png:100 $S/b2600.png:100 $S/b3000.png:1000 $S/b4100.png:100 $S/b4200.png:100 $S/b4300.png:100 $S/b4400.png:100 $S/b4500.png:100 $S/b4600.png:100
S=/tmp/scene-b/fade/small
python3 /tmp/apng.py "$OUT/videos/scene-godot-fade.png" $S/f00000019.png:1000 $S/f00000020.png:100 $S/f00000021.png:100 $S/f00000022.png:100 $S/f00000023.png:100 $S/f00000024.png:100 $S/f00000025.png:100 $S/f00000026.png:1000 $S/f00000040.png:100 $S/f00000041.png:100 $S/f00000042.png:100 $S/f00000043.png:100 $S/f00000044.png:100 $S/f00000045.png:100
```

確かめた公式の文書:

| オプション | 文書 | 書いてあること |
|---|---|---|
| Godotの`--write-movie`、`--fixed-fps`、`--quit-after` | [Command line tutorial](https://docs.godotengine.org/en/stable/tutorials/editor/command_line_tutorial.html)、[Creating movies](https://docs.godotengine.org/en/stable/tutorials/animation/creating_movies.html) | Movie Makerモードは実時間に合わせずに書く。`--fixed-fps`は動画のコマ毎秒を変える。出力が`f.png`なら、コマごとに`f00000000.png`、`f00000001.png`と番号を付けて書く |
| Chromeの`--virtual-time-budget` | Chromiumのソースの[`headless_command_switches.cc`](https://chromium.googlesource.com/chromium/src/+/main/components/headless/command_handler/headless_command_switches.cc) | 仮想のミリ秒の数だけ待ってから、ページができたとみなす。ネットワークの取得の間は、仮想の時間は進まない。[Chrome Headlessの文書](https://developer.chrome.com/docs/chromium/headless)には、このオプションの説明がない |

コマの読み方:

- コマは、ファイルの名前で呼ぶ。Bのファイルの番号は0から数える。
- Aの点くフェードは`b2100`から`b2600`、消えるフェードは`b4100`から`b4600`である。Bの点くフェードは`f00000020`から`f00000025`、消えるフェードは`f00000040`から`f00000045`である。どれも6コマである。
- 仮想の時間を決めたChromeは、しばしばフェードの前の状態のコマを撮る。2026-12-11（Asia/Tokyo）に上の`for`を1回動かすと、14枚のうち9枚がそうなった。コマを撮るたびに見て、合わないコマは同じコマンドで撮り直した。そのため、動画のAのコマは、何回かの実行から選んだものである。
- Bは、フレームの時間の和で照明を進める。そのため、10コマ毎秒のMovie Makerモードでも、フェードの長さは600ミリ秒のままである。
- 開発機には`ffmpeg`がない。そのため、PNGのコマをPythonの標準ライブラリだけでAPNGにつないだ。`apng.py`は、最初のコマの色の情報（`sRGB`、`gAMA`、`cHRM`など）を動画に写す。

<details><summary>apng.py</summary>

```python
# Usage: python3 apng.py <out.png> <frame.png>:<delay_ms> ...
# Joins PNG frames of one size and format into one animated PNG that loops.
# The color chunks of the first frame go to the output; other ancillary chunks do not.
import sys, struct, zlib
COLOR = (b'PLTE', b'tRNS', b'sRGB', b'gAMA', b'cHRM', b'iCCP')
def chunks(path):
    d = open(path, 'rb').read(); pos = 8
    while pos < len(d):
        n, t = struct.unpack('>I4s', d[pos:pos + 8]); yield t, d[pos + 8:pos + 8 + n]; pos += 12 + n
def chunk(t, body):
    return struct.pack('>I', len(body)) + t + body + struct.pack('>I', zlib.crc32(t + body))
if len(sys.argv) < 3: sys.exit('usage: apng.py <out.png> <frame.png>:<delay_ms> ...')
out, frames = sys.argv[1], [a.rsplit(':', 1) for a in sys.argv[2:]]
ihdr = None; color = b''; seq = 0; body = b''
for i, (path, ms) in enumerate(frames):
    if not ms.isdigit() or not 0 < int(ms) <= 65535: sys.exit('delay must be 1 to 65535 ms: ' + path)
    cs = list(chunks(path)); h = dict(cs)[b'IHDR']
    if ihdr is None:
        ihdr = h; color = b''.join(chunk(t, data) for t, data in cs if t in COLOR)
    if h != ihdr: sys.exit('frame differs in size or format: ' + path)
    w, hh = struct.unpack('>II', h[:8])
    body += chunk(b'fcTL', struct.pack('>IIIIIHHBB', seq, w, hh, 0, 0, int(ms), 1000, 0, 0)); seq += 1
    for t, data in cs:
        if t != b'IDAT': continue
        if i == 0: body += chunk(b'IDAT', data)
        else: body += chunk(b'fdAT', struct.pack('>I', seq) + data); seq += 1
open(out, 'wb').write(b'\x89PNG\r\n\x1a\n' + chunk(b'IHDR', ihdr) + chunk(b'acTL', struct.pack('>II', len(frames), 0)) + color + body + chunk(b'IEND', b''))
```

</details>

### 作りやすさ

この表と下の内訳は、古い照明（[#133](https://github.com/cloveclovedev/airship/issues/133)の手直しの前）の数字で、コミット`5bfe47e`で、リポジトリのルートで数えた。Aは`screen-trial/browser`と`cmd/screen-trial`、Bは`screen-trial/godot`である。2つの候補が使う絵と型は、共通の行に分けた。

| 部分（古い照明） | ファイル | コード | 試験 | ほか | 合計 |
|---|---|---|---|---|---|
| A: ブラウザのページ | 12 | 1627行 | 551行 | `README.md` 115行 | 2293行 |
| B: Godotのアプリ | 8 | 876行 | 345行 | `README.md` 133行、`.gitignore` 2行 | 1356行 |
| 共通: `screen-trial/art`、`internal/screentrial`、`cmd/screen-trial-art` | 8 | 903行 | 762行 | `README.md` 116行、`scene.json` 80行、`projection-cases.json` 12行 | 1873行 |

```sh
wc -l $(git ls-files -- screen-trial/browser cmd/screen-trial)
wc -l $(git ls-files -- screen-trial/godot ':!*.uid')
wc -l $(git ls-files -- screen-trial/art internal/screentrial cmd/screen-trial-art ':!*.png')
```

内訳:

- A: コードは`draw.js` 849、`scene.js` 239、`light.js` 230、`main.js` 85、`blur.js` 60、`index.html` 37、`cmd/screen-trial/main.go` 127。試験は`light.test.mjs` 242、`scene.test.mjs` 104、`blur.test.mjs` 88、`cmd/screen-trial/main_test.go` 117。
- B: コードは`room.gd` 392、`light.gd` 350、`main.gd` 100、`project.godot` 28、`main.tscn` 6。試験は`tests/run_tests.gd` 345。
- 共通: コードは`cmd/screen-trial-art/art.go` 463、`cmd/screen-trial-art/main.go` 159、`internal/screentrial/domain.go` 281。試験は`internal/screentrial/domain_test.go` 558、`cmd/screen-trial-art/main_test.go` 204。`projection-cases.json`は、両方の候補の試験が読む点とその画素である。
- 数えないもの: Bの`.uid`ファイル（4つ）と、共通の絵のPNG（26ファイル）。

古い照明までの各Pull Requestの「Effort notes」の要点は次のとおりである。時間は、エージェントが自分で書いた目安である。

| Pull Request | 候補 | 要点 |
|---|---|---|
| [#126](https://github.com/cloveclovedev/airship/pull/126)（場面を描く） | A | 1回の実行で約20分、レビューの1回目で約10分。難しかったのは描く順番である。アフィン行列で、テクスチャはコードを足さずに合った |
| [#128](https://github.com/cloveclovedev/airship/pull/128)（照明） | A | 約35分、レビューの1回目で約20分。難しかったのは、部屋のマスクと面ごとの光である。フェードは、1つの照明の1フレームに`drawImage`を3回使う |
| [#130](https://github.com/cloveclovedev/airship/pull/130)（ぼかし） | A | 時間の記録はない。Canvas 2Dには深度バッファがなく、`blur()`は描く操作ごとに1つの半径だけをとる。そのため、各部分を2回描き、大きな面を0.5 pxごとの帯に切る。2枚目のcanvasの`lighter`が、帯の継ぎ目を隠す。543行を足し、70行を消した。HTML Standardの表では、Canvasの`filter`はChrome 52以降にあり、Safariにない |
| [#127](https://github.com/cloveclovedev/airship/pull/127)（場面を描く） | B | 約15分、レビューの1回目で約10分。3Dの深度バッファが壁と箱を並べるので、描く順番のコードは要らなかった。計算はカメラだけで、箱の面ごとにUV（テクスチャの座標）の規則が要った |
| [#129](https://github.com/cloveclovedev/airship/pull/129)（照明） | B | 約20分、レビューの1回目で約25分、2回目で約10分。光、光の輪、発光はGodotにある。難しかったのは、どのノードがどの部屋に属するかである |
| [#131](https://github.com/cloveclovedev/airship/pull/131)（ぼかし） | B | 約15分、レビューの1回目で約10分。被写界深度はGodotにある（`CameraAttributesPractical`の`dof_blur_*`。Forward+とMobileだけ）。`room.gd`に32行を足した |

#### 新しい照明の手直し

[#133](https://github.com/cloveclovedev/airship/issues/133)は、場面の明るさを住まいの照明だけで出すように手直しした。下の表は、手直しのあとのコミット`29c8bd9`で、上の3つの`wc -l`で数えた。部分の分け方も上と同じである。「#133で変えた行」は、#133のPull Requestがその部分で足した行の和と、消した行の和である。

| 部分（新しい照明） | ファイル | コード | 試験 | ほか | 合計 | #133で変えた行 |
|---|---|---|---|---|---|---|
| A: ブラウザのページ | 12 | 1946行 | 720行 | `README.md` 135行 | 2801行 | 635行を足し、127行を消した |
| B: Godotのアプリ | 8 | 925行 | 582行 | `README.md` 169行、`.gitignore` 2行 | 1678行 | 572行を足し、250行を消した |
| 共通 | 8 | 964行 | 899行 | `README.md` 129行、`scene.json` 91行、`projection-cases.json` 12行 | 2095行 | 260行を足し、38行を消した |

「#133で変えた行」のコマンドは次のとおりである。`5bfe47e..29c8bd9`のうち、この3つの部分を変えたのは#133のPull Requestだけである。

```sh
git log --numstat --format= 5bfe47e..29c8bd9 -- screen-trial/browser cmd/screen-trial | awk '{a += $1; d += $2} END {print a, d}'
git log --numstat --format= 5bfe47e..29c8bd9 -- screen-trial/godot | awk '{a += $1; d += $2} END {print a, d}'
git log --numstat --format= 5bfe47e..29c8bd9 -- screen-trial/art internal/screentrial cmd/screen-trial-art ':!*.png' | awk '{a += $1; d += $2} END {print a, d}'
```

内訳:

- A: コードは`draw.js` 1051、`light.js` 341、`scene.js` 239、`main.js` 91、`blur.js` 60、`index.html` 37、`cmd/screen-trial/main.go` 127。試験は`light.test.mjs` 411、`scene.test.mjs` 104、`blur.test.mjs` 88、`cmd/screen-trial/main_test.go` 117。
- B: コードは`room.gd` 414、`light.gd` 375、`main.gd` 102、`project.godot` 28、`main.tscn` 6。試験は`tests/run_tests.gd` 582。
- 共通: コードは`cmd/screen-trial-art/art.go` 463、`cmd/screen-trial-art/main.go` 162、`internal/screentrial/domain.go` 339。試験は`internal/screentrial/domain_test.go` 695、`cmd/screen-trial-art/main_test.go` 204。
- Pull Requestごとの変えた行（`git show --shortstat --format= <コミット> -- <部分のパス>`）:
  - A: [#147](https://github.com/cloveclovedev/airship/pull/147)（`c89e6a1`）は139行を足し、32行を消した。[#149](https://github.com/cloveclovedev/airship/pull/149)（`0bbf074`）は496行を足し、95行を消した。
  - B: [#148](https://github.com/cloveclovedev/airship/pull/148)（`edc5d0e`）は315行を足し、196行を消した。[#150](https://github.com/cloveclovedev/airship/pull/150)（`d8f5686`）は257行を足し、54行を消した。
  - 共通: [#144](https://github.com/cloveclovedev/airship/pull/144)（`f89e8d5`、照明の一覧を`scene.json`に足す）は256行を足し、34行を消した。#147、#148、#149、#150は、`screen-trial/art/README.md`を1行ずつ変えた。
- 数えないもの: 上と同じく、Bの`.uid`ファイル（4つ）と、共通の絵のPNG（26ファイル）。

#133で候補を変えた各Pull Requestの「Effort notes」の要点は次のとおりである。時間は、エージェントが自分で書いた目安である。

| Pull Request | 候補 | 要点 |
|---|---|---|
| [#147](https://github.com/cloveclovedev/airship/pull/147)（照明の品2つだけで照らす） | A | 約35分。場面全体に暗い層を1枚かぶせ、点いた照明がその部屋だけを明るくする。部屋のマスクで、光をその部屋に留める。1フレームに全画面の`fillRect`が1回増える |
| [#149](https://github.com/cloveclovedev/airship/pull/149)（住まいのほかの照明を足す） | A | 最初の版で約30分、レビューの1回目で約25分。Canvas 2Dの新しいメンバーは使っていない。起動のときに、部屋のマスク4つ、層の組7つ、照明の絵の層を足した。1フレームでは、照明の絵の層の2回の複写が増える |
| [#148](https://github.com/cloveclovedev/airship/pull/148)（照明の品2つを影つきで照らす） | B | 時間の記録はない。光と影は、Godotの`Light3D`（`shadow_enabled`など）と`OmniLight3D`にある。`shadow_bias`を既定の0.1（[Light3D](https://docs.godotengine.org/en/4.7/classes/class_light3d.html)）から0.2にした。0.1では、洗濯機の上に縞が出た。法線のバイアスとフィルタは既定のままである |
| [#150](https://github.com/cloveclovedev/airship/pull/150)（住まいのほかの照明を足す） | B | 時間の記録はない。ディスプレイバーは`SpotLight3D`である。影の調整は、0.2の`shadow_bias`のほかに要らなかった。影のある照明11個が、既定の影のアトラス（4096、影88個まで。[3D lights and shadows](https://docs.godotengine.org/en/4.7/tutorials/3d/lights_and_shadows.html)）に入った |

Aができなかったこと（#133はAをCanvas 2Dに留め、WebGLとライブラリを使わない）:

- 影: Aは影を描かない。Canvas 2Dの影は、描いた形ごとにつく。そのぼかしは[`shadowBlur`](https://developer.mozilla.org/en-US/docs/Web/API/CanvasRenderingContext2D/shadowBlur)、ずれは[`shadowOffsetX`](https://developer.mozilla.org/en-US/docs/Web/API/CanvasRenderingContext2D/shadowOffsetX)と`shadowOffsetY`で決まり、光の位置では決まらない。そのため、物が光をさえぎってできる影にはならない（#147、#149）。
- 家具がさえぎる光: Aの光は、壁や家具で止まらない。部屋のマスクが光をその部屋に留めるだけで、部屋の中では光は家具の後ろの家具にも届く（#149）。

Bは、どちらも`Light3D`の影で描く（#148、#150）。

### CPUとメモリ

新しい照明（コミット`29c8bd9`）で測り直した。古い照明（`5bfe47e`）の数字は、この表で置き換えた。2つの候補を同時に動かし、2つの状態で300秒ずつ測った。`scripts/measure-idle.sh`が10秒ごとに30回測った。時計の測定（[何もしていないときのCPUとメモリ](#何もしていないときのcpuとメモリ)）は600秒で60回なので、回数が違う。

- 何もしない: 2つの照明の品は消えたままで、ほかの照明は普段の状態のままである。入力はない。
- フェード: 2つの照明の品が、1000ミリ秒ごとに一緒に点いたり消えたりする（Aは`?toggle-every=1000`、Bは`--`のあとの`--toggle-every=1000`）。フェードは600ミリ秒なので、時間の6割はフェードしている。

| 値（300秒、30回） | A: 何もしない | A: フェード | B: 何もしない | B: フェード |
|---|---|---|---|---|
| CPU（%）の平均 | 0.33 | 1.39 | 68.05 | 70.32 |
| CPU（%）の最大 | 3.90 | 5.20 | 70.10 | 71.60 |
| メモリ（MiB）の平均 | 907.4 | 887.9 | 248.9 | 249.6 |
| メモリ（MiB）の最大 | 959.7 | 900.9 | 249.0 | 249.6 |

Aは、古い照明の測定と違い、ウィンドウのないChrome（`--headless=new`、[Chrome Headless mode](https://developer.chrome.com/docs/chromium/headless)）で測った。Aの描く速さは前の測定より遅かった。プロセスの組も変わったので、AのCPUとメモリは、どちらも前の数字とそのまま比べられない。わけは下の「Aが描いていたことの確かめ方」にある。

| 項目 | 値 |
|---|---|
| 日付 | 2026-12-10。何もしないは18:12:20Z（UTC）から300秒、フェードは18:18:12Z（UTC）から300秒 |
| コミット | `29c8bd9` |
| 機械 | 開発機（Mac18,5、Apple M6、12コア、メモリ32 GB）。ホームサーバではない |
| OS | macOS 27.0.1（26A434） |
| 版 | Google Chrome 158.0.8127.108、Godot 4.7.2（`4.7.2.stable.official.ed1daf0bf`）、Go 1.27.4、Node.js 26.14.0 |

使ったコマンドは次のとおりである。どれもリポジトリのルートで動かした。古い照明の測定との違いは、Chromeの`--app=`が`--headless=new`になったことと、`--user-data-dir`の場所だけである。

```sh
CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
FLAGS="--window-size=1600,2560 --disable-backgrounding-occluded-windows --disable-renderer-backgrounding --no-first-run --no-default-browser-check"
go run ./cmd/screen-trial -addr 127.0.0.1:18096
godot --headless --path screen-trial/godot --import
# 何もしない
"$CHROME" --headless=new http://127.0.0.1:18096/browser/ --user-data-dir=/tmp/airship-141/chrome-idle3 --remote-debugging-port=19225 $FLAGS
godot --path screen-trial/godot --resolution 1600x2560 --print-fps
scripts/measure-idle.sh /tmp/airship-141/chrome-idle3 300
scripts/measure-idle.sh "godot --path screen-trial/godot" 300
# フェード: 上の2つの画面を閉じてから動かす
"$CHROME" --headless=new "http://127.0.0.1:18096/browser/?toggle-every=1000" --user-data-dir=/tmp/airship-141/chrome-fade --remote-debugging-port=19226 $FLAGS
godot --path screen-trial/godot --resolution 1600x2560 --print-fps -- --toggle-every=1000
scripts/measure-idle.sh /tmp/airship-141/chrome-fade 300
scripts/measure-idle.sh "godot --path screen-trial/godot" 300
```

Aが描いていたことの確かめ方:

- 測った開発機の画面はロックされていた（`ioreg -n Root -d1`の`CGSSessionScreenIsLocked`が`Yes`）。
- 古い照明の測定のコマンド（`--app=`）では、今回Chromeはページを開かなかった。DevToolsの`/json/list`にページがなく、描画のプロセスもなかった。新しい`--user-data-dir`でも同じだった。DevToolsの`/json/new`で開いたページは`hidden`で、`requestAnimationFrame`は3秒で0回だった。`main.js`は`requestAnimationFrame`でだけ描くので、このページは描かない。
- `--headless=new`のChromeでは、ページは`visible`だった。2つのフラグ（`--disable-backgrounding-occluded-windows`と`--disable-renderer-backgrounding`）は、古い照明の測定と同じく付けた。どちらも[`content_switches.cc`](https://chromium.googlesource.com/chromium/src/+/main/content/public/common/content_switches.cc)にあるChromiumのフラグである。
- 各測定の前と後に、Chrome DevTools Protocolの`Runtime.evaluate`で3秒数えた。`requestAnimationFrame`は、何もしないの前に41回と42回、後に33回、フェードの前に38回、後に21回だった（約7から14回毎秒）。古い照明の測定は約59回毎秒だった。フェードの測定の後、ページの`drawImage`は3秒で176回だった（古い照明の測定では808回）。数えたスクリプトは下にある。

<details><summary>数えたスクリプト（Node.js）</summary>

```js
// Usage: node cdp-check.mjs <port>
// Prints document.visibilityState and the count of requestAnimationFrame callbacks in 3 seconds.
// For the count of drawImage, the expression wraps CanvasRenderingContext2D.prototype.drawImage for 3 seconds instead:
//   new Promise((r) => { const p = CanvasRenderingContext2D.prototype; const orig = p.drawImage; let n = 0;
//     p.drawImage = function (...a) { n++; return orig.apply(this, a); };
//     setTimeout(() => { p.drawImage = orig; r(JSON.stringify({visibility: document.visibilityState, drawImageIn3s: n})); }, 3000); })
const port = process.argv[2];
const list = await (await fetch(`http://127.0.0.1:${port}/json`)).json();
const page = list.find((t) => t.type === "page");
const ws = new WebSocket(page.webSocketDebuggerUrl);
await new Promise((r) => ws.addEventListener("open", r));
const expr = `new Promise((r) => { let n = 0; const t = performance.now();
  const f = () => { n++; if (performance.now() - t < 3000) requestAnimationFrame(f); else r(JSON.stringify({visibility: document.visibilityState, rafIn3s: n})); };
  requestAnimationFrame(f); setTimeout(() => r(JSON.stringify({visibility: document.visibilityState, rafIn3s: n, timeout: true})), 5000); })`;
ws.send(JSON.stringify({ id: 1, method: "Runtime.evaluate", params: { expression: expr, awaitPromise: true, returnByValue: true } }));
ws.addEventListener("message", (ev) => {
  const m = JSON.parse(ev.data);
  if (m.id === 1) { console.log(m.result.result.value); ws.close(); process.exit(0); }
});
```

</details>

数字の読み方:

- CPUとメモリの意味は、時計の節の「数字の読み方」と同じである。100%がCPUの1コアにあたる。
- 測定は、どちらの状態でも起動の約20秒後に始めた。
- 測定の間、開発機ではほかのプロセスも動いていた。ロードアベレージ（1分）は、何もしないの前に4.70、後に3.58、フェードの前に4.05、後に2.82だった。
- ウィンドウの大きさは1600×2560を求めた（Chromeは`--window-size`、Godotは`--resolution`）。開発機のディスプレイは1920×1080で、上のとおり画面はロックされていた。実際のウィンドウの大きさは確かめていない。Godotの`--resolution`と`--print-fps`は、[Command line tutorial](https://docs.godotengine.org/en/stable/tutorials/editor/command_line_tutorial.html)と`godot --help`にある。
- Aの`requestAnimationFrame`は、約7から14回毎秒だった。古い照明の測定（約59回毎秒）より少ないわけは分かっていない。この実行では、新しい照明と`--headless=new`が同時に変わったので、どちらのせいかを分けられない。Aは毎秒の描く回数が少ないので、毎秒60回描くときよりCPUが低く出ていることがある。
- Bは、照明が動かないときもCPUを約68%使った。`--print-fps`の値は、測定の間、何もしないで1620から1688、フェードで1417から1487フレーム毎秒だった。古い照明の測定では、1985から2250フレーム毎秒だった。画面の更新に合わせる上限が効いておらず、Bはできるだけ速く描き続けた。画面につながったホームサーバでは、値が違うことがある。
- 場面のプロジェクトは`application/run/low_processor_mode`を設定していない。時計のプロジェクト（`godot/project.godot`）は`true`にしている。[ProjectSettings](https://docs.godotengine.org/en/4.7/classes/class_projectsettings.html#class-projectsettings-property-application-run-low-processor-mode)によると、`true`のとき、エンジンは要るときだけ画面を描き直す。

## ホームサーバで確かめること

次の観点は、開発機では確かめられない。最初のデプロイ（[#30](https://github.com/cloveclovedev/airship/issues/30)）のあと、Maintainerがホームサーバで確かめ、AとBの結果のセルに書く。Bの列は、2026-12-11にホームサーバで確かめた結果を持つ（[ホームサーバでの結果](#ホームサーバでの結果)）。Aの列は空のままである。Aのコードは[#155](https://github.com/cloveclovedev/airship/issues/155)で消した。最初の4行は[技術要素](../../requirements/technology.md)の「比べる観点」、次の5行は各要件の`demo`の検証である。最後の4行は、表現の試作の場面の[CPUとメモリ](#cpuとメモリ)を、ホームサーバで同じように測る行である。

| 確かめること | すること | A: kioskブラウザ | B: Godotのネイティブアプリ |
|---|---|---|---|
| 配り方 | Aは、バックエンドのイメージに入ったページをkioskで開く。Bは、`scripts/export-godot.sh`が書き出した1つの実行ファイルを入れる。新しい版に入れ替える手順を書く |  | デプロイの成果物`deploy`の`airship-screen`を、home-infraが`/opt/airship/airship-screen`に置く（home-infra#273、2026-12-11） |
| 自動起動と再起動 | ホームサーバを再起動し、手で何もせずに画面が出るかを見る。画面のプロセスを止め、起動し直すかを見る |  | プロセスを3回止め（kill）、3回とも1.2秒で起動し直し、1.4秒でバックエンドにつながった。kioskのスクリプトが、アプリの終了から1秒後に動かし直す。gdmを動かし直したときも、手で何もせずに時計が出た。ホームサーバの再起動は、まだ確かめていない（home-infra#247で確かめる） |
| GPUと画面 | 画面のプロセスがホームサーバのGPUで描くかを確かめる。BはVulkanで動くかも確かめる（描画方式はForward+）。画面がWaylandとXのどちらで動くかを書き、ちらつきや描き残しがないかを見る |  | Vulkan 1.4.335、Forward+で、AMD Radeon 780M（RADV PHOENIX）を使った。llvmpipeやlavapipeには落ちていない。`--display-driver wayland`でWaylandで動き、kioskのセッションにXwaylandはなかった。場面のフェードで、ちらつき、描き残し、カクつきはなかった。起動時に、XDG decoration managerとxdg-toplevel-iconの警告が出たが、表示は変わらなかった |
| 長く動かしたとき | 何日も動かし続け、メモリ、CPU、GPUの使い方と消費電力を見る。CPUとメモリは`scripts/measure-idle.sh <パターン> 600`で測る。パターンは、Aはkioskのブラウザの`--user-data-dir`のディレクトリ、Bは書き出した実行ファイルのパスである。スクリプトは平均と最大だけを出すので、決まった時刻（起動の直後と、そのあと1日ごと）に測り、平均を比べてメモリが増え続けないかを見る。時計が遅れないかも見る。GPUの使い方と消費電力は、測る道具と一緒に書く |  | 10分だけ測った（何日もは測っていない）。デプロイ済みの時計（`airship-screen`）を起動の30秒後から600秒測り、CPUは平均3.62%（最大4.50%）、メモリは276.5 MiBのまま増えなかった。GPUの使用率は0%、SoCの消費電力（PPT）は平均8.84 W |
| `AIR-DISPLAY-001`（縦置きの1600×2560）の`demo` | ホームサーバの起動のしかたで、モバイルディスプレイに出す。1600×2560の端が切れず、スクロールバーとウィンドウの枠が出ないかを見る |  | できた。端が切れず、ウィンドウの枠とスクロールバーは出ない |
| `AIR-DISPLAY-002`（時計）の`demo` | モバイルディスプレイに出し、分が変わるのに合わせて表示が変わるかを見る |  | できた。分が変わるのに合わせて表示が変わった |
| `AIR-DISPLAY-003`（止まったと分かる）の`demo` | 2つのやり方で確かめる。1. バックエンドを止めると帯が出て、起動し直すと消えるか。2. `docker pause`でバックエンドを止めると5秒ほどで帯が出て、`docker unpause`で消えるか。Bは、途絶ごとにログが2行かも見る。起動のたびにも2行（`unreachable (closed)`と`reachable`）が出るので、途絶と数えない |  | できた。1. `docker stop`の直後に帯が出て、`docker start`から0.8秒で消えた。2. `docker pause`から4.4秒で帯が出て、`docker unpause`ですぐ消えた。どちらの途絶もログは2行だった |
| `AIR-DISPLAY-004`（止まったら知らせる）の`demo` | 画面を止め、Discordに知らせが届くかを見る。ping keyは、このページに書かない |  | まだ確かめていない。ホームサーバのping keyのファイルが空で、バックエンドはHealthchecks.ioに知らせていない。[#167](https://github.com/cloveclovedev/airship/pull/167)がこの要件を廃止し、[#168](https://github.com/cloveclovedev/airship/issues/168)が`hello`と`alive`のメッセージを消したので、この行は確かめない |
| `AIR-DISPLAY-005`（動かしていないポインタを隠す）の`demo` | 2つのやり方で確かめる。1. モバイルディスプレイに出し、数秒でポインタが消えるかを見る。トラックボールかマウスを動かすと、すぐにポインタが出るかを見る。2. トラックボールもマウスもつながっていないまま画面を起動し、ポインタが出ないかを見る |  | 2だけ確かめた。機器がつながっていないまま起動し直し、ポインタは出なかった（再起動ではなく、gdmの動かし直しとkillのあと）。1は、トラックボールかマウスをつないだときに確かめる |
| 場面のCPU、何もしない | 2つの照明の品は消えたままで、ほかの照明は普段の状態のままである。入力はない。2つの候補を同時に、それぞれ1600×2560で動かし、`scripts/measure-idle.sh <パターン> 300`で測る。パターンは、AはChromeの`--user-data-dir`のディレクトリ、Bは`godot --path screen-trial/godot`である。コマンドの全体（Aのサーバ、Bの`--import`を含む）は、[CPUとメモリ](#cpuとメモリ)のコマンドの「何もしない」と同じである。ただし、Aは`--headless=new <URL>`の代わりに`--app=<URL>`でウィンドウを出し、モバイルディスプレイに描く。CPU（%）の平均と最大を書く |  | 平均8.56%、最大9.50%。FPSは平均59.9（56から61）。GPUの使用率は平均69.5% |
| 場面のメモリ、何もしない | 上と同じ実行で、メモリ（MiB）の平均と最大を書く |  | 平均324.9 MiB、最大324.9 MiB |
| 場面のCPU、フェード | Aは`?toggle-every=1000`、Bは`-- --toggle-every=1000`で、2つの照明の品を1000ミリ秒ごとに点けたり消したりする。ほかの照明は普段の状態のままである。Bのアプリは`--`のあとの引数だけを読む。2つの候補を同時に、それぞれ1600×2560で動かし、`scripts/measure-idle.sh <パターン> 300`で測る。コマンドの全体は、[CPUとメモリ](#cpuとメモリ)のコマンドの「フェード」と同じである。ただし、Aは`--headless=new "<URL>"`の代わりに`"--app=<URL>"`でウィンドウを出し、モバイルディスプレイに描く。CPU（%）の平均と最大を書く |  | 平均10.77%、最大11.50%。FPSは平均59.8（57から61）。GPUの使用率は平均69.5% |
| 場面のメモリ、フェード | 上と同じ実行で、メモリ（MiB）の平均と最大を書く |  | 平均326.9 MiB、最大326.9 MiB |

### ホームサーバでの結果

Bだけを、2026-12-11にUM790 Proで測った。同じ日に、ホームサーバの画面をBに切り替え、上の表のBの列の`demo`も確かめた。実際の画面で2つの候補を見比べたあと、Bが重すぎないかを確かめるためである。Aは測っておらず、上の表のAのセルは空のままである。測ったのはhome-infraの側で、コマンドと値はその報告から写した。

| 項目 | 値 |
|---|---|
| コミット | `bb79a99`（時計は、デプロイ済みの`5014fe7`。`godot/`は`bb79a99`と同じ） |
| OS | Ubuntu 26.04.1 LTS、カーネル7.0.0-38-generic |
| GPU | AMD Radeon 780M（Phoenix1）、Mesa 26.0.8 |
| Godot | 4.7.2（`4.7.2.stable.official.ed1daf0bf`）のLinux版のエディタ。`scripts/export-godot.sh`と同じzipを、同じSHA-256で確かめた |
| 画面 | モバイルディスプレイ（縦置きの1600×2560）。kioskのユーザーのGNOME Kiosk Script Session（Wayland）から起動した |

GPUと消費電力は、amdgpuのドライバのsysfsを1秒ごとに読んだ。消費電力はSoC全体の値で、ホームサーバのほかのサービスの分も含む。そのため、Chromeの時計を出したままの値（60秒）を基準として並べる。

| 値（平均／最大） | 場面、何もしない | 場面、フェード | 時計（`airship-screen`） | 基準: Chromeの時計 |
|---|---|---|---|---|
| GPUの使用率（%） | 69.5 / 70 | 69.5 / 70 | 0.0 / 0 | 0.0 / 0 |
| GPUの温度（℃） | 50.4 / 53.0 | 53.9 / 56.0 | 45.5 / 51.0 | 38.5 / 40.0 |
| SoCの消費電力（W、PPT） | 18.50 / 50.25 | 19.48 / 52.25 | 8.84 / 47.05 | 9.77 / 41.17 |
| CPUの温度（℃、Tctl） | 53.5 / 58.2 | 57.3 / 60.4 | 49.6 / 57.2 | 43.2 / 56.8 |

場面は、何も変わらない間も60 FPSで描き続け、GPUの使用率が約70%のままだった。消費電力は、基準より平均で約9 W多い。時計はGPUの使用率が0%で、消費電力も基準と変わらない。時計の`godot/project.godot`は`application/run/low_processor_mode`を`true`にしているが、場面の`screen-trial/godot/project.godot`はこの設定を持たない。この設定は、画面の何かが変わったときだけフレームを描く（[Creating applications、Performance](https://docs.godotengine.org/en/stable/tutorials/ui/creating_applications.html)）。場面でこの設定を試した数字はまだない。

使ったコマンドは次のとおりである。表の「すること」のコマンドと違い、モバイルディスプレイに出すため、kioskのセッションから絶対パスと`--display-driver wayland --fullscreen`を付けて動かした。そのため、`measure-idle.sh`のパターンも絶対パスにした。どの測定も起動の30秒後に始めた。

```sh
godot --headless --path /opt/airship-trial/src/screen-trial/godot --import
# 場面、何もしない
godot --display-driver wayland --fullscreen --resolution 1600x2560 --print-fps --path /opt/airship-trial/src/screen-trial/godot --
scripts/measure-idle.sh "--path /opt/airship-trial/src/screen-trial/godot" 300
# 場面、フェード
godot --display-driver wayland --fullscreen --resolution 1600x2560 --print-fps --path /opt/airship-trial/src/screen-trial/godot -- --toggle-every=1000
scripts/measure-idle.sh "--path /opt/airship-trial/src/screen-trial/godot" 300
# 時計
/opt/airship/airship-screen --display-driver wayland -- --backend=ws://127.0.0.1:<ポート>/ws
scripts/measure-idle.sh /opt/airship/airship-screen 600
```

時計は、場面より約9時間あとに測った。基準の値は、場面の直前に測った。

#### 長く動かしたとき

時計（`airship-screen`）は、2026-12-11 20:59に起動したまま動かし続け、2026-12-20まで毎日測った。測ったのはhome-infraの側で、値はその報告から写した。1回の測定は`scripts/measure-idle.sh /opt/airship/airship-screen 600`で、10分間に60サンプルを取る。2回目からは毎日12:00に始めた。

| 回 | 開始 | CPU（%、平均／最大） | メモリ（MiB） |
|---|---|---|---|
| 1 | 2026-12-11 21:05 | 3.65 / 4.70 | 280.9 |
| 2 | 2026-12-12 12:00 | 3.51 / 4.70 | 283.4 |
| 3 | 2026-12-13 12:00 | 3.58 / 4.80 | 283.3 |
| 4 | 2026-12-14 12:00 | 3.53 / 4.50 | 283.3 |
| 5 | 2026-12-15 12:00 | 3.55 / 4.00 | 283.3 |
| 6 | 2026-12-16 12:00 | 3.67 / 5.00 | 283.3 |
| 7 | 2026-12-17 12:00 | 3.50 / 5.00 | 283.3 |
| 8 | 2026-12-18 12:00 | 3.63 / 5.00 | 283.3 |
| 9 | 2026-12-19 12:00 | 3.60 / 5.00 | 283.3 |
| 10 | 2026-12-20 12:00 | 3.58 / 5.00 | 117.6 |

- この間、`airship-screen`のプロセスは一度も落ちず、起動し直してもいない。
- CPUは10回とも平均3.5〜3.7%、最大5.0%だった。
- メモリは2026-12-12から2026-12-19まで283.3 MiBのままで、増え続けてはいない。2026-12-20の117.6 MiBは、使われていない部分がスワップなどに追い出されたためである。2026-12-21の時点で、スワップに約61 MiBあった。
- 2回目からの9回は、測定が12:00:00ちょうどに始まった。NTPは10回とも同期済みだった。
- 2026-12-21の朝、画面が真っ黒になっていた。アプリもHDMIの出力も動いたままで、ディスプレイの電源ケーブルを抜き差しすると、アプリを起動し直さずに映った。home-infraはディスプレイ本体の問題とみている。

## 未決事項

なし
