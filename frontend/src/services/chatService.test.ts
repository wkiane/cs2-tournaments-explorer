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

  it('sendMessage envia {content} e retorna as duas mensagens', async () => {
    const fn = stub(201, { conversation: conv, messages: [{ id: 1 }, { id: 2 }] });
    const res = await sendMessage('a', 'oi');
    expect(res.messages).toHaveLength(2);
    expect(fn.mock.calls[0][0]).toMatch(/\/conversations\/a\/messages$/);
    expect(JSON.parse(fn.mock.calls[0][1].body as string)).toEqual({ content: 'oi' });
  });

  it('sendMessage propaga AI_ERROR', async () => {
    stub(502, { error: { code: 'AI_ERROR', message: 'falhou' } });
    await expect(sendMessage('a', 'x')).rejects.toMatchObject({ status: 502, code: 'AI_ERROR' });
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
