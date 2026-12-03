package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"hotgo/internal/logic/mojinginfra/devicemqtt"
	"hotgo/internal/model/mojingconfig"
)

type smokeResult struct {
	Broker    string           `json:"broker"`
	Region    string           `json:"region"`
	DeviceKey string           `json:"device_key"`
	Publish   *checkResult     `json:"publish,omitempty"`
	Duplicate *duplicateResult `json:"duplicate,omitempty"`
	Hold      *holdResult      `json:"hold,omitempty"`
}

type checkResult struct {
	Status    string `json:"status"`
	Topic     string `json:"topic,omitempty"`
	CommandID string `json:"command_id,omitempty"`
	Error     string `json:"error,omitempty"`
}

type duplicateResult struct {
	FirstConnect  checkResult `json:"first_connect"`
	SecondConnect checkResult `json:"second_connect"`
	FirstLost     bool        `json:"first_lost"`
	FirstLostErr  string      `json:"first_lost_error,omitempty"`
	ObservedFor   string      `json:"observed_for"`
}

type holdResult struct {
	Connect     checkResult `json:"connect"`
	Lost        bool        `json:"lost"`
	LostErr     string      `json:"lost_error,omitempty"`
	ObservedFor string      `json:"observed_for"`
}

func main() {
	var regionOverride string
	var brokerOverride string
	var runPublish bool
	var runDuplicate bool
	var timeoutSeconds int
	var holdSeconds int
	flag.StringVar(&regionOverride, "region", "", "override mojing.deviceMqtt.region")
	flag.StringVar(&brokerOverride, "broker", "", "override mojing.deviceMqtt.broker")
	flag.BoolVar(&runPublish, "publish", true, "publish a smoke message to the configured device topic")
	flag.BoolVar(&runDuplicate, "duplicate", false, "open two connections with the same DeviceKey to observe broker duplicate-client behavior")
	flag.IntVar(&timeoutSeconds, "timeout", 12, "overall smoke timeout in seconds")
	flag.IntVar(&holdSeconds, "hold", 0, "hold one connection for N seconds and report whether it is kicked by another client")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSeconds)*time.Second)
	defer cancel()

	config, err := mojingconfig.Load(ctx)
	if err != nil {
		writeAndExit(smokeResult{}, err)
	}
	mqttConfig := config.DeviceMQTT
	if regionOverride != "" {
		mqttConfig.Region = regionOverride
	}
	if brokerOverride != "" {
		mqttConfig.Broker = brokerOverride
	}

	result := smokeResult{
		Broker:    brokerURL(mqttConfig),
		Region:    mqttConfig.Region,
		DeviceKey: mqttConfig.DeviceKey,
	}
	publisher := devicemqtt.NewBaiduPublisher(mqttConfig)

	if runPublish {
		publish := publishSmoke(ctx, publisher, mqttConfig.DeviceKey)
		result.Publish = &publish
		if publish.Status != "ok" {
			writeAndExit(result, fmt.Errorf("publish failed: %s", publish.Error))
		}
	}

	if runDuplicate {
		duplicate := duplicateSmoke(ctx, publisher)
		result.Duplicate = &duplicate
	}
	if holdSeconds > 0 {
		hold := holdSmoke(ctx, publisher, time.Duration(holdSeconds)*time.Second)
		result.Hold = &hold
	}

	writeAndExit(result, nil)
}

func publishSmoke(ctx context.Context, publisher devicemqtt.Publisher, deviceKey string) checkResult {
	commandID := fmt.Sprintf("smoke_%d", time.Now().UnixMilli())
	topic := fmt.Sprintf("$iot/%s/user/command", deviceKey)
	err := publisher.Publish(ctx, devicemqtt.Message{
		Topic: topic,
		QOS:   1,
		Payload: g.Map{
			"cmd":        "smoke_ping",
			"data":       g.Map{"source": "hotgo_device_mqtt_smoke"},
			"timestamp":  time.Now().UnixMilli(),
			"command_id": commandID,
		},
	})
	if err != nil {
		return checkResult{Status: "fail", Topic: topic, CommandID: commandID, Error: err.Error()}
	}
	return checkResult{Status: "ok", Topic: topic, CommandID: commandID}
}

func duplicateSmoke(ctx context.Context, publisher *devicemqtt.BaiduPublisher) duplicateResult {
	lost := make(chan string, 2)
	first, err := publisher.ConnectForSmoke(ctx, func(err error) {
		lost <- errString(err)
	})
	result := duplicateResult{
		FirstConnect: checkResult{Status: "ok"},
		ObservedFor:  "5s",
	}
	if err != nil {
		result.FirstConnect = checkResult{Status: "fail", Error: err.Error()}
		return result
	}
	defer first.Disconnect(250)

	time.Sleep(500 * time.Millisecond)
	second, err := publisher.ConnectForSmoke(ctx, nil)
	if err != nil {
		result.SecondConnect = checkResult{Status: "fail", Error: err.Error()}
	} else {
		result.SecondConnect = checkResult{Status: "ok"}
		defer second.Disconnect(250)
	}

	select {
	case errText := <-lost:
		result.FirstLost = true
		result.FirstLostErr = errText
	case <-time.After(5 * time.Second):
	case <-ctx.Done():
		result.FirstLostErr = ctx.Err().Error()
	}
	return result
}

func holdSmoke(ctx context.Context, publisher *devicemqtt.BaiduPublisher, duration time.Duration) holdResult {
	lost := make(chan string, 1)
	client, err := publisher.ConnectForSmoke(ctx, func(err error) {
		lost <- errString(err)
	})
	result := holdResult{
		Connect:     checkResult{Status: "ok"},
		ObservedFor: duration.String(),
	}
	if err != nil {
		result.Connect = checkResult{Status: "fail", Error: err.Error()}
		return result
	}
	defer client.Disconnect(250)

	select {
	case errText := <-lost:
		result.Lost = true
		result.LostErr = errText
	case <-time.After(duration):
	case <-ctx.Done():
		result.LostErr = ctx.Err().Error()
	}
	return result
}

func brokerURL(config mojingconfig.DeviceMQTTConfig) string {
	scheme := "tcp"
	if config.UseTLS || config.Port == 1884 {
		scheme = "ssl"
	}
	broker := strings.TrimSpace(config.Broker)
	if broker == "" {
		broker = fmt.Sprintf("%s.iot.%s.baidubce.com", config.IoTCoreID, config.Region)
	}
	port := config.Port
	if port == 0 {
		port = 1884
	}
	return fmt.Sprintf("%s://%s:%d", scheme, broker, port)
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func writeAndExit(result smokeResult, err error) {
	if err != nil {
		if result.Publish == nil && result.Duplicate == nil {
			result.Publish = &checkResult{Status: "fail", Error: err.Error()}
		}
		writeJSON(result)
		os.Exit(1)
	}
	writeJSON(result)
}

func writeJSON(result smokeResult) {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal smoke result: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(data))
}
