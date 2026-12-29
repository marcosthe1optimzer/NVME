// Package engine owns the write protocol. The UI never supplies registry keys,
// commands, plan GUIDs or desired values from imported configuration.
package engine

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Scheme struct{ ID, Token, Base string }
type Backend interface {
	Read(Item, Scheme) (string, error)
	Write(Item, Scheme, string) error
	Allow(Item) error
}
type State struct {
	Value, Reason string
	Binding       string `json:",omitempty"`
}
type Change struct {
	Binding           string `json:",omitempty"`
	Kept              string `json:",omitempty"`
	ID, Before, After string
	Restored          bool
}
type Batch struct {
	Name, Time, Status string
	Scheme             Scheme
	Changes            []Change
	Session            bool
}
type History struct {
	Version int
	Owner   Scheme
	Batches []Batch
}
type DB struct {
	Backend
	Path   string
	H      History
	Notify func(string)
	Fault  error
}

func NewScheme(base string) Scheme {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	return Scheme{fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:]), rand.Text(), base}
}
func Decode(raw []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF {
		return errors.New("extra data in JSON")
	}
	return nil
}
func Save(path string, v any) error {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".nvme-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return replace(f.Name(), path)
}

// Validate both endpoints before letting a damaged history reach a writer.
// A stored user history is never an instruction to run a system experiment.
func validChange(c Change, s Scheme) bool { return validateChange(c, s, false) }

// Released 1.4 builds wrote a 200 ms target. Retain its original undo data
// without admitting it as a new target in an apply transaction.
func validateChange(c Change, s Scheme, history bool) bool {
	legacy := history && c.ID == "hover" && c.After == "200"
	i := Lookup(c.ID)
	if i.ID == "" || !i.Auto() || (!legacy && c.After != Target(i, s)) || c.After == "" || c.Before == "" || c.Before == c.After {
		return false
	}
	if _, e := i.Bind(c.Binding); e != nil {
		return false
	}
	if c.Before == Missing {
		return i.Kind == "String" || i.Kind == "DWORD" || i.Kind == "DX" || i.Kind == "Create" || i.Dynamic()
	}
	switch i.Kind {
	case "String":
		if i.ID == "app-location" {
			return c.Before == "Allow" || c.Before == "Deny" || c.Before == "Prompt"
		}
		_, err := strconv.ParseInt(c.Before, 10, 64)
		return err == nil
	case "DWORD", "AC":
		_, err := strconv.ParseUint(c.Before, 10, 32)
		return err == nil
	case "Startup":
		return c.Before == "1"
	case "DX", "Hotkey", "GameGPU":
		return c.Before == "0" || c.Before == "1"
	case "Plan":
		return !strings.ContainsRune(c.Before, 0)
	}
	return false
}
func Load(path string, b Backend) *DB {
	d := &DB{Path: path, Backend: b, H: History{Version: 1}}
	r, e := os.ReadFile(path)
	if errors.Is(e, os.ErrNotExist) {
		return d
	}
	var h History
	if e != nil || Decode(r, &h) != nil || h.Version != 1 {
		d.Fault = errors.New("history unavailable or damaged • writes locked")
		return d
	}
	for _, batch := range h.Batches {
		for _, c := range batch.Changes {
			if !validateChange(c, batch.Scheme, true) {
				d.Fault = errors.New("unknown history entry • writes locked")
				return d
			}
		}
	}
	d.H = h
	return d
}
func (d *DB) save() error {
	if d.Fault != nil {
		return d.Fault
	}
	e := Save(d.Path, d.H)
	if e != nil {
		d.Fault = e
	}
	return e
}
func (d *DB) report(s string) {
	if d.Notify != nil {
		d.Notify(s)
	}
}
func Target(i Item, s Scheme) string {
	if i.ID == "plan" {
		return s.ID
	}
	return i.Target
}
func (d *DB) Inspect(s Scheme) map[string]State {
	out := map[string]State{}
	for _, i := range Catalog {
		if !i.Auto() {
			continue
		}
		binding, e := d.resolve(i)
		if i.Dynamic() && d.H.Owned(i.ID) {
			for _, batch := range d.H.Batches {
				for _, c := range batch.Changes {
					if c.ID != i.ID || c.Restored {
						continue
					}
					if i.Game() {
						// Undo must remain possible after an update relocates the game.
						binding, e = c.Binding, nil
					} else if binding != c.Binding {
						e = errors.New("startup registration changed • saved entry protected")
					}
				}
			}
		}
		var v string
		originalID := i.ID
		if e == nil {
			i, e = i.Bind(binding)
		}
		if e == nil {
			v, e = d.Read(i, s)
		}
		if e == nil {
			e = d.Allow(i)
		}
		reason := ""
		if e != nil {
			reason = e.Error()
		}
		out[originalID] = State{Value: v, Reason: reason, Binding: binding}
	}
	return out
}
func (b Batch) Live() int {
	n := 0
	for _, c := range b.Changes {
		if !c.Restored {
			n++
		}
	}
	return n
}
func (h History) Pending() bool {
	for _, b := range h.Batches {
		if b.Live() > 0 && (b.Status != "Verified" || b.Session) {
			return true
		}
	}
	return false
}
func (h History) Owned(id string) bool {
	for _, b := range h.Batches {
		for _, c := range b.Changes {
			if !c.Restored && c.ID == id {
				return true
			}
		}
	}
	return false
}

