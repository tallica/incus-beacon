// Package notify tells people when an instance's update status changes.
package notify

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/rs/zerolog"

	"github.com/tallica/incus-beacon/internal/check"
	"github.com/tallica/incus-beacon/internal/incus"
	"github.com/tallica/incus-beacon/internal/metrics"
	"github.com/tallica/incus-beacon/internal/registry"
	"github.com/tallica/incus-beacon/internal/update"
)

const (
	statusUpdate = string(check.UpdateAvailable)
	statusError  = string(check.Error)

	// What an update by serve came to, as in user.incus-beacon.update-status.
	statusUpdated    = update.Updated
	statusRolledBack = update.RolledBack
	statusFailed     = update.Failed
	statusRefused    = update.Refused

	kindDigest = "digest" // the same tag on new layers
	kindTag    = "tag"    // a newer tag
)

type Transition struct {
	Project  string `json:"project"`
	Instance string `json:"instance"`
	Image    string `json:"image"`
	Status   string `json:"status"`
	Previous string `json:"previous_status,omitempty"`
	Latest   string `json:"latest,omitempty"`
	Kind     string `json:"kind,omitempty"`
	Reason   string `json:"reason,omitempty"`

	ComposeProject string `json:"compose_project,omitempty"`
	ComposeService string `json:"compose_service,omitempty"`
}

// Notable follows docs/ARCHITECTURE.md#notifications.
func Notable(prev, next incus.Beacon, errors bool) bool {
	switch next.Status {
	case statusUpdate:
		return prev.Status != statusUpdate || prev.Latest != next.Latest
	case statusError:
		return errors && prev.Status != statusError
	}
	return false
}

func NewTransition(t incus.Target, next incus.Beacon) Transition {
	return Transition{
		Project:  t.Project,
		Instance: t.Instance,
		Image:    next.Current,
		Status:   next.Status,
		Previous: t.Beacon.Status,
		Latest:   next.Latest,
		Kind:     kindOf(next),
		Reason:   next.Error,

		ComposeProject: t.ComposeProject,
		ComposeService: t.ComposeService,
	}
}

// NewApplied reports an update serve tried: status is its outcome, from and to the refs.
func NewApplied(t incus.Target, status, from, to, reason string) Transition {
	return Transition{
		Project:  t.Project,
		Instance: t.Instance,
		Image:    from,
		Status:   status,
		Previous: t.Beacon.Status,
		Latest:   to,
		Kind:     kindOf(t.Beacon),
		Reason:   reason,

		ComposeProject: t.ComposeProject,
		ComposeService: t.ComposeService,
	}
}

// WithApplied adds an update's outcome in place of the instance's offer line, but for a refusal.
func WithApplied(changes []Transition, applied Transition) []Transition {
	out := slices.Clone(changes)
	if slices.Contains([]string{statusUpdated, statusRolledBack, statusFailed}, applied.Status) {
		out = slices.DeleteFunc(out, func(tr Transition) bool {
			return tr.Project == applied.Project && tr.Instance == applied.Instance
		})
	}
	return append(out, applied)
}

func kindOf(b incus.Beacon) string {
	if b.Status != statusUpdate {
		return ""
	}
	if r, err := registry.ParseRef(b.Current); err == nil && strings.HasPrefix(b.Latest, r.Tag+"@") {
		return kindDigest
	}
	return kindTag
}

// Batch is what one check found worth sending.
type Batch struct {
	Server      string // the Incus server_name; empty when unknown
	Transitions []Transition
}

// style is a chat service's markup; code also keeps refs from becoming links.
type style struct {
	bold, code func(string) string
}

func wrap(mark string) func(string) string {
	return func(s string) string { return mark + s + mark }
}

var (
	plain        = style{bold: wrap(""), code: wrap("")}
	slackStyle   = style{bold: wrap("*"), code: wrap("`")}
	discordStyle = style{bold: wrap("**"), code: wrap("`")}
)

func Message(b Batch) (title, body string) { return message(b, plain) }

