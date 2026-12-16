import type { Action } from 'shared/services/types';

export const RULES: { id: Action | ''; title: string }[] = [
    { id: '', title: 'Как решит сервер' },
    { id: 'direct', title: 'Напрямую' },
    { id: 'block', title: 'Не открывать' },
];
