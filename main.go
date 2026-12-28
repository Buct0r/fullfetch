package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"time"
)

const version = "3.2.3" // updated on date 28/12/26
func main() {
	var showVersion bool
	var generate bool
	var showConfig bool
	var showHelp bool
	var update bool
	var migrate bool
	flag.BoolVar(&showHelp, "h", false, "Show available commands")
	flag.BoolVar(&showHelp, "help", false, "Show available commands")
	flag.BoolVar(&showConfig, "c", false, "Show config file location")
	flag.BoolVar(&showVersion, "version", false, "print version and exit")
	flag.BoolVar(&showVersion, "v", false, "print version and exit")
	flag.BoolVar(&generate, "gen", false, "generates config file")
	flag.BoolVar(&update, "update", false, "check for new version and update if available")
	flag.BoolVar(&migrate, "migrate", false, "update config file with latest default fields")
	flag.Parse()

	if showVersion {
		fmt.Println("fullfetch version", version)
		os.Exit(0)
	}

	path := getConfigPath()
	text := `{
    "version" : "3.2.3",
  
		"units" : "GB",

   "scheme": "all",
    
    "schemes" : {

        "all": 
        {
        "art": true,
        "title": true,
        "os" : true,
        "host": true,
        "hostname"  : true,
        "kernel" : true,
        "uptime" : true,
        "bootime": true,
        "procs" : true,
        "cpu"  : true,
        "gpu" : true,
        "mb" : true,
        "memory" : true,
        "memorymodels" : true,
        "swap": true,
        "packages": true,
        "disk" : true,
        "ip"   : true,
        "colors" : true,
        "locale" : true,
        "battery" : true,
        "credits" : true
        },

         "minimal": 
         {
            "art": false,
            "title": true,
            "os" : true,
            "host": false,
            "hostname"  : true,
            "kernel" : false,
            "cpu"  : true,
            "uptime" : false,
            "bootime": false,
            "procs" : false,
            "gpu" : true,
            "memory" : true,
            "swap": true,
            "packages": false,
            "disk" : false,
            "ip"   : false,
            "colors" : false,
            "locale" : false,
            "battery" : true,
            "credits" : false
        },

        "custom": 
        {
            "art": false,
            "title": true,
            "os" : true,
            "hostname"  : true,
            "kernel" : false,
            "uptime" : false,
            "bootime": true,
            "procs" : false,
            "cpu"  : true,
            "gpu" : true,
            "memory" : true,
            "swap": true,
            "packages": false,
            "disk" : true,
            "ip"   : true,
            "colors" : false,
            "locale" : true,
            "battery" : true,
            "credits" : false
        }
    },

    "order": "default",

    "orders": {
        "default": ["art", "title", "os","host", "hostname", "kernel", "uptime", "bootime", "procs", "cpu", "gpu", "mb", "memory", "memorymodels", "swap", "packages", "disk", "ip", "battery", "locale", "colors"],
        "custom" : ["os", "hostname", "kernel", "uptime", "cpu", "gpu", "memory", "memorymodels", "disk", "ip", "colors"]
    },

    "colorScheme": "default",

    "colorSchemes": {

        "default": 
        {
            "title" : "Purple",
            "os": "White",
            "host": "White",
            "hostname":   "Red",
		    "kernel":     "Red",
		    "uptime":   "Green",
            "bootime": "Green",
            "procs": "Green",
		    "cpu":  "Yellow",
		    "gpu":    "Blue",
            "mb": "Cyan",
		    "memory": "Magenta",
            "memorymodels" : "Magenta",
            "swap": "Magenta",
            "packages": "Yellow",
		    "disk":    "Cyan",
		    "ip":    "Gray",
            "battery": "Green",
            "locale": "White",
            "Reset":   "Reset"
        },

        "custom": 
        {
            "os": "Red",
            "hostname":   "Reset",
		    "kernel":     "Red",
		    "uptime":   "Green",
		    "cpu":  "Yellow",
		    "gpu":    "Blue",
		    "memory": "Magenta",
		    "disk":    "Cyan",
		    "ip":    "Gray",
            "Reset":   "Reset"
        },

        "dark": 
        {
            "os": "White",
            "Reset":   "Reset"
        },

        "mono" : 
        {
            "title" : "Red",
            "os": "Red",
            "host": "Red",
            "hostname":   "Red",
		    "kernel":     "Red",
		    "uptime":   "Red",
            "bootime": "Red",
            "procs": "Red",
		    "cpu":  "Red",
		    "gpu":    "Red",
            "mb": "Red",
		    "memory": "Red",
            "memorymodels" : "Red",
            "swap": "Red",
		    "disk":    "Red",
            "packages": "Red",
		    "ip":    "Red",
            "battery": "Red",
            "locale": "Red",
            "Reset":   "Reset"
        },
        "vivid": 
        {
            "title": "Rose",
            "os": "DeepBlue",
            "host": "Coral",
            "hostname": "Coral",
            "kernel": "Crimson",
            "uptime": "Turquoise",
            "bootime": "Cyan",
            "procs": "Lime",
            "cpu": "Mustard",
            "gpu": "Purple",
            "memory": "Lavender",
            "swap": "Magenta",
            "disk": "Amber",
            "ip": "Slate",
            "battery": "Green",
            "locale": "White",
            "Reset": "Reset"
        },
        "soft": 
        {
            "title": "Mint",
            "os": "Olive",
            "host": "Mint",
            "hostname": "Lime",
            "kernel": "Brown",
            "uptime": "SeaGreen",
            "bootime": "PaleGreen",
            "procs": "PaleBlue",
            "cpu": "Teal",
            "gpu": "Sky",
            "memory": "Sunset",
            "swap": "Blush",
            "disk": "Sand",
            "ip": "Smoke",
            "battery": "Peach",
            "locale": "Cream",
            "Reset": "Reset"
        },

        "debian":
        {
            "title": "Red",
            "os": "Red",
            "host": "Red",
            "hostname": "Red",
            "kernel": "Red",
            "uptime": "Red",
            "bootime": "Red",
            "procs": "Red",
            "cpu": "Red",
            "gpu": "Red",
            "mb": "Red",
            "memory": "Red",
            "memorymodels": "Red",
            "swap": "Red",
            "packages": "Red",
            "disk": "Red",
            "ip": "Gray",
            "battery": "Red",
            "locale": "White",
            "Reset": "Reset"
        },
        "ubuntu":
        {
            "title": "Orange",
            "os": "Orange",
            "host": "Orange",
            "hostname": "Orange",
            "kernel": "Orange",
            "uptime": "Orange",
            "bootime": "Orange",
            "procs": "Orange",
            "cpu": "Orange",
            "gpu": "Orange",
            "mb": "Orange",
            "memory": "Orange",
            "memorymodels": "Orange",
            "swap": "Orange",
            "packages": "Orange",
            "disk": "Orange",
            "ip": "Gray",
            "battery": "Orange",
            "locale": "White",
            "Reset": "Reset"
        },
        "arch":
        {
            "title": "Cyan",
            "os": "Cyan",
            "host": "Cyan",
            "hostname": "Cyan",
            "kernel": "Cyan",
            "uptime": "Cyan",
            "bootime": "Cyan",
            "procs": "Cyan",
            "cpu": "Cyan",
            "gpu": "Cyan",
            "mb": "Cyan",
            "memory": "Cyan",
            "memorymodels": "Cyan",
            "swap": "Cyan",
            "packages": "Cyan",
            "disk": "Cyan",
            "ip": "Gray",
            "battery": "Cyan",
            "locale": "White",
            "Reset": "Reset"
        },
        "fedora":
        {
            "title": "Blue",
            "os": "Blue",
            "host": "Blue",
            "hostname": "Blue",
            "kernel": "Blue",
            "uptime": "Blue",
            "bootime": "Blue",
            "procs": "Blue",
            "cpu": "Blue",
            "gpu": "Blue",
            "mb": "Blue",
            "memory": "Blue",
            "memorymodels": "Blue",
            "swap": "Blue",
            "packages": "Blue",
            "disk": "Blue",
            "ip": "Gray",
            "battery": "Blue",
            "locale": "White",
            "Reset": "Reset"
        },
        "manjaro":
        {
            "title": "Green",
            "os": "Green",
            "host": "Green",
            "hostname": "Green",
            "kernel": "Green",
            "uptime": "Green",
            "bootime": "Green",
            "procs": "Green",
            "cpu": "Green",
            "gpu": "Green",
            "mb": "Green",
            "memory": "Green",
            "memorymodels": "Green",
            "swap": "Green",
            "packages": "Green",
            "disk": "Green",
            "ip": "Gray",
            "battery": "Green",
            "locale": "White",
            "Reset": "Reset"
        },
        "kali":
        {
            "title": "Blue",
            "os": "Blue",
            "host": "Blue",
            "hostname": "Blue",
            "kernel": "Blue",
            "uptime": "Blue",
            "bootime": "Blue",
            "procs": "Blue",
            "cpu": "Blue",
            "gpu": "Blue",
            "mb": "Blue",
            "memory": "Blue",
            "memorymodels": "Blue",
            "swap": "Blue",
            "packages": "Blue",
            "disk": "Blue",
            "ip": "Gray",
            "battery": "Blue",
            "locale": "White",
            "Reset": "Reset"
        },
        "mint":
        {
            "title": "Green",
            "os": "Green",
            "host": "Green",
            "hostname": "Green",
            "kernel": "Green",
            "uptime": "Green",
            "bootime": "Green",
            "procs": "Green",
            "cpu": "Green",
            "gpu": "Green",
            "mb": "Green",
            "memory": "Green",
            "memorymodels": "Green",
            "swap": "Green",
            "packages": "Green",
            "disk": "Green",
            "ip": "Gray",
            "battery": "Green",
            "locale": "White",
            "Reset": "Reset"
        },
        "pop":
        {
            "title": "Cyan",
            "os": "Cyan",
            "host": "Cyan",
            "hostname": "Cyan",
            "kernel": "Cyan",
            "uptime": "Cyan",
            "bootime": "Cyan",
            "procs": "Cyan",
            "cpu": "Cyan",
            "gpu": "Cyan",
            "mb": "Cyan",
            "memory": "Cyan",
            "memorymodels": "Cyan",
            "swap": "Cyan",
            "packages": "Cyan",
            "disk": "Cyan",
            "ip": "Gray",
            "battery": "Cyan",
            "locale": "White",
            "Reset": "Reset"
        },
        "mx":
        {
            "title": "Blue",
            "os": "Blue",
            "host": "Blue",
            "hostname": "Blue",
            "kernel": "Blue",
            "uptime": "Blue",
            "bootime": "Blue",
            "procs": "Blue",
            "cpu": "Blue",
            "gpu": "Blue",
            "mb": "Blue",
            "memory": "Blue",
            "memorymodels": "Blue",
            "swap": "Blue",
            "packages": "Blue",
            "disk": "Blue",
            "ip": "Gray",
            "battery": "Blue",
            "locale": "White",
            "Reset": "Reset"
        },
        "deepin":
        {
            "title": "Green",
            "os": "Green",
            "host": "Green",
            "hostname": "Green",
            "kernel": "Green",
            "uptime": "Green",
            "bootime": "Green",
            "procs": "Green",
            "cpu": "Green",
            "gpu": "Green",
            "mb": "Green",
            "memory": "Green",
            "memorymodels": "Green",
            "swap": "Green",
            "packages": "Green",
            "disk": "Green",
            "ip": "Gray",
            "battery": "Green",
            "locale": "White",
            "Reset": "Reset"
        },
        "elementary":
        {
            "title": "Blue",
            "os": "Blue",
            "host": "Blue",
            "hostname": "Blue",
            "kernel": "Blue",
            "uptime": "Blue",
            "bootime": "Blue",
            "procs": "Blue",
            "cpu": "Blue",
            "gpu": "Blue",
            "mb": "Blue",
            "memory": "Blue",
            "memorymodels": "Blue",
            "swap": "Blue",
            "packages": "Blue",
            "disk": "Blue",
            "ip": "Gray",
            "battery": "Blue",
            "locale": "White",
            "Reset": "Reset"
        },
        "opensuse":
        {
            "title": "Green",
            "os": "Green",
            "host": "Green",
            "hostname": "Green",
            "kernel": "Green",
            "uptime": "Green",
            "bootime": "Green",
            "procs": "Green",
            "cpu": "Green",
            "gpu": "Green",
            "mb": "Green",
            "memory": "Green",
            "memorymodels": "Green",
            "swap": "Green",
            "packages": "Green",
            "disk": "Green",
            "ip": "Gray",
            "battery": "Green",
            "locale": "White",
            "Reset": "Reset"
        },
        "nixos":
        {
            "title": "Blue",
            "os": "Blue",
            "host": "Blue",
            "hostname": "Blue",
            "kernel": "Blue",
            "uptime": "Blue",
            "bootime": "Blue",
            "procs": "Blue",
            "cpu": "Blue",
            "gpu": "Blue",
            "mb": "Blue",
            "memory": "Blue",
            "memorymodels": "Blue",
            "swap": "Blue",
            "packages": "Blue",
            "disk": "Blue",
            "ip": "Gray",
            "battery": "Blue",
            "locale": "White",
            "Reset": "Reset"
        },
        "centos":
        {
            "title": "Purple",
            "os": "Purple",
            "host": "Purple",
            "hostname": "Purple",
            "kernel": "Purple",
            "uptime": "Purple",
            "bootime": "Purple",
            "procs": "Purple",
            "cpu": "Purple",
            "gpu": "Purple",
            "mb": "Purple",
            "memory": "Purple",
            "memorymodels": "Purple",
            "swap": "Purple",
            "packages": "Purple",
            "disk": "Purple",
            "ip": "Gray",
            "battery": "Purple",
            "locale": "White",
            "Reset": "Reset"
        },
        "gentoo":
        {
            "title": "Purple",
            "os": "Purple",
            "host": "Purple",
            "hostname": "Purple",
            "kernel": "Purple",
            "uptime": "Purple",
            "bootime": "Purple",
            "procs": "Purple",
            "cpu": "Purple",
            "gpu": "Purple",
            "mb": "Purple",
            "memory": "Purple",
            "memorymodels": "Purple",
            "swap": "Purple",
            "packages": "Purple",
            "disk": "Purple",
            "ip": "Gray",
            "battery": "Purple",
            "locale": "White",
            "Reset": "Reset"
        },
        "alpine":
        {
            "title": "Blue",
            "os": "Blue",
            "host": "Blue",
            "hostname": "Blue",
            "kernel": "Blue",
            "uptime": "Blue",
            "bootime": "Blue",
            "procs": "Blue",
            "cpu": "Blue",
            "gpu": "Blue",
            "mb": "Blue",
            "memory": "Blue",
            "memorymodels": "Blue",
            "swap": "Blue",
            "packages": "Blue",
            "disk": "Blue",
            "ip": "Gray",
            "battery": "Blue",
            "locale": "White",
            "Reset": "Reset"
        },
        "void":
        {
            "title": "Green",
            "os": "Green",
            "host": "Green",
            "hostname": "Green",
            "kernel": "Green",
            "uptime": "Green",
            "bootime": "Green",
            "procs": "Green",
            "cpu": "Green",
            "gpu": "Green",
            "mb": "Green",
            "memory": "Green",
            "memorymodels": "Green",
            "swap": "Green",
            "packages": "Green",
            "disk": "Green",
            "ip": "Gray",
            "battery": "Green",
            "locale": "White",
            "Reset": "Reset"
        },
        "zorin":
        {
            "title": "Blue",
            "os": "Blue",
            "host": "Blue",
            "hostname": "Blue",
            "kernel": "Blue",
            "uptime": "Blue",
            "bootime": "Blue",
            "procs": "Blue",
            "cpu": "Blue",
            "gpu": "Blue",
            "mb": "Blue",
            "memory": "Blue",
            "memorymodels": "Blue",
            "swap": "Blue",
            "packages": "Blue",
            "disk": "Blue",
            "ip": "Gray",
            "battery": "Blue",
            "locale": "White",
            "Reset": "Reset"
        },
        "slackware":
        {
            "title": "Blue",
            "os": "Blue",
            "host": "Blue",
            "hostname": "Blue",
            "kernel": "Blue",
            "uptime": "Blue",
            "bootime": "Blue",
            "procs": "Blue",
            "cpu": "Blue",
            "gpu": "Blue",
            "mb": "Blue",
            "memory": "Blue",
            "memorymodels": "Blue",
            "swap": "Blue",
            "packages": "Blue",
            "disk": "Blue",
            "ip": "Gray",
            "battery": "Blue",
            "locale": "White",
            "Reset": "Reset"
        },
        "raspbian":
        {
            "title": "Red",
            "os": "Red",
            "host": "Red",
            "hostname": "Red",
            "kernel": "Red",
            "uptime": "Red",
            "bootime": "Red",
            "procs": "Red",
            "cpu": "Red",
            "gpu": "Red",
            "mb": "Red",
            "memory": "Red",
            "memorymodels": "Red",
            "swap": "Red",
            "packages": "Red",
            "disk": "Red",
            "ip": "Gray",
            "battery": "Red",
            "locale": "White",
            "Reset": "Reset"
        },
        "endeavouros":
        {
            "title": "Purple",
            "os": "Purple",
            "host": "Purple",
            "hostname": "Purple",
            "kernel": "Purple",
            "uptime": "Purple",
            "bootime": "Purple",
            "procs": "Purple",
            "cpu": "Purple",
            "gpu": "Purple",
            "mb": "Purple",
            "memory": "Purple",
            "memorymodels": "Purple",
            "swap": "Purple",
            "packages": "Purple",
            "disk": "Purple",
            "ip": "Gray",
            "battery": "Purple",
            "locale": "White",
            "Reset": "Reset"
        },
        "solus":
        {
            "title": "White",
            "os": "White",
            "host": "White",
            "hostname": "White",
            "kernel": "White",
            "uptime": "White",
            "bootime": "White",
            "procs": "White",
            "cpu": "White",
            "gpu": "White",
            "mb": "White",
            "memory": "White",
            "memorymodels": "White",
            "swap": "White",
            "packages": "White",
            "disk": "White",
            "ip": "Gray",
            "battery": "White",
            "locale": "White",
            "Reset": "Reset"
        },
        "freebsd":
        {
            "title": "Red",
            "os": "Red",
            "host": "Red",
            "hostname": "Red",
            "kernel": "Red",
            "uptime": "Red",
            "bootime": "Red",
            "procs": "Red",
            "cpu": "Red",
            "gpu": "Red",
            "mb": "Red",
            "memory": "Red",
            "memorymodels": "Red",
            "swap": "Red",
            "packages": "Red",
            "disk": "Red",
            "ip": "Gray",
            "battery": "Red",
            "locale": "White",
            "Reset": "Reset"
        },
        "darwin":
        {
            "title": "Green",
            "os": "Green",
            "host": "Green",
            "hostname": "Green",
            "kernel": "Green",
            "uptime": "Green",
            "bootime": "Green",
            "procs": "Green",
            "cpu": "Green",
            "gpu": "Green",
            "mb": "Green",
            "memory": "Green",
            "memorymodels": "Green",
            "swap": "Green",
            "packages": "Green",
            "disk": "Green",
            "ip": "Gray",
            "battery": "Green",
            "locale": "White",
            "Reset": "Reset"
        },
        "windows":
        {
            "title": "Blue",
            "os": "Blue",
            "host": "Blue",
            "hostname": "Blue",
            "kernel": "Blue",
            "uptime": "Blue",
            "bootime": "Blue",
            "procs": "Blue",
            "cpu": "Blue",
            "gpu": "Blue",
            "mb": "Blue",
            "memory": "Blue",
            "memorymodels": "Blue",
            "swap": "Blue",
            "packages": "Blue",
            "disk": "Blue",
            "ip": "Gray",
            "battery": "Blue",
            "locale": "White",
            "Reset": "Reset"
        }
    },

    "auto_art" : true,
    "art" : "defaultv1",

    "arts": {
        "defaultv1": [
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
                "               @%%%%%%@@%                  ",
                "           %@@@@#**###%%@@@@%              ",
                "         #@%#***#######%%%%%@@             ",
                "         #@*#%%%%@@@@@@@@@@%%@             ",
                "         #@#%%=-:-======+*@%%@             ",
                "         #@#%%=:.:======+*@%%@             ",
                "         #@#%%@@@@@@@@@@@@@%%@             ",
                "         #@#%%=:.:======+*@%%@             ",
                "         #@#%%=:.:======+*@%%@             ",
                "         #@#%%=:.:======+*@%%@             ",
                "         #@#%@@@@@@@@@@@@@@%%@             ",
                "         #@#%%=:.:======+*@%%@             ",
                "         #@#%%=:.:======+*@%%@             ",
                "         #@#%%++=+******##@%%@             ",
                "         #@#%%@@@@@@@@@@@@@%%@             ",
                "         #@#%%=::-======+*@%%@             ",
                "         #@#%%+=-=+++++++*@%%@             ",
                "         #@#%@%%@@@@@@@@@@@%%@             ",
                "         #@@%#*#%%%%%%%%%%%%@@             ",
                "           %@@@@@@@@@@@@@@@@%              "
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

	// Generate config file
	if generate {
		userConfigDir := ""
		if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" {
			// if sudo take sudo user home directory
			usr, err := user.Lookup(sudoUser)
			if err == nil {
				userConfigDir = filepath.Join(usr.HomeDir, ".config")
			} else {
				// fallback
				userConfigDir, _ = os.UserConfigDir()
			}
		} else {
			// not sudo, current home directory
			userConfigDir, _ = os.UserConfigDir()
		}
		configPath := filepath.Join(userConfigDir, "fullfetch", "config.json")

		if path == "" {
			if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
				fmt.Println("Error, the creation of the config file requires sudo privileges. Run the command again with 'sudo fullfetch -gen'")
			}
			newFile, err := os.Create(configPath)
			if err != nil {
				fmt.Println("Error creating config file:", err)
				os.Exit(1)
			}

			defer func() {
				if err := newFile.Close(); err != nil {
					fmt.Println("Error closing config file:", err)
					os.Exit(1)
				}
			}()
			_, err = newFile.WriteString(text + "\n")
			if err != nil {
				fmt.Print("Error writing to config file: ", err)
				os.Exit(1)
			}
			fmt.Println("Config file created succesfully, you can now edit it at", configPath)
		} else {
			fmt.Println("Config file already exist, you can edit it at:", path)
		}
		os.Exit(0)
	}

	if showConfig {
		if path != "" {
			fmt.Println("The config file is located at: ", path)
		} else {
			fmt.Println("Config file doesn't exists yet. To create it, run 'fullfetch -gen' to create it")
		}
		os.Exit(0)
	}

	if showHelp {
		fmt.Println("\nAvailable commands:")
		fmt.Println("-h, --help     ->      Shows all available commands")
		fmt.Println("-c             ->      Shows config file location")
		fmt.Println("-gen           ->      Generate customizable config file")
		fmt.Println("-migrate       ->      Update config file with latest default fields")
		fmt.Print("-update        ->      Check for new version and update if available\n")
		fmt.Print("-v, --version  ->      Displays the current version\n\n")
		os.Exit(0)
	}

	if migrate {
		migrateConfig(text, path)
		os.Exit(0)
	}

	if update {
		err := checkNewVersion()
		if err != nil {
			fmt.Println("Error checking for new version:", err)
			os.Exit(1)
		}
	}

	err := loadConfig(text)
	if err != nil {
		fmt.Println("Error loading config:", err)
		os.Exit(1)
	}

	fmt.Print("\n")
}

func checkNewVersion() error {
	currentVersion := version
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	resp, err := client.Get("https://api.github.com/repos/Buct0r/fullfetch/releases/latest")
	if err != nil {
		return fmt.Errorf("error making the HTTP request: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	newVersion := ""
	if resp.StatusCode == http.StatusOK {
		var result map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return fmt.Errorf("error decoding response: %v", err)
		}
		newVersion = result["tag_name"].(string)
	}

	if newVersion != "" && newVersion != currentVersion {
		fmt.Printf("A new version of fullfetch is available: %s (current: %s)\n", newVersion, currentVersion)
		fmt.Print("Do you want to download the latest release?: (y/N)")
		var input string
		_, _ = fmt.Scanln(&input)
		if input == "y" || input == "Y" {
			fmt.Println("Downloading the latest release...")
			if runtime.GOOS == "windows" {
				cmd := exec.Command("powershell", "-Command", "irm https://github.com/Buct0r/fullfetch/releases/latest/download/install.ps1 | iex")
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
				cmd.Stdin = os.Stdin
				return cmd.Run()
			} else {
				cmd := exec.Command("sh", "-c", "curl -sfL https://github.com/Buct0r/fullfetch/releases/latest/download/install.sh | sh")

				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
				cmd.Stdin = os.Stdin
				return cmd.Run()

			}
		} else {
			fmt.Println("Update canceled.")
		}
	} else {
		fmt.Printf("fullfetch it's already at the latest version: %s", currentVersion)
	}
	return nil
}

func migrateConfig(defaultJSON string, configPath string) {
	var defaults Config
	if err := json.Unmarshal([]byte(defaultJSON), &defaults); err != nil {
		fmt.Println("Error parsing embedded defaults:", err)
		os.Exit(1)
	}

	if configPath == "" {
		userConfigDir, _ := os.UserConfigDir()
		if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" {
			usr, err := user.Lookup(sudoUser)
			if err == nil {
				userConfigDir = filepath.Join(usr.HomeDir, ".config")
			}
		}
		configPath = filepath.Join(userConfigDir, "fullfetch", "config.json")
	}

	var cfg Config
	data, err := os.ReadFile(configPath)
	if err != nil {
		fmt.Println("No existing config found. Creating default config at", configPath)
		if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
			fmt.Println("Error creating config directory:", err)
			os.Exit(1)
		}
		if err := os.WriteFile(configPath, []byte(defaultJSON+"\n"), 0o644); err != nil {
			fmt.Println("Error writing config file:", err)
			os.Exit(1)
		}
		fmt.Println("Config file created at", configPath)
		return
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		fmt.Println("Error parsing config file, check your JSON syntax\nerror:", err)
		os.Exit(1)
	}

	before, _ := json.Marshal(cfg)
	mergeConfigs(&cfg, defaults)
	after, _ := json.Marshal(cfg)

	if string(before) == string(after) {
		fmt.Println("Config is already up to date.")
		return
	}

	cfg.Version = defaults.Version

	merged, err := json.MarshalIndent(cfg, "", "    ")
	if err != nil {
		fmt.Println("Error marshaling config:", err)
		os.Exit(1)
	}

	if err := os.WriteFile(configPath, append(merged, '\n'), 0o644); err != nil {
		fmt.Println("Error writing config file:", err)
		os.Exit(1)
	}

	fmt.Println("Config updated successfully at", configPath)
}
