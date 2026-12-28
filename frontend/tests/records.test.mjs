import assert from 'node:assert/strict';
import test from 'node:test';
import { createServer } from 'vite';

const server = await createServer({
  appType: 'custom',
  logLevel: 'silent',
  server: { middlewareMode: true },
});

test.after(async () => {
  await server.close();
});

test('fetchRecordsCount memanggil endpoint count dengan filter aktif', async () => {
  const { apiClient } = await server.ssrLoadModule('/src/services/api.ts');
  const { fetchRecordsCount } = await server.ssrLoadModule('/src/services/records.ts');

  const originalGet = apiClient.get;
  let captured;
  apiClient.get = async (url, config) => {
    captured = { url, config };
    return { data: { count: 43 } };
  };

  try {
    const controller = new AbortController();
    const result = await fetchRecordsCount(
      { category: 'electronics', status: 'active', q: 'falcon' },
      controller.signal,
    );

    assert.equal(captured.url, '/api/v1/records/count');
    assert.deepEqual(captured.config.params, {
      category: 'electronics',
      status: 'active',
      q: 'falcon',
    });
    assert.equal(captured.config.signal, controller.signal);
    assert.deepEqual(result, { count: 43 });
  } finally {
    apiClient.get = originalGet;
  }
});

test('fetchRecordsCount tidak mengirim limit/cursor/sort/order', async () => {
  const { apiClient } = await server.ssrLoadModule('/src/services/api.ts');
  const { fetchRecordsCount } = await server.ssrLoadModule('/src/services/records.ts');

  const originalGet = apiClient.get;
  let captured;
  apiClient.get = async (url, config) => {
    captured = { url, config };
    return { data: { count: 1500000 } };
  };

  try {
    const result = await fetchRecordsCount({});
    assert.equal(captured.url, '/api/v1/records/count');
    assert.deepEqual(captured.config.params, {});
    assert.deepEqual(result, { count: 1500000 });
  } finally {
    apiClient.get = originalGet;
  }
});

test('getRecordsTotalPages menghitung total halaman dari count', async () => {
  const { getRecordsTotalPages } = await server.ssrLoadModule('/src/utils/records.ts');

  assert.equal(getRecordsTotalPages(0), 1);
  assert.equal(getRecordsTotalPages(1), 1);
  assert.equal(getRecordsTotalPages(20), 1);
  assert.equal(getRecordsTotalPages(21), 2);
  assert.equal(getRecordsTotalPages(43), 3);
  assert.equal(getRecordsTotalPages(1500000), 75000);
  assert.equal(getRecordsTotalPages(Number.NaN), null);
  assert.equal(getRecordsTotalPages(-1), null);
});

test('getLastPageSize menghitung sisa halaman terakhir', async () => {
  const { getLastPageSize } = await server.ssrLoadModule('/src/utils/records.ts');

  assert.equal(getLastPageSize(8, 3), 2);
  assert.equal(getLastPageSize(8, 4), 4);
  assert.equal(getLastPageSize(1500000, 20), 20);
  assert.equal(getLastPageSize(1500001, 20), 1);
  assert.equal(getLastPageSize(43, 20), 3);
});

test('fetchRecords mengirim direction reverse untuk lompatan halaman terakhir', async () => {
  const { apiClient } = await server.ssrLoadModule('/src/services/api.ts');
  const { fetchRecords } = await server.ssrLoadModule('/src/services/records.ts');

  const originalGet = apiClient.get;
  let captured;
  apiClient.get = async (url, config) => {
    captured = { url, config };
    return {
      data: {
        data: [],
        page: {
          limit: 1,
          has_more_forward: false,
          has_more_reverse: true,
          next_cursor: '',
          prev_cursor: 'prev-cursor',
        },
      },
    };
  };

  try {
    await fetchRecords({
      limit: 1,
      direction: 'reverse',
      category: 'electronics',
      status: 'active',
      q: 'falcon',
      sort: 'created_at',
      order: 'asc',
    });

    assert.equal(captured.url, '/api/v1/records');
    assert.deepEqual(captured.config.params, {
      limit: 1,
      direction: 'reverse',
      category: 'electronics',
      status: 'active',
      q: 'falcon',
      sort: 'created_at',
      order: 'asc',
    });
  } finally {
    apiClient.get = originalGet;
  }
});

