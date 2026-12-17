import { useState } from 'react';
import { FastForward, Newspaper } from 'lucide-react';
import { api } from '../../api';
import { errorMessage } from '../../lib/format';
import type { BatchExecutionResult } from '../../types';
import { Banner } from '../ui/Banner';
import { Panel } from '../ui/Panel';
import { NewsItem } from './NewsItem';

interface Props {
  news: BatchExecutionResult[];
  onRefresh: () => void;
}

export function NewsPanel({ news, onRefresh }: Props) {
  const [running, setRunning] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleLeap = async () => {
    setRunning(true);
    setError(null);
    try {
      await api.runEconomyBatch(false);
      onRefresh();
    } catch (err) {
      setError(errorMessage(err, '時間を進められませんでした'));
    } finally {
      setRunning(false);
    }
  };

  return (
    <Panel
      title="AIクジラのニュース"
      icon={<Newspaper size={20} aria-hidden />}
      aside={
        <button type="button" className="btn btn-star btn-sm" disabled={running} onClick={() => void handleLeap()}>
          <FastForward size={16} aria-hidden /> {running ? '進めています...' : '3日すすめる'}
        </button>
      }
    >
      {error && <Banner tone="error">{error}</Banner>}
      {news.length === 0 ? (
        <p className="text-sm text-dim">まだニュースはないよ。「3日すすめる」を押すと、AIクジラが市場を動かすよ。</p>
      ) : (
        <ul className="m-0 grid list-none gap-2.5 p-0">
          {news.slice(0, 4).map((item) => (
            <NewsItem key={item.batch_id} item={item} />
          ))}
        </ul>
      )}
    </Panel>
  );
}
