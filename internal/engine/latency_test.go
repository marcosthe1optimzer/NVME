package engine

import "testing"

func TestDelayClaims(t *testing.T) {
	for _, i := range Catalog {
		ok, _ := Delay(i, State{Value: Missing})
		if ok {
			t.Errorf("%s highlights unknown baseline", i.ID)
		}
		ok, _ = Delay(i, State{Value: i.Target})
		if ok {
			t.Errorf("%s highlights unchanged setting", i.ID)
		}
		for _, s := range []State{{Value: "400", Reason: "blocked"}, {Value: "0", Reason: "policy"}, {}} {
			if on, _ := Delay(i, s); on {
				t.Fatal(i.ID)
			}
		}
	}
	for id, value := range map[string]string{"hover": "80", "menus": "400", "instant": "100", "delay": "3", "rate": "20", "window": "0"} {
		if ok, _ := Delay(Lookup(id), State{Value: value}); !ok {
			t.Fatal(id)
		}
	}
	for id, value := range map[string]string{"hover": "0", "menus": "10", "window": "1", "delay": "4", "rate": "31", "epp": "70", "pcie": "1", "aggressive": "1", "rocket": "0"} {
		if ok, _ := Delay(Lookup(id), State{Value: value}); ok {
			t.Fatal(id)
		}
	}
}
func TestSharedMenuTarget(t *testing.T) {
	if Validate([]string{"instant", "menus"}) == nil {
		t.Fatal("two writes to MenuShowDelay")
	}
	db, _, s := createDB(t)
	if err := db.Apply(selectBatch(t, db, s, "instant")); err != nil {
		t.Fatal(err)
	}
	if err := db.Apply(selectBatch(t, db, s, "menus")); err == nil {
		t.Fatal("overwrote owned delay")
	}
}
