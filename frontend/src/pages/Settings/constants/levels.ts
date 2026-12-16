import type { Text } from 'shared/helpers/language';
import type { LogLevel } from 'shared/services/types';

export const LEVELS: { id: LogLevel; title: Text }[] = [
    { id: 'off', title: ['Не записывать', 'Do not write'] },
    { id: 'errors', title: ['Только ошибки', 'Errors only'] },
    { id: 'normal', title: ['Все запросы, кратко', 'All queries, brief'] },
    { id: 'verbose', title: ['Подробно: программа, правило, сервер', 'Detailed: program, rule, server'] },
    { id: 'debug', title: ['Для поиска неполадок', 'For troubleshooting'] },
];
