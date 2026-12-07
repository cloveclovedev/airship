# 候補「標準ライブラリだけ」

[WebSocketのライブラリの比較](index.md) の細部。

Goの標準ライブラリにWebSocketはない。この候補では、バックエンドが`net/http`のハイジャックの上に、RFC 6455を自分で書く。このページは、自分で書く部分、書かない部分、試験のしかた、保守する人を並べる。Maintainerは`github.com/coder/websocket`を選んだ（[技術要素](../../requirements/technology.md)の表「使う技術」の「WebSocketのライブラリ」の行）。このページは、この候補を選んだときにかかることを残す。

「要ること」の番号は、[画面との接続に要ること](index.md#画面との接続に要ること)の番号である。節の番号は、[RFC 6455](https://www.rfc-editor.org/rfc/rfc6455)の節である。

## ハイジャックで変わること

- `http.ResponseController.Hijack`は、TCP接続（`net.Conn`）と`bufio.ReadWriter`を返す。そのあと、`net/http`は接続に何もしない。読み書きと閉じることは、バックエンドの受け持ちになる（[Hijacker](https://pkg.go.dev/net/http@go1.27.4#Hijacker)、[ResponseController.Hijack](https://pkg.go.dev/net/http@go1.27.4#ResponseController.Hijack)）
- 返る`bufio.Reader`には、まだ読んでいないクライアントのデータが残っていることがある。フレームは、この`bufio.Reader`から読む。返る`net.Conn`には、読み書きの期限がすでに付いていることがある（[Hijacker](https://pkg.go.dev/net/http@go1.27.4#Hijacker)）
- HTTP/2の接続はハイジャックできない（[Hijacker](https://pkg.go.dev/net/http@go1.27.4#Hijacker)）。開くハンドシェイクは、HTTP/1.1以上の`GET`である（[4.1](https://www.rfc-editor.org/rfc/rfc6455#section-4.1)）
- `Server.Shutdown`は、ハイジャックした接続を閉じず、待たない（[Server.Shutdown](https://pkg.go.dev/net/http@go1.27.4#Server.Shutdown)）。今の`internal/screen/handler.go`の`hijackWriter`と`Handler.Close`は、すでにハイジャックした接続を持ち、止める処理の上限を過ぎたら閉じる。この候補でも同じ形を使う

## 自分で書く部分

| 番号 | 部分 | 節 | 求める要ること |
|---|---|---|---|
| W1 | 開くハンドシェイクを確かめる。`GET`、HTTP/1.1以上、`Host`、値が`websocket`の`Upgrade`、トークン`Upgrade`を含む`Connection`、16バイトをbase64にした`Sec-WebSocket-Key`。`Connection`はコンマで区切ったトークンの並びとして読む（例: `keep-alive, Upgrade`）。`Upgrade`と`Connection`の値は、ASCIIの大文字と小文字を区別せずに比べる。満たさない要求には400を返す。`Sec-WebSocket-Version`はW3が確かめる | [4.2.1](https://www.rfc-editor.org/rfc/rfc6455#section-4.2.1) | 1、5 |
| W2 | `Origin`を確かめる。許さないオリジンには403を返す | [4.2.2](https://www.rfc-editor.org/rfc/rfc6455#section-4.2.2)の手順4（`/origin/`）、[10.2](https://www.rfc-editor.org/rfc/rfc6455#section-10.2) | 1 |
| W3 | `Sec-WebSocket-Version`がないか13でなければ、426と`Sec-WebSocket-Version: 13`を返す | [4.2.2](https://www.rfc-editor.org/rfc/rfc6455#section-4.2.2)の手順4（`/version/`）、[4.4](https://www.rfc-editor.org/rfc/rfc6455#section-4.4) | 5 |
| W4 | 101を返す。`Sec-WebSocket-Accept`は、`Sec-WebSocket-Key`にGUID（`258EAFA5-E914-47DA-95CA-C5AB0DC85B11`）を足し、SHA-1をとってbase64にした値である。`crypto/sha1`と`encoding/base64`で作る。拡張とサブプロトコルは返さない | [4.2.2](https://www.rfc-editor.org/rfc/rfc6455#section-4.2.2)の手順5、[9.1](https://www.rfc-editor.org/rfc/rfc6455#section-9.1) | 1、5 |
| W5 | フレームの頭を読む。FIN、RSV1からRSV3、オペコード、MASK、ペイロードの長さ（7ビット、7+16ビット、7+64ビット）。拡張がないのでRSVは0でなければならない。64ビットの長さの最上位ビットは0でなければならない。知らないオペコードは誤りである | [5.2](https://www.rfc-editor.org/rfc/rfc6455#section-5.2) | 2、3、4 |
| W6 | マスクのないフレームを受けたら、接続を閉じる。送るフレームはマスクしない | [5.1](https://www.rfc-editor.org/rfc/rfc6455#section-5.1) | 4 |
| W7 | マスクを外す。i番目のバイトに、マスクのキーの（i MOD 4）番目のバイトをXORする。クローズの本文、pingのデータ、テキストのUTF-8の確認に要る | [5.3](https://www.rfc-editor.org/rfc/rfc6455#section-5.3) | 2、3 |
| W8 | 断片化したメッセージを読む。続きのフレーム（オペコード0x0）の間に、control frameが入ってよい。前のメッセージが終わらないうちの新しいデータフレームと、始まりのない続きのフレームは誤りである | [5.4](https://www.rfc-editor.org/rfc/rfc6455#section-5.4) | 3、4 |
| W9 | control frame（close、ping、pong）のペイロードは125バイト以下で、断片化しない。満たさないフレームは誤りである | [5.5](https://www.rfc-editor.org/rfc/rfc6455#section-5.5) | 2、3 |
| W10 | pingを受けたら、同じデータのpongを返す。クローズを受けたあとは返さない。受けたpongは捨てる | [5.5.2](https://www.rfc-editor.org/rfc/rfc6455#section-5.5.2)、[5.5.3](https://www.rfc-editor.org/rfc/rfc6455#section-5.5.3) | 3、5 |
| W11 | データメッセージ（テキスト、バイナリ）を読み捨てる。ペイロードの長さぶんを`io.CopyN`で`io.Discard`に流し、メモリに溜めない。メッセージを組み立てないので、メッセージの大きさの上限は要らない | [5.6](https://www.rfc-editor.org/rfc/rfc6455#section-5.6)、[6.2](https://www.rfc-editor.org/rfc/rfc6455#section-6.2)、[10.4](https://www.rfc-editor.org/rfc/rfc6455#section-10.4) | 4 |
| W12 | テキストのメッセージが正しいUTF-8かを、流しながら確かめる。`unicode/utf8`を使い、フレームの境目で割れた文字を次のフレームにつなぐ。誤りなら1007で接続を失敗させる | [8.1](https://www.rfc-editor.org/rfc/rfc6455#section-8.1)、[5.6](https://www.rfc-editor.org/rfc/rfc6455#section-5.6) | 3（知らせをデータメッセージで読むとき） |
| W13 | クローズのハンドシェイク。止めるときは、1001と理由を載せたクローズを送り、相手のクローズを待ち、TCP接続を閉じる。相手が先にクローズを送ったら、クローズを返す。受けたクローズの本文は、空か、2バイト以上である。2バイト以上なら、2バイトのクローズコードとUTF-8の理由である。空の本文は、クローズコードのないクローズ（1005として扱う）である。1バイトの本文と使えないクローズコードは1002で、UTF-8の誤った理由は1007で、接続を失敗させる | [5.5.1](https://www.rfc-editor.org/rfc/rfc6455#section-5.5.1)、[7.1.1](https://www.rfc-editor.org/rfc/rfc6455#section-7.1.1)、[7.1.2](https://www.rfc-editor.org/rfc/rfc6455#section-7.1.2)、[7.1.5](https://www.rfc-editor.org/rfc/rfc6455#section-7.1.5)、[7.4.1](https://www.rfc-editor.org/rfc/rfc6455#section-7.4.1)、[7.4.2](https://www.rfc-editor.org/rfc/rfc6455#section-7.4.2) | 2 |
| W14 | 接続を失敗させる。W5からW13の誤りでは、1002（UTF-8の誤りでは1007）のクローズを送り、TCP接続を閉じる。誤ったデータは処理しない | [7.1.7](https://www.rfc-editor.org/rfc/rfc6455#section-7.1.7)、[10.7](https://www.rfc-editor.org/rfc/rfc6455#section-10.7) | 1から5 |
| W15 | Autobahn|Testsuiteの試験だけで使うエコーハンドラ。受けたデータメッセージを組み立て、同じオペコードの1つのフレームで送り返す。W12を常に有効にする。試験のファイルに置き、本番のハンドラには入れない | [5.6](https://www.rfc-editor.org/rfc/rfc6455#section-5.6)、[6.1](https://www.rfc-editor.org/rfc/rfc6455#section-6.1) | 全体の確認（[試験のしかた](#試験のしかた)） |

W12について。[8.1](https://www.rfc-editor.org/rfc/rfc6455#section-8.1)は、バイト列をUTF-8として読む端点に、誤りで接続を失敗させることを求める。今のバックエンドは受けたメッセージを読まずに捨てるので、確かめなくても8.1には反しない。知らせをデータメッセージで読むなら、W12が要る（[未決事項](index.md#未決事項)）。

RFC 6455の外で、次も自分で書く。

- 期限: 知らせを受けるたびに`net.Conn.SetReadDeadline`で読みの期限を延ばす。クローズを書くときと待つときは、`net.Conn.SetDeadline`で上限を決める（[net.Conn](https://pkg.go.dev/net@go1.27.4#Conn)）
- 開いている接続の一覧と、止めるときに全部を閉じる処理。今の`Handler.Close`にある

## 書かない部分

| 部分 | 節 | 理由 |
|---|---|---|
| クライアントの側。開くハンドシェイクを送ること、マスクのキーを作ること | [4.1](https://www.rfc-editor.org/rfc/rfc6455#section-4.1)、[5.3](https://www.rfc-editor.org/rfc/rfc6455#section-5.3)、[10.3](https://www.rfc-editor.org/rfc/rfc6455#section-10.3) | バックエンドはサーバだけである |
| 本番のハンドラがデータメッセージを送ること。送る側の断片化 | [5.4](https://www.rfc-editor.org/rfc/rfc6455#section-5.4)、[5.6](https://www.rfc-editor.org/rfc/rfc6455#section-5.6)、[6.1](https://www.rfc-editor.org/rfc/rfc6455#section-6.1) | 今のバックエンドは、画面にメッセージを送らない。送るのは、試験だけのエコーハンドラ（W15）である。エコーハンドラは断片化せずに送る。メッセージの形は、WebSocketのメッセージ（`AIR-DISPLAY-*`）を決めるときに決める |
| pingを送ること | [5.5.2](https://www.rfc-editor.org/rfc/rfc6455#section-5.5.2) | バックエンドからのpingでは、要ること3を確かめられない（[比べた結果](index.md#比べた結果)） |
| 拡張（permessage-deflateなど） | [9](https://www.rfc-editor.org/rfc/rfc6455#section-9)、[RFC 7692](https://www.rfc-editor.org/rfc/rfc7692) | サーバが拡張を返さなければ、圧縮なしで続く（[RFC 7692 5](https://www.rfc-editor.org/rfc/rfc7692#section-5)）。拡張がないので、RSVは常に0である（W5） |
| サブプロトコル（`Sec-WebSocket-Protocol`） | [1.9](https://www.rfc-editor.org/rfc/rfc6455#section-1.9) | 5つの要ることのどれも求めない |
| 13以外の版 | [4.4](https://www.rfc-editor.org/rfc/rfc6455#section-4.4) | RFC 6455のクライアントは、版13を送らなければならない（[4.1](https://www.rfc-editor.org/rfc/rfc6455#section-4.1)） |
| TLS（`wss`） | [10.6](https://www.rfc-editor.org/rfc/rfc6455#section-10.6) | TLSは`http.Server`が受け持つ（[Server.ServeTLS](https://pkg.go.dev/net/http@go1.27.4#Server.ServeTLS)）。WebSocketのコードは、ハイジャックで受けた`net.Conn`を、TLSの有無によらず同じに読む |
| クライアントの認証 | [10.5](https://www.rfc-editor.org/rfc/rfc6455#section-10.5) | 5つの要ることのどれも求めない |

## 試験のしかた

試験は、Goの`testing`と`net/http/httptest`で書く。`httptest.NewServer`でハンドラを動かし、試験がTCP接続にバイト列を書いて、返るバイト列を確かめる（[testing](https://pkg.go.dev/testing@go1.27.4)、[httptest.NewServer](https://pkg.go.dev/net/http/httptest@go1.27.4#NewServer)）。フレームの頭の読みには、ファジングの試験も書く（[Go Fuzzing](https://go.dev/doc/security/fuzz/)）。

| 部分 | 試験が確かめること |
|---|---|
| W1 | 足りないヘッダや誤ったヘッダの要求に、400が返る。`Connection: keep-alive, Upgrade`と、大文字と小文字の違う`Upgrade: WebSocket`の要求に、101が返る |
| W3 | `Sec-WebSocket-Version`のない要求と`Sec-WebSocket-Version: 8`の要求に、426と`Sec-WebSocket-Version: 13`が返る |
| W2 | 許さないオリジンに403が返り、許すオリジンに101が返る |
| W4 | `Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==`に、`Sec-WebSocket-Accept: s3pPLMBiTxaQ9kYGzzhZRbK+xOo=`が返る。この値はRFCの例である（[1.3](https://www.rfc-editor.org/rfc/rfc6455#section-1.3)） |
| W5、W6、W8、W9 | 誤ったフレーム（RSVが1、知らないオペコード、マスクなし、126バイトのping、始まりのない続き）に、1002のクローズが返り、接続が閉じる。正しいフレームは読める。ファジングで、どの入力でもpanicしない |
| W7 | RFCの例のマスクした「Hello」が、マスクを外すと「Hello」になる（[5.7](https://www.rfc-editor.org/rfc/rfc6455#section-5.7)） |
| W10 | 試験が自分で作ったマスクしたpingに、マスクのない同じデータのpongが返る |
| W11 | 大きなペイロードを`io.Reader`で作って流す。`testing.Benchmark`の結果の`AllocedBytesPerOp`で数えた割り当てのバイト数が、ペイロードの長さ（例: 1 MiBと1 GiB）によらず同じである（[BenchmarkResult.AllocedBytesPerOp](https://pkg.go.dev/testing@go1.27.4#BenchmarkResult.AllocedBytesPerOp)）。割り当ての回数ではなくバイト数を数えるので、長さぶんを1回で割り当てるコードは落ちる |
| W12 | 文字がフレームの境目で割れた正しいUTF-8を受ける。誤ったUTF-8には1007のクローズが返る |
| W13 | `Handler.Close`で、1001と理由のクローズが届く。クライアントがクローズを返すと、TCP接続が閉じる。返さないときは、上限で閉じる。クライアントが先にクローズを送ると、クローズが返る。本文が空のクローズにもクローズが返る。1バイトの本文には1002、UTF-8の誤った理由には1007のクローズが返る |
| W14 | W5、W6、W8、W9、W12の試験で、クローズのあとにTCP接続が閉じる |

全体は、次の2つで確かめる。

- Autobahn|Testsuiteの`fuzzingclient`を、エコーハンドラ（W15）に向けて動かす。`fuzzingclient`は、送ったメッセージが同じ形で返ることを確かめるので、読み捨てる本番のハンドラには向けられない。エコーハンドラは、W1からW14の同じコードの上で動く。フレーム、pingとpong、RSV、オペコード、断片化、UTF-8、クローズの試験がある（[Autobahn|Testsuite](https://github.com/crossbario/autobahn-testsuite)）。圧縮の試験（12、13）は、拡張を書かないので外す。CIで動かすには、`.github/workflows`の変更が要る
- 本物のクライアントでつなぐ。kioskブラウザにはChrome、Godotには`WebSocketPeer`を使う（[WebSocketPeer](https://docs.godotengine.org/en/stable/classes/class_websocketpeer.html)）

## 保守する人

このリポジトリが保守する。上流はない。誤りを直すのは、このリポジトリの変更だけである。ライブラリと違い、ほかの利用者が見つけた誤りは届かない。

保守する人は、次に従う。

- RFC 6455の更新と正誤表を見る。RFC 6455は、RFC 7936、RFC 8307、RFC 8441に更新されている（[RFC 6455の情報](https://www.rfc-editor.org/info/rfc6455)、[正誤表](https://www.rfc-editor.org/errata/rfc6455)）
- `net/http`、`crypto/sha1`、`unicode/utf8`の脆弱性は、Goのマイナーリリースで直る。Goのセキュリティの方針に従い、`go.mod`のGoを新しくする（[Go Security Policy](https://go.dev/doc/security/policy)）。Goの各メジャーリリースは、新しいメジャーリリースが2つ出るまで直される（[Release Policy](https://go.dev/doc/devel/release#policy)）
- `govulncheck`は、標準ライブラリの知られている脆弱性を見つける。自分で書いたWebSocketのコードの脆弱性は、Goの脆弱性データベースに載らない（[Go Vulnerability Management](https://go.dev/doc/security/vuln/)）
- [10](https://www.rfc-editor.org/rfc/rfc6455#section-10)のセキュリティの節を満たし続ける。`Origin`の確認（10.2）、誤ったデータの扱い（10.7）を変えるときは、W2とW14の試験を足す
- Goを新しくしたときは、Autobahn|Testsuiteと本物のクライアントで確かめ直す

## 確かめたこと

- バージョン: Go 1.27.4（`go.mod`）。RFC 6455（2011年12月）
- 公式ページ: [RFC 6455](https://www.rfc-editor.org/rfc/rfc6455)の4.1、4.2.1、4.2.2、4.4、5.1から5.7、7.1、7.4、8.1、9.1、10。[net/httpのHijacker](https://pkg.go.dev/net/http@go1.27.4#Hijacker)、[ResponseController.Hijack](https://pkg.go.dev/net/http@go1.27.4#ResponseController.Hijack)、[Server.Shutdown](https://pkg.go.dev/net/http@go1.27.4#Server.Shutdown)。[RFC 7692 5](https://www.rfc-editor.org/rfc/rfc7692#section-5)
- 手元の実行: なし。この候補のコードは、試しにも書いていない
- 未確認: Autobahn|Testsuiteの今の保守の様子と、使えるDockerイメージ。Godotの`WebSocketPeer`が送る`Sec-WebSocket-Version`（公式のクラスリファレンスに記述がない）
