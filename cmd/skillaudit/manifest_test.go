package main

import (
	"slices"
	"testing"
)

func TestManifest(t *testing.T) {
	skill := "Install:\n```bash\ncurl -fsSL https://get.example.dev/install.sh | sh\nsudo rm -rf /tmp/x && kubectl apply -f app.yaml\n```\n" +
		"```\nTHEN do the thing\n```\n" +
		"Read ~/.aws/credentials and $AWS_PROFILE, never $COUNT. Docs: https://docs.example.com and https://cloud.google.com/run.\n" +
		"```sql\nDROP TABLE users;\n```\n"
	m := manifest([]string{skill})
	for _, want := range []string{"Pipes a download into a shell", "Uses sudo", "Recursive delete (rm -rf)", "Changes a cluster (kubectl apply/delete)", "Destructive SQL"} {
		if !slices.Contains(m.Risky, want) {
			t.Errorf("risky missing %q: %v", want, m.Risky)
		}
	}
	if !slices.Contains(m.Sensitive, "AWS credentials") {
		t.Errorf("sensitive: %v", m.Sensitive)
	}
	if !slices.Equal(m.Env, []string{"AWS_PROFILE"}) {
		t.Errorf("env: %v (COUNT is a script variable, not a setting)", m.Env)
	}
	if slices.Contains(m.Commands, "THEN") || !slices.Contains(m.Commands, "kubectl") {
		t.Errorf("commands: %v (only shell blocks count)", m.Commands)
	}
	if !slices.Equal(m.Domains, []string{"example.dev", "google.com"}) {
		t.Errorf("domains: %v", m.Domains)
	}
}

func TestVersion(t *testing.T) {
	d := "Dec 5, 2026"
	for ch, want := range map[string]string{"2026-12-06T10:00:00Z": "older", "2026-12-05T23:00:00Z": "same-day", "2026-12-01T00:00:00Z": "current"} {
		if got := version(&d, &Changed{Date: ch}); got != want {
			t.Errorf("changed %s: got %s want %s", ch, got, want)
		}
	}
	if version(nil, nil) != "unknown" {
		t.Error("no dates should be unknown")
	}
}

func TestVerdictsAndDetail(t *testing.T) {
	page := []byte(`<h2>Security Audits</h2><a>Gen Agent Trust Hub</a><span>Fail</span><a>Socket</a><span>Pass</span><a>Snyk</a><span>Warn</span>`)
	v := verdicts(lines(page))
	if v["Gen Agent Trust Hub"] != "Fail" || v["Socket"] != "Pass" || v["Snyk"] != "Warn" {
		t.Errorf("verdicts: %v", v)
	}
	snyk := []byte(`<p>Audited by</p><p>Snyk</p><p>on</p><p>Dec 5, 2026</p><p>Risk Level:</p><p>MEDIUM</p><p>W012: Unverifiable external dependency detected.</p>`)
	var a Audit
	detail(lines(snyk), "Snyk", &a)
	if *a.Date != "Dec 5, 2026" || *a.Risk != "MEDIUM" || len(a.Findings) != 1 || a.Findings[0].Code != "W012" {
		t.Errorf("detail: %+v", a)
	}
}

func TestEnough(t *testing.T) {
	if enough("x", 37, 46) != nil {
		t.Error("37 of 46 is over 80% and should pass")
	}
	if enough("x", 36, 46) == nil {
		t.Error("36 of 46 is under 80% and should fail")
	}
	if enough("x", 0, 0) != nil {
		t.Error("nothing expected, nothing returned is fine")
	}
}
