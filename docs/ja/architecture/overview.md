# ソースコード全体構成

<!-- このプロダクトのコードの地図である。機能ごとの設計文書の全体像は、このページを指す。 -->

<!-- コードの全体を図で示す。図は PlantUML で書き、このページと同じディレクトリに overview.puml と描画した overview.svg を置き、次の2行で示す。図のラベルは英語で書く。

![パッケージ](overview.svg)

図の元ファイル: [overview.puml](overview.puml)

-->

![パッケージ](overview.svg)

図の元ファイル: [overview.puml](overview.puml)

- バックエンドは1つのバイナリ`cmd/airship`である。`main.go`が依存を組み立て、`net/http`の`ServeMux`でHTTPを受ける
- `main.go`は、HTTPを受ける前に`internal/core/config`で設定ファイル（TOML、既定は`config/airship.toml`）を読む。読めなければ、0以外の終了コードで止まる。`-h`では使い方を出して終了コード0で、フラグの誤りでは終了コード2で止まる
- `main.go`は、設定を読んだあと、ポートを開く前に、設定の`ping_key_file`があれば、そのファイルからping keyを読み、`internal/platform/healthchecks`のクライアントを作る。ファイルがない、読めない、1 KiBより大きい、空白を除くと空、ping keyの中に空白か、`A-Z`、`a-z`、`0-9`、`-._~`の外の文字がある、またはping keyが`.`か`..`であるときは、ファイルのパスを名指しして0以外の終了コードで止まる。エラーにping keyは出さない。`main.go`は、Healthchecks.ioにpingを送るかを1行のログに出す。ログに出すのはslugだけである。クライアントがあるときだけ、`main.go`は`internal/heartbeat`のpingのループを始める。ping keyのファイルが設定になければ、ループを始めず、Healthchecks.ioには何も送らない
- 各機能のパッケージは、`main.go`から受け取った`ServeMux`に自分のエンドポイントを登録する
- `main.go`は、設定を読み、ポートを開き、すべてのエンドポイントを登録したあと、HTTPを受け始める直前の1か所で`internal/health`に準備完了の印をつける。そのため、`/readyz`が成功すれば、`/ws`も接続を受けられる
- 画面は、HTTPと同じポートの`/ws`にWebSocketでつながる
- 画面の候補A（kioskのブラウザ）のページは、`internal/kiosk`が同じポートで配る。`GET /`は時計のページを`html/template`で返し、`GET /static/`はページが使うJavaScript、CSS、フォントを返す。これらのファイルはバイナリに埋め込む（`embed`）。時計はブラウザが自分の時計で数え、`Asia/Tokyo`を明示して表示する。WebSocketが開いていても、5秒メッセージが来なければ接続が切れた帯を出す。バックエンドは`time`を1秒ごとに送るので、5秒の沈黙はバックエンドが止まったこと（たとえば`docker pause`）を示す
- 画面の候補B（Godotのネイティブアプリ）は、Goのバイナリの外の`godot/`にあるGodot 4.7.2のプロジェクトである。描画方式はForward+で、ビューポートは1440×2560である。`main.tscn`が時計を描き、`clock.gd`がUnix秒を日本時間の時刻と日付に整える。日本時間はUTC+9の固定の差で求め、実行環境のタイムゾーンを使わない。時計はシステムの時計で数え、各秒が始まった直後に描き直す。アプリは`WebSocketPeer`でバックエンドにつながり、閉じていれば2秒ごとに接続し直す。接続先は`--`のあとの引数`--backend=<url>`で、既定値は`ws://127.0.0.1:8080/ws`である。値が空なら既定値を使う。`connect_to_url`がすぐ断る接続先（`ws://`か`wss://`で始まらないものなど）では、エラーを1度だけ出し、帯を出したまま接続し直さない。WebSocketが開いていない間は（最初の接続が開く前も）、上端の帯に`接続が切れています`を出す。開いたWebSocketで最後のパケット（種類を問わない。まだ届いていなければ開いた時）から5秒（`STALE_SECONDS`）経っても次のパケットが来ないときも、同じ帯を出す（`docker pause`のようにTCPの接続が残ったままバックエンドが止まったとき）。経過時間は単調な時計`Time.get_ticks_msec()`で測る。黙っている間もWebSocketは開いたままで、接続し直さない。次のパケットが届けば帯を消す。時計はそのまま進む。メッセージ`time`を受けたら、下端の小さな行にバックエンドの時刻を`backend 18:20:15`の形で日本時間で出し、接続が切れている間は最後の値を残す。ほかのメッセージ（知らない`type`、JSONでないもの、バイナリのメッセージ）は無視する。メッセージの扱いと帯を出す規則は、ノードを使わない関数として`connection.gd`にある。アプリは`alive`を送らない。動かし方と試験の仕方は`godot/README.md`に書く
- 画面の候補ごとに、試験のコマンドが1つずつある。`scripts/test-kiosk.sh`は候補Aの`internal/kiosk/test/*.test.mjs`を`node --test`で動かす。`scripts/test-godot.sh`は候補Bのプロジェクトを取り込み（`--headless --import`）、`res://tests/run_tests.gd`を動かす。Godotのバイナリは環境変数`GODOT`で指し、既定値は`godot`である。どちらも、試験の失敗、スクリプトを読み込めないとき、試験が1つもないとき、道具がないときに0以外の終了コードで終わる。Godotはスクリプトを読み込めなくても終了コード0で終わるので、`scripts/test-godot.sh`は出力の`SCRIPT ERROR:`と出力の行`<n> checks, 0 failures`も見る
- 画面の候補Bは、`scripts/export-godot.sh <出力のパス>`で、Linux（x86_64）の1つの実行ファイルに書き出す。スクリプトは、Godot 4.7.2のLinux版のエディタと書き出しのテンプレートを公式のリリースからダウンロードし、スクリプトに固定したSHA-256で確かめる。SHA-256が違えば、そのファイルを展開する前に0以外の終了コードで止まる。プロジェクトを取り込んだあと、`--headless --export-release`で、`godot/export_presets.cfg`のプリセット`Linux`で書き出す。このプリセットは`.pck`をバイナリに入れる（`binary_format/embed_pck=true`）。ダウンロードは環境変数`AIRSHIP_GODOT_DIR`のディレクトリに置き、エディタは`$AIRSHIP_GODOT_DIR/godot`、Godotのデータのディレクトリは`$AIRSHIP_GODOT_DIR/editor_data`（自己完結モード）である。SHA-256が合うファイルは次の実行でも使う。変数がなければ一時ディレクトリを使い、最後に消す。スクリプトはLinux（x86_64）の外では止まり、GPUも秘密の値も要らない。デプロイのワークフローは、このスクリプトを`ubuntu-latest`で動かす
- pingのループは、設定の`ping_interval`ごとに、`internal/heartbeat`の記録に画面が生きているかを聞く。どれかの画面から`max_alive_age`以内に`alive`を受けていれば、クライアントで1回pingを送る。1回も受けていないか、受けた`alive`が`max_alive_age`より古ければ、何も送らない。pingの失敗（接続の失敗、時間切れ、2xxの外の応答コード）は、ping keyもURLも出さずにログに出す。ループも画面との接続も続き、次の`ping_interval`でまたpingを送る。`main.go`は、本物のティッカーと記録をループに渡す。試験では、偽物のティッカーと時計に差し替え、偽のHealthchecks.ioを`net/http/httptest`のサーバで立てる
- `main.go`は、設定の`max_alive_age`で`internal/heartbeat`の記録を作り、設定の`alive_interval`とともに`internal/screen`に渡す。画面との2つのメッセージ（`hello`と`alive`）の形は、[画面の生存確認の設計](../designs/screen-heartbeat/index.md)に従う。`hello`は、接続ごとに最初のメッセージである
- バックエンドは、接続が開いたらメッセージ`hello`を送ったすぐあとに、そのあと1秒ごとに、接続した画面それぞれへメッセージ`time`を送る。メッセージ`time`は、1つのJSONのオブジェクト`{"type":"time","unix_ms":<整数>}`を持つWebSocketのテキストメッセージである。`unix_ms`は、バックエンドの時刻を、Unixエポックからのミリ秒で表す。間隔の1秒は`internal/screen`の定数で、設定ではない。`main.go`は、本物の時刻（`time.Now`）とティッカー（`time.Ticker`）を`internal/screen`に渡す。試験では、これらを偽物に差し替える
- `main.go`は、終了シグナル（`SIGTERM`か`SIGINT`）を受けたら、pingのループを止め（送っている途中のpingも取り消す）、HTTPサーバーを止め、次に`internal/screen`で画面との接続をすべて閉じ、終了コード0で終わる。`http.Server.Shutdown`はWebSocketの接続（ハイジャックした接続）を閉じないので、画面との接続は`internal/screen`が閉じる。`Shutdown`はまずポートを閉じ、そのあと`RegisterOnShutdown`で登録した関数を呼んでから、通常のHTTPリクエストの終わりを待つ。画面との接続を閉じる処理はこの関数から始めるので、遅いHTTPリクエストを待つ間にも画面にクローズが届く。`Shutdown`が終わったら、止める間に開いた画面との接続も閉じ終わるまで待つ。止める処理全体の時間の上限は5秒である。上限を過ぎたら、閉じ終わっていない接続を切って終わる。止める間に2つ目の終了シグナルを受けたら、プロセスはすぐに終わる

