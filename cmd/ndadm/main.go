package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/akafred/needy/internal/server"
	"github.com/blang/semver"
	"github.com/rhysd/go-github-selfupdate/selfupdate"
	"github.com/spf13/cobra"
)

var (
	port        int
	monitorPort int
	version     = "dev"
)

var rootCmd = &cobra.Command{
	Use:   "ndadm",
	Short: "Needy Admin CLI",
}

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start embedded NATS server",
	Run: func(cmd *cobra.Command, args []string) {
		srv, err := server.NewServer(port, monitorPort)
		if err != nil {
			log.Fatalf("Error creating server: %v", err)
		}

		if err := srv.Start(); err != nil {
			log.Fatalf("Error starting server: %v", err)
		}

		// Wait for shutdown signal
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig

		srv.Stop()
		srv.WaitForShutdown()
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
		fmt.Printf("ndadm version %s\n", version)
	},
}

func main() {
	startCmd.Flags().IntVarP(&port, "port", "p", 4222, "Port to listen on")
	startCmd.Flags().IntVar(&monitorPort, "monitor-port", 8222, "HTTP monitor port (0 to disable)")
	rootCmd.AddCommand(startCmd, updateCmd, versionCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
