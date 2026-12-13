# テーブル構成 (ER 図)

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
