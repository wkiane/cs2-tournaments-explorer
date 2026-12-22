import { afterEach, describe, expect, it, vi } from 'vitest';
import { createConversation, deleteConversation, getConversation, listConversations, sendMessage } from './chatService';

afterEach(() => vi.unstubAllGlobals());

const conv = { id: 'a', title: 'Nova conversa', createdAt: '2026-12-21T14:00:00Z', updatedAt: '2026-12-21T14:00:00Z', usage: { inputTokens: 0, outputTokens: 0 } };
const stub = (status: number, body?: unknown) => {
  const fn = vi.fn().mockResolvedValue(new Response(body === undefined ? null : JSON.stringify(body), { status }));
  vi.stubGlobal('fetch', fn);
  return fn;
};

describe('chatService', () => {
  it('listConversations desembrulha a lista', async () => {
    const fn = stub(200, { conversations: [conv] });
    expect(await listConversations()).toEqual([conv]);
    expect(fn.mock.calls[0][0]).toMatch(/\/conversations$/);
  });

  it('createConversation faz POST sem corpo', async () => {
    const fn = stub(201, conv);
    expect(await createConversation()).toEqual(conv);
    expect(fn.mock.calls[0][1].method).toBe('POST');
    expect(fn.mock.calls[0][1].body).toBeUndefined();
  });

  it('getConversation busca por id; 404 vira ApiError', async () => {
    const fn = stub(404, { error: { code: 'CONVERSATION_NOT_FOUND', message: 'x' } });
    await expect(getConversation('zzz')).rejects.toMatchObject({ status: 404, code: 'CONVERSATION_NOT_FOUND' });
    expect(fn.mock.calls[0][0]).toMatch(/\/conversations\/zzz$/);
  });

  it('deleteConversation aceita 204', async () => {
    const fn = stub(204);
    await expect(deleteConversation('a')).resolves.toBeUndefined();
    expect(fn.mock.calls[0][1].method).toBe('DELETE');
  });

  const sse = (...events: [string, unknown][]) => events.map(([e, d]) => `event: ${e}\ndata: ${JSON.stringify(d)}\n\n`).join('');
  const stream = (body: string | ReadableStream) => {
    const fn = vi.fn().mockResolvedValue(new Response(body, { status: 200, headers: { 'Content-Type': 'text/event-stream; charset=utf-8' } }));
    vi.stubGlobal('fetch', fn);
    return fn;
  };
  const done = { conversation: conv, messages: [{ id: 1 }, { id: 2 }] };

  it('sendMessage envia {content}, repassa tool e delta e resolve no done', async () => {
    const tool = { name: 'search_matches', input: { stage: 'Grand final' } };
    const fn = stream(sse(['tool', tool], ['ping', 'x'], ['delta', { text: 'Olá ' }], ['delta', { text: 'mundo' }], ['done', done]));
    const onTool = vi.fn();
    const onDelta = vi.fn();
    await expect(sendMessage('a', 'oi', { onTool, onDelta })).resolves.toEqual(done);
    expect(onTool).toHaveBeenCalledWith(tool);
    expect(onDelta.mock.calls.flat()).toEqual(['Olá ', 'mundo']);
    expect(fn.mock.calls[0][0]).toMatch(/\/conversations\/a\/messages$/);
    expect(JSON.parse(fn.mock.calls[0][1].body as string)).toEqual({ content: 'oi' });
  });

  it.each([['AI_ERROR', 502], ['CONVERSATION_NOT_FOUND', 404], ['INTERNAL_ERROR', 500]])('evento error %s vira ApiError', async (code, status) => {
    stream(sse(['delta', { text: 'par' }], ['error', { error: { code, message: 'falhou' } }]));
    await expect(sendMessage('a', 'x')).rejects.toMatchObject({ code, status, message: 'falhou' });
  });

  it('conexão encerrada sem done nem error vira STREAM_CUT', async () => {
    stream(sse(['delta', { text: 'par' }]));
    await expect(sendMessage('a', 'x')).rejects.toMatchObject({ code: 'STREAM_CUT', status: 200 });
  });

  it('erro de rede no meio da leitura vira STREAM_CUT', async () => {
    stream(new ReadableStream({ start: (c) => c.error(new TypeError('network error')) }));
    await expect(sendMessage('a', 'x')).rejects.toMatchObject({ code: 'STREAM_CUT' });
  });

  it('API antiga (201 em JSON) vira NOT_STREAM', async () => {
    stub(201, done);
    await expect(sendMessage('a', 'x')).rejects.toMatchObject({ code: 'NOT_STREAM', status: 201 });
  });

  it('erro antes do stream continua vindo do JSON', async () => {
    stub(503, { error: { code: 'AI_UNAVAILABLE', message: 'sem chave' } });
    await expect(sendMessage('a', 'x')).rejects.toMatchObject({ status: 503, code: 'AI_UNAVAILABLE' });
  });

  it.each([['42', 42], [null, undefined], ['abc', undefined], ['0', undefined], ['1.5', undefined]])(
    'request preenche retryAfter a partir de Retry-After=%s',
    async (header, expected) => {
      vi.stubGlobal(
        'fetch',
        vi.fn().mockResolvedValue(
          new Response(JSON.stringify({ error: { code: 'RATE_LIMITED', message: 'x' } }), {
            status: 429,
            headers: header ? { 'Retry-After': header } : {},
          }),
        ),
      );
      await expect(sendMessage('a', 'oi')).rejects.toMatchObject({ status: 429, retryAfter: expected });
    },
  );
});
