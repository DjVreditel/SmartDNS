import { t } from 'shared/helpers/language';
import type { Entry } from 'shared/services/types';

export const details = ({ type, program, rule, server, relay, interface: card, ms }: Entry) =>
    [
        type,
        program,
        rule && t(`правило «${rule}»`, `rule "${rule}"`),
        server && t(`сервер ${server}`, `server ${server}`),
        relay && t(`ретранслятор ${relay}`, `relay ${relay}`),
        card && t(`подключение ${card}`, `connection ${card}`),
        t(`${ms} мс`, `${ms} ms`),
    ]
        .filter(Boolean)
        .join(' · ');

export const searchable = (entry: Entry, detailed: boolean) =>
    (detailed ? `${entry.name} ${details(entry)} ${entry.answers.join(' ')}` : entry.name).toLowerCase();
