import { useState } from 'react';
import type { FormEvent } from 'react';
import { Rocket } from 'lucide-react';
import { api } from '../../api';
import { errorMessage } from '../../lib/format';
import type { PlayerProfile } from '../../types';
import { Banner } from '../ui/Banner';

interface Props {
  onAuthenticated: (player: PlayerProfile) => void;
}

type Mode = 'register' | 'login';

export function AuthView({ onAuthenticated }: Props) {
  const [mode, setMode] = useState<Mode>('register');
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [displayName, setDisplayName] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError(null);
    setLoading(true);
    try {
      const res =
        mode === 'register'
          ? await api.register(username, password, displayName || username)
          : await api.login(username, password);
      onAuthenticated(res.player);
    } catch (err) {
      setError(errorMessage(err, 'うまくいきませんでした。もう一度ためしてください'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <main className="mx-auto grid min-h-screen max-w-[460px] content-center gap-8 px-5 py-8">
      <div className="text-center">
        <span className="block animate-bob text-7xl leading-none drop-shadow-[0_0_28px_rgb(255_216_77/0.5)]" aria-hidden>🪐</span>
        <h1 className="my-2 text-title font-black tracking-wider">ミライ経済シティ</h1>
        <p className="mx-auto max-w-[36em] text-dim">
          ぎんこうから <strong className="text-star">100万円</strong> を借りて、5つの星に投資しよう。
          <br />
          AIクジラが市場をゆらす2回のできごとを、のりこえられるかな？
        </p>
      </div>

      <div className="rounded-[30px_18px_30px_18px] border border-glass-line bg-glass p-6 backdrop-blur-md">
        <div className="mb-5 grid grid-cols-2 gap-1.5 rounded-full bg-space-0/60 p-1.5" role="tablist">
          <button type="button" role="tab" aria-selected={mode === 'register'}
            className={`rounded-full px-2 py-2 font-bold ${mode === 'register' ? 'bg-nebula text-white' : 'text-dim'}`} onClick={() => setMode('register')}>
            はじめて
          </button>
          <button type="button" role="tab" aria-selected={mode === 'login'}
            className={`rounded-full px-2 py-2 font-bold ${mode === 'login' ? 'bg-nebula text-white' : 'text-dim'}`} onClick={() => setMode('login')}>
            つづきから
          </button>
        </div>

        <form onSubmit={handleSubmit} className="grid gap-3.5">
          <label className="field">
            ユーザーID
            <input className="input" type="text" required minLength={2} placeholder="例: taro_2026"
              autoComplete="username" value={username} onChange={(e) => setUsername(e.target.value)} />
          </label>
          {mode === 'register' && (
            <label className="field">
              船長の名前
              <input className="input" type="text" placeholder="例: たろう"
                value={displayName} onChange={(e) => setDisplayName(e.target.value)} />
            </label>
          )}
          <label className="field">
            パスワード（4文字以上）
            <input className="input" type="password" required minLength={4} placeholder="••••"
              autoComplete={mode === 'register' ? 'new-password' : 'current-password'}
              value={password} onChange={(e) => setPassword(e.target.value)} />
          </label>

          {error && <Banner tone="error">{error}</Banner>}

          <button type="submit" className="btn btn-star mt-1.5 py-3.5" disabled={loading}>
            <Rocket size={18} aria-hidden />
            {loading ? 'じゅんび中...' : mode === 'register' ? '口座をつくって出発する' : '通帳をひらく'}
          </button>
        </form>
      </div>
    </main>
  );
}
