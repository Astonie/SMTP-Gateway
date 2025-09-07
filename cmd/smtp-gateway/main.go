package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"smtp-gateway/internal/config"
	"smtp-gateway/internal/gui"
	"smtp-gateway/internal/logging"
	"smtp-gateway/internal/server"
)

func main() {
	// Parse command line flags
	configFile := flag.String("config", "", "Path to configuration file")
	guiPort := flag.Int("gui-port", 8080, "Port for web GUI (0 to disable)")
	flag.Parse()

	// Load configuration
	cfg, err := config.LoadFromFile(*configFile)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Create logger
	logger, err := logging.NewLogger(&cfg.Logging)
	if err != nil {
		log.Fatalf("Failed to create logger: %v", err)
	}

	// Create and start SMTP server
	smtpServer, err := server.NewServer(cfg)
	if err != nil {
		log.Fatalf("Failed to create SMTP server: %v", err)
	}

	// Create and start GUI server if enabled
	var guiServer *gui.GUIServer
	if *guiPort > 0 {
		guiServer = gui.NewGUIServer(cfg, logger, *guiPort)
		// Set enterprise modules for statistics
		guiServer.SetEnterpriseModules(smtpServer.GetMessageQueue(), smtpServer.GetRateLimiter())
		if err := guiServer.Start(); err != nil {
			log.Printf("Failed to start GUI server: %v", err)
		} else {
			log.Printf("GUI available at http://localhost:%d", *guiPort)
		}
	}

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	var wg sync.WaitGroup

	go func() {
		<-sigChan
		log.Println("Shutting down servers...")

		// Stop SMTP server
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := smtpServer.Stop(); err != nil {
				log.Printf("Error stopping SMTP server: %v", err)
			}
		}()

		// Stop GUI server
		if guiServer != nil {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := guiServer.Stop(); err != nil {
					log.Printf("Error stopping GUI server: %v", err)
				}
			}()
		}

		wg.Wait()
		os.Exit(0)
	}()

	log.Printf("Starting SMTP Gateway on %s", cfg.GetServerAddr())
	if err := smtpServer.Start(); err != nil {
		log.Fatalf("SMTP server failed: %v", err)
	}
}
