package main

import (
	"encoding/json"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"os"
	"time"
)

type Message map[string]interface{}

func main() {
	opts := mqtt.NewClientOptions().
		AddBroker("tcp:172.30.33.2:1883").
		SetClientID("go-ha-consumer").
		SetUsername("myuser").
		SetPassword("Password123").
		SetAutoReconnect(true).
		SetConnectRetry(true)

	opts.OnConnect = func(c mqtt.Client) {
		fmt.Println("Connected to MQTT")

		if token := c.Subscribe("zigbee2mqtt/#", 0, messageHandler); token.Wait() && token.Error() != nil {
			fmt.Println("Subscribe error:", token.Error())
			os.Exit(1)
		}
	}

	client := mqtt.NewClient(opts)

	if token := client.Connect(); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}

	// Keep running
	for {
		time.Sleep(1 * time.Second)
	}
}

func messageHandler(client mqtt.Client, msg mqtt.Message) {
	fmt.Printf("Topic: %s\n", msg.Topic())

	var data Message
	err := json.Unmarshal(msg.Payload(), &data)
	if err != nil {
		fmt.Println("Invalid JSON:", err)
		return
	}

	fmt.Printf("Payload: %+v\n", data)

	handleEvent(msg.Topic(), data)
}

func handleEvent(topic string, data Message) {
	// Exempel: reagera på temperatur
	if temp, ok := data["temperature"]; ok {
		fmt.Println("Temperature update:", temp)
	}
}
