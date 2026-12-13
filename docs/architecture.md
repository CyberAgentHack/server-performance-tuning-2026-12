# 構成

| 役割           | ローカル (docker compose)  | AWS                        |
| -------------- | -------------------------- | -------------------------- |
| ロードバランサ | なし                       | ALB (ポート 80)            |
| app            | `app` (ポート 8080)        | ECS (Fargate、ポート 8080) |
| DB             | `mysql` (ポート 3306)      | Aurora MySQL               |
| キャッシュ     | `valkey` (ポート 6379)     | ElastiCache (Valkey)       |
| DB 接続情報    | なし                       | Secrets Manager            |
| 外部サービス   | `external-api` (ポート 9090) | external-api             |

- MySQL は 8.4 で、作品・シーズン・エピソード・視聴履歴が入っています。
- external-api は、広告・視聴数・おすすめを返し、閲覧イベントを受け付けます。詳細は [external-api/README.md](../external-api/README.md) を参照してください。

## ローカル

```mermaid
flowchart LR
  Client["クライアント<br/>(curl / k6 / ブラウザ)"]
  subgraph compose ["docker compose"]
    App["app :8080"]
    Valkey[("valkey :6379")]
    MySQL[("mysql :3306")]
    Ext["external-api :9090"]
  end
  Client -->|"HTTP"| App
  App -->|"作品・エピソード・視聴履歴"| MySQL
  App -->|"キャッシュ"| Valkey
  App -->|"広告・視聴数・おすすめ"| Ext
  App -->|"閲覧イベント (POST /events)"| Ext
```

## AWS

```mermaid
flowchart LR
  Client["クライアント<br/>(ブラウザ / k6)"]
  Ext["external-api<br/>(外部サービス)"]
  subgraph aws ["AWS"]
    ALB["ALB :80"]
    subgraph vpc ["VPC"]
      ECS["app (ECS Fargate) :8080"]
      Aurora[("Aurora MySQL")]
      Valkey[("ElastiCache Valkey")]
    end
    SM["Secrets Manager<br/>(DB 接続情報)"]
  end
  Client -->|"HTTP"| ALB
  ALB -->|"転送"| ECS
  ECS -->|"作品・エピソード・視聴履歴"| Aurora
  ECS -->|"キャッシュ"| Valkey
  ECS -.->|"起動時に取得"| SM
  ECS -->|"広告・視聴数・おすすめ / 閲覧イベント"| Ext
```
