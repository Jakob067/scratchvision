package dataset

import "testing"

func TestValidateLabel(t *testing.T) {
	for _, ok := range []string{"person/yes", "hand/no", "phone", "a_b-1/c2"} {
		if err := ValidateLabel(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "/x", "x/", "x//y", "../x", "a/./b", "Person", "a b", `a\b`} {
		if ValidateLabel(bad) == nil {
			t.Errorf("%q: want error", bad)
		}
	}
}
