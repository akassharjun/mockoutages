package server

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/akassharjun/mockoutages/internal/challenge"
)

var (
	bashTime  = regexp.MustCompile(`^#(\d{9,11})$`)
	statement = regexp.MustCompile(`^(\d{4}-\d\d-\d\d \d\d:\d\d:\d\d)\S* UTC .*LOG:  statement: (.*)`)
)

// seenSteps finds the steps of a trail in the output of Sandbox.History. It returns the second, since
// began, at which each one was first seen.
func seenSteps(history string, trail []challenge.Step, began time.Time) map[int]int {
	seen := map[int]int{}
	var at time.Time
	for line := range strings.Lines(history) {
		line = strings.TrimRight(line, "\r\n")
		if m := bashTime.FindStringSubmatch(line); m != nil {
			n, _ := strconv.ParseInt(m[1], 10, 64)
			at = time.Unix(n, 0)
			continue
		}
		if m := statement.FindStringSubmatch(line); m != nil {
			at, _ = time.Parse(time.DateTime, m[1])
			line = m[2]
		} else if strings.Contains(line, " UTC [") {
			at = time.Time{} // another kind of log line
		}
		if at.IsZero() {
			continue
		}
		second := max(0, int(at.Sub(began).Seconds()))
		for i, step := range trail {
			if old, ok := seen[i]; step.Matches(line) && (!ok || second < old) {
				seen[i] = second
			}
		}
	}
	return seen
}