// LiveSession locates the session that owns a plan change even if a newer
// unrelated batch is present. Never restore an already-finished plan.
func (h History) LiveSession() int {
	for n := len(h.Batches) - 1; n >= 0; n-- {
		if !h.Batches[n].Session {
			continue
		}
		for _, c := range h.Batches[n].Changes {
			if c.ID == "plan" && !c.Restored {
				return n
			}
		}
	}
	return -1
}
func (h History) Last() int {
	for n := len(h.Batches) - 1; n >= 0; n-- {
		if h.Batches[n].Live() > 0 {
			return n
		}
	}
	return -1
}
func Validate(ids []string) error {
	seen := map[string]bool{}
	for _, id := range ids {
		i := Lookup(id)
		if i.ID == "" || !i.Auto() || seen[id] {
			return fmt.Errorf("invalid or duplicate selection %q", id)
		}
		if alt := Alternative(id); alt != "" && seen[alt] {
			return fmt.Errorf("conflicting preferences • %s and %s", i.Title, Lookup(alt).Title)
		}
		seen[id] = true
	}
	return nil
}

// Preview is pure. A missing plan requires a visible creation step in the same batch.
func Preview(name string, ids []string, s Scheme, m map[string]State) (Batch, error) {
	b := Batch{Name: name, Scheme: s, Status: "Pending"}
	if err := Validate(ids); err != nil {
		return b, err
	}
	set := map[string]bool{}
	for _, id := range ids {
		set[id] = true
	}
	// Creation precedes tuning. Activate only after every other write verifies.
	var order []Item
	for _, kind := range []int{0, 1, 2} {
		for _, item := range Catalog {
			rank := 1
			if item.Kind == "Create" {
				rank = 0
			} else if item.Kind == "Plan" {
				rank = 2
			}
			if kind == rank {
				order = append(order, item)
			}
		}
	}
	for _, i := range order {
		if !set[i.ID] {
			continue
		}
		v := m[i.ID]
		target := Target(i, s)
		if v.Reason != "" || v.Value == "" || target == "" {
			return b, fmt.Errorf("%s unavailable. %s", i.Title, v.Reason)
		}
		if v.Value == target {
			continue
		}
		if (i.Kind == "Plan" || i.Kind == "AC") && m["create"].Value != "owned" && !set["create"] {
			return b, errors.New("include Create NVME plan first")
		}
		if _, err := i.Bind(v.Binding); err != nil {
			return b, err
		}
		b.Changes = append(b.Changes, Change{ID: i.ID, Before: v.Value, After: target, Binding: v.Binding})
	}
	return b, nil
}
func (d *DB) check(c Change, s Scheme, before string) error {
	i, err := Lookup(c.ID).Bind(c.Binding)
	if err != nil {
		return err
	}
	if i.Kind == "Startup" {
		if err = d.current(i, c.Binding); err != nil {
			return err
		}
	}
	if e := d.Allow(i); e != nil {
		return e
	}
	v, e := d.Read(i, s)
	if e != nil {
		return e
	}
	if v != before {
		return fmt.Errorf("%s changed elsewhere (%s). Left untouched", i.Title, v)
	}
	return nil
}
func (d *DB) Apply(b Batch) error {
	if d.Fault != nil {
		return d.Fault
	}
	for _, c := range b.Changes {
		i := Lookup(c.ID)
		if (i.Kind == "AC" || i.Kind == "Plan") && d.H.Owner.ID != "" && d.H.Owner != b.Scheme {
			return errors.New("owned plan changed • rescan")
		}
	}
	if d.H.Pending() {
		return errors.New("recover the unfinished batch first")
	}
	if len(b.Changes) == 0 {
		return errors.New("nothing differs")
	}
	ids := []string{}
	for _, c := range b.Changes {
		ids = append(ids, c.ID)
		i := Lookup(c.ID)
		if !validChange(c, b.Scheme) || c.Restored || b.Session && i.ID != "plan" {
			return errors.New("invalid preview")
		}
		if d.H.Owned(i.ID) || Alternative(i.ID) != "" && d.H.Owned(Alternative(i.ID)) {
			return fmt.Errorf("review the existing %s change in Recovery first", i.Title)
		}
		if err := d.current(i, c.Binding); err != nil {
			return err
		}
		if e := d.check(c, b.Scheme, c.Before); e != nil {
			return e
		}
	}
	if e := Validate(ids); e != nil {
		return e
	}
	all := b.Changes
	b.Changes = nil
	b.Time = time.Now().Format("2006-01-02 15:04:05")
	b.Status = "Pending"
	n := len(d.H.Batches)
	d.H.Batches = append(d.H.Batches, b)
	p := &d.H.Batches[n]
	for _, c := range all {
		i, _ := Lookup(c.ID).Bind(c.Binding)
		d.report("Applying • " + i.Title)
		e := d.check(c, b.Scheme, c.Before)
		if e == nil {
			p.Changes = append(p.Changes, c)
			if c.ID == "create" {
				d.H.Owner = b.Scheme
			}
			if e = d.save(); e != nil {
				return e
			}
			if e = d.current(Lookup(c.ID), c.Binding); e == nil {
				e = d.Write(i, b.Scheme, c.After)
			}
			if e == nil {
				e = d.check(c, b.Scheme, c.After)
			}
		}
		if e != nil {
			if re := d.Undo(n, ""); re != nil {
				return fmt.Errorf("%v • incomplete recovery: %w", e, re)
			}
			return fmt.Errorf("%s failed • %v • rollback verified", i.Title, e)
		}
	}
	p.Status = "Verified"
	return d.save()
}
func (d *DB) Undo(n int, id string) error {
	if d.Fault != nil {
		return d.Fault
	}
	if n < 0 || n >= len(d.H.Batches) {
		return errors.New("no matching batch")
	}
	b := &d.H.Batches[n]
	prev := b.Status
	b.Status = "Restoring"
	if e := d.save(); e != nil {
		return e
	}
	var issues []string
	for j := len(b.Changes) - 1; j >= 0; j-- {
		c := &b.Changes[j]
		if c.Restored || id != "" && c.ID != id {
			continue
		}
		i, bindErr := Lookup(c.ID).Bind(c.Binding)
		if bindErr != nil {
			issues = append(issues, bindErr.Error())
			continue
		}
		if c.ID == "create" {
			busy := d.H.Owned("plan")
			for _, x := range Catalog {
				if x.Kind == "AC" && d.H.Owned(x.ID) {
					busy = true
				}
			}
			if busy {
				issues = append(issues, "Restore activation and AC settings before removing the plan")
				continue
			}
		}
		d.report("Restoring • " + i.Title)
		v, e := d.Read(i, b.Scheme)
		if e == nil && v != c.Before {
			if e = d.check(*c, b.Scheme, c.After); e == nil {
				e = d.Write(i, b.Scheme, c.Before)
				if e == nil {
					e = d.check(*c, b.Scheme, c.Before)
				}
			}
		}
		if e != nil {
			issues = append(issues, e.Error())
			continue
		}
		c.Restored = true
		if c.ID == "create" {
			d.H.Owner = Scheme{}
		}
		if e = d.save(); e != nil {
			return e
		}
	}
	b.Status = prev
	if b.Live() == 0 {
		b.Status = "Restored"
	} else if len(issues) > 0 {
		b.Status = "Needs review"
	}
	if err := d.save(); err != nil {
		return err
	}
	if len(issues) > 0 {
		return errors.New(strings.Join(issues, " • "))
	}
	return nil
}
func (d *DB) UndoAll() error {
	if d.Fault != nil {
		return d.Fault
	}
	var failures []error
	for n := len(d.H.Batches) - 1; n >= 0; n-- {
		if d.H.Batches[n].Live() > 0 {
			if e := d.Undo(n, ""); e != nil {
				failures = append(failures, e)
			}
		}
	}
	return errors.Join(failures...)
}

