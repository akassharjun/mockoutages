package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/akassharjun/mockoutages/internal/challenge"
	"github.com/akassharjun/mockoutages/internal/progress"
	"github.com/akassharjun/mockoutages/internal/sandbox"
	"github.com/akassharjun/mockoutages/internal/server"
	"github.com/akassharjun/mockoutages/web"
)

func serve(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("mockoutages", flag.ContinueOnError)
	flags.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	port := flags.Int("port", 9110, "")
	noBrowser := flags.Bool("no-browser", false, "")
	if err := flags.Parse(args); err != nil {
		return err
	}
	challenges, err := challenge.LoadAll(challengesDir)
	if err != nil {
		return err
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	store, err := progress.Open(filepath.Join(config, "mockoutages", "progress.json"))
	if err != nil {
		return err
	}
	// Only this computer may connect. The site gives out root shells, so this is not an option.
	// Listening first also proves that no other copy runs here before its containers are cleaned.
	listener, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		return fmt.Errorf("%w (is Mock Outages already running? Or choose another port with -port)", err)
	}
	defer listener.Close()
	sb, err := sandbox.New(ctx, fmt.Sprintf("serve-%d", *port))
	if err != nil {
		return err
	}
	if err := sb.Clean(ctx); err != nil {
		return fmt.Errorf("removing old containers: %w", err)
	}

	token := rand.Text()
	app := server.New(challenges, sb, store)
	defer app.Close()
	srv := &http.Server{
		Handler:           app.Handler(web.Files, token, *port),
		ReadHeaderTimeout: 5 * time.Second,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(listener) }()

	// The token is in the fragment, which browsers never send to a server.
	url := fmt.Sprintf("http://127.0.0.1:%d/#token=%s", *port, token)
	fmt.Printf("Mock Outages is running at %s\nPress Ctrl+C to stop.\n", url)
	if !*noBrowser {
		if remove, err := openBrowser(url); err != nil {
			fmt.Println("Open the link above in your browser.")
		} else {
			defer remove()
		}
	}
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	fmt.Println("\nStopping, and removing the container.")
	stopping, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := srv.Shutdown(stopping); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return nil
}

// openBrowser opens url through a private file. Other users of this computer can see the arguments
// of a command, and the URL holds the token.
func openBrowser(url string) (remove func(), err error) {
	command := "xdg-open"
	if runtime.GOOS == "darwin" {
		command = "open"
	}
	f, err := os.CreateTemp("", "mockoutages-*.html") // readable by this user only
	if err != nil {
		return nil, err
	}
	remove = func() { os.Remove(f.Name()) }
	_, err = fmt.Fprintf(f, `<!doctype html><meta http-equiv="refresh" content="0;url=%s">`, url)
	if err = errors.Join(err, f.Close()); err == nil {
		err = exec.Command(command, f.Name()).Run()
	}
	if err != nil {
		remove()
		return nil, err
	}
	return remove, nil
}
