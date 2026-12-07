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
- 各機能のパッケージは、`main.go`から受け取った`ServeMux`に自分のエンドポイントを登録する
- `main.go`は、設定を読み、ポートを開き、すべてのエンドポイントを登録したあと、HTTPを受け始める直前の1か所で`internal/health`に準備完了の印をつける。そのため、`/readyz`が成功すれば、`/ws`も接続を受けられる
- 画面は、HTTPと同じポートの`/ws`にWebSocketでつながる

<!-- 1つのパッケージを1行に書く。「設計」には、そのパッケージを持つ設計文書へのリンクを書く。設計文書がなければ「なし」と書く。 -->

| パッケージ | 役割 | 設計 |
|---|---|---|
| `cmd/airship` | バックエンドのバイナリ。フラグ`-config`の設定ファイルを読み、依存を組み立て、設定のポートでHTTPを受ける | なし |
| `internal/core/config` | 設定。TOMLファイルからポート（`port`）を読む。環境変数`AIRSHIP_PORT`があれば、ポートを上書きする。ポートが1から65535の外なら、ファイルか環境変数を名指しして失敗する。ファイルに知らないキーがあれば、ファイルを名指しして失敗する | なし |
| `internal/health` | ヘルスチェック。`GET /livez`は、プロセスが動いている間、成功を返す。`GET /readyz`は、準備完了の印がつくまで503を返し、ついてから200を返す | なし |
| `internal/screen` | 画面との接続。`GET /ws`をWebSocketに切り替え、画面が閉じるまで接続を保つ。まだメッセージを送らず、受けたメッセージは捨てる。ほかのオリジンからの接続は断る。WebSocketには`github.com/coder/websocket`を使う | なし |
