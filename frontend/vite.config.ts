import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';

const bankUrl = process.env.VITE_BANK_URL || 'http://localhost:8080';
const accountUrl = process.env.VITE_ACCOUNT_URL || 'http://localhost:8081';
const stockUrl = process.env.VITE_STOCK_URL || 'http://localhost:8082';
const economyUrl = process.env.VITE_ECONOMY_URL || 'http://localhost:8083';

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    port: 5173,
    proxy: {
      '/api/bank': { target: bankUrl, changeOrigin: true },
      '/api/account': { target: accountUrl, changeOrigin: true },
      '/api/stock': { target: stockUrl, changeOrigin: true },
      '/api/economy': { target: economyUrl, changeOrigin: true },
      '/api/board': { target: economyUrl, changeOrigin: true },
      '/internal/economy': { target: economyUrl, changeOrigin: true },
    },
  },
});
