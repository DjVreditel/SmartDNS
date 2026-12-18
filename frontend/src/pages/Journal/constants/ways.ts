import { ArrowRight, Ban, House, Lock, Server, TriangleAlert, type LucideIcon } from 'lucide-react';
import type { Text } from 'shared/helpers/language';
import type { Via } from 'shared/services/types';

export type Filter = 'all' | 'server' | 'direct' | 'closed';

export const WAYS: Record<Via, { icon: LucideIcon; title: Text; group: Filter }> = {
    server: { icon: Server, title: ['Через сервер', 'Through the server'], group: 'server' },
    custom: { icon: Server, title: ['Через другой DNS', 'Through another DNS'], group: 'server' },
    direct: { icon: ArrowRight, title: ['Напрямую', 'Direct'], group: 'direct' },
    fallback: {
        icon: ArrowRight,
        title: ['Напрямую: сервер не ответил', 'Direct: the server did not answer'],
        group: 'direct',
    },
    local: { icon: House, title: ['Домашняя сеть', 'Home network'], group: 'direct' },
    closed: { icon: Lock, title: ['Закрыт без Smart DNS', 'Blocked without Smart DNS'], group: 'closed' },
    blocked: { icon: Ban, title: ['Закрыт по правилу', 'Blocked by a rule'], group: 'closed' },
    failed: { icon: TriangleAlert, title: ['DNS не ответил', 'DNS did not answer'], group: 'closed' },
};

export const FILTERS: { id: Filter; title: Text }[] = [
    { id: 'all', title: ['Все', 'All'] },
    { id: 'server', title: ['Через сервер', 'Via server'] },
    { id: 'direct', title: ['Напрямую', 'Direct'] },
    { id: 'closed', title: ['Закрытые', 'Blocked'] },
];
