package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/akafred/needy/pkg/client"
	"github.com/akafred/needy/pkg/config"
	"github.com/akafred/needy/pkg/messages"
	"github.com/akafred/needy/pkg/payload"
	"github.com/spf13/cobra"
)

var (
	agentName   string
	natsURL     string
	tempDir     string
	payloadPath string
	destPath    string
)

var rootCmd = &cobra.Command{
	Use:   "nd",
	Short: "Needy Agent CLI",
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

// statusCmd
var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show status",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			log.Fatal("Not initialized (run 'nd init' first)")
		}
		fmt.Printf("Agent: %s\nNATS: %s\nPayloads: %s\n", cfg.AgentName, cfg.NatsURL, cfg.GetTempDir())
	},
}

// needCmd group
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

func publishNeed(intent string, content string, corrID string, to string) {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	cli, err := client.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer cli.Close()

	var pref string
	if payloadPath != "" {
		p, err := payload.Store(payloadPath, cfg.GetTempDir())
		if err != nil {
			log.Fatal(err)
		}
		pref = p
	}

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

// respondCmd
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

	cli, err := client.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer cli.Close()

	var pref string
	if payloadPath != "" {
		p, err := payload.Store(payloadPath, cfg.GetTempDir())
		if err != nil {
			log.Fatal(err)
		}
		pref = p
	}

	msg := messages.New(cfg.AgentName, messages.TypeResponse, intent, content, corrID)
	msg.Payload = pref

	if err := cli.Publish(msg); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Published response: %s\nPayload: %s\n", msg.ID, pref)
}

// watchCmd
var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Watch for messages",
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

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		ch, err := cli.Watch(ctx)
		if err != nil {
			log.Fatal(err)
		}

		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

		fmt.Printf("Watching %s as %s...\n", client.Subject, cfg.AgentName)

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
			
			// Format: [type:intent] content (payload: ref)
			fmt.Printf("[%s:%s] %s%s\n", prefix, msg.Intent, msg.Content, payloadInfo)
		}
	},
}

// fetchCmd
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

// cleanupCmd
var cleanupCmd = &cobra.Command{
    Use: "cleanup",
    Short: "Clean up old payloads",
    Run: func(cmd *cobra.Command, args []string) {
        fmt.Println("Not implemented yet")
    },
}

func main() {
	initCmd.Flags().StringVar(&agentName, "name", "", "Agent name")
	initCmd.Flags().StringVar(&natsURL, "nats-url", "nats://localhost:4222", "NATS URL")
	initCmd.Flags().StringVar(&tempDir, "temp-dir", "payloads", "Temp directory")

	needOffersCmd.Flags().StringVar(&payloadPath, "payload", "", "Payload file")
	needJobCmd.Flags().StringVar(&payloadPath, "payload", "", "Payload file")
	respondCmd.Flags().StringVar(&payloadPath, "payload", "", "Payload file")

	needCmd.AddCommand(needOffersCmd, needJobCmd)
	rootCmd.AddCommand(initCmd, statusCmd, needCmd, respondCmd, watchCmd, fetchCmd, cleanupCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
