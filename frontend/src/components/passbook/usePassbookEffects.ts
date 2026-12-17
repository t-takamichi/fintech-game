import { useEffect, useRef, useState } from 'react';
import { api } from '../../api';
import { playPassbookPrintSound, playWarningSound } from '../../sound';
import type { BankAccountStatus, BankTransaction } from '../../types';

interface Args {
  subjectId: string;
  status: BankAccountStatus | null;
  transactions: BankTransaction[];
  soundEnabled: boolean;
  onPrinted: () => void;
}

/** 警告音と「記帳」演出（未記帳の明細を一定時間後に記帳済みにする） */
export function usePassbookEffects({ subjectId, status, transactions, soundEnabled, onPrinted }: Args) {
  const [printingIds, setPrintingIds] = useState<number[]>([]);
  const warnedRef = useRef(false);
  const printingLockRef = useRef(false);

  useEffect(() => {
    if (status && (status.balance < 0 || status.is_frozen)) {
      if (soundEnabled && !warnedRef.current) {
        playWarningSound();
        warnedRef.current = true;
      }
    } else {
      warnedRef.current = false;
    }
  }, [status, soundEnabled]);

  useEffect(() => {
    const unprinted = transactions.filter((t) => !t.is_printed);
    if (unprinted.length === 0 || printingLockRef.current) return;

    printingLockRef.current = true;
    const ids = unprinted.map((t) => t.id);
    setPrintingIds(ids);
    if (soundEnabled) playPassbookPrintSound();

    const timer = window.setTimeout(async () => {
      try {
        await api.markPrinted(subjectId, ids);
        onPrinted();
      } catch {
        // 次回の更新で再試行
      } finally {
        setPrintingIds([]);
        printingLockRef.current = false;
      }
    }, 900);

    return () => {
      window.clearTimeout(timer);
      printingLockRef.current = false;
    };
  }, [transactions, subjectId, soundEnabled, onPrinted]);

  return { printingIds };
}
