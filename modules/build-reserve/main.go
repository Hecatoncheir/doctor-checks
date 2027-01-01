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
		Version:   "0.2.0",
		Platforms: []string{"linux", "windows", "darwin"},
		Category:  "dev", Profiles: []string{"development"},
		Translations: sdk.Translations{"en": {"name": "Build capacity", "disk": "Disk capacity unavailable", "memory": "Memory capacity unavailable", "summary": "Free {0} GiB on disk (need {1}), {2} GiB available memory (need {3})"}},
		Requires:     []string{"storage.space", "system.memory"},
		Run:          check,
	})
}

func check(in sdk.Input) sdk.Result {
	disk, err := sdk.Fact[sdk.Capacity](in, "storage.space")
	if err != nil || disk.Total == 0 || disk.Available > disk.Total {
		return sdk.Unknown(in.Text("disk", "Нет достоверных данных о системном разделе"))
	}
	mem, err := sdk.Fact[sdk.Capacity](in, "system.memory")
	if err != nil || mem.Total == 0 || mem.Available > mem.Total {
		return sdk.Unknown(in.Text("memory", "Нет достоверных данных о памяти"))
	}
	text := in.Text("summary", "Свободно {0} ГиБ на диске (нужно {1}), доступно {2} ГиБ памяти (нужно {3})", fmt.Sprintf("%.1f", float64(disk.Available)/gib), fmt.Sprint(diskReserve/gib), fmt.Sprintf("%.1f", float64(mem.Available)/gib), fmt.Sprint(memoryReserve/gib))
	if disk.Available < diskReserve || mem.Available < memoryReserve {
		return sdk.Warn(text)
	}
	return sdk.Pass(text)
}
