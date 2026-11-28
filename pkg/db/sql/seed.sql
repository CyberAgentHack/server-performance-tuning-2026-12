-- ハンズオン用のシードデータ。次の 2 か所で、同じファイルを使う。
--   - ローカル: docker compose の初回起動時に自動で投入される (ボリュームが空のときだけ)
--   - AWS    : admin リポジトリの「スナップショット作成」が、これを流してスナップショットを作る
--
-- 全 5,000 作品にシーズンとエピソードがある。大型・中型・小型の 3 段階で、規模にばらつきをつけてある。
--
--   区分  作品 (i)      作品数  シーズン/作品     話数/シーズン      話数/作品     話数の合計
--   大型  1〜5            5     10                1,000              10,000        50,000
--   中型  6〜500        495     3〜10 (3+i%8)     80〜120 (80+i%5*10) 約 650       約 321,500
--   小型  501〜5000   4,500     1〜3  (1+i%3)     8〜16 (8+i%9)      8〜48        約 111,000
--
--   genres            22
--   series            5,000
--   seasons           12,266
--   episodes          482,520
--   viewingHistories  20,000  (k6 の viewing-history-load-test.js で使うユーザー 10 人分)
--
-- ID の形式: series "374-745" / season "374-745_s1" / episode "374-745_s1_p1"
-- 乱数は使わず、作品の通し番号 (i) だけから決まる。何度流しても同じ結果になる。
--

-- 初期化スクリプトを流すクライアントの文字コードは既定で utf8mb4 とは限らない。
-- 指定しないと日本語が二重にエンコードされ、文字化けして入る。
SET NAMES utf8mb4;
-- ローカルで作り直すときは `docker compose down -v` でボリュームごと消してから `docker compose up -d`。
-- external-api のシードデータ (external-api/pkg/db/synthetic.go) と対応しているので、
-- 作品・シーズン・エピソードの規則を変えるときは両方を変えること。

SET SESSION cte_max_recursion_depth = 1000000;

INSERT INTO genres (genreID, displayName) VALUES
  ('976-755', 'アニメ'),
  ('878-285', 'ドラマ'),
  ('51-872', 'バラエティ'),
  ('816-680', '映画'),
  ('719-306', '格闘技'),
  ('861-477', '音楽'),
  ('749-102', 'スポーツ'),
  ('116-303', 'ドキュメンタリー'),
  ('495-197', 'ニュース'),
  ('269-428', '韓流・華流'),
  ('995-56', '恋愛'),
  ('475-259', 'ホラー'),
  ('706-86', 'サスペンス'),
  ('897-309', 'コメディ'),
  ('956-116', 'アクション'),
  ('992-340', 'SF'),
  ('119-780', 'ファンタジー'),
  ('811-945', '歴史'),
  ('467-571', '青春'),
  ('958-752', '料理'),
  ('12-750', '旅行'),
  ('923-392', '教育');

