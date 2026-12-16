import { PROTOCOLS } from 'shared/constants/protocols';
import { t } from 'shared/helpers/language';
import { place } from 'shared/helpers/servers';
import type { Listed, Pool, Server, Settings } from 'shared/services/types';

export type Result = { ms?: number; error?: string };

export type Row = Listed & { key: string };

export const about = (server: Server) =>
    [
        server.protocol === 'relay' ? t('Ретранслятор', 'Relay') : PROTOCOLS[server.protocol].short,
        place(server),
        server.dnssec && 'DNSSEC',
    ]
        .filter(Boolean)
        .join(', ');

export const usedIn = ({ rules, default: last }: Settings, id: string) =>
    [...rules, { ...last, name: t('Все остальные сайты', 'All other sites') }].find(
        rule => rule.action === 'server' && rule.server === id,
    )?.name;

export const without = (settings: Settings, id: string): Partial<Settings> => ({
    servers: settings.servers.filter(server => server.id !== id),
    pools: settings.pools
        .filter(pool => pool.id !== id)
        .map(pool => ({ ...pool, servers: pool.servers.filter(server => server !== id) })),
});

export const replace = <T extends { id: string }>(list: T[], item: T) =>
    list.some(({ id }) => id === item.id) ? list.map(old => (old.id === item.id ? item : old)) : [...list, item];

export const poolAbout = ({ servers }: Pool, all: Server[]) => {
    const members = all.filter(({ id }) => servers.includes(id));
    const relays = members.filter(({ protocol }) => protocol === 'relay').length;
    const others = members.length - relays;
    return relays
        ? t(`Серверов: ${others}, ретрансляторов: ${relays}`, `Servers: ${others}, relays: ${relays}`)
        : t(`Серверов: ${others}`, `Servers: ${others}`);
};

export const sortRows = (rows: Row[], results: Record<string, Result>, byTime: boolean) =>
    byTime
        ? rows.toSorted(
              (a, b) => (results[a.key]?.ms ?? Infinity) - (results[b.key]?.ms ?? Infinity) || a.key.localeCompare(b.key),
          )
        : rows;

export const isSame = (a: Server, b: Server) =>
    a.protocol === b.protocol && a.name === b.name && a.address === b.address && a.url === b.url && a.host === b.host;
