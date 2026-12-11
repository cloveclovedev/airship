# 本番のデプロイの設計

Status: Draft

ホームサーバでairshipのバックエンドを動かす、ホームサーバ用のComposeの定義`deploy/compose.yaml`を決める。デプロイのワークフローとの取り決めと、home-infraのふつうの形との違いも、ここに書く。デプロイのワークフローはあとからMaintainerの側が足すので、取り決めをこのページに残す。

## 要件

- [デプロイ](../../requirements/deploy/index.md)
  - `AIR-DEPLOY-001` イメージはCIで作る
  - `AIR-DEPLOY-002` home-infraが決めたユーザーで動く
- [セキュリティ](../../requirements/security/index.md)
  - `AIR-SECURITY-001` 画面はホームサーバの中からだけ開ける

## 全体像

この設計は[ソースコード全体構成](../../architecture/overview.md)のGoのパッケージにはあたらない。関わるのは、リポジトリの直下の`Dockerfile`、`deploy/compose.yaml`、`scripts/deploy-check.sh`と、home-infraのデプロイの手順である。取得と入れ替えの手順はhome-infraが持つ（[個人プロダクトのデプロイ](https://github.com/mkuri/home-infra/blob/main/docs/designs/host/app-deployment.md)）。

![本番のデプロイ](deploy-flow.svg)

図の元ファイル: [deploy-flow.puml](deploy-flow.puml)

## 決めたこと

### デプロイのワークフローとの取り決め

デプロイのワークフローとこのリポジトリは、次の3つで結ばれる。変えるときは、Maintainerと決める。

| 取り決め | 値 |
|---|---|
| ホームサーバ用のComposeの定義 | `deploy/compose.yaml` |
| イメージの元 | リポジトリの直下の`Dockerfile` |
| Composeの定義の中のイメージの名前 | `${AIRSHIP_IMAGE}` |

ワークフローは`Dockerfile`からイメージを作り、`docker save`したイメージと`deploy/compose.yaml`を成果物に置く。リポジトリの直下の`compose.yaml`は、ローカルで動かすためのもの（`AIR-DEPLOY-004`）として残す。

### home-infraのデプロイの手順との取り決め

home-infraのデプロイの手順は、次の変数とファイルの名前で`deploy/compose.yaml`を動かす。名前を変えると次のデプロイが失敗するので、変えるときはMaintainerと決める。

| 名前 | 意味 |
|---|---|
| `AIRSHIP_IMAGE` | バックエンドのイメージ。ホームサーバに読み込み済みのもの |
| `APP_LOOPBACK_PORT` | `127.0.0.1`の上のホスト側のポート |
| `APP_UID`、`APP_GID` | バックエンドを動かすUIDとGID |
| `APP_SECRETS_DIR` | ファイル`healthchecks_ping_key`を置くディレクトリ |
| `WEB_CGROUP_PARENT` | cgroupの親。なければ空 |
| `healthchecks_ping_key` | `APP_SECRETS_DIR`の中の、ping keyのファイルの名前 |

home-infraは、次の3つにも頼っている（[home-infra#263](https://github.com/mkuri/home-infra/issues/263)）。変えると机のディスプレイに画面が出なくなるので、変えるときはMaintainerと決め、home-infraに知らせる。

| 取り決め | 値 |
|---|---|
| Godotのアプリの場所と名前 | 成果物`deploy`の一番上の`airship-screen`。home-infraはデプロイのたびにこれを写し、動いている古いものを止める |
| Godotのアプリの起動の形 | `airship-screen --display-driver wayland -- --backend=ws://127.0.0.1:<port>/ws`。引数`--backend=`とWebSocketのパス`/ws`を変えると、つながらなくなる |
| デプロイが通ったかの判断 | `/readyz`がHTTP 200を返すこと |

成果物はファイルのモードを残さないので、`airship-screen`の実行の権限はhome-infraが付ける。

### `deploy/compose.yaml`の設定と理由

サービスは`backend`の1つだけである。トップレベルの`name`、ネットワークの名前、ボリュームの名前は書かない。名前はhome-infraのデプロイの手順が決めるからである。

| 設定 | 理由 |
|---|---|
| `image: ${AIRSHIP_IMAGE}` | どのイメージを使うかは、home-infraが成果物から決める（`AIR-DEPLOY-001`）。airshipが作らないイメージは使わない |
| `pull_policy: never` | イメージはレジストリから取らず、成果物から読み込んだものだけを使う（`AIR-DEPLOY-001`） |
| `cgroup_parent: ${WEB_CGROUP_PARENT:-}` | home-infraがcgroupの親を決められるようにする。変数がなければ空で、Dockerの既定のままになる |
| `user: "${APP_UID:?set APP_UID}:${APP_GID:?set APP_GID}"` | home-infraが決めたUIDとGIDで動く（`AIR-DEPLOY-002`）。空の`user`ではrootで動くので、変数が空かないときは失敗させる |
| `ports: "127.0.0.1:${APP_LOOPBACK_PORT:?...}:8080"` | ホストのループバックにだけポートを出す（`AIR-SECURITY-001`）。番号はhome-infraが決め、リポジトリは持たない。変数が空かないときは失敗させる |
| `environment: AIRSHIP_HEALTHCHECKS_PING_KEY_FILE` | 設定の`ping_key_file`を`/run/secrets/healthchecks_ping_key`で上書きし、シークレットを読ませる |
| `secrets: healthchecks_ping_key`（`file: ${APP_SECRETS_DIR}/healthchecks_ping_key`） | ping keyはイメージにも環境変数にも入れず、home-infraが置くファイルから渡す |
| `read_only: true`（`tmpfs`なし） | バックエンドはファイルを書かない。そのため、ルートを読み取り専用にし、`tmpfs`も要らない（`AIR-DEPLOY-002`） |
| `cap_drop: [ALL]`、`security_opt: [no-new-privileges:true]` | バックエンドは特別な権限を使わない。権限を得る道を閉じる |
| `restart: unless-stopped` | ホームサーバの再起動やプロセスの失敗のあとに、自分で戻る |

外部のネットワークには入らない。Composeのプロジェクトの既定のネットワークだけを使う。

### ping keyのファイルが空なら、pingを送らない

ping keyのファイルが空か、空白だけを持つときは、バックエンドは止まらずに起動し、Healthchecks.ioにpingを送らない。送らないことと、その理由をログに出す。そのため、home-infraはキーができるまで空のファイルを置けばよい。ファイルを置かないと、Composeはシークレットをマウントできず、コンテナを作る前に`docker compose up`が失敗する。バックエンドは動かないので、エラーは`docker compose logs`ではなく`docker compose up`の出力に出る。

バックエンドはファイルの持ち主でないUIDで動くことがある。そのため、ファイルは`APP_UID`と`APP_GID`で読めるようにする。

### home-infraのふつうの形との違い

home-infraの個人プロダクトのデプロイのふつうの形では、コンテナは外部のネットワーク`edge`に入り、Caddyがそのネットワークを通してコンテナに届く。airshipはこの形をとらない。

| | ふつうの形（p-switchなど） | airship |
|---|---|---|
| ポート | 出さない | `127.0.0.1:${APP_LOOPBACK_PORT}`だけに出す |
| Caddy | 通す | 通さない |
| `edge` | 入る | 入らない |

- 理由: バックエンドにつながるのは、ホームサーバの中のGodotのアプリ`airship-screen`だけである（`AIR-SECURITY-001`）。`airship-screen`は、ループバックのポートの`/ws`にWebSocketでつながる。Caddyと`edge`を通すと、tailnetのほかの機械から画面に届く道ができる。この形は、利用者が[home-infra#254](https://github.com/mkuri/home-infra/issues/254)で決めた
- ほかの点は、p-switchと同じくhome-infraの個人プロダクトのデプロイに従う

### ローカルで確かめる

`scripts/deploy-check.sh`は、`deploy/compose.yaml`を作った値でローカルで動かし、`/readyz`の成功を待つ（`AIR-DEPLOY-002`）。作った値は、イメージにないUIDとGID（`54321`）、ループバックのポート（既定`18080`）、本物でないping keyである。次も確かめる。

- `APP_LOOPBACK_PORT`、`APP_UID`、`APP_GID`のどれかが空なら、`deploy/compose.yaml`が失敗し、その変数を名指しする
- コンテナが`54321:54321`で動いている

このページの値は、すべて作った値である。本番の値はhome-infraが持つ。

## 未決事項

なし
