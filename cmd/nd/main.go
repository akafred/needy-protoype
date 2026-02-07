package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/akafred/needy/pkg/client"
	"github.com/akafred/needy/pkg/config"
	"github.com/akafred/needy/pkg/messages"
	"github.com/akafred/needy/pkg/payload"
	"github.com/blang/semver"
	"github.com/rhysd/go-github-selfupdate/selfupdate"
	"github.com/spf13/cobra"
)

var (
	agentName    string
	natsURL      string
	tempDir      string
	payloadPath  string
	cleanupHours int
	cleanupDry   bool
	version      = "dev"
)

var rootCmd = &cobra.Command{
	Use:   "nd",
	Short: "Needy Agent CLI",
	Run: func(cmd *cobra.Command, args []string) {
		// When run with no subcommand, check if initialized
		cfg, err := config.Load()
		if err != nil {
			// Not initialized - show onboarding
			showOnboarding()
			return
		}
		// Already initialized - show status (useful for AI agents)
		fmt.Printf("Agent: %s\nNATS: %s\nPayloads: %s\nVersion: %s\n", cfg.AgentName, cfg.NatsURL, cfg.GetTempDir(), version)
		fmt.Println("\nRun 'nd --help' for commands")
	},
}

func showOnboarding() {
	onboarding := `Needy: AI Agent Coordination CLI

Not initialized. Run: nd init --name <agent-name>

Quick start:
  nd init --name my-agent     # Create config
  ndadm start                 # Start server (separate terminal)
  nd watch                    # Listen for messages

Core commands:
  nd need offers "task"             # Request help
  nd respond <id> offer "I can"     # Offer to help
  nd need job <agent> <id> "go"     # Assign work
  nd respond <id> done "result"     # Complete work

Help: nd --help | nd <cmd> --help | nd onboard
`
	fmt.Print(onboarding)
}

var onboardCmd = &cobra.Command{
	Use:   "onboard",
	Short: "Show the onboarding guide",
	Run: func(cmd *cobra.Command, args []string) {
		showOnboarding()
	},
}

// initCmd
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize agent configuration",
	Run: func(cmd *cobra.Command, args []string) {
		if agentName == "" {
			log.Fatal("Agent name is required")
		}
		cfg := config.Config{
			AgentName: agentName,
			NatsURL:   natsURL,
			TempDir:   tempDir,
			Path:      ".needyconfig",
		}
		if err := cfg.Save(); err != nil {
			log.Fatalf("Failed to save config: %v", err)
		}
		fmt.Printf("Initialized agent %s\n", agentName)
	},
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show status",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			log.Fatal("Not initialized (run 'nd init' first)")
		}
		fmt.Printf("Agent: %s\nNATS: %s\nPayloads: %s\nVersion: %s\n", cfg.AgentName, cfg.NatsURL, cfg.GetTempDir(), version)
	},
}

var needCmd = &cobra.Command{
	Use:   "need",
	Short: "Express a need",
}

var needOffersCmd = &cobra.Command{
	Use:   "offers [content]",
	Short: "Request offers for a need",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		publishNeed(messages.IntentOffers, args[0], "", "")
	},
}

var needJobCmd = &cobra.Command{
	Use:   "job [agent] [correlation_id] [content]",
	Short: "Assign a job to an agent",
	Args:  cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		publishNeed(messages.IntentJob, args[2], args[1], args[0])
	},
}

func storePayloadIfNeeded(cfg *config.Config) string {
	if payloadPath == "" {
		return ""
	}
	pref, err := payload.Store(payloadPath, cfg.GetTempDir())
	if err != nil {
		log.Fatal(err)
	}
	return pref
}

func publishNeed(intent string, content string, corrID string, to string) {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	if err := messages.ValidateTypeIntent(messages.TypeNeed, intent); err != nil {
		log.Fatal(err)
	}

	cli, err := client.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer cli.Close()

	pref := storePayloadIfNeeded(cfg)

	msg := messages.New(cfg.AgentName, messages.TypeNeed, intent, content, corrID)
	msg.Payload = pref
	if to != "" {
		msg.To = to
	}

	if err := cli.Publish(msg); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Published need: %s\nCorrelation ID: %s\n", msg.ID, msg.CorrID)
	if pref != "" {
		fmt.Printf("Payload: %s\n", pref)
	}
}

var respondCmd = &cobra.Command{
	Use:   "respond [correlation_id] [intent] [content]",
	Short: "Respond to a need",
	Args:  cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		publishResponse(args[0], args[1], args[2])
	},
}

