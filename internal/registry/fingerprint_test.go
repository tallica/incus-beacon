package registry

import "testing"

// TestFingerprintMatchesIncus uses a public image whose volatile.base_image
// was read from a running Incus instance.
func TestFingerprintMatchesIncus(t *testing.T) {
	t.Parallel()
	layers := []string{
		"sha256:b05093807bb0294152bb9cf86d64da722732dddaf7f8882fa1f120477dbc4db3",
		"sha256:628ff3fa7c1058b67b042b43957c1cc2c4ab23dc37e4d9d12e13d08af3b1d2cd",
	}
	const want = "51ca3b785bcb111e765b2cafd7b31133f3e0330fb1fa605b4bf7a5752247b779"
	if got := LegacyFingerprint(layers); got != want {
		t.Errorf("Fingerprint = %s, want %s", got, want)
	}
}

// TestFingerprintMatchesIncus77 uses nginx:alpine (linux/amd64) as Incus 7.8
// recorded it in volatile.base_image.
func TestFingerprintMatchesIncus77(t *testing.T) {
	t.Parallel()
	const digest = "sha256:25a0ee122bb000ec1286aa01f6dd34c8e01fb1a2c730e723398c513093cdc2c8"
	const want = "ffc00be55feaeefd8af3de71e57b17e8cb199c3c538e40a11bb936d96413521c"
	layers := []string{
		"sha256:881fc932939efef04ca120ad44bbd2c0917851eb247aa4995428afb1e80ede17",
		"sha256:430378e043dfc6bdc0ed06a7621ef1ab1192a95592922e1628f76e02c31b6430",
		"sha256:a9c6fa43bf1ae56f54dbccd12b96f0a67371ae28159b4ae608383c15b00bd236",
		"sha256:f4ebd0cf185181b4c5416519ddb686fae01a555cfb150abdf52c959722acd366",
		"sha256:d72716520005da427f2d4eb2a1e45f3f21b701271fbcb92bbda80f68cbace716",
		"sha256:efd59dbee6cb702d814d3a51dcd15d00675045e4734b90aef6135ce7b6734449",
		"sha256:1dbf173d44d834182da9fc2e8ef156a46b9ca75783b215e6eaa7b7268b0106d2",
		"sha256:2059805b74b570b36395a65a45f8a46bb7d961349e21830a7b6ed4b17b3ce684",
	}
	if got := Fingerprint(digest, layers); got != want {
		t.Errorf("Fingerprint = %s, want %s", got, want)
	}
	img := Image{Fingerprint: Fingerprint(digest, layers), LegacyFingerprint: LegacyFingerprint(layers)}
	if !img.Matches(want) || !img.Matches(LegacyFingerprint(layers)) || img.Matches("") || img.Matches("other") {
		t.Error("Matches must accept the current and legacy fingerprints only")
	}
}
