import { useState } from 'react';
import AddPrograms from 'pages/Protection/components/AddPrograms';
import { usePresets } from 'pages/Protection/hooks/usePresets';
import PageHeader from 'shared/components/PageHeader';
import { t } from 'shared/helpers/language';
import type { Settings } from 'shared/services/types';

interface AskProgramsProps {
    settings: Settings;
    onSave: (settings: Settings) => Promise<void>;
    onDone: () => void;
}

export default function AskPrograms({ settings, onSave, onDone }: AskProgramsProps) {
    const [choosing, setChoosing] = useState(false);

    const presets = usePresets();

    const add = async (chosen: Settings['apps']) => {
        await onSave({ ...settings, apps: [...settings.apps, ...chosen] });
        onDone();
    };

    return (
        <div className="page">
            <PageHeader title={t('Smart DNS подключён', 'Smart DNS is connected')}>
                {t('Остался один вопрос.', 'One more question.')}
            </PageHeader>
            <section className="card question">
                <h2>
                    {t(
                        'Отключать интернет у некоторых программ, если Smart DNS не работает?',
                        'Cut the internet for some programs when Smart DNS is not working?',
                    )}
                </h2>
                <p>
                    {t(
                        'Claude, ChatGPT, Spotify и похожие сервисы открываются через ваш сервер. Если он перестанет отвечать или вы поставите Smart DNS на паузу, они пойдут напрямую и увидят ваш настоящий IP-адрес. Выберите такие программы, и в это время у них просто не будет интернета. Остальные программы работают как обычно.',
                        'Claude, ChatGPT, Spotify and similar services open through your server. If it stops answering or you pause Smart DNS, they go direct and see your real IP address. Choose these programs, and they will have no internet during that time. Other programs work as usual.',
                    )}
                </p>
            </section>
            <div className="actions">
                <button type="button" className="primary large" onClick={() => setChoosing(true)}>
                    {t('Да, выбрать программы', 'Yes, choose programs')}
                </button>
                <button type="button" className="secondary large" onClick={onDone}>
                    {t('Нет, не нужно', 'No, thanks')}
                </button>
            </div>
            <p className="footnote">
                {t('Список можно поменять потом на главном экране.', 'You can change the list later on the main screen.')}
            </p>
            {choosing && <AddPrograms added={settings.apps} presets={presets} onAdd={add} onClose={() => setChoosing(false)} />}
        </div>
    );
}
