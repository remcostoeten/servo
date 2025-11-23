# Servo - Terminal Development Launcher

🚀 **Servo** is a terminal-based development launcher that provides an interactive TUI for managing your Node.js development workflows. Think of it as a smart development dashboard that runs in your terminal.

## ✨ Features

- **🎯 Interactive Terminal UI** - Clean, responsive interface that works in any terminal
- **📦 Smart Project Detection** - Automatically detects monorepos, workspaces, and project structure
- **⚡ Multi-Process Management** - Run and manage multiple development servers simultaneously
- **🔌 Port Conflict Detection** - Warns about occupied ports and offers to clean them up
- **🛠️ Zero Configuration** - Works out of the box with any Node.js project
- **🌙 Cross-Platform** - Linux, macOS, and Windows (WSL) support
- **📱 Responsive Design** - Adapts to different terminal sizes
- **🔧 Built-in Tools** - Package management, GitHub integration, AI assistant

## 🚀 Quick Start

### Install in any Node.js project (recommended)
```bash
curl -sSL https://raw.githubusercontent.com/remcostoeten/servo/main/install-servo.sh | bash
```

### Install in specific project
```bash
curl -sSL https://raw.githubusercontent.com/remcostoeten/servo/main/install-servo.sh | bash -s /path/to/project
```

### Install from local source
```bash
# Clone and install locally
git clone https://github.com/remcostoeten/servo.git
cd servo
./install-servo.sh --source . /path/to/your/project
```

### Use it
```bash
cd your-project
npm run dev    # Launches Servo automatically!
```

## 📺 What It Looks Like

```
┌─────────────────────────────────────────────────────────────────────┐
│                         Development Launcher                        │
│                                                                     │
│  [1] 🌐 Web App          [2] 📱 Mobile App                          │
│  [3] 🔧 Tool: Seeder     [4] 📊 Dashboard                          │
│  [5] ⚙️  Settings        [6] ❌ Exit                               │
│                                                                     │
│  ↑↓ navigate  • enter select  • q quit                              │
└─────────────────────────────────────────────────────────────────────┘
```

## 🎯 Use Cases

### **For Monorepos**
- Run multiple apps simultaneously
- Switch between services easily
- Manage complex project structures

### **For Solo Developers**
- One command to start development
- Built-in process management
- No more juggling terminal tabs

### **For Teams**
- Consistent development experience
- Built-in port conflict resolution
- Easy onboarding for new developers

### **For Different Frameworks**
- Next.js, React, Vue, Svelte
- Express, Fastify, NestJS
- Vite, Webpack, Rollup
- Any Node.js project with `package.json`

## 🛠️ Supported Project Types

Servo automatically detects and works with:

### **Package Managers**
- npm, yarn, pnpm, bun (auto-detected)

### **Monorepo Structures**
- npm workspaces
- yarn workspaces
- pnpm workspaces
- Lerna, Nx, Turborepo

### **Frameworks (Auto-detected)**
- **Frontend**: Next.js, Create React App, Vite, SvelteKit, Nuxt.js
- **Backend**: Express, Fastify, NestJS, Koa
- **Full-stack**: Tauri, Electron
- **Tools**: Storybook, Jest, Vitest

## 🔧 Installation Options

### **Option 1: Universal Installer (Recommended)**
```bash
# Install in current project
curl -sSL https://raw.githubusercontent.com/remcostoeten/servo/main/install-servo.sh | bash

# Install in specific project
curl -sSL https://raw.githubusercontent.com/remcostoeten/servo/main/install-servo.sh | bash -s /path/to/project

# Install globally
curl -sSL https://raw.githubusercontent.com/remcostoeten/servo/main/install-servo.sh | bash -s --global
```

### **Option 2: Local Installation**
```bash
# Download and run locally
wget https://raw.githubusercontent.com/remcostoeten/servo/main/install-servo.sh
chmod +x install-servo.sh
./install-servo.sh --source ./servo /path/to/project
```

### **Option 3: Manual Installation**
```bash
# Clone the repository
git clone https://github.com/remcostoeten/servo.git

# Install in your project
cd servo
./install-servo.sh --source . /path/to/your/project
```

## 📋 What Gets Installed

When you install Servo in a project, it creates:

```
your-project/
├── tools/
│   └── servo/
│       ├── servo              # Main executable
│       ├── bin/               # Platform-specific binaries
│       └── install-servo.sh   # Installer script
├── scripts/
│   ├── dev.sh                 # Smart development wrapper
│   └── kill-dev.sh            # Process killer
└── package.json               # Updated with new scripts
```

