//go:build production

package buildinfo

func init() {
	if Mode == "" {
		Mode = "production"
	}
}
