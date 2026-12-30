//go:build !js

// Command minigui-shots regenerates the README images. The scenes are compiled
// to WebAssembly and run in headless Chrome, so no window opens; they drive the
// widgets with scripted Input, one step per frame, and post the files back.
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	pkg  = "github.com/crgimenes/minigui/cmd/minigui-shots"
	page = `<!DOCTYPE html><script src="wasm_exec.js"></script><script>
const go = new Go();
WebAssembly.instantiateStreaming(fetch("shots.wasm"), go.importObject).then(r => go.run(r.instance));
</script>`
)

func main() {
	out := flag.String("o", "imgs", "directory to write the images to")
	chrome := flag.String("chrome", "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", "Chrome or Chromium executable")
	font := flag.String("font", "/System/Library/Fonts/ヒラギノ角ゴシック W4.ttc", "font file used in the scenes; needs Japanese glyphs")
	timeout := flag.Duration("t", 2*time.Minute, "give up after this long")
	flag.Usage = func() {
		_, _ = fmt.Fprint(flag.CommandLine.Output(), `Usage: minigui-shots [flags]

Regenerates the README and project page images without opening a window. Writes the name of
each file to stdout. Run it from the repository root.

`)
		flag.PrintDefaults()
		_, _ = fmt.Fprint(flag.CommandLine.Output(), "\nExample:\n  go run ./cmd/minigui-shots -o imgs\n")
	}
	for _, a := range os.Args[1:] {
		if a == "-h" || a == "--help" || a == "-help" {
			flag.CommandLine.SetOutput(os.Stdout)
		}
	}
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	err := run(ctx, *out, *chrome, *font)
	if err != nil {
		log.Fatalf("minigui-shots: %v", err) //nolint:gocritic // the context dies with the process
	}
}

func run(ctx context.Context, out, chrome, font string) error {
	err := os.MkdirAll(out, 0o750)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(out)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()

	tmp, err := os.MkdirTemp("", "minigui-shots")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	wasm := filepath.Join(tmp, "shots.wasm")
	build := exec.CommandContext(ctx, "go", "build", "-o", wasm, pkg) // #nosec G204 -- fixed arguments, own temp dir
	build.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	msg, err := build.CombinedOutput()
	if err != nil {
		return fmt.Errorf("building the scenes: %w\n%s", err, msg)
	}
	goroot, err := exec.CommandContext(ctx, "go", "env", "GOROOT").Output()
	if err != nil {
		return err
	}
	glue := filepath.Join(strings.TrimSpace(string(goroot)), "lib", "wasm", "wasm_exec.js")

	done := make(chan error, 1)
	finish := func(err error) {
		select {
		case done <- err:
		default:
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, page) })
	serveFile := func(path string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, path) }
	}
	mux.HandleFunc("GET /wasm_exec.js", serveFile(glue))
	mux.HandleFunc("GET /shots.wasm", serveFile(wasm))
	mux.HandleFunc("GET /font", serveFile(font))
	mux.HandleFunc("POST /save/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		err := save(root, name, r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			finish(err)
			return
		}
		fmt.Println(filepath.Join(out, name))
	})
	mux.HandleFunc("POST /done", func(_ http.ResponseWriter, r *http.Request) {
		msg, err := io.ReadAll(r.Body)
		if err == nil && len(msg) > 0 {
			err = errors.New(string(msg))
		}
		finish(err)
	})

	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	defer func() { _ = srv.Close() }()
	go func() { _ = srv.Serve(ln) }()

	ctx, stop := context.WithCancel(ctx)
	var logs bytes.Buffer
	browser := exec.CommandContext(ctx, chrome, "--headless=new", "--no-first-run", "--user-data-dir="+filepath.Join(tmp, "profile"),
		"--use-angle=swiftshader", "--enable-unsafe-swiftshader", "--enable-logging=stderr", "http://"+ln.Addr().String()+"/") // #nosec G204 -- the user picks the browser
	browser.Stderr = &logs
	browser.WaitDelay = 5 * time.Second
	err = browser.Start()
	if err != nil {
		stop()
		return err
	}
	var exitErr error
	exited := make(chan struct{})
	go func() {
		exitErr = browser.Wait()
		close(exited)
	}()

	select {
	case err = <-done:
		stop()
		<-exited
		return err
	case <-exited:
		ctxErr := ctx.Err()
		stop()
		return fmt.Errorf("the browser quit before the images were ready: %v (%v)\n%s", exitErr, ctxErr, logs.String())
	}
}

func save(root *os.Root, name string, src io.Reader) error {
	f, err := root.Create(name)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, src)
	return errors.Join(err, f.Close())
}
