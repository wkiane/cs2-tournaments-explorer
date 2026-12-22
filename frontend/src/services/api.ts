export const BASE_URL: string = import.meta.env.VITE_API_URL ?? 'http://localhost:3000/api';

export class ApiError extends Error {
  status: number;
  code: string;
  /** Segundos do header Retry-After, se presente e válido. */
  retryAfter?: number;

  constructor(status: number, code: string, message: string, retryAfter?: number) {
    super(message);
    this.status = status;
    this.code = code;
    this.retryAfter = retryAfter;
  }
}

/** Erro vindo do evento `error` do stream (a pergunta já tinha sido aceita). */
export class StreamError extends ApiError {}

type ErrorBody = { error?: { code?: string; message?: string } };

/** Cliente base. Lança ApiError para respostas não-ok; erros de rede propagam como TypeError. */
export async function fetchOk(path: string, init?: RequestInit): Promise<Response> {
  const res = await fetch(`${BASE_URL}${path}`, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  });
  if (!res.ok) {
    const body = (await res.json().catch(() => null)) as ErrorBody | null;
    const ra = Number(res.headers.get('Retry-After'));
    throw new ApiError(res.status, body?.error?.code ?? 'UNKNOWN', body?.error?.message ?? res.statusText, Number.isInteger(ra) && ra >= 1 ? ra : undefined);
  }
  return res;
}

export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetchOk(path, init);
  return res.status === 204 ? (undefined as T) : ((await res.json()) as T);
}
