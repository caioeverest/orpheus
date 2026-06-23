package cmd

import (
	"fmt"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(vapidKeysCmd)
}

var vapidKeysCmd = &cobra.Command{
	Use:   "vapid-keys",
	Short: "Generate a VAPID key pair for Web Push",
	Long: `Generate a fresh VAPID key pair for Web Push notifications.

Set the printed values as config vars (never commit the private key):

  ORPHEUS_VAPID_PUBLIC=<public>
  ORPHEUS_VAPID_PRIVATE=<private>`,
	RunE: func(_ *cobra.Command, _ []string) error {
		priv, pub, err := webpush.GenerateVAPIDKeys()
		if err != nil {
			return fmt.Errorf("generating VAPID keys: %w", err)
		}
		fmt.Printf("ORPHEUS_VAPID_PUBLIC=%s\n", pub)
		fmt.Printf("ORPHEUS_VAPID_PRIVATE=%s\n", priv)
		return nil
	},
}
