# API

## エンドポイント

| エンドポイント          | クエリ                                              | 内容                                                    |
| ----------------------- | --------------------------------------------------- | ------------------------------------------------------- |
| `GET /series`           | `limit` (既定 20)、`offset`                         | 作品の一覧 (ジャンルつき)                               |
| `GET /seasons`          | `limit` (既定 20)、`offset`、`seriesId`             | シーズンの一覧                                          |
| `GET /episodes`         | `limit` (既定 20)、`offset`、`seasonId`、`seriesId` | エピソードの一覧 (作品・シーズンつき)。チューニング対象 |
| `GET /viewingHistories` | `episodeIds` (カンマ区切り)、ヘッダー `userId`      | 視聴履歴                                                |

## `/episodes` のレスポンス例

`limit=1` のときの例です。`adSlots` / `viewCount` / `viewRank` / `recommendedEpisodeIds` は、外部サービス (external-api) から取得した値です。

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
