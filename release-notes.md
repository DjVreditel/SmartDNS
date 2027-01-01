A Windows program that connects your computer to your own Smart DNS server or to any other DNS.

New in 1.5.8:

- sites open with Amnezia VPN no matter which program started first; 1.5.7 fixed this only for some computers

New in 1.5.7:

- sites open again when Amnezia VPN is connected, over both AmneziaWG and VLESS

New in 1.5.6:

- a one-line notice, such as the one about a new version, is centered vertically again

New in 1.5.5:

- the settings page links to the program's page on GitHub

New in 1.5.4:

- sites that skip the server are now marked "Direct" everywhere: in the log, rules and hints
- if the server stalls, the retry opens a new connection instead of waiting on the stuck one, so fewer sites get blocked by mistake
- the lists no longer name countries
- interface text is clearer: buttons say what they do, and errors say what to do next

New in 1.5.3:

- the update button next to the version shows a spinner while it works, and the button in settings says "Checking" or "Updating"
- shorter hints: phrases that said nothing are gone

New in 1.5.2:

- the hint under "Block ads" no longer mentions adult sites

New in 1.5.1:

- the simple view has a "Settings" button: settings and updates open right there. "All settings" is now called "Full view"
- "Settings" moved to the bottom of the menu, and the lower part of the menu got proper spacing
- when a new version is out, an update icon appears next to the version in the menu

New in 1.5.0:

- a new Lists page with ready-made lists of sites. On this computer it can block ads and trackers, malware and phishing, Windows telemetry, adult sites or gambling. "Find more" searches the FilterLists catalog, and you can paste your own link to a list
- lists for your server: sites closed to Russia, blocked sites, YouTube, Discord, Telegram and others. A list is added to the server in one click and removed the same way. This needs the right to change the list of sites and an updated server
- you choose how often the lists update: every 6 or 12 hours, once a day, once a week, when you open the program, or never
- the simple view has a "Block ads" switch

New in 1.4.0:

- a simple view for people who just want it to work: the main switch, pause, the programs to keep offline and your server. "All settings" opens the full view, "Simple view" brings the short one back. The window starts in the simple view, also after the update
- after the first connection, the program asks whether some programs, such as Claude or ChatGPT, should lose internet access while Smart DNS is not working
- game stores are gone from the list of ready-made items. If you already chose one, it keeps working

New in 1.3.2:

- chosen programs and sites now stay offline when Smart DNS is paused or turned off too. Before, pausing let them out with your real IP
- fixed: the window went blank when you turned on "Show the program, rule and answer" in the log
- fixed: changing the link said the server was not answering when the program was started from outside its install folder, for example by the setup wizard
- fixed: adding a site failed if the server froze for a moment, and then the "Add" button disappeared. Now the program keeps trying for up to 40 seconds and tells you how it ended
- log search looks at the site name. With "Show details" on, it searches programs and rules too
- dialogs close when you click outside them
- the text on every screen is rewritten in plain words: each setting says what it does and what happens next. "Open everything directly" is now called "Block nothing", and the pages most people never need are moved under "Advanced"
- a button to turn Smart DNS back on appears while it is paused or off

New in 1.3.1:

- fixed: in the "Open everything directly" mode, a program you chose by its `.exe` file could reach a listed site with your real IP for 10-20 seconds, until the program noticed that the server was silent

New in 1.3.0:

- you can choose programs and sites that go offline while the server is not answering: more than 50 ready-made items with icons, such as Claude, ChatGPT, Discord and Steam, or any `.exe` file. One item covers the whole program and its sites
- the block survives a reboot and a service crash, and the programs keep the home network
- with such items chosen, or with the whole-internet block on, the program notices a silent server sooner

From version 1.2.0, click "Update" in the window. From older versions, download `SmartDNS.exe` and run it. Your settings stay.

On a new computer, run it and paste the link to your server, or choose another DNS. You need 64-bit Windows 10 or 11.

The file has no digital signature. If Windows shows a warning, click "More info", then "Run anyway". The checksum is in `SmartDNS.exe.sha256`.

Tested on Windows 11, also together with Amnezia VPN 5.1.1.10. It has not been tested on Windows 10 or with other VPNs yet.

---

Программа для Windows, которая подключает компьютер к вашему серверу Smart DNS или к любому другому DNS.

Что нового в 1.5.8:

- сайты открываются вместе с Amnezia VPN, какая бы программа ни запустилась первой; версия 1.5.7 исправила это не на всех компьютерах

Что нового в 1.5.7:

- при подключённом Amnezia VPN сайты снова открываются, и через AmneziaWG, и через VLESS

Что нового в 1.5.6:

- однострочное уведомление, например о новой версии, снова выровнено по центру

Что нового в 1.5.5:

- в настройках появилась ссылка на страницу программы на GitHub

Что нового в 1.5.4:

