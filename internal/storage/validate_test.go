package storage

import "testing"

func TestValidateProfile(t *testing.T) {
	IsReservedNickname = func(n string) bool { return n == "shell" || n == "list" }
	defer func() { IsReservedNickname = nil }()
	cases := []struct {
		nick, name, email, key string
		ok                     bool
	}{
		{"work", "Ada", "ada@corp.example", "", true},
		{"work", "Ada", "not-an-email", "", false},
		{"work", "", "ada@corp.example", "", false},
		{"work", "  ", "ada@corp.example", "", false},
		{"shell", "Ada", "ada@corp.example", "", false},
		{"list", "Ada", "ada@corp.example", "", false},
		{"my work", "Ada", "ada@corp.example", "", false},
		{"", "Ada", "ada@corp.example", "", false},
		{"work", "Ada", "ada@corp.example", "/no/such/key", false},
	}
	for _, c := range cases {
		err := ValidateProfile(c.nick, c.name, c.email, c.key)
		if (err == nil) != c.ok {
			t.Errorf("%+v: err=%v, want ok=%v", c, err, c.ok)
		}
	}
}
