import { PartyPopper, Rocket } from 'lucide-react';
import { yen } from '../../lib/format';
import type { BankAccountStatus, PlayerProfile } from '../../types';
import { useAsyncAction } from '../../hooks/useAsyncAction';

interface Props {
  player: PlayerProfile;
  status: BankAccountStatus;
  onNext: () => Promise<void>;
}

/** 2回の変動を乗り切った時の画面。結果と「次に引きつぐもの」を見せてから次の冒険へ進める */
export function ClearCard({ player, status, onNext }: Props) {
  const { run, busy } = useAsyncAction(onNext);
  const repaid = status.net_asset >= 0;

  return (
    <section
      aria-labelledby="clear-title"
      className="grid gap-5 rounded-[40px_16px_40px_16px] border-2 border-star bg-star/10 p-6 sm:grid-cols-[auto_1fr] sm:p-8"
    >
      <span aria-hidden className="text-6xl leading-none">🏁</span>
      <div className="grid gap-4">
        <div>
          <h2 id="clear-title" className="flex items-center gap-2 text-2xl font-black">
            <PartyPopper size={24} aria-hidden className="text-star" />
            {player.attempt}回目のぼうけん、おつかれさま！
          </h2>
          <p className="mt-1 text-[#fff0b0]">
            {repaid
              ? '借りたお金を返せて、しんようスコアが上がったよ。'
              : '借りたお金を返しきれなくて、しんようスコアが下がったよ。次はもっと上手にできるかも。'}
          </p>
        </div>

        <dl className="m-0 grid grid-cols-2 gap-2 rounded-2xl bg-space-0/50 p-4 text-sm sm:grid-cols-4">
          <div><dt className="text-dim">いまの財産</dt><dd className={`m-0 font-black ${repaid ? 'text-mint' : 'text-coral'}`}>{yen(status.net_asset)}</dd></div>
          <div><dt className="text-dim">しんようスコア</dt><dd className="m-0 font-black text-star">{status.credit_score} / 10</dd></div>
          <div><dt className="text-dim">借りているお金</dt><dd className="m-0 font-black">{yen(status.loan_principal)}</dd></div>
          <div><dt className="text-dim">これまでの最高</dt><dd className="m-0 font-black">{player.best_net_asset === null ? 'まだなし' : yen(player.best_net_asset)}</dd></div>
        </dl>

        <div>
          <button type="button" className="btn btn-star" disabled={busy} onClick={() => void run()}>
            <Rocket size={18} aria-hidden /> {busy ? 'じゅんび中...' : 'つぎのぼうけんへ'}
          </button>
          <p className="mt-2 text-xs text-dim">
            つぎのぼうけんは、ローン100万円・しんようスコア3から、もう一度はじめるよ。今回の預金や株は、きろくだけ通帳に残るよ。
          </p>
        </div>
      </div>
    </section>
  );
}
