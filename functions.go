package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/distatus/battery"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

func getConfigPath() string {
	exePath, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exePath)
		configPath := filepath.Join(exeDir, "config.json")
		if _, err := os.Stat(configPath); err == nil {
			return configPath
		}
	} // copilot cooked this two functions, I have to admit it
	if cwd, err := os.Getwd(); err == nil {
		configPath := filepath.Join(cwd, "config.json")
		if _, err := os.Stat(configPath); err == nil {
			return configPath
		}
	}
	if runtime.GOOS == "windows" {
		appdata := os.Getenv("APPDATA")
		if appdata != "" {
			configPath := filepath.Join(appdata, "fullfetch", "config.json") //Gets config folder for different OS
			if _, err := os.Stat(configPath); err == nil {
				return configPath
			}
		}
	}
	if runtime.GOOS == "linux" {
		usr, err := user.Current()
		if err == nil {
			configPath := filepath.Join(usr.HomeDir, ".config", "fullfetch", "config.json")
			if _, err := os.Stat(configPath); err == nil {
				return configPath
			}
		}
	}
	// Not found anywhere
	return ""
}

func showTitle(color string, reset string) string {
	current, _ := user.Current()
	hostname, _ := os.Hostname()
	title := fmt.Sprintf("%s%s%s@%s%s%s", color, current.Username, reset, color, hostname, reset)
	clean := current.Username + "@" + hostname
	return title + "\n" + strings.Repeat("-", len(clean))
}

func displayArt() string {

	type Config struct {
		Art  string              `json:"art"` //da modfificare
		Arts map[string][]string `json:"arts"`
	}

	scheme := `{

    "art" : "default",

    "arts": {
        "default": [
                "               @%%%%%%@@%                                                       ",
                "           %@@@@#**###%%@@@@%                                                   ",
                "         #@%#***#######%%%%%@@                                                  ",
                "         #@*#%%%%@@@@@@@@@@%%@                                                  ",
                "         #@#%%=-:-======+*@%%@  @@@@@@@@@@@@@@@@@@@@@@#  %@@@@                  ",
                "         #@#%%=:.:======+*@%%@  @-.....:@:.=@@..+#..#%   %=..%                  ",
                "         #@#%%@@@@@@@@@@@@@%%@  @-.-@@@@@:.=@@..+#..#%   %=..%                  ",
                "         #@#%%=:.:======+*@%%@  @-....-@@:.=@@..+#..#%   %=..%                  ",
                "         #@#%%=:.:======+*@%%@  @-.:###@@:.=@@..+#..#@@@@@=..%@@@@@             ",
                "         #@#%%=:.:======+*@%%@  @-.-@%%@@*:....=##.......%=.......@             ",
                "         #@#%@@@@@@@@@@@@@@%%@  @@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@%%%#        ",
                "         #@#%%=:.:======+*@%%@  @-.....=#.....:%......=@%....=%#..@*.-%         ",
                "         #@#%%=:.:======+*@%%@  @-.=@@@@*..@@@@@@@-.+@@%.:%@=.=#..@*.-%         ",
                "         #@#%%++=+******##@%%@  @-....*@*....:@@%@-.+@%%.:%@@@@#.....-%         ",
                "         #@#%%@@@@@@@@@@@@@%%@  @-.=%%%@*..%%%@%%@-.+@%%.:%@+:+#..%+.-%         ",
                "         #@#%%=::-======+*@%%@  @-.=@##%*.....:%%@-.+@%%+....-*#..@*.-%         ",
                "         #@#%%+=-=+++++++*@%%@  @@@@%**#@@@@@@@@%@@@@%##@@@@@@@@@@@@@@%         ",
                "         #@#%@%%@@@@@@@@@@@%%@                                                  ",
                "         #@@%#*#%%%%%%%%%%%%@@                                                  ",
                "           %@@@@@@@@@@@@@@@@%                                                   "
                                
        ],
		"defaultv2": [
                "               @%%%%%%@@%                  %s",
                "           %@@@@#**###%%@@@@%              %s",
                "         #@%#***#######%%%%%@@             %s",
                "         #@*#%%%%@@@@@@@@@@%%@             %s",
                "         #@#%%=-:-======+*@%%@             %s",
                "         #@#%%=:.:======+*@%%@             %s",
                "         #@#%%@@@@@@@@@@@@@%%@             %s",
                "         #@#%%=:.:======+*@%%@             %s",
                "         #@#%%=:.:======+*@%%@             %s",
                "         #@#%%=:.:======+*@%%@             %s",
                "         #@#%@@@@@@@@@@@@@@%%@             %s",
                "         #@#%%=:.:======+*@%%@             %s",
                "         #@#%%=:.:======+*@%%@             %s",
                "         #@#%%++=+******##@%%@             %s",
                "         #@#%%@@@@@@@@@@@@@%%@             %s",
                "         #@#%%=::-======+*@%%@             %s",
                "         #@#%%+=-=+++++++*@%%@             %s",
                "         #@#%@%%@@@@@@@@@@@%%@             %s",
                "         #@@%#*#%%%%%%%%%%%%@@             %s",
                "           %@@@@@@@@@@@@@@@@%              %s"
        ],
        "biglogo": [
        " FFFFFFFFFFFFFFFFFFFFFF                  lllllll lllllll    ffffffffffffffff                           tttt                             hhhhhhh",             
        " F::::::::::::::::::::F                  l:::::l l:::::l   f::::::::::::::::f                       ttt:::t                             h:::::h",             
        " F::::::::::::::::::::F                  l:::::l l:::::l  f::::::::::::::::::f                      t:::::t                             h:::::h ",            
        " FF::::::FFFFFFFFF::::F                  l:::::l l:::::l  f::::::fffffff:::::f                      t:::::t                             h:::::h ",            
        " F:::::F       FFFFFFuuuuuu    uuuuuu   l::::l  l::::l  f:::::f       ffffffeeeeeeeeeeee    ttttttt:::::ttttttt        cccccccccccccccch::::h hhhhh ",      
        " F:::::F             u::::u    u::::u   l::::l  l::::l  f:::::f           ee::::::::::::ee  t:::::::::::::::::t      cc:::::::::::::::ch::::hh:::::hhh" ,   
        " F::::::FFFFFFFFFF   u::::u    u::::u   l::::l  l::::l f:::::::ffffff    e::::::eeeee:::::eet:::::::::::::::::t     c:::::::::::::::::ch::::::::::::::hh " ,
        " F:::::::::::::::F   u::::u    u::::u   l::::l  l::::l f::::::::::::f   e::::::e     e:::::etttttt:::::::tttttt    c:::::::cccccc:::::ch:::::::hhh::::::h ",
        " F:::::::::::::::F   u::::u    u::::u   l::::l  l::::l f::::::::::::f   e:::::::eeeee::::::e      t:::::t          c::::::c     ccccccch::::::h   h::::::h",
        " F::::::FFFFFFFFFF   u::::u    u::::u   l::::l  l::::l f:::::::ffffff   e:::::::::::::::::e       t:::::t          c:::::c             h:::::h     h:::::h",
        " F:::::F             u::::u    u::::u   l::::l  l::::l  f:::::f         e::::::eeeeeeeeeee        t:::::t          c:::::c             h:::::h     h:::::h",
        " F:::::F             u:::::uuuu:::::u   l::::l  l::::l  f:::::f         e:::::::e                 t:::::t    ttttttc::::::c     ccccccch:::::h     h:::::h",
        " FF:::::::FF           u:::::::::::::::uul::::::ll::::::lf:::::::f        e::::::::e                t::::::tttt:::::tc:::::::cccccc:::::ch:::::h     h:::::h",
        " F::::::::FF            u:::::::::::::::ul::::::ll::::::lf:::::::f         e::::::::eeeeeeee        tt::::::::::::::t c:::::::::::::::::ch:::::h     h:::::h",
        " F::::::::FF             uu::::::::uu:::ul::::::ll::::::lf:::::::f          ee:::::::::::::e          tt:::::::::::tt  cc:::::::::::::::ch:::::h     h:::::h",
        " FFFFFFFFFFF               uuuuuuuu  uuuullllllllllllllllfffffffff            eeeeeeeeeeeeee            ttttttttttt      cccccccccccccccchhhhhhh     hhhhhhh"
        ],
        "smalllogo": [
            "FFFFFFF         lll lll  fff        tt           hh ",     
            "FF      uu   uu lll lll ff     eee  tt      cccc hh ",     
            "FFFF    uu   uu lll lll ffff ee   e tttt  cc     hhhhhh ", 
            "FF      uu   uu lll lll ff   eeeee  tt    cc     hh   hh ",
            "FF       uuuu u lll lll ff    eeeee  tttt  ccccc hh   hh"
        ]
                                        
    }

    
}`

	path := getConfigPath()
	var cfg Config
	if path == "" {
		if err := json.Unmarshal([]byte(scheme), &cfg); err != nil {
			return "Error loading config, check your JSON syntax\nerror:" + err.Error()
		}

		selectedArt := cfg.Arts[cfg.Art]
		return strings.Join(selectedArt, "\n")

	} else {

		file, err := os.Open(path)
		if err != nil {
			return "Error opening config file"
		}

		defer func() {
			if err := file.Close(); err != nil {
				fmt.Println("Error closing config file:", err)
			}
		}()

		if err := json.NewDecoder(file).Decode(&cfg); err != nil {
			return "Error loading config, check your JSON syntax\nerror:" + err.Error()
		}

		selectedArt := cfg.Arts[cfg.Art]
		return strings.Join(selectedArt, "\n")
	}
}

