package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"servo/internal/commands"
	"servo/internal/config"
	"servo/internal/docker"
	"servo/internal/kill"
	"servo/internal/menu"
	"servo/internal/process"
	"servo/internal/theme"
)

type AppState int

const (
	StateMenu AppState = iota
	StateRunning
	StateBuilding
	StateDeploying
	StateToolRunning
	StateDirPicker
	StateHelp
	StateProcessDashboard
	StateSettings
	StateTerminal
	StateAI
	StateConfigView
	StateConfigEdit
	StateConfigAdd
	StateDockerLogs
	StateProcessLogs
)

type StatusLevel int

const (
	StatusLevelInfo StatusLevel = iota
	StatusLevelSuccess
	StatusLevelError
)

type RunningProcess struct {
	Key      string
	Name     string
	Port     string
	Process  *process.ServerProcess
	WorkDir  string
	LogFile  string
	Detached bool
}

type Model struct {
	config           *config.ServoConfig
	preferences      *config.UserPreferences
	currentTheme     theme.Theme
	state            AppState
	menuStack        []*menu.MenuContext
	currentMenu      *menu.MenuContext
	serverProcess    *process.ServerProcess
	buildProcess     *process.BuildProcess
	dirPicker        *DirPickerModel
	pendingTool      *menu.MenuItem
	runningProcesses map[string]*RunningProcess
	runningOrder     []string
	processesMu      sync.RWMutex
	statusMessage    string
	statusState      StatusLevel
	width            int
	height           int
	processOutput    []string
	outputOffset     int
	outputFilter     string
	showHelp         bool
	loggingEnabled   bool
	settingsCursor   int
	dashboardCursor  int
	// Terminal mode fields
	terminalInput      string
	terminalOutput     []string
	terminalHistory    []string
	terminalHistoryIdx int
	terminalCmd        *process.ServerProcess // For running terminal commands
	// AI mode fields
	aiModeChoice      int // 0 = fresh, 1 = with terminal output
	aiPromptPrefilled string
	// Config add form
	configAddForm *ConfigAddForm
	// Docker status lines (ps output)
	dockerStatus []string
	// Process logs view
	activeLogProcess *RunningProcess
}

type ConfigAddForm struct {
	Step    int
	Input   string
	Key     string
	Name    string
	Dir     string
	Command string
	Error   string
}

const configAddTotalSteps = 4

func newConfigAddForm() *ConfigAddForm {
	return &ConfigAddForm{}
}

func (f *ConfigAddForm) currentPrompt() (string, string) {
	switch f.Step {
	case 0:
		return "Enter app key (identifier, e.g. 'web')", ""
	case 1:
		defaultName := f.Key
		if defaultName == "" {
			defaultName = "New App"
		}
		return "Enter display name", defaultName
	case 2:
		defaultDir := f.Dir
		if defaultDir == "" && f.Key != "" {
			defaultDir = filepath.Join("apps", f.Key)
		}
		if defaultDir == "" {
			defaultDir = "apps/<folder>"
		}
		return "Enter directory path", defaultDir
	case 3:
		return "Enter dev command (e.g. 'pnpm run dev')", "pnpm run dev"
	default:
		return "", ""
	}
}

