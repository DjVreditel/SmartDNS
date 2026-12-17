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
        title: ['Закрыть только сайты из списка (подходит большинству)', 'Block only the listed sites (right for most people)'],
        text: [
            'Они не откроются, пока сервер не ответит, и не увидят ваш IP-адрес. Всё остальное работает',
            "They won't open until the server answers and won't see your IP address. Everything else works",
        ],
    },
    {
        id: 'lock',
        title: ['Закрыть весь интернет', 'Block the whole internet'],
        text: [
            'Ни один сайт не откроется, пока сервер не ответит. Домашняя сеть останется: принтер, NAS, роутер',
            'No site opens until the server answers. The home network stays: printer, NAS, router',
        ],
    },
    {
        id: 'normal',
        title: ['Ничего не закрывать', 'Block nothing'],
        text: [
            'Все сайты откроются без сервера, но сайты из списка увидят ваш IP-адрес',
            'All sites open without the server, but the listed sites will see your IP address',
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
            'Ни один сайт не откроется, пока сервер не ответит. Домашняя сеть останется: принтер, NAS, роутер',
            'No site opens until the server answers. The home network stays: printer, NAS, router',
        ],
    },
    {
        id: 'normal',
        title: ['Спрашивать DNS Windows', 'Ask Windows DNS'],
        text: ['Сайты откроются, но запросы увидит провайдер', 'Sites open, but your provider sees the queries'],
    },
];
