# ドキュメントサイトの設計

Status: Approved

要件文書、設計文書、要件の進捗を載せたサイトを、どこでビルドし、どこから配り、誰が開けるかを決める。p-switchの[ドキュメントサイトの設計](https://github.com/mkuri/p-switch/blob/main/docs/ja/designs/docs-site/index.md)と同じ形にする。

## 要件

- [ドキュメントサイト](../../requirements/docs/index.md)
  - `AIR-DOCS-001` ドキュメントサイトはtailnetの中からだけ開く
  - `AIR-DOCS-002` ドキュメントサイトは自動で更新される

## 全体像

この設計は[ソースコード全体構成](../../architecture/overview.md)のGoのパッケージにはあたらない。関わるのは、このリポジトリのGitHub Actionsのワークフローと、home-infraである。サイトのテンプレートは、ワークフローが`cumin-trace site`でcumin-traceのバイナリから`.cumin-trace/site/`に書き出す。

![ドキュメントサイトのビルドと配信](docs-site-flow.svg)

図の元ファイル: [docs-site-flow.puml](docs-site-flow.puml)

## 決めたこと

### ホームサーバのCaddyから、tailnetの中にだけ配る

サイトは、ホームサーバのCaddyが静的なファイルとして配る。開けるのは、tailnetの中の端末だけである。

- 理由: p-switch、press-start、home-infraのサイトと同じ仕組みで配れる。文書をホームサーバの外に置かず、新しく信頼する相手が増えない
- 採らなかった案: Cloudflare Workersの静的アセットとCloudflare Access、GitHub Pages。理由はp-switchの設計と同じである

### ドキュメントサイトは、アプリとは別のホスト名にする

サイトは`docs.airship.home.mkuri.dev`で配る。サイトの`base`は`/`のままにする。

- 理由: 画面より先に、文書だけを配り始められる。サイトのURLにパスの前置きが要らない。home-infraのほかのサイト（`docs.<アプリ>.home.mkuri.dev`）と同じ並びにする

### ビルドはGitHub Actionsで行い、ホームサーバは出来上がったファイルを取るだけにする

`cumin-trace site`のワークフローが`main`へのpushのたびと1日に1回、サイトをビルドする。このワークフローの最後に、ビルドしたファイルをアーティファクトとして置く手順を足す。ホームサーバは最も新しい成功した実行のアーティファクトを取ってきて配る。

アーティファクトは`site`という名前で置き、7日で消えるようにする。ビルドは1日に1回なので、前のバージョンに戻すには1週間分で足りる。

- 理由: ホームサーバにNode.js、`cumin-trace`、ビルド用のクローンを置かずに済む。p-switchと同じ形なので、home-infraのスクリプトを使い回せる

### 新しいバージョンへの切り替えは、home-infraのサイトと同じにする

ホームサーバは取ってきたファイルを`releases/<時刻>-<コミット>/`に置き、トップページがあることを確かめてから、`current`のシンボリックリンクを向け直す。途中で失敗したら、`current`は前のバージョンを指したままにする（`AIR-DOCS-002`）。

### このリポジトリとhome-infraの分担

| 持つもの | リポジトリ |
|---|---|
| ビルドのワークフロー、アーティファクト | airship |
| アーティファクトを取るスクリプトとタイマー、トークンの保管、Caddyのサイトの定義、DNSのレコード、失敗の知らせ | home-infra |

## 未決事項

- アーティファクトを取るトークン。home-infraは持ち主ごとにトークンを持つ（`github_actions_read_token_<owner>`）。airshipの持ち主は`cloveclovedev`なので、p-switchとは別に、`cloveclovedev`のトークンが要る。organizationがfine-grainedのトークンを許しているかも含めて、home-infraの側で決める
