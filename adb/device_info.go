package adb

import (
    "fmt"
    "os/exec"
    "strings"
    "strconv"
)

type DeviceInfo struct {
    AndroidVersion string
    UsedStorage    string
    TotalStorage   string
    Manufacturer   string
    Model          string
}

func GetDeviceInfo() (*DeviceInfo, error) {
    info := &DeviceInfo{}
    
    // Get Android version
    version, err := runADBCommand("shell", "getprop", "ro.build.version.release")
    if err != nil {
        return nil, err
    }
    info.AndroidVersion = strings.TrimSpace(version)
    
    // Get storage info
    df, err := runADBCommand("shell", "df", "/sdcard")
    if err == nil {
        lines := strings.Split(df, "\n")
        if len(lines) > 1 {
            fields := strings.Fields(lines[1])
            if len(fields) >= 4 {
                total, _ := strconv.ParseInt(fields[1], 10, 64)
                used, _ := strconv.ParseInt(fields[2], 10, 64)
                info.TotalStorage = formatBytes(total * 1024)
                info.UsedStorage = formatBytes(used * 1024)
            }
        }
    }
    
    // Get manufacturer
    manufacturer, err := runADBCommand("shell", "getprop", "ro.product.manufacturer")
    if err == nil {
        info.Manufacturer = strings.TrimSpace(manufacturer)
    }
    
    // Get model
    model, err := runADBCommand("shell", "getprop", "ro.product.model")
    if err == nil {
        info.Model = strings.TrimSpace(model)
    }
    
    return info, nil
}

func runADBCommand(args ...string) (string, error) {
    cmd := exec.Command("adb", args...)
    output, err := cmd.Output()
    return string(output), err
}

func formatBytes(bytes int64) string {
    const unit = 1024
    if bytes < unit {
        return fmt.Sprintf("%d B", bytes)
    }
    div, exp := int64(unit), 0
    for n := bytes / unit; n >= unit; n /= unit {
        div *= unit
        exp++
    }
    return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
