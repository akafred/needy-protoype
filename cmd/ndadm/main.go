package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/akafred/needy/internal/server"
	"github.com/spf13/cobra"
)

var port int

var rootCmd = &cobra.Command{
	Use:   "ndadm",
	Short: "Needy Admin CLI",
}

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start embedded NATS server",
	Run: func(cmd *cobra.Command, args []string) {
		srv, err := server.NewServer(port)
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

func main() {
	startCmd.Flags().IntVarP(&port, "port", "p", 4222, "Port to listen on")
	rootCmd.AddCommand(startCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
