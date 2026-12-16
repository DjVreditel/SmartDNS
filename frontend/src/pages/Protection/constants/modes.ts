import type { Mode } from 'shared/services/types';

export const MODES: { id: Mode; title: string; text: string }[] = [
    {
        id: 'protect',
        title: 'Закрыть сайты из списка',
        text: 'Они не откроются и не увидят ваш IP. Остальной интернет работает',
    },
    {
        id: 'lock',
        title: 'Закрыть весь интернет',
        text: 'Останется только домашняя сеть: принтер, NAS, роутер',
    },
    {
        id: 'normal',
        title: 'Открывать всё напрямую',
        text: 'Интернет не прервётся, но сайты из списка увидят ваш IP',
    },
];
