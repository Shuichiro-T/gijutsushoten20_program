package main

import (
	"machine"
	"time"
)

func main() {
	led := machine.GPIO15
	led.Configure(machine.PinConfig{Mode: machine.PinOutput})

	for {
		led.High()
		time.Sleep(100 * time.Millisecond) // 点灯は短く
		led.Low()
		time.Sleep(5 * time.Second) // 消灯中は長く待機
	}
}