func displayOs(color string, reset string) string {
	info, _ := host.Info()
	return fmt.Sprintf("%sOS:%s %v %v %v", color, reset, info.Platform, info.PlatformVersion, info.KernelArch)
}

func displayHostname(color string, reset string) string {
	info, _ := host.Info()
	return fmt.Sprintf("%vHostname:%s %v", color, reset, info.Hostname)
}

func displayHost(color string, reset string) string {
	var model string
	switch runtime.GOOS {
	case "linux":
		data, err := os.ReadFile("/sys/devices/virtual/dmi/id/product_name")
		if err == nil {
			model = strings.TrimSpace(string(data))
		}
	case "windows":
		out, err := exec.Command("wmic", "computersystem", "get", "model").Output()
		if err == nil {
			lines := strings.Split(string(out), "\n")
			if len(lines) > 1 {
				model = strings.TrimSpace(lines[1])
			}
		}
	case "darwin":
		out, err := exec.Command("sysctl", "-n", "hw.model").Output()
		if err == nil {
			model = strings.TrimSpace(string(out))
		}
	}
	if model == "" {
		model = "Unknown"
	}
	return fmt.Sprintf("%vHost:%s %s", color, reset, model)
}

func displayProcs(color string, reset string) string {
	info, _ := host.Info()
	return fmt.Sprintf("%sProcesses:%s %v", color, reset, info.Procs)
}

func displayKernel(color string, reset string) string {
	info, _ := host.Info()
	return fmt.Sprintf("%sKernel:%s %v", color, reset, info.KernelVersion)
}

func displayUptime(color string, reset string) string {
	info, _ := host.Info()
	uptime := info.Uptime
	if uptime >= 3600 {
		hours := uptime / 3600
		minutes := (uptime % 3600) / 60
		days := hours / 24
		if days > 0 {
			if hours%24 == 0 {
				return fmt.Sprintf("%sUptime:%s %d days %d mins", color, reset, days, minutes)
			} else {
				return fmt.Sprintf("%sUptime:%s %d days %d hours %d mins", color, reset, days, hours%24, minutes)
			}
		} else {
			if minutes != 0 {
				return fmt.Sprintf("%sUptime:%s %d hours %d mins", color, reset, hours, minutes)
			} else {
				return fmt.Sprintf("%sUptime:%s %d hours", color, reset, hours)
			}
		}
	} else {
		return fmt.Sprintf("%sUptime:%s %d mins", color, reset, uptime/60)
	}
}

func displayCpu(color string, reset string) string {
	cpuInfo, _ := cpu.Info()
	model := strings.TrimSpace(cpuInfo[0].ModelName)
	numCores, _ := cpu.Counts(false)
	GHZ := float64(cpuInfo[0].Mhz) / 1000
	return fmt.Sprintf("%sCPU:%s (%v) %v @ %.2fGHz", color, reset, numCores, model, GHZ)
}

func displayGpu(color string, reset string) string {
	var cmd *exec.Cmd
	psCommand := "Get-CimInstance Win32_VideoController | Select-Object Name"
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", psCommand)
	case "linux":
		cmd = exec.Command("lspci")
	case "darwin":
		cmd = exec.Command("system_profiler", "SPDisplaysDataType")
	default:
		return ""
	}
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	lines := strings.Split(string(out), "\n")
	var result []string
	for _, line := range lines {
		if strings.Contains(strings.ToLower(line), "nvidia") ||
			strings.Contains(strings.ToLower(line), "vga compatible controller") ||
			strings.Contains(strings.ToLower(line), "3D controller") ||
			strings.Contains(strings.ToLower(line), "radeon") ||
			strings.Contains(strings.ToLower(line), "arc") ||
			strings.Contains(strings.ToLower(line), "graphics") {
			result = append(result, fmt.Sprintf("%sGPU:%s %s", color, reset, strings.TrimSpace(line)))
		}
	}
	return strings.Join(result, "\n")
}

func displayMemory(color string, reset string) string {
	out, _ := mem.VirtualMemory()
	used := out.Used / 1e6
	total := out.Total / 1e6
	percent := (used * 100) / total
	var color2 string
	if percent >= 50 && percent < 90 {
		color2 = "\033[33m"
	} else if percent >= 90 {
		color2 = "\033[31m"
	} else {
		color2 = "\033[32m"
	}
	return fmt.Sprintf("%sMemory:%s %vMB / %vMB (%s%v%%%s)", color, reset, used, total, color2, int64(percent), reset)
}

func displaySwap(color string, reset string) string {
	out, _ := mem.SwapMemory()
	used := out.Used / 1024 / 1024
	total := out.Total / 1024 / 1024
	percent := (used * 100) / total
	var color2 string
	if percent >= 50 && percent < 90 {
		color2 = "\033[33m"
	} else if percent >= 90 {
		color2 = "\033[31m"
	} else {
		color2 = "\033[32m"
	}
	return fmt.Sprintf("%sSwap:%s %vMB / %vMB (%s%v%%%s)", color, reset, used, total, color2, int64(percent), reset)
}

