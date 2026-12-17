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
        'Если сервер перестанет отвечать, сайт откроется без него и увидит ваш IP-адрес.',
        'If the server stops answering, the site will open without it and see your IP address.',
    ],
};

export function explain({ name, listed, ruleName, rule, known }: Verdict, { mode, linked }: State, settings: Settings) {
    const source = ruleName
        ? t(`Подходит правило «${rule.name || ruleName}»`, `The rule "${rule.name || ruleName}" applies`)
        : t('Своего правила у сайта нет', 'The site has no rule of its own');
    if (rule.action === 'block')
        return t(`${source}: он запрещён и не открывается.`, `${source}: it is blocked and does not open.`);
    if (rule.action === 'server') {
        const server = nameOf(settings, rule.server);
        return t(
            `${source}: сайт открывается через DNS «${server}» и видит ваш IP-адрес.`,
            `${source}: the site opens through the "${server}" DNS and sees your IP address.`,
        );
    }
    if (rule.action === 'direct' || !linked)
        return t(
            `${source}: сайт открывается без сервера и видит ваш IP-адрес.`,
            `${source}: the site opens without the server and sees your IP address.`,
        );
    if (!known)
        return t(
            'Список сервера пока не загружен, поэтому путь к сайту неизвестен.',
            "The server's list has not loaded yet, so the route to this site is unknown.",
        );
    if (!listed)
        return t(
            'Сайта нет в списке сервера. Он открывается как обычно и видит ваш IP-адрес.',
            "The site is not on the server's list. It opens as usual and sees your IP address.",
        );
    const reason =
        listed === name
            ? t('Сайт есть в списке сервера', "The site is on the server's list")
            : t(`В списке сервера есть ${listed}`, `The server's list contains ${listed}`);
    return t(
        `${reason}, поэтому он открывается через сервер и не видит ваш IP-адрес. ${t(...WITHOUT_SERVER[mode])}`,
        `${reason}, so it opens through the server and doesn't see your IP address. ${t(...WITHOUT_SERVER[mode])}`,
    );
}