### **New NPM Scripts**
```json
{
  "scripts": {
    "dev": "bash scripts/dev.sh",           # Smart launcher (tries Servo)
    "dev:direct": "next dev",              # Original command preserved
    "servo": "tools/servo/servo",          # Run Servo directly
    "kill:dev": "bash scripts/kill-dev.sh" # Kill all dev processes
  }
}
```

## 🎮 Usage

### **Basic Usage**
```bash
npm run dev          # Interactive Servo launcher
npm run dev:direct   # Bypass Servo, use original
npm run servo        # Run Servo directly
npm run kill:dev     # Kill all dev processes
```

### **Servo Interface**
- **↑↓/jk**: Navigate menu items
- **1-9**: Quick select menu item
- **Enter**: Select highlighted item
- **q**: Quit/Back
- **h/?.**: Help menu

### **Running Apps**
When you run an app through Servo:
- **o**: Open in browser
- **r**: Restart process
- **p**: Install package
- **g**: Open GitHub repository
- **t**: Terminal mode
- **a**: AI assistant
- **↑↓**: Scroll output
- /**: Filter output
- **h**: Help

## 🏗️ Architecture

### **Built With**
- **Go 1.21+** - Core application
- **Bubble Tea** - Terminal UI framework
- **Lip Gloss** - Styling and theming

### **Project Structure**
```
servo/
├── cmd/servo/          # Main application entry point
├── internal/
│   ├── app/           # Terminal UI and state management
│   ├── config/        # Project detection and configuration
│   ├── detector/      # Project structure detection
│   ├── menu/          # Menu system
│   ├── process/       # Process management
│   ├── theme/         # UI themes
│   └── ...           # Other internal packages
├── bin/               # Pre-built binaries for distribution
└── install-servo.sh   # Universal installer
```

## 🌟 Features Deep Dive

### **Smart Project Detection**
Servo automatically analyzes your project structure:
- Detects package manager from lock files
- Identifies workspace configurations
- Finds dev/build scripts in package.json
- Recognizes framework-specific patterns

### **Multi-Process Management**
- Run multiple development servers
- Monitor process status and output
- Restart failed processes automatically
- Clean shutdown on exit

### **Port Conflict Resolution**
- Scans common development ports
- Warns about conflicts before starting
- One-click process termination
- Prevents "port already in use" errors

### **Responsive Terminal UI**
- Adapts to different terminal sizes
- Handles window resizing gracefully
- Works in small and large terminals
- Maintains readability on all screens

### **Zero Configuration**
- Works with any Node.js project
- No setup files required
- Automatic project discovery
- Sensible defaults for everything

## 🛠️ Development

### **Prerequisites**
- Go 1.21+ for development
- Git for cloning
- Terminal with true color support

### **Building**
```bash
# Build for current platform
./build.sh

# Build for all platforms
./build-all.sh

# Run from source
go run .
```

### **Testing**
```bash
# Basic functionality test
./tests/smoke.sh
```

### **Contributing**
1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test with various project types
5. Submit a pull request

## 📄 License

MIT License - see [LICENSE](LICENSE) file for details.

## 🤝 Contributing

Contributions are welcome! Please read our [Contributing Guide](CONTRIBUTING.md) for details.

### **Areas for Contribution**
- UI/UX improvements
- Additional framework support
- Performance optimizations
- Bug fixes
- Documentation improvements

## 📞 Support

- **GitHub Issues**: [Create an issue](https://github.com/remcostoeten/servo/issues)
- **Discussions**: [Join the conversation](https://github.com/remcostoeten/servo/discussions)
- **Documentation**: [Check the wiki](https://github.com/remcostoeten/servo/wiki)

## 🗺️ Roadmap

- [ ] GUI/Web interface option
- [ ] Plugin system for custom actions
- [ ] Configuration file support
- [ ] Additional theme options
- [ ] Team collaboration features
- [ ] Cloud service integrations
- [ ] Performance metrics dashboard

## 🏆 Credits

Created by **[Remco Stoeten](https://github.com/remcostoeten)**

Built with:
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - Terminal UI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Styling library
- [Charm](https://charm.sh/) - Terminal toolkit

---

**🚀 Get started with Servo in seconds:**
```bash
curl -sSL https://raw.githubusercontent.com/remcostoeten/servo/main/install-servo.sh | bash
```

