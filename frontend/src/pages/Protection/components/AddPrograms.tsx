import { useEffect, useState } from 'react';
import Dialog from 'shared/components/Dialog';
import { t } from 'shared/helpers/language';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';
import type { Preset, Program } from 'shared/services/types';
import { GROUPS } from '../constants/groups';
import { about, asProgram, isInside, isInstalled, keyOf } from '../helpers/programs';
import ProgramChoice from './ProgramChoice';

interface AddProgramsProps {
    added: Program[];
    presets: Preset[];
    onAdd: (programs: Program[]) => Promise<void>;
    onClose: () => void;
}

interface Section {
    title: string;
    hint?: string;
    items: { program: Program; text: string }[];
}

export default function AddPrograms({ added, presets, onAdd, onClose }: AddProgramsProps) {
    const [running, setRunning] = useState<Program[]>([]);
    const [marked, setMarked] = useState<Program[]>([]);
    const [search, setSearch] = useState('');

    const { run, busy, error } = useAction();

    const query = search.trim().toLowerCase();
    const isMarked = (program: Program) => marked.some(one => keyOf(one) === keyOf(program));
    const isFree = (program: Program) => !added.some(one => keyOf(one) === keyOf(program));
    const ofPresets = (list: Preset[]) => list.map(preset => ({ program: asProgram(preset), text: about(preset) }));

    const ordered = GROUPS.flatMap(({ id }) => presets.filter(({ group }) => group === id));
    const others = ordered.filter(preset => !isInstalled(preset) && preset.sites.length > 0);
    const sections: Section[] = [
        { title: t('Есть на этом компьютере', 'On this computer'), items: ofPresets(ordered.filter(isInstalled)) },
        ...GROUPS.map(({ id, title }) => ({
            title: t(`${title[0]}: только сайты`, `${title[1]}: sites only`),
            items: ofPresets(others.filter(({ group }) => group === id)),
        })),
        {
            title: t('Другие запущенные программы', 'Other running programs'),
            hint: t(
                'Без интернета останется только сам файл программы. Её сайты в браузере будут открываться.',
                'Only the program file itself goes offline. Its sites still open in a browser.',
            ),
            items: running.filter(program => !isInside(program, presets)).map(program => ({ program, text: program.path })),
        },
    ];
    const shown = sections
        .map(({ items, ...section }) => ({
            ...section,
            items: items.filter(
                ({ program }) => isFree(program) && (!query || `${program.name} ${program.path}`.toLowerCase().includes(query)),
            ),
        }))
        .filter(({ items }) => items.length > 0);

    const mark = (programs: Program[], on: boolean) => {
        const rest = marked.filter(one => !programs.some(program => keyOf(program) === keyOf(one)));
        setMarked(on ? [...rest, ...programs] : rest);
    };

    const pick = async () => {
        const program = await backend.PickProgram();
        if (!program.path || !isFree(program)) return;
        setRunning([program, ...running.filter(one => keyOf(one) !== keyOf(program))]);
        setSearch('');
        mark([program], true);
    };

    const add = async () => {
        if (await run(() => onAdd(marked))) onClose();
    };

    useEffect(() => {
        backend.Programs().then(setRunning, () => undefined);
    }, []);

    return (
        <Dialog
            title={t('Не пускать в интернет без Smart DNS', 'Keep offline without Smart DNS')}
            error={error}
            onSubmit={add}
            onClose={onClose}
            actions={
                <>
                    <button type="button" className="secondary aside" disabled={busy} onClick={() => run(pick)}>
                        {t('Найти программу на диске', 'Find a program on the disk')}
                    </button>
                    <button type="submit" className="primary" disabled={busy || !marked.length}>
                        {marked.length ? t(`Добавить: ${marked.length}`, `Add: ${marked.length}`) : t('Добавить', 'Add')}
                    </button>
                </>
            }
        >
            <input
                value={search}
                spellCheck={false}
                aria-label={t('Найти программу или сервис', 'Find a program or a service')}
                placeholder={t('Например, Claude или Spotify', 'For example, Claude or Spotify')}
                onChange={event => setSearch(event.target.value)}
            />
            <div className="programs">
                {shown.map(({ title, hint, items }) => {
                    const programs = items.map(({ program }) => program);
                    const all = programs.every(isMarked);
                    return (
                        <section key={title} aria-label={title}>
                            <header>
                                <h3>{title}</h3>
                                <button type="button" className="link" onClick={() => mark(programs, !all)}>
                                    {all ? t('Снять все', 'Clear all') : t('Отметить все', 'Mark all')}
                                </button>
                            </header>
                            {hint && <p>{hint}</p>}
                            <div>
                                {items.map(({ program, text }) => (
                                    <ProgramChoice
                                        key={keyOf(program)}
                                        program={program}
                                        text={text}
                                        checked={isMarked(program)}
                                        onChange={on => mark([program], on)}
                                    />
                                ))}
                            </div>
                        </section>
                    );
                })}
                {!shown.length && (
                    <p>
                        {t(
                            'Не нашлось. Запустите программу и откройте это окно снова или нажмите «Найти программу на диске».',
                            'Nothing found. Start the program and open this window again, or click "Find a program on the disk".',
                        )}
                    </p>
                )}
            </div>
        </Dialog>
    );
}
