import { useState } from 'react';
import { Plus, X } from 'lucide-react';
import { t } from 'shared/helpers/language';
import { useAction } from 'shared/hooks/useAction';
import type { Program } from 'shared/services/types';
import { about, keyOf } from '../helpers/programs';
import { usePresets } from '../hooks/usePresets';
import AddPrograms from './AddPrograms';
import ProgramIcon from './ProgramIcon';

interface ProgramsProps {
    programs: Program[];
    closed: boolean;
    onSave: (programs: Program[]) => Promise<void>;
}

export default function Programs({ programs, closed, onSave }: ProgramsProps) {
    const [adding, setAdding] = useState(false);

    const { run, busy, error } = useAction();
    const presets = usePresets();

    const remove = (removed: Program) => run(() => onSave(programs.filter(program => program !== removed)));

    const describe = ({ path, preset }: Program) => {
        const found = presets.find(({ id }) => id === preset);
        return found ? about(found) : path;
    };

    return (
        <section className="card list">
            <header>
                <h2>{t('Закрыть интернет программам и сайтам', 'Block programs and sites')}</h2>
                <button type="button" className="secondary" onClick={() => setAdding(true)}>
                    <Plus size={16} strokeWidth={1.5} />
                    {t('Добавить', 'Add')}
                </button>
            </header>
            <p>
                {closed && programs.length > 0
                    ? t(
                          'Сервер не отвечает, поэтому всё из этого списка сейчас без интернета. Он вернётся вместе с сервером.',
                          'The server is not answering, so everything on this list is blocked now. It goes back online with the server.',
                      )
                    : t(
                          'Например, Claude или Steam. Когда сервер не отвечает, они остаются без интернета, что бы вы ни выбрали выше. Домашняя сеть программам доступна.',
                          "For example, Claude or Steam. When the server doesn't answer, they can't go online, whatever is selected above. Programs can still use the home network.",
                      )}
            </p>
            {error && (
                <p className="field-error" role="alert">
                    {error}
                </p>
            )}
            {programs.length > 0 && (
                <ul>
                    {programs.map(program => (
                        <li key={keyOf(program)}>
                            <div className="row" title={program.path || undefined}>
                                <ProgramIcon program={program} />
                                <span>
                                    <strong>{program.name}</strong>
                                    <small>{describe(program)}</small>
                                </span>
                            </div>
                            <button
                                type="button"
                                className="icon-button"
                                disabled={busy}
                                aria-label={t(`Убрать ${program.name}`, `Remove ${program.name}`)}
                                title={t('Убрать', 'Remove')}
                                onClick={() => remove(program)}
                            >
                                <X size={18} strokeWidth={1.5} />
                            </button>
                        </li>
                    ))}
                </ul>
            )}
            {adding && (
                <AddPrograms
                    added={programs}
                    presets={presets}
                    onAdd={chosen => onSave([...programs, ...chosen])}
                    onClose={() => setAdding(false)}
                />
            )}
        </section>
    );
}
