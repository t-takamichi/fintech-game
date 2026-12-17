import type { BankTransaction } from '../types';

export interface AdventureReport {
  buyCount: number;
  sellCount: number;
  interestPaid: number;
  highlights: string[];
}

/** 現在の冒険（直近の RESTART より後）の取引だけを集計する */
export function currentAdventure(transactions: BankTransaction[]): BankTransaction[] {
  const sorted = [...transactions].sort((a, b) => a.id - b.id);
  let start = 0;
  sorted.forEach((t, i) => {
    if (t.type === 'RESTART') start = i + 1;
  });
  return sorted.slice(start);
}

/** ゲームオーバーの理由を、子どもにもわかる言葉で3つまでまとめる */
export function buildReport(transactions: BankTransaction[], netWorth: number): AdventureReport {
  const txs = currentAdventure(transactions);
  const buyCount = txs.filter((t) => t.type === 'BUY').length;
  const sellCount = txs.filter((t) => t.type === 'SELL').length;
  const interestPaid = txs
    .filter((t) => t.type === 'INTEREST')
    .reduce((sum, t) => sum + Math.abs(t.amount), 0);

  const highlights: string[] = [];
  if (netWorth < 0) {
    highlights.push('借りたお金より財産が少なくなって、しんようスコアが下がったよ。');
  }
  if (buyCount === 0) {
    highlights.push('株を1回も買わなかったよ。借りたお金を返すには、増やすことも大事だよ。');
  } else if (sellCount === 0) {
    highlights.push('買った株を1回も売らなかったよ。値下がりしそうなときは、売って守る作戦もあるよ。');
  }
  if (interestPaid > 0) {
    highlights.push(`利息を ${interestPaid.toLocaleString()}円 はらったよ。借りている時間が長いほど利息は増えるよ。`);
  }
  if (highlights.length === 0) {
    highlights.push('AIクジラの動きを、掲示板やニュースでよく見てから買うと、読みやすくなるよ。');
  }
  return { buyCount, sellCount, interestPaid, highlights: highlights.slice(0, 3) };
}
