import { useState } from 'react';
import type { FormEvent } from 'react';
import { MessageSquare, Send } from 'lucide-react';
import { api } from '../../api';
import { errorMessage } from '../../lib/format';
import type { BoardPostView, StockView } from '../../types';
import { Banner } from '../ui/Banner';
import { Panel } from '../ui/Panel';

interface Props {
  playerName: string;
  stocks: StockView[];
  posts: BoardPostView[];
  onPosted: () => void;
}

export function BoardPanel({ playerName, stocks, posts, onPosted }: Props) {
  const [content, setContent] = useState('');
  const [stockCode, setStockCode] = useState('');
  const [posting, setPosting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (!content.trim()) return;
    setPosting(true);
    setError(null);
    try {
      await api.createBoardPost(playerName, stockCode, content.trim());
      setContent('');
      onPosted();
    } catch (err) {
      setError(errorMessage(err, '投稿できませんでした'));
    } finally {
      setPosting(false);
    }
  };

  return (
    <Panel title="はやりの予感 けいじばん" icon={<MessageSquare size={20} aria-hidden />}>
      <form onSubmit={handleSubmit} className="mb-3 flex gap-2">
        <label className="sr-only" htmlFor="board-stock">対象の星</label>
        <select id="board-stock" className="input w-28 shrink-0" value={stockCode} onChange={(e) => setStockCode(e.target.value)}>
          <option value="">みんな</option>
          {stocks.map((s) => (
            <option key={s.code} value={s.code}>{s.code}</option>
          ))}
        </select>
        <label className="sr-only" htmlFor="board-text">メッセージ</label>
        <input
          id="board-text"
          className="input min-w-0 flex-1"
          placeholder="はやりそうなものを教えよう"
          value={content}
          onChange={(e) => setContent(e.target.value)}
        />
        <button type="submit" className="btn btn-star" disabled={posting || !content.trim()} aria-label="投稿する">
          <Send size={16} aria-hidden />
        </button>
      </form>
      {error && <Banner tone="error">{error}</Banner>}

      {posts.length === 0 ? (
        <p className="text-sm text-dim">まだ投稿はないよ。最初のひとことをどうぞ。</p>
      ) : (
        <ul className="m-0 grid max-h-96 list-none gap-2 overflow-auto p-0">
          {posts.map((p) => (
            <li
              key={p.id}
              className={`rounded-[14px] border p-3 ${p.author_type === 'AI_WHALE' ? 'border-cyan/60 bg-cyan/10' : 'border-glass-line bg-space-0/45'}`}
            >
              <div className="mb-0.5 flex flex-wrap items-center gap-2 text-xs">
                <strong className="text-sm">{p.author_name}</strong>
                {p.author_type === 'AI_WHALE' && <span className="rounded-full bg-cyan px-2 text-[#05343a]">クジラ</span>}
                {p.stock_code && <span className="rounded-full bg-nebula px-2">{p.stock_code}</span>}
                <span className="text-dim">第{p.cycle}回</span>
              </div>
              <p className="text-sm">{p.content}</p>
            </li>
          ))}
        </ul>
      )}
    </Panel>
  );
}
