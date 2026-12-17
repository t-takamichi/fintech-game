import { Eye, Rocket } from 'lucide-react';
import { yen } from '../../lib/format';
import { useAsyncAction } from '../../hooks/useAsyncAction';
import { buildReport } from '../../lib/report';
import type { BankAccountStatus, BankTransaction, PlayerProfile } from '../../types';

interface Props {
  player: PlayerProfile;
  status: BankAccountStatus;
  transactions: BankTransaction[];
  onRestart: () => Promise<void>;
  onReview: () => void;
}

/** 失敗を学びに変える画面。ふり返りレポートを見せてから、同じ口座で再挑戦できる */
export function GameOverCard({ player, status, transactions, onRestart, onReview }: Props) {
  const { run: handleRestart, busy: restarting } = useAsyncAction(onRestart);
  const report = buildReport(transactions, status.net_asset);
  const best = player.best_net_asset;

  return (
    <section
      role="alert"
      aria-labelledby="gameover-title"
      className="grid gap-5 rounded-[40px_16px_40px_16px] border-2 border-coral bg-coral/15 p-6 sm:grid-cols-[auto_1fr] sm:p-8"
    >
      <span aria-hidden className="text-6xl leading-none">🛰️</span>
      <div className="grid gap-4">
        <div>
          <h2 id="gameover-title" className="text-2xl font-black">
            {player.attempt}回目のぼうけんは、ここまで
          </h2>
          <p className="mt-1 text-[#ffd0dc]">
            しんようスコアが {status.credit_score} になって、取引できなくなったよ。
            でも大丈夫、失敗は上手になるチャンス。何度でもやり直せるよ。
          </p>
        </div>

        <div className="grid gap-3 sm:grid-cols-2">
          <div className="rounded-2xl bg-space-0/50 p-4">
            <h3 className="mb-2 font-black">今回のふり返り</h3>
            <ul className="m-0 grid list-disc gap-1.5 pl-5 text-sm">
              {report.highlights.map((h) => (
                <li key={h}>{h}</li>
              ))}
            </ul>
          </div>
          <dl className="m-0 grid grid-cols-2 gap-2 rounded-2xl bg-space-0/50 p-4 text-sm">
            <div><dt className="text-dim">最後の財産</dt><dd className={`m-0 font-black ${status.net_asset < 0 ? 'text-coral' : 'text-mint'}`}>{yen(status.net_asset)}</dd></div>
            <div><dt className="text-dim">これまでの最高</dt><dd className="m-0 font-black text-star">{best === null ? 'まだなし' : yen(best)}</dd></div>
            <div><dt className="text-dim">買った回数</dt><dd className="m-0 font-black">{report.buyCount}回</dd></div>
            <div><dt className="text-dim">売った回数</dt><dd className="m-0 font-black">{report.sellCount}回</dd></div>
          </dl>
        </div>

        <div className="flex flex-wrap gap-2.5">
          <button type="button" className="btn btn-star" disabled={restarting} onClick={() => void handleRestart()}>
            <Rocket size={18} aria-hidden /> {restarting ? 'じゅんび中...' : 'もう一度ぼうけんする'}
          </button>
          <button type="button" className="btn btn-ghost" onClick={onReview}>
            <Eye size={18} aria-hidden /> 通帳をふり返る
          </button>
        </div>
        <p className="text-xs text-dim">もう一度はじめると、ローン100万円としんようスコア3から再スタートするよ。きろくは通帳に残るよ。</p>
      </div>
    </section>
  );
}
