# WebSocketのライブラリの比較

Status: Draft

画面との接続に要ることを並べ、`github.com/coder/websocket`と`github.com/gorilla/websocket`を、それに照らして比べる。このページは比べるだけで、選ばない。選ぶのはMaintainerである（[未決事項](#未決事項)）。

## 要件

- [デプロイ](../../requirements/deploy/index.md)
  - `AIR-DEPLOY-003` 終了シグナルで止まる

## 全体像

[ソースコード全体構成](../../architecture/overview.md)の`internal/screen`にあたる。今のコードは`github.com/coder/websocket` v1.8.15を仮に使っている（`internal/screen/handler.go`）。

## 画面との接続に要ること

| 番号 | 要ること | 出どころ |
|---|---|---|
| 1 | `Origin`を確かめて接続を受ける。ほかのオリジンからの接続は断る | [ソースコード全体構成](../../architecture/overview.md)の表、`internal/screen`の行 |
| 2 | 終了シグナルを受けたら、ステータスを付けたクローズで接続を閉じる | [デプロイ](../../requirements/deploy/index.md)の`AIR-DEPLOY-003`。[ソースコード全体構成](../../architecture/overview.md)の表、`internal/screen`の行（ステータス1001、going away） |
| 3 | 画面が止まったことに気づく（画面が生きていることの知らせ） | [技術要素](../../requirements/technology.md)の「使う技術」、「監視と通知」の行 |
| 4 | どの大きさのメッセージも、メモリに溜めずに捨てる | [ソースコード全体構成](../../architecture/overview.md)の表、`internal/screen`の行（受けたメッセージは捨てる） |
| 5 | 画面の2つの候補（kioskブラウザ、Godotの`WebSocketPeer`）の両方とつながる | [技術要素](../../requirements/technology.md)の「構成」と「画面の技術の選び方」の「候補」 |

## 比べた結果

各セルは「yes」（ライブラリの機能だけでできる）、「no」（できない）、「with own code」（ライブラリの機能に自分のコードを足せばできる）のどれかである。関数とオプション、それを示す公式のページを添える。

| 要ること | `github.com/coder/websocket` v1.8.15 | `github.com/gorilla/websocket` v1.5.3 |
|---|---|---|
| 1 `Origin`の確認 | yes。`Accept`は既定でほかのオリジンを断る。許すオリジンは`AcceptOptions.OriginPatterns`で足す（[Accept](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#Accept)、[AcceptOptions](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#AcceptOptions)） | yes。`Upgrader.CheckOrigin`が`nil`なら、`Origin`のホストが`Host`と違うときにハンドシェイクを断る（[Origin Considerations](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#hdr-Origin_Considerations)、[Upgrader](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Upgrader)） |
| 2 ステータス付きのクローズ | yes。`Conn.Close(StatusGoingAway, reason)`がクローズのハンドシェイクをする。書くのも待つのも5秒が上限である（[Conn.Close](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#Conn.Close)）。ハンドシェイクなしで閉じるのは`Conn.CloseNow`（[Conn.CloseNow](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#Conn.CloseNow)） | with own code。`Conn.WriteControl`で`FormatCloseMessage(CloseGoingAway, reason)`を送り、相手のクローズを読みループで待つ。`Conn.Close`はクローズを送らずにTCP接続を閉じる（[Conn.WriteControl](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Conn.WriteControl)、[FormatCloseMessage](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#FormatCloseMessage)、[Conn.Close](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Conn.Close)） |
| 3 画面が止まったことに気づく | with own code。`Conn.Ping`はpingを送ってpongを待つ。`Conn.Reader`と並行して呼ぶ必要がある。一定の間隔で呼ぶ処理は自分で書く（[Conn.Ping](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#Conn.Ping)） | with own code。`Conn.WriteControl`で`PingMessage`を送り、`Conn.SetPongHandler`で`Conn.SetReadDeadline`を延ばす。既定のpongのハンドラーは何もしない（[Conn.WriteControl](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Conn.WriteControl)、[Conn.SetPongHandler](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Conn.SetPongHandler)、[Conn.SetReadDeadline](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Conn.SetReadDeadline)） |
| 4 どの大きさのメッセージも捨てる | yes。`Conn.SetReadLimit(-1)`で上限を外し、`Conn.Reader`が返す`io.Reader`を`io.Discard`に流す。上限の既定は32768バイトである（[Conn.SetReadLimit](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#Conn.SetReadLimit)、[Conn.Reader](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#Conn.Reader)） | yes。`Conn.NextReader`が返す`io.Reader`を`io.Discard`に流す（[Conn.NextReader](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Conn.NextReader)）。上限は`Conn.SetReadLimit`で決め、既定の0では大きさを確かめない（[Conn.SetReadLimit](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Conn.SetReadLimit)、[conn.goの924行](https://github.com/gorilla/websocket/blob/v1.5.3/conn.go#L924)） |
| 5 画面の2つの候補 | yes。`Origin`のない要求も受ける（[accept.goの228行から232行](https://github.com/coder/websocket/blob/v1.8.15/accept.go#L228-L232)）。圧縮は既定で`CompressionDisabled`で、permessage-deflateを断る（[CompressionMode](https://pkg.go.dev/github.com/coder/websocket@v1.8.15#CompressionMode)） | yes。`Origin`のない要求も受ける（[server.goの88行から93行](https://github.com/gorilla/websocket/blob/v1.5.3/server.go#L88-L93)）。圧縮は`Upgrader.EnableCompression`をtrueにしたときだけ受ける（[Upgrader](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3#Upgrader)） |

### 要ること5の、クライアントが送るもの

| クライアント | `Origin` | 拡張 | ping |
|---|---|---|---|
| kioskブラウザ | ブラウザからの要求は`Origin`を必ず含む（[RFC 6455 4.1](https://www.rfc-editor.org/rfc/rfc6455#section-4.1)） | permessage-deflateを`Sec-WebSocket-Extensions`で申し出る（[WHATWG WebSockets、opening handshake](https://websockets.spec.whatwg.org/#websocket-opening-handshake)）。サーバは断ってよく、断れば圧縮なしで続く（[RFC 7692 5](https://www.rfc-editor.org/rfc/rfc7692#section-5)） | スクリプトからpingとpongは使えない（[WHATWG WebSockets、ping and pong frames](https://websockets.spec.whatwg.org/#ping-and-pong-frames)）。受けたpingには、端点がpongを返さなければならない（[RFC 6455 5.5.2](https://www.rfc-editor.org/rfc/rfc6455#section-5.5.2)） |
| Godotの`WebSocketPeer` | 未確認。ページに`Origin`の記述はない。足すなら`handshake_headers`を使う（[WebSocketPeer、handshake_headers](https://docs.godotengine.org/en/stable/classes/class_websocketpeer.html#class-websocketpeer-property-handshake-headers)） | 未確認。ページに拡張と圧縮の記述はない | `heartbeat_interval`で、決めた間隔でpingを送る。既定の0では送らない（[WebSocketPeer、heartbeat_interval](https://docs.godotengine.org/en/stable/classes/class_websocketpeer.html#class-websocketpeer-property-heartbeat-interval)） |

## ライブラリの素性

| 項目 | `github.com/coder/websocket` | `github.com/gorilla/websocket` |
|---|---|---|
| 確かめた版 | v1.8.15（2026-06-15）。モジュールプロキシの版の一覧で最も新しい（[版の一覧](https://proxy.golang.org/github.com/coder/websocket/@v/list)） | v1.5.3（2024-06-14）。モジュールプロキシの版の一覧で最も新しい（[版の一覧](https://proxy.golang.org/github.com/gorilla/websocket/@v/list)） |
| 保守する人 | Coderが保守する。2019年から2024年はnhooyrが作り、保守した（[README](https://github.com/coder/websocket)） | GitHubの組織`gorilla`。v1.4.2のリリースノートは、保守する人を探していると書く（[Releases](https://github.com/gorilla/websocket/releases)） |
| ライセンス | ISC（[pkg.go.dev](https://pkg.go.dev/github.com/coder/websocket@v1.8.15)） | BSD-2-Clause（[pkg.go.dev](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3)） |
| `go.mod`に増える依存 | なし。`go.mod`に`require`がない（[go.mod](https://github.com/coder/websocket/blob/v1.8.15/go.mod)） | なし。v1.5.3の`go.mod`に`require`がない（[go.mod](https://github.com/gorilla/websocket/blob/v1.5.3/go.mod)）。`main`の`go.mod`は`golang.org/x/net`を要する（[go.mod](https://github.com/gorilla/websocket/blob/main/go.mod)） |
| 知られている脆弱性 | Goの脆弱性データベースに記録はない（[modules.json](https://vuln.go.dev/index/modules.json)） | GO-2026-6278（マスクのキーに弱い乱数を使う）がv1.5.3に当たる。直した版はタグのない`v1.5.4-0.20240701034025-d67f41855da4`だけである（[GO-2026-6278](https://pkg.go.dev/vuln/GO-2026-6278)） |

## 未確認

- Godotの`WebSocketPeer`が、ハンドシェイクで`Origin`を送るか。公式のクラスリファレンスに記述がない
- Godotの`WebSocketPeer`が、permessage-deflateなどの拡張を申し出るか。公式のクラスリファレンスに記述がない
- GO-2026-6278が、サーバとして使うairshipに影響するか。公式のページは影響する関数を並べるだけで、サーバでの影響を書いていない

## 未決事項

- どのやり方を使うかは、Maintainerが決める。決めたことと理由は、Maintainerが[技術要素](../../requirements/technology.md)に書く（[#26](https://github.com/cloveclovedev/airship/issues/26)）
- 3つ目の候補「標準ライブラリだけ」は、別のIssue（[#25](https://github.com/cloveclovedev/airship/issues/25)）がこのページに足す
