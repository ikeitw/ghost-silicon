// deployments/windows/service/service.go
//go:build windows

// Package main implements ghost-silicon as a Windows Service.
// Build with: GOOS=windows go build -o ghost-silicon-svc.exe
// Install with: .\install.ps1
package main

import (
	"fmt"
	"log"
	"os"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/debug"
	"golang.org/x/sys/windows/svc/eventlog"
)

const serviceName = "GhostSilicon"

func main() {
	isService, err := svc.IsWindowsService()
	if err != nil {
		log.Fatalf("service: IsWindowsService: %v", err)
	}

	if !isService {
		// Running from a terminal — use debug runner.
		if err := debug.Run(serviceName, &ghostSiliconService{}); err != nil {
			fmt.Fprintf(os.Stderr, "service debug run: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Running as a real Windows Service.
	if err := svc.Run(serviceName, &ghostSiliconService{}); err != nil {
		elog, _ := eventlog.Open(serviceName)
		if elog != nil {
			elog.Error(1, fmt.Sprintf("service run failed: %v", err))
			elog.Close()
		}
		os.Exit(1)
	}
}

// ghostSiliconService implements svc.Handler.
type ghostSiliconService struct{}

func (s *ghostSiliconService) Execute(args []string, r <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	const cmdsAccepted = svc.AcceptStop | svc.AcceptShutdown

	changes <- svc.Status{State: svc.StartPending}

	// Signal that the service is running.
	changes <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}

	// This wrapper handles service control only. It does not launch the browser.
loop:
	for c := range r {
		switch c.Cmd {
		case svc.Interrogate:
			changes <- c.CurrentStatus
		case svc.Stop, svc.Shutdown:
			changes <- svc.Status{State: svc.StopPending}
			break loop
		}
	}

	changes <- svc.Status{State: svc.Stopped}
	return false, 0
}
