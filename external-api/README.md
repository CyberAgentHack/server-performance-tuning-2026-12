# external-api

ハンズオン用の「外部サービス」を模擬した API サーバーです。アプリ (`wsperf-application`) は、エピソード一覧を返すときに
広告・視聴数・おすすめを、それぞれ別サービスとして呼び出します。

| エンドポイント | 想定する外部サービス | 平均レイテンシー |
|---|---|---|
| `GET /ads?episodeIds=a,b,c` | 広告配信 (CM枠) | 約 100ms |
| `GET /views?episodeIds=a,b,c` | 視聴数・人気 (集計基盤) | 約 150ms |
| `GET /recommendations?episodeIds=a,b,c` | おすすめ (レコメンド) | 約 250ms |
| `POST /events` | 閲覧イベントの受け付け (メッセージ基盤への送信を模す) | 約 150ms |
| `GET /healthz` | ヘルスチェック | なし |

`episodeIds` は 1〜100 件。複数のエピソードをまとめて 1 回で取得できます (エピソードごとに呼ぶと N+1 になります)。
同じ episodeID には、常に同じ内容を返します。

`POST /events` は、本文 `{"episodeIds": ["a", "b"]}` (1〜100 件) を受け付けて、`202` と `{"accepted": 2}` を返します。中身は保存しません。

## シードデータ (catalog)

どんな作品・エピソードがあるかを知っているので、レスポンスの中身はアプリの DB と対応しています。

- **おすすめ**: 同じジャンルの人気作品の、最初のシーズンの第1話。実在するエピソードIDです (自分の作品は含みません)。
- **視聴数・順位**: 人気作品ほど多く、同じ作品では話数が進むほど減ります。順位は作品の人気順位です。
  人気は「エピソードが多い作品ほど高い」という単純な規則で決めています。
- **広告枠**: episodeID から決まる、CM を入れる位置 (秒) です。

| 指定 | 使うデータ |
|---|---|
| `EXTERNAL_DATA_DIR` なし (既定) | アプリのリポジトリの `pkg/db/sql/seed.sql` と同じ規則で作る合成データ。**ローカルも AWS もこちらを使う** (AWS の DB も、同じ `seed.sql` から作ったスナップショットから復元するため) |
| `EXTERNAL_DATA_DIR=/data` | `/data/series.csv` と `/data/episodes.csv` を読む。別のデータを使いたいときのための任意の指定 |

DB にないエピソードIDを渡しても、ハッシュから決めた値を返します (エラーにはなりません)。

`seed.sql` と `pkg/db/synthetic.go` は同じ規則で作られています。作品・シーズン・エピソードの規則を変えるときは、両方を変えてください。

## 遅延の揺らぎ

レイテンシーは毎回少しずつ変わります。「平均 ± 揺らぎ」に、ごくまれに「遅いリクエスト」が混ざります。

| 環境変数 | 既定値 | 内容 |
|---|---|---|
| `EXTERNAL_ADS_BASE_MS` | 100 | 広告の平均レイテンシー (ms) |
| `EXTERNAL_VIEWS_BASE_MS` | 150 | 視聴数の平均レイテンシー (ms) |
| `EXTERNAL_RECOMMEND_BASE_MS` | 250 | おすすめの平均レイテンシー (ms) |
| `EXTERNAL_EVENTS_BASE_MS` | 150 | 閲覧イベントの受け付けの平均レイテンシー (ms) |
| `EXTERNAL_JITTER_RATIO` | 0.3 | 揺らぎの幅 (0.3 なら ±30%) |
| `EXTERNAL_TAIL_RATIO` | 0.02 | 遅いリクエストの割合 (2%) |
| `EXTERNAL_TAIL_FACTOR` | 2 | 遅いリクエストは平均の何倍か |
| `EXTERNAL_PORT` | 9090 | 待ち受けポート |
| `EXTERNAL_DATA_DIR` | (なし) | `series.csv` と `episodes.csv` のあるディレクトリ。なければ合成データ |

## ディレクトリ構成

アプリ本体のリポジトリと同じ、レイヤー構成です。

```
external-api/
├── main.go                      # エントリポイント (-healthcheck も受け付ける)
└── pkg/
    ├── app/                     # 起動・終了処理 (app.go)、ヘルスチェック (healthcheck.go)
    │   └── http/                # ハンドラ (ads.go / views.go / recommendations.go)、遅延 (latency.go)
    ├── config/                  # 環境変数 (EXTERNAL_*) の読み込み
    ├── db/                      # データの読み込み (synthetic.go: 合成 / csv.go: CSV)
    ├── entity/                  # Series / Ad / View / Recommendation
    ├── repository/              # Catalog インターフェース
    │   └── memory/              # メモリ上の実装 (人気順位の計算)
    ├── usecase/                 # 広告・視聴数・おすすめの中身を作る
    └── hash/                    # episodeID から決まる値を作る (fnv)
```

## 動かす

```shell
$ go run .                      # 単体で起動
$ go test -race ./...           # テスト
$ docker build -t external-api .
```

`docker compose up -d` を実行すると、リポジトリのルートの `docker-compose.yml` から一緒に起動します。
