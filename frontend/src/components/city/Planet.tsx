import { TrendingDown, TrendingUp } from 'lucide-react';
import { percentChange } from '../../lib/format';
import { planetTheme } from '../../lib/planets';
import type { StockView } from '../../types';

interface Props {
  stock: StockView;
  held: boolean;
  /** 星ごとに浮かぶタイミングをずらす */
  index: number;
}

export function Planet({ stock, held, index }: Props) {
  const theme = planetTheme(stock.code);
  const size = 76 + stock.city_level * 16;
  const lit = stock.city_level >= 3 || held;
  const pct = percentChange(stock.current_price, stock.previous_price);
  const up = pct >= 0;

  return (
    <li
      className="flex min-w-28 animate-float flex-col items-center gap-0.5 text-center sm:even:mt-9"
      style={{ animationDelay: `${index * -1.3}s` }}
    >
      <div
        className={`relative mb-2 grid place-items-center rounded-full transition-shadow duration-500 ${held ? 'outline-2 outline-offset-[7px] outline-star outline-dashed' : ''} ${stock.city_level >= 3 ? 'before:pointer-events-none before:absolute before:top-1/2 before:right-[-22%] before:left-[-22%] before:h-1/4 before:-translate-y-1/2 before:-rotate-[18deg] before:rounded-[50%] before:border-[3px] before:border-white/55 before:content-[""]' : ''}`}
        style={{
          width: size,
          height: size,
          background: `radial-gradient(circle at 32% 28%, ${theme.light}, ${theme.dark} 78%)`,
          boxShadow: lit ? `0 0 ${14 + stock.city_level * 8}px ${theme.light}66` : 'none',
        }}
      >
        <span className="text-3xl leading-none drop-shadow-md" aria-hidden>{theme.emoji}</span>
        <span className="absolute right-[18%] bottom-[14%] left-[18%] flex flex-wrap justify-center gap-[3px]" aria-hidden>
          {Array.from({ length: stock.city_level * 2 }, (_, i) => (
            <i key={i} className={`size-1 rounded-[1px] ${lit ? 'bg-star shadow-[0_0_5px_var(--color-star)]' : 'bg-black/30'}`} />
          ))}
        </span>
        {held && <span className="absolute -top-2.5 -right-[18px] rounded-full bg-coral px-2.5 py-0.5 text-[0.7rem] font-black whitespace-nowrap text-[#4a0a1c]">もってる</span>}
      </div>
      <strong className="font-black">{theme.nickname}</strong>
      <span className="text-xs text-dim">
        {stock.category} ・ まちLv.{stock.city_level}
      </span>
      <span className={`inline-flex items-center gap-[3px] text-sm font-black ${up ? 'text-mint' : 'text-coral'}`}>
        {up ? <TrendingUp size={13} aria-hidden /> : <TrendingDown size={13} aria-hidden />}
        {up ? `+${pct}` : pct}%
      </span>
    </li>
  );
}
