# WebSocketのライブラリの比較

Status: Draft

画面との接続に要ることを並べ、`github.com/coder/websocket`、`github.com/gorilla/websocket`、標準ライブラリだけ（RFC 6455を自分で書く）を、それに照らして比べる。標準ライブラリだけの細部は、[候補「標準ライブラリだけ」](standard-library.md)にある。このページは比べるだけで、選ばない。Maintainerは`github.com/coder/websocket`を選び、理由を[技術要素](../../requirements/technology.md)に書いた（[#26](https://github.com/cloveclovedev/airship/issues/26)）。

## 要件

- [デプロイ](../../requirements/deploy/index.md)
  - `AIR-DEPLOY-003` 終了シグナルで止まる

## 全体像

[ソースコード全体構成](../../architecture/overview.md)の`internal/screen`にあたる。今のコードは`github.com/coder/websocket` v1.8.15を使っている（`internal/screen/handler.go`）。このライブラリは、[技術要素](../../requirements/technology.md)の表「使う技術」の「WebSocketのライブラリ」の行で選んだものである。

## 画面との接続に要ること

| 番号 | 要ること | 出どころ |
|---|---|---|
| 1 | `Origin`を確かめて接続を受ける。ほかのオリジンからの接続は断る | [ソースコード全体構成](../../architecture/overview.md)の表、`internal/screen`の行 |
| 2 | 終了シグナルを受けたら、クローズコードを付けたクローズで接続を閉じる | [デプロイ](../../requirements/deploy/index.md)の`AIR-DEPLOY-003`。[ソースコード全体構成](../../architecture/overview.md)の表、`internal/screen`の行（クローズコード1001、going away） |
| 3 | 画面からの、生きていることの知らせが途絶えたことに気づく。知らせは画面が一定の間隔でバックエンドに送る。この要ることは、もう当てはまらない。[#167](https://github.com/cloveclovedev/airship/pull/167)が`AIR-DISPLAY-004`（止まったら知らせる）を廃止した | [技術要素](../../requirements/technology.md)の「使う技術」、「監視と通知」の行 |
| 4 | どの大きさのメッセージも、メモリに溜めずに捨てる | [ソースコード全体構成](../../architecture/overview.md)の表、`internal/screen`の行（受けたメッセージは捨てる） |
| 5 | 画面の2つの候補（kioskブラウザ、Godotの`WebSocketPeer`）の両方とつながる | [技術要素](../../requirements/technology.md)の「構成」と「画面の技術の選び方」の「候補」 |

## 比べた結果

各セルは「yes」（ライブラリの機能だけでできる）、「no」（できない）、「with own code」（ライブラリの機能に自分のコードを足せばできる）のどれかである。関数とオプション、それを示す公式のページを添える。標準ライブラリだけの列では、ライブラリは標準ライブラリで、WebSocketは自分のコードになる。そのセルには、自分のコードが書くRFC 6455の部分と、使う標準ライブラリの関数を添える。

要ること3では、ブラウザはデータメッセージで知らせを送る。スクリプトからpingを送れないためである（[要ること5の、クライアントが送るもの](#要ること5のクライアントが送るもの)）。Godotは、データメッセージとpingのどちらでも送れる。バックエンドからのpingでは、要ること3を確かめられない。ブラウザは、ページのスクリプトが止まっていても、pingにpongを返すためである（[RFC 6455 5.5.2](https://www.rfc-editor.org/rfc/rfc6455#section-5.5.2)）。

| 要ること | `github.com/coder/websocket` v1.8.15 | `github.com/gorilla/websocket` v1.5.3 | 標準ライブラリだけ（Go 1.27.4） |
|---|---|---|---|
| 1 `Origin`の確認 | yes。`Accept`は既定でほかのオリジンを断る。許すオリジンは`AcceptOptions.OriginPatterns`で足す（[Accept](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#Accept)、[AcceptOptions](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#AcceptOptions)） | yes。`Upgrader.CheckOrigin`が`nil`なら、`Origin`のホストが`Host`と違うときにハンドシェイクを断る（[Origin Considerations](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#hdr-Origin_Considerations)、[Upgrader](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Upgrader)） | with own code。`Origin`を`Request.Header`から読み、許すオリジンと比べる。許さないオリジンには403を返す（[RFC 6455 4.2.2](https://www.rfc-editor.org/rfc/rfc6455#section-4.2.2)、[RFC 6455 10.2](https://www.rfc-editor.org/rfc/rfc6455#section-10.2)、[Request](https://pkg.go.dev/net/http@go1.27.4#Request)）。開くハンドシェイクの確認（[RFC 6455 4.2.1](https://www.rfc-editor.org/rfc/rfc6455#section-4.2.1)）と101の応答も自分で書く |
| 2 クローズコード付きのクローズ | yes。`Conn.Close(StatusGoingAway, reason)`がクローズのハンドシェイクをする。書くのも待つのも5秒が上限である（[Conn.Close](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#Conn.Close)）。ハンドシェイクなしで閉じるのは`Conn.CloseNow`（[Conn.CloseNow](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#Conn.CloseNow)）。`Conn.Close`は合わせて10秒まで待つので、止める処理の上限5秒に合わせるには、上限を過ぎたらTCP接続を閉じる自分のコードが要る。今の`internal/screen/handler.go`は、ハイジャックしたTCP接続を持ち、上限を過ぎたら閉じる | with own code。`Conn.WriteControl`で`FormatCloseMessage(CloseGoingAway, reason)`を送り、相手のクローズを読みループで待つ。`Conn.Close`はクローズを送らずにTCP接続を閉じる（[Conn.WriteControl](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Conn.WriteControl)、[FormatCloseMessage](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#FormatCloseMessage)、[Conn.Close](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Conn.Close)） | with own code。1001と理由を載せたクローズを送り、相手のクローズを読んで待ち、TCP接続を閉じる（[RFC 6455 5.5.1](https://www.rfc-editor.org/rfc/rfc6455#section-5.5.1)、[RFC 6455 7.1.2](https://www.rfc-editor.org/rfc/rfc6455#section-7.1.2)、[RFC 6455 7.4.1](https://www.rfc-editor.org/rfc/rfc6455#section-7.4.1)）。上限は`net.Conn.SetDeadline`で決める（[net.Conn](https://pkg.go.dev/net@go1.27.4#Conn)）。`Server.Shutdown`はハイジャックした接続を閉じないので、今と同じく自分のコードが閉じる（[Server.Shutdown](https://pkg.go.dev/net/http@go1.27.4#Server.Shutdown)） |
| 3 知らせが途絶えたことに気づく | with own code。ブラウザからのデータメッセージは、期限付きのコンテキストを`Conn.Reader`に渡して待つ。コンテキストが終わると、接続を閉じる（[Conn.Reader](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#Conn.Reader)、[conn.goの188行から195行](https://github.com/coder/websocket/blob/v1.8.15/conn.go#L188-L195)）。Godotからのping（`heartbeat_interval`）は、`AcceptOptions.OnPingReceived`で受ける（[AcceptOptions](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#AcceptOptions)、[accept.goの67行から72行](https://github.com/coder/websocket/blob/v1.8.15/accept.go#L67-L72)）。知らせを受けるたびに期限を延ばす処理は、自分で書く | with own code。`Conn.SetReadDeadline`で読みの期限を決め、知らせを受けるたびに延ばす。期限を過ぎた読みはエラーを返す（[Conn.SetReadDeadline](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Conn.SetReadDeadline)）。Godotからのpingは、`Conn.SetPingHandler`で受ける。既定のハンドラーはpongを返す（[Conn.SetPingHandler](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Conn.SetPingHandler)）。期限を延ばす処理は、自分で書く | with own code。知らせを受けるたびに`net.Conn.SetReadDeadline`で読みの期限を延ばす。期限を過ぎた読みはエラーを返す（[net.Conn](https://pkg.go.dev/net@go1.27.4#Conn)）。Godotからのpingには、自分のフレームの読みが同じデータのpongを返す（[RFC 6455 5.5.2](https://www.rfc-editor.org/rfc/rfc6455#section-5.5.2)） |
| 4 どの大きさのメッセージも捨てる | yes。`Conn.SetReadLimit(-1)`で上限を外し、`Conn.Reader`が返す`io.Reader`を`io.Discard`に流す。上限の既定は32768バイトである（[Conn.SetReadLimit](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#Conn.SetReadLimit)、[Conn.Reader](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#Conn.Reader)） | yes。`Conn.NextReader`が返す`io.Reader`を`io.Discard`に流す（[Conn.NextReader](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Conn.NextReader)）。上限は`Conn.SetReadLimit`で決め、既定の0では大きさを確かめない（[Conn.SetReadLimit](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Conn.SetReadLimit)、[conn.goの924行](https://github.com/gorilla/websocket/blob/v1.5.3/conn.go#L924)） | with own code。フレームの頭からペイロードの長さ（最大63ビット）を読み、`io.CopyN`で`io.Discard`に流す（[RFC 6455 5.2](https://www.rfc-editor.org/rfc/rfc6455#section-5.2)、[io.CopyN](https://pkg.go.dev/io@go1.27.4#CopyN)）。メッセージを組み立てないので、大きさの上限は要らない（[RFC 6455 10.4](https://www.rfc-editor.org/rfc/rfc6455#section-10.4)） |
| 5 画面の2つの候補 | yes。kioskブラウザでは、ページを要求の`Host`と同じホストから配るときに限る。ほかのオリジンのページは`AcceptOptions.OriginPatterns`で許す（[AcceptOptions](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#AcceptOptions)）。`Origin`のない要求も受ける（[accept.goの228行から232行](https://github.com/coder/websocket/blob/v1.8.15/accept.go#L228-L232)）。圧縮は既定で`CompressionDisabled`で、permessage-deflateを断る（[CompressionMode](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#CompressionMode)） | yes。kioskブラウザでは、ページを要求の`Host`と同じホストから配るときに限る。ほかのオリジンのページは`Upgrader.CheckOrigin`で許す（[Upgrader](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Upgrader)）。`Origin`のない要求も受ける（[server.goの88行から93行](https://github.com/gorilla/websocket/blob/v1.5.3/server.go#L88-L93)）。圧縮は`Upgrader.EnableCompression`をtrueにしたときだけ受ける（[Upgrader](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Upgrader)） | with own code。HTTP/1.1の開くハンドシェイクだけを受ける。HTTP/2の接続はハイジャックできない（[Hijacker](https://pkg.go.dev/net/http@go1.27.4#Hijacker)）。`Sec-WebSocket-Extensions`を返さなければ、permessage-deflateを断ったことになり、圧縮なしで続く（[RFC 7692 5](https://www.rfc-editor.org/rfc/rfc7692#section-5)）。`Origin`のない要求を受けるかは、自分のコードで決める（[RFC 6455 4.1](https://www.rfc-editor.org/rfc/rfc6455#section-4.1)） |

### 要ること5の、クライアントが送るもの

| クライアント | `Origin` | 拡張 | ping |
|---|---|---|---|
| kioskブラウザ | ブラウザからの要求は`Origin`を必ず含む（[RFC 6455 4.1](https://www.rfc-editor.org/rfc/rfc6455#section-4.1)） | permessage-deflateを`Sec-WebSocket-Extensions`で申し出る（[WHATWG WebSockets、opening handshake](https://websockets.spec.whatwg.org/#websocket-opening-handshake)）。サーバは断ってよく、断れば圧縮なしで続く（[RFC 7692 5](https://www.rfc-editor.org/rfc/rfc7692#section-5)） | スクリプトからpingとpongは使えない（[WHATWG WebSockets、ping and pong frames](https://websockets.spec.whatwg.org/#ping-and-pong-frames)）。受けたpingには、端点がpongを返さなければならない（[RFC 6455 5.5.2](https://www.rfc-editor.org/rfc/rfc6455#section-5.5.2)） |
| Godotの`WebSocketPeer` | 送らない。Godot 4.7.2が送るハンドシェイクを`nc`で受けて確かめた（[#55](https://github.com/cloveclovedev/airship/pull/55)）。足すなら`handshake_headers`を使う（[WebSocketPeer、handshake_headers](https://docs.godotengine.org/en/stable/classes/class_websocketpeer.html#class-websocketpeer-property-handshake-headers)） | 申し出ない。Godot 4.7.2のハンドシェイクに`Sec-WebSocket-Extensions`はない（`nc`で確かめた。[#55](https://github.com/cloveclovedev/airship/pull/55)） | `heartbeat_interval`で、決めた間隔でpingを送る。既定の0では送らない（[WebSocketPeer、heartbeat_interval](https://docs.godotengine.org/en/stable/classes/class_websocketpeer.html#class-websocketpeer-property-heartbeat-interval)） |

## ライブラリの素性

| 項目 | `github.com/coder/websocket` | `github.com/gorilla/websocket` |
|---|---|---|
| 確かめた版 | v1.8.15（2026-06-15）。このページはv1.8.15で比べた。今のコードもv1.8.15を使う（`go.mod`）。モジュールプロキシの版の一覧で最も新しいのは、v1.8.16（2026-12-04）である（[版の一覧](https://proxy.golang.org/github.com/coder/websocket/@v/list)） | v1.5.3（2024-06-14）。モジュールプロキシの版の一覧で最も新しい（[版の一覧](https://proxy.golang.org/github.com/gorilla/websocket/@v/list)） |
| 保守する人 | Coderが保守する。2019年から2024年はnhooyrが作り、保守した（[README](https://github.com/coder/websocket)） | GitHubの組織`gorilla`。v1.4.2（2020-03-19）のリリースノートは、保守する人を探していると書く。そのあと、v1.5.1（2023-11-05、coreydaley）、v1.5.2（2024-06-12、apoorvajagtap）、v1.5.3（2024-06-14、AlexVulaj）が出た。最も新しいリリースはv1.5.3である（[Releases](https://github.com/gorilla/websocket/releases)） |
| ライセンス | ISC（[pkg.go.dev](https://pkg.go.dev/github.com/coder/websocket@v1.8.15)） | BSD-2-Clause（[pkg.go.dev](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3)） |
| `go.mod`に増える依存 | なし。`go.mod`に`require`がない（[go.mod](https://github.com/coder/websocket/blob/v1.8.15/go.mod)） | なし。v1.5.3の`go.mod`に`require`がない（[go.mod](https://github.com/gorilla/websocket/blob/v1.5.3/go.mod)）。`main`の`go.mod`は`golang.org/x/net`を要する（[go.mod](https://github.com/gorilla/websocket/blob/main/go.mod)） |
| 知られている脆弱性 | Goの脆弱性データベースに記録はない（[modules.json](https://vuln.go.dev/index/modules.json)） | GO-2026-6278（マスクのキーに弱い乱数を使う）がv1.5.3に当たる。直した版はタグのない`v1.5.4-0.20240701034025-d67f41855da4`だけである（[GO-2026-6278](https://pkg.go.dev/vuln/GO-2026-6278)）。弱い乱数を使う`newMaskKey`は、クライアントのときだけ呼ばれる（[conn.goの430行から433行](https://github.com/gorilla/websocket/blob/v1.5.3/conn.go#L430-L433)、[conn.goの603行から604行](https://github.com/gorilla/websocket/blob/v1.5.3/conn.go#L603-L604)）。サーバは、送るフレームをマスクしない（[RFC 6455 5.1](https://www.rfc-editor.org/rfc/rfc6455#section-5.1)） |

標準ライブラリだけでは、保守するのはこのリポジトリで、上流はない。自分で書いたWebSocketのコードの脆弱性は、Goの脆弱性データベースにも`govulncheck`にも出ない（[保守する人](standard-library.md#保守する人)）。

## 未確認

- 標準ライブラリだけの候補の未確認（Autobahn|Testsuiteの保守の様子、Godotの`WebSocketPeer`が送る`Sec-WebSocket-Version`）は、[確かめたこと](standard-library.md#確かめたこと)にある

## 未決事項

- 要ること3で、ブラウザがデータメッセージで知らせを送るなら、要ること4（受けたメッセージを捨てる）は変わる。バックエンドは、知らせのメッセージを読む。メッセージの形は、WebSocketのメッセージ（`AIR-DISPLAY-*`）を決めるときに決める
