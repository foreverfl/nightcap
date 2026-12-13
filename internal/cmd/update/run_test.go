package update

import "testing"

func TestDescribeUpdateSaysAlreadyLatestWhenTheVersionStays(t *testing.T) {
	got := describeUpdate("v0.1.13", "v0.1.13")
	want := "nightcap v0.1.13 is already the latest"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestDescribeUpdateShowsBothVersionsWhenItChanged(t *testing.T) {
	got := describeUpdate("v0.1.12", "v0.1.13")
	want := "updated nightcap v0.1.12 → v0.1.13"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
