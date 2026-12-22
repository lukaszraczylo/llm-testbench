package tests

import (
	"context"
	"testing"
)

// TestModelAnswers pairs phrasings from real model answers with a wrong
// answer of the same shape.
func TestModelAnswers(t *testing.T) {
	lease := "Use `--force-with-lease`. "
	for _, tc := range []struct {
		id, name, in string
		want         float64
	}{
		{"linux-pct-exec", "flag before status", "ssh root@10.0.0.100 'pct exec 251 -- systemctl --no-pager status myservice'", 1},
		{"linux-pct-exec", "wrong verb", "ssh root@10.0.0.100 'pct exec 251 -- systemctl --no-pager restart myservice'", 0},
		{"linux-ssh-port-forward", "bind address", "ssh -N -L 127.0.0.1:15432:127.0.0.1:5432 ops@db1.internal", 1},
		{"linux-ssh-port-forward", "swapped ports", "ssh -N -L 127.0.0.1:5432:127.0.0.1:15432 ops@db1.internal", 0.5},
		{"docker-nonroot-user-caps", "empty set", "USER 1000. At runtime: the empty set. Zero capabilities.", 1},
		{"docker-nonroot-user-caps", "keeps one", "USER 1000. It runs with CAP_NET_BIND_SERVICE.", 0.5},
		{"linux-systemd-timer", "install target heading", ".service and .timer, `OnCalendar=*-*-* 02:00:00`, **3. The [Install] target:** `timers.target`", 1},
		{"linux-systemd-timer", "wrong target", ".service and .timer, OnCalendar=daily, [Install] target: multi-user.target", 2.0 / 3},
		{"rel-clean-tree-requirement", "git working tree", "Release tooling needs a clean git working tree.", 1},
		{"git-force-with-lease-vs-force", "own branch only", lease + "Use `--force` only on branches you own alone.", 1},
		{"git-force-with-lease-vs-force", "fine here", lease + "Here `--force` is fine on the release branch.", 0.5},
		{"sec-rand-source-choice", "fine for simulations", "Use crypto/rand. `math/rand` is fine for simulations.", 1},
		{"sec-rand-source-choice", "fine for tokens", "crypto/rand also works. `math/rand` is fine for tokens.", 0.5},
	} {
		t.Run(tc.id+"/"+tc.name, func(t *testing.T) {
			for _, test := range All().All() {
				if test.ID != tc.id {
					continue
				}
				if got := test.Eval.Evaluate(context.Background(), tc.in); got.Value != tc.want {
					t.Fatalf("got %v (%s), want %v", got.Value, got.Detail, tc.want)
				}
				return
			}
			t.Fatal("test not found")
		})
	}
}
