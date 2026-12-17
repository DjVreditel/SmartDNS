import type { Text } from 'shared/helpers/language';
import type { LogLevel } from 'shared/services/types';

export const LEVELS: { id: LogLevel; title: Text }[] = [
    { id: 'off', title: ['Не сохранять', 'Do not save'] },
    { id: 'errors', title: ['Только ошибки', 'Errors only'] },
    { id: 'normal', title: ['Все сайты, кратко', 'All sites, brief'] },
    { id: 'verbose', title: ['Подробно: программа, правило, сервер', 'Detailed: program, rule, server'] },
    { id: 'debug', title: ['Для поиска неполадок', 'For troubleshooting'] },
];
