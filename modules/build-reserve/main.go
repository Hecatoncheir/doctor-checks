// Проверка локального запаса места и памяти перед сборкой крупного проекта.
package main

import (
	"fmt"

	"github.com/Hecatoncheir/doctor/sdk"
)

const (
	gib           = 1 << 30
	diskReserve   = 20 * gib
	memoryReserve = 4 * gib
)

func main() {
	sdk.Register(sdk.Check{
		ID:        "dev.build-reserve",
		Name:      "Резерв для сборки на системном разделе",
		Version:   "0.1.0",
		Platforms: []string{"linux"},
		Requires:  []string{"storage.space", "system.memory"},
		Run:       check,
	})
}

func check(in sdk.Input) sdk.Result {
	disk, err := sdk.Fact[sdk.Capacity](in, "storage.space")
	if err != nil || disk.Total == 0 || disk.Available > disk.Total {
		return sdk.Unknown("Нет достоверных данных о системном разделе")
	}
	mem, err := sdk.Fact[sdk.Capacity](in, "system.memory")
	if err != nil || mem.Total == 0 || mem.Available > mem.Total {
		return sdk.Unknown("Нет достоверных данных о памяти")
	}
	text := fmt.Sprintf("Свободно %.1f ГиБ на диске (нужно %d), доступно %.1f ГиБ памяти (нужно %d)", float64(disk.Available)/gib, diskReserve/gib, float64(mem.Available)/gib, memoryReserve/gib)
	if disk.Available < diskReserve || mem.Available < memoryReserve {
		return sdk.Warn(text)
	}
	return sdk.Pass(text)
}
