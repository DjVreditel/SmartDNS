import { clock } from 'shared/helpers/text';
import type { Mode, State } from 'shared/services/types';

export interface Look {
    tone: 'good' | 'wait' | 'bad' | 'off';
    title: string;
    text: string;
}

const WITHOUT_SERVER: Record<Mode, string> = {
    protect: 'Сайты из списка закрыты, чтобы не показать им ваш IP. Остальные работают',
    lock: 'Интернет закрыт до возвращения сервера. Домашняя сеть работает',
    normal: 'Всё открывается напрямую, сайты из списка видят ваш IP',
};

export function describe({ health, on, resumeAt, mode }: State): Look {
    if (resumeAt) {
        return {
            tone: 'off',
            title: `Пауза до ${clock(resumeAt)}`,
            text: 'Пока всё открывается напрямую. Потом защита включится сама',
        };
    }
    if (!on) return { tone: 'off', title: 'Выключено', text: 'Всё открывается напрямую, сайты видят ваш IP' };
    switch (health) {
        case 'up':
            return { tone: 'good', title: 'Сервер отвечает', text: 'Сайты из списка идут через него, остальные напрямую' };
        case 'connecting':
            return { tone: 'wait', title: 'Подключаюсь к серверу', text: 'Обычно это занимает пару секунд' };
        case 'offline':
            return {
                tone: 'wait',
                title: 'Нет интернета',
                text: 'Проверьте Wi-Fi или кабель. Подключусь, когда сеть появится',
            };
        case 'revoked':
            return { tone: 'bad', title: 'Сервер закрыл доступ', text: `Ссылка больше не действует. ${WITHOUT_SERVER[mode]}` };
        default:
            return { tone: 'bad', title: 'Сервер не отвечает', text: WITHOUT_SERVER[mode] };
    }
}
