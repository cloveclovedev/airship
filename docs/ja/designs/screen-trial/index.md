# 画面の2つの候補の比較

Status: Draft

v0.1の時計を、kioskブラウザ（候補A）とGodotのネイティブアプリ（候補B）の両方で作った。このページは、[技術要素](../../requirements/technology.md)の「比べる観点」のうち開発機で測れるものを、数字と使ったコマンドで並べる。このページは比べるだけで、選ばない。選ぶのはMaintainerで、結果は[技術要素](../../requirements/technology.md)に書く。

## 要件

- [常時表示の画面](../../requirements/display/index.md)
  - `AIR-DISPLAY-001` 縦置きのWQHDに合わせる
  - `AIR-DISPLAY-002` 時計を表示する
  - `AIR-DISPLAY-003` 表示が止まっていることが分かる

## 全体像

[ソースコード全体構成](../../architecture/overview.md)の`internal/kiosk`（候補A）と`godot/`（候補B）にあたる。どちらの候補も、`internal/screen`の`/ws`にWebSocketでつながる。

## 測った環境

| 項目 | 値 |
|---|---|
| 日付 | 2026-12-07 |
| コミット | `8c1d129` |
| 開発機 | macOS 27.0.1、Apple Silicon（`darwin/arm64`） |
| 道具 | Go 1.27.4、Godot 4.7.2（`4.7.2.stable.official.ed1daf0bf`）、Google Chrome 158.0.8127.108、Node.js 26.14.0 |

時間は、Bのビルドの手順の4を除いて、1回だけ測った。Bの4は3回測った。Bの4は、このページを足したブランチで測った。`8c1d129`との違いは文書だけである。ビルドのキャッシュ（`GOCACHE`）は空の場所を指し、Goのモジュールのキャッシュは既にあった。ホームサーバでの時間は、これと違ってよい。

## 比べた結果

各セルは、測った数字か結果と、それを出したコマンドである。CIの行は動かしておらず、どのセルも「not run」である。

