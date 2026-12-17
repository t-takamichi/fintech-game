import type { Portfolio, StockView } from '../../types';
import { Planet } from './Planet';

interface Props {
  stocks: StockView[];
  portfolio: Portfolio | null;
  gameCycle: number;
  gameStatus: string;
}

const STATUS_LABEL: Record<string, string> = {
  ACTIVE: '投資中',
  SETTLED: '精算ずみ',
};

export function CityView({ stocks, portfolio, gameCycle, gameStatus }: Props) {
  const heldCodes = new Set(portfolio?.holdings.map((h) => h.stock_code) ?? []);
  const avgLevel = stocks.length
    ? Math.round((stocks.reduce((sum, s) => sum + s.city_level, 0) / stocks.length) * 10) / 10
    : 1;

  return (
    <section className="grid items-center gap-6 rounded-[48px_20px_48px_20px] border border-glass-line bg-[radial-gradient(60%_90%_at_80%_40%,rgb(124_77_255/0.28),transparent_70%)] bg-space-0/50 p-5 sm:p-9 lg:grid-cols-[minmax(240px,320px)_minmax(0,1fr)]" aria-labelledby="galaxy-title">
      <div>
        <h2 id="galaxy-title" className="text-title leading-snug font-black">星のまち、ミライ経済シティ</h2>
        <p className="mt-2.5 mb-4 text-dim">
          株が上がると、星の街が大きくなって、あかりがふえていくよ。
        </p>
        <dl className="m-0 flex flex-wrap gap-2.5">
          <div className="flex items-baseline gap-2 rounded-full border border-glass-line bg-glass px-3.5 py-1.5"><dt className="text-sm text-dim">へんどう</dt><dd className="m-0 font-black text-star">{Math.min(gameCycle, 2)} / 2回</dd></div>
          <div className="flex items-baseline gap-2 rounded-full border border-glass-line bg-glass px-3.5 py-1.5"><dt className="text-sm text-dim">いま</dt><dd className="m-0 font-black text-star">{STATUS_LABEL[gameStatus] ?? 'ゲームオーバー'}</dd></div>
          <div className="flex items-baseline gap-2 rounded-full border border-glass-line bg-glass px-3.5 py-1.5"><dt className="text-sm text-dim">まちの平均</dt><dd className="m-0 font-black text-star">Lv.{avgLevel}</dd></div>
        </dl>
      </div>

      <ul className="m-0 flex min-h-[250px] list-none flex-wrap items-center justify-around gap-x-2.5 gap-y-4 p-0">
        {stocks.map((st, i) => (
          <Planet key={st.code} stock={st} held={heldCodes.has(st.code)} index={i} />
        ))}
      </ul>
    </section>
  );
}
