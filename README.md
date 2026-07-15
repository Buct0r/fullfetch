<p align= "center" style="font-size: 2em; font-weight: bold;">
    fullfetch
</p>

<p align="center">
<img src="imgs/logo.png" alt="logo">
</p>


<p style="font-size: 1.5em; font-weight: bold;" align="center">
A completely customizable CLI system information tool made with Go
</p><br><br>

<p style="font-size: 1.1em;" align="center">
fullfetch is a <a href="https://github.com/dylanaraps/neofetch">neofetch</a> and <a href="https://github.com/fastfetch-cli/fastfetch">fastfetch</a> inspired CLI application for showing system
information with automatic distro logo detection, side-by-side rendering, and full
customization via <code>config.json</code>.</p><br>

<p align="center">
<img src="imgs/fullfetch_ub.png" ><br>
</p>

<p style="font-size: 1.1em;" align="center">
fullfetch displays the selected properties side-by-side with an auto-detected distro ASCII logo (26 logos built-in). You can fully select which properties to show, their order, and the color for each label. Choose from pre-made color schemes or create your own. Package counting is optimized with native filesystem reads — no shell dependencies, and Windows Winget/Scoop support is built in.</p>

<p align="center">
<img src="imgs/fullfetch_min.png" alt="fullfetch">
</p>

<p align="center">fullfetch supports every system (in theory), and in case something is not supported open a GitHub issue.</p><br><br>

# Installation

## Windows
### Pre-Built installer
Go to the [release page](https://github.com/Buct0r/fullfetch/releases) and download the <code>fullfetch_installer_(your_arch).exe</code>.

### Portable version
Download the <code>fullfetch_portable_windows_(your_arch).zip</code> and extract it wherever you want. To make fullfetch available in every terminal, add the extracted folder address to your PATH variable.

### Winget

Open your terminal and type:
```bash
winget install fullfetch
```


## Linux

### Quick install (any distro)
```sh
curl -sfL https://github.com/Buct0r/fullfetch/releases/latest/download/install.sh | sh
```

### Debian / Ubuntu (.deb)
Download the `.deb` package for your architecture from the [release page](https://github.com/Buct0r/fullfetch/releases) and install:
```bash
sudo dpkg -i fullfetch_<version>_<arch>.deb
```

### Fedora / RHEL (.rpm)
Download the `.rpm` package from the [release page](https://github.com/Buct0r/fullfetch/releases) and install:
```bash
sudo dnf install fullfetch_<version>_<arch>.rpm
```

### Homebrew
```zsh
brew tap Buct0r/fullfetch
brew install fullfetch
```

### Portable (any Linux)
Download the `fullfetch_Linux_<arch>.tar.gz` from the [release page](https://github.com/Buct0r/fullfetch/releases), extract and place the binary in your `PATH`.

## Mac OS

### Homebrew (Recommended)
Add the tap:
```zsh
brew tap Buct0r/fullfetch
```
and then install it: 
```zsh
brew install fullfetch
```

### Portable
Head to the [release page](https://github.com/Buct0r/fullfetch/releases) and download the <code>fullfetch_Darwin_(your_arch).tar.gz</code> file, and install it.


## Using Go
Requirements:
- Go(latest version)

Just type:
``` bash
go install github.com/Buct0r/fullfetch@latest
```

# Building

Requirements:
- Go (possibly the latest version)
- cloned repo
<br>

1) Clone the Github repo
```
git clone https://github.com/Buct0r/fullfetch.git
```
2) Head to the cloned directory and in the terminal type: 
```
go build .
```

# Customization
You can customize pretty much every aspect of fullfetch. You can choose what to display, in which order and what color should the parameters be displayed. With the
<code>go install</code> command, fullfetch uses an embedded version of the <code>config.json</code> file. If you want to customize everything run the command:
``` bash
fullfetch -gen
```  

This will generate a <code>config.json</code> file in the system config directory.

In the config you can set:

| Setting | Description |
|---------|-------------|
| `scheme` | Which display scheme to use (which fields are shown) |
| `schemes` | Define which fields each scheme includes |
| `order` | Which ordering preset to use |
| `orders` | Define the field order for each preset |
| `colorScheme` | Which color scheme to use |
| `colorSchemes` | Define colors for each field in each color scheme |
| `auto_art` | Auto-detect and show the distro ASCII logo (`true` / `false`) |
| `art` | Which custom art preset to display |
| `arts` | Define custom ASCII art presets |

### Display Parameters
- art    
- title (user@hostname)   
- os       
- hostname
- kernel   
- uptime 
- bootime
- processes    
- cpu    
- gpu  
- mb (motherboard)
- memory   
- memorymodels
- swap
- packages
- disk   
- ip      
- colors  
- credits  
- locale   
- battery 
- host

### Available Colors
- Reset
- Red, Green, Yellow, Blue, Magenta, Cyan, Gray, White, Black
- Orange, Purple, Pink, Brown
- LightGray, DarkGray, LightRed, LightGreen, LightYellow
- LightBlue, LightMagenta, LightCyan, LightOrange, LightPurple, LightPink, LightBrown
- BrightPink, Rose, Coral
- Teal, Mint, Lime, SeaGreen, PaleGreen, Olive
- PaleBlue, Sky, DeepBlue, Turquoise
- Sunset, Amber, Peach, Cream, Mustard, Sand, Blush
- Lavender, Slate, Smoke, HotPink, Crimson
<br>

### Color Schemes
Choose between pre-made color schemes: `default`, `soft`, `mono`, or create your own. Each scheme maps display parameters to colors from the list above.

### ASCII Art
The ASCII art is auto-detected from your distro (26 distro logos built-in). You can disable auto-detection by setting <code>"auto_art": false</code> and choose a custom art preset via the <code>"art"</code> field. Define your own in the <code>"arts"</code> section.


# Conclusion
Thank you for your support if you decide to install fullfetch. For every idea or improvement feel free to open a pull request<br>
Thanks to skesko for help during the testing phase. 

Developed by Buct0r ❤️