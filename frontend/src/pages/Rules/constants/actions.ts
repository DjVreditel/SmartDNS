import type { Text } from 'shared/helpers/language';
import type { Action } from 'shared/services/types';

export const QUICK: { id: Action | ''; title: Text }[] = [
    { id: '', title: ['Как обычно', 'As usual'] },
    { id: 'direct', title: ['Напрямую', 'Direct'] },
    { id: 'block', title: ['Запретить', 'Block'] },
];

export const ACTIONS: Record<Action, { title: Text; text: Text }> = {
    smart: {
        title: ['По списку сервера', 'By the server list'],
        text: [
            'Сайты из списка откроются через сервер, остальные как обычно',
            'Listed sites open through the server, the rest as usual',
        ],
    },
    server: {
        title: ['Через другой DNS', 'Through another DNS'],
        text: [
            'Например, рабочий DNS или NextDNS. Сайт увидит ваш IP-адрес',
            'For example, your work DNS or NextDNS. The site sees your IP address',
        ],
    },
    direct: {
        title: ['Напрямую', 'Direct'],
        text: [
            'Как будто Smart DNS не установлен. Сайт увидит ваш IP-адрес',
            'As if Smart DNS were not installed. The site sees your IP address',
        ],
    },
    block: {
        title: ['Запретить', 'Block'],
        text: ['Сайт не будет открываться на этом компьютере', 'The site will not open on this computer'],
    },
};

export const DNSSEC = [
    { id: 'off', title: ['Не проверять', 'Do not check'] },
    {
        id: 'signed',
        title: ['Закрывать сайты без подписи. Подпись проверяет сервер', 'Block unsigned sites, the server checks'],
    },
    {
        id: 'validate',
        title: ['Закрывать сайты без подписи. Подпись проверяет программа', 'Block unsigned sites, the program checks'],
    },
] as const;