test('direct page query params mengirim page tanpa cursor/filter dan query key berbeda dari cursor', async () => {
  const { buildDirectPageQueryParams } = await server.ssrLoadModule(
    '/src/utils/recordsPagination.ts',
  );
  const { recordsQueryKey } = await server.ssrLoadModule('/src/hooks/useRecords.ts');

  const params = buildDirectPageQueryParams(500);
  assert.deepEqual(params, {
    limit: 20,
    page: 500,
    direction: 'forward',
    sort: 'created_at',
    order: 'desc',
  });
  assert.equal('cursor' in params, false);
  assert.equal('category' in params, false);
  assert.equal('status' in params, false);
  assert.equal('q' in params, false);

  const directKey = recordsQueryKey(params);
  const cursorKey = recordsQueryKey({
    limit: 20,
    cursor: 'next-cursor',
    direction: 'forward',
    sort: 'created_at',
    order: 'desc',
  });
  const otherDirectKey = recordsQueryKey(buildDirectPageQueryParams(501));

  assert.notDeepEqual(directKey, cursorKey);
  assert.notDeepEqual(directKey, otherDirectKey);
  assert.equal(directKey[2], '');
  assert.equal(directKey[3], 500);
  assert.equal(cursorKey[2], 'next-cursor');
  assert.equal(cursorKey[3], '');
});

test('fetchRecords mengirim page=N tanpa cursor meskipun ada cursor tersisa', async () => {
  const { apiClient } = await server.ssrLoadModule('/src/services/api.ts');
  const { fetchRecords } = await server.ssrLoadModule('/src/services/records.ts');

  const originalGet = apiClient.get;
  let captured;
  apiClient.get = async (url, config) => {
    captured = { url, config };
    return { data: { data: [], page: { limit: 20 } } };
  };

  try {
    await fetchRecords({
      limit: 20,
      page: 500,
      cursor: 'cursor-tidak-boleh-ikut',
      direction: 'forward',
      sort: 'created_at',
      order: 'desc',
    });

    assert.equal(captured.url, '/api/v1/records');
    assert.deepEqual(captured.config.params, {
      limit: 20,
      page: 500,
      direction: 'forward',
      sort: 'created_at',
      order: 'desc',
    });
    assert.equal('cursor' in captured.config.params, false);
  } finally {
    apiClient.get = originalGet;
  }
});

