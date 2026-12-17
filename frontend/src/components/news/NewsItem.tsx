import { Bot } from 'lucide-react';
import type { BatchExecutionResult } from '../../types';

const ACTION_STYLE: Record<string, string> = {
  BUY: 'bg-mint/20 text-mint',
  SELL: 'bg-coral/20 text-coral',
  HOLD: 'bg-white/10 text-dim',
};
const ACTION_LABEL: Record<string, string> = { BUY: '買い', SELL: '売り', HOLD: '様子見' };

export function NewsItem({ item }: { item: BatchExecutionResult }) {
  return (
    <li className="rounded-[14px] border border-glass-line bg-space-0/45 p-3.5">
      <div className="mb-1.5 flex flex-wrap gap-1.5 text-xs font-black">
        <span className="rounded-full bg-nebula px-2.5 py-0.5">第{item.cycle}回の変動</span>
        {item.liquidation_ran && <span className="rounded-full bg-coral px-2.5 py-0.5 text-[#4a0a1c]">最終精算</span>}
        {item.used_ai && <span className="rounded-full bg-cyan px-2.5 py-0.5 text-[#05343a]">Gemini AI</span>}
      </div>
      <p className="text-sm">{item.news_summary}</p>
      <div className="mt-2 flex flex-wrap gap-1.5">
        {item.decisions.map((d) => (
          <span
            key={d.stock_code}
            className={`inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-xs ${ACTION_STYLE[d.action] ?? ACTION_STYLE.HOLD}`}
          >
            <Bot size={12} aria-hidden /> {d.stock_code} {ACTION_LABEL[d.action] ?? d.action}（{d.reason}）
          </span>
        ))}
      </div>
    </li>
  );
}
