import { ArrowRight, Ban, House, Lock, Server, TriangleAlert, type LucideIcon } from 'lucide-react';
import type { Text } from 'shared/helpers/language';
import type { Via } from 'shared/services/types';

export type Filter = 'all' | 'server' | 'direct' | 'closed';

export const WAYS: Record<Via, { icon: LucideIcon; title: Text; group: Filter }> = {
    server: { icon: Server, title: ['Через сервер', 'Through the server'], group: 'server' },
    custom: { icon: Server, title: ['Через другой DNS', 'Through another DNS'], group: 'server' },
    direct: { icon: ArrowRight, title: ['Напрямую', 'Directly'], group: 'direct' },
    fallback: { icon: ArrowRight, title: ['Напрямую, без сервера', 'Directly, without the server'], group: 'direct' },
    local: { icon: House, title: ['Домашняя сеть', 'Home network'], group: 'direct' },
    closed: { icon: Lock, title: ['Закрыт, нет сервера', 'Blocked, no server'], group: 'closed' },
    blocked: { icon: Ban, title: ['Закрыт по правилу', 'Blocked by a rule'], group: 'closed' },
    failed: { icon: TriangleAlert, title: ['DNS не ответил', 'DNS did not answer'], group: 'closed' },
};

export const FILTERS: { id: Filter; title: Text }[] = [
    { id: 'all', title: ['Все', 'All'] },
    { id: 'server', title: ['Через сервер', 'Through the server'] },
    { id: 'direct', title: ['Напрямую', 'Directly'] },
    { id: 'closed', title: ['Закрытые', 'Blocked'] },
];
