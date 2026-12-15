package repopolicy

import "testing"

func TestVerifiedNote(t *testing.T) {
	cases := []struct {
		name    string
		changed []string
		body    string
		warn    bool
	}{
		{"app code without note", []string{"internal/pet/pet.go"}, "Rework the walk.", true},
		{"root app code without note", []string{"installers.go"}, "Tidy.", true},
		{"empty note", []string{"internal/pet/pet.go"}, "Verified:", true},
		{"app code with note", []string{"internal/pet/pet.go"}, "Rework.\n\nVerified: ran the app on Linux.", false},
		{"bold note in a list", []string{"internal/pet/pet.go"}, "- **Verified:** ran it on Windows", false},
		{"tests only", []string{"internal/pet/pet_test.go"}, "Add tests.", false},
		{"testdata only", []string{"internal/pet/testdata/x.go"}, "Add data.", false},
		{"policy tool only", []string{"internal/repopolicy/body.go", "cmd/repopolicy/main.go"}, "Tidy.", false},
		{"scripts and docs only", []string{"install.sh", "README.md"}, "Tidy.", false},
	}
	for _, c := range cases {
		got := VerifiedNote{}.Check(PullRequest{Changed: c.changed, Body: c.body})
		if (len(got) == 1) != c.warn || len(got) > 1 {
			t.Errorf("%s: findings %v, want warning %v", c.name, got, c.warn)
		}
		if len(got) == 1 && got[0].Severity != Warning {
			t.Errorf("%s: severity %v, want Warning", c.name, got[0].Severity)
		}
	}
}