func displayDisk(color string, reset string) string {
	quantity, err := disk.Partitions(false)
	if err != nil {
		return ""
	}
	var result []string
	for _, part := range quantity {
		usage, err := disk.Usage(part.Mountpoint)
		if err != nil {
			return ""
		}
		percent := (usage.Used * 100) / usage.Total
		var color2 string
		if percent >= 50 && percent < 90 {
			color2 = "\033[33m"
		} else if percent >= 90 {
			color2 = "\033[31m"
		} else {
			color2 = "\033[32m"
		}
		result = append(result, fmt.Sprintf("%sDisk:%s %s - %vGB / %vGB (%s%v%%%s)", color, reset, part.Mountpoint, usage.Used/1e9, usage.Total/1e9, color2, percent, reset))
	}
	return strings.Join(result, "\n")
}

func displayNetwork(color string, reset string) string {
	info, _ := host.Info()
	ip, err := net.LookupHost(info.Hostname)
	if err != nil {
		return ""
	}
	for _, ip := range ip {
		if strings.Count(ip, ".") == 3 {
			return fmt.Sprintf("%sLocal IP:%s %s", color, reset, ip)
		}
	}
	return ""
}

func credits(color string, reset string) string {
	return fmt.Sprintf("%sDeveloped by: Buct0r :3%s", color, reset)
}

func printAnsiColors(color string, reset string) string {
	var sb strings.Builder
	sb.WriteString("\n")
	for i := 0; i < 8; i++ {
		sb.WriteString(fmt.Sprintf("\x1b[48;5;%dm  ", i))
	}
	sb.WriteString("\x1b[0m\n")
	for i := 8; i < 16; i++ {
		sb.WriteString(fmt.Sprintf("\x1b[48;5;%dm  ", i))
	}
	sb.WriteString("\x1b[0m")
	return sb.String()
}

func displayBattery(color string, reset string) string {
	batteries, err := battery.GetAll()
	if err != nil {
		return ""
	}
	if len(batteries) == 0 {
		return ""
	}
	var result []string
	for _, bat := range batteries {
		percent := int(bat.Current / bat.Full * 100)
		var color2 string
		if percent <= 50 && percent > 20 {
			color2 = "\033[33m"
		} else if percent <= 20 {
			color2 = "\033[31m"
		} else {
			color2 = "\033[32m"
		}
		result = append(result, fmt.Sprintf("%sBattery:%s %s%d%%%s %v", color, reset, color2, percent, reset, bat.State))
	}
	return strings.Join(result, "\n")
}

func displayLocale(color string, reset string) string {
	locale := os.Getenv("LANG")
	if locale != "" {
		return fmt.Sprintf("%sLocale:%s %s", color, reset, locale)
	}
	return ""
}

func displayBootTime(color string, reset string) string {
	info, _ := host.Info()
	t := time.Unix(int64(info.BootTime), 0)
	return fmt.Sprintf("%sBoot time:%s %v", color, reset, t)
}

type pkgQuery struct {
	name string
	fn   func() int
}

// Linux packages count

func countDpkg() int {
	data, err := os.ReadFile("/var/lib/dpkg/status")
	if err != nil {
		return 0
	}

	count := 0
	installed := false
	for _, line := range strings.Split(string(data), "\n") {
		switch {
		case strings.HasPrefix(line, "Package:"):
			installed = false
		case strings.HasPrefix(line, "Status: install ok installed"):
			installed = true
		case line == "":
			if installed {
				count++
			}
			installed = false
		}
	}
	return count
}

func countRpm() int {
	out, err := exec.Command("rpm", "-qa", "--queryformat", "%{NAME}\n").Output()
	if err != nil {
		return 0
	}
	return len(strings.Fields(string(out)))
}

func countPacman() int {
	entries, err := os.ReadDir("/var/lib/pacman/local")
	if err != nil {
		return 0
	}
	return len(entries)
}

func countApk() int {
	data, err := os.ReadFile("/lib/apk/db/installed")
	if err != nil {
		return 0
	}
	count := 0
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "P:") {
			count++
		}
	}
	return count
}

func countFlatpak(home string) int {
	entries, err := os.ReadDir(home + "/.local/share/flatpak/app/")
	if err != nil {
		return 0
	}
	return len(entries)
}

func countSnap() int {
	entries, err := os.ReadDir("/snap/bin/")
	if err != nil {
		return 0
	}
	return len(entries)
}

// MacOs

func countBrewFormula() int {
	count := 0
	for _, p := range []string{"/usr/local/Cellar", "/opt/homebrew/Cellar"} {
		entries, err := os.ReadDir(p)
		if err == nil {
			count += len(entries)
		}
	}
	return count
}

func countBrewCask() int {
	count := 0
	for _, p := range []string{"/usr/local/Caskroom", "/opt/homebrew/Caskroom"} {
		entries, err := os.ReadDir(p)
		if err == nil {
			count += len(entries)
		}
	}
	return count
}

func countMacports() int {
	entries, err := os.ReadDir("/opt/local/var/macports/software/")
	if err != nil {
		return 0
	}
	return len(entries)
}

func displayPackages(color string, reset string) string {
	home, _ := os.UserHomeDir() //TODO: Add os detection and distro for differentpackage managers

	var queries []pkgQuery
	switch runtime.GOOS {
	case "linux":
		queries = []pkgQuery{
			{"dpkg", countDpkg},
			{"rpm", countRpm},
			{"pacman", countPacman},
			{"apk", countApk},
			{"flatpak", func() int { return countFlatpak(home) }},
			{"snap", countSnap},
		}
	case "darwin":
		queries = []pkgQuery{
			{"brew", countBrewFormula},
			{"cask", countBrewCask},
			{"macports", countMacports},
		}
	case "windows":
		queries = []pkgQuery{
			{"winget", countWinget},
			{"choco", countChoco},
			{"scoop", countScoop},
		}
	default:
		return ""
	}

	type pkgResult struct {
		name  string
		count int
	}

	results := make(chan pkgResult, len(queries))
	var wg sync.WaitGroup

	for _, q := range queries {
		wg.Add(1)
		go func(q pkgQuery) {
			defer wg.Done()
			if c := q.fn(); c > 0 {
				results <- pkgResult{q.name, c}
			}
		}(q)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var managers []string
	var totalCount int
	for r := range results {
		managers = append(managers, fmt.Sprintf("%d (%s)", r.count, r.name))
		totalCount += r.count
	}

	if len(managers) == 0 {
		return ""
	}
	return color + "Packages: " + strings.Join(managers, ", ") + reset
}

func displayMB(color string, reset string) string {

	switch runtime.GOOS {
	case "linux":
		data, err := os.ReadFile("/sys/devices/virtual/dmi/id/board_vendor")
		if err != nil {
			return ""
		}
		data2, err2 := os.ReadFile("/sys/devices/virtual/dmi/id/board_name")
		if err2 != nil {
			return ""
		}
		return fmt.Sprintf("%sMotherboard:%s %s %s", color, reset, strings.TrimSpace(string(data)), strings.TrimSpace(string(data2)))
	case "darwin":
		out, err := exec.Command("sysctl", "-n", "hw.model").Output()
		if err == nil {
			return fmt.Sprintf("%sMotherboard:%s %s", color, reset, strings.TrimSpace(string(out)))
		}
	case "windows":
		manufacturer, err := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", "Get-CimInstance Win32_BaseBoard | Select-Object -ExpandProperty  Manufacturer").Output()
		if err != nil {
			manufacturer = []byte("Unknown")
		}
		product, err := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", "Get-CimInstance Win32_BaseBoard | Select-Object -ExpandProperty  Product").Output()
		if err != nil {
			product = []byte("Unknown")
		}
		return fmt.Sprintf("%sMotherboard:%s %s %s", color, reset, strings.TrimSpace(string(manufacturer)), strings.TrimSpace(string(product)))
	}
	return ""
}

func displayRamModel(color string, reset string) string {
	switch runtime.GOOS {
	case "windows":
		out, err := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
			"Get-CimInstance Win32_PhysicalMemory | ForEach-Object { \"$($_.Manufacturer) $($_.PartNumber) $($_.Speed)MHz $($_.Capacity / 1GB)GB\" }").Output()
		if err != nil {
			return ""
		}
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		var result []string
		for i, line := range lines {
			if strings.TrimSpace(line) != "" && i > 0 {
				result = append(result, fmt.Sprintf("%sRAM specs:%s %s", color, reset, strings.TrimSpace(line)))
			}
		}
		return strings.Join(result, "\n")

	case "linux":
		out, err := exec.Command("sh", "-c", "dmidecode -t memory 2>/dev/null | grep 'Part Number\\|Manufacturer\\|Speed'").Output()
		if err != nil {
			return ""
		}
		return fmt.Sprintf("%sRAM specs:%s %s", color, reset, strings.TrimSpace(string(out)))

	case "darwin":
		out, err := exec.Command("system_profiler", "SPMemoryDataType").Output()
		if err != nil {
			return ""
		}
		lines := strings.Split(string(out), "\n")
		var result []string
		for _, line := range lines {
			if strings.Contains(line, "Type:") || strings.Contains(line, "Size:") || strings.Contains(line, "Speed:") {
				result = append(result, fmt.Sprintf("%sRAM specs:%s %s", color, reset, strings.TrimSpace(line)))
			}
		}
		return strings.Join(result, "\n")
	}
	return ""
}

