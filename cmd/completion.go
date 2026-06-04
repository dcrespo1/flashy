package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Set up shell tab-completion for flashy",
	Args:  cobra.MatchAll(cobra.MaximumNArgs(1), cobra.OnlyValidArgs),
	ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
	RunE: func(cmd *cobra.Command, args []string) error {
		install, _ := cmd.Flags().GetBool("install")

		shell := ""
		if len(args) > 0 {
			shell = args[0]
		} else {
			shell = detectShell()
		}

		// No shell arg and no --install: print friendly guidance
		if len(args) == 0 && !install {
			printCompletionGuide(shell)
			return nil
		}

		// Shell arg but no --install: output script to stdout for piping
		if len(args) > 0 && !install {
			return generateCompletion(cmd, shell)
		}

		// --install: write to disk and explain next steps
		return installCompletion(cmd, shell)
	},
}

func detectShell() string {
	shell := filepath.Base(os.Getenv("SHELL"))
	switch shell {
	case "bash", "zsh", "fish":
		return shell
	}
	return "bash"
}

func generateCompletion(cmd *cobra.Command, shell string) error {
	switch shell {
	case "bash":
		return cmd.Root().GenBashCompletion(os.Stdout)
	case "zsh":
		return cmd.Root().GenZshCompletion(os.Stdout)
	case "fish":
		return cmd.Root().GenFishCompletion(os.Stdout, true)
	case "powershell":
		return cmd.Root().GenPowerShellCompletionWithDesc(os.Stdout)
	}
	return nil
}

func installCompletion(cmd *cobra.Command, shell string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	switch shell {
	case "bash":
		dir := filepath.Join(home, ".local", "share", "bash-completion", "completions")
		path := filepath.Join(dir, "flashy")
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		defer f.Close()
		if err := cmd.Root().GenBashCompletion(f); err != nil {
			return err
		}
		fmt.Printf("Installed bash completions to %s\n\n", path)
		fmt.Println("Restart your terminal or run:")
		fmt.Printf("  source %s\n", path)

	case "zsh":
		dir := filepath.Join(home, ".zsh", "completions")
		path := filepath.Join(dir, "_flashy")
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		defer f.Close()
		if err := cmd.Root().GenZshCompletion(f); err != nil {
			return err
		}
		fmt.Printf("Installed zsh completions to %s\n\n", path)
		fmt.Println("Make sure your ~/.zshrc contains:")
		fmt.Println("  fpath=(~/.zsh/completions $fpath)")
		fmt.Println("  autoload -U compinit && compinit")
		fmt.Println("\nThen restart your terminal or run: source ~/.zshrc")

	case "fish":
		dir := filepath.Join(home, ".config", "fish", "completions")
		path := filepath.Join(dir, "flashy.fish")
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		defer f.Close()
		if err := cmd.Root().GenFishCompletion(f, true); err != nil {
			return err
		}
		fmt.Printf("Installed fish completions to %s\n\n", path)
		fmt.Println("Completions will load automatically in new fish sessions.")

	case "powershell":
		fmt.Println("Run the following in PowerShell to load completions:")
		fmt.Println("  flashy completion powershell | Out-String | Invoke-Expression")
		fmt.Println("\nTo persist across sessions, add that line to your $PROFILE.")
	}

	return nil
}

func printCompletionGuide(shell string) {
	detected := shell
	if os.Getenv("SHELL") == "" {
		detected = "unknown"
	}

	fmt.Printf("Tab-completion lets you press TAB to auto-complete flashy commands and arguments.\n\n")
	fmt.Printf("Detected shell: %s\n\n", detected)

	if detected == "unknown" {
		fmt.Println("Could not detect your shell. Specify it manually:")
		fmt.Println("  flashy completion --install bash")
		fmt.Println("  flashy completion --install zsh")
		fmt.Println("  flashy completion --install fish")
		fmt.Println("  flashy completion --install powershell")
		return
	}

	fmt.Printf("To install completions for %s, run:\n", shell)
	fmt.Printf("  flashy completion --install\n\n")
	fmt.Printf("Or for a different shell:\n")
	fmt.Printf("  flashy completion --install [bash|zsh|fish|powershell]\n")
}

func init() {
	completionCmd.Flags().Bool("install", false, "Write completion script to the correct location for your shell")
	rootCmd.AddCommand(completionCmd)
}
