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
        'Сайты из списка временно закрыты, чтобы они не увидели ваш IP-адрес. Остальные работают. Делать ничего не нужно: Smart DNS подключится сам',
        "Listed sites are blocked for now so they don't see your IP address. The rest work. You don't have to do anything: Smart DNS will reconnect by itself",
    ],
    lock: [
        'Весь интернет закрыт, пока сервер не ответит: так выбрано в настройке ниже. Домашняя сеть работает',
        'The whole internet is blocked until the server answers: the setting below says so. The home network works',
    ],
    normal: [
        'Интернет работает без сервера, и сайты из списка видят ваш IP-адрес. Smart DNS подключится сам',
        'The internet works without the server, and listed sites see your IP address. Smart DNS will reconnect by itself',
    ],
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
            text: t('Отвечает за все сайты, кроме указанных в правилах', 'It handles all sites except those in the rules'),
        };
    return { tone: 'bad', title: t(`${main} не отвечает`, `${main} is not answering`), text: t(...WITHOUT_DNS[mode]) };
};

export function describe(state: State, hasClosed: boolean): Look {
    const { health, on, resumeAt, passUntil, mode, linked } = state;
    if (resumeAt) {
        return {
            tone: 'off',
            title: t(`Smart DNS на паузе до ${clock(resumeAt)}`, `Smart DNS is paused until ${clock(resumeAt)}`),
            text: hasClosed
                ? t(
                      'Программы и сайты, которые вы выбрали ниже, сейчас без интернета. Остальные сайты открываются без сервера и видят ваш IP-адрес. Потом Smart DNS включится сам',
                      'Programs and sites you chose below are offline now. Other sites open without the server and see your IP address. Smart DNS will turn back on by itself',
                  )
                : t(
                      'Все сайты открываются без сервера и видят ваш IP-адрес. Потом Smart DNS включится сам',
                      'All sites open without the server and see your IP address. Smart DNS will turn back on by itself',
                  ),
        };
    }
    if (!on)
        return {
            tone: 'off',
            title: t('Smart DNS выключен', 'Smart DNS is off'),
            text: hasClosed
                ? t(
                      'Программы и сайты, которые вы выбрали ниже, сейчас без интернета. Остальные сайты открываются без сервера и видят ваш IP-адрес',
                      'Programs and sites you chose below are offline now. Other sites open without the server and see your IP address',
                  )
                : t(
                      'Все сайты открываются без сервера и видят ваш IP-адрес',
                      'All sites open without the server and see your IP address',
                  ),
        };
    if (!linked && health !== 'offline' && health !== 'connecting' && health !== 'portal') return alone(state);
    switch (health) {
        case 'up':
            return {
                tone: 'good',
                title: t('Smart DNS работает', 'Smart DNS is working'),
                text: t(
                    'Сайты со страницы «Сайты» открываются через ваш сервер и не видят ваш IP-адрес. Остальные открываются как обычно',
                    'Sites on the Sites page open through your server and do not see your IP address. The rest open as usual',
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
                    'Проверьте Wi-Fi или кабель. Когда сеть появится, Smart DNS подключится сам',
                    'Check your Wi-Fi or cable. Smart DNS will connect by itself when the network is back',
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
                    `Ссылка больше не действует. Попросите новую у владельца и нажмите внизу «Сменить или отключить». ${t(...WITHOUT_SERVER[mode])}`,
                    `The link no longer works. Ask the owner for a new one and click "Change or disconnect" below. ${t(...WITHOUT_SERVER[mode])}`,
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
            'Сейчас не подключён. Через него открываются сайты, которым не нужно видеть ваш IP-адрес',
            'Not connected now. It opens sites that should not see your IP address',
        );
    return routeCount
        ? t(`Ваш сервер, в его списке ${sitesCount(routeCount)}`, `Your server, ${sitesCount(routeCount)} on its list`)
        : t(
              'Список сайтов пока не загружен. Без ответа сервера закроются все сайты',
              'The site list has not loaded yet. If the server stops answering, all sites will be blocked',
          );
};
