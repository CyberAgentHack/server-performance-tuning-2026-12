import http from 'k6/http';
import {check} from 'k6';

// シングルフライトの「あり・なし」を比べるためのシナリオ。
//   k6 run -e API_BASE_URL=http://localhost:8080 k6/singleflight-test.js
//
// 狙い: キャッシュ切れを、決まった間隔で、必ず起こす。
//   - 一定のペース (RATE) でリクエストを送り続ける。
//   - WAVE_SECONDS ごとに「新しいキー」(offset をずらす) に切り替える。
//     新しいキーはキャッシュに無いので、切り替わった瞬間は全員がキャッシュ切れになる。
//   - 切り替わった直後の同じキーへのリクエストが重なる分だけ、DB への取得が重複する。
//     シングルフライトが無ければ重複し、あれば 1 回にまとまる。
//
// 読み方 (DB の取得回数を、実行の前後で比べる):
//   取得回数 (最小) = WAVES 回。 シングルフライトありなら、この回数に近づく。
//   (アプリが複数台なら、台数 × WAVES 回)
//   DB の取得回数は、実行の前後の MySQL の Com_select の差などで確認する。
//
// 前回の実行のキャッシュ (TTL 10 分) と重ならないよう、実行ごとに別の offset から始める。
//   そのため、「なし」の直後に「あり」を続けて実行してよい。

const API_BASE_URL = __ENV.API_BASE_URL;
const HOT_SEASON_ID = __ENV.HOT_SEASON_ID || '374-745_s1';
const HOT_SERIES_ID = __ENV.HOT_SERIES_ID || '374-745';
const RATE = Number(__ENV.RATE || 100); // 1 秒あたりのリクエスト数
const WAVES = Number(__ENV.WAVES || 12); // キャッシュ切れを起こす回数
const WAVE_SECONDS = Number(__ENV.WAVE_SECONDS || 5); // 1 回あたりの秒数

const LIMIT = 20;
const SEASON_EPISODES = 1000; // ホットなシーズンのエピソード数。offset はこの範囲に収める
const OFFSET_RANGE = SEASON_EPISODES - LIMIT - WAVES;

export const options = {
  thresholds: {
    http_req_failed: ['rate<0.01'],
  },
  scenarios: {
    singleflight: {
      executor: 'constant-arrival-rate',
      rate: RATE,
      timeUnit: '1s',
      duration: `${WAVES * WAVE_SECONDS}s`,
      preAllocatedVUs: 50,
      maxVUs: 400,
    },
  },
};

export function setup() {
  // 実行ごとに別の位置から始める。 実行は WAVES 秒以上かかるので、前回の範囲とは重ならない。
  const baseOffset = Math.floor(Date.now() / 1000) % OFFSET_RANGE;
  console.log(`rate=${RATE}/s waves=${WAVES} wave_seconds=${WAVE_SECONDS} base_offset=${baseOffset}`);
  return {startedAt: Date.now(), baseOffset};
}

export default function (data) {
  const wave = Math.min(
    Math.floor((Date.now() - data.startedAt) / (WAVE_SECONDS * 1000)),
    WAVES - 1,
  );
  const offset = data.baseOffset + wave;
  const url = `${API_BASE_URL}/episodes?limit=${LIMIT}&offset=${offset}&seasonId=${HOT_SEASON_ID}&seriesId=${HOT_SERIES_ID}`;
  const res = http.get(url, {tags: {name: 'GET /episodes'}});
  check(res, {
    'is status OK': (r) => r.status === 200,
  });
}

export function teardown() {
  console.log(`キャッシュ切れは ${WAVES} 回。 DB の取得回数 (最小) は ${WAVES} 回分`);
}
