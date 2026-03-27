package main

import (
	"machine"
	"time"
)

const (
	regDecodeMode  = 0x09
	regIntensity   = 0x0A
	regScanLimit   = 0x0B
	regShutdown    = 0x0C
	regDisplayTest = 0x0F
)

// 「A」のドットパターン（ROW1〜ROW8, MSBが左列）
var letterA = [8]byte{
	0x3C, // ROW1: ░░██████░░ 00111100
	0x66, // ROW2: ░██░░░██░ 01100110
	0x66, // ROW3: ░██░░░██░ 01100110
	0x7E, // ROW4: ░████████ 01111110
	0x66, // ROW5: ░██░░░██░ 01100110
	0x66, // ROW6: ░██░░░██░ 01100110
	0x66, // ROW7: ░██░░░██░ 01100110
	0x00, // ROW8: ░░░░░░░░░ 00000000
}

var (
	spi = machine.SPI1
	cs  = machine.GP9
)

func send(reg, data byte) {
	cs.Low()
	spi.Transfer(reg)
	spi.Transfer(data)
	cs.High()
}

func main() {
	spi.Configure(machine.SPIConfig{
		Frequency: 10_000_000,
		Mode:      0,
	})
	cs.Configure(machine.PinConfig{Mode: machine.PinOutput})
	cs.High()
	time.Sleep(100 * time.Millisecond)

	// 初期化
	send(regShutdown, 0x00)
	send(regDisplayTest, 0x00)
	send(regDecodeMode, 0x00)
	send(regScanLimit, 0x07)
	send(regIntensity, 0x08)
	send(regShutdown, 0x01)

	// 「A」を描画（ROWアドレスは 0x01〜0x08）
	for i, pattern := range letterA {
		send(byte(0x01+i), pattern)
	}

	for {
		time.Sleep(time.Second)
	}
}
