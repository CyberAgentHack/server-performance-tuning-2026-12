import http from 'k6/http';
import {check} from 'k6';

// 人気コンテンツのシナリオ。全員が、同じエピソード一覧を同時に取りに行く。
//
// キャッシュ (Valkey) を入れたあと、TTL が切れた瞬間に、
// 同じ中身を作るリクエストが同時に DB と外部 API へ殺到する (キャッシュスタンピード)。
// load-test.js は、作品をランダムに選ぶのでばらけるが、こちらは 1 つのキーに集中させる。
//
//   k6 run -e API_BASE_URL=http://localhost:8080 k6/hot-content-test.js
//   k6 run -e API_BASE_URL=http://localhost:8080 -e HOT_RATE=100 k6/hot-content-test.js
//
// 見るところ:
//   - キャッシュなし: 全リクエストが重いまま
//   - キャッシュあり (TTL 10 秒など): 普段は速いが、TTL が切れるたびに、遅いリクエストが一斉に出る (max や p(99) が悪い)
//   - singleflight あり: 切れた瞬間も、DB と外部 API への問い合わせが 1 回で済む
//   実行の前後で、DB のクエリ数を比べると分かりやすい:
//     docker compose exec mysql sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" -e "SHOW GLOBAL STATUS LIKE \"Questions\""'

const HOT_RATE = Number(__ENV.HOT_RATE || 50); // 1 秒あたりのリクエスト数
const HOT_SERIES_ID = __ENV.HOT_SERIES_ID || '374-745';
const HOT_SEASON_ID = __ENV.HOT_SEASON_ID || '374-745_s1';

export const options = {
  thresholds: {
    http_req_duration: ['p(95)<1000'], // 95% のリクエストは 1000ms (1s) 以内に収める
    http_req_failed: ['rate<0.01'],
  },
  scenarios: {
    hot_content: {
      executor: 'constant-arrival-rate',
      rate: HOT_RATE,
      timeUnit: '1s',
      duration: '1m',
      preAllocatedVUs: 50,
      maxVUs: 200,
    },
  },
};

export default function () {
  const url = `${__ENV.API_BASE_URL}/episodes?limit=20&offset=0&seasonId=${HOT_SEASON_ID}&seriesId=${HOT_SERIES_ID}`;
  const res = http.get(url);
  check(res, {
    'is status OK': (r) => r.status === 200,
  });
}
