import { t } from 'shared/helpers/language';
import type { Preset, Program } from 'shared/services/types';

export const keyOf = ({ preset, path }: Program) => preset || path.toLowerCase();

export const asProgram = ({ id, name }: Preset): Program => ({ name, path: '', preset: id });

export const isInstalled = ({ roots }: Preset) => roots.length > 0;

export const isInside = ({ path }: Program, presets: Preset[]) =>
    presets.some(({ roots }) => roots.some(root => `${path}\\`.toLowerCase().startsWith(`${root}\\`.toLowerCase())));

export const about = (preset: Preset) => {
    const { length } = preset.sites;
    if (!isInstalled(preset)) return length ? t(`Сайты: ${length}`, `Sites: ${length}`) : t('Не установлена', 'Not installed');
    return length ? t(`Программа и сайты: ${length}`, `Program and sites: ${length}`) : t('Программа', 'Program');
};
