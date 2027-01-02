package sdkver

import "testing"

func TestBefore(t *testing.T) {
	defer Set("3.14.4")
	for _, c := range []struct {
		v                   string
		major, minor, patch int
		want                bool
	}{
		{"3.14.4", 3, 14, 0, false},
		{"3.13.7", 3, 14, 0, true},
		{"3.13.1", 3, 13, 2, true},
		{"3.13.2", 3, 13, 2, false},
		{"3.11.6", 3, 12, 0, true},
		{"4.0.0", 3, 14, 0, false},
	} {
		Set(c.v)
		if got := Before(c.major, c.minor, c.patch); got != c.want {
			t.Errorf("%s before %d.%d.%d = %v, want %v", c.v, c.major, c.minor, c.patch, got, c.want)
		}
	}
	Set("3.12.2")
	Set("3.15.0-edge")
	if major, minor := Language(); major != 3 || minor != 12 {
		t.Errorf("a pre-release changed the target to %d.%d", major, minor)
	}
}
