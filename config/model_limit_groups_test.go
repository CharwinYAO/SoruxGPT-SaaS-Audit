package config

import (
	"testing"
	"time"
)

func TestParseModelLimitGroups(t *testing.T) {
	groups, err := ParseModelLimitGroups(" a.b, B , c = 10/5h ; D,e=2/30m;")
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 5 || groups["A.B"] != groups["B"] || groups["B"] != groups["C"] ||
		groups["C"] != (ModelLimitGroup{"A.B", 10, 5 * time.Hour}) ||
		groups["E"] != (ModelLimitGroup{"D", 2, 30 * time.Minute}) {
		t.Fatalf("unexpected groups: %+v", groups)
	}
	for _, invalid := range []string{
		"a,b", "a=1/1h", "a,=1/1h", "a,A=1/1h", "a,b=1/1h;B,c=2/1h",
		"a,b=0/1h", "a,b=1/0s", "a,b=1/1d", "a,b=x/1h", "a,b=1",
	} {
		if _, err := ParseModelLimitGroups(invalid); err == nil {
			t.Errorf("accepted invalid group %q", invalid)
		}
	}
}
