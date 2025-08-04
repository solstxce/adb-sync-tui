package tui

import (
    "sync"
    "time"
    "github.com/charmbracelet/bubbles/progress"
    "github.com/charmbracelet/bubbles/viewport"
    tea "github.com/charmbracelet/bubbletea"
    "github.com/solstxce/adb-sync-tui/adb"
)

type FileStatus struct {
    Path      string
    Status    string // "processing", "completed", "error"
    Error     string
    Timestamp time.Time
}

type Model struct {
    // UI Components
    progress     progress.Model
    viewport     viewport.Model
    
    // State
    files        []FileStatus
    deviceInfo   *adb.DeviceInfo
    currentFile  string
    totalFiles   int
    processedFiles int
    
    // UI dimensions
    width        int
    height       int
    
    // Threading
    mu           sync.RWMutex
    
    // Status
    syncing      bool
    quitting     bool
}

type TickMsg time.Time
type FileFoundMsg string
type FileProcessedMsg FileStatus
type DeviceInfoMsg *adb.DeviceInfo
type SyncCompleteMsg struct{}
type ErrorMsg string

func NewModel() *Model {
    p := progress.New(progress.WithDefaultGradient())
    vp := viewport.New(0, 0)
    
    m := &Model{
        progress: p,
        viewport: vp,
        files:    make([]FileStatus, 0),
    }
    
    return m
}

func (m *Model) Init() tea.Cmd {
    return tea.Batch(
        m.tickCmd(),
        m.fetchDeviceInfoCmd(),
        m.startSyncCmd(),
    )
}

func (m *Model) tickCmd() tea.Cmd {
    return tea.Tick(time.Millisecond*100, func(t time.Time) tea.Msg {
        return TickMsg(t)
    })
}

func (m *Model) fetchDeviceInfoCmd() tea.Cmd {
    return func() tea.Msg {
        info, err := adb.GetDeviceInfo()
        if err != nil {
            return ErrorMsg("Failed to get device info: " + err.Error())
        }
        return DeviceInfoMsg(info)
    }
}

func (m *Model) startSyncCmd() tea.Cmd {
    return func() tea.Msg {
        // Start file discovery and sync in background
        go m.runSync()
        return nil
    }
}

func (m *Model) runSync() {
    m.syncing = true
    defer func() { m.syncing = false }()
    
    // Start file walking
    files, err := adb.WalkFiles("/sdcard/Android/media/com.whatsapp/")
    if err != nil {
        return
    }
    
    m.mu.Lock()
    m.totalFiles = len(files)
    m.mu.Unlock()
    
    // Process files
    for _, file := range files {
        if m.quitting {
            break
        }
        
        m.mu.Lock()
        m.currentFile = file
        m.mu.Unlock()
        
        // Update UI with current file
        status := FileStatus{
            Path:      file,
            Status:    "processing",
            Timestamp: time.Now(),
        }
        
        m.mu.Lock()
        m.files = append(m.files, status)
        m.mu.Unlock()
        
        // Attempt to sync file
        err := adb.PullFile(file, "./synced/")
        
        m.mu.Lock()
        if err != nil {
            m.files[len(m.files)-1].Status = "error"
            m.files[len(m.files)-1].Error = err.Error()
        } else {
            m.files[len(m.files)-1].Status = "completed"
        }
        m.processedFiles++
        m.mu.Unlock()
        
        time.Sleep(time.Millisecond * 50) // Small delay for UI updates
    }
}

func (m *Model) AddFile(status FileStatus) {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.files = append(m.files, status)
}

func (m *Model) GetProgress() float64 {
    m.mu.RLock()
    defer m.mu.RUnlock()
    
    if m.totalFiles == 0 {
        return 0
    }
    return float64(m.processedFiles) / float64(m.totalFiles)
}
