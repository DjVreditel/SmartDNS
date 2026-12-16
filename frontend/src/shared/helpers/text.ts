export const clock = (time: number) => new Date(time).toLocaleTimeString('ru', { hour: '2-digit', minute: '2-digit' });

export const exactClock = (time: number) => new Date(time).toLocaleTimeString('ru');

const PLURAL = new Intl.PluralRules('ru');

const FORMS: Partial<Record<Intl.LDMLPluralRule, string>> = { one: 'адрес', few: 'адреса' };

export const sitesCount = (count: number) => `${count.toLocaleString('ru')} ${FORMS[PLURAL.select(count)] ?? 'адресов'}`;