func renderSide(art, info []string) {
	artWidth := 0
	for _, l := range art {
		w := ansiStripLen(l)
		if w > artWidth {
			artWidth = w
		}
	}
	maxLines := len(art)
	if len(info) > maxLines {
		maxLines = len(info)
	}

	for i := 0; i < maxLines; i++ {
		var artLine, infoLine string
		if i < len(art) {
			artLine = art[i]
		} else {
			artLine = ""
		}
		if i < len(info) {
			infoLine = info[i]
		} else {
			infoLine = ""
		}
		pad := artWidth - ansiStripLen(artLine) + 4
		if pad < 0 {
			pad = 0
		}
		fmt.Println(artLine + strings.Repeat(" ", pad) + infoLine)
	}
}

func ansiStripLen(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\033' {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			continue
		}
		n++
	}
	return n
}

var distroLogos = map[string][]string{
	"deepin": {
		"$1             ............",
		"$1         .';;;;;.       .,;,.",
		"$1      .,;;;;;;;.       ';;;;;;;.",
		"$1    .;::::::::'     .,::;;,''''',.",
		"$1   ,'.::::::::    .;;'.          ';",
		"$1  ;'  'cccccc,   ,' :: '..        .:",
		"$1 ,,    :ccccc.  ;: .c, '' :.       ,;",
		"$1 .l.     cllll' ., .lc  :; .l'       l.",
		"$1 .c       :lllc  ;cl:  .l' .ll.      :'",
		"$1 .l        'looc. .   ,o:  'oo'      c,",
		"$1 .o.         .:ool::coc'  .ooo'      o.",
		"$1  ::            .....   .;dddo      ;c",
		"$1   l:...            .';lddddo.     ,o",
		"$1    lxxxxxdoolllodxxxxxxxxxc      :l",
		"$1     ,dxxxxxxxxxxxxxxxxxxl.     'o,",
		"$1       ,dkkkkkkkkkkkkko;.    .;o;",
		"$1         .;okkkkkdl;.    .,cl:.",
		"$1             .,:cccccccc:,",
	},
	"elementary": {
		"$1         eeeeeeeeeeeeeeeee",
		"$1      eeeeeeeeeeeeeeeeeeeeeee",
		"$1    eeeee  eeeeeeeeeeee   eeeee",
		"$1  eeee   eeeee       eee     eeee",
		"$1 eeee   eeee          eee     eeee",
		"$1eee    eee            eee       eee",
		"$1eee   eee            eee        eee",
		"$1ee    eee           eeee       eeee",
		"$1ee    eee         eeeee      eeeeee",
		"$1ee    eee       eeeee      eeeee ee",
		"$1eee   eeee   eeeeee      eeeee  eee",
		"$1eee    eeeeeeeeee     eeeeee    eee",
		"$1 eeeeeeeeeeeeeeeeeeeeeeee    eeeee",
		"$1  eeeeeeee eeeeeeeeeeee      eeee",
		"$1    eeeee                 eeeee",
		"$1      eeeeeee         eeeeeee",
		"$1         eeeeeeeeeeeeeeeee",
	},
	"freebsd": {
		"$1             ,        ,",
		"$1            /(        )`",
		"$1            \\ \\___   / |",
		"$1            /- _  `-/  '",
		"$1           ($2/\\/ \\ $1\\   /\\",
		"$1           $2/ /   | `    $1\\",
		"$1           $3O O   $2) $1/    |",
		"$1           $2`-^--'$1`<     '",
		"$1          (_.)  _  )   /",
		"$1           `.___/`    /",
		"$1             `-----' /",
		"$4<----.     __ / __   \\",
		"$4<----|====$1O)))$4==$1) \\) /$4====|",
		"$4<----'    $1`--' `.__,' \\",
		"$1             |        |",
		"$1              \\       /       /\\",
		"$1         $5______$1( (_  / \\______/",
		"$1       $5,'  ,-----'   |",
		"$1       `--{__________)",
	},
	"kali": {
		"$1..............",
		"$1            ..,;:ccc,.",
		"$1          ......''';lxO.",
		"$1.....''''..........,:ld;",
		"$1           .';;;:::;,,.x,",
		"$1      ..'''.            0Xxoc:,.  ...",
		"$1  ....                ,ONkc;,;cokOdc',.",
		"$1 .                   OMo           ':$2dd$1o.",
		"$1                    dMc               :OO;",
		"$1                    0M.                 .:o.",
		"$1                    ;Wd",
		"$1                     ;XO,",
		"$1                       ,d0Odlc;,..",
		"$1                           ..',;:cdOOd::,.",
		"$1                                    .:d;.':;.",
		"$1                                       'd,  .'",
		"$1                                         ;l   ..",
		"$1                                          .o",
		"$1                                            c",
		"$1                                            .'",
		"$1                                             .",
	},
	"pop_os": {
		"$1             /////////////",
		"$1         /////////////////////",
		"$1      ///////$2*767$1////////////////",
		"$1    //////$27676767676*$1//////////////",
		"$1   /////$276767$1//$27676767$1//////////////",
		"$1  /////$2767676$1///$2*76767$1///////////////",
		"$1 ///////$2767676$1///$276767$1.///$27676*$1///////",
		"$1/////////$2767676$1//$276767$1///$2767676$1////////",
		"$1//////////$276767676767$1////$276767$1/////////",
		"$1///////////$276767676$1//////$27676$1//////////",
		"$1////////////,$27676$1,///////$2767$1///////////",
		"$1/////////////*$27676$1///////$276$1////////////",
		"$1///////////////$27676$1////////////////////",
		"$1 ///////////////$27676$1///$2767$1////////////",
		"$1  //////////////////////$2'$1////////////",
		"$1   //////$2.7676767676767676767,$1//////",
		"$1    /////$2767676767676767676767$1/////",
		"$1      ///////////////////////////",
		"$1         /////////////////////",
		"$1             /////////////",
	},
	"raspbian": {
		"$3  `.::///+:/-.        --///+//-:``",
		"$3 `+oooooooooooo:   `+oooooooooooo:",
		"$3  /oooo++//ooooo:  ooooo+//+ooooo.",
		"$3  `+ooooooo:-:oo-  +o+::/ooooooo:",
		"$3   `:oooooooo+``    `.oooooooo+-",
		"$3     `:++ooo/.        :+ooo/+.`",
		"$1        ...`  `.----.` ``..",
		"$1     .::::-``:::::::::.`-:::-`",
		"$1    -:::-`   .:::::::-`  `-:::-",
		"$1   `::.  `.--.`  `` `.---.``.::`",
		"$1       .::::::::`  -::::::::` `",
		"$1 .::` .:::::::::- `::::::::::``::.",
		"$1-:::` ::::::::::.  ::::::::::.`:::-",
		"$1::::  -::::::::.   `-::::::::  ::::",
		"$1-::-   .-:::-.``....``.-::-.   -::-",
		"$1 .. ``       .::::::::.     `..`..",
		"$1   -:::-`   -::::::::::`  .:::::`",
		"$1   :::::::` -::::::::::` :::::::.",
		"$1   .:::::::  -::::::::. ::::::::",
		"$1    `-:::::`   ..--.`   ::::::.",
		"$1      `...`  `...--..`  `...`",
		"$1            .::::::::::",
		"$1             `.-::::-`",
	},
	"solus": {
		"$1            -```````````",
		"$1          `-+/------------.`",
		"$1       .---:mNo---------------.",
		"$1     .-----yMMMy:---------------.",
		"$1   `------oMMMMMm/----------------`",
		"$1  .------/MMMMMMMN+----------------.",
		"$1 .------/NMMMMMMMMm-+/--------------.",
		"$1`------/NMMMMMMMMMN-:mh/-------------`",
		"$1.-----/NMMMMMMMMMMM:-+MMd//oso/:-----.",
		"$1-----/NMMMMMMMMMMMM+--mMMMh::smMmyo:--",
		"$1----+NMMMMMMMMMMMMMo--yMMMMNo-:yMMMMd/.",
		"$1.--oMMMMMMMMMMMMMMMy--yMMMMMMh:-yMMMy-`",
		"$1`-sMMMMMMMMMMMMMMMMh--dMMMMMMMd:/Ny+y.",
		"$1`-/+osyhhdmmNNMMMMMm-/MMMMMMMmh+/ohm+",
		"$1  .------------:://+-/++++++$2oshddys:",
		"$1   -hhhhyyyyyyyyyyyhhhhddddhysssso-",
		"$1    `:ossssssyysssssssssssssssso:`",
		"$1      `:+ssssssssssssssssssss+-`",
		"$1         `-/+ssssssssssso+/-`",
		"$1              `.-----..`",
	},
	"zorin": {
		"$1        `osssssssssssssssssssso`",
		"$1       .osssssssssssssssssssssso.",
		"$1      .+oooooooooooooooooooooooo+.",
		"$1",
		"$1",
		"$1  `::::::::::::::::::::::.         .:`",
		"$1 `+ssssssssssssssssss+:.`     `.:+ssso`",
		"$1.ossssssssssssssso/.       `-+ossssssso.",
		"$1ssssssssssssso/-`      `-/osssssssssssss",
		"$1.ossssssso/-`      .-/ossssssssssssssso.",
		"$1 `+sss+:.`      `.:+ssssssssssssssssss+`",
		"$1  `:.         .::::::::::::::::::::::`",
		"$1",
		"$1",
		"$1      .+oooooooooooooooooooooooo+.",
		"$1       -osssssssssssssssssssssso-",
		"$1        `osssssssssssssssssssso`",
	},
	"endeavouros": {
		"$1                     ./$2o$3.",
		"$1                   ./$2sssso$3-",
		"$1                 `:$2osssssss+$3-",
		"$1               `:+$2sssssssssso$3/.",
		"$1             `-/o$2ssssssssssssso$3/.",
		"$1           `-/+$2sssssssssssssssso$3+:`",
		"$1         `-:/+$2sssssssssssssssso$3+/.",
		"$1       `.://o$2sssssssssssssssssso$3++-",
		"$1      .://+$2ssssssssssssssssssssso$3++:",
		"$1    .:///o$2ssssssssssssssssssssssso$3++:",
		"$1  `:////$2ssssssssssssssssssssssssso$3+++.",
		"$1`-////+$2ssssssssssssssssssssssssso$3++++-",
		"$1 `..-+$2oosssssssssssssssssssssso$3+++++/`",
		"   ./++++++++++++++++++++++++++++++/:.",
		"  `:::::::::::::::::::::::::------``",
	},
	"ubuntu": {
		"$1                             ....",
		`              $2.',:clooo:  $1.:looooo:.`,
		`           $2.;looooooooc  $1.oooooooooo'`,
		`        $2.;looooool:,''.  $1:ooooooooooc`,
		`       $2;looool;.         $1'oooooooooo,`,
		`      $2;clool'             $1.cooooooc.  $2,,`,
		`         $2...                $1......  $2.:oo,`,
		`  $1.;clol:,.                        $2.loooo'`,
		` $1:ooooooooo,                        $2'ooool`,
		`$1'ooooooooooo.                        $2loooo.`,
		`$1'ooooooooool                         $2coooo.`,
		` $1,loooooooc.                        $2.loooo.`,
		`   $1.,;;;'.                          $2;ooooc`,
		`       $2...                         $2,ooool.`,
		`    $2.cooooc.              $1..',,'.  $2.cooo.`,
		`      $2;ooooo:.           $1;oooooooc.  $2:l.`,
		`       $2.coooooc,..      $1coooooooooo.`,
		`         $2.:ooooooolc:. $1.ooooooooooo'`,
		`           $2.':loooooo;  $1,oooooooooc`,
		`               $2..';::c'  $1.;loooo:'`,
	},
	"arch": {
		"$1                  -`",
		"$1                 .o+`",
		"$1                `ooo/",
		"$1               `+oooo:",
		"$1              `+oooooo:",
		"$1              -+oooooo+:",
		"$1            `/:-:++oooo+:",
		"$1           `/++++/+++++++:",
		"$1          `/++++++++++++++:",
		"$1        `/+++o$1oooooooo$1oooo/`",
		"$1       ./$1ooosssso++osssssso$1+`",
		"$1       .oossssso-````/ossssss+`",
		"$1      -osssssso.      :ssssssso.",
		"$1     :osssssss/        osssso+++.",
		"$1    /ossssssss/        +ssssooo/-",
		"$1  `/ossssso+/:-        -:/+osssso+-",
		"$1 `+sso+:-`                 `.-/+oso:",
		"$1`++:.                           `-/+/",
		"$1.`                                 `/",
	},
	"fedora": {
		"$1             .',;::::;,'.",
		"$1         .';:cccccccccccc:;,.",
		"$1      .;cccccccccccccccccccccc;.",
		"$1    .:cccccccccccccccccccccccccc:.",
		`$1  .;ccccccccccccc;$2.:dddl:.$1;ccccccc;.`,
		`$1 .:ccccccccccccc;$2OWMKOOXMWd$1;ccccccc:.`,
		`$1.:ccccccccccccc;$2KMMc$1;cc;$2xMMc$1;ccccccc:.`,
		`$1,cccccccccccccc;$2MMM.$1;cc;$2;WW:$1;cccccccc,`,
		`$1:cccccccccccccc;$2MMM.$1;cccccccccccccccc:`,
		`$1:ccccccc;$2oxOOOo$1;$2MMM000k.$1;cccccccccccc:`,
		`$1cccccc;$20MMKxdd:$1;$2MMMkddc.$1;cccccccccccc;`,
		`$1ccccc;$2XMO'$1;cccc;$2MMM.$1;cccccccccccccccc'`,
		`$1ccccc;$2MMo$1;ccccc;$2MMW.$1;ccccccccccccccc;`,
		`$1ccccc;$20MNc.$1ccc$2.xMMd$1;ccccccccccccccc;`,
		`$1cccccc;$2dNMWXXXWM0:$1;cccccccccccccc:,`,
		"$1cccccccc;$2.:odl:.$1;cccccccccccccc:,.",
		"$1\"ccccccccccccccccccccccccccccc:'.",
		"$1\":ccccccccccccccccccc:;,..",
		"$1\"':cccccccccccccccc::;,..",
	},
	"debian": {
		`        $2_,met$$$$$gg.`,
		`$2    ,g$$$$$$$$$$$$$$$P.`,
		`$2  ,g$$P"        """Y$$."."`,
		"$2 ,$$P'              `$$$.",
		"$2',$$P       ,ggs.     `$$b:",
		"$2`d$$'     ,$P\"'   $1.$2    $$$",
		"$2 $$P      d$'     $1,$2    $$P",
		"$2 $$:      $$.   $1-$2    ,d$$'",
		`$2 $$;      Y$b._   _,d$P'`,
		"$2 Y$$.    `$1.$2`\"Y$$$$P\"'",
		"$2 `$$b      $1\"-.__",
		"$2  `Y$$",
		"$2   `Y$$.",
		"$2     `$$b.",
		"$2       `Y$$b.",
		"$2          `\"Y$b._",
		"$2              `\"\"\"",
	},
	"linuxmint": {
		`            $2_.-ppOOOOOOqq-._`,
		"         .oOOOOPPPPPPPPPPOOOOo.",
		`      .oOOOO$1.=oOOOOOOOOOOo=.$2OOOOo.`,
		`    .:OOO$1.=oOOOOOOOOOOOOOOOOo=.$2OOO:.`,
		`   .OOO$1.OOOOOOOOOOOOOOOOOOOOOOOO.$2OOO.`,
		"  .OOO$1.OO    OOO:´   `::´    `:OOO.$2OO:",
		" .OOO$1.OOO    OO                OOO.$2OOO:",
		" OOO$1.OOOO    OO    oo    oo    OOOO.$2OOO",
		":OOO$1:OOOO    OO    OO    OO    OOOO:$2OOO:",
		":OOO$1:OOOO    OO    OO    OO    OOOO:$2OOO:",
		"'OOO$1'OOOO    OO    OO    OO    OOOO'$2OOO'",
		" OOO$1'OOOO    OO____OO____OO    OOOO'$2OOO'",
		" 'OOO$1'OOO    'OOOOOOOOOOOO'    OOOO'$2OOO",
		"  'OOO$1'OOO                    .OOO'$2OOO'",
		"   'OOO$1'OOOO:ooooooooooooooo:OOOO'$2OOO'",
		"    ':OOOo$1'=OOOOOOOOOOOOOOOOO='$2oOOO:'",
		"      ':OOOOo$1'=OOOOOOOOOOO='$2oOOOO:'",
		"         ``-OOOOooooooooooOOOO-´´",
		"             ```-=:OOOO:=-´´´",
	},
	"mxlinux": {
		"$3MMMMMMMMMMMMMMMMMMMMMMMMMMMMMMNMMMMMMMMM",
		"$3MMMMMMMMMMNs..yMMMMMMMMMMMMMm: +NMMMMMMM",
		"$3MMMMMMMMMN+    :mMMMMMMMMMNo` -dMMMMMMMM",
		"$3MMMMMMMMMMMs.   `oNMMMMMMh- `sNMMMMMMMMM",
		"$3MMMMMMMMMMMMN/    -hMMMN+  :dMMMMMMMMMMM",
		"$3MMMMMMMMMMMMMMh-    +ms. .sMMMMMMMMMMMMM",
		"$3MMMMMMMMMMMMMMMN+`   `  +NMMMMMMMMMMMMMM",
		"$3MMMMMMMMMMMMMMNMMd:    .dMMMMMMMMMMMMMMM",
		"$3MMMMMMMMMMMMm/-hMd-     `sNMMMMMMMMMMMMM",
		"$3MMMMMMMMMMNo`   -` :h/    -dMMMMMMMMMMMM",
		"$3MMMMMMMMMd:       /NMMh-   `+NMMMMMMMMMM",
		"$3MMMMMMMNo`         :mMMN+`   `-hMMMMMMMM",
		"$3MMMMMMh.            `oNMMd:    `/mMMMMMM",
		"$3MMMMm/                -hMd-      `sNMMMM",
		"$3MMNs`                   -          :dMMM",
		"$3Mm:                                 `oMM",
		"$3MMMMMMMMMMMMMMMMMMMMMMMMMMMMMMMMMMMMMMMM",
	},
	"manjaro": {
		"$1██████████████████  ████████",
		"$1██████████████████  ████████",
		"$1██████████████████  ████████",
		"$1██████████████████  ████████",
		"$1████████            ████████",
		"$1████████  ████████  ████████",
		"$1████████  ████████  ████████",
		"$1████████  ████████  ████████",
		"$1████████  ████████  ████████",
		"$1████████  ████████  ████████",
		"$1████████  ████████  ████████",
		"$1████████  ████████  ████████",
		"$1████████  ████████  ████████",
		"$1████████  ████████  ████████",
	},
	"opensuse": {
		`          $2.;ldkO0000Okdl;.`,
		"       .;d00xl:^''''''^:ok00d;.",
		"     .d00l'                'o00d.",
		`   .d0Kd'$1  Okxol:;,.          $2:O0d`,
		`  .OK$1KKK0kOKKKKKKKKKKOxo:,      $2lKO.`,
		` ,0K$1KKKKKKKKKKKKKKK0P^$2,,,$1^dx:$2    ;00,`,
		`.OK$1KKKKKKKKKKKKKKKk'$2.oOPPb.$1'0k.$2   cKO.`,
		`:KK$1KKKKKKKKKKKKKKK: $2kKx..dd $1lKd$2   'OK:`,
		`dKK$1KKKKKKKKKOx0KKKd $2^0KKKO' $1kKKc$2   dKd`,
		`dKK$1KKKKKKKKKK;.;oOKx,..$2^$1..;kKKK0.$2  dKd`,
		`:KK$1KKKKKKKKKK0o;...^cdxxOK0O/^^'  $2.0K:`,
		`kKK$1KKKKKKKKKKKKK0x;,,......,;od  $2lKk`,
		` '0K$1KKKKKKKKKKKKKKKKKKKK00KKOo^  $2c00'`,
		`  'kK$1KKOxddxkOO00000Okxoc;''   $2.dKk'`,
		"   l0Ko.                    .c00l'",
		"     'l0Kk:.              .;xK0l'",
		"       'lkK0xl:;,,,,;:ldO0kl'",
		"          '^:ldxkkkkxdl:^'",
	},
	"centos": {
		"$1                 ..",
		"$1               .PLTJ.",
		"$1              <><><><>",
		`     $2KKSSV' 4KKK $1LJ$4 KKKL.'VSSKK`,
		`     $2KKV' 4KKKKK $1LJ$4 KKKKAL 'VKK`,
		`     $2V' ' 'VKKKK $1LJ$4 KKKKV' ' 'V`,
		`     $2.4MA.' 'VKK $1LJ$4 KKV' '.4Mb.`,
		`   $4. $2KKKKKA.' 'V $1LJ$4 V' '.4KKKKK $3.`,
		` $4.4D $2KKKKKKKA.'' $1LJ$4 ''.4KKKKKKK $3FA.`,
		`$4<QDD ++++++++++++  $3++++++++++++ GFD>`,
		` '$4VD $3KKKKKKKK'.. $2LJ $1..'KKKKKKKK $3FV`,
		`   $4' $3VKKKKK'. .4 $2LJ $1K. .'KKKKKV $3'`,
		`      $3'VK'. .4KK $2LJ $1KKA. .'KV'`,
		`     $3A. . .4KKKK $2LJ $1KKKKA. . .4`,
		`     $3KKA. 'KKKKK $2LJ $1KKKKK' .4KK`,
		`     $3KKSSA. VKKK $2LJ $1KKKV .4SSKK`,
		"$1              <><><><>",
		"$1               'MKKM'",
		"$1                 ''",
	},
	"nixos": {
		`          $1▗▄▄▄       $2▗▄▄▄▄    ▄▄▄▖`,
		`          $1▜███▙       $2▜███▙  ▟███▛`,
		`           $1▜███▙       $2▜███▙▟███▛`,
		`            $1▜███▙       $2▜██████▛`,
		`     $1▟█████████████████▙ $2▜████▛     $3▟▙`,
		`    $1▟███████████████████▙ $2▜███▙    $3▟██▙`,
		`           $6▄▄▄▄▖           $2▜███▙  $3▟███▛`,
		`          $6▟███▛             $2▜██▛ $3▟███▛`,
		`         $6▟███▛               $2▜▛ $3▟███▛`,
		`$6▟███████████▛                  $3▟██████████▙`,
		`$6▜██████████▛                  $3▟███████████▛`,
		`      $6▟███▛ $5▟▙               $3▟███▛`,
		`     $6▟███▛ $5▟██▙             $3▟███▛`,
		`    $6▟███▛  $5▜███▙           $3▝▀▀▀▀`,
		`    $6▜██▛    $5▜███▙ $4▜██████████████████▛`,
		`     $6▜▛     $5▟████▙ $4▜████████████████▛`,
		`           $5▟██████▙         $4▜███▙`,
		`          $5▟███▛▜███▙         $4▜███▙`,
		`         $5▟███▛  ▜███▙         $4▜███▙`,
		`         $5▝▀▀▀    ▀▀▀▀▘         $4▀▀▀▘`,
	},
	"alpine": {
		"$1       .hddddddddddddddddddddddh.",
		"$1      :dddddddddddddddddddddddddd:",
		"$1     /dddddddddddddddddddddddddddd/",
		"$1    +dddddddddddddddddddddddddddddd+",
		"$1  `sdddddddddddddddddddddddddddddddds`",
		"$1 `ydddddddddddd++hdddddddddddddddddddy`",
		"$1.hddddddddddd+`  `+ddddh:-sdddddddddddh.",
		"$1hdddddddddd+`      `+y:    .sddddddddddh",
		"$1ddddddddh+`   `//`   `.`     -sddddddddd",
		"$1ddddddh+`   `/hddh/`   `:s-    -sddddddd",
		"$1ddddh+`   `/+/dddddh/`   `+s-    -sddddd",
		"$1ddd+`   `/o` :dddddddh/`   `oy-    .yddd",
		"$1hdddyo+ohddyosdddddddddho+oydddy++ohdddh",
		"$1.hddddddddddddddddddddddddddddddddddddh.",
		"$1 `yddddddddddddddddddddddddddddddddddy`",
		"$1  `sdddddddddddddddddddddddddddddddds`",
		"$1    +dddddddddddddddddddddddddddddd+",
		"$1     /dddddddddddddddddddddddddddd/",
		"$1      :dddddddddddddddddddddddddd:",
		"$1       .hddddddddddddddddddddddh.",
	},
	"void": {
		"$1                __.;=====;.__",
		"$1            _.=+==++=++=+=+===;.",
		"$1             -=+++=+===+=+=+++++=_",
		"$1        .     -=:``     `--==+=++==.",
		"$1       _vi,    `            --+=++++:",
		"$1      .uvnvi.       _._       -==+==+.",
		"$1     .vvnvnI`    .;==|==;.     :|=||=|.",
		`$2+QmQQm$1pvvnv;$2 _yYsyQQWUUQQQm #QmQ#$1:$2QQQWUV$QQm.`,
		` $2-QQWQW$1pvvo$2wZ?.wQQQE$1==<$2QWWQ/QWQW.QQWW$1(:$2 jQWQE`,
		`  $2-$QQQQmmU'  jQQQ$1@+=<$2QWQQ)mQQQ.mQQQC$1+;$2jWQQ@'`,
		"   $2-$WQ8Y$1nI:$2   QWQQwgQQWV$1`$2mWQQ.jQWQQgyyWW@!",
		"     $1-1vvnvv.     `~+++`        ++|+++",
		"$1      +vnvnnv,                 `-|===",
		"$1       +vnvnvns.           .      :=-",
		"$1        -Invnvvnsi..___..=sv=.     `,",
		"$1          +Invnvnvnnnnnnnnvvnn;.",
		"$1            ~|Invnvnvvnvvvnnv}+`",
		"$1               -~|{*l}*|~",
	},
	"gentoo": {
		"$1         -/oyddmdhs+:.",
		"     -o$2dNMMMMMMMMNNmhy+$1-`",
		"   -y$2NMMMMMMMMMMMNNNmmdhy$1+-",
		" `o$2mMMMMMMMMMMMMNmdmmmmddhhy$1/`",
		" om$2MMMMMMMMMMMN$1hhyyyo$2hmdddhhhd$1o`",
		".y$2dMMMMMMMMMMd$1hs++so/s$2mdddhhhhdm$1+`",
		" oy$2hdmNMMMMMMMN$1dyooy$2dmddddhhhhyhN$1d.",
		"  :o$2yhhdNNMMMMMMMNNNmmdddhhhhhyym$1Mh",
		"    .:$2+sydNMMMMMNNNmmmdddhhhhhhmM$1my",
		"       /m$2MMMMMMNNNmmmdddhhhhhmMNh$1s:",
		"    `o$2NMMMMMMMNNNmmmddddhhdmMNhs$1+`",
		"  `s$2NMMMMMMMMNNNmmmdddddmNMmhs$1/.",
		" /N$2MMMMMMMMNNNNmmmdddmNMNdso$1:`",
		"+M$2MMMMMMNNNNNmmmmdmNMNdso$1/-",
		"yM$2MNNNNNNNmmmmmNNMmhs+/$1-`",
		"/h$2MMNNNNNNNNMNdhs++/$1-`",
		"`/$2ohdmmddhys+++/:$1.`",
		"$1  `-//////:--.",
	},
	"slackware": {
		"$1                  :::::::::",
		"$1             :::::::::::::::::::",
		"$1          ::::::::::::::::::::::::",
		`        ::::::::$2cllcccccllllllll$1::::::`,
		`     :::::::::$2lc               dc$1:::::::`,
		`    ::::::::$2cl   clllccllll    oc$1:::::::::`,
		`   :::::::::$2o   lc$1::::::::$2co   oc$1::::::::::`,
		`  ::::::::::$2o    cccclc$1:::::$2clcc$1::::::::::::`,
		`  :::::::::::$2lc        cclccclc$1:::::::::::::`,
		` ::::::::::::::$2lcclcc          lc$1::::::::::::`,
		` :::::::::$2cclcc$1:::::$2lccclc     oc$1:::::::::::`,
		` :::::::::$2o    l$1::::::::::$2l    lc$1:::::::::::`,
		`  :::::$2cll$1:$2o     clcllcccll     o$1:::::::::::`,
		`  :::::$2occ$1:$2o                  clc$1:::::::::::`,
		`   ::::$2ocl$1:$2ccslclccclclccclclc$1:::::::::::::`,
		`    :::$2oclcccccccccccccllllllllllllll$1:::::`,
		`     ::$2lcc1lcccccccccccccccccccccccco$1::::`,
		"$1       ::::::::::::::::::::::::::::::::",
		"$1         ::::::::::::::::::::::::::::",
		"$1            ::::::::::::::::::::::",
		"$1                  ::::::::::::",
	},
	"linux": {
		"$2        #####",
		"$2       #######",
		"$2       ##$1O$2#$1O$2##",
		"$2       #$3#####$2#",
		"$2     ##$1##$3###$1##$2##",
		"$2    #$1##########$2##",
		"$2   #$1############$2##",
		"$2   #$1############$2###",
		"$3  ##$2#$1###########$2##$3#",
		"$3######$2#$1#######$2#$3######",
		"$3#######$2#$1#####$2#$3#######",
		"$3  #####$2#######$3#####",
	},
	"windows": {
		"$1        ,.=:!!t3Z3z.,",
		"$1       :tt:::tt333EE3",
		"$1       Et:::ztt33EEEL$2 @Ee.,      ..,",
		"$1      ;tt:::tt333EE7$2 ;EEEEEEttttt33#",
		"$1     :Et:::zt333EEQ.$2 $EEEEEttttt33QL",
		"$1     it::::tt333EEF$2 @EEEEEEttttt33F",
		"$1    ;3=*^" + "```" + "\"*4EEV$2 :EEEEEEttttt33@.",
		"$3    ,.=::::!t=., $1" + "`" + "$2 @EEEEEEtttz33QF",
		"$3   ;::::::::zt33)$2   \"4EEEtttji3P*",
		"$3  :t::::::::tt33.$4:Z3z..$2  ``$4 ,..g.",
		"$3  i::::::::zt33F$4 AEEEtttt::::ztF",
		"$3 ;:::::::::t33V$4 ;EEEttttt::::t3",
		"$3 E::::::::zt33L$4 @EEEtttt::::z3F",
		"$3{3=*^" + "```" + "\"*4E3)$4 ;EEEtttt:::::tZ" + "`",
		"$3             " + "`" + "$4 :EEEEtttt::::z7",
		"$3                 \"VEzjt:;;z>*" + "`",
	},
	"darwin": {
		"$1                     ..'",
		"$1                 ,xNMM.",
		"$1               .OMMMMo",
		"$1               lMM\"",
		"$1     .;loddo:.  .olloddol;.",
		"$1   cKMMMMMMMMMMNWMMMMMMMMMM0:",
		" $2.KMMMMMMMMMMMMMMMMMMMMMMMWd.",
		"$1 XMMMMMMMMMMMMMMMMMMMMMMMX.",
		"$3;MMMMMMMMMMMMMMMMMMMMMMMM:",
		"$1:MMMMMMMMMMMMMMMMMMMMMMMM:",
		"$4.MMMMMMMMMMMMMMMMMMMMMMMMX.",
		"$1 kMMMMMMMMMMMMMMMMMMMMMMMMWd.",
		" $5'XMMMMMMMMMMMMMMMMMMMMMMMMMMk",
		"$1  'XMMMMMMMMMMMMMMMMMMMMMMMMK.",
		"    $6kMMMMMMMMMMMMMMMMMMMMMMd",
		"$1     ;KMMMMMMMWXXWMMMMMMMk.",
		"$1       \"cooc*\"    \"*coo'\"",
	},
}

