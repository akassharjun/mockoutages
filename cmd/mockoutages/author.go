package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/akassharjun/mockoutages/internal/challenge"
	"github.com/akassharjun/mockoutages/internal/sandbox"
)

func lint() error {
	all, err := challenge.LoadAll(challengesDir)
	if err != nil {
		return err
	}
	fmt.Printf("%d challenges are valid\n", len(all))
	return nil
}

func test(ctx context.Context, ids []string) error {
	var chosen []*challenge.Challenge
	if len(ids) == 0 {
		all, err := challenge.LoadAll(challengesDir)
		if err != nil {
			return err
		}
		chosen = all
	}
	for _, id := range ids {
		c, err := challenge.Load(filepath.Join(challengesDir, filepath.Base(id)))
		if err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		chosen = append(chosen, c)
	}
	sb, err := sandbox.New(ctx, "test")
	if err != nil {
		return err
	}
	failed := make([]bool, len(chosen))
	slots := make(chan struct{}, 3)
	var wg sync.WaitGroup
	for i, c := range chosen {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			begin := time.Now()
			if err := prove(ctx, sb, c); err != nil {
				failed[i] = true
				fmt.Printf("FAIL  %s: %s\n", c.ID, printable(err))
				return
			}
			fmt.Printf("ok    %s (%.1fs)\n", c.ID, time.Since(begin).Seconds())
		})
	}
	wg.Wait()
	if slices.Contains(failed, true) {
		return errors.New("some challenges failed")
	}
	return nil
}

// prove runs a challenge the way a learner meets it: broken first, fixed by the solution after.
func prove(ctx context.Context, sb *sandbox.Sandbox, c *challenge.Challenge) error {
	if err := sb.Prepare(ctx, c.Topic); err != nil {
		return err
	}
	id, err := sb.Start(ctx, c)
	if err != nil {
		return err
	}
	defer sb.Remove(id)
	res, err := sb.Run(ctx, id, c.Check, sandbox.CheckLimit)
	switch {
	case err != nil:
		return fmt.Errorf("check.sh before the fix: %w", err)
	case res.ExitCode == 0:
		return errors.New("check.sh passes before anything was fixed")
	case res.ExitCode != 1 || res.Output == "" || strings.Contains(res.Output, "\n"):
		return fmt.Errorf("check.sh must print one line and exit 1 while broken, got status %d and %q", res.ExitCode, res.Output)
	}
	if res, err = sb.Run(ctx, id, c.Solve, sandbox.SetupLimit); err != nil || res.ExitCode != 0 {
		return fmt.Errorf("solve.sh: status %d, %q, %w", res.ExitCode, res.Output, err)
	}
	if res, err = sb.Run(ctx, id, c.Check, sandbox.CheckLimit); err != nil || res.ExitCode != 0 {
		return fmt.Errorf("check.sh after solve.sh: status %d, %q, %w", res.ExitCode, res.Output, err)
	}
	return nil
}

var template = map[string]string{
	"challenge.yaml": `title: Short name
page: The alert someone on call would receive
topic: linux
difficulty: easy
minutes: 15
hints:
  - Point at where to look.
  - Name the tool or the idea.
  - Say almost exactly what to do.
trail:
  - step: Read the state file
    seen: 'cat .*state'
  - step: Write the new state
    seen: 'echo .*state'
`,
	"task.md": "What is wrong, as a user would notice it.\n\n**Goal:** what must be true once it is fixed.\n",
	"solution.md": "The cause in one sentence.\n\n```\ncat /srv/state              # broken\necho fixed > /srv/state\n```\n\n" +
		"**Why:** the idea worth remembering.\n",
	"setup.sh": "# Runs as root in a fresh container. Break something here.\necho broken > /srv/state\n",
	"check.sh": "# Exit 0 when it is fixed. Otherwise print one line and exit 1.\n" +
		"[ \"$(cat /srv/state)\" = fixed ] || { echo \"/srv/state does not say fixed\"; exit 1; }\n",
	"solve.sh": "# The fix. mockoutages test runs it, learners never see it.\necho fixed > /srv/state\n",
}

func scaffold(id string) error {
	dir := filepath.Join(challengesDir, filepath.Base(id))
	if err := os.Mkdir(dir, 0o755); err != nil {
		return err
	}
	for name, body := range template {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			return err
		}
	}
	if _, err := challenge.Load(dir); err != nil {
		return errors.Join(fmt.Errorf("%s: %w", id, err), os.RemoveAll(dir))
	}
	fmt.Printf("Created %s. Edit it, then run: mockoutages test %s\n", dir, filepath.Base(id))
	return nil
}
