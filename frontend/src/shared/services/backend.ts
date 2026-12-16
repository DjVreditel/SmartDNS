import type { Backend } from './types';

declare global {
    interface Window {
        go: { main: { App: Backend } };
    }
}

export const backend = window.go.main.App;