test('state pagination direct page lalu Next/Previous memakai cursor respons', async () => {
  const {
    createInitialPagination,
    directPage,
    firstPage,
    lastPage,
    nextPage,
    previousPage,
    resolveActivePagination,
    buildRecordsQueryParams,
  } = await server.ssrLoadModule('/src/utils/recordsPagination.ts');

  const context = {
    sort: 'created_at',
    order: 'desc',
    category: '',
    status: '',
    query: '',
  };
  const filterKey = JSON.stringify(['', '', '', 'created_at', 'desc']);
  const initial = resolveActivePagination(createInitialPagination(), filterKey);
  const jumped = directPage(initial, filterKey, 500, 75000);

  assert.equal(jumped.pageNumber, 500);
  assert.deepEqual(jumped.pages[500], {
    direction: 'forward',
    limit: 20,
    page: 500,
  });
  assert.equal('cursor' in jumped.pages[500], false);
  assert.deepEqual(
    buildRecordsQueryParams(jumped.pages[500], context),
    {
      limit: 20,
      page: 500,
      direction: 'forward',
      sort: 'created_at',
      order: 'desc',
    },
  );

  const next = nextPage(jumped, filterKey, 'next-dari-500', 75000);
  assert.equal(next.pageNumber, 501);
  assert.deepEqual(next.pages[501], {
    direction: 'forward',
    cursor: 'next-dari-500',
    limit: 20,
  });
  assert.equal('page' in next.pages[501], false);
  assert.deepEqual(buildRecordsQueryParams(next.pages[501], context), {
    limit: 20,
    cursor: 'next-dari-500',
    direction: 'forward',
    sort: 'created_at',
    order: 'desc',
  });

  const previous = previousPage(jumped, filterKey, 'prev-dari-500', 75000);
  assert.equal(previous.pageNumber, 499);
  assert.deepEqual(previous.pages[499], {
    direction: 'reverse',
    cursor: 'prev-dari-500',
    limit: 20,
  });
  assert.equal('page' in previous.pages[499], false);
  assert.deepEqual(buildRecordsQueryParams(previous.pages[499], context), {
    limit: 20,
    cursor: 'prev-dari-500',
    direction: 'reverse',
    sort: 'created_at',
    order: 'desc',
  });

  // Descriptor tetangga lama tidak boleh menutupi cursor dari respons direct page.
  const withStaleNeighbours = {
    ...jumped,
    pages: {
      ...jumped.pages,
      499: { direction: 'forward', cursor: 'lama-499', limit: 20 },
      501: { direction: 'forward', cursor: 'lama-501', limit: 20 },
    },
  };
  const freshJump = directPage(withStaleNeighbours, filterKey, 500, 75000);
  assert.equal(freshJump.pages[499], undefined);
  assert.equal(freshJump.pages[501], undefined);

  const first = firstPage(jumped, filterKey, 75000);
  assert.equal(first.pageNumber, 1);
  assert.equal(first.pages[1].page, undefined);
  assert.equal(first.pages[1].cursor, undefined);
  assert.deepEqual(buildRecordsQueryParams(first.pages[1], context), {
    limit: 20,
    direction: 'forward',
    sort: 'created_at',
    order: 'desc',
  });

  const last = lastPage(jumped, filterKey, 75000, 1500001);
  assert.equal(last.pageNumber, 75000);
  assert.deepEqual(last.pages[75000], {
    direction: 'reverse',
    limit: 1,
  });
  assert.equal('page' in last.pages[75000], false);
  assert.deepEqual(buildRecordsQueryParams(last.pages[75000], context), {
    limit: 1,
    direction: 'reverse',
    sort: 'created_at',
    order: 'desc',
  });
});

test('perubahan konteks filter/search/sort mereset pagination direct page', async () => {
  const {
    createInitialPagination,
    directPage,
    isDirectPageContextSupported,
    resolveActivePagination,
  } = await server.ssrLoadModule('/src/utils/recordsPagination.ts');

  const filterKey = JSON.stringify(['', '', '', 'created_at', 'desc']);
  const jumped = directPage(
    resolveActivePagination(createInitialPagination(), filterKey),
    filterKey,
    500,
    75000,
  );

  for (const nextContext of [
    ['', '', '', 'created_at', 'asc'],
    ['', '', '', 'amount', 'desc'],
    ['falcon', '', '', 'created_at', 'desc'],
    ['', 'electronics', '', 'created_at', 'desc'],
    ['', '', 'active', 'created_at', 'desc'],
  ]) {
    const reset = resolveActivePagination(jumped, JSON.stringify(nextContext));
    assert.equal(reset.pageNumber, 1);
    assert.deepEqual(Object.keys(reset.pages), ['1']);
    assert.equal(reset.pages[1].page, undefined);
    assert.equal(reset.pages[1].cursor, undefined);
  }

  const base = {
    limit: 20,
    sort: 'created_at',
    order: 'desc',
    category: '',
    status: '',
    query: '',
  };
  assert.equal(isDirectPageContextSupported(base), true);
  assert.equal(isDirectPageContextSupported({ ...base, limit: 10 }), false);
  assert.equal(isDirectPageContextSupported({ ...base, sort: 'amount' }), false);
  assert.equal(isDirectPageContextSupported({ ...base, order: 'asc' }), false);
  assert.equal(
    isDirectPageContextSupported({ ...base, category: 'electronics' }),
    false,
  );
  assert.equal(isDirectPageContextSupported({ ...base, status: 'active' }), false);
  assert.equal(isDirectPageContextSupported({ ...base, query: 'falcon' }), false);
});

