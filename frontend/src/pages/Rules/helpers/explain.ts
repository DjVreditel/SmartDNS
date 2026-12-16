import { t, type Text } from 'shared/helpers/language';
import { nameOf } from 'shared/helpers/servers';
import type { Mode, Settings, State, Verdict } from 'shared/services/types';

const WITHOUT_SERVER: Record<Mode, Text> = {
    protect: ['Если сервер перестанет отвечать, сайт закроется.', 'If the server stops answering, the site will be blocked.'],
    lock: [
        'Если сервер перестанет отвечать, закроется весь интернет.',
        'If the server stops answering, the whole internet will be blocked.',
    ],
    normal: [
        'Если сервер перестанет отвечать, сайт откроется напрямую и увидит ваш IP.',
        'If the server stops answering, the site will open directly and see your IP.',
    ],
};

export function explain({ name, listed, ruleName, rule, known }: Verdict, { mode, linked }: State, settings: Settings) {
    const source = ruleName
        ? t(`Подходит правило «${rule.name || ruleName}»`, `The rule "${rule.name || ruleName}" applies`)
        : t('Своего правила у сайта нет', 'The site has no rule of its own');
    if (rule.action === 'block') return t(`${source}: он не открывается.`, `${source}: it does not open.`);
    if (rule.action === 'server') {
        const server = nameOf(settings, rule.server);
        return t(
            `${source}: адрес даёт «${server}», сайт открывается напрямую и видит ваш IP.`,
            `${source}: "${server}" gives the address, the site opens directly and sees your IP.`,
        );
    }
    if (rule.action === 'direct' || !linked)
        return t(
            `${source}: адрес даёт DNS Windows, сайт открывается напрямую и видит ваш IP.`,
            `${source}: Windows DNS gives the address, the site opens directly and sees your IP.`,
        );
    if (!known)
        return t(
            'Список сервера пока не загружен, поэтому путь к сайту неизвестен.',
            "The server's list has not loaded yet, so the route to this site is unknown.",
        );
    if (!listed)
        return t(
            'Сайта нет в списке сервера, он открывается напрямую и видит ваш IP.',
            "The site is not on the server's list. It opens directly and sees your IP.",
        );
    const reason =
        listed === name
            ? t('Сайт есть в списке сервера', "The site is on the server's list")
            : t(`В списке сервера есть ${listed}`, `The server's list contains ${listed}`);
    return t(
        `${reason}, поэтому он открывается через сервер и не видит ваш IP. ${t(...WITHOUT_SERVER[mode])}`,
        `${reason}, so it opens through the server and doesn't see your IP. ${t(...WITHOUT_SERVER[mode])}`,
    );
}
