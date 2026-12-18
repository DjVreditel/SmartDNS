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
                <h2>{t('Не пускать в интернет без Smart DNS', 'Keep offline without Smart DNS')}</h2>
                <button type="button" className="secondary" onClick={() => setAdding(true)}>
                    <Plus size={16} strokeWidth={1.5} />
                    {t('Выбрать', 'Choose')}
                </button>
            </header>
            <p>
                {closed && programs.length > 0
                    ? t(
                          'Сейчас всё из этого списка без интернета. Он вернётся сам, когда Smart DNS включён и сервер отвечает.',
                          'Everything on this list is offline now. It comes back by itself when Smart DNS is on and the server answers.',
                      )
                    : t(
                          'Выберите программы и сайты, например Claude или Spotify. Если сервер не отвечает, Smart DNS на паузе или выключен, интернета у них не будет. На остальные программы это не влияет.',
                          'Choose programs and sites, for example Claude or Spotify. They go offline when the server does not answer and while Smart DNS is paused or off. Other programs are not affected.',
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
                                title={t(
                                    'Убрать из списка: программа будет работать и без Smart DNS',
                                    'Remove from the list: the program will work without Smart DNS too',
                                )}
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
