import type { Action, Mode, Verdict } from 'shared/services/types';

const WITHOUT_SERVER: Record<Mode, string> = {
    protect: 'Если сервер перестанет отвечать, сайт закроется.',
    lock: 'Если сервер перестанет отвечать, закроется весь интернет.',
    normal: 'Если сервер перестанет отвечать, сайт откроется напрямую и увидит ваш IP.',
};

export function explain({ name, listed, ruleName, rule: inherited, known }: Verdict, rule: Action | '', mode: Mode) {
    const parent = ruleName === name ? '' : inherited;
    const action = rule || parent;
    const source = rule ? 'По вашему правилу' : `По правилу для ${ruleName}`;
    if (action === 'block') return `${source} сайт не открывается.`;
    if (action === 'direct') return `${source} сайт открывается напрямую и видит ваш IP.`;
    if (!known) return 'Список сервера пока не загружен, поэтому путь к сайту неизвестен.';
    if (!listed) return 'Сайта нет в списке сервера, он открывается напрямую и видит ваш IP.';
    const reason = listed === name ? 'Сайт есть в списке сервера' : `В списке сервера есть ${listed}`;
    return `${reason}, поэтому он открывается через сервер и не видит ваш IP. ${WITHOUT_SERVER[mode]}`;
}
