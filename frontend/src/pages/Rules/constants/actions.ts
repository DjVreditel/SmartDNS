import type { Text } from 'shared/helpers/language';
import type { Action } from 'shared/services/types';

export const QUICK: { id: Action | ''; title: Text }[] = [
    { id: '', title: ['Без правила', 'No rule'] },
    { id: 'direct', title: ['Напрямую', 'Directly'] },
    { id: 'block', title: ['Не открывать', 'Do not open'] },
];

export const ACTIONS: Record<Action, { title: Text; text: Text }> = {
    smart: {
        title: ['Как решит Smart DNS', 'As Smart DNS decides'],
        text: [
            'Сайты из списка сервера через него, остальные напрямую',
            "Sites on the server's list go through it, the rest directly",
        ],
    },
    server: {
        title: ['Спросить другой DNS', 'Ask another DNS'],
        text: ['Адрес сайта даст выбранный сервер или пул', 'The chosen server or pool gives the site address'],
    },
    direct: {
        title: ['Напрямую', 'Directly'],
        text: ['Адрес сайта даст DNS Windows', 'Windows DNS gives the site address'],
    },
    block: {
        title: ['Не открывать', 'Do not open'],
        text: ['Как будто такого сайта нет', 'As if the site does not exist'],
    },
};

export const DNSSEC = [
    { id: 'off', title: ['Не проверять', 'Do not check'] },
    { id: 'signed', title: ['Закрывать сайты без подписи, проверяет сервер', 'Block unsigned sites, the server checks'] },
    { id: 'validate', title: ['Закрывать сайты без подписи, проверяет программа', 'Block unsigned sites, the program checks'] },
] as const;
