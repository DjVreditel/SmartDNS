import Notice from 'shared/components/Notice';
import PageHeader from 'shared/components/PageHeader';
import { t } from 'shared/helpers/language';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';

export default function Stopped({ onDone }: { onDone: () => Promise<void> }) {
    const { run, busy, error } = useAction(onDone);

    return (
        <div className="page">
            <PageHeader title={t('Smart DNS остановлен', 'Smart DNS is stopped')}>
                {t(
                    'Если сайты не открываются, нажмите одну из кнопок ниже.',
                    'If sites do not open, click one of the buttons below.',
                )}
            </PageHeader>
            {error && <Notice kind="bad">{error}</Notice>}
            <div className="actions">
                <button
                    type="button"
                    className="primary large"
                    disabled={busy}
                    onClick={() => run(() => backend.StartService())}
                >
                    {t('Запустить Smart DNS', 'Start Smart DNS')}
                </button>
                <button
                    type="button"
                    className="secondary large"
                    disabled={busy}
                    onClick={() => run(() => backend.StopService())}
                >
                    {t('Пользоваться интернетом без Smart DNS', 'Use the internet without Smart DNS')}
                </button>
            </div>
            <p className="footnote">
                {t(
                    'Кнопка «Пользоваться интернетом без Smart DNS» снимет все запреты, и интернет станет таким, как до установки. Smart DNS включится снова, когда вы нажмёте «Запустить Smart DNS» или перезагрузите компьютер.',
                    '"Use the internet without Smart DNS" removes all blocks, and the internet works as it did before the installation. Smart DNS turns on again when you click "Start Smart DNS" or restart the computer.',
                )}
            </p>
        </div>
    );
}
