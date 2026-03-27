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
	regDigit0      = 0x01
)

type MAX7219 struct {
	spi machine.SPI
	cs  machine.Pin
}

func NewMAX7219(spi machine.SPI, cs machine.Pin) MAX7219 {
	cs.Configure(machine.PinConfig{Mode: machine.PinOutput})
	cs.High()
	return MAX7219{spi: spi, cs: cs}
}

func (d MAX7219) writeCommand(register, data byte) {
	d.cs.Low()
	d.spi.Transfer(register)
	d.spi.Transfer(data)
	d.cs.High()
}

func (d MAX7219) configure() {
	d.writeCommand(regShutdown, 0x01)
	d.writeCommand(regDisplayTest, 0x00)
	d.writeCommand(regDecodeMode, 0x00)
	d.writeCommand(regScanLimit, 0x07)
	d.writeCommand(regIntensity, 0x08)
}

// 「A」のビットパターン（8行分）
// 各要素が1行に対応し、ビットがLEDのオン/オフを表す
var letterA = [8]byte{
	0b00011000, // 行0:   **
	0b00111100, // 行1:  ****
	0b01100110, // 行2: **  **
	0b01100110, // 行3: **  **
	0b01111110, // 行4: ******
	0b01100110, // 行5: **  **
	0b01100110, // 行6: **  **
	0b00000000, // 行7: （空白）
}

func main() {
	// SPI1を初期化する
	machine.SPI1.Configure(machine.SPIConfig{
		Frequency: 1_000_000,
		SCK:       machine.GPIO10,
		SDO:       machine.GPIO11,
		SDI:       machine.GPIO12,
		Mode:      0,
	})

	// MAX7219を生成・初期化する
	display := NewMAX7219(*machine.SPI1, machine.GPIO9)
	display.configure()

	// 「A」を1行ずつ書き込む
	for i, pattern := range letterA {
		display.writeCommand(byte(regDigit0+i), pattern)
	}

	for {
		time.Sleep(time.Hour)
	}
}