func InitialModel(cfg *config.ServoConfig) Model {
	mainMenu := menu.BuildMainMenu(cfg)

	// Bootstrap user config if it doesn't exist
	config.BootstrapUserConfig()

	// Load user preferences
	prefs := config.LoadPreferences(cfg.RootDir)

	// Get the current theme based on preferences
	currentTheme := theme.GetTheme(theme.ThemeName(prefs.Theme))

	return Model{
		config:             cfg,
		preferences:        prefs,
		currentTheme:       currentTheme,
		state:              StateMenu,
		menuStack:          []*menu.MenuContext{mainMenu},
		currentMenu:        mainMenu,
		statusState:        StatusLevelInfo,
		runningProcesses:   make(map[string]*RunningProcess),
		runningOrder:       make([]string, 0),
		loggingEnabled:     prefs.PersistentLogs,
		settingsCursor:     0,
		processOutput:      make([]string, 0),
		terminalOutput:     make([]string, 0),
		terminalHistory:    make([]string, 0),
		terminalHistoryIdx: -1,
		aiModeChoice:       0,
		dockerStatus:       make([]string, 0),
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case clearStatusMessageMsg:
		m.statusMessage = ""
		return m, nil
	case config.SavePreferencesErrorMsg:
		m.statusState = StatusLevelError
		m.statusMessage = formatStatusMessage("[error]", fmt.Sprintf("Failed to save theme: %v", msg))
		return m, nil
	}

	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case process.ServerOutputMsg:
		if cmd := m.handleServerOutput(msg); cmd != nil {
			cmds = append(cmds, cmd)
		}
	case process.ServerExitedMsg:
		m.handleServerExit(msg)
	case process.ServerErrorMsg:
		m.handleServerError(msg)
	}

	var stateCmd tea.Cmd
	switch m.state {
	case StateMenu:
		if m.showHelp {
			var model tea.Model
			model, stateCmd = m.updateHelp(msg)
			m = model.(Model)
		} else {
			var model tea.Model
			model, stateCmd = m.updateMenu(msg)
			m = model.(Model)
		}
	case StateRunning:
		var model tea.Model
		model, stateCmd = m.updateRunning(msg)
		m = model.(Model)
	case StateBuilding:
		var model tea.Model
		model, stateCmd = m.updateBuilding(msg)
		m = model.(Model)
	case StateDeploying:
		var model tea.Model
		model, stateCmd = m.updateDeploying(msg)
		m = model.(Model)
	case StateToolRunning:
		var model tea.Model
		model, stateCmd = m.updateToolRunning(msg)
		m = model.(Model)
	case StateDirPicker:
		var model tea.Model
		model, stateCmd = m.updateDirPicker(msg)
		m = model.(Model)
	case StateHelp:
		var model tea.Model
		model, stateCmd = m.updateHelp(msg)
		m = model.(Model)
	case StateProcessDashboard:
		var model tea.Model
		model, stateCmd = m.updateProcessDashboard(msg)
		m = model.(Model)
	case StateSettings:
		var model tea.Model
		model, stateCmd = m.updateSettings(msg)
		m = model.(Model)
	case StateDockerLogs:
		var model tea.Model
		model, stateCmd = m.updateDockerLogs(msg)
		m = model.(Model)
	case StateProcessLogs:
		var model tea.Model
		model, stateCmd = m.updateProcessLogs(msg)
		m = model.(Model)
	case StateTerminal:
		var model tea.Model
		model, stateCmd = m.updateTerminal(msg)
		m = model.(Model)
	case StateAI:
		var model tea.Model
		model, stateCmd = m.updateAI(msg)
		m = model.(Model)
	case StateConfigView:
		var model tea.Model
		model, stateCmd = m.updateConfigView(msg)
		m = model.(Model)
	case StateConfigEdit:
		var model tea.Model
		model, stateCmd = m.updateConfigEdit(msg)
		m = model.(Model)
	case StateConfigAdd:
		var model tea.Model
		model, stateCmd = m.updateConfigAdd(msg)
		m = model.(Model)
	}

	if stateCmd != nil {
		cmds = append(cmds, stateCmd)
	}

	return m, tea.Batch(cmds...)
}

func (m Model) updateMenu(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if len(m.menuStack) == 1 {
				return m, tea.Quit
			}
			// Go back to parent menu
			m.menuStack = m.menuStack[:len(m.menuStack)-1]
			m.currentMenu = m.menuStack[len(m.menuStack)-1]
			return m, nil

		case "backspace", "esc":
			if m.showHelp {
				m.showHelp = false
				return m, nil
			}
			if len(m.menuStack) > 1 {
				// Get the name of the menu we're returning to
				returningToMenu := m.menuStack[len(m.menuStack)-2]
				m.menuStack = m.menuStack[:len(m.menuStack)-1]
				m.currentMenu = m.menuStack[len(m.menuStack)-1]

				// Show brief status message about navigation
				m.setStatusMessage(fmt.Sprintf("← Back to %s", returningToMenu.Title), StatusLevelInfo)
				m.clearStatusMessageAfter(2 * time.Second)
			} else {
				// Already at root menu, show hint
				m.setStatusMessage("Already at main menu (press 'q' to quit)", StatusLevelInfo)
				m.clearStatusMessageAfter(2 * time.Second)
			}
			return m, nil

		case "h", "H", "?":
			m.showHelp = !m.showHelp
			if m.showHelp {
				m.state = StateHelp
			} else {
				m.state = StateMenu
			}
			return m, nil

		case "up", "k":
			if m.currentMenu.Cursor > 0 {
				m.currentMenu.Cursor--
			}

		case "down", "j":
			if m.currentMenu.Cursor < len(m.currentMenu.Items)-1 {
				m.currentMenu.Cursor++
			}

		case "enter":
			selectedItem := m.currentMenu.Items[m.currentMenu.Cursor]
			return m.handleMenuSelection(selectedItem)
		default:
			key := msg.String()
			// Handle number keys (1-9) for menu selection
			if len(key) == 1 && key[0] >= '1' && key[0] <= '9' {
				index := int(key[0]-'0') - 1
				if index >= 0 && index < len(m.currentMenu.Items) {
					selectedItem := m.currentMenu.Items[index]
					return m.handleMenuSelection(selectedItem)
				}
			}
			// Handle Shift+1-9 (shows as !, @, #, $, %, ^, &, *, () for jumping to processes
			processShortcuts := map[string]int{
				"!": 0, "@": 1, "#": 2, "$": 3, "%": 4,
				"^": 5, "&": 6, "*": 7, "(": 8,
			}
			if processIndex, ok := processShortcuts[key]; ok {
				if processIndex < len(m.runningOrder) {
					processKey := m.runningOrder[processIndex]
					if rp, exists := m.runningProcesses[processKey]; exists && rp.Process != nil {
						m.serverProcess = rp.Process
						m.activeLogProcess = rp
						m.outputOffset = 0
						m.state = StateProcessLogs
						return m, nil
					}
				}
			}
		}
	}

	return m, nil
}

