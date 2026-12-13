package git

import (
	"reflect"
	"testing"
)

func TestSSHKeyPathQuotingRoundTrip(t *testing.T) {
	for _, path := range []string{"/home/a/.ssh/id_work", "/home/a/my keys/id", "/home/a/it's/id", `/tmp/$x "y"/id`} {
		cmd := "ssh -i " + quoteIfNeeded(path) + " -o IdentitiesOnly=yes"
		want := []string{"ssh", "-i", path, "-o", "IdentitiesOnly=yes"}
		if got := splitShellWords(cmd); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %q want %q", path, got, want)
		}
	}
}
