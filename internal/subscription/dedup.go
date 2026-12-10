package subscription

import "fmt"

// NameDeduplicator enforces first-come-first-served proxy name uniqueness,
// renaming colliding names with " (<n>)" starting at n = 2.
type NameDeduplicator struct {
	usedNames map[string]bool
}

// NewNameDeduplicator creates a new NameDeduplicator.
func NewNameDeduplicator() *NameDeduplicator {
	return &NameDeduplicator{
		usedNames: make(map[string]bool),
	}
}

// DeduplicateProxy checks proxy["name"] and, if already taken, renames it to
// "<name> (<n>)" for the smallest n >= 2 that is not yet in use.
// Missing, non-string, or empty names are left untouched.
func (d *NameDeduplicator) DeduplicateProxy(proxy map[string]any) {
	if d == nil || proxy == nil {
		return
	}
	name, ok := proxy["name"].(string)
	if !ok || name == "" {
		return
	}
	candidate := name
	for n := 2; d.usedNames[candidate]; n++ {
		candidate = fmt.Sprintf("%s (%d)", name, n)
	}
	d.usedNames[candidate] = true
	if candidate != name {
		proxy["name"] = candidate
	}
}

// DeduplicateProxies deduplicates proxy names in slice order.
func DeduplicateProxies(proxies []map[string]any) {
	d := NewNameDeduplicator()
	for _, p := range proxies {
		d.DeduplicateProxy(p)
	}
}

// DeduplicateSingboxOutbounds filters outbounds so that each non-empty "tag"
// appears at most once (first-come-first-served; duplicate tags are skipped).
func DeduplicateSingboxOutbounds(outbounds []map[string]any) []map[string]any {
	if len(outbounds) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(outbounds))
	out := make([]map[string]any, 0, len(outbounds))
	for _, ob := range outbounds {
		if ob == nil {
			continue
		}
		tag, ok := ob["tag"].(string)
		if ok && tag != "" {
			if seen[tag] {
				continue
			}
			seen[tag] = true
		}
		out = append(out, ob)
	}
	return out
}