-- 作品の通し番号 (i) と seriesID の対応。シーズン・エピソードを作るときに使う一時テーブル
CREATE TEMPORARY TABLE tmp_series_idx (
  i         INT PRIMARY KEY,
  seriesID  VARCHAR(256) NOT NULL,
  seasonCnt INT NOT NULL,  -- シーズン数
  epCnt     INT NOT NULL   -- シーズンあたりの話数
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

INSERT INTO tmp_series_idx (i, seriesID, seasonCnt, epCnt)
WITH RECURSIVE n AS (
  SELECT 1 AS i UNION ALL SELECT i + 1 FROM n WHERE i < 5000
)
SELECT
  n.i,
  CASE n.i
    WHEN 1 THEN '374-745'
    WHEN 2 THEN '77-257'
    WHEN 3 THEN '937-848'
    WHEN 4 THEN '703-400'
    WHEN 5 THEN '565-598'
    ELSE CONCAT(n.i, '-', (n.i * 37) % 900 + 100)
  END,
  CASE WHEN n.i <= 5 THEN 10 WHEN n.i <= 500 THEN 3 + n.i % 8 ELSE 1 + n.i % 3 END,
  CASE WHEN n.i <= 5 THEN 1000 WHEN n.i <= 500 THEN 80 + (n.i % 5) * 10 ELSE 8 + n.i % 9 END
FROM n;

-- series (5,000)。先頭 5 作品は実データと同じ名前とジャンル
INSERT INTO series (seriesID, displayName, description, imageURL, genreID)
SELECT
  t.seriesID,
  CASE t.i
    WHEN 1 THEN 'ONE PIECE'
    WHEN 2 THEN '名探偵コナン'
    WHEN 3 THEN 'ドラゴンボール'
    WHEN 4 THEN 'NARUTO'
    WHEN 5 THEN '進撃の巨人'
    ELSE CONCAT('作品', LPAD(t.i, 4, '0'))
  END,
  CONCAT('これは作品 ', t.seriesID, ' の説明文です。様々なジャンルの面白いコンテンツをお楽しみください。'),
  CONCAT('https://image.p-c2-x.abema-tv.com/image/series/', t.seriesID),
  ELT((t.i - 1) % 22 + 1, '976-755', '878-285', '51-872', '816-680', '719-306', '861-477', '749-102', '116-303', '495-197', '269-428', '995-56', '475-259', '706-86', '897-309', '956-116', '992-340', '119-780', '811-945', '467-571', '958-752', '12-750', '923-392')
FROM tmp_series_idx t;

-- seasons (12,266)
INSERT INTO seasons (seasonID, seriesID, displayName, imageURL, displayOrder)
WITH RECURSIVE s AS (
  SELECT 1 AS k UNION ALL SELECT k + 1 FROM s WHERE k < 10
)
SELECT
  CONCAT(t.seriesID, '_s', s.k),
  t.seriesID,
  CONCAT('シーズン', s.k),
  CONCAT('https://image.p-c2-x.abema-tv.com/image/series/', t.seriesID, '/season', s.k),
  s.k
FROM tmp_series_idx t
JOIN s ON s.k <= t.seasonCnt;

-- episodes (482,520)
INSERT INTO episodes (episodeID, seasonID, seriesID, displayName, description, imageURL, displayOrder)
WITH RECURSIVE e AS (
  SELECT 1 AS n UNION ALL SELECT n + 1 FROM e WHERE n < 1000
)
SELECT
  CONCAT(se.seasonID, '_p', e.n),
  se.seasonID,
  se.seriesID,
  CONCAT('第', e.n, '話'),
  CONCAT('これは', sr.displayName, 'のシーズン', se.displayOrder, 'の第', e.n, '話です。'),
  CONCAT('https://image.p-c2-x.abema-tv.com/image/episode/', se.seasonID, '_p', e.n),
  e.n
FROM seasons se
JOIN series sr ON sr.seriesID = se.seriesID
JOIN tmp_series_idx t ON t.seriesID = se.seriesID
JOIN e ON e.n <= t.epCnt;

DROP TEMPORARY TABLE tmp_series_idx;

-- viewingHistories (k6 の viewing-history-load-test.js が使う 10 ユーザー × 2,000 エピソード)
INSERT INTO viewingHistories (userID, episodeID, seriesID, seasonID, isWatched, position, duration, lastViewingAt)
WITH users AS (
  SELECT 'fc678fcd-c7ba-4735-b0b5-2987fb137e83' AS userID, 0 AS k UNION ALL
  SELECT 'ce9ed9b5-3642-4d05-8be4-412881360d4d', 1 UNION ALL
  SELECT 'cc1bd040-e62f-41c1-abc3-e269f240aefb', 2 UNION ALL
  SELECT 'bafc4c6f-8c17-440a-b449-071074c48793', 3 UNION ALL
  SELECT '3dfd1343-dd72-4a23-859f-af70b1077d92', 4 UNION ALL
  SELECT '84019655-24fa-4fc2-8475-d95aa088afb9', 5 UNION ALL
  SELECT 'f406b15c-5e0c-473c-aabd-5c3e488642fe', 6 UNION ALL
  SELECT '2cf08a35-b040-4388-a0be-f01adf8e1202', 7 UNION ALL
  SELECT 'ee4144c5-d004-45cf-b41f-badd920ccd96', 8 UNION ALL
  SELECT '8fff97db-5cc3-497a-b044-bdff4560b0b9', 9
),
picked AS (
  SELECT episodeID, seasonID, seriesID,
         ROW_NUMBER() OVER (ORDER BY episodeID) AS rn
  FROM (SELECT episodeID, seasonID, seriesID FROM episodes ORDER BY episodeID LIMIT 20000) first_episodes
)
SELECT
  u.userID, p.episodeID, p.seriesID, p.seasonID,
  (p.rn % 3 = 0),
  (p.rn % 1500),
  1500,
  1700000000 + p.rn
FROM users u
JOIN picked p ON p.rn % 10 = u.k;
