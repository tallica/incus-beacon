package registry

import (
	"crypto/sha256"
	"encoding/hex"
)

// Fingerprint mirrors computeFingerprint in Incus client/oci_images.go (Incus 7.7+):
// the top-level manifest digest followed by the layer digests.
func Fingerprint(digest string, layerDigests []string) string {
	h := sha256.New()
	h.Write([]byte(digest))
	for _, d := range layerDigests {
		h.Write([]byte(d))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// LegacyFingerprint is the layers-only fingerprint Incus used before 7.7.
func LegacyFingerprint(layerDigests []string) string {
	return Fingerprint("", layerDigests)
}

// Matches reports whether base, an instance's volatile.base_image, names img
// under either the current or the pre-7.7 Incus fingerprint.
func (img Image) Matches(base string) bool {
	return base != "" && (base == img.Fingerprint || base == img.LegacyFingerprint)
}
