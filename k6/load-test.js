import http from 'k6/http';
import {check, fail} from 'k6';
import { URL } from 'https://jslib.k6.io/url/1.0.0/index.js';

const TARGET_RATE = Number(__ENV.TARGET_RATE || 20);
// k6 の target は整数しか指定できないので、10 秒あたりの回数に直す (0.1 なら 10 秒に 1 回)
const TARGET_PER_10S = Math.max(1, Math.round(TARGET_RATE * 10));

export const options = {
  thresholds: {
      http_req_duration: ['p(95)<500'],
  },
  scenarios: {
      contacts: {
          executor: 'ramping-arrival-rate',
          exec: 'load_test',

          timeUnit: '10s',
          gracefulStop: '10s',

          preAllocatedVUs: 50,
          stages: [
              // target: 10 秒あたりの load_test 関数の実行回数の目標値 (TARGET_RATE は 1 秒あたり)
              // duration: target 到達までにかかる時間
              // 既定は 20。重すぎるとき・軽すぎるときは -e TARGET_RATE=10 や -e TARGET_RATE=0.1 のように変えられる
              { target: TARGET_PER_10S, duration: '1m' },
              { target: TARGET_PER_10S, duration: '1m' },
          ],
      },
  },
};


export function load_test() {
  const seriesURL =  new URL(`${__ENV.API_BASE_URL}/series`);
  const offset = Math.floor(Math.random() * 100)
  seriesURL.searchParams.append(`limit`, `20`);
  seriesURL.searchParams.append(`offset`, `${offset}`);
  
  let res = http.get(seriesURL.toString());

  check_status_ok(res);
  
  let body = res.json();
  
  const seasonRequests = Array();
  body.series.forEach(series => {
    const url = new URL(`${__ENV.API_BASE_URL}/seasons`);
    url.searchParams.append(`limit`, `20`)
    url.searchParams.append(`offset`, `0`)
    url.searchParams.append(`seriesId`, `${series.id}`)
    seasonRequests.push(['GET', url.toString()])
  });
  
  let seasonRes = http.batch(seasonRequests);
  seasonRes.forEach(
    (res) => check_status_ok(res)
  )
  
  const episodeRequests = Array();
  seasonRes.forEach(
    (res) => {
      const body = res.json();
      if (body === null || body.seasons === null) {
        return;
      }
      body.seasons.forEach((season) => {
        const url = new URL(`${__ENV.API_BASE_URL}/episodes`);
        url.searchParams.append(`limit`, `20`)
        url.searchParams.append(`offset`, `0`)
        url.searchParams.append(`seasonId`, `${season.id}`)
        url.searchParams.append(`seriesId`, `${season.seriesId}`)
        episodeRequests.push(['GET', url.toString()])
      })
    }
  )
  
  let episodeRes = http.batch(episodeRequests);
  episodeRes.forEach(
    (res) => check_status_ok(res)
  )
}

function check_status_ok(res) {
  const result = check(res, {
    'is status OK': (r) => r.status === 200,
  }); 
  if (!result) {
    fail(`status is not 200. response: ${JSON.stringify(res)}`);
  }
}
