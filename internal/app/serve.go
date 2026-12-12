package app

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/viewer"
)

// DefaultAddr는 serve의 기본 주소. 이 컴퓨터에서만 열린다.
const DefaultAddr = "127.0.0.1:8070"

func init() {
	register(command{name: "serve", usage: "serve [--addr 127.0.0.1:8070] [--open] [--theme <preset>]",
		summary: "read-only web viewer for users", v1: true, run: cmdServe})
}

func cmdServe(e *Env) int {
	fs := newFlags(e, "serve")
	addr := fs.String("addr", DefaultAddr, "address to listen on (default: this computer only)")
	open := fs.Bool("open", false, "open a browser")
	theme := fs.String("theme", "", "theme preset for this run: default, paper, contrast or compact")
	if _, err := parse(fs, e.Args); err != nil {
		return ExitUsage
	}
	r, err := locate.Find(locate.Options{Wiki: e.Global.Wiki, Project: e.Global.Project, Cwd: e.Global.Cwd})
	if err != nil {
		return e.fail(err)
	}
	v, err := viewer.New(r.Root, versionString())
	if err != nil {
		return e.fail(err)
	}
	if *theme != "" {
		if _, ok := viewer.Presets[*theme]; !ok {
			fmt.Fprintf(e.Err, T("unknown theme %q (presets: %s)\n"), *theme, strings.Join(viewer.PresetNames, ", "))
			return ExitUsage
		}
		v.ThemeFlag = *theme
	}
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return e.fail(err)
	}
	if host, _, _ := net.SplitHostPort(ln.Addr().String()); net.ParseIP(host).IsLoopback() {
		v.Local = true // 이 컴퓨터에서만 열렸을 때만 테마 화면이 설정을 저장한다
	}
	url := "http://" + ln.Addr().String() + "/"
	if r.Key != "common" && locate.KeyExists(r.Root, r.Key) {
		url += "s/" + r.Key
	}
	if host, _, _ := net.SplitHostPort(ln.Addr().String()); !net.ParseIP(host).IsLoopback() {
		fmt.Fprintf(e.Err, T("caution: %s can be opened from other machines. There is no authentication, so use it only on a network you trust.\n"), host)
	}
	fmt.Fprintf(e.Out, T("wiki viewer (read-only): %s\nwiki: %s\nPress Ctrl+C to stop\n"), url, r.Root)
	if *open {
		openBrowser(url)
	}
	srv := &http.Server{Handler: v.Handler(), ReadHeaderTimeout: 10 * time.Second}
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return e.fail(err)
	}
	return ExitOK
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
