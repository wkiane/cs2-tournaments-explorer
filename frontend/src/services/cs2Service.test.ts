import { afterEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from './api';
import { cs2Service } from './cs2Service';

const stub = (status: number, body: unknown) => {
  const f = vi.fn().mockResolvedValue(new Response(JSON.stringify(body), { status }));
  vi.stubGlobal('fetch', f);
  return f;
};

afterEach(() => vi.unstubAllGlobals());

describe('cs2Service', () => {
  it('matches monta a query com filtros e paginação', async () => {
    const f = stub(200, { matches: [], total: 0, page: 2, perPage: 10, totalPages: 0 });
    await cs2Service.matches({ event: 'pgl', team: 'furia', page: 2, perPage: 10 });
    expect(f.mock.calls[0][0]).toMatch(/\/matches\?page=2&perPage=10&event=pgl&team=furia$/);
  });

  it('matches omite filtros ausentes', async () => {
    const f = stub(200, { matches: [], total: 0, page: 1, perPage: 20, totalPages: 0 });
    await cs2Service.matches({ page: 1, perPage: 20 });
    expect(f.mock.calls[0][0]).toMatch(/\/matches\?page=1&perPage=20$/);
  });

  it('events desembrulha a lista', async () => {
    stub(200, { events: [{ slug: 'a' }] });
    expect(await cs2Service.events()).toEqual([{ slug: 'a' }]);
  });

  it('team 404 lança ApiError com o código do contrato', async () => {
    stub(404, { error: { code: 'TEAM_NOT_FOUND', message: 'x' } });
    await expect(cs2Service.team('nope')).rejects.toMatchObject({ status: 404, code: 'TEAM_NOT_FOUND' });
    await expect(cs2Service.team('nope')).rejects.toBeInstanceOf(ApiError);
  });
});
