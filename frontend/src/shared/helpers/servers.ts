import { PROTOCOLS } from 'shared/constants/protocols';
import type { Server, Settings } from 'shared/services/types';
import { t } from './language';

export const newServer = (): Server => ({
    id: crypto.randomUUID(),
    name: '',
    protocol: 'doh',
    address: '',
    url: '',
    host: '',
    hashes: [],
    publicKey: '',
    provider: '',
    noPadding: false,
    dnssec: false,
    profile: '',
    device: '',
});

export const place = ({ protocol, url, host, address, profile }: Server) => {
    if (protocol === 'nextdns') return profile;
    if (url) return url.replace('https://', '');
    return host || address;
};

export const named = (server: Server): Server => ({
    ...server,
    name: server.name.trim() || `${PROTOCOLS[server.protocol].short} ${place(server)}`.trim(),
});

export const serverOptions = ({ servers, pools }: Settings) => [
    ...servers
        .filter(({ protocol }) => protocol !== 'relay')
        .map(({ id, name, protocol }) => ({
            id,
            title: `${name} (${PROTOCOLS[protocol].short})`,
            group: t('Серверы', 'Servers'),
        })),
    ...pools.map(({ id, name }) => ({ id, title: name, group: t('Группы', 'Groups') })),
];

export const nameOf = ({ servers, pools }: Settings, id: string) =>
    [...servers, ...pools].find(item => item.id === id)?.name ?? '';
