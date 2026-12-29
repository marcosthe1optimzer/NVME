package main

import (
	"encoding/json"
	"fmt"
	"nvme/internal/engine"
	"nvme/internal/platform"
	"nvme/internal/profiles"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("NVME-CLI diagnose | profiles | tweaks | plan [profile-id]")
		return
	}
	dir, e := platform.UserDir()
	if e != nil {
		fmt.Println(e)
		os.Exit(1)
	}
	d := engine.Load(filepath.Join(dir, "history.json"), platform.Native{})
	out := json.NewEncoder(os.Stdout)
	out.SetIndent("", "  ")
	switch os.Args[1] {
	case "profiles":
		out.Encode(profiles.Presets)
	case "tweaks":
		out.Encode(engine.Catalog)
	case "diagnose":
		out.Encode(platform.Scan(d))
	case "plan":
		t := platform.Scan(d)
		if len(os.Args) == 2 {
			out.Encode(t.Plans)
			return
		}
		for _, p := range profiles.Presets {
			if os.Args[2] == p.ID {
				ids := []string{}
				for _, id := range p.IDs {
					if id == "boost" && t.States[id].Value == "2" {
						continue
					}
					if (id == "plan" || engine.Lookup(id).Kind == "AC") && t.States["create"].Reason != "" {
						continue
					}
					if t.States[id].Reason == "" && !t.History.Owned(id) {
						ids = append(ids, id)
					}
				}
				b, e := engine.Preview(p.Name, ids, t.Scheme, t.States)
				if e != nil {
					fmt.Println(e)
					os.Exit(1)
				}
				out.Encode(b)
				return
			}
		}
		fmt.Println("Unknown profile")
		os.Exit(1)
	default:
		fmt.Println("Unknown command")
		os.Exit(1)
	}
}
