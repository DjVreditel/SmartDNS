import Notice from 'shared/components/Notice';
import PageHeader from 'shared/components/PageHeader';
import { t } from 'shared/helpers/language';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';

export default function Stopped({ onDone }: { onDone: () => Promise<void> }) {
    const { run, busy, error } = useAction(onDone);

    return (
        <div className="page">
            <PageHeader title={t('Служба Smart DNS не запущена', 'The Smart DNS service is not running')}>
                {t(
                    'Пока она не работает, сайты могут не открываться: запросы некому отправить на сервер.',
                    'While it is stopped, sites may not open because nothing sends queries to the server.',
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
                    {t('Запустить', 'Start')}
                </button>
                <button
                    type="button"
                    className="secondary large"
                    disabled={busy}
                    onClick={() => run(() => backend.StopService())}
                >
                    {t('Вернуть обычный интернет', 'Restore normal internet')}
                </button>
            </div>
            <p className="footnote">
                {t(
                    'Вторая кнопка вернёт прежние настройки DNS и снимет все запреты. Smart DNS включится снова, когда вы нажмёте «Запустить» или перезагрузите компьютер.',
                    'The second button brings your previous DNS settings back and removes all blocks. Smart DNS turns on again when you click "Start" or restart the computer.',
                )}
            </p>
        </div>
    );
}
