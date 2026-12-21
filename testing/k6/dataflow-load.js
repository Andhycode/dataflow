import http from 'k6/http';
import { check, sleep } from 'k6';

const BASE_URL = __ENV.BASE_URL || 'http://127.0.0.1:8081';
const EMAIL = __ENV.EMAIL || '';
const PASSWORD = __ENV.PASSWORD || '';
const MAX_PAGES = Number(__ENV.MAX_PAGES || 5);

const PROFILES = [
  { name: 'default', query: { limit: '20', sort: 'created_at', order: 'desc' } },
  { name: 'filter_amount', query: { limit: '20', category: 'electronics', status: 'active', sort: 'amount', order: 'desc' } },
  { name: 'search_created', query: { limit: '20', q: 'falcon', sort: 'created_at', order: 'desc' } },
  { name: 'cat_status_created_asc', query: { limit: '20', category: 'books', status: 'pending', sort: 'created_at', order: 'asc' } },
  { name: 'amount_asc', query: { limit: '50', sort: 'amount', order: 'asc' } },
  { name: 'category_status_amount', query: { limit: '100', category: 'home', status: 'inactive', sort: 'amount', order: 'desc' } },
];

function buildQuery(obj) {
  return Object.keys(obj)
    .map((key) => `${encodeURIComponent(key)}=${encodeURIComponent(obj[key])}`)
    .join('&');
}

function recordsUrl(profile, cursor) {
  const query = buildQuery(profile.query);
  return cursor ? `${BASE_URL}/api/v1/records?${query}&cursor=${encodeURIComponent(cursor)}` : `${BASE_URL}/api/v1/records?${query}`;
}

function loginHeaders() {
  return { Accept: 'application/json', 'Content-Type': 'application/json' };
}

export function setup() {
  if (!EMAIL || !PASSWORD) {
    throw new Error('EMAIL dan PASSWORD wajib diatur melalui environment variable (jangan di-commit)');
  }

  const res = http.post(`${BASE_URL}/api/v1/auth/login`, JSON.stringify({ email: EMAIL, password: PASSWORD }), {
    headers: loginHeaders(),
    tags: { name: 'setup_login' },
  });

  if (res.status !== 200) {
    throw new Error(`login setup gagal: HTTP ${res.status} ${res.body}`);
  }

  const body = res.json();
  const token = body && body.data && body.data.token;
  if (!token) {
    throw new Error('login setup tidak mengembalikan data.token');
  }

  return { token };
}

export function loginScenario() {
  const res = http.post(`${BASE_URL}/api/v1/auth/login`, JSON.stringify({ email: EMAIL, password: PASSWORD }), {
    headers: loginHeaders(),
    tags: { name: 'login' },
  });

  check(res, {
    'login: status 200': (r) => r.status === 200,
    'login: token diterima': (r) => {
      if (r.status !== 200) return false;
      const body = r.json();
      return Boolean(body && body.data && body.data.token);
    },
  });
}

export function defaultScenario(data) {
  const profile = PROFILES[Math.floor(Math.random() * PROFILES.length)];
  const headers = { Accept: 'application/json', Authorization: `Bearer ${data.token}` };

  const first = http.get(recordsUrl(profile, null), {
    headers,
    tags: { name: 'records', profile: profile.name, page: '0' },
  });

  let body = null;
  let valid = first.status === 200;
  valid = check(first, {
    'records: status 200': (r) => r.status === 200,
    'records: data array': (r) => {
      if (r.status !== 200) return false;
      const b = r.json();
      return Boolean(b && Array.isArray(b.data));
    },
    'records: page metadata': (r) => {
      if (r.status !== 200) return false;
      const b = r.json();
      return Boolean(b && b.page && typeof b.page.has_more === 'boolean');
    },
  }) && valid;

  if (!valid) {
    sleep(0.05);
    return;
  }

  body = first.json();
  const seen = new Set();
  let duplicate = false;

  for (const row of body.data) {
    if (seen.has(row.id)) duplicate = true;
    seen.add(row.id);
  }

  let page = 1;
  while (body.page.has_more && body.page.next_cursor && page < MAX_PAGES) {
    const next = http.get(recordsUrl(profile, body.page.next_cursor), {
      headers,
      tags: { name: 'records', profile: profile.name, page: String(page) },
    });

    const nextOk = check(next, {
      'records cursor: status 200': (r) => r.status === 200,
      'records cursor: data array': (r) => {
        if (r.status !== 200) return false;
        const b = r.json();
        return Boolean(b && Array.isArray(b.data));
      },
    });

    if (!nextOk) break;

    const nextBody = next.json();
    for (const row of nextBody.data) {
      if (seen.has(row.id)) duplicate = true;
      seen.add(row.id);
    }

    body = nextBody;
    page += 1;
  }

  check(duplicate === false, {
    'records: tanpa duplikat id pada walk cursor': (ok) => ok === true,
  });

  sleep(Math.random() * 0.1);
}

function buildOptions() {
  const scenario = __ENV.SCENARIO || 'smoke';

  const plans = {
    smoke: {
      stages: [
        { duration: '10s', target: 1 },
        { duration: '30s', target: 1 },
        { duration: '10s', target: 0 },
      ],
      loginDuration: '20s',
    },
    load5: {
      stages: [
        { duration: '30s', target: 5 },
        { duration: '120s', target: 5 },
        { duration: '30s', target: 0 },
      ],
      loginDuration: '60s',
    },
    load10: {
      stages: [
        { duration: '30s', target: 10 },
        { duration: '180s', target: 10 },
        { duration: '30s', target: 0 },
      ],
      loginDuration: '90s',
    },
  };

  const plan = plans[scenario] || plans.smoke;

  return {
    scenarios: {
      login: {
        executor: 'constant-arrival-rate',
        rate: 1,
        timeUnit: '1s',
        duration: plan.loginDuration,
        preAllocatedVUs: 2,
        maxVUs: 10,
        exec: 'loginScenario',
        tags: { scenario: 'login' },
      },
      records: {
        executor: 'ramping-vus',
        startVUs: 0,
        stages: plan.stages,
        gracefulRampDown: '15s',
        exec: 'defaultScenario',
        tags: { scenario: 'records' },
      },
    },
    thresholds: {
      http_req_failed: ['rate<0.01'],
      http_req_duration: ['p(95)<3000'],
      checks: ['rate>0.99'],
      'http_req_duration{name:records}': ['p(95)<3000'],
      'http_req_duration{name:login}': ['p(95)<1500'],
    },
    teardownTimeout: '30s',
  };
}

export const options = buildOptions();