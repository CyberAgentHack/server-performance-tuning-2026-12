import http from 'k6/http';
import {check} from 'k6';

// 全員が同じエピソード一覧を同時に取りに行くシナリオ。
//   k6 run -e API_BASE_URL=http://localhost:8080 k6/hot-content-test.js


const HOT_RATE = Number(__ENV.HOT_RATE || 50); // 1 秒あたりのリクエスト数
const HOT_SERIES_ID = __ENV.HOT_SERIES_ID || '374-745';
const HOT_SEASON_ID = __ENV.HOT_SEASON_ID || '374-745_s1';

export const options = {
  thresholds: {
    http_req_duration: ['p(95)<1000'],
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
