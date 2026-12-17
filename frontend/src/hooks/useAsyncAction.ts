import { useState } from 'react';

/** 二度押しを防ぎながら非同期処理を実行する */
export function useAsyncAction(action: () => Promise<void>) {
  const [busy, setBusy] = useState(false);
  const run = async () => {
    if (busy) return;
    setBusy(true);
    try {
      await action();
    } finally {
      setBusy(false);
    }
  };
  return { run, busy };
}
