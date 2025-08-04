package tui

import (
    "github.com/charmbracelet/bubbles/progress"
    tea "github.com/charmbracelet/bubbletea"
)

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    var cmd tea.Cmd
    var cmds []tea.Cmd

    switch msg := msg.(type) {
    case tea.WindowSizeMsg:
        m.width = msg.Width
        m.height = msg.Height
        m.viewport.Width = msg.Width - 30 // Leave space for right panel
        m.viewport.Height = msg.Height - 5 // Leave space for progress bar and padding
        m.updateViewportContent()
        
    case tea.KeyMsg:
        switch msg.String() {
        case "q", "ctrl+c":
            m.quitting = true
            return m, tea.Quit
        case "r":
            if !m.syncing {
                cmds = append(cmds, m.fetchDeviceInfoCmd())
            }
        case "up", "k":
            m.viewport.LineUp(1)
        case "down", "j":
            m.viewport.LineDown(1)
        case "pgup":
            m.viewport.ViewUp()
        case "pgdown":
            m.viewport.ViewDown()
        }
        
    case TickMsg:
        // Update progress
        progress := m.GetProgress()
        m.progress.SetPercent(progress)
        
        // Update viewport content
        m.updateViewportContent()
        
        // Continue ticking if still syncing
        if m.syncing {
            cmds = append(cmds, m.tickCmd())
        }
        
    case DeviceInfoMsg:
        m.deviceInfo = msg
        
    case ErrorMsg:
        // Handle errors (could add to file list as error entry)
        
    }

    // Update viewport
    m.viewport, cmd = m.viewport.Update(msg)
    cmds = append(cmds, cmd)
    
    // Update progress bar
    progressModel, cmd := m.progress.Update(msg)
    m.progress = progressModel.(progress.Model)
    cmds = append(cmds, cmd)

    return m, tea.Batch(cmds...)
}

func (m *Model) updateViewportContent() {
    content := m.renderFileList()
    m.viewport.SetContent(content)
}
