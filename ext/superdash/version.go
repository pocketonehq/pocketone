package superdash

import "pocketone.dev/ext/extkit"

// version is PocketOne's, written as PocketBase's own dashboard shows it (ext/standard's branding): "v0.0.2", "dev".
func version() string {
	v := extkit.PocketOneVersion
	if v != "" && v[0] >= '0' && v[0] <= '9' {
		return "v" + v
	}
	return v
}
