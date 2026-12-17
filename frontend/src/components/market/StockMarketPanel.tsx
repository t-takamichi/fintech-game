import { useState } from 'react';
import { ShoppingCart } from 'lucide-react';
import { api } from '../../api';
import { errorMessage, signedYen, yen } from '../../lib/format';
import type { Portfolio, StockView } from '../../types';
import { Banner } from '../ui/Banner';
import { Panel } from '../ui/Panel';
import { StockCard } from './StockCard';

interface Props {
  subjectId: string;
  stocks: StockView[];
  portfolio: Portfolio | null;
  isFrozen: boolean;
  onTraded: () => void;
}

export function StockMarketPanel({ subjectId, stocks, portfolio, isFrozen, onTraded }: Props) {
  const [quantities, setQuantities] = useState<Record<string, number>>({});
  const [busyCode, setBusyCode] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [message, setMessage] = useState<string | null>(null);

  const holdings = new Map(portfolio?.holdings.map((h) => [h.stock_code, h]) ?? []);
  const qtyOf = (code: string) => Math.max(1, quantities[code] ?? 10);

  const handleTrade = async (code: string, side: 'BUY' | 'SELL') => {
    const qty = qtyOf(code);
    setBusyCode(code);
    setError(null);
    setMessage(null);
    try {
      if (side === 'BUY') {
        await api.buyStock(subjectId, code, qty);
        setMessage(`${code} を ${qty}株 買いました`);
      } else {
        await api.sellStock(subjectId, code, qty);
        setMessage(`${code} を ${qty}株 売りました`);
      }
      onTraded();
    } catch (err) {
      setError(errorMessage(err, '取引できませんでした'));
    } finally {
      setBusyCode(null);
    }
  };

  return (
    <Panel
      title="星の市場"
      icon={<ShoppingCart size={20} aria-hidden />}
      aside={
        portfolio && (
          <div className="flex gap-4 text-sm text-dim">
            <span>株の合計 <strong className="text-ink">{yen(portfolio.total_market_value)}</strong></span>
            <span className={portfolio.total_pnl >= 0 ? 'text-mint' : 'text-coral'}>
              損益 {signedYen(portfolio.total_pnl)}
            </span>
          </div>
        )
      }
    >
      {error && <Banner tone="error">{error}</Banner>}
      {message && <Banner tone="success">{message}</Banner>}

      <ul className="m-0 grid list-none grid-cols-[repeat(auto-fill,minmax(290px,1fr))] gap-3.5 p-0">
        {stocks.map((st) => (
          <StockCard
            key={st.code}
            stock={st}
            held={holdings.get(st.code)}
            quantity={qtyOf(st.code)}
            disabled={isFrozen || busyCode === st.code}
            onQuantityChange={(q) => setQuantities((prev) => ({ ...prev, [st.code]: q }))}
            onTrade={(side) => void handleTrade(st.code, side)}
          />
        ))}
      </ul>
    </Panel>
  );
}
