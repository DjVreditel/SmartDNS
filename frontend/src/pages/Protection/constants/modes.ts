import type { Text } from 'shared/helpers/language';
import type { Mode } from 'shared/services/types';

interface ModeText {
    id: Mode;
    title: Text;
    text: Text;
}

export const MODES: ModeText[] = [
    {
        id: 'protect',
        title: ['Закрыть сайты из списка', 'Block the listed sites'],
        text: [
            'Они не откроются и не увидят ваш IP. Остальной интернет работает',
            "They won't open and won't see your IP. The rest of the internet works",
        ],
    },
    {
        id: 'lock',
        title: ['Закрыть весь интернет', 'Block the whole internet'],
        text: [
            'Останется только домашняя сеть: принтер, NAS, роутер',
            'Only the home network stays available: printer, NAS, router',
        ],
    },
    {
        id: 'normal',
        title: ['Открывать всё напрямую', 'Open everything directly'],
        text: [
            'Интернет не прервётся, но сайты из списка увидят ваш IP',
            'The internet keeps working, but the listed sites will see your IP',
        ],
    },
];

export const ALONE_MODES: ModeText[] = [
    {
        id: 'protect',
        title: ['Не открывать новые сайты', 'Do not open new sites'],
        text: ['Запросы не уйдут мимо выбранного DNS', 'Queries never go around the chosen DNS'],
    },
    {
        id: 'lock',
        title: ['Закрыть весь интернет', 'Block the whole internet'],
        text: [
            'Останется только домашняя сеть: принтер, NAS, роутер',
            'Only the home network stays available: printer, NAS, router',
        ],
    },
    {
        id: 'normal',
        title: ['Спрашивать DNS Windows', 'Ask Windows DNS'],
        text: ['Сайты откроются, но запросы увидит провайдер', 'Sites open, but your provider sees the queries'],
    },
];
