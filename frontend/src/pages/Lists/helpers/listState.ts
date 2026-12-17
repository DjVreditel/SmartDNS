import { locale, t } from 'shared/helpers/language';
import { sitesCount } from 'shared/helpers/text';
import type { Rule } from 'shared/services/types';

export const listState = ({ fileCount, updated }: Rule) => {
    const date = new Date(updated).toLocaleDateString(locale(), { day: 'numeric', month: 'long' });
    return updated
        ? t(`${sitesCount(fileCount)}, обновлён ${date}`, `${sitesCount(fileCount)}, updated ${date}`)
        : sitesCount(fileCount);
};
