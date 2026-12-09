package app

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"time"

	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/viewer"
)

// DefaultAddr는 serve의 기본 주소. 이 컴퓨터에서만 열린다.
const DefaultAddr = "127.0.0.1:8070"

func init() {
	register(command{name: "serve", usage: "serve [--addr 127.0.0.1:8070] [--open]",
		summary: "사람용 읽기 전용 웹 뷰어", v1: true, run: cmdServe})
}

func cmdServe(e *Env) int {
	fs := newFlags(e, "serve")
	addr := fs.String("addr", DefaultAddr, "들을 주소 (기본: 이 컴퓨터에서만)")
	open := fs.Bool("open", false, "브라우저 열기")
	if _, err := parse(fs, e.Args); err != nil {
		return ExitUsage
	}
	r, err := locate.Find(locate.Options{Wiki: e.Global.Wiki, Project: e.Global.Project, Cwd: e.Global.Cwd})
	if err != nil {
		return e.fail(err)
	}
	v, err := viewer.New(r.Root, Version)
	if err != nil {
		return e.fail(err)
	}
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return e.fail(err)
	}
	url := "http://" + ln.Addr().String() + "/"
	if r.Key != "common" && locate.KeyExists(r.Root, r.Key) {
		url += "s/" + r.Key
	}
	if host, _, _ := net.SplitHostPort(ln.Addr().String()); !net.ParseIP(host).IsLoopback() {
		fmt.Fprintf(e.Err, "주의: %s 은(는) 다른 기기에서도 열린다. 인증이 없으니 믿는 망에서만 쓴다.\n", host)
	}
	fmt.Fprintf(e.Out, "위키 뷰어 (읽기 전용): %s\n위키: %s\n끝내려면 Ctrl+C\n", url, r.Root)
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
