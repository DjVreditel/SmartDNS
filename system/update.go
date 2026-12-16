package system

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

const updateLimit = 200 << 20

var (
	releasePage = "https://github.com/DjVreditel/SmartDNS/releases"

	versionTag = regexp.MustCompile(`^v(\d{1,6}\.\d{1,6}\.\d{1,6})$`)
	sumLine    = regexp.MustCompile(`^[0-9a-f]{64}`)

	errNoRelease = errors.New("Не удалось узнать о новой версии. Проверьте интернет")
	errDownload  = errors.New("Новая версия не скачалась. Проверьте интернет")
	errBadFile   = errors.New("Скачанный файл повреждён. Попробуйте ещё раз")
)

func newer(version, than string) bool {
	a, b := strings.Split(version, "."), strings.Split(than, ".")
	for i := range min(len(a), len(b)) {
		x, _ := strconv.Atoi(a[i])
		y, _ := strconv.Atoi(b[i])
		if x != y {
			return x > y
		}
	}
	return false
}

func NewVersion(ctx context.Context, current string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, releasePage+"/latest", nil)
	if err != nil {
		return "", err
	}
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return "", errNoRelease
	}
	res.Body.Close()
	target, err := url.Parse(res.Header.Get("Location"))
	if err != nil {
		return "", errNoRelease
	}
	tag := versionTag.FindStringSubmatch(path.Base(target.Path))
	if tag == nil {
		return "", errNoRelease
	}
	if !newer(tag[1], current) {
		return "", nil
	}
	return tag[1], nil
}

func download(ctx context.Context, address string, limit int64, to io.Writer) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	client := http.Client{CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if r.URL.Scheme != "https" || len(via) > 5 {
			return errDownload
		}
		return nil
	}}
	res, err := client.Do(req)
	if err != nil {
		return errDownload
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return errDownload
	}
	n, err := io.Copy(to, io.LimitReader(res.Body, limit+1))
	if err != nil || n > limit {
		return errDownload
	}
	return nil
}

func fetchRelease(ctx context.Context, version, dir string) (string, error) {
	base := releasePage + "/download/v" + version + "/" + exeName
	var sums strings.Builder
	if err := download(ctx, base+".sha256", 1024, &sums); err != nil {
		return "", err
	}
	want := sumLine.FindString(sums.String())
	if want == "" {
		return "", errBadFile
	}
	file := filepath.Join(dir, exeName)
	out, err := os.OpenFile(file, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o700)
	if err != nil {
		return "", err
	}
	sum := sha256.New()
	err = download(ctx, base, updateLimit, io.MultiWriter(out, sum))
	if closed := out.Close(); err == nil {
		err = closed
	}
	if err != nil {
		return "", err
	}
	if hex.EncodeToString(sum.Sum(nil)) != want {
		return "", errBadFile
	}
	return file, nil
}

func Update(current, window string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	version, err := NewVersion(ctx, current)
	if err != nil || version == "" {
		return err
	}
	dir := filepath.Join(DataDir(), "update")
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	file, err := fetchRelease(ctx, version, dir)
	if err != nil {
		return err
	}
	cmd := exec.Command(file, "install", "", fmt.Sprintf("%s,%d", window, os.Getpid()))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if cmd.Run() != nil {
		return errors.New(lastError())
	}
	return nil
}

func WaitForExit(id string) {
	pid, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return
	}
	process, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return
	}
	defer windows.CloseHandle(process)
	windows.WaitForSingleObject(process, 10000)
}
