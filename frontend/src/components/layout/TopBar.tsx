import { LogOut, RefreshCw } from 'lucide-react';
import type { PlayerProfile } from '../../types';

interface Props {
  player: PlayerProfile;
  refreshing: boolean;
  onRefresh: () => void;
  onSignOut: () => void;
}

export function TopBar({ player, refreshing, onRefresh, onSignOut }: Props) {
  return (
    <header className="sticky top-0 z-10 flex flex-wrap items-center justify-between gap-3 border-b border-glass-line bg-space-0/55 px-4 py-3.5 backdrop-blur-md sm:px-9">
      <div className="flex items-center gap-3">
        <span aria-hidden className="text-3xl">🪐</span>
        <div>
          <strong className="block text-lg leading-tight font-black">ミライ経済シティ</strong>
          <span className="block text-sm text-dim">
            {player.display_name} 船長 ・ {player.attempt}回目のぼうけん
          </span>
        </div>
      </div>
      <div className="flex flex-wrap gap-2">
        <button type="button" className="btn btn-ghost btn-sm" onClick={onRefresh} disabled={refreshing}>
          <RefreshCw size={15} className={refreshing ? 'animate-spin' : ''} aria-hidden /> 更新
        </button>
        <button type="button" className="btn btn-ghost btn-sm" onClick={onSignOut}>
          <LogOut size={15} aria-hidden /> ログアウト
        </button>
      </div>
    </header>
  );
}