func (m Model) handleMenuSelection(item menu.MenuItem) (tea.Model, tea.Cmd) {
	switch item.Type {
	case menu.MenuTypeSubmenu:
		// Navigate to submenu
		submenu := menu.BuildSubmenu(item, m.config)
		m.menuStack = append(m.menuStack, submenu)
		m.currentMenu = submenu
		return m, nil

	case menu.MenuTypeRunAction:
		// Check for port conflicts before starting
		// Extract expected port from command/args if possible
		expectedPorts := []string{"42069", "6969", "1420"} // Common dev ports

		var portConflictMsg string
		for _, port := range expectedPorts {
			inUse, msg, err := kill.CheckPort(port)
			if err != nil {
				// If check fails, continue anyway
				continue
			}
			if inUse {
				portConflictMsg = msg
				break
			}
		}

		if portConflictMsg != "" {
			m.statusState = StatusLevelError
			m.statusMessage = formatStatusMessage("[warn]", fmt.Sprintf("%s\nUse 'Kill Dev Processes' to free ports", portConflictMsg))
			return m, nil
		}

		// Start server
		m.state = StateRunning
		m.statusMessage = ""
		m.outputOffset = 0
		m.processOutput = make([]string, 0) // Clear previous output
		proc := process.NewServerProcess(
			item.Action.Command,
			item.Action.Args,
			item.Action.WorkDir,
		)
		m.serverProcess = proc

		// Track running process
		processKey := m.newProcessKey(item.Name)
		rp := &RunningProcess{
			Key:     processKey,
			Name:    item.Name,
			Process: proc,
			WorkDir: item.Action.WorkDir,
		}
		if m.loggingEnabled {
			if logPath, err := m.enableProcessLogging(proc, item.Name); err == nil {
				rp.LogFile = logPath
			} else {
				m.statusState = StatusLevelError
				m.statusMessage = formatStatusMessage("[error]", fmt.Sprintf("Failed to enable logging: %v", err))
			}
		}
		m.trackRunningProcess(processKey, rp)

		return m, process.StartServerProcess(m.serverProcess)

	case menu.MenuTypeBuildAction:
		// Start build
		m.state = StateBuilding
		m.statusMessage = ""
		m.processOutput = make([]string, 0) // Clear previous output
		m.buildProcess = process.NewBuildProcess(
			item.Action.Command,
			item.Action.Args,
			item.Action.WorkDir,
			item.Name,
		)
		return m, process.StartBuildProcess(m.buildProcess)

	case menu.MenuTypeDeployAction:
		// Start deploy
		m.state = StateDeploying
		m.statusMessage = ""
		m.processOutput = make([]string, 0) // Clear previous output
		m.buildProcess = process.NewBuildProcess(
			item.Action.Command,
			item.Action.Args,
			item.Action.WorkDir,
			item.Name,
		)
		return m, process.StartBuildProcess(m.buildProcess)

	case menu.MenuTypeToolAction:
		// Show directory picker first
		m.pendingTool = &item
		startDir := item.Action.WorkDir
		if startDir == "" {
			startDir = m.config.RootDir
		}
		m.dirPicker = NewDirPickerModel(startDir)
		m.state = StateDirPicker
		return m, m.dirPicker.Init()

	case menu.MenuTypeUtilityAction:
		// Special handling for dashboard
		if item.Name == "View Dashboard" {
			m.state = StateProcessDashboard
			return m, nil
		}

		if item.UtilityAction == nil {
			m.statusState = StatusLevelError
			m.statusMessage = formatStatusMessage("[error]", "No action defined for this item")
			return m, nil
		}

		result, err := item.UtilityAction()
		if err != nil {
			m.statusState = StatusLevelError
			m.statusMessage = formatStatusMessage("[error]", err.Error())
			return m, nil
		}

		m.statusState = StatusLevelSuccess
		m.statusMessage = formatStatusMessage("[ok]", result)
		return m, nil
	case menu.MenuTypeDockerLogs:
		if item.Action == nil {
			m.statusState = StatusLevelError
			m.statusMessage = formatStatusMessage("[error]", "No docker logs command configured")
			return m, nil
		}

		m.state = StateDockerLogs
		m.statusMessage = ""
		m.outputOffset = 0
		m.processOutput = make([]string, 0)
		m.serverProcess = process.NewServerProcess(
			item.Action.Command,
			item.Action.Args,
			item.Action.WorkDir,
		)
		m.refreshDockerStatus()

		return m, process.StartServerProcess(m.serverProcess)

	case menu.MenuTypeSettings:
		m.state = StateSettings
		m.settingsCursor = 0
		// Find current theme in the list
		themes := theme.AvailableThemes()
		for i, t := range themes {
			if t.Name == m.currentTheme.Name {
				m.settingsCursor = i
				break
			}
		}
		return m, nil

	case menu.MenuTypeConfigView:
		m.state = StateConfigView
		return m, nil

	case menu.MenuTypeConfigEdit:
		m.state = StateConfigEdit
		return m, nil

	case menu.MenuTypeConfigAdd:
		m.state = StateConfigAdd
		m.configAddForm = newConfigAddForm()
		return m, nil

	case menu.MenuTypeConfigReset:
		if err := config.ResetUserConfig(); err != nil {
			m.statusState = StatusLevelError
			m.statusMessage = formatStatusMessage("[error]", fmt.Sprintf("Failed to reset config: %v", err))
		} else {
			m.statusState = StatusLevelSuccess
			m.statusMessage = formatStatusMessage("[ok]", "Configuration reset to defaults. Backup created.")
		}
		return m, nil

	case menu.MenuTypeExit:
		return m, tea.Quit
	}

	return m, nil
}

