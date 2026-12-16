import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig({
    base: './',
    plugins: [react()],
    resolve: { tsconfigPaths: true },
    build: { target: 'es2023', cssTarget: 'chrome111' },
});
