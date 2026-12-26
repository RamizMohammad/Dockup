package hub

// Failure summary: when a build fails, simple rules pick the likely cause
// out of its log (the failing stage and command, the exit code and the most
// telling error lines), so the build page and the failure alert can show it
// without anyone reading the whole log. No outside service is involved.

import (
	"bufio"
	"bytes"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/RamizMohammad/dockup/internal/runner"
	"github.com/RamizMohammad/dockup/internal/store"
)

// failKeep is how many lines at the end of a log are looked at.
const failKeep = 3000

var (
	ansiRe = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)
	// buildkit: "#12 [web 4/7] RUN npm ci" or, in the error block, "> [web 4/7] RUN npm ci:"
	bkStepRe = regexp.MustCompile(`^\s*(?:#\d+\s+)?>?\s*\[([^\]]+\d+/\d+)\]\s+(.+?):?\s*$`)
	// buildkit: failed to solve: process "/bin/sh -c npm ci" did not complete successfully: exit code: 1
	bkProcRe = regexp.MustCompile(`process "(?:/bin/sh -c )?(.+?)" did not complete successfully: exit code: (\d+)`)
	// classic builder: The command '/bin/sh -c npm ci' returned a non-zero code: 1
	classicRe = regexp.MustCompile(`The command '(?:/bin/sh -c )?(.+?)' returned a non-zero code: (\d+)`)
	exitRe    = regexp.MustCompile(`(?i)(?:exit status|exit code:?|exited with code|returned a non-zero code:?)\s*(\d+)`)
	// lines that usually carry the cause, strongest first
	errRes = []*regexp.Regexp{
		regexp.MustCompile(`(?i)(failed to solve|did not complete successfully|returned a non-zero code)`),
		regexp.MustCompile(`(?i)^(error|fatal|panic)\b|\b(Error response from daemon|npm ERR!|Traceback \(most recent call last\)|level=error|ERROR:)`),
		regexp.MustCompile(`(?i)\b(error|fatal|failed|failure|denied|refused|not found|no such file|cannot|can't|unable to|invalid|exception|timed out|unauthorized|forbidden)\b|✘`),
	}
	// lines that match the rules but say nothing about the cause
	noiseRe = regexp.MustCompile(`(?i)^(==> (SUCCESS|FAILED)|\(pull failed, continuing\)|\$ )|\b0 errors?\b|\berror(s)?: 0\b|ignore[ -]?errors?`)
)

// logLine is one console line as the build page numbers it.
type logLine struct {
	n     int
	text  string
	stage string
}

// readLogLines reads a build log and numbers its lines as the console
// does (stage markers are not lines of their own), keeping the last
// failKeep lines.
func readLogLines(path string) []logLine {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	var out []logLine
	n, stage := 0, ""
	for sc.Scan() {
		tx := sc.Text()
		if i := strings.IndexByte(tx, '\t'); i > 18 && i < 40 && len(tx) > 4 && tx[4] == '-' {
			tx = tx[i+1:]
		}
		if strings.HasPrefix(tx, runner.StagePrefix) {
			if f := strings.Fields(strings.TrimPrefix(tx, runner.StagePrefix)); len(f) == 2 && f[1] == "running" {
				stage = f[0]
			}
			continue
		}
		n++
		if len(out) == 2*failKeep {
			out = append(out[:0], out[failKeep:]...)
		}
		out = append(out, logLine{n: n, text: ansiRe.ReplaceAllString(tx, ""), stage: stage})
	}
	if len(out) > failKeep {
		out = out[len(out)-failKeep:]
	}
	return out
}

