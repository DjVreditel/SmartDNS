export type Language = 'ru' | 'en';

export type Text = readonly [ru: string, en: string];

let language: Language = 'ru';

export const setLanguage = (next: Language) => {
    language = next;
    document.documentElement.lang = next;
};

export const t = (...[ru, en]: Text) => (language === 'ru' ? ru : en);

export const locale = () => t('ru', 'en-GB');