- сайты, которые идут мимо сервера, теперь везде называются "Напрямую": в журнале, правилах и подсказках
- если сервер завис, повторный запрос идёт по новому соединению, а не ждёт в старом, поэтому сайты реже закрываются по ошибке
- в списках больше нет названий стран
- тексты в программе стали понятнее: кнопки называют действие, а ошибки говорят, что делать

Что нового в 1.5.3:

- кнопка обновления возле версии крутится, пока идёт обновление, а кнопка в настройках пишет "Проверяю" или "Обновляю"
- подсказки стали короче: убраны фразы, которые ничего не сообщали

Что нового в 1.5.2:

- подсказка под "Убирать рекламу" больше не упоминает сайты для взрослых

Что нового в 1.5.1:

- в простом виде появилась кнопка "Настройки": настройки и обновление открываются прямо в нём. "Все настройки" теперь называются "Полный вид"
- "Настройки" переехали в самый низ меню, а у нижней части меню появились нормальные отступы
- когда выходит новая версия, рядом с версией в меню появляется значок обновления

Что нового в 1.5.0:

- новая страница "Списки" с готовыми списками сайтов. На этом компьютере можно закрыть рекламу и слежку, вирусы и фишинг, слежку Windows, сайты для взрослых или казино. Кнопка "Найти другие" ищет в каталоге FilterLists, а можно вставить свою ссылку на список
- списки для вашего сервера: сайты, закрытые для России, заблокированные сайты, YouTube, Discord, Telegram и другие. Список добавляется на сервер одним нажатием и так же убирается. Нужно разрешение менять список сайтов и обновлённый сервер
- можно выбрать, как часто обновлять списки: каждые 6 или 12 часов, раз в сутки, раз в неделю, при открытии программы или никогда
- в простом виде появился переключатель "Убирать рекламу"

Что нового в 1.4.0:

- простой вид для тех, кому нужно, чтобы всё просто работало: главный переключатель, пауза, программы, которым закрыть интернет, и ваш сервер. "Все настройки" открывают полный вид, "Простой вид" возвращает короткий. Окно открывается в простом виде, и после обновления тоже
- после первого подключения программа спрашивает, отключать ли интернет у некоторых программ, например Claude или ChatGPT, когда Smart DNS не работает
- из готового списка убраны магазины игр. Если вы уже выбрали какой-то из них, он продолжит работать

Что нового в 1.3.2:

- выбранные программы и сайты теперь остаются без интернета и на паузе, и когда Smart DNS выключен. Раньше на паузе они выходили в сеть с вашим настоящим IP
- исправлено: окно становилось белым, если в журнале включить "Показывать программу, правило и ответ"
- исправлено: при смене ссылки программа писала, что сервер не отвечает, если её запустили не из папки установки, например из мастера
- исправлено: сайт не добавлялся, если сервер ненадолго зависал, а потом пропадала кнопка "Добавить". Теперь программа повторяет попытки до 40 секунд и сообщает, чем всё закончилось
- поиск в журнале ищет по имени сайта, а при включённых подробностях ещё по программам и правилам
- окна закрываются нажатием мимо них
- тексты на всех экранах написаны простыми словами: у каждой настройки сказано, что она делает и что будет дальше. "Открывать всё напрямую" теперь называется "Ничего не закрывать", а разделы, которые обычно не нужны, переехали под заголовок "Для опытных"
- на паузе и при выключенном Smart DNS появляется кнопка, чтобы включить его обратно

Что нового в 1.3.1:

- исправлено: в режиме "Открывать всё напрямую" программа, выбранная своим файлом `.exe`, могла 10-20 секунд обращаться к сайтам из списка с вашим настоящим IP, пока сбой сервера не замечен

Что нового в 1.3.0:

- можно выбрать программы и сайты, которые останутся без интернета, пока сервер не отвечает: больше 50 готовых пунктов с иконками, например Claude, ChatGPT, Discord и Steam, или любой файл `.exe`. Один пункт закрывает и программу целиком, и её сайты
- запрет действует и после перезагрузки, и при сбое службы, а домашняя сеть программам доступна
- если такие пункты выбраны или включён запрет на весь интернет, программа быстрее замечает, что сервер замолчал

С версии 1.2.0 нажмите "Обновить" в окне. С более старых скачайте `SmartDNS.exe` и запустите. Настройки сохранятся.

На новом компьютере запустите файл и вставьте ссылку на сервер или выберите другой DNS. Нужна 64-битная Windows 10 или 11.

Файл без цифровой подписи. Если Windows покажет предупреждение, нажмите "Подробнее", затем "Выполнить в любом случае". Контрольная сумма лежит в `SmartDNS.exe.sha256`.

Проверено на Windows 11, в том числе вместе с Amnezia VPN 5.1.1.10. На Windows 10 и с другими VPN программу ещё не проверяли.