// summarizeFailure picks the likely cause of a failed build from its log.
func summarizeFailure(logPath, reason string, stages []store.Stage) *store.Failure {
	lines := readLogLines(logPath)
	f := &store.Failure{}
	for _, s := range stages {
		if s.Status == "failed" {
			f.Stage = s.Name
		}
	}
	// the hub's own closing line is the reason again: leave it out
	end := len(lines)
	for end > 0 && (strings.HasPrefix(lines[end-1].text, "==> FAILED") || strings.TrimSpace(lines[end-1].text) == "") {
		end--
	}
	lines = lines[:end]
	if f.Stage == "" && len(lines) > 0 {
		f.Stage = lines[len(lines)-1].stage
	}
	// the lines of the failing stage (all of them when stages are unknown)
	from := 0
	if f.Stage != "" {
		from = len(lines)
		for from > 0 && lines[from-1].stage == f.Stage {
			from--
		}
		if from == len(lines) {
			from = 0
		}
	}
	sec := lines[from:]
	// the command: an image build step, else the last command the runner printed
	for i := len(sec) - 1; i >= 0; i-- {
		t := sec[i].text
		if m := bkProcRe.FindStringSubmatch(t); m != nil {
			f.Command = m[1]
			f.Exit, _ = strconv.Atoi(m[2])
			break
		}
		if m := classicRe.FindStringSubmatch(t); m != nil {
			f.Command = m[1]
			f.Exit, _ = strconv.Atoi(m[2])
			break
		}
	}
	for i := len(sec) - 1; i >= 0 && f.Step == ""; i-- {
		if m := bkStepRe.FindStringSubmatch(sec[i].text); m != nil && (f.Command == "" || strings.Contains(m[2], firstWord(f.Command))) {
			f.Step = m[1]
			if f.Command == "" {
				f.Command = m[2]
			}
		}
	}
	if f.Command == "" {
		for i := len(sec) - 1; i >= 0; i-- {
			if strings.HasPrefix(sec[i].text, "$ ") {
				f.Command = strings.TrimPrefix(sec[i].text, "$ ")
				break
			}
		}
	}
	if f.Command == "" {
		switch f.Stage {
		case "pre-deploy":
			f.Command = "pre-deploy command"
		case "post-deploy":
			f.Command = "post-deploy command"
		}
	}
	if f.Exit == 0 {
		if m := exitRe.FindStringSubmatch(reason); m != nil {
			f.Exit, _ = strconv.Atoi(m[1])
		}
	}
	// the cause: the latest line of the strongest kind of error line
	cause, first := -1, -1
	for _, re := range errRes {
		for i := len(sec) - 1; i >= 0 && cause < 0; i-- {
			if t := strings.TrimSpace(sec[i].text); t != "" && !noiseRe.MatchString(t) && re.MatchString(t) {
				cause = i
			}
		}
		if cause >= 0 {
			break
		}
	}
	// the earliest error line of the same run of output, often the real cause
	// that the last line only repeats
	for i := cause - 1; i >= 0 && i >= cause-60; i-- {
		t := strings.TrimSpace(sec[i].text)
		if strings.HasPrefix(t, "$ ") {
			break
		}
		if t != "" && !noiseRe.MatchString(t) && (errRes[1].MatchString(t) || errRes[2].MatchString(t)) {
			first = i
		}
	}
	if cause < 0 && len(sec) > 0 {
		cause = len(sec) - 1
	}
	if f.Exit == 0 && cause >= 0 {
		if m := exitRe.FindStringSubmatch(sec[cause].text); m != nil {
			f.Exit, _ = strconv.Atoi(m[1])
		}
	}
	if cause >= 0 {
		f.Cause = cut(strings.TrimSpace(sec[cause].text), 240)
		f.Line = sec[cause].n
	} else {
		f.Cause = cut(reason, 240)
	}
	f.Lines = failLines(sec, first, cause)
	if f.Cause == "" && f.Command == "" && len(f.Lines) == 0 {
		return nil
	}
	return f
}

// failLines picks up to 12 lines: a little context before the earliest
// error line, and the lines up to the cause, with a gap marker between two
// blocks that are far apart.
func failLines(sec []logLine, first, cause int) []store.FailLine {
	if cause < 0 {
		return nil
	}
	pick := map[int]bool{}
	add := func(a, b int) {
		for i := max(a, 0); i <= b && i < len(sec); i++ {
			pick[i] = true
		}
	}
	add(cause-3, cause+1)
	if first >= 0 {
		add(first-2, first+3)
	}
	var idx []int
	for i := range sec {
		if pick[i] {
			idx = append(idx, i)
		}
	}
	if len(idx) > 12 { // keep the cause block whole
		idx = idx[len(idx)-12:]
	}
	var out []store.FailLine
	for k, i := range idx {
		if k > 0 && i != idx[k-1]+1 {
			out = append(out, store.FailLine{})
		}
		t := strings.TrimRight(sec[i].text, " ")
		isErr := i == cause || i == first
		if !isErr {
			for _, re := range errRes[:2] {
				isErr = isErr || re.MatchString(t)
			}
		}
		out = append(out, store.FailLine{N: sec[i].n, S: cut(t, 300), Err: isErr})
	}
	return out
}

func firstWord(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return f[0]
	}
	return s
}

// failureText is the summary as plain text, for alerts.
func failureText(f *store.Failure) string {
	if f == nil {
		return ""
	}
	var b bytes.Buffer
	for _, l := range f.Lines {
		if l.N == 0 {
			b.WriteString("…\n")
			continue
		}
		b.WriteString(l.S + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// failurePlace names the failing step and command in a few words, for
// alerts (whose summary already names the stage).
func failurePlace(f *store.Failure) string {
	if f == nil {
		return ""
	}
	var parts []string
	if f.Step != "" {
		parts = append(parts, f.Step)
	}
	if f.Command != "" {
		parts = append(parts, cut(f.Command, 80))
	}
	s := strings.Join(parts, " · ")
	if s != "" && f.Exit != 0 {
		s += " (exit " + strconv.Itoa(f.Exit) + ")"
	}
	return s
}

// addFailure reads the likely cause of failed build b from its log and
// keeps it on the build.
func (h *Hub) addFailure(b *store.Build) {
	f := summarizeFailure(h.db.LogPath(b.ID), b.Reason, b.Stages)
	if f == nil {
		return
	}
	b.Failure = f
	h.db.Update(func(s *store.State) {
		for _, x := range s.Builds {
			if x.ID == b.ID {
				x.Failure = f
			}
		}
	})
}
