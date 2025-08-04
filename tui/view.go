package tui

import (
    "fmt"
    "strings"
    "github.com/charmbracelet/lipgloss"
)

var (
    titleStyle = lipgloss.NewStyle().
        Bold(true).
        Foreground(lipgloss.Color("15")).
        Background(lipgloss.Color("62")).
        Padding(0, 1)
        
    progressBarStyle = lipgloss.NewStyle().
        Padding(0, 1)
        
    fileListStyle = lipgloss.NewStyle().
        Border(lipgloss.RoundedBorder()).
        BorderForeground(lipgloss.Color("62")).
        Padding(1)
        
    rightPanelStyle = lipgloss.NewStyle().
        Border(lipgloss.RoundedBorder()).
        BorderForeground(lipgloss.Color("62")).
        Padding(1).
        Width(25)
        
    phoneStyle = lipgloss.NewStyle().
        Border(lipgloss.ThickBorder()).
        BorderForeground(lipgloss.Color("0")).
        Background(lipgloss.Color("4")).
        Align(lipgloss.Center).
        Width(15).
        Height(8)
        
    processingStyle = lipgloss.NewStyle().
        Foreground(lipgloss.Color("11")) // Yellow
        
    completedStyle = lipgloss.NewStyle().
        Foreground(lipgloss.Color("10")) // Green
        
    errorStyle = lipgloss.NewStyle().
        Foreground(lipgloss.Color("9")) // Red
        
    deviceInfoStyle = lipgloss.NewStyle().
        Foreground(lipgloss.Color("14")).
        MarginTop(1)
)

func (m *Model) View() string {
    if m.width == 0 {
        return "Loading..."
    }
    
    // Title bar
    title := titleStyle.Render("ADB File Sync")
    
    // Progress bar
    progressBar := progressBarStyle.Render(m.progress.View())
    
    // File list (left side)
    fileListContent := m.viewport.View()
    fileList := fileListStyle.
        Width(m.width - 30).
        Height(m.height - 6).
        Render(fileListContent)
    
    // Right panel
    rightPanel := m.renderRightPanel()
    
    // Layout
    topSection := lipgloss.JoinVertical(lipgloss.Left,
        title,
        progressBar,
    )
    
    bottomSection := lipgloss.JoinHorizontal(lipgloss.Top,
        fileList,
        rightPanel,
    )
    
    return lipgloss.JoinVertical(lipgloss.Left,
        topSection,
        bottomSection,
    )
}

func (m *Model) renderRightPanel() string {
    // Phone ASCII art
    phoneArt := phoneStyle.Render(strings.Join([]string{
        "┌─────────┐",
        "│         │",
        "│  📱     │",
        "│         │",
        "│ Android │",
        "│         │",
        "└─────────┘",
    }, "\n"))
    
    // Device info
    var deviceInfoText string
    if m.deviceInfo != nil {
        deviceInfoText = deviceInfoStyle.Render(fmt.Sprintf(
            "Android: %s\n\nStorage:\n%s / %s\n\nDevice:\n%s\n%s",
            m.deviceInfo.AndroidVersion,
            m.deviceInfo.UsedStorage,
            m.deviceInfo.TotalStorage,
            m.deviceInfo.Manufacturer,
            m.deviceInfo.Model,
        ))
    } else {
        deviceInfoText = deviceInfoStyle.Render("Loading device info...")
    }
    
    content := lipgloss.JoinVertical(lipgloss.Center,
        phoneArt,
        deviceInfoText,
    )
    
    return rightPanelStyle.Render(content)
}

func (m *Model) renderFileList() string {
    m.mu.RLock()
    defer m.mu.RUnlock()
    
    if len(m.files) == 0 {
        return "Discovering files..."
    }
    
    var lines []string
    for _, file := range m.files {
        var line string
        timestamp := file.Timestamp.Format("15:04:05")
        
        switch file.Status {
        case "processing":
            line = processingStyle.Render(fmt.Sprintf("[%s] Processing: %s", timestamp, file.Path))
        case "completed":
            line = completedStyle.Render(fmt.Sprintf("[%s] ✓ Completed: %s", timestamp, file.Path))
        case "error":
            line = errorStyle.Render(fmt.Sprintf("[%s] ✗ Could not read file: %s - %s", timestamp, file.Path, file.Error))
        }
        
        lines = append(lines, line)
    }
    
    return strings.Join(lines, "\n")
}
