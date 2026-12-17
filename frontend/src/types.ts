export interface BankAccountStatus {
  user_id: string;
  balance: number;
  loan_principal: number;
  net_asset: number;
  is_debt: boolean;
  is_frozen: boolean;
  current_turn: number;
  credit_score: number;
}

export interface BankTransaction {
  id: number;
  user_id: string;
  type: 'LOAN' | 'BUY' | 'SELL' | 'INTEREST' | 'SETTLE' | 'RESTART' | string;
  amount: number;
  balance_after: number;
  description: string;
  is_printed: boolean;
  created_at: string;
}

export interface PlayerProfile {
  id: string;
  subject_id: string;
  username: string;
  display_name: string;
  game_cycle: number;
  game_status: 'ACTIVE' | 'SETTLED' | 'GAME_OVER' | string;
  /** 何回目の冒険か（1始まり） */
  attempt: number;
  /** 過去の冒険での最高の純資産。まだ終えた冒険がなければ null */
  best_net_asset: number | null;
  created_at: string;
  bank_status?: BankAccountStatus;
}

export interface AuthResponse {
  player: PlayerProfile;
  token: string;
}

export interface StockView {
  id: string;
  code: string;
  name: string;
  category: string;
  description: string;
  base_price: number;
  current_price: number;
  previous_price: number;
  price_change: number;
  city_level: number;
  updated_at: string;
}

export interface HoldingItem {
  stock_code: string;
  stock_name: string;
  category: string;
  quantity: number;
  avg_cost: number;
  current_price: number;
  market_value: number;
  unrealized_pnl: number;
}

export interface Portfolio {
  subject_id: string;
  holdings: HoldingItem[];
  total_market_value: number;
  total_cost: number;
  total_pnl: number;
}

export interface AIStockDecision {
  stock_code: string;
  action: 'BUY' | 'SELL' | 'HOLD' | string;
  whale_order_qty: number;
  reason: string;
}

export interface PriceUpdateItem {
  stock_code: string;
  new_price: number;
  reason: string;
  cycle: number;
}

export interface BatchExecutionResult {
  batch_id: string;
  cycle: number;
  news_summary: string;
  used_ai: boolean;
  decisions: AIStockDecision[];
  price_updates: PriceUpdateItem[];
  liquidation_ran: boolean;
  interest_applied: boolean;
  accounts_advanced: boolean;
  created_at: string;
}

export interface BoardPostView {
  id: string;
  author_name: string;
  author_type: 'PLAYER' | 'AI_WHALE' | 'AI_NEWS' | string;
  stock_code: string;
  content: string;
  cycle: number;
  created_at: string;
}
