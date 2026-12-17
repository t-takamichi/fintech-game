import type {
  AuthResponse,
  BankAccountStatus,
  BankTransaction,
  BatchExecutionResult,
  BoardPostView,
  PlayerProfile,
  Portfolio,
  StockView,
} from './types';

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    headers: {
      'Content-Type': 'application/json',
      ...(options?.headers || {}),
    },
    ...options,
  });
  if (res.status === 204) {
    return undefined as T;
  }
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || data.message || `HTTP ${res.status}`);
  }
  return data as T;
}

export const api = {
  // Account
  register: (username: string, password: string, display_name: string) =>
    request<AuthResponse>('/api/account/register', {
      method: 'POST',
      body: JSON.stringify({ username, password, display_name }),
    }),

  login: (username: string, password: string) =>
    request<AuthResponse>('/api/account/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),

  getProfile: (subjectId: string) =>
    request<PlayerProfile>(`/api/account/${encodeURIComponent(subjectId)}`),

  replay: (subjectId: string) =>
    request<PlayerProfile>(`/api/account/${encodeURIComponent(subjectId)}/replay`, {
      method: 'POST',
    }),

  // Bank
  getBankStatus: (subjectId: string) =>
    request<BankAccountStatus>(`/api/bank/account/${encodeURIComponent(subjectId)}/status`),

  getBankHistory: (subjectId: string) =>
    request<BankTransaction[]>(`/api/bank/account/${encodeURIComponent(subjectId)}/history`),

  markPrinted: (subjectId: string, ids: number[]) =>
    request<void>(`/api/bank/account/${encodeURIComponent(subjectId)}/history/print`, {
      method: 'PATCH',
      body: JSON.stringify({ ids }),
    }),

  // Stock
  listStocks: () => request<StockView[]>('/api/stock/stocks'),

  getPortfolio: (subjectId: string) =>
    request<Portfolio>(`/api/stock/portfolio/${encodeURIComponent(subjectId)}`),

  buyStock: (subjectId: string, stockCode: string, quantity: number) =>
    request('/api/stock/buy', {
      method: 'POST',
      body: JSON.stringify({
        subject_id: subjectId,
        stock_code: stockCode,
        quantity,
        idempotency_key: crypto.randomUUID(),
      }),
    }),

  sellStock: (subjectId: string, stockCode: string, quantity: number) =>
    request('/api/stock/sell', {
      method: 'POST',
      body: JSON.stringify({
        subject_id: subjectId,
        stock_code: stockCode,
        quantity,
        idempotency_key: crypto.randomUUID(),
      }),
    }),

  // Economy & Board
  listNews: (limit = 10) => request<BatchExecutionResult[]>(`/api/economy/news?limit=${limit}`),

  runEconomyBatch: (forceLiquidate = false) =>
    request<BatchExecutionResult>('/internal/economy/batch/run', {
      method: 'POST',
      body: JSON.stringify({ force_liquidate: forceLiquidate }),
    }),

  listBoardPosts: (limit = 30) => request<BoardPostView[]>(`/api/board/posts?limit=${limit}`),

  createBoardPost: (authorName: string, stockCode: string, content: string) =>
    request<BoardPostView>('/api/board/posts', {
      method: 'POST',
      body: JSON.stringify({
        author_name: authorName,
        stock_code: stockCode,
        content,
      }),
    }),
};