| 観点 | A: kioskブラウザ | B: Godotのネイティブアプリ |
|---|---|---|
| ビルドの手順 | 1. `gh repo clone cloveclovedev/airship`: 13.8秒（AとBで共通）<br>2. `go build -o airship ./cmd/airship`: 2.8秒。ページのファイルは`embed`でバイナリに入るので、ほかの手順は要らない<br>3. `AIRSHIP_PORT=18093 ./airship`: `/readyz`が200を返すまで0.73秒<br>4. `"Google Chrome" --headless --screenshot --window-size=1440,2560 http://127.0.0.1:18093/`: 0.6秒で1440×2560のPNGが出た<br>クローンのあと、画面が出るまで合わせて約4.1秒。画面を出すのに要る道具はGoとブラウザで、JavaScriptの試験にはNode.jsも要る | 1. クローンはAと同じ<br>2. バックエンドの`go build`と起動はAの2と3と同じ（2.8秒と0.73秒）。Bもバックエンドにつながるためである<br>3. `godot --headless --path godot --import`: 1.5秒。`godot/.godot/`に3.9 MBのキャッシュができる<br>4. `godot --path godot --write-movie <dir>/m.png --quit-after 10 -- --backend=ws://127.0.0.1:18093/ws`: 0.9秒で1440×2560のPNGが10枚出た（3回で0.88秒から0.90秒）。最後のフレームには、帯がなく、下端に`backend 22:32:31`が出た。3で起動したバックエンドにつながった<br>クローンのあと、画面が出るまで合わせて約5.9秒。要る道具はGoとGodot 4.7.2のエディタ。書き出したバイナリは作っていない（下のCIの行） |
| CIで要る手順（not run） | 今の`.github/workflows/go.yml`は、`gofmt`、`go build ./...`、`go vet ./...`、`go test -race ./...`を動かす。ページは`embed`でバイナリに入るので（[embed](https://pkg.go.dev/embed)）、`go build`とイメージのビルドがページも含む。`Dockerfile`は`internal`をまるごとコピーする<br>足りない手順は、JavaScriptの試験の2つ。<br>1. `actions/setup-node`でNode.jsを入れる（[actions/setup-node](https://github.com/actions/setup-node)）<br>2. `node --test internal/kiosk/test/*.test.mjs`（[Node.js Test runner](https://nodejs.org/api/test.html)） | 足りない手順は6つ。<br>1. Godot 4.7.2のLinux版と、書き出しのテンプレート（TPZファイル）をダウンロードする。テンプレートがないと書き出せない（[Exporting projects、Export templates](https://docs.godotengine.org/en/stable/tutorials/export/exporting_projects.html#export-templates)）<br>2. `godot --headless --path godot --import`。`--import`は、リソースの取り込みを待って終わる（[Command line tutorial](https://docs.godotengine.org/en/stable/tutorials/editor/command_line_tutorial.html)）<br>3. `godot --headless --path godot --script res://tests/run_tests.gd`<br>4. Linux（x86_64）の書き出しのプリセットを`export_presets.cfg`に置く。このファイルはリポジトリにまだない。コミットしてよいファイルである（[Exporting projects、Configuration files](https://docs.godotengine.org/en/stable/tutorials/export/exporting_projects.html#configuration-files)、[Exporting for Linux](https://docs.godotengine.org/en/stable/tutorials/export/exporting_for_linux.html)）<br>5. `godot --headless --path godot --export-release "<プリセット名>" <出力のパス>`。GPUのないCIでは`--headless`が要る。プリセット名は`export_presets.cfg`の名前と同じにする（[Command line tutorial、Exporting](https://docs.godotengine.org/en/stable/tutorials/editor/command_line_tutorial.html#exporting)）<br>6. 書き出したバイナリと`data.pck`を成果物に置く（[Exporting for Linux](https://docs.godotengine.org/en/stable/tutorials/export/exporting_for_linux.html)）。`binary_format/embed_pck`をtrueにすれば、`data.pck`はバイナリに入る（[EditorExportPlatformLinuxBSD](https://docs.godotengine.org/en/stable/classes/class_editorexportplatformlinuxbsd.html#class-editorexportplatformlinuxbsd-property-binary-format-embed-pck)）<br>3の試験は、スクリプトを読み込めないときにも終了コード0で終わる（[#55](https://github.com/cloveclovedev/airship/pull/55)の「Follow-up」） |
| 起動のしかた | バックエンド: `./airship`。ポートは`config/airship.toml`の8080で、環境変数`AIRSHIP_PORT`で替えられる<br>画面: ブラウザで`http://<バックエンド>/`を開く。ページは自分のホストの`/ws`につなぐので、引数は要らない<br>結果: 上の4のコマンドで、0.6秒で時計が出た。ホームサーバでのkioskの引数は、home-infraで決める | バックエンド: `AIRSHIP_PORT=18080 ./airship`<br>画面: `godot --path godot -- --backend=ws://127.0.0.1:18080/ws`。`--backend`を省くと、既定値の`ws://127.0.0.1:8080/ws`につなぐ。先に`--import`が要る<br>結果: 上の4のコマンドで、0.9秒で10フレームが出て、バックエンドにつながった。`project.godot`は全画面を指定しておらず、ふつうのウィンドウで開く（[#53](https://github.com/cloveclovedev/airship/pull/53)のレビュー）<br>その後: [#70](https://github.com/cloveclovedev/airship/issues/70)で`project.godot`に`display/window/size/mode=3`（全画面）を置いたので、今は引数なしで枠のない全画面で開く。開発でウィンドウで開くときは、gitが無視する`godot/override.cfg`で`window/size/mode=0`を上書きする |
| 日本語の表示 | 結果: 日付の曜日（`（月）`）と`接続が切れています`が、Noto Sans JPで出た（[画面の写真](#画面の写真)の上の2枚）<br>フォントに要った手順:<br>1. OTFファイルとライセンス文を`internal/kiosk/static/fonts/`に置く<br>2. `clock.css`の`@font-face`でフォントを指定する<br>コマンド: `"Google Chrome" --headless --screenshot --window-size=1440,2560 http://127.0.0.1:18093/` | 結果: 日付の曜日（`（月）`）と`接続が切れています`が、Noto Sans JPで出た（[画面の写真](#画面の写真)の下の2枚）<br>フォントに要った手順:<br>1. OTFファイルとライセンス文を`godot/fonts/`に置く<br>2. `main.tscn`のラベルにフォントを指定する<br>3. `godot --headless --path godot --import`を動かす。取り込まないと既定のフォントで出る（[#53](https://github.com/cloveclovedev/airship/pull/53)の「Effort notes」）<br>コマンド: 時計の写真は`godot --path godot --write-movie <dir>/clock.png --quit-after 10`、帯の写真は`godot --path godot --write-movie <dir>/notice.png --quit-after 300 -- --backend=ws://127.0.0.1:9/ws`。ほかに`godot --headless --path godot --script res://tests/run_tests.gd`が、ラベルのフォントのパスを確かめる |
| 作りやすさ | 8ファイル、542行。コマンドは`wc -l $(git ls-files -- internal/kiosk ':!*.otf' ':!*/OFL.txt' ':!*.import' ':!*.uid')`<br>内訳: コード332行（`handler.go` 101、`clock.css` 70、`clock.js` 50、`connection.js` 91、`clock.html` 20）、試験210行（`handler_test.go` 135、`clock.test.mjs` 20、`connection.test.mjs` 55）。ほかに`cmd/airship/main.go`に2行<br>「Effort notes」（[#50](https://github.com/cloveclovedev/airship/pull/50)、[#52](https://github.com/cloveclovedev/airship/pull/52)）: 試験のパスを`ServeMux`が整えて、307を返した。フォントのファイルを自分でダウンロードした。DevToolsのポートが、ほかのプロセスと重なった。接続が切れたときの写真は、DevToolsで撮った | 8ファイル、624行。コマンドは`wc -l $(git ls-files -- godot ':!*.otf' ':!*/OFL.txt' ':!*.import' ':!*.uid')`<br>内訳: コード294行（`clock.gd` 28、`connection.gd` 75、`main.gd` 62、`main.tscn` 101、`project.godot` 28）、試験253行（`tests/run_tests.gd`）、`README.md` 76行、`.gitignore` 1行<br>「Effort notes」（[#53](https://github.com/cloveclovedev/airship/pull/53)、[#55](https://github.com/cloveclovedev/airship/pull/55)）: `_ready`が`_initialize`の中で動かず、試験が仮の文字を見た。取り込みなしで既定のフォントのまま試験が通った。浮動小数点と`String`の`==`で、headlessの実行がデバッガで止まった。読み込めない試験のスクリプトが終了コード0で終わった。接続に失敗するたびに、エンジンが警告を出す |

コードと試験だけを足すと、Aは542行、Bは547行である。Bの合計の624行は、Aにない`README.md`（76行）と`.gitignore`（1行）を含む。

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

## 画面の写真

どの写真も1440×2560である。撮り方は、写真を加えたPull Request（Aは[#50](https://github.com/cloveclovedev/airship/pull/50)と[#52](https://github.com/cloveclovedev/airship/pull/52)、Bは[#53](https://github.com/cloveclovedev/airship/pull/53)と[#55](https://github.com/cloveclovedev/airship/pull/55)）にある。

| 候補 | 時計 | 接続が切れたとき |
|---|---|---|
| A: kioskブラウザ | ![候補Aの時計](screenshots/browser-clock.png) | ![候補Aの、接続が切れたときの画面](screenshots/browser-notice.png) |
| B: Godotのネイティブアプリ | ![候補Bの時計](screenshots/godot-clock.png) | ![候補Bの、接続が切れたときの画面](screenshots/godot-notice.png) |

## 2つの候補で同じもの

| 項目 | 内容 | 出どころ |
|---|---|---|
| メッセージ`time` | バックエンドは、接続ごとに`{"type":"time","unix_ms":<整数>}`を1秒ごとに送る。どちらの画面も、ほかのメッセージ（`hello`など）を無視する | `internal/screen/handler.go`の`timeInterval` |
| 時刻と日付の形 | 時刻は24時間制の`18:20`、日付は`2026年12月7日（月）`で、どちらも日本時間（`Asia/Tokyo`）である。下端の小さな行に、最後に受けたバックエンドの時刻を`backend 18:20:15`の形で出す | `internal/kiosk/static/clock.js`、`godot/clock.gd` |
| 接続が切れたときの表示 | WebSocketが開いていない間、上端の帯に`接続が切れています`を出す。時計は進み続ける。2秒ごとに接続し直す。開いたWebSocketで5秒メッセージが来ないときも帯を出し、次のメッセージで消す（Bはメッセージの代わりに種類を問わないパケットで数える）。ただしBは、`--backend`の値を`connect_to_url`がすぐ断るとき（`ws://`か`wss://`で始まらないなど）、エラーを1度出し、帯を出したまま接続し直さない（`godot/main.gd`） | `internal/kiosk/static/connection.js`、`godot/connection.gd` |
| フォントとライセンス | Noto Sans JP Regular（4,533,028バイト）を、SIL Open Font License 1.1の文と一緒に置く。2つのファイルは同じ内容で、リポジトリに2つ入っている（`shasum`で同じ値） | [notofonts/noto-cjk](https://github.com/notofonts/noto-cjk)、[Sans/LICENSE](https://github.com/notofonts/noto-cjk/blob/main/Sans/LICENSE) |
| 見た目 | 黒の背景に白の文字で、中央にそろえる。時刻は400 px、日付は96 px | `internal/kiosk/static/clock.css`、`godot/main.tscn` |

## ホームサーバで確かめること

次の観点は、開発機では測れない。このページは測っておらず、Maintainerがホームサーバで確かめる。

- 配り方
- 自動起動と再起動
- GPUと画面
- 長く動かしたとき

## 未決事項

なし