func (m Model) updateRunning(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			if m.serverProcess != nil {
				m.serverProcess.Stop()
				// The ServerExitedMsg will handle cleanup
			}
			m.state = StateMenu
			return m, nil

		case "o", "O":
			if m.serverProcess != nil && m.serverProcess.GetPort() != "" {
				cmds = append(cmds, commands.OpenBrowser(m.serverProcess.GetPort()))
			}

		case "r", "R":
			if m.serverProcess != nil {
				m.serverProcess.Stop()
				m.serverProcess = process.NewServerProcess(
					m.serverProcess.Command,
					m.serverProcess.Args,
					m.serverProcess.WorkDir,
				)
				m.processOutput = make([]string, 0) // Clear output
				cmds = append(cmds, process.StartServerProcess(m.serverProcess))
			}

		case "p", "P":
			if m.serverProcess != nil {
				cmds = append(cmds, commands.PromptInstallPackage("bun", m.serverProcess.WorkDir))
			}

		case "g", "G":
			cmds = append(cmds, commands.OpenGitHubRepo(m.config.GitHubRepo))
		case "b", "B":
			if m.serverProcess != nil {
				if _, rp := m.runningProcessFor(m.serverProcess); rp != nil {
					rp.Detached = true
				}
				m.serverProcess = nil
				m.state = StateMenu
				m.statusState = StatusLevelInfo
				m.statusMessage = formatStatusMessage("[info]", "Process running in background. Use Dashboard to manage it.")
				return m, nil
			}

		case "h", "H", "?":
			m.showHelp = !m.showHelp
			return m, nil

		case "up", "k":
			if m.outputOffset > 0 {
				m.outputOffset--
			}
			return m, nil

		case "down", "j":
			m.outputOffset++
			return m, nil

		case "home":
			m.outputOffset = 0
			return m, nil

		case "/":
			return m, commands.PromptFilter()

		case "t", "T":
			// Enter terminal mode
			m.state = StateTerminal
			m.terminalInput = ""
			m.terminalOutput = make([]string, 0)
			return m, nil

		case "a", "A":
			// Enter AI mode selection
			m.state = StateAI
			m.aiModeChoice = 0
			return m, nil
		}

	case process.ServerOutputMsg:
		if m.serverProcess != nil {
			m.addProcessOutput(msg.Line)
			m.serverProcess.DetectAndSetPort(msg.Line)
		}

	case process.ServerExitedMsg:
		m.statusState = StatusLevelInfo
		if msg.Err != nil {
			m.statusMessage = formatStatusMessage("[info]", fmt.Sprintf("Process exited: %v", msg.Err))
		} else {
			m.statusMessage = formatStatusMessage("[info]", "Process exited")
		}
		m.serverProcess = nil

	case process.ServerErrorMsg:
		if m.serverProcess != nil {
			line := fmt.Sprintf("[error] %v", msg.Err)
			m.addProcessOutput(line)
			m.statusState = StatusLevelError
			m.statusMessage = formatStatusMessage("[error]", fmt.Sprintf("Process error: %v", msg.Err))
		}

	case commands.FilterUpdateMsg:
		m.outputFilter = strings.TrimSpace(string(msg))
		m.outputOffset = 0
		if m.outputFilter != "" {
			m.statusState = StatusLevelInfo
			m.statusMessage = formatStatusMessage("[info]", fmt.Sprintf("Output filtered by \"%s\"", m.outputFilter))
		} else {
			m.statusMessage = ""
		}
		return m, nil
	}

	return m, tea.Batch(cmds...)
}

func (m Model) updateDockerLogs(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc", "backspace":
			if m.serverProcess != nil {
				m.serverProcess.Stop()
			}
			m.serverProcess = nil
			m.state = StateMenu
			return m, nil

		case "s", "S":
			m.refreshDockerStatus()
			return m, nil

		case "up", "k":
			if m.outputOffset > 0 {
				m.outputOffset--
			}
			return m, nil

		case "down", "j":
			m.outputOffset++
			return m, nil

		case "home":
			m.outputOffset = 0
			return m, nil

		case "/":
			return m, commands.PromptFilter()
		}

	case process.ServerOutputMsg:
		if m.serverProcess != nil {
			m.addProcessOutput(msg.Line)
		}

	case process.ServerExitedMsg:
		m.serverProcess = nil
		m.state = StateMenu
		m.statusState = StatusLevelInfo
		if msg.Err != nil {
			m.statusMessage = formatStatusMessage("[info]", fmt.Sprintf("Log stream ended: %v", msg.Err))
		} else {
			m.statusMessage = formatStatusMessage("[info]", "Log stream ended")
		}
		return m, nil

	case process.ServerErrorMsg:
		if m.serverProcess != nil {
			line := fmt.Sprintf("[error] %v", msg.Err)
			m.addProcessOutput(line)
			m.statusState = StatusLevelError
			m.statusMessage = formatStatusMessage("[error]", fmt.Sprintf("Docker logs error: %v", msg.Err))
		}

	case commands.FilterUpdateMsg:
		m.outputFilter = strings.TrimSpace(string(msg))
		m.outputOffset = 0
		if m.outputFilter != "" {
			m.statusState = StatusLevelInfo
			m.statusMessage = formatStatusMessage("[info]", fmt.Sprintf("Output filtered by \"%s\"", m.outputFilter))
		} else {
			m.statusMessage = ""
		}
		return m, nil
	}

	return m, tea.Batch(cmds...)
}

