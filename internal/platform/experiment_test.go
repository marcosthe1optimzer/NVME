package platform

import (
	"errors"
	"strings"
	"testing"
)

type sandboxMachine struct {
	state   MachineState
	record  string
	fail    string
	changes int
}

func (b *sandboxMachine) read(k string) (MachineState, error) {
	if b.fail == "read" || b.changes > 0 && b.fail == "after" {
		return MachineState{}, errors.New("read")
	}
	return b.state, nil
}
func (b *sandboxMachine) receipt(k string) (string, error) { return b.record, nil }
func (b *sandboxMachine) save(k, id string) error {
	if b.fail == "save" {
		return errors.New("block")
	}
	b.record = id
	return nil
}
func (b *sandboxMachine) guard(k string) error {
	if b.fail == "policy" {
		return errors.New("blocked")
	}
	return nil
}
func (b *sandboxMachine) change(k, id string, restore bool) (bool, error) {
	if b.record != id {
		panic("missing receipt")
	}
	b.changes++
	switch b.fail {
	case "reboot":
		return true, nil
	case "denied":
		return false, errors.New("denied")
	case "ignored":
		return false, nil
	}
	b.state.State = "Off"
	if restore {
		b.state.State = "On"
	}
	return false, nil
}
func TestOnlyReviewedMachineExperiments(t *testing.T) {
	yes := func(string) bool { return true }
	for arg, id := range map[string]string{"--hpet": `ACPI\PNP0103\0`, "--hyperv": hvFeature} {
		base := sandboxMachine{state: MachineState{id, "On"}}
		for _, fail := range []string{"read", "save", "policy", "ignored", "denied", "after", "reboot", "cancel", "external", "wrong"} {
			b := base
			b.fail = fail
			if fail == "wrong" {
				b.state.ID = "unrelated"
			}
			msg, e := experiment(&b, arg+"-off", func(string) bool {
				if fail == "external" {
					b.state.State = "Off"
				}
				return fail != "cancel"
			})
			if fail == "reboot" {
				if !strings.Contains(msg, "Restart") || b.record == "" {
					t.Fatal(msg, e)
				}
				continue
			}
			if fail == "cancel" {
				if b.changes != 0 || b.record != "" {
					t.Fatal(fail)
				}
				continue
			}
			if e == nil {
				t.Fatal(fail)
			}
			if fail == "after" || fail == "ignored" {
				if b.record == "" {
					t.Fatal("lost recovery")
				}
			} else if fail != "denied" && b.changes != 0 {
				t.Fatal(fail)
			}
		}
		if _, e := experiment(&base, arg+"-restore", yes); e == nil {
			t.Fatal("no original")
		}
		if _, e := experiment(&base, arg+"-off", yes); e != nil || base.record != id || base.state.State != "Off" {
			t.Fatal(e)
		}
		if _, e := experiment(&base, arg+"-off", yes); e == nil {
			t.Fatal("duplicate")
		}
		if _, e := experiment(&base, arg+"-restore", yes); e != nil || base.record != "" || base.state.State != "On" {
			t.Fatal(e)
		}
	}
}
func TestMachineIDs(t *testing.T) {
	for _, id := range []string{`ROOT\PNP0103\1`, `ACPI\PNP0103\`, `ACPI\PNP0103\1 /force`, `ACPI\PNP0103\1\2`, `ACPI\PNP01030\1`} {
		if hpetID(id) {
			t.Fatal(id)
		}
	}
	if IsExperiment("--hpet-off /force") || IsExperiment("--hyperv") {
		t.Fatal("accepted arguments")
	}
	for input, want := range map[string]string{"State : Enabled\r\n": "On", "State : Disabled": "Off", "State : Disable Pending": "Restart required", "State : Enabled\nState : Disabled": "Unknown", "State : Disabled with Payload Removed": "Unknown"} {
		if featureState(input) != want {
			t.Fatal(input)
		}
	}
}
