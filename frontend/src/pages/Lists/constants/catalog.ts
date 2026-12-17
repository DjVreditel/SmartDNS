import type { Text } from 'shared/helpers/language';
import type { ListUpdate } from 'shared/services/types';

export interface ReadyList {
    id: string;
    title: Text;
    text: Text;
    url: string;
}

const HAGEZI = 'https://raw.githubusercontent.com/hagezi/dns-blocklists/main/wildcard/';

const ITDOG = 'https://raw.githubusercontent.com/itdoginfo/allow-domains/main/';

export const ADS: ReadyList = {
    id: 'ads',
    title: ['Реклама и слежка', 'Ads and trackers'],
    text: [
        'Убирает рекламу и счётчики на сайтах и в программах. Подходит почти всем, сайты при этом работают',
        'Removes ads and trackers on sites and in programs. Suits almost everyone, sites keep working',
    ],
    url: `${HAGEZI}multi-onlydomains.txt`,
};

export const BLOCK_LISTS: ReadyList[] = [
    ADS,
    {
        id: 'ads-strict',
        title: ['Реклама и слежка, строже', 'Ads and trackers, stricter'],
        text: [
            'Закрывает больше, но иногда ломает отдельные сайты. Включайте вместо списка выше, а не вместе с ним',
            'Blocks more, but sometimes breaks a site. Turn it on instead of the list above, not together with it',
        ],
        url: `${HAGEZI}pro-onlydomains.txt`,
    },
    {
        id: 'threats',
        title: ['Вирусы, фишинг и мошенники', 'Malware, phishing and scams'],
        text: [
            'Закрывает сайты, которые крадут пароли и деньги или раздают вирусы',
            'Blocks sites that steal passwords and money or spread malware',
        ],
        url: `${HAGEZI}tif.medium-onlydomains.txt`,
    },
    {
        id: 'windows',
        title: ['Слежка Windows и Office', 'Windows and Office telemetry'],
        text: [
            'Закрывает отправку сведений о компьютере в Microsoft. Некоторые функции Windows и Office могут перестать работать',
            'Stops sending data about the computer to Microsoft. Some Windows and Office features may stop working',
        ],
        url: `${HAGEZI}native.winoffice-onlydomains.txt`,
    },
    {
        id: 'adult',
        title: ['Сайты для взрослых', 'Adult sites'],
        text: ['Закрывает порнографию, например на детском компьютере', 'Blocks porn, for example on a child’s computer'],
        url: `${HAGEZI}nsfw-onlydomains.txt`,
    },
    {
        id: 'gambling',
        title: ['Казино и ставки', 'Casinos and betting'],
        text: ['Закрывает сайты азартных игр', 'Blocks gambling sites'],
        url: `${HAGEZI}gambling.mini-onlydomains.txt`,
    },
];

export const SERVER_LISTS: ReadyList[] = [
    {
        id: 'geoblock',
        title: ['Сайты, закрытые для России', 'Sites closed to Russia'],
        text: [
            'ChatGPT и другие сервисы, которые сами не пускают пользователей из России',
            'ChatGPT and other services that refuse users from Russia themselves',
        ],
        url: `${ITDOG}Categories/geoblock.lst`,
    },
    {
        id: 'blocked',
        title: ['Заблокированные в России сайты', 'Sites blocked in Russia'],
        text: [
            'Популярные сайты и мессенджеры, которые заблокировал Роскомнадзор',
            'Popular sites and messengers blocked by Roskomnadzor',
        ],
        url: `${ITDOG}Categories/block.lst`,
    },
    {
        id: 'youtube',
        title: ['YouTube', 'YouTube'],
        text: ['Сайт, видео и приложение YouTube', 'The YouTube site, videos and app'],
        url: `${ITDOG}Services/youtube.lst`,
    },
    {
        id: 'meta',
        title: ['Instagram, Facebook и WhatsApp', 'Instagram, Facebook and WhatsApp'],
        text: ['Сервисы Meta', 'Meta services'],
        url: `${ITDOG}Services/meta.lst`,
    },
    {
        id: 'discord',
        title: ['Discord', 'Discord'],
        text: ['Сайт и приложение Discord', 'The Discord site and app'],
        url: `${ITDOG}Services/discord.lst`,
    },
    {
        id: 'twitter',
        title: ['X (Twitter)', 'X (Twitter)'],
        text: ['Сайт и приложение X', 'The X site and app'],
        url: `${ITDOG}Services/twitter.lst`,
    },
    {
        id: 'tiktok',
        title: ['TikTok', 'TikTok'],
        text: ['Сайт и приложение TikTok', 'The TikTok site and app'],
        url: `${ITDOG}Services/tiktok.lst`,
    },
    {
        id: 'telegram',
        title: ['Telegram', 'Telegram'],
        text: ['Сайт и веб-версия Telegram', 'The Telegram site and web version'],
        url: `${ITDOG}Services/telegram.lst`,
    },
    {
        id: 'google-ai',
        title: ['Нейросети Google', 'Google AI'],
        text: ['Gemini, AI Studio и другие нейросети Google', 'Gemini, AI Studio and other Google AI services'],
        url: `${ITDOG}Services/google_ai.lst`,
    },
    {
        id: 'news',
        title: ['Новости', 'News'],
        text: ['Новостные сайты, заблокированные в России', 'News sites blocked in Russia'],
        url: `${ITDOG}Categories/news.lst`,
    },
    {
        id: 'anime',
        title: ['Аниме', 'Anime'],
        text: ['Сайты с аниме', 'Anime sites'],
        url: `${ITDOG}Categories/anime.lst`,
    },
];

export const TAGS: { id: string; title: Text }[] = [
    { id: '', title: ['Все', 'All'] },
    { id: 'ads', title: ['Реклама', 'Ads'] },
    { id: 'privacy', title: ['Слежка', 'Tracking'] },
    { id: 'malware', title: ['Вирусы', 'Malware'] },
    { id: 'phishing', title: ['Фишинг', 'Phishing'] },
    { id: 'nsfw', title: ['Для взрослых', 'Adult'] },
    { id: 'gambling', title: ['Казино', 'Gambling'] },
    { id: 'social', title: ['Соцсети', 'Social'] },
];

export const UPDATES: { id: ListUpdate; title: Text }[] = [
    { id: '6h', title: ['Каждые 6 часов', 'Every 6 hours'] },
    { id: '12h', title: ['Каждые 12 часов', 'Every 12 hours'] },
    { id: '24h', title: ['Раз в сутки', 'Once a day'] },
    { id: '168h', title: ['Раз в неделю', 'Once a week'] },
    { id: 'launch', title: ['Когда я открываю программу', 'When I open the program'] },
    { id: 'off', title: ['Не обновлять', 'Never'] },
];