func (m Model) updateProcessLogs(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.activeLogProcess == nil || m.activeLogProcess.Process == nil {
		m.state = StateProcessDashboard
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc", "backspace":
			m.activeLogProcess = nil
			m.state = StateProcessDashboard
			return m, nil

		case "up", "k":
			if m.outputOffset > 0 {
				m.outputOffset--
			}
			return m, nil

		case "down", "j":
			m.outputOffset++
			return m, nil

		case "home":
			m.outputOffset = 0
			return m, nil

		case "r", "R":
			if cmd := m.restartRunningProcess(m.activeLogProcess); cmd != nil {
				return m, cmd
			}

		case "x", "X", "s", "S":
			m.stopRunningProcess(m.activeLogProcess)
			return m, nil

		case "/":
			return m, commands.PromptFilter()
		}

	case commands.FilterUpdateMsg:
		m.outputFilter = strings.TrimSpace(string(msg))
		m.outputOffset = 0
		if m.outputFilter != "" {
			m.statusState = StatusLevelInfo
			m.statusMessage = formatStatusMessage("[info]", fmt.Sprintf("Output filtered by \"%s\"", m.outputFilter))
		} else {
			m.statusMessage = ""
		}
		return m, nil
	}

	return m, nil
}

func (m Model) updateBuilding(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case process.BuildOutputMsg:
		if m.buildProcess != nil {
			m.buildProcess.AddOutput(msg.Line)
			m.addProcessOutput(msg.Line)
			cmds = append(cmds, process.ReadBuildPipeCmd(msg.Pipe)) // Continue streaming
		}

	case process.BuildExitedMsg:
		if msg.Err != nil {
			m.statusMessage = formatStatusMessage("[error]", fmt.Sprintf("Build failed: %v", msg.Err))
			// Wait longer on error so user can see the message
			cmds = append(cmds, tea.Tick(time.Second*3, func(t time.Time) tea.Msg {
				return process.ReturnToMenuMsg{}
			}))
		} else {
			m.statusMessage = formatStatusMessage("[ok]", "Build complete!")
			cmds = append(cmds, tea.Tick(time.Second*2, func(t time.Time) tea.Msg {
				return process.ReturnToMenuMsg{}
			}))
		}
		m.buildProcess = nil

	case process.ReturnToMenuMsg:
		m.state = StateMenu
		m.buildProcess = nil
		return m, nil

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			if m.buildProcess != nil {
				m.buildProcess.Stop()
			}
			m.state = StateMenu
			m.buildProcess = nil
			return m, nil
		}
	}

	return m, tea.Batch(cmds...)
}

func (m Model) updateDeploying(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Same logic as building
	return m.updateBuilding(msg)
}

func (m Model) updateDirPicker(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.dirPicker == nil {
		return m, nil
	}

	var cmd tea.Cmd
	updatedPicker, cmd := m.dirPicker.Update(msg)
	m.dirPicker = &updatedPicker

	if m.dirPicker.done {
		if m.dirPicker.selectedDir != "" && m.pendingTool != nil {
			// Start tool with selected directory
			m.state = StateToolRunning
			m.statusMessage = ""
			m.serverProcess = process.NewServerProcess(
				m.pendingTool.Action.Command,
				m.pendingTool.Action.Args,
				m.dirPicker.selectedDir,
			)
			m.pendingTool = nil
			m.dirPicker = nil
			return m, process.StartServerProcess(m.serverProcess)
		} else {
			// Cancelled, return to menu
			m.state = StateMenu
			m.dirPicker = nil
			m.pendingTool = nil
			return m, nil
		}
	}

	return m, cmd
}