// KeepCurrent clears just the reviewed recovery entry after rechecking the
// external value. It can never delete a scheme or write a setting.
func (d *DB) KeepCurrent(n int, id, current string) error {
	if d.Fault != nil {
		return d.Fault
	}
	if n < 0 || n >= len(d.H.Batches) || current == "" || id == "create" {
		return errors.New("invalid recovery decision")
	}
	b := &d.H.Batches[n]
	for j, c := range b.Changes {
		if c.ID != id || c.Restored {
			continue
		}
		if current == c.After {
			return errors.New("the original NVME change is still active")
		}
		if err := d.check(c, b.Scheme, current); err != nil {
			return err
		}
		b.Changes[j].Restored = true
		b.Changes[j].Kept = current
		if b.Live() == 0 {
			b.Status = "External choice kept"
		}
		return d.save()
	}
	return errors.New("no live change")
}

// A vanished source plan cannot be restored. Only a specific, confirmed
// switch to the built-in Balanced plan is permitted in this case.
type PlanLookup interface{ PlanMissing(string) (bool, error) }

func (d *DB) RecoverBalanced(n int) error {
	if d.Fault != nil {
		return d.Fault
	}
	provider, ok := d.Backend.(PlanLookup)
	if !ok || n < 0 || n >= len(d.H.Batches) {
		return errors.New("cannot verify original plan")
	}
	b := &d.H.Batches[n]
	for _, c := range b.Changes {
		if c.ID != "plan" || c.Restored || c.Before == Balanced || c.After == Balanced {
			continue
		}
		absent, e := provider.PlanMissing(c.Before)
		if e != nil || !absent {
			return errors.New("original plan not confirmed missing")
		}
		absent, e = provider.PlanMissing(Balanced)
		if e != nil || absent {
			return errors.New("Windows Balanced is unavailable")
		}
		if e = d.check(c, b.Scheme, c.After); e != nil {
			return e
		}
		if e = d.Write(Lookup("plan"), b.Scheme, Balanced); e != nil {
			return e
		}
		return d.KeepCurrent(n, "plan", Balanced)
	}
	return errors.New("no eligible activation")
}
