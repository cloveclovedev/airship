# ソースコード全体構成

<!-- このプロダクトのコードの地図である。機能ごとの設計文書の全体像は、このページを指す。 -->

<!-- コードの全体を図で示す。図は PlantUML で書き、このページと同じディレクトリに overview.puml と描画した overview.svg を置き、次の2行で示す。図のラベルは英語で書く。

![パッケージ](overview.svg)

図の元ファイル: [overview.puml](overview.puml)

-->

![パッケージ](overview.svg)

図の元ファイル: [overview.puml](overview.puml)

- バックエンドは1つのバイナリ`cmd/airship`である。`main.go`が依存を組み立て、`net/http`の`ServeMux`でHTTPを受ける
- `main.go`は、HTTPを受ける前に`internal/core/config`で設定ファイル（TOML、既定は`config/airship.toml`）を読む。読めなければ、0以外の終了コードで止まる
- 各機能のパッケージは、`main.go`から受け取った`ServeMux`に自分のエンドポイントを登録する

<!-- 1つのパッケージを1行に書く。「設計」には、そのパッケージを持つ設計文書へのリンクを書く。設計文書がなければ「なし」と書く。 -->

| パッケージ | 役割 | 設計 |
|---|---|---|
| `cmd/airship` | バックエンドのバイナリ。フラグ`-config`の設定ファイルを読み、依存を組み立て、設定のポートでHTTPを受ける | なし |
| `internal/core/config` | 設定。TOMLファイルからポート（`port`）を読む。環境変数`AIRSHIP_PORT`があれば、ポートを上書きする。ポートが1から65535の外なら、ファイルか環境変数を名指しして失敗する | なし |
| `internal/health` | ヘルスチェック。`GET /livez`は、プロセスが動いている間、成功を返す | なし |
