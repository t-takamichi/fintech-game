import { Coins } from 'lucide-react';
import { yen, signedYen } from '../../lib/format';
import { planetTheme } from '../../lib/planets';
import type { HoldingItem, StockView } from '../../types';
import { Delta } from '../ui/Delta';

interface Props {
  stock: StockView;
  held?: HoldingItem;
  quantity: number;
  disabled: boolean;
  onQuantityChange: (qty: number) => void;
  onTrade: (side: 'BUY' | 'SELL') => void;
}

export function StockCard({ stock, held, quantity, disabled, onQuantityChange, onTrade }: Props) {
  const theme = planetTheme(stock.code);
  const diff = stock.current_price - stock.previous_price;

  return (
    <li className="flex flex-col gap-3 rounded-[22px_12px_22px_12px] border border-glass-line bg-space-0/45 p-4">
      <div className="flex items-start gap-3">
        <span
          aria-hidden
          className="grid size-12 shrink-0 place-items-center rounded-full text-2xl"
          style={{ background: `radial-gradient(circle at 32% 28%, ${theme.light}, ${theme.dark} 80%)` }}
        >
          {theme.emoji}
        </span>
        <div className="min-w-0 flex-1">
          <h3 className="font-black">{stock.name}</h3>
          <p className="text-xs text-dim">{stock.description}</p>
        </div>
        <div className="text-right">
          <strong className="block text-lg tabular-nums">{yen(stock.current_price)}</strong>
          <Delta value={diff} />
        </div>
      </div>

      <div className="flex flex-wrap items-center justify-between gap-2 text-sm text-dim">
        <span className="inline-flex items-center gap-1.5">
          <Coins size={14} aria-hidden /> もっている数
          <strong className="text-ink">{held?.quantity ?? 0}</strong>株
        </span>
        {held && (
          <span className={held.unrealized_pnl >= 0 ? 'text-mint' : 'text-coral'}>
            いまの損益 {signedYen(held.unrealized_pnl)}
          </span>
        )}
      </div>

      <div className="flex gap-2">
        <label className="sr-only" htmlFor={`qty-${stock.code}`}>{stock.name}の株数</label>
        <input
          id={`qty-${stock.code}`}
          type="number"
          min={1}
          max={10000}
          className="input w-24 py-1.5"
          value={quantity}
          disabled={disabled}
          onChange={(e) => onQuantityChange(Math.max(1, Number(e.target.value) || 1))}
        />
        <button type="button" className="btn btn-mint btn-sm flex-1" disabled={disabled} onClick={() => onTrade('BUY')}>
          買う
        </button>
        <button
          type="button"
          className="btn btn-coral btn-sm flex-1"
          disabled={disabled || !held || held.quantity < quantity}
          onClick={() => onTrade('SELL')}
        >
          売る
        </button>
      </div>
    </li>
  );
}