test('validasi input nomor halaman menolak nilai tidak valid tanpa memanggil submit', async () => {
  const {
    parsePageNumberInput,
    submitPageNumberInput,
  } = await server.ssrLoadModule('/src/utils/recordsPagination.ts');

  for (const rawValue of [
    '',
    '   ',
    '0',
    '-1',
    '2.5',
    '2,5',
    'abc',
    '+2',
    '1e2',
    '999999999999999999999999',
    '75001',
  ]) {
    const parsed = parsePageNumberInput(rawValue, 75000);
    assert.equal(parsed.ok, false, `seharusnya menolak ${JSON.stringify(rawValue)}`);
  }
  assert.match(
    parsePageNumberInput('75001', 75000).message,
    /75\.000/,
  );
  assert.match(parsePageNumberInput('2', null).message, /Total halaman belum tersedia/);
  assert.deepEqual(parsePageNumberInput('500', 75000), { ok: true, page: 500 });
  assert.deepEqual(parsePageNumberInput(' 500 ', 75000), { ok: true, page: 500 });
  assert.deepEqual(parsePageNumberInput('75000', 75000), { ok: true, page: 75000 });

  let calls = [];
  const onPageSubmit = (page) => {
    calls.push(page);
    return null;
  };

  for (const rawValue of ['', '0', '-1', '2.5', 'abc', '75001']) {
    const result = submitPageNumberInput({
      rawValue,
      totalPages: 75000,
      disabled: false,
      directPageEnabled: true,
      onPageSubmit,
    });
    assert.equal(result.status, 'error');
  }
  assert.deepEqual(calls, []);

  const accepted = submitPageNumberInput({
    rawValue: '500',
    totalPages: 75000,
    disabled: false,
    directPageEnabled: true,
    onPageSubmit,
  });
  assert.deepEqual(accepted, { status: 'submitted', page: 500 });
  assert.deepEqual(calls, [500]);

  calls = [];
  assert.deepEqual(
    submitPageNumberInput({
      rawValue: '500',
      totalPages: 75000,
      disabled: true,
      directPageEnabled: true,
      onPageSubmit,
    }),
    { status: 'ignored' },
  );
  assert.deepEqual(
    submitPageNumberInput({
      rawValue: '500',
      totalPages: 75000,
      disabled: false,
      directPageEnabled: false,
      onPageSubmit,
    }),
    { status: 'ignored' },
  );
  assert.deepEqual(calls, []);

  assert.deepEqual(
    submitPageNumberInput({
      rawValue: '700',
      totalPages: 75000,
      disabled: false,
      directPageEnabled: true,
      onPageSubmit: () => 'Halaman sedang dimuat. Coba lagi setelah selesai.',
    }),
    { status: 'error', message: 'Halaman sedang dimuat. Coba lagi setelah selesai.' },
  );
});

test('state input halaman sinkron saat loading/sukses/gagal dan Escape mereset', async () => {
  const {
    createInitialPageInputState,
    getPageInputValue,
    resetPageInputState,
    resolvePageNavigation,
    shouldResetPageInputOnKey,
  } = await server.ssrLoadModule('/src/utils/recordsPagination.ts');

  assert.deepEqual(createInitialPageInputState(), { draft: null, error: null });
  assert.equal(getPageInputValue('500', null, 1), '500');
  assert.equal(getPageInputValue(null, 500, 1), '500');
  assert.equal(getPageInputValue(null, null, 500), '500');
  assert.equal(getPageInputValue(null, null, 1), '1');
  assert.deepEqual(resetPageInputState(), { draft: null, error: null });
  assert.equal(shouldResetPageInputOnKey('Escape'), true);
  assert.equal(shouldResetPageInputOnKey('Enter'), false);

  assert.deepEqual(resolvePageNavigation(1, 1), { type: 'noop' });
  assert.deepEqual(resolvePageNavigation(500, 500), { type: 'noop' });
  assert.deepEqual(resolvePageNavigation(500, 1), { type: 'first' });
  assert.deepEqual(resolvePageNavigation(1, 500), { type: 'direct', page: 500 });
});

