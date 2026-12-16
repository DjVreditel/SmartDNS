import { t, type Text } from 'shared/helpers/language';
import { clock, sitesCount } from 'shared/helpers/text';
import type { Mode, State } from 'shared/services/types';

export interface Look {
    tone: 'good' | 'wait' | 'bad' | 'off';
    title: string;
    text: string;
}

const WITHOUT_SERVER: Record<Mode, Text> = {
    protect: [
        'Сайты из списка закрыты, чтобы не показать им ваш IP. Остальные работают',
        "Listed sites are blocked so they don't see your IP. The rest work",
    ],
    lock: [
        'Интернет закрыт до возвращения сервера. Домашняя сеть работает',
        'The internet is blocked until the server is back. The home network works',
    ],
    normal: ['Всё открывается напрямую, сайты из списка видят ваш IP', 'Everything opens directly, listed sites see your IP'],
};

const WITHOUT_DNS: Record<Mode, Text> = {
    protect: ['Новые сайты не открываются, пока он не вернётся', 'New sites do not open until it is back'],
    lock: [
        'Интернет закрыт, пока он не вернётся. Домашняя сеть работает',
        'The internet is blocked until it is back. The home network works',
    ],
    normal: ['Пока отвечает DNS Windows', 'Windows DNS answers for now'],
};

const alone = ({ health, main, mode }: State): Look => {
    if (!main)
        return {
            tone: 'good',
            title: t('Правила работают', 'The rules are working'),
            text: t('Остальные запросы идут в DNS Windows', 'All other queries go to Windows DNS'),
        };
    if (health === 'up')
        return {
            tone: 'good',
            title: t(`${main} отвечает`, `${main} is answering`),
            text: t(
                'Он даёт адреса всех сайтов, кроме указанных в правилах',
                'It gives addresses of all sites except those in the rules',
            ),
        };
    return { tone: 'bad', title: t(`${main} не отвечает`, `${main} is not answering`), text: t(...WITHOUT_DNS[mode]) };
};

export function describe(state: State): Look {
    const { health, on, resumeAt, passUntil, mode, linked } = state;
    if (resumeAt) {
        return {
            tone: 'off',
            title: t(`Пауза до ${clock(resumeAt)}`, `Paused until ${clock(resumeAt)}`),
            text: t(
                'Пока всё открывается напрямую. Потом защита включится сама',
                'Everything opens directly for now. Protection will turn back on by itself',
            ),
        };
    }
    if (!on)
        return {
            tone: 'off',
            title: t('Выключено', 'Off'),
            text: t('Всё открывается напрямую, сайты видят ваш IP', 'Everything opens directly, sites see your IP'),
        };
    if (!linked && health !== 'offline' && health !== 'connecting' && health !== 'portal') return alone(state);
    switch (health) {
        case 'up':
            return {
                tone: 'good',
                title: t('Сервер отвечает', 'The server is answering'),
                text: t(
                    'Сайты из списка идут через него, остальные напрямую',
                    'Listed sites go through it, the rest open directly',
                ),
            };
        case 'connecting':
            return {
                tone: 'wait',
                title: t('Подключаюсь к серверу', 'Connecting to the server'),
                text: t('Обычно это занимает пару секунд', 'This usually takes a couple of seconds'),
            };
        case 'offline':
            return {
                tone: 'wait',
                title: t('Нет интернета', 'No internet'),
                text: t(
                    'Проверьте Wi-Fi или кабель. Подключусь, когда сеть появится',
                    'Check your Wi-Fi or cable. The program will connect when the network is back',
                ),
            };
        case 'portal':
            return {
                tone: 'wait',
                title: t('Сеть просит войти', 'This network asks you to sign in'),
                text: passUntil
                    ? t(
                          `Войдите на странице сети. До ${clock(passUntil)} закрыты только сайты из списка, потом защита вернётся сама`,
                          `Sign in on the network page. Until ${clock(passUntil)} only the listed sites are blocked, then protection comes back by itself`,
                      )
                    : t(
                          'Так бывает в гостинице, кафе или аэропорту. После входа программа подключится сама',
                          'Hotels, cafes and airports do this. The program will connect by itself after you sign in',
                      ),
            };
        case 'revoked':
            return {
                tone: 'bad',
                title: t('Сервер закрыл доступ', 'The server closed access'),
                text: t(
                    `Ссылка больше не действует. ${t(...WITHOUT_SERVER[mode])}`,
                    `The link no longer works. ${t(...WITHOUT_SERVER[mode])}`,
                ),
            };
        default:
            return {
                tone: 'bad',
                title: t('Сервер не отвечает', 'The server is not answering'),
                text: t(...WITHOUT_SERVER[mode]),
            };
    }
}

export const linkedText = ({ linked, routeCount }: State) => {
    if (!linked)
        return t(
            'Через него открываются сайты из списка, которые не видят ваш IP',
            'Listed sites open through it and do not see your IP',
        );
    return routeCount
        ? t(`В списке сервера ${sitesCount(routeCount)}`, `${sitesCount(routeCount)} on the server's list`)
        : t(
              'Список сайтов пока не загружен. Без ответа сервера закроются все сайты',
              'The site list has not loaded yet. If the server stops answering, all sites will be blocked',
          );
};
