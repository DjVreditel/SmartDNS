import { ArrowRight, Ban, House, Lock, Server, TriangleAlert, type LucideIcon } from 'lucide-react';
import type { Via } from 'shared/services/types';

export type Filter = 'all' | 'server' | 'direct' | 'closed';

export const WAYS: Record<Via, { icon: LucideIcon; title: string; group: Filter }> = {
    server: { icon: Server, title: 'Через сервер', group: 'server' },
    direct: { icon: ArrowRight, title: 'Напрямую', group: 'direct' },
    fallback: { icon: ArrowRight, title: 'Напрямую, без сервера', group: 'direct' },
    local: { icon: House, title: 'Домашняя сеть', group: 'direct' },
    closed: { icon: Lock, title: 'Закрыт, нет сервера', group: 'closed' },
    blocked: { icon: Ban, title: 'Закрыт по правилу', group: 'closed' },
    failed: { icon: TriangleAlert, title: 'DNS не ответил', group: 'closed' },
};

export const FILTERS: { id: Filter; title: string }[] = [
    { id: 'all', title: 'Все' },
    { id: 'server', title: 'Через сервер' },
    { id: 'direct', title: 'Напрямую' },
    { id: 'closed', title: 'Закрытые' },
];