test('loader direct page mencegah race, membatalkan request lama, dan mengembalikan error', async () => {
  const { createDirectPageLoader } = await server.ssrLoadModule(
    '/src/utils/recordsPagination.ts',
  );

  function deferred() {
    let resolve;
    let reject;
    const promise = new Promise((res, rej) => {
      resolve = res;
      reject = rej;
    });
    return { promise, resolve, reject };
  }

  const calls = [];
  const loader = createDirectPageLoader((page, signal) => {
    const pending = deferred();
    calls.push({ page, signal, ...pending });
    return pending.promise;
  });

  const first = loader.load(500);
  assert.equal(loader.isPending(), true);
  assert.equal(calls.length, 1);
  assert.equal(calls[0].page, 500);
  assert.equal(calls[0].signal.aborted, false);

  const second = loader.load(700);
  assert.equal(calls[0].signal.aborted, true);
  assert.equal(calls.length, 2);
  assert.equal(calls[1].page, 700);

  calls[0].resolve();
  assert.deepEqual(await first, { status: 'superseded' });
  calls[1].resolve();
  assert.deepEqual(await second, { status: 'success' });
  assert.equal(loader.isPending(), false);

  const failing = createDirectPageLoader(() => Promise.reject(new Error('gagal')));
  const failureResult = await failing.load(600);
  assert.equal(failureResult.status, 'failure');
  assert.equal(failureResult.error.message, 'gagal');
  assert.equal(failing.isPending(), false);

  const cancelDeferred = deferred();
  let cancelSignal;
  const cancellable = createDirectPageLoader((_page, signal) => {
    cancelSignal = signal;
    return cancelDeferred.promise;
  });
  const canceled = cancellable.load(800);
  cancellable.cancel();
  assert.equal(cancelSignal.aborted, true);
  assert.equal(cancellable.isPending(), false);
  cancelDeferred.resolve();
  assert.deepEqual(await canceled, { status: 'superseded' });
});

test('RecordsPagination menampilkan halaman/total, tanpa tombol Go/Apply, dan input disabled di luar scope', async () => {
  const React = await import('react');
  const { renderToStaticMarkup } = await import('react-dom/server');
  const { RecordsPagination } = await server.ssrLoadModule(
    '/src/components/records/RecordsPagination.tsx',
  );

  const baseProps = {
    pageNumber: 500,
    totalPages: 75000,
    hasPrevious: true,
    hasNext: true,
    disabled: false,
    isLoadingPage: false,
    directPageEnabled: true,
    pendingPage: null,
    pageError: null,
    onPageErrorDismiss: () => {},
    onFirst: () => {},
    onPrevious: () => {},
    onNext: () => {},
    onLast: () => {},
    onPageSubmit: () => null,
  };

  const markup = renderToStaticMarkup(React.createElement(RecordsPagination, baseProps));
  assert.match(markup, /name="page"/);
  assert.match(markup, /value="500"/);
  assert.match(markup, /Halaman/);
  assert.match(markup, /dari 75\.000/);
  assert.match(markup, /role="status"/);

  const buttonTags = markup.match(/<button\b/g) ?? [];
  assert.equal(buttonTags.length, 4);
  assert.equal(markup.includes('type="submit"'), false);

  const buttonLabels = [
    ...markup.matchAll(/<button\b[^>]*aria-label="([^"]+)"/g),
  ].map((match) => match[1]);
  assert.deepEqual(buttonLabels, [
    'Halaman pertama',
    'Halaman sebelumnya',
    'Halaman berikutnya',
    'Halaman terakhir',
  ]);
  assert.equal(/>\s*(Go|Lompat|Terapkan|Apply)\s*</i.test(markup), false);

  const formMarkup = markup.match(/<form[^>]*>[\s\S]*?<\/form>/)?.[0] ?? '';
  assert.match(formMarkup, /<input[^>]*name="page"/);
  assert.equal(formMarkup.includes('<button'), false);

  const pendingMarkup = renderToStaticMarkup(
    React.createElement(RecordsPagination, {
      ...baseProps,
      disabled: true,
      isLoadingPage: true,
      pendingPage: 750,
    }),
  );
  assert.match(pendingMarkup, /<input[^>]*value="750"/);
  assert.match(pendingMarkup, /<input[^>]*disabled=""/);
  assert.match(pendingMarkup, /Memuat halaman/);

  const unsupportedMarkup = renderToStaticMarkup(
    React.createElement(RecordsPagination, {
      ...baseProps,
      directPageEnabled: false,
    }),
  );
  const unsupportedInput = unsupportedMarkup.match(/<input[^>]*>/)?.[0] ?? '';
  assert.match(unsupportedInput, /disabled=""/);
  assert.match(unsupportedInput, /Navigasi halaman langsung hanya tersedia/);
  assert.match(unsupportedMarkup, /Navigasi halaman langsung hanya tersedia/);

  const errorMarkup = renderToStaticMarkup(
    React.createElement(RecordsPagination, {
      ...baseProps,
      pageError: 'Nomor halaman harus antara 1 dan 75.000.',
    }),
  );
  assert.match(errorMarkup, /role="alert"/);
  assert.match(errorMarkup, /Nomor halaman harus antara 1 dan 75\.000\./);
  assert.match(errorMarkup, /aria-invalid="true"/);
});

