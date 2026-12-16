import type { Text } from 'shared/helpers/language';

interface Group {
    id: string;
    title: Text;
}

export const GROUPS: Group[] = [
    { id: 'ai', title: ['Нейросети', 'AI'] },
    { id: 'chat', title: ['Общение', 'Messengers'] },
    { id: 'games', title: ['Игры', 'Games'] },
    { id: 'media', title: ['Видео и музыка', 'Video and music'] },
    { id: 'work', title: ['Работа', 'Work'] },
    { id: 'torrents', title: ['Торренты', 'Torrents'] },
    { id: 'browsers', title: ['Браузеры', 'Browsers'] },
];