<!-- 1つのパッケージを1行に書く。「設計」には、そのパッケージを持つ設計文書へのリンクを書く。設計文書がなければ「なし」と書く。 -->

| パッケージ | 役割 | 設計 |
|---|---|---|
| `cmd/airship` | バックエンドのバイナリ。フラグ`-config`の設定ファイルを読み、依存を組み立て、設定のポートでHTTPを受ける。ping keyのファイルが設定にあれば、Healthchecks.ioへのpingのループを動かす。終了シグナル（`SIGTERM`か`SIGINT`）では、pingのループを止める、HTTPサーバーを止める、画面との接続をすべて閉じる、終了コード0で終わる、の順に止まる。止める処理は5秒までで終わる | なし |
| `internal/core/config` | 設定。TOMLファイルからポート（`port`）と、表`[heartbeat]`の`alive_interval`（既定値`"10s"`）と`max_alive_age`（既定値`"30s"`）と`ping_interval`（既定値`"60s"`）と、表`[healthchecks]`の`ping_url`（既定値`"https://hc-ping.com"`）と`slug`（既定値`"airship"`）と`ping_key_file`（既定値なし）を読む。環境変数`AIRSHIP_PORT`があれば、ポートを上書きする。環境変数`AIRSHIP_HEALTHCHECKS_PING_KEY_FILE`があれば、`ping_key_file`を上書きする。`ping_url`がホストを持つhttpかhttpsのURLでない（ユーザー、クエリ、フラグメントを持つものも含む）とき、`slug`が`a-z`、`0-9`、`-`、`_`の外の文字を持つとき、または`ping_key_file`があるのに`slug`が空のときは、ファイルとキーを名指しして失敗する。ポートが1から65535の外なら、ファイルか環境変数を名指しして失敗する。ファイルに知らないキーがあれば、ファイルを名指しして失敗する。時間の長さが文字列でない、0以下、`alive_interval`がミリ秒の整数でない、`max_alive_age`が`alive_interval`以下のときは、ファイルとキーを名指しして失敗する | [画面の生存確認の設計](../designs/screen-heartbeat/index.md) |
| `internal/health` | ヘルスチェック。`GET /livez`は、プロセスが動いている間、成功を返す。`GET /readyz`は、準備完了の印がつくまで503を返し、ついてから200を返す | なし |
| `internal/heartbeat` | 画面の生存確認の規則。どれかの画面から受けた最も新しい`alive`の時刻を持ち、その時刻から`max_alive_age`以内かを答える。時計は外から渡す。WebSocketの型を使わない。pingのループは、ティックを受けるごとに、画面が生きていれば、自分で定める小さなインターフェース（`Ping`）を通して1回pingを送る。失敗はping keyもURLも出さずにログに出して続ける。コンテキストが終わると、ループも送っている途中のpingも止まる | [画面の生存確認の設計](../designs/screen-heartbeat/index.md) |
| `internal/kiosk` | kioskのブラウザ向けの時計のページ。`GET /`は時計のページを返す。`GET /static/`は、ページが使うJavaScript、CSS、フォント（Noto Sans JP Regular、SIL Open Font License 1.1）とそのライセンス文を返す。ディレクトリには404を返し、ファイルの一覧を出さない。各ファイルには、内容のハッシュから作ったETagと`Cache-Control: no-cache`を付ける。ファイルはバイナリに埋め込む。ページは1440×2560にスクロールなしで収まり、ブラウザの時計で日本時間（`Asia/Tokyo`）の時刻と日付を毎秒描き直す。ページは自分のホストの`/ws`へWebSocketを開き、閉じたら2秒後に接続し直す。WebSocketが開いていない間は（最初の接続が開く前も）、上端の帯に`接続が切れています`を出す。開いたWebSocketでも、最後のメッセージ（種類を問わない）か開いた時から5秒たつと、同じ帯を出す。経過時間は単調な時計（`performance.now()`）で1秒ごとに測る。沈黙の間もWebSocketは開いたままで、新しい接続を始めない。次のメッセージで帯を消す。時計はそのまま進む。メッセージ`time`を受けたら、下端の小さな行にバックエンドの時刻を`backend 18:20:15`の形で日本時間で出し、接続が切れている間は最後の値を残す。メッセージ`hello`を受けたら、その`alive_interval_ms`ごとに、同じWebSocketでテキストメッセージ`{"type":"alive"}`を送る。最初の`alive`は`hello`から1間隔後に送る。2つ目の`hello`は間隔を置き換える。`alive_interval_ms`が正の整数でない`hello`と、`setInterval`の上限（2147483647ミリ秒）より大きい`hello`は何も始めない。WebSocketが閉じたら送るのをやめ、新しい接続は自分の`hello`を待つ。ほかのメッセージ（知らない`type`、JSONでないもの、バイナリのメッセージ）は無視する | なし |
| `internal/platform/healthchecks` | Healthchecks.ioのクライアント。ping keyのファイル（1 KiBまで）を読み、前後の空白を取り除いた中身をping keyとする。空か、中に空白か`A-Z`、`a-z`、`0-9`、`-._~`の外の文字があるか、`.`か`..`であれば、パスを名指しして失敗する。`Ping`は、`<ping_url>/<ping key>/<slug>`にGETのリクエストを1回送る。1回の上限は10秒である。2xxの外の応答コードは失敗とする。エラーには、slugと、応答コードか失敗の種類だけを出し、ping keyもURLも出さない | [画面の生存確認の設計](../designs/screen-heartbeat/index.md) |
| `internal/screen` | 画面との接続。`GET /ws`をWebSocketに切り替え、画面が閉じるまで接続を保つ。接続が開いたら、まず`{"type":"hello","alive_interval_ms":<n>}`を送る。そのすぐあとと、そのあと1秒ごとに、メッセージ`time`（`{"type":"time","unix_ms":<整数>}`、バックエンドの時刻）を送る。5秒以内に書き終わらない接続は閉じ、ほかの接続には送り続ける。4 KiB以下のテキストメッセージをJSONとして読み、`{"type":"alive"}`を受けたら、自分で定める小さなインターフェースを通して`internal/heartbeat`に記録させる。ほかのメッセージ（JSONでないもの、知らない`type`、バイナリのメッセージ、4 KiBを超えるもの）は捨て、接続は閉じない。ほかのオリジンからの接続は断る。止めるときは、開いている接続すべてにWebSocketのクローズ（ステータス1001、going away）を送り、`/ws`のハンドラーがすべて終わるまで待つ。待つ時間の上限を過ぎたら、残った接続のTCP接続をハンドシェイクなしで閉じる。閉じ始めたあとの新しい接続は、すぐに閉じる。WebSocketには`github.com/coder/websocket`を使う | [画面の生存確認の設計](../designs/screen-heartbeat/index.md) |
