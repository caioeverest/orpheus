//go:build !production

package buildinfo

// Dev builds omit the "production" build tag, so Mode reports "dev".
// Production builds (-tags production) leave Mode empty.
func init() {
	if Mode == "" {
		Mode = "dev"
	}
}
