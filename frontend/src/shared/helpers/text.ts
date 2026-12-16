import { locale, t } from './language';

export const clock = (time: number) => new Date(time).toLocaleTimeString(locale(), { hour: '2-digit', minute: '2-digit' });

export const exactClock = (time: number) => new Date(time).toLocaleTimeString(locale());

const RUSSIAN = new Intl.PluralRules('ru');

const FORMS: Partial<Record<Intl.LDMLPluralRule, string>> = { one: 'адрес', few: 'адреса' };

export const sitesCount = (count: number) => {
    const word = t(FORMS[RUSSIAN.select(count)] ?? 'адресов', count === 1 ? 'address' : 'addresses');
    return `${count.toLocaleString(locale())} ${word}`;
};
