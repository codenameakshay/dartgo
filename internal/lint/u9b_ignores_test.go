package lint

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func TestKnownIgnoreNamesFollowsSDKVersion(t *testing.T) {
	orig := sdkver.String()
	t.Cleanup(func() { sdkver.Set(orig) })

	sdkver.Set("3.11.1")
	names311 := knownIgnoreNames()
	if names311["future_sync_value"] {
		t.Errorf("3.11.1: future_sync_value should not be known")
	}
	if !names311["undefined_annotation"] {
		t.Errorf("3.11.1: undefined_annotation should be known")
	}

	sdkver.Set("3.14.4")
	names314 := knownIgnoreNames()
	if !names314["future_sync_value"] {
		t.Errorf("3.14.4: future_sync_value should be known after switching from 3.11.1")
	}
	if names314["undefined_annotation"] {
		t.Errorf("3.14.4: undefined_annotation should not be known after switching from 3.11.1")
	}

	sdkver.Set("3.11.1")
	names311Again := knownIgnoreNames()
	if names311Again["future_sync_value"] || !names311Again["undefined_annotation"] {
		t.Errorf("3.11.1 again: got future_sync_value=%v undefined_annotation=%v", names311Again["future_sync_value"], names311Again["undefined_annotation"])
	}
}