func message(b Batch, st style) (title, body string) {
	counts := map[string]int{}
	var w strings.Builder
	for _, t := range b.Transitions {
		fmt.Fprintf(&w, "• %s (%s): %s", st.bold(t.Instance), t.Project, st.code(shortRef(t.Image)))
		to := st.code(shortRef(t.Latest))
		if sameTag(t.Image, t.Latest) {
			to = "a rebuild of the same tag"
		}
		switch {
		case t.Status == statusUpdated:
			fmt.Fprintf(&w, " updated to %s\n", to)
		case t.Status == statusRolledBack:
			fmt.Fprintf(&w, " update to %s rolled back: %s\n", to, t.Reason)
		case t.Status == statusFailed:
			fmt.Fprintf(&w, " update to %s failed, and so did the rollback: %s\n", to, t.Reason)
		case t.Status == statusRefused:
			fmt.Fprintf(&w, " update refused: %s\n", t.Reason)
		case t.Status != statusUpdate:
			fmt.Fprintf(&w, " check failed: %s\n", t.Reason)
		case t.Kind == kindDigest:
			w.WriteString(" rebuilt\n")
		default:
			fmt.Fprintf(&w, " → %s\n", st.code(shortRef(withTag(t.Image, t.Latest))))
		}
		counts[t.Status]++
	}
	var parts []string
	names := map[string][2]string{
		statusUpdated:    {"updated", "updated"},
		statusRolledBack: {"update rolled back", "updates rolled back"},
		statusFailed:     {"update failed", "updates failed"},
		statusRefused:    {"update refused", "updates refused"},
		statusUpdate:     {"update available", "updates available"},
		statusError:      {"check failing", "checks failing"},
	}
	for _, status := range order {
		if n := counts[status]; n > 0 {
			parts = append(parts, plural(n, names[status][0], names[status][1]))
		}
	}
	title = "incus-beacon"
	if b.Server != "" {
		title += " on " + b.Server
	}
	return title + ": " + strings.Join(parts, ", "), strings.TrimSuffix(w.String(), "\n")
}

// sorted puts updates before failing checks, as the title counts them.
func sorted(ts []Transition) []Transition {
	out := slices.Clone(ts)
	slices.SortStableFunc(out, func(a, b Transition) int {
		return cmp.Or(
			cmp.Compare(rank(a), rank(b)),
			strings.Compare(a.Project, b.Project),
			strings.Compare(a.Instance, b.Instance),
		)
	})
	return out
}

// order is how lines and the title's counts are listed; any other status comes last.
var order = []string{statusUpdated, statusRolledBack, statusFailed, statusRefused, statusUpdate, statusError}

func rank(t Transition) int {
	if i := slices.Index(order, t.Status); i >= 0 {
		return i
	}
	return len(order)
}

// shortRef drops Docker Hub's implied parts, as docker does: nginx:1.27.
func shortRef(ref string) string {
	if rest, ok := strings.CutPrefix(ref, "docker.io/"); ok {
		return strings.TrimPrefix(rest, "library/")
	}
	return ref
}

// sameTag reports an update that kept the tag and moved to its newer digest.
func sameTag(from, to string) bool {
	from, _, _ = strings.Cut(from, "@")
	to, _, _ = strings.Cut(to, "@")
	return to != "" && from == to
}

