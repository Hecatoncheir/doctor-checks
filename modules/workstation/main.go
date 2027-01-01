// Каждая сборка регистрирует ровно одну проверку по ID из Makefile.
package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/Hecatoncheir/doctor/sdk"
)

var id string

type feature struct {
	ru, en string
}

var checks = map[string]feature{
	"gaming.vulkan":  {"Vulkan для игр 32 и 64 бит", "Vulkan for 32-bit and 64-bit games"},
	"dev.toolchains": {"Языки и инструменты сборки", "Languages and build tools"},
	"dev.git-lfs":    {"Git и Git LFS", "Git and Git LFS"},
	"dev.mobile":     {"Android, Flutter и JVM", "Android, Flutter and JVM"},
	"dev.containers": {"Контейнеры и образы", "Containers and images"},
	"dev.caches":     {"Кеши разработки", "Development caches"},
	"gaming.steam":   {"Библиотеки Steam и Proton", "Steam libraries and Proton"},
	"gaming.runtime": {"Игровое окружение и контроллеры", "Game runtimes and controllers"},
	"gaming.shaders": {"Кеши шейдеров", "Shader caches"},
	"ai.compute":     {"Вычисления на GPU", "GPU compute"},
	"ai.ollama":      {"Ollama и локальные серверы", "Ollama and local servers"},
	"ai.models":      {"Модели и кеши", "Models and caches"},
	"ai.duplicates":  {"Дубликаты моделей", "Duplicate model files"},
}

type source struct {
	Present map[string]bool  `json:"present"`
	Values  map[string]int64 `json:"values"`
	Missing []string         `json:"missing"`
}

func main() {
	if _, ok := checks[id]; !ok {
		os.Exit(2)
	}
	sdk.Register(module(id, os.Getenv("DOCTOR_CAPABILITIES") == "workstation-v1"))
}

func module(key string, supported bool) sdk.Check {
	f := checks[key]
	category, _, _ := strings.Cut(key, ".")
	profile := category
	if category == "dev" {
		profile = "development"
	}
	c := sdk.Check{
		ID: key, Name: f.ru, Category: category, Profiles: []string{profile}, Version: "1.0.0", Platforms: []string{"linux"},
		Execution: &sdk.Execution{Cost: "periodic"},
		Translations: sdk.Translations{"en": {
			"name": f.en, "missing": "Unavailable", "unknown": "No data", "present": "Detected", "absent": "Not found", "total": "Total",
			"driver":       "The NVIDIA driver is below the minimum for this CUDA family",
			"compatible":   "The driver meets the CUDA family minimum. Application support may differ.",
			"cuda.unknown": "CUDA family not assessed", "rocm": "ROCm accessible GPUs", "gpu": "NVIDIA GPUs",
			"unmapped":   "No explicit Proton mapping found. Steam may still use the default runtime.",
			"duplicates": "Extra copies with matching contents", "clean": "Eligible for cleanup", "partial": "Incomplete scan", "inactive": "No local Ollama API response",
			"empty": "No matching programs or directories were found", "disabled": "Update Doctor to use this module",
		}},
	}
	if !supported {
		c.Run = func(in sdk.Input) sdk.Result {
			return sdk.Skip(in.Text("disabled", "Для этой проверки обновите Doctor"))
		}
		return c
	}
	fact := key
	switch key {
	case "gaming.vulkan":
		c.Requires = []string{"graphics.vulkan", "gaming.runtime"}
		c.Tools = []sdk.Tool{{Binary: "vulkaninfo", Description: "Проверка устройств Vulkan", Packages: map[string]string{"arch": "vulkan-tools", "fedora": "vulkan-tools", "debian": "vulkan-tools"}}}
		c.Translations["en"]["tool.vulkaninfo"] = "Query Vulkan devices"
		c.Translations["en"]["loader"] = "Missing Vulkan loader"
		c.Run = vulkan
		return c
	case "dev.git-lfs":
		fact = "dev.toolchains"
		c.Tools = []sdk.Tool{
			{Binary: "git", Description: "Система контроля версий"},
			{Binary: "git-lfs", Description: "Поддержка крупных файлов Git", Packages: map[string]string{"arch": "git-lfs", "debian": "git-lfs", "fedora": "git-lfs"}},
		}
		c.Translations["en"]["tool.git"] = "Version control"
		c.Translations["en"]["tool.git-lfs"] = "Large file support for Git"
	case "dev.caches", "gaming.shaders", "ai.models", "ai.duplicates":
		c.Execution.Cost = "heavy"
	case "ai.ollama":
		c.Execution.Network = true
	}
	c.Requires = []string{fact}
	c.Run = func(in sdk.Input) sdk.Result {
		data, err := sdk.Fact[source](in, fact)
		if err != nil || data.Values == nil || data.Present == nil {
			return sdk.Unknown(in.Text("unknown", "Нет данных"))
		}
		return evaluate(in, key, data)
	}
	return c
}