test('request direct page gagal mempertahankan halaman aktif dan memakai pesan error API', async () => {
  const {
    createDirectPageLoader,
    createInitialPagination,
    getPageInputValue,
    resolveActivePagination,
  } = await server.ssrLoadModule('/src/utils/recordsPagination.ts');
  const { ApiClientError, getApiErrorMessage } = await server.ssrLoadModule(
    '/src/utils/apiError.ts',
  );

  const page = resolveActivePagination(
    createInitialPagination(),
    JSON.stringify(['', '', '', 'created_at', 'desc']),
  );
  const loader = createDirectPageLoader(() =>
    Promise.reject(
      new ApiClientError(
        'PAGE_GENERATION_UNAVAILABLE',
        'Anchor halaman sedang tidak tersedia.',
        503,
      ),
    ),
  );

  const result = await loader.load(500);
  assert.equal(result.status, 'failure');
  assert.equal(
    getApiErrorMessage(result.error),
    'Anchor halaman sedang tidak tersedia.',
  );
  // Saat gagal, pendingPage dibersihkan dan input kembali ke halaman aktif terakhir.
  assert.equal(getPageInputValue(null, null, page.pageNumber), '1');
  assert.equal(page.pageNumber, 1);
  assert.equal(loader.isPending(), false);
});

test('regresi cursor pagination lama tetap mengirim filter/search/sort tanpa page', async () => {
  const {
    buildRecordsQueryParams,
    createInitialPagination,
    nextPage,
    previousPage,
    resolveActivePagination,
  } = await server.ssrLoadModule('/src/utils/recordsPagination.ts');

  const filterKey = JSON.stringify(['falcon', 'electronics', 'active', 'amount', 'asc']);
  const initial = resolveActivePagination(createInitialPagination(), filterKey);
  const context = {
    sort: 'amount',
    order: 'asc',
    category: 'electronics',
    status: 'active',
    query: 'falcon',
  };

  assert.deepEqual(buildRecordsQueryParams(initial.pages[1], context), {
    limit: 20,
    direction: 'forward',
    category: 'electronics',
    status: 'active',
    q: 'falcon',
    sort: 'amount',
    order: 'asc',
  });

  const next = nextPage(initial, filterKey, 'cursor-halaman-2', 75000);
  assert.deepEqual(buildRecordsQueryParams(next.pages[2], context), {
    limit: 20,
    cursor: 'cursor-halaman-2',
    direction: 'forward',
    category: 'electronics',
    status: 'active',
    q: 'falcon',
    sort: 'amount',
    order: 'asc',
  });
  assert.equal('page' in buildRecordsQueryParams(next.pages[2], context), false);

  const back = previousPage(next, filterKey, 'prev-cursor-diabaikan', 75000);
  assert.equal(back.pageNumber, 1);
  assert.equal(back.pages[1].cursor, undefined);
  assert.equal(back.pages[1].page, undefined);
});
