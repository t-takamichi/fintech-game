export const yen = (n: number) => `${n.toLocaleString()}円`;

export const signed = (n: number) => (n >= 0 ? `+${n.toLocaleString()}` : n.toLocaleString());

export const signedYen = (n: number) => `${signed(n)}円`;

export const percentChange = (current: number, previous: number) =>
  previous > 0 ? Math.round(((current - previous) / previous) * 100) : 0;

export const errorMessage = (err: unknown, fallback: string) =>
  err instanceof Error ? err.message : fallback;