func (m Model) updateToolRunning(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			if m.serverProcess != nil {
				m.serverProcess.Stop()
				m.removeRunningProcessByProcess(m.serverProcess)
			}
			m.state = StateMenu
			m.serverProcess = nil
			return m, nil

		case "r", "R":
			if m.serverProcess != nil {
				m.serverProcess.Stop()
				m.serverProcess = process.NewServerProcess(
					m.serverProcess.Command,
					m.serverProcess.Args,
					m.serverProcess.WorkDir,
				)
				m.outputOffset = 0 // Reset scroll on restart
				return m, process.StartServerProcess(m.serverProcess)
			}

		case "h", "H", "?":
			m.showHelp = !m.showHelp
			return m, nil

		case "up", "k":
			if m.outputOffset > 0 {
				m.outputOffset--
			}
			return m, nil

		case "down", "j":
			m.outputOffset++
			return m, nil

		case "home":
			m.outputOffset = 0
			return m, nil

		case "/":
			return m, commands.PromptFilter()
		}

	case process.ServerOutputMsg:
		if m.serverProcess != nil {
			m.addProcessOutput(msg.Line)
			m.serverProcess.AddOutput(msg.Line)
		}
		return m, nil

	case process.ServerErrorMsg:
		if m.serverProcess != nil {
			line := fmt.Sprintf("[error] %v", msg.Err)
			m.addProcessOutput(line)
			m.serverProcess.AddOutput(line)
			m.statusState = StatusLevelError
			m.statusMessage = formatStatusMessage("[error]", fmt.Sprintf("Tool error: %v", msg.Err))
		}
		return m, nil

	case commands.FilterUpdateMsg:
		m.outputFilter = strings.TrimSpace(string(msg))
		m.outputOffset = 0
		if m.outputFilter != "" {
			m.statusState = StatusLevelInfo
			m.statusMessage = formatStatusMessage("[info]", fmt.Sprintf("Output filtered by \"%s\"", m.outputFilter))
		} else {
			m.statusMessage = ""
		}
		return m, nil
	}

	return m, nil
}

func (m Model) updateHelp(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "h", "H", "?", "q", "esc":
			m.showHelp = false
			m.state = StateMenu
			return m, nil
		}
	}
	return m, nil
}

func (m Model) updateProcessDashboard(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "backspace":
			m.state = StateMenu
			return m, nil

		case "up", "k":
			if m.dashboardCursor > 0 {
				m.dashboardCursor--
			}
			return m, nil

		case "down", "j":
			if m.dashboardCursor < len(m.runningOrder)-1 {
				m.dashboardCursor++
			}
			return m, nil

		case "enter", "l", "L":
			if rp := m.getDashboardSelection(); rp != nil {
				m.activeLogProcess = rp
				m.state = StateProcessLogs
				m.outputOffset = 0
				m.outputFilter = ""
				return m, nil
			}

		case "r", "R":
			if rp := m.getDashboardSelection(); rp != nil {
				if cmd := m.restartRunningProcess(rp); cmd != nil {
					return m, cmd
				}
			}

		case "x", "X":
			if rp := m.getDashboardSelection(); rp != nil {
				m.stopRunningProcess(rp)
				return m, nil
			}

		case "S":
			for _, proc := range m.runningProcesses {
				if proc.Process != nil {
					proc.Process.Stop()
				}
			}
			m.statusState = StatusLevelSuccess
			m.statusMessage = formatStatusMessage("[ok]", "Stopping all processes...")
			return m, nil
		}
	}
	return m, nil
}

func (m Model) updateSettings(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc":
			m.state = StateMenu
			return m, nil

		case "up", "k":
			if m.settingsCursor > 0 {
				m.settingsCursor--
			}
			return m, nil

		case "down", "j":
			themes := theme.AvailableThemes()
			if m.settingsCursor < len(themes)-1 {
				m.settingsCursor++
			}
			return m, nil

		case "enter", " ":
			// Apply selected theme
			themes := theme.AvailableThemes()
			if m.settingsCursor >= 0 && m.settingsCursor < len(themes) {
				selectedTheme := themes[m.settingsCursor]
				m.currentTheme = selectedTheme
				m.preferences.Theme = string(selectedTheme.Name)

				// Optimistically update status and save in background
				m.statusState = StatusLevelSuccess
				m.statusMessage = formatStatusMessage("[ok]", fmt.Sprintf("Theme changed to %s", selectedTheme.DisplayName))

				// Rebuild styles with new theme
				RebuildStyles(m.currentTheme)

				return m, config.SavePreferencesCmd(m.config.RootDir, *m.preferences)
			}

		case "l", "L":
			m.loggingEnabled = !m.loggingEnabled
			m.preferences.PersistentLogs = m.loggingEnabled
			state := "disabled"
			if m.loggingEnabled {
				state = "enabled"
			}
			m.statusState = StatusLevelSuccess
			m.statusMessage = formatStatusMessage("[ok]", fmt.Sprintf("Persistent logs %s", state))
			return m, config.SavePreferencesCmd(m.config.RootDir, *m.preferences)

		default:
			// Number key selection
			if len(msg.String()) == 1 && msg.String()[0] >= '1' && msg.String()[0] <= '9' {
				index := int(msg.String()[0]-'0') - 1
				themes := theme.AvailableThemes()
				if index >= 0 && index < len(themes) {
					m.settingsCursor = index
					// Auto-apply on number selection
					selectedTheme := themes[index]
					m.currentTheme = selectedTheme
					m.preferences.Theme = string(selectedTheme.Name)

					// Optimistically update status and save in background
					m.statusState = StatusLevelSuccess
					m.statusMessage = formatStatusMessage("[ok]", fmt.Sprintf("Theme changed to %s", selectedTheme.DisplayName))

					// Rebuild styles with new theme
					RebuildStyles(m.currentTheme)

					return m, config.SavePreferencesCmd(m.config.RootDir, *m.preferences)
				}
			}
		}
	}
	return m, nil
}

