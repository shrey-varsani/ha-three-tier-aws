import { defineConfig, loadEnv } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, '.', '');
  const apiOrigin = env.VITE_API_ORIGIN || 'http://localhost:8080';

  return {
    plugins: [react()],
    server: {
      port: 3000,
      proxy: {
        '/health': {
          target: apiOrigin,
          changeOrigin: true,
        },
        '/api/items': {
          target: apiOrigin,
          changeOrigin: true,
          rewrite: (path) => path.replace(/^\/api\/items/, '/api/v1/items'),
        },
        '/api': {
          target: apiOrigin,
          changeOrigin: true,
        },
      },
    },
  };
});
