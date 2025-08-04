package adb

import (
    "os"
    "os/exec"
    "path/filepath"
    "strings"
)

func WalkFiles(remotePath string) ([]string, error) {
    // Use adb to list files recursively
    cmd := exec.Command("adb", "shell", "find", remotePath, "-type", "f", "!", "-name", ".nomedia")
    output, err := cmd.Output()
    if err != nil {
        return nil, err
    }
    
    files := strings.Split(strings.TrimSpace(string(output)), "\n")
    var validFiles []string
    
    for _, file := range files {
        file = strings.TrimSpace(file)
        if file != "" && !strings.Contains(file, ".nomedia") {
            validFiles = append(validFiles, file)
        }
    }
    
    return validFiles, nil
}

func PullFile(remotePath, localDir string) error {
    // Create local directory structure
    localPath := filepath.Join(localDir, filepath.Base(remotePath))
    if err := os.MkdirAll(filepath.Dir(localPath), 0755); err != nil {
        return err
    }
    
    // Pull file using adb
    cmd := exec.Command("adb", "pull", remotePath, localPath)
    return cmd.Run()
}