func (m Model) View() string {
	var content string

	switch m.state {
	case StateMenu:
		content = m.viewMenu()
	case StateRunning:
		content = m.viewRunning()
	case StateBuilding:
		content = m.viewBuilding()
	case StateDeploying:
		content = m.viewDeploying()
	case StateToolRunning:
		content = m.viewTool()
	case StateDirPicker:
		if m.dirPicker != nil {
			return m.dirPicker.View() // Don't add status bar to dir picker
		}
		return ""
	case StateHelp:
		content = m.viewHelp()
	case StateProcessDashboard:
		content = m.viewProcessDashboard()
	case StateSettings:
		content = m.viewSettings()
	case StateDockerLogs:
		content = m.viewDockerLogs()
	case StateProcessLogs:
		content = m.viewProcessLogs()
	case StateTerminal:
		content = m.viewTerminal()
	case StateAI:
		content = m.viewAI()
	case StateConfigView:
		content = m.viewConfigView()
	case StateConfigEdit:
		content = m.viewConfigEdit()
	case StateConfigAdd:
		content = m.viewConfigAdd()
	default:
		return ""
	}

	// Add process status bar at the bottom for menu and help states
	if m.state == StateMenu || m.state == StateHelp {
		statusBar := m.renderProcessStatusBar()
		if statusBar != "" {
			content = content + "\n" + statusBar
		}
	}

	return content
}

func (m *Model) handleServerOutput(msg process.ServerOutputMsg) tea.Cmd {
	if msg.Process != nil {
		msg.Process.AddOutput(msg.Line)
		msg.Process.DetectAndSetPort(msg.Line)
		if _, rp := m.runningProcessFor(msg.Process); rp != nil {
			rp.Port = msg.Process.GetPort()
		}
	}
	if msg.Process != nil && msg.Pipe != nil {
		return process.ReadPipeCmd(msg.Process, msg.Pipe)
	}
	return nil
}

func (m *Model) handleServerExit(msg process.ServerExitedMsg) {
	if msg.Process == nil {
		return
	}

	if key, rp := m.runningProcessFor(msg.Process); rp != nil {
		m.removeRunningProcessByKey(key)
	}

	if m.state == StateProcessLogs && m.activeLogProcess != nil && m.activeLogProcess.Process == msg.Process {
		m.activeLogProcess = nil
		m.state = StateProcessDashboard
		if msg.Err != nil {
			m.statusState = StatusLevelInfo
			m.statusMessage = formatStatusMessage("[info]", fmt.Sprintf("Process exited: %v", msg.Err))
		} else {
			m.statusState = StatusLevelInfo
			m.statusMessage = formatStatusMessage("[info]", "Process exited")
		}
	}
}

func (m *Model) handleServerError(msg process.ServerErrorMsg) {
	if msg.Process == nil || msg.Err == nil {
		return
	}
	msg.Process.AddOutput(fmt.Sprintf("[error] %v", msg.Err))
	m.statusState = StatusLevelError
	m.statusMessage = formatStatusMessage("[error]", fmt.Sprintf("Process error: %v", msg.Err))
}

func (m *Model) runningProcessFor(sp *process.ServerProcess) (string, *RunningProcess) {
	if sp == nil {
		return "", nil
	}
	m.processesMu.RLock()
	defer m.processesMu.RUnlock()
	for key, rp := range m.runningProcesses {
		if rp.Process == sp {
			return key, rp
		}
	}
	return "", nil
}

func (m *Model) trackRunningProcess(key string, rp *RunningProcess) {
	m.processesMu.Lock()
	defer m.processesMu.Unlock()
	m.runningProcesses[key] = rp
	m.runningOrder = append(m.runningOrder, key)
	m.clampDashboardCursor()
}

func (m *Model) removeRunningProcessByKey(key string) {
	if key == "" {
		return
	}
	m.processesMu.Lock()
	defer m.processesMu.Unlock()
	delete(m.runningProcesses, key)

	filtered := make([]string, 0, len(m.runningOrder))
	for _, existing := range m.runningOrder {
		if existing != key {
			filtered = append(filtered, existing)
		}
	}
	m.runningOrder = filtered
	m.clampDashboardCursor()
}

func (m *Model) removeRunningProcessByProcess(sp *process.ServerProcess) {
	if key, rp := m.runningProcessFor(sp); rp != nil {
		m.removeRunningProcessByKey(key)
	}
}

func (m *Model) clampDashboardCursor() {
	if len(m.runningOrder) == 0 {
		m.dashboardCursor = 0
		return
	}
	if m.dashboardCursor >= len(m.runningOrder) {
		m.dashboardCursor = len(m.runningOrder) - 1
	}
	if m.dashboardCursor < 0 {
		m.dashboardCursor = 0
	}
}

