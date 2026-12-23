import assert from 'node:assert/strict';
import test from 'node:test';
import { AxiosError } from 'axios';
import { createServer } from 'vite';

const server = await createServer({
  appType: 'custom',
  logLevel: 'silent',
  server: { middlewareMode: true },
});

test.after(async () => {
  await server.close();
});

test('fetchDashboard memakai timeout dashboard tanpa mengubah timeout global', async () => {
  const { apiClient } = await server.ssrLoadModule('/src/services/api.ts');
  const { DASHBOARD_TIMEOUT_MS, fetchDashboard } = await server.ssrLoadModule(
    '/src/services/dashboard.ts',
  );

  assert.equal(apiClient.defaults.timeout, 10_000);
  assert.equal(DASHBOARD_TIMEOUT_MS, 25_000);

  const originalGet = apiClient.get;
  const expected = { summary: { total: 1 } };
  let captured;
  apiClient.get = async (url, config) => {
    captured = { url, config };
    return { data: { data: expected } };
  };

  try {
    const controller = new AbortController();
    const result = await fetchDashboard(controller.signal);

    assert.equal(captured.url, '/api/v1/dashboard');
    assert.equal(captured.config.timeout, DASHBOARD_TIMEOUT_MS);
    assert.equal(captured.config.signal, controller.signal);
    assert.deepEqual(result, expected);
  } finally {
    apiClient.get = originalGet;
  }
});

test('normalizeApiError memetakan timeout dan pembatalan request dengan benar', async () => {
  const { normalizeApiError } = await server.ssrLoadModule('/src/utils/apiError.ts');

  for (const code of ['ECONNABORTED', 'ETIMEDOUT']) {
    const timeoutError = new AxiosError('request timeout', code);
    const normalized = normalizeApiError(timeoutError);
    assert.equal(normalized.code, 'TIMEOUT');
    assert.match(normalized.message, /batas waktu/i);
  }

  const cancelError = new AxiosError('canceled', 'ERR_CANCELED');
  const canceled = normalizeApiError(cancelError);
  assert.equal(canceled.code, 'CANCELED');
  assert.match(canceled.message, /dibatalkan/i);
});
