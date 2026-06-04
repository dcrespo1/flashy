package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var dumpCmd = &cobra.Command{
	Use:   "dump <deck> <path>",
	Short: "Export a deck to a JSON file",
	Args:  cobra.MinimumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		s, err := newStore()
		if err != nil {
			fmt.Println("Error loading config:", err)
			return
		}
		destPath := args[len(args)-1]
		deckName := strings.Join(args[:len(args)-1], " ")

		if err := copyFile(s.DeckPath(deckName), destPath); err != nil {
			fmt.Println("Error exporting deck:", err)
			return
		}
		fmt.Printf("Exported \"%s\" to %s\n", deckName, destPath)
	},
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func init() {
	rootCmd.AddCommand(dumpCmd)
}