// withTag is ref with its tag and digest replaced by tag.
func withTag(ref, tag string) string {
	r, err := registry.ParseRef(ref)
	if err != nil {
		ref, _, _ = strings.Cut(ref, "@")
		if i := strings.LastIndexByte(ref, ':'); i > strings.LastIndexByte(ref, '/') {
			ref = ref[:i]
		}
		return ref + ":" + tag
	}
	r.Tag, r.Digest = tag, ""
	return r.String()
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

type Notifier interface {
	Notify(ctx context.Context, b Batch) error
}

// Factory builds a notifier from a --notify-url whose scheme is already https.
type Factory func(u *url.URL, client *http.Client) (Notifier, error)

// factories maps a --notify-url scheme to its sender; adding one adds a service.
var factories = map[string]Factory{
	"discord": newDiscord,
	"slack":   newSlack,
}

// knownHosts sends an https URL copied as-is from a service to that service's sender.
var knownHosts = map[string]string{"discord.com": "discord", "hooks.slack.com": "slack"}

type Options struct {
	URLs    []string
	URLFile string // more URLs, one per line; # starts a comment
	Command string
	Client  *http.Client  // http.DefaultClient when nil
	Timeout time.Duration // per notifier and message; defaultTimeout when zero
	Metrics *metrics.Set  // nil records nothing
	Log     zerolog.Logger
}

const defaultTimeout = 30 * time.Second

type target struct {
	kind  string
	where string // never the full URL: paths and queries hold tokens
	n     Notifier
}

type Sender struct {
	targets []target
	timeout time.Duration
	log     zerolog.Logger
	sent    *metrics.Counter
}

// New fails on a bad URL, so serve stops at start rather than at an update.
func New(opts Options) (*Sender, error) {
	client := opts.Client
	if client == nil {
		client = http.DefaultClient
	}
	s := &Sender{timeout: cmp.Or(opts.Timeout, defaultTimeout), log: opts.Log}
	var errs []error
	urls := opts.URLs
	if opts.URLFile != "" {
		more, err := readURLs(opts.URLFile)
		if err != nil {
			return nil, fmt.Errorf("notify-url-file: %w", err)
		}
		urls = append(slices.Clone(urls), more...)
	}
	for i, raw := range urls {
		t, err := parse(raw, client)
		if err != nil {
			errs = append(errs, fmt.Errorf("notify-url #%d: %w", i+1, err))
			continue
		}
		s.targets = append(s.targets, t)
	}
	if opts.Command != "" {
		c, err := newCommand(opts.Command)
		if err != nil {
			errs = append(errs, fmt.Errorf("notify-command: %w", err))
		} else {
			s.targets = append(s.targets, target{kind: "command", where: c.argv[0], n: c})
		}
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	if opts.Metrics != nil {
		s.sent = opts.Metrics.Counter("incus_beacon_notifications_total",
			"Notification messages by notifier kind and result: sent, or failed.", "notifier", "result")
		for _, t := range s.targets {
			s.sent.Add(0, t.kind, "sent")
			s.sent.Add(0, t.kind, "failed")
		}
	}
	return s, nil
}

func readURLs(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var urls []string
	for line := range strings.Lines(string(b)) {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			urls = append(urls, strings.Fields(line)...)
		}
	}
	return urls, nil
}

func parse(raw string, client *http.Client) (target, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return target{}, errors.New("not a URL") // url.Error would repeat the URL
	}
	if u.Host == "" {
		return target{}, fmt.Errorf("%s URL has no host", u.Scheme)
	}
	where := u.Scheme + "://" + u.Host
	switch u.Scheme {
	case "http", "https":
		if scheme, ok := knownHosts[u.Host]; ok && u.Scheme == "https" {
			n, err := factories[scheme](u, client)
			return target{kind: scheme, where: where, n: n}, err
		}
		return target{kind: "webhook", where: where, n: &webhook{url: u, client: client}}, nil
	}
	f, ok := factories[u.Scheme]
	if !ok {
		return target{}, fmt.Errorf("unknown scheme %q", u.Scheme)
	}
	https := *u
	https.Scheme = "https"
	n, err := f(&https, client)
	if err != nil {
		return target{}, fmt.Errorf("%s: %w", where, err)
	}
	return target{kind: u.Scheme, where: where, n: n}, nil
}

func (s *Sender) Notify(ctx context.Context, b Batch) {
	ts := b.Transitions
	if len(s.targets) == 0 || len(ts) == 0 {
		return
	}
	b.Transitions = sorted(ts)
	for _, t := range s.targets {
		nctx, cancel := context.WithTimeout(ctx, s.timeout)
		err := t.n.Notify(nctx, b)
		cancel()
		result := "sent"
		if err != nil {
			result = "failed"
			s.log.Error().
				Err(err).
				Str("notifier", t.kind).
				Str("to", t.where).
				Int("transitions", len(ts)).
				Msg("notification failed")
		} else {
			s.log.Info().Str("notifier", t.kind).Str("to", t.where).Int("transitions", len(ts)).Msg("notification sent")
		}
		if s.sent != nil {
			s.sent.Add(1, t.kind, result)
		}
	}
}
