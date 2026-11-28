# server-performance-tuning-2026-12

「1day 技術WS ～パフォーマンスチューニングはここから始めよう～」(2026/12/13 福岡) のハンズオンで使う、動画配信 API です。

## 構成

| サービス | 内容 |
| -------------- | ----------------------------------------------------------------------------------------------- |
| `mysql`        | MySQL 8.4                                                                                       |
| `valkey`       | Valkey (キャッシュ)                                                                             |
| `external-api` | 外部サービス (広告 / 視聴数 / おすすめ) 詳細は [external-api/README.md](external-api/README.md) |
| `app`          | このアプリ                                                                                      |

## テーブル構成 (ER 図)

ジャンル → 作品 (series) → シーズン (seasons) → エピソード (episodes) の階層です。
定義は `pkg/db/sql/ddl.sql` にあります (アプリが使うテーブルだけを載せています)。

```mermaid
erDiagram
  genres ||--o{ series : "1 ジャンルに複数の作品"
  series ||--o{ seasons : "1 作品に複数のシーズン"
  seasons ||--o{ episodes : "1 シーズンに複数のエピソード"
  series ||--o{ episodes : "作品のエピソード"
  episodes ||--o{ viewingHistories : "エピソードごとの視聴履歴"

  genres {
    varchar genreID PK "ジャンルID"
    text displayName "表示名"
  }
  series {
    varchar seriesID PK "作品ID"
    varchar displayName "表示名"
    text description "説明文"
    text imageURL "画像URL"
    varchar genreID "ジャンルID"
  }
  seasons {
    varchar seasonID PK "シーズンID"
    varchar seriesID "作品ID"
    varchar displayName "表示名"
    text imageURL "画像URL"
    int displayOrder "表示順"
  }
  episodes {
    varchar episodeID PK "エピソードID"
    varchar seasonID "シーズンID"
    varchar seriesID "作品ID"
    varchar displayName "表示名"
    varchar description "説明文"
    varchar imageURL "画像URL"
    int displayOrder "表示順"
  }
  viewingHistories {
    varchar userID PK "ユーザーID"
    varchar episodeID PK "エピソードID"
    varchar seriesID "作品ID"
    varchar seasonID "シーズンID"
    bool isWatched "視聴済みか"
    bigint position "再生位置"
    bigint duration "動画の長さ"
    bigint lastViewingAt "最終視聴日時"
  }
```

## API

| エンドポイント          | クエリ                                              | 内容                                                    |
| ----------------------- | --------------------------------------------------- | ------------------------------------------------------- |
| `GET /series`           | `limit` (既定 20)、`offset`                         | 作品の一覧 (ジャンルつき)                               |
| `GET /seasons`          | `limit` (既定 20)、`offset`、`seriesId`             | シーズンの一覧                                          |
| `GET /episodes`         | `limit` (既定 20)、`offset`、`seasonId`、`seriesId` | エピソードの一覧 (作品・シーズンつき)。チューニング対象 |
| `GET /viewingHistories` | `episodeIds` (カンマ区切り)、ヘッダー `userId`      | 視聴履歴                                                |

`/episodes` のレスポンス例 (`limit=1`)。`adSlots` / `viewCount` / `viewRank` / `recommendedEpisodeIds` は、外部サービス (external-api) から取得した値です。

```json
{
  "episodes": [
    {
      "id": "999-163_s1_p1",
      "displayName": "第1話",
      "description": "これは作品0999のシーズン1の第1話です。",
      "imageUrl": "https://image.p-c2-x.abema-tv.com/image/episode/999-163_s1_p1",
      "seriesId": "999-163",
      "seasonId": "999-163_s1",
      "displayOrder": 1,
      "adSlots": [318, 756],
      "viewCount": 6966,
      "viewRank": 4953,
      "recommendedEpisodeIds": [
        "119-903_s1_p1",
        "163-731_s1_p1",
        "229-473_s1_p1"
      ]
    }
  ],
  "series": [
    {
      "id": "999-163",
      "displayName": "作品0999",
      "description": "これは作品 999-163 の説明文です。様々なジャンルの面白いコンテンツをお楽しみください。",
      "imageUrl": "https://image.p-c2-x.abema-tv.com/image/series/999-163",
      "genreId": "495-197"
    }
  ],
  "seasons": [
    {
      "id": "999-163_s1",
      "displayName": "シーズン1",
      "imageUrl": "https://image.p-c2-x.abema-tv.com/image/series/999-163/season1",
      "seriesId": "999-163",
      "displayOrder": 1
    }
  ]
}
```

## ローカルでの動かし方

```shell
# 起動する (初回はデータが自動で入る)
$ make up

# 動作確認
$ curl 'localhost:8080/series?limit=2'
$ curl 'localhost:8080/seasons?limit=5&seriesId=374-745'
$ curl 'localhost:8080/episodes?limit=3&offset=0&seasonId=374-745_s1&seriesId=374-745'
```

コードを変えたら、もう一度 `make up` を実行する (アプリが再ビルドされて入れ替わる)。

| コマンド       | 内容                                                                                        |
| -------------- | ------------------------------------------------------------------------------------------- |
| `make up`      | 全部を起動する (コードを変えたら、再ビルドして入れ替える)                                   |
| `make down`    | 停止する                                                                                    |
| `make reset`   | データを最初の状態に戻して、起動し直す                                                      |
| `make logs`    | アプリのログを見る                                                                          |
| `make slowlog` | スロークエリログを見る (100ms 超のクエリが記録される)                                       |
| `make mysql`   | MySQL に接続する                                                                            |
| `make k6`      | k6 で負荷をかける (`make k6 TARGET_RATE=2` のように、毎秒の実行回数を下げられる。既定は 20) |
