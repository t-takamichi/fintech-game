import { useState } from 'react';
import { BookOpen, ShieldAlert, Volume2, VolumeX } from 'lucide-react';
import type { BankAccountStatus, BankTransaction } from '../../types';
import { BalanceGrid } from './BalanceGrid';
import { CreditScore } from './CreditScore';
import { Ledger } from './Ledger';
import { usePassbookEffects } from './usePassbookEffects';

interface Props {
  subjectId: string;
  status: BankAccountStatus | null;
  transactions: BankTransaction[];
  stockValue: number;
  onPrinted: () => void;
}

/** 画面で唯一の「紙もの」。夜空の上に置かれた通帳 */
export function PassbookPanel({ subjectId, status, transactions, stockValue, onPrinted }: Props) {
  const [soundEnabled, setSoundEnabled] = useState(true);
  const { printingIds } = usePassbookEffects({ subjectId, status, transactions, soundEnabled, onPrinted });

  return (
    <aside className="rounded-[10px_28px_28px_10px] border-l-[14px] border-nebula bg-paper p-5 text-paper-ink shadow-[0_24px_60px_rgb(0_0_0/0.45)]">
      <div className="mb-4 flex items-start justify-between gap-3">
        <div className="flex items-center gap-2.5">
          <BookOpen size={22} aria-hidden className="text-nebula" />
          <div>
            <h2 className="text-lg leading-tight font-black">ミライ銀行 つうちょう</h2>
            <span className="text-xs text-paper-dim">口座番号 {subjectId.slice(0, 14)}...</span>
          </div>
        </div>
        <button
          type="button"
          className="rounded-full p-2 text-paper-dim hover:bg-paper-ink/10"
          aria-label={soundEnabled ? '効果音をオフにする' : '効果音をオンにする'}
          onClick={() => setSoundEnabled((v) => !v)}
        >
          {soundEnabled ? <Volume2 size={18} /> : <VolumeX size={18} />}
        </button>
      </div>

      {status?.is_frozen && (
        <div role="alert" className="mb-3 flex gap-2.5 rounded-xl bg-coral px-3.5 py-3 text-[#4a0a1c]">
          <ShieldAlert size={22} aria-hidden className="shrink-0" />
          <div>
            <strong>ゲームオーバー</strong>
            <p className="text-sm">いまは取引できません。きろくは見られるよ。「もう一度ぼうけんする」でやり直せるよ。</p>
          </div>
        </div>
      )}

      <BalanceGrid status={status} stockValue={stockValue} />
      <CreditScore score={status?.credit_score ?? 3} />
      <Ledger transactions={transactions} printingIds={printingIds} />
    </aside>
  );
}
