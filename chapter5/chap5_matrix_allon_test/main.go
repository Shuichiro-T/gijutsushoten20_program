package main

import (
	"machine"
	"time"
)

// MAX7219 レジスタアドレス（データシート Table 2）
const (
	regDecodeMode  = 0x09 // デコードモード
	regIntensity   = 0x0A // 輝度（0x00〜0x0F）
	regScanLimit   = 0x0B // スキャン行数
	regShutdown    = 0x0C // シャットダウン制御
	regDisplayTest = 0x0F // 全点灯テストモード
)

var (
	spi = machine.SPI1 // SCK=GP10, SDO=GP11（デフォルト）
	cs  = machine.GP9  // LOAD/CS ピン（任意のGPIO）
)

// send は MAX7219 に 16bit（レジスタ + データ）を送信する
func send(reg, data byte) {
	cs.Low()           // CSをLowにしてフレーム開始
	spi.Transfer(reg)  // 上位8bit: レジスタアドレス
	spi.Transfer(data) // 下位8bit: データ
	cs.High()          // CSをHighに戻してラッチ（LOAD）
}

func main() {
	// SPI1 初期化
	spi.Configure(machine.SPIConfig{
		Frequency: 10_000_000, // MAX7219 最大クロック 10MHz
		Mode:      0,          // CPOL=0, CPHA=0
	})

	// CS ピン初期化
	cs.Configure(machine.PinConfig{Mode: machine.PinOutput})
	cs.High()

	time.Sleep(100 * time.Millisecond)

	// ── MAX7219 初期化シーケンス ──────────────────
	send(regShutdown, 0x00)    // シャットダウン（設定中は安全のため停止）
	send(regDisplayTest, 0x00) // テストモード OFF（念のためリセット）
	send(regDecodeMode, 0x00)  // デコードなし（ドットマトリクス用）
	send(regScanLimit, 0x07)   // 全8行スキャン（ROW0〜ROW7）
	send(regIntensity, 0x08)   // 輝度: 中程度（0x00=最暗〜0x0F=最輝）
	send(regShutdown, 0x01)    // 通常動作開始

	// ── 全点灯テスト ──────────────────────────────
	// Display Test モード（0x0F=0x01）は他の設定を無視して全LEDを強制点灯する
	send(regDisplayTest, 0x01) // 全点灯!

	for {
		time.Sleep(time.Second)
	}
}
