# 画面の生存確認の設計

Status: Superseded

この設計は、もう使わない。Maintainerは`AIR-DISPLAY-004`（画面が止まったら利用者に知らせる）を廃止した（[#167](https://github.com/cloveclovedev/airship/pull/167)）。止まっていれば画面を見て分かり、再起動すれば済む。airshipは裏で何も実施しないので、見ていない間に止まっていても困らない。[#168](https://github.com/cloveclovedev/airship/issues/168)が、このページのコードと設定を消した。このページは記録として残す。

画面がバックエンドに生きていることを伝えるメッセージの形、その設定と既定値、バックエンドがHealthchecks.ioに知らせる規則を決める。画面が止まってから利用者に知らせが届くまでの最長の時間も、式で示す。画面（Godotのネイティブアプリ）とバックエンドは、このページのメッセージの形に従う。

## 要件

- [常時表示の画面](../../requirements/display/index.md)
  - `AIR-DISPLAY-004` 画面が止まったら利用者に知らせる
- [デプロイ](../../requirements/deploy/index.md)
  - `AIR-DEPLOY-004` ローカルで同じ構成を動かす

## 全体像

[ソースコード全体構成](../../architecture/overview.md)の`internal/screen`、新しい`internal/heartbeat`と`internal/platform/healthchecks`にあたる。設定は、今と同じ`internal/core/config`が読む。

| パッケージ | 役割 |
|---|---|
| `internal/screen` | メッセージ。接続が開いたら`hello`を送り、`alive`を受けたら`internal/heartbeat`に記録させる。ほかのメッセージは捨てる |
| `internal/heartbeat` | 規則とループ。画面からの知らせの時刻を持ち、`ping_interval`ごとに知らせるかを決める。WebSocketの型を使わない。時計は外から渡す。知らせの古さは単調時計で測る |
| `internal/platform/healthchecks` | Healthchecks.ioのクライアント。`<ping_url>/<ping key>/<slug>`に1回リクエストを送る |

WebSocketのライブラリは、[技術要素](../../requirements/technology.md)の表「使う技術」の「WebSocketのライブラリ」の行で選んだものである（[WebSocketのライブラリの比較](../websocket-library/index.md)）。`internal/heartbeat`はWebSocketの型を使わない。WebSocketの扱いは`internal/screen`に閉じ、規則とループはライブラリを知らずに試せる。

知らせの時刻は、`time.Now()`が返す`time.Time`のまま持ち、`UTC()`で直さない。`UTC()`は単調時計の読みを消すので、NTPでシステムの時刻が飛ぶと、古さを誤って測る（[time](https://pkg.go.dev/time#hdr-Monotonic_Clocks)の「Monotonic Clocks」）。外から渡す時計も、単調時計の読みを持つ`time.Time`を返す。この時刻は保存も表示もしない。

![画面の生存確認のシーケンス](screen-heartbeat-sequence.svg)

図の元ファイル: [screen-heartbeat-sequence.puml](screen-heartbeat-sequence.puml)

## 決めたこと

### メッセージは、JSONオブジェクトを1つ載せたWebSocketのテキストメッセージにする

メッセージは2つだけである。バックエンドは、ほかのメッセージ（知らない`type`、JSONでないもの、バイナリのメッセージ）を捨て、接続は閉じない。

| 向き | いつ | メッセージ |
|---|---|---|
| バックエンドから画面へ | 接続が開いたとき、接続ごとに1回 | `{"type":"hello","alive_interval_ms":10000}` |
| 画面からバックエンドへ | `alive_interval_ms`ごと | `{"type":"alive"}` |

`alive_interval_ms`は、設定`alive_interval`をミリ秒の整数で表した値である。画面は、この値の間隔で`alive`を送る。

- 理由: 間隔をバックエンドの設定1か所で決められる。画面のGodotのアプリは、テキストメッセージとJSONを扱える。ミリ秒の整数にするのは、JSONに時間の長さの型がないためである。知らないメッセージで接続を閉じないので、時計を出している画面の接続が、誤ったメッセージ1つで切れない
- 採らなかった案: WebSocketのping。次の理由は、ブラウザも画面だった試作のころのものである。ブラウザのスクリプトはpingを送れない。バックエンドからのpingには、ページのスクリプトが止まっていてもブラウザがpongを返す。そのため、画面が止まったことに気づけない（[WebSocketのライブラリの比較](../websocket-library/index.md)の要ること3）

### 設定は`config/airship.toml`の2つの表に置く

時間の長さは、Goの`time.ParseDuration`が読む文字列（`"10s"`など）で書く。`internal/core/config`は、次の値のときにファイルとキーを名指しして失敗する。

- 3つの時間の長さのどれかが0以下
- `alive_interval`がミリ秒の整数でない（`hello`の`alive_interval_ms`が0や端数にならないようにする）
- `max_alive_age`が`alive_interval`以下（生きている画面が、知らせの間に止まったように見える）
- `ping_url`が、ホストを持つhttpかhttpsのURLでない。ユーザー、クエリ、フラグメントを持つものも失敗とする（pingを誤った接続先に送らないようにする）
- `slug`が`a-z`、`0-9`、`-`、`_`の外の文字を持つ。`ping_key_file`があるのに`slug`が空のときも失敗とする（Healthchecks.ioのslugの文字である。`/`や`..`はpingのURLのパスを変える）

| 表 | キー | 既定値 | 理由 |
|---|---|---|---|
| `[heartbeat]` | `alive_interval` | `"10s"` | 1分に6回の小さなメッセージで済む。`max_alive_age`を短くでき、知らせが届くまでの時間の大半を、Healthchecks.ioの期間と猶予時間が占める |
| `[heartbeat]` | `max_alive_age` | `"30s"` | `alive_interval`の3倍である。画面からの知らせが2回続けて失われても、3回目が届けば生きているとみなす |
| `[heartbeat]` | `ping_interval` | `"60s"` | Healthchecks.ioは、slugへのpingが1分に5回を超えると429を返す。1分に1回なら、その上限より十分に少ない。知らせが届くまでの時間は分の単位なので、これより短くしても速くならない |
| `[healthchecks]` | `ping_url` | `"https://hc-ping.com"` | Healthchecks.ioのpingの接続先である。テストは、この値を`net/http/httptest`のサーバに向ける。p-switchのクライアントと同じ形にする |
| `[healthchecks]` | `slug` | `"airship"` | airshipのHealthchecks.ioのプロジェクトの中で、チェックを名前で指す。チェックのUUIDを設定に持たずに済み、秘密はping keyだけになる |
| `[healthchecks]` | `ping_key_file` | なし | ローカルでは、シークレットなしで1つのコマンドで動かす（`AIR-DEPLOY-004`）。ping keyがなければ、Healthchecks.ioに知らせない（`AIR-DISPLAY-004`） |

環境変数`AIRSHIP_HEALTHCHECKS_PING_KEY_FILE`があれば、`ping_key_file`を上書きする。

- 理由: `config/airship.toml`はイメージに入る。ping keyのファイルのパスはデプロイ先で変わるので、[技術要素](../../requirements/technology.md)の「設定」の行に従い、環境変数で上書きする
- 細部: ping keyはファイルの中身である。前後の空白と改行を取り除いて使う。設定ファイルにも環境変数にも、ping keyそのものは書かない。文書とテストのping keyは、`example-ping-key`のような作った値にする

### pingは、画面からの知らせが`max_alive_age`より新しいときだけ送る

バックエンドは`ping_interval`ごとに、どれかの画面から最も新しい`alive`を受けた時刻を見る。その時刻から`max_alive_age`以内なら、`<ping_url>/<ping key>/<slug>`にGETのリクエストを1回送る。例: `https://hc-ping.com/example-ping-key/airship`。`max_alive_age`より古いか、まだ1回も受けていなければ、何も送らない。

- 理由: 画面は複数つながることがある（たとえば、起動し直した画面の新しい接続と、まだ閉じていない古い接続）。1つでも生きていれば知らせる。接続が切れても、受けた時刻は残る。生きているかは、知らせの古さだけで決める
- 細部: `internal/heartbeat`は、pingを送る小さなインターフェース（`Ping`）を自分で定める。`internal/platform/healthchecks`のクライアントがそれを満たす。ping keyのファイルが設定にないか、ファイルが空白を除くと空なら、バックエンドはループを始めない
- 細部: 終了シグナルを受けたら、ループは止まり、送っている途中のpingも取り消す。止める処理の上限（5秒）の中で終わる
- 細部: Healthchecks.ioは、成功に200と本文`OK`を返す。バックエンドは、2xxの応答コードをすべて成功として扱い、ほかの応答コード（チェックがないときの404、429など）を失敗として扱う。本文は見ない。チェックはMaintainerが作るので、自動で作る`?create=1`は付けない（[Pinging API](https://healthchecks.io/docs/http_api/)）

### ping keyがなければ送らず、失敗してもバックエンドは止まらない

| 場合 | バックエンドのふるまい |
|---|---|
| ping keyのファイルが設定にない | 普通に動き、Healthchecks.ioには何も送らない |
| ping keyのファイルが設定にあり、1 KiBまでで、空か、空白だけを持つ | 普通に動き、Healthchecks.ioには何も送らない。起動のときに、pingを送らないことと、その理由（ファイルのパスと、キーがないこと）をログに出す |
| ping keyのファイルが設定にあるが、ない、読めない、1 KiBより大きい、またはping keyの中に空白か、`A-Z`、`a-z`、`0-9`、`-._~`の外の文字がある、またはping keyが`.`か`..`である | 起動のときに、ファイルのパスを名指しして0以外の終了コードで止まる。ファイルの中身は出さない |
| pingが失敗した（接続の失敗、10秒の時間切れ、2xx以外の応答コード） | ログに出し、次の`ping_interval`でまた試す。バックエンドも画面との接続も続く |

ログには、ping keyも、ping keyを含むURLの全体も出さない。出すのは、slugと応答コードか、エラーの種類だけである。

- 理由: ping keyを知る人は、airshipのプロジェクトのどのチェックにもpingを送れる。ログは秘密を置く場所ではない。設定にあるファイルが使えないのは、デプロイの誤りである。設定ファイルが読めないときと同じく起動で止まれば、すぐに気づける
- 理由（空のファイル）: 本番のComposeのファイルは、いつもping keyのファイルを名指しする。Maintainerは、はじめはping keyなしで動かす。空のファイルはその意図を表すので、起動で止めずにpingを止める。ログに理由を出すので、意図しない空のファイルにも気づける
- 細部: ping keyの中の空白やほかの文字は、pingのURLのパスを変える。空白があればpingはいつも404で失敗し、`/`や`..`があれば別の接続先にpingを送る。そのため、起動のときに止める。1 KiBの上限は、`/dev/zero`のような誤ったファイルで起動が止まらなくなるのを防ぐ
- 細部: 1回のリクエストの上限は10秒である（`http.Client.Timeout`）。Goの既定の`http.Client`には上限がなく、応答しない接続先がループを止めてしまう。10秒は`ping_interval`の既定値より十分に短い
- 細部: `net/http`のクライアントが返す`*url.Error`は、メッセージにURLの全体を含む（[url.Error](https://pkg.go.dev/net/url#Error)）。そのまま出さず、内側のエラーだけを出す

### 画面が止まってから知らせが届くまでの最長の時間

記号を次のように決める。

| 記号 | 意味 | 既定値 |
|---|---|---|
| A | `alive_interval` | 10秒 |
| M | `max_alive_age` | 30秒 |
| P | `ping_interval` | 60秒 |
| T | Healthchecks.ioのチェックの期間（Period） | Maintainerが決める |
| G | Healthchecks.ioのチェックの猶予時間（Grace Time） | Maintainerが決める |
| d | 1回のpingのリクエストの上限 | 10秒 |

Healthchecks.ioは、最後のpingから期間と猶予時間が過ぎると、チェックを止まった状態にして知らせを送る（[Healthchecks.ioの説明](https://healthchecks.io/docs/)の例。期間1時間、猶予時間5分、最後のpingが12:00なら、13:05に知らせる）。

| 止まったもの | 最長の時間 | 既定値での時間 |
|---|---|---|
| 画面 | M + d + T + G | 40秒 + T + G |
| バックエンド | T + G | T + G |

画面の場合の理由: 画面が最後の`alive`を送った直後に止まるのが、最も遅い場合である。バックエンドは、その時刻からMの間だけpingを送る。最後のpingは、遅くてもその時刻からMの時点で始まり、dのうちに届く。そこからT + Gで知らせが届く。AとPは、この最長の時間を長くしない。

AとPは、画面が生きている間に誤って知らせないための条件に入る。

- M ≥ 3A: 知らせが2回失われても、生きているとみなす
- T > P + d: 生きている間、pingはPごとに始まり、遅くともdのうちに届く。チェックが遅れた状態にならない
- T + G > 2P + d: pingが1回失敗しても、次のpingがdのうちに届けば、知らせは届かない

等しいときは、ループとリクエストのわずかな遅れで誤って知らせる。TとGは、この限度より、はっきり大きくする。既定値では、T > 70秒、T + G > 130秒である。

## 未決事項

- Healthchecks.ioのチェックの期間（T）と猶予時間（G）の値。Maintainerがチェックを作るときに、上の式と条件から決める
