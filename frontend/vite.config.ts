import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { defineConfig, loadEnv } from 'vite';

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, '.', '');
  const proxyTarget = env.DEV_PROXY_TARGET?.trim() || 'http://127.0.0.1:8080';
  const proxyConfig = {
    target: proxyTarget,
    changeOrigin: true,
  };

  return {
    plugins: [react(), tailwindcss()],
    server: {
      port: 5173,
      proxy: {
        '/api': proxyConfig,
        '/healthz': proxyConfig,
      },
    },
  };
});