var distroArtColors = map[string][]string{
	"alpine":      {"\033[34m"},                                                             // blue
	"arch":        {"\033[36m", "\033[36m"},                                                 // cyan, cyan
	"centos":      {"\033[33m", "\033[32m", "\033[34m", "\033[35m", "\033[37m"},             // yellow, green, blue, magenta, white
	"darwin":      {"\033[32m", "\033[33m", "\033[91m", "\033[31m", "\033[35m", "\033[34m"}, // green, yellow, bright red, red, magenta, blue
	"debian":      {"\033[31m", "\033[37m"},                                                 // red, white
	"deepin":      {"\033[32m", "\033[37m"},                                                 // green, white
	"elementary":  {"\033[34m", "\033[37m", "\033[31m"},                                     // blue, white, red
	"endeavouros": {"\033[31m", "\033[35m", "\033[34m"},                                     // red, magenta, blue
	"fedora":      {"\033[34m", "\033[37m"},                                                 // blue, white
	"freebsd":     {"\033[31m", "\033[37m", "\033[34m", "\033[33m", "\033[36m"},             // red, white, blue, yellow, cyan
	"gentoo":      {"\033[35m", "\033[37m"},                                                 // magenta, white
	"kali":        {"\033[34m", "\033[37m"},                                                 // blue, white
	"linux":       {"\033[37m", "\033[90m", "\033[33m"},                                     // white, bright black, yellow
	"linuxmint":   {"\033[32m", "\033[37m"},                                                 // green, white
	"manjaro":     {"\033[32m"},                                                             // green
	"mxlinux":     {"\033[34m", "\033[36m", "\033[37m"},                                     // blue, cyan, white
	"nixos":       {"\033[34m", "\033[36m", "\033[34m", "\033[36m", "\033[34m", "\033[36m"}, // blue, cyan, blue, cyan, blue, cyan
	"opensuse":    {"\033[32m", "\033[37m"},                                                 // green, white
	"pop_os":      {"\033[37m", "\033[36m"},                                                 // white, cyan
	"raspbian":    {"\033[31m", "\033[37m", "\033[32m"},                                     // red, white, green
	"slackware":   {"\033[34m", "\033[37m"},                                                 // blue, white
	"solus":       {"\033[37m", "\033[37m"},                                                 // white, white
	"ubuntu":      {"\033[31m", "\033[31m"},                                                 // red, red
	"void":        {"\033[32m", "\033[90m"},                                                 // green, bright black
	"windows":     {"\033[34m", "\033[34m", "\033[34m", "\033[34m"},                         // blue, blue, blue, blue (Win11)
	"zorin":       {"\033[34m"},                                                             // blue
}

func getDistro() []string {
	info, _ := host.Info()
	platform := strings.ToLower(info.Platform)

	var raw []string
	if logo, ok := distroLogos[platform]; ok {
		raw = logo
	} else {
		for key, logo := range distroLogos {
			if strings.Contains(platform, key) {
				raw = logo
				break
			}
		}
	}
	if raw == nil {
		raw = distroLogos["linux"]
	}

	colors := distroArtColors[platform]
	if colors == nil {
		for key, c := range distroArtColors {
			if strings.Contains(platform, key) {
				colors = c
				break
			}
		}
	}

	if len(colors) == 0 {
		return raw
	}

	result := make([]string, len(raw))
	for i, line := range raw {
		for j := len(colors) - 1; j >= 0; j-- {
			marker := fmt.Sprintf("$%d", j+1)
			line = strings.ReplaceAll(line, marker, colors[j])
		}
		line += "\033[0m"
		result[i] = line
	}
	return result
}