func publishResponse(corrID string, intent string, content string) {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	if err := messages.ValidateTypeIntent(messages.TypeResponse, intent); err != nil {
		log.Fatal(err)
	}

	cli, err := client.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer cli.Close()

	pref := storePayloadIfNeeded(cfg)

	msg := messages.New(cfg.AgentName, messages.TypeResponse, intent, content, corrID)
	msg.Payload = pref

	if err := cli.Publish(msg); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Published response: %s\nPayload: %s\n", msg.ID, pref)
}

var watchTimeout int

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Watch for messages",
	Long:  "Watch for messages. Default timeout is 5 minutes. Use --timeout 0 for indefinite.",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			log.Fatal(err)
		}

		cli, err := client.New(cfg)
		if err != nil {
			log.Fatal(err)
		}
		defer cli.Close()

		var ctx context.Context
		var cancel context.CancelFunc
		if watchTimeout == 0 {
			ctx, cancel = context.WithCancel(context.Background())
			fmt.Printf("Watching %s as %s (indefinite, Ctrl+C to stop)...\n", client.Subject, cfg.AgentName)
		} else {
			ctx, cancel = context.WithTimeout(context.Background(), time.Duration(watchTimeout)*time.Second)
			fmt.Printf("Watching %s as %s for %ds...\n", client.Subject, cfg.AgentName, watchTimeout)
		}
		defer cancel()

		ch, err := cli.Watch(ctx)
		if err != nil {
			log.Fatal(err)
		}

		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

		go func() {
			<-sig
			cancel()
		}()

		for msg := range ch {
			prefix := "need"
			if msg.Type == messages.TypeResponse {
				prefix = "response"
			}
			payloadInfo := ""
			if msg.Payload != "" {
				payloadInfo = fmt.Sprintf(" (payload: %s)", msg.Payload)
			}
			fmt.Printf("[%s:%s] %s%s\n", prefix, msg.Intent, msg.Content, payloadInfo)
		}
	},
}

var fetchCmd = &cobra.Command{
	Use:   "fetch [payload_ref]",
	Short: "Fetch a payload",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			log.Fatal(err)
		}

		path, err := payload.Fetch(args[0], cfg.GetTempDir())
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println(path)
	},
}

var cleanupCmd = &cobra.Command{
	Use:   "cleanup",
	Short: "Clean up old payloads",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			log.Fatal(err)
		}

		maxAge := time.Duration(cleanupHours) * time.Hour
		removed, err := payload.Cleanup(cfg.GetTempDir(), maxAge, cleanupDry)
		if err != nil {
			log.Fatal(err)
		}

		if cleanupDry {
			fmt.Printf("Would remove %d payload(s)\n", len(removed))
		} else {
			fmt.Printf("Removed %d payload(s)\n", len(removed))
		}
		for _, name := range removed {
			fmt.Println(name)
		}
	},
}

var updateCmd = &cobra.Command{
	Use:   "self-update",
	Short: "Update to latest version",
	Run: func(cmd *cobra.Command, args []string) {
		latest, found, err := selfupdate.DetectLatest("akafred/needy")
		if err != nil {
			log.Println("Binary update failed:", err)
			return
		}

		v, err := semver.Parse(version)
		if err != nil {
			log.Printf("Current version '%s' is not valid semver. Skipping check.\n", version)
		} else {
			if !found || latest.Version.LTE(v) {
				log.Println("Current binary is the latest version", version)
				return
			}
		}

		exe, err := os.Executable()
		if err != nil {
			log.Fatal("Could not locate executable path")
		}

		if err := selfupdate.UpdateTo(latest.AssetURL, exe); err != nil {
			log.Println("Binary update failed:", err)
			return
		}
		log.Println("Successfully updated to version", latest.Version)
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("nd version %s\n", version)
	},
}

func main() {
	initCmd.Flags().StringVar(&agentName, "name", "", "Agent name")
	initCmd.Flags().StringVar(&natsURL, "nats-url", "nats://localhost:4222", "NATS URL")
	initCmd.Flags().StringVar(&tempDir, "temp-dir", "payloads", "Temp directory")

	needOffersCmd.Flags().StringVar(&payloadPath, "payload", "", "Payload file")
	needJobCmd.Flags().StringVar(&payloadPath, "payload", "", "Payload file")
	respondCmd.Flags().StringVar(&payloadPath, "payload", "", "Payload file")
	watchCmd.Flags().IntVar(&watchTimeout, "timeout", 300, "Timeout in seconds (default 5m, 0 = indefinite)")
	cleanupCmd.Flags().IntVar(&cleanupHours, "hours", 24, "Remove payloads older than this many hours")
	cleanupCmd.Flags().BoolVar(&cleanupDry, "dry-run", false, "Show what would be removed without deleting")

	needCmd.AddCommand(needOffersCmd, needJobCmd)
	rootCmd.AddCommand(initCmd, statusCmd, needCmd, respondCmd, watchCmd, fetchCmd, cleanupCmd, updateCmd, versionCmd, onboardCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
