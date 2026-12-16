import { t, type Text } from 'shared/helpers/language';
import type { Opened } from 'shared/services/types';

const BROKEN: Record<Exclude<Opened['stage'], ''>, Text> = {
    closed: [
        'Интернет сейчас закрыт, потому что сервер не отвечает.',
        'The internet is blocked now because the server is not answering.',
    ],
    dns: [
        'Адрес сайта не получен: такого сайта нет, он запрещён правилом или сервер не отвечает.',
        'No address for this site: it does not exist, a rule blocks it or the server is not answering.',
    ],
    connect: ['Адрес получен, но сайт по нему не отвечает.', 'The address is known, but nothing answers there.'],
    tls: [
        'Соединение обрывается до загрузки сайта, или у сайта неверный сертификат.',
        'The connection breaks before the site loads, or the site has a wrong certificate.',
    ],
    answer: ['Сайт принял соединение, но так и не ответил.', 'The site accepted the connection but never answered.'],
};

export function openedText({ stage, status, viaServer, ms }: Opened): { kind: 'good' | 'warn' | 'bad'; text: string } {
    if (stage) return { kind: 'bad', text: t(...BROKEN[stage]) };
    const path = viaServer ? t('через сервер', 'through the server') : t('напрямую', 'directly');
    if (status === 403 || status === 451)
        return {
            kind: 'warn',
            text: t(
                `Сайт отвечает ${path}, но отказал в доступе, код ${status}. Так бывает при проверке на робота, в браузере он может открыться.`,
                `The site answers ${path} but refused access, code ${status}. Bot checks do this, it may still open in a browser.`,
            ),
        };
    if (status >= 500)
        return {
            kind: 'warn',
            text: t(
                `Сайт отвечает ${path}, но у него самого ошибка, код ${status}.`,
                `The site answers ${path} but has an error of its own, code ${status}.`,
            ),
        };
    return {
        kind: 'good',
        text: t(`Открывается ${path}, ответ пришёл за ${ms} мс.`, `It opens ${path}, the answer came in ${ms} ms.`),
    };
}
