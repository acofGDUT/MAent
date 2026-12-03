package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	var stateDir string
	var factorySecretFile string
	var listenAddress string
	var backendBaseURL string
	var mqttOnline bool
	var mqttControl bool
	var mqttHoldSeconds int
	var mqttTimeoutSeconds int
	var mqttFailCommandID string
	var mqttDelayCommandID string
	var mqttDelaySeconds int
	var licenseActivate bool
	flag.StringVar(&stateDir, "state-dir", "", "directory containing one simulated device's persistent state")
	flag.StringVar(&factorySecretFile, "factory-secret-file", "", "path to the factory registration secret file")
	flag.StringVar(&listenAddress, "listen", "", "optional simulator TCP listen address, for example 127.0.0.1:9999")
	flag.StringVar(&backendBaseURL, "backend-base-url", "", "optional HotGo API base URL used to register after local provisioning")
	flag.BoolVar(&mqttOnline, "mqtt-online", false, "connect with the protected backend identity and publish an online status")
	flag.BoolVar(&mqttControl, "mqtt-control", false, "subscribe for device commands, publish responses, and send a status heartbeat every five minutes")
	flag.IntVar(&mqttHoldSeconds, "mqtt-hold-seconds", 0, "keep the MQTT connection alive after publishing status; zero disconnects immediately")
	flag.IntVar(&mqttTimeoutSeconds, "mqtt-timeout-seconds", 10, "MQTT connect, subscribe and publish timeout")
	flag.StringVar(&mqttFailCommandID, "mqtt-fail-command-id", "", "test-only command ID that returns a failed response containing a bogus current value")
	flag.StringVar(&mqttDelayCommandID, "mqtt-delay-command-id", "", "test-only command ID whose response is delayed")
	flag.IntVar(&mqttDelaySeconds, "mqtt-delay-seconds", 0, "test-only response delay for -mqtt-delay-command-id")
	flag.BoolVar(&licenseActivate, "license-activate", false, "activate the real device License, save its credential and activate the HotGo device")
	flag.Parse()
	mqttFailureCommandID = mqttFailCommandID
	mqttDelayedCommandID = mqttDelayCommandID
	mqttDelayedResponseDelay = time.Duration(mqttDelaySeconds) * time.Second

	if stateDir == "" || factorySecretFile == "" {
		fmt.Fprintln(os.Stderr, "both -state-dir and -factory-secret-file are required")
		os.Exit(2)
	}
	if mqttOnline && mqttControl {
		fmt.Fprintln(os.Stderr, "-mqtt-online and -mqtt-control are mutually exclusive")
		os.Exit(2)
	}
	if mqttOnline && backendBaseURL != "" {
		fmt.Fprintln(os.Stderr, "-mqtt-online cannot be combined with -backend-base-url")
		os.Exit(2)
	}
	if (mqttOnline || mqttControl) && licenseActivate {
		fmt.Fprintln(os.Stderr, "MQTT modes cannot be combined with -license-activate")
		os.Exit(2)
	}
	if licenseActivate && backendBaseURL == "" {
		fmt.Fprintln(os.Stderr, "-license-activate requires -backend-base-url")
		os.Exit(2)
	}

	status, err := ensureFactoryState(stateDir, factorySecretFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "factory stage failed: %v\n", err)
		os.Exit(1)
	}
	if licenseActivate {
		activationStatus, err := activateLicenseAndDevice(stateDir, backendBaseURL, nil)
		if err != nil {
			fmt.Fprintf(os.Stderr, "License activation stage failed: %v\n", err)
			os.Exit(1)
		}
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(activationStatus); err != nil {
			fmt.Fprintf(os.Stderr, "encode License activation status: %v\n", err)
			os.Exit(1)
		}
		return
	}
	if backendBaseURL != "" && !mqttControl {
		registrationStatus, err := registerSimulatedDevice(stateDir, factorySecretFile, backendBaseURL, nil)
		if err != nil {
			fmt.Fprintf(os.Stderr, "device registration failed: %v\n", err)
			os.Exit(1)
		}
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(registrationStatus); err != nil {
			fmt.Fprintf(os.Stderr, "encode registration status: %v\n", err)
			os.Exit(1)
		}
		return
	}
	if mqttOnline || mqttControl {
		var mqttStatus mqttOnlineStatus
		var disconnect func()
		if mqttControl {
			mqttStatus, disconnect, err = startMQTTControlWithBackend(stateDir, backendBaseURL, time.Duration(mqttTimeoutSeconds)*time.Second)
		} else {
			mqttStatus, disconnect, err = startMQTTOnline(stateDir, time.Duration(mqttTimeoutSeconds)*time.Second)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "MQTT stage failed: %v\n", err)
			os.Exit(1)
		}
		defer disconnect()
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(mqttStatus); err != nil {
			fmt.Fprintf(os.Stderr, "encode MQTT online status: %v\n", err)
			os.Exit(1)
		}
		if mqttHoldSeconds > 0 {
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			timer := time.NewTimer(time.Duration(mqttHoldSeconds) * time.Second)
			defer timer.Stop()
			select {
			case <-ctx.Done():
			case <-timer.C:
			}
		}
		return
	}

	var listener net.Listener
	if listenAddress != "" {
		listener, err = net.Listen("tcp", listenAddress)
		if err != nil {
			fmt.Fprintf(os.Stderr, "start local provisioning TCP server: %v\n", err)
			os.Exit(1)
		}
		defer listener.Close()
		status.SimulatorTCPListen = listener.Addr().String()
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(status); err != nil {
		fmt.Fprintf(os.Stderr, "encode factory status: %v\n", err)
		os.Exit(1)
	}

	if listener != nil {
		server := newLocalProvisioningServer(stateDir)
		if err := server.serve(listener); err != nil {
			fmt.Fprintf(os.Stderr, "local provisioning TCP server stopped: %v\n", err)
			os.Exit(1)
		}
	}
}