func (m *Model) newProcessKey(name string) string {
	safe := sanitizeName(name)
	return fmt.Sprintf("%s#%d", safe, time.Now().UnixNano())
}

func sanitizeName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return "process"
	}
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-' || r == '.':
			b.WriteRune(r)
		case r == ' ' || r == '_' || r == '/':
			b.WriteRune('-')
		}
	}
	result := strings.Trim(b.String(), "-")
	if result == "" {
		return "process"
	}
	return result
}

func (m *Model) enableProcessLogging(proc *process.ServerProcess, displayName string) (string, error) {
	logDir := filepath.Join(m.config.RootDir, ".servo", "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return "", err
	}
	filename := fmt.Sprintf("%s-%s.log", sanitizeName(displayName), time.Now().Format("20060102-150405"))
	path := filepath.Join(logDir, filename)
	if err := proc.EnableFileLogging(path); err != nil {
		return "", err
	}
	return path, nil
}

func (m *Model) getDashboardSelection() *RunningProcess {
	m.processesMu.RLock()
	defer m.processesMu.RUnlock()
	if len(m.runningOrder) == 0 || m.dashboardCursor < 0 || m.dashboardCursor >= len(m.runningOrder) {
		return nil
	}
	key := m.runningOrder[m.dashboardCursor]
	return m.runningProcesses[key]
}

func (m *Model) restartRunningProcess(rp *RunningProcess) tea.Cmd {
	if rp == nil || rp.Process == nil {
		return nil
	}

	rp.Process.Stop()
	newProc := process.NewServerProcess(rp.Process.Command, rp.Process.Args, rp.Process.WorkDir)
	rp.Process = newProc
	rp.Port = ""
	rp.Detached = false
	if m.loggingEnabled {
		if logPath, err := m.enableProcessLogging(newProc, rp.Name); err == nil {
			rp.LogFile = logPath
		} else {
			m.statusState = StatusLevelError
			m.statusMessage = formatStatusMessage("[error]", fmt.Sprintf("Failed to enable logging: %v", err))
		}
	} else {
		rp.LogFile = ""
	}
	return process.StartServerProcess(newProc)
}

func (m *Model) stopRunningProcess(rp *RunningProcess) {
	if rp == nil || rp.Process == nil {
		return
	}
	rp.Process.Stop()
	m.statusState = StatusLevelInfo
	m.statusMessage = formatStatusMessage("[info]", fmt.Sprintf("Stopping %s...", rp.Name))
}

func formatStatusMessage(prefix string, message string) string {
	msg := strings.TrimSpace(message)
	if msg == "" {
		return prefix
	}

	lines := strings.Split(msg, "\n")
	lines[0] = fmt.Sprintf("%s %s", prefix, strings.TrimSpace(lines[0]))
	for i := 1; i < len(lines); i++ {
		lines[i] = fmt.Sprintf("  %s", strings.TrimSpace(lines[i]))
	}

	return strings.Join(lines, "\n")
}

// setStatusMessage sets a status message with the given level
func (m *Model) setStatusMessage(message string, level StatusLevel) {
	m.statusMessage = message
	m.statusState = level
}

// clearStatusMessageAfter returns a command that clears the status message after the given duration
func (m *Model) clearStatusMessageAfter(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg {
		return clearStatusMessageMsg{}
	})
}

func (m *Model) clampOutputOffset(maxLines int) {
	if m.outputOffset < 0 {
		m.outputOffset = 0
	}
	if maxLines > 0 && m.outputOffset >= maxLines {
		m.outputOffset = maxLines - 1
	}
}

func (m *Model) addProcessOutput(line string) {
	const maxOutputLines = 1000
	m.addProcessOutput(line)
	if len(m.processOutput) > maxOutputLines {
		// Keep only the last maxOutputLines lines
		m.processOutput = m.processOutput[len(m.processOutput)-maxOutputLines:]
	}
}

func (m *Model) refreshDockerStatus() {
	if !m.config.HasDocker {
		m.dockerStatus = []string{"No docker compose file detected."}
		return
	}

	if !docker.DockerAvailable() {
		m.dockerStatus = []string{"Docker is not installed or not running."}
		m.statusState = StatusLevelError
		m.statusMessage = formatStatusMessage("[error]", "Docker is not available. Please install Docker and ensure the daemon is running.")
		return
	}

	if !docker.DockerComposeAvailable() {
		m.dockerStatus = []string{"Docker Compose is not available."}
		m.statusState = StatusLevelError
		m.statusMessage = formatStatusMessage("[error]", "Docker Compose is not available. Please install Docker Compose.")
		return
	}

	lines, err := docker.ComposeStatus(m.config.RootDir)
	if len(lines) == 0 {
		lines = []string{"No docker compose services are running.", "Use Start to launch containers."}
	}

	if err != nil {
		lines = append(lines, fmt.Sprintf("Error: %v", err))
		m.statusState = StatusLevelError
		m.statusMessage = formatStatusMessage("[error]", err.Error())
	}

	m.dockerStatus = lines
}

// clearStatusMessageMsg is a message to clear the status message
type clearStatusMessageMsg struct{}
