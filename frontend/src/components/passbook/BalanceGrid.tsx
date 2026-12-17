import { AlertTriangle } from 'lucide-react';
import { yen } from '../../lib/format';
import type { BankAccountStatus } from '../../types';

interface Props {
  status: BankAccountStatus | null;
  stockValue: number;
}

function Stat({ label, value, tone = '', alert = false }: { label: string; value: string; tone?: string; alert?: boolean }) {
  return (
    <div className={`rounded-xl bg-white/70 px-3.5 py-2.5 ${alert ? 'animate-blink ring-2 ring-coral' : ''}`}>
      <span className="block text-xs font-bold text-paper-dim">{label}</span>
      <strong className={`text-lg font-black tabular-nums ${tone}`}>{value}</strong>
    </div>
  );
}

export function BalanceGrid({ status, stockValue }: Props) {
  const balance = status?.balance ?? 0;
  const loan = status?.loan_principal ?? 0;
  const netWorth = balance + stockValue - loan;
  const inDebt = balance < 0 || (status?.net_asset ?? 0) < 0;

  return (
    <>
      <div className="grid grid-cols-2 gap-2.5">
        <Stat label="ふだんの預金" value={yen(balance)} alert={balance < 0} />
        <Stat label="借りているお金" value={`-${yen(loan)}`} tone="text-[#c2305a]" />
        <Stat label="もっている株の値段" value={yen(stockValue)} tone="text-[#2f6fd6]" />
        <Stat label="ほんとうの財産" value={yen(netWorth)} tone={netWorth < 0 ? 'text-[#c2305a]' : 'text-[#1a8a5a]'} alert={netWorth < 0} />
      </div>

      {inDebt && (
        <div className="mt-3 flex items-center gap-2 rounded-xl bg-coral/20 px-3 py-2 text-sm font-bold text-[#8a1c3c]">
          <AlertTriangle size={16} aria-hidden className="shrink-0" />
          {balance < 0
            ? 'あぶない！ 預金がマイナスになっているよ'
            : 'まだ借りたお金を返せていないよ'}
        </div>
      )}
    </>
  );
}
