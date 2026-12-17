package prefs

import "strings"

var english = strings.NewReplacer(
	"Не похоже на адрес сайта", "This is not a valid site address",
	"Это не похоже на ссылку Smart DNS. Она начинается с https:// и содержит /dns-query/", "This is not a Smart DNS link. It starts with https:// and contains /dns-query/",
	"Порт 53 занят другой программой", "Port 53 is used by another program",
	"Сервер не принял эту ссылку. Попросите новую у владельца", "The server did not accept this link. Ask its owner for a new one",
	"Сервер не ответил. Проверьте интернет и ссылку", "The server did not answer. Check your internet and the link",
	"Служба не отвечает", "The service is not responding",
	"Яндекс Браузер", "Yandex Browser",
	"Windows не получила разрешение на изменения", "Windows was not allowed to make the changes",
	"Не получилось применить изменения", "Could not apply the changes",
	"служба не остановилась", "the service did not stop",
	"служба не запустилась", "the service did not start",
	"Windows не применила настройки", "Windows did not apply the settings",
	"Настройки повреждены", "The settings are damaged",
	"Назовите группу", "Name the group",
	"В группе с ретранслятором могут быть только серверы DNSCrypt", "A group with a relay can hold only DNSCrypt servers",
	"Не похоже на адрес или маску", "This is not a valid address or mask",
	"В группе нет ни одного сервера DNS", "The group has no DNS servers",
	"Выберите сервер для правила", "Choose a server for the rule",
	"Ретранслятор работает только в группе вместе с сервером DNSCrypt", "A relay works only in a group together with a DNSCrypt server",
	"Сервер DNSCrypt не показал верный сертификат", "The DNSCrypt server did not show a valid certificate",
	"Ответ не подписан DNSSEC или подпись не сошлась", "The answer has no DNSSEC signature or the signature is wrong",
	"Файл больше 16 МБ", "The file is larger than 16 MB",
	"В файле нет адресов сайтов", "The file has no site addresses",
	"Файл сделан более новой версией программы", "The file was made by a newer version of the program",
	"Сетевое подключение из правила не работает", "The network connection from the rule is down",
	"Адрес сервера должен быть IP или IP:порт", "The server address must be an IP or IP:port",
	"Неверное имя сервера", "The server name is not valid",
	"Ссылка DoH должна начинаться с https://", "A DoH link must start with https://",
	"Ключ и отпечаток состоят из 64 знаков 0-9 и A-F", "A key or a hash is 64 characters, 0-9 and A-F",
	"Назовите сервер", "Name the server",
	"Укажите IP-адрес сервера", "Enter the server IP address",
	"Укажите ID конфигурации NextDNS", "Enter the NextDNS configuration ID",
	"Укажите имя или IP-адрес сервера", "Enter the server name or IP address",
	"Укажите имя провайдера DNSCrypt", "Enter the DNSCrypt provider name",
	"Неизвестный протокол", "Unknown protocol",
	"Это не похоже на ссылку sdns://", "This is not a valid sdns:// link",
	"Отпечаток сертификата не совпал", "The certificate hash does not match",
	"Менять настройки может только администратор", "Only an administrator can change the settings",
	"Папка не найдена", "The folder was not found",
	"Список не загрузился. Проверьте адрес и интернет", "The list did not load. Check the address and your internet",
	"Адрес списка должен начинаться с https://", "The list address must start with https://",
	"По этому адресу нет серверов sdns://", "There are no sdns:// servers at this address",
	"Папки ещё нет: она появится с первой записью", "There is no folder yet: it appears with the first record",
	"Компьютер не подключён к серверу Smart DNS", "The computer is not connected to a Smart DNS server",
	"Владелец сервера не разрешил этому компьютеру менять список", "The server owner has not allowed this computer to change the list",
	"Этот сервер не умеет менять список из программы", "This server cannot change the list from the program",
	"Сервер не изменил список. Попробуйте ещё раз", "The server did not change the list. Try again",
	"Не удалось узнать о новой версии. Проверьте интернет", "Could not check for a new version. Check your internet",
	"Новая версия не скачалась. Проверьте интернет", "The new version did not download. Check your internet",
	"Скачанный файл повреждён. Попробуйте ещё раз", "The downloaded file is damaged. Try again",
	"Сервер не ответил. Попробуйте ещё раз", "The server did not answer. Try again",
	"Эта версия Smart DNS не знает такого набора программ", "This version of Smart DNS does not know this set of programs",
	"Слишком много программ в списке", "Too many programs in the list",
	"Выберите файл программы .exe на диске этого компьютера", "Choose a program file (.exe) on this computer's disk",
	"Это не файл настроек Smart DNS", "This is not a Smart DNS settings file",
)

func Message(text string) string {
	if Load().Language == Russian {
		return text
	}
	return english.Replace(text)
}
