import type { BankTransaction } from '../../types';

interface Props {
  transactions: BankTransaction[];
  printingIds: number[];
}

const TYPE_COLOR: Record<string, string> = {
  LOAN: 'bg-[#ffe3a3] text-[#6b4a00]',
  BUY: 'bg-[#cfe0ff] text-[#173f8f]',
  SELL: 'bg-[#c8f5df] text-[#0d5a3a]',
  INTEREST: 'bg-[#ffd0dc] text-[#8a1c3c]',
  SETTLE: 'bg-[#e1d4ff] text-[#4a2aa0]',
  RESTART: 'bg-paper-ink text-paper',
};

export function Ledger({ transactions, printingIds }: Props) {
  return (
    <div className="mt-4">
      <div className="mb-2 flex items-center justify-between text-sm font-black text-paper-ink">
        <span>お取引のきろく</span>
        {printingIds.length > 0 && (
          <span className="rounded-full bg-star px-2.5 py-0.5 text-xs text-[#3a2a00]" role="status">
            記帳中... ｶﾁｬｶﾁｬ
          </span>
        )}
      </div>

      <div className="max-h-80 overflow-auto rounded-xl bg-white/70">
        <table className="w-full border-collapse text-xs text-paper-ink">
          <thead className="sticky top-0 bg-paper text-paper-dim">
            <tr>
              <th className="px-2 py-2 text-left">種類</th>
              <th className="px-2 py-2 text-left">内容</th>
              <th className="px-2 py-2 text-right">金額</th>
              <th className="px-2 py-2 text-right">残高</th>
            </tr>
          </thead>
          <tbody>
            {transactions.length === 0 ? (
              <tr>
                <td colSpan={4} className="px-2 py-6 text-center text-paper-dim">
                  まだ取引がないよ。株を買ってみよう！
                </td>
              </tr>
            ) : (
              transactions.map((tx) => (
                <tr key={tx.id} className={`border-t border-paper-ink/10 ${printingIds.includes(tx.id) ? 'animate-print' : ''}`}>
                  <td className="px-2 py-1.5">
                    <span className={`rounded-full px-2 py-0.5 font-bold ${TYPE_COLOR[tx.type] ?? 'bg-paper text-paper-ink'}`}>
                      {tx.type}
                    </span>
                  </td>
                  <td className="px-2 py-1.5">{tx.description}</td>
                  <td className={`px-2 py-1.5 text-right font-bold tabular-nums ${tx.amount >= 0 ? 'text-[#1a8a5a]' : 'text-[#c2305a]'}`}>
                    {tx.amount >= 0 ? '+' : ''}{tx.amount.toLocaleString()}
                  </td>
                  <td className={`px-2 py-1.5 text-right tabular-nums ${tx.balance_after < 0 ? 'font-bold text-[#c2305a]' : ''}`}>
                    {tx.balance_after.toLocaleString()}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