func evaluate(in sdk.Input, key string, data source) sdk.Result {
	if key == "dev.git-lfs" {
		if data.Present["git"] && data.Present["git-lfs"] {
			return sdk.Pass("Git · Git LFS")
		}
		return sdk.Warn(in.Text("missing", "Недоступно") + " · Git LFS")
	}
	values := data.Values
	var yes, no []string
	for k, ok := range data.Present {
		if ok {
			yes = append(yes, k)
		} else {
			no = append(no, k)
		}
	}
	sort.Strings(yes)
	sort.Strings(no)
	r := sdk.Info(fmt.Sprintf("%s · %d", in.Text("present", "Обнаружено"), len(yes)))
	if len(yes) == 0 && len(values) == 0 {
		r.Message = in.Text("empty", "Подходящих программ или каталогов нет")
	}
	if len(yes) > 0 {
		r.Details = append(r.Details, in.Text("present", "Обнаружено")+" · "+strings.Join(yes, ", "))
	}
	if len(no) > 0 {
		r.Details = append(r.Details, in.Text("absent", "Не найдены")+" · "+strings.Join(no, ", "))
	}
	keys := []string{}
	for name := range values {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	for _, name := range keys {
		value := values[name]
		if value < 0 {
			return sdk.Unknown(in.Text("unknown", "Нет данных"))
		}
		if strings.HasSuffix(name, ".bytes") || strings.HasSuffix(name, ".eligible") {
			label := strings.TrimSuffix(name, ".bytes")
			if strings.HasSuffix(name, ".eligible") {
				label = in.Text("clean", "Доступно для очистки") + " · " + strings.TrimSuffix(name, ".eligible")
			}
			r.Details = append(r.Details, label+" · "+volume(value))
			if name != "total.bytes" {
				continue
			}
			r.Metrics = []sdk.Metric{{Key: "total.bytes", Kind: "gauge", Value: float64(value), Unit: "B", Label: in.Text("total", "Всего")}}
			r.Message = in.Text("total", "Всего") + " · " + volume(value)
		} else {
			r.Details = append(r.Details, fmt.Sprintf("%s · %d", name, value))
		}
	}
	if len(data.Missing) > 0 {
		r.Details = append(r.Details, in.Text("missing", "Недоступно")+" · "+strings.Join(data.Missing, ", "))
		r.Status = "UNKNOWN"
		r.Message = in.Text("partial", "Неполные данные")
	}
	specialize(&r, in, key, data)
	return r
}

func specialize(r *sdk.Result, in sdk.Input, key string, d source) {
	v := d.Values
	switch key {
	case "gaming.steam":
		if v["proton.unmapped"] > 0 {
			r.Details = append(r.Details, in.Text("unmapped", "Нет явной привязки Proton. Steam может использовать среду по умолчанию."))
		}
	case "ai.duplicates":
		if len(d.Missing) == 0 {
			r.Message = fmt.Sprintf("%s · %d · %s", in.Text("duplicates", "Лишние копии с одинаковым содержимым"), v["duplicates"], volume(v["duplicate.bytes"]))
		}
	case "ai.ollama":
		if !d.Present["ollama.active"] {
			r.Message = in.Text("inactive", "Локальный API Ollama не отвечает")
		}
	case "dev.caches":
		r.Details = append(r.Details, "doctor clean dev --dry-run")
	case "gaming.shaders":
		r.Details = append(r.Details, "doctor clean shaders --dry-run")
	case "ai.compute":
		compute(r, in, v)
	}
}

func compute(r *sdk.Result, in sdk.Input, v map[string]int64) {
	r.Details = append(r.Details, fmt.Sprintf("%s · %d · %s · %d", in.Text("gpu", "GPU NVIDIA"), v["gpu.count"], in.Text("rocm", "GPU, доступные через ROCm"), v["rocm.gpus"]))
	major, driver := v["cuda.major"], v["nvidia.driver"]
	if major == 0 || driver == 0 {
		return
	}
	minimum := map[int64]int64{11: 450, 12: 525, 13: 580}[major]
	if minimum == 0 {
		r.Status = "UNKNOWN"
		r.Message = in.Text("cuda.unknown", "Совместимость этой версии CUDA не оценивалась")
		return
	}
	if driver < minimum || major == 11 && driver == 450 && v["nvidia.minor"] < 80 {
		r.Status = "WARN"
		r.Message = in.Text("driver", "Драйвер NVIDIA ниже минимального для этого семейства CUDA")
		return
	}
	r.Details = append(r.Details, in.Text("compatible", "Драйвер соответствует минимуму семейства CUDA. Поддержка конкретной программы зависит от её требований."))
}

func volume(value int64) string { return fmt.Sprintf("%.2f MiB", float64(value)/(1<<20)) }

func vulkan(in sdk.Input) sdk.Result {
	devices, err := sdk.Fact[sdk.Vulkan](in, "graphics.vulkan")
	if err != nil || len(devices.Devices) == 0 {
		return sdk.Unknown(in.Text("unknown", "Нет данных"))
	}
	runtime, err := sdk.Fact[source](in, "gaming.runtime")
	if err != nil || runtime.Present == nil {
		return sdk.Unknown(in.Text("unknown", "Нет данных"))
	}
	var missing []string
	for _, bits := range []string{"32", "64"} {
		if !runtime.Present["vulkan."+bits] {
			missing = append(missing, bits)
		}
	}
	if len(missing) > 0 {
		return sdk.Warn(in.Text("loader", "Нет загрузчика Vulkan") + " · " + strings.Join(missing, ", "))
	}
	return sdk.Pass(fmt.Sprintf("Vulkan 32/64 · GPU × %d", len(devices.Devices)))
}
