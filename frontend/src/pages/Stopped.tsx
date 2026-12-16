import Notice from 'shared/components/Notice';
import PageHeader from 'shared/components/PageHeader';
import { useAction } from 'shared/hooks/useAction';
import { backend } from 'shared/services/backend';

export default function Stopped({ onDone }: { onDone: () => Promise<void> }) {
    const { run, busy, error } = useAction(onDone);

    return (
        <div className="page">
            <PageHeader title="Служба Smart DNS не запущена">
                Пока она не работает, сайты могут не открываться: запросы некому отправить на сервер.
            </PageHeader>
            {error && <Notice kind="bad">{error}</Notice>}
            <div className="actions">
                <button
                    type="button"
                    className="primary large"
                    disabled={busy}
                    onClick={() => run(() => backend.StartService())}
                >
                    Запустить
                </button>
                <button
                    type="button"
                    className="secondary large"
                    disabled={busy}
                    onClick={() => run(() => backend.StopService())}
                >
                    Вернуть обычный интернет
                </button>
            </div>
            <p className="footnote">
                Вторая кнопка вернёт прежние настройки DNS и снимет все запреты. Smart DNS включится снова, когда вы нажмёте
                «Запустить» или перезагрузите компьютер.
            </p>
        </div>
    );
}
