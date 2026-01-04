package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// NodeProject 表示一个 Node.js 项目信息
type NodeProject struct {
	Name            string `json:"name"`       // package.json 中的 name
	FolderName      string `json:"folderName"` // 文件夹名称
	Path            string `json:"path"`
	NodeModulesPath string `json:"nodeModulesPath"`
	LastModified    int64  `json:"lastModified"`
	LastModifiedStr string `json:"lastModifiedStr"`
	DaysAgo         int    `json:"daysAgo"`
	Size            int64  `json:"size"`
	SizeStr         string `json:"sizeStr"`
}

// PackageJSON package.json 结构
type PackageJSON struct {
	Name string `json:"name"`
}

// ScanResult 扫描结果
type ScanResult struct {
	Projects     []NodeProject `json:"projects"`
	Total        int           `json:"total"`
	TotalSize    int64         `json:"totalSize"`
	TotalSizeStr string        `json:"totalSizeStr"`
	Cancelled    bool          `json:"cancelled"`
}

// ScanProgress 扫描进度
type ScanProgress struct {
	CurrentPath    string `json:"currentPath"`
	FoundCount     int    `json:"foundCount"`
	CurrentSize    int64  `json:"currentSize"`
	CurrentSizeStr string `json:"currentSizeStr"`
	IsComplete     bool   `json:"isComplete"`
	IsCancelled    bool   `json:"isCancelled"`
}

// DeleteResult 删除结果
type DeleteResult struct {
	Success      bool   `json:"success"`
	Message      string `json:"message"`
	DeletedCount int    `json:"deletedCount"`
	FreedSize    int64  `json:"freedSize"`
	FreedSizeStr string `json:"freedSizeStr"`
}

// AppConfig 应用配置
type AppConfig struct {
	ScanPaths []string `json:"scanPaths"`
	Language  string   `json:"language"`
}

// 自定义错误：扫描已取消
var errScanCancelled = errors.New("scan cancelled")

// App struct
type App struct {
	ctx        context.Context
	configPath string

	// 扫描控制
	scanMu     sync.Mutex
	scanCtx    context.Context
	scanCancel context.CancelFunc
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.configPath = a.getConfigPath()
}

// getConfigPath 获取配置文件路径
func (a *App) getConfigPath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}
	configDir := filepath.Join(homeDir, ".node_clean")
	os.MkdirAll(configDir, 0755)
	return filepath.Join(configDir, "config.json")
}

// loadConfig 加载配置
func (a *App) loadConfig() AppConfig {
	data, err := os.ReadFile(a.configPath)
	if err != nil {
		return AppConfig{}
	}

	var config AppConfig
	json.Unmarshal(data, &config)
	return config
}

// saveConfig 保存配置
func (a *App) saveConfig(config AppConfig) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(a.configPath, data, 0644)
}

// GetSystemLanguage 获取系统语言
func (a *App) GetSystemLanguage() string {
	lang := os.Getenv("LANG")
	if lang == "" {
		lang = os.Getenv("LANGUAGE")
	}
	if lang == "" {
		lang = os.Getenv("LC_ALL")
	}

	lang = strings.ToLower(lang)
	if strings.HasPrefix(lang, "zh") {
		return "zh"
	}

	return "en"
}

// GetLanguage 获取保存的语言设置
func (a *App) GetLanguage() string {
	config := a.loadConfig()
	if config.Language != "" {
		return config.Language
	}
	return a.GetSystemLanguage()
}

// SetLanguage 设置语言
func (a *App) SetLanguage(lang string) error {
	config := a.loadConfig()
	config.Language = lang
	return a.saveConfig(config)
}

// LoadScanPaths 加载保存的扫描路径
func (a *App) LoadScanPaths() []string {
	config := a.loadConfig()

	var validPaths []string
	for _, p := range config.ScanPaths {
		if _, err := os.Stat(p); err == nil {
			validPaths = append(validPaths, p)
		}
	}

	return validPaths
}

// SaveScanPaths 保存扫描路径
func (a *App) SaveScanPaths(paths []string) error {
	config := a.loadConfig()
	config.ScanPaths = paths
	return a.saveConfig(config)
}

// SelectDirectory 打开目录选择对话框
func (a *App) SelectDirectory() (string, error) {
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Directory",
	})
	if err != nil {
		return "", err
	}
	return dir, nil
}

// OpenInExplorer 在系统文件管理器中打开目录
func (a *App) OpenInExplorer(path string) error {
	var cmd *exec.Cmd

	switch goruntime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("explorer", path)
	default: // linux
		cmd = exec.Command("xdg-open", path)
	}

	return cmd.Start()
}

// OpenURL 在系统默认浏览器中打开 URL
func (a *App) OpenURL(url string) error {
	var cmd *exec.Cmd

	switch goruntime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	default: // linux
		cmd = exec.Command("xdg-open", url)
	}

	return cmd.Start()
}

// ScanDirectories 扫描多个目录中的 node_modules
func (a *App) ScanDirectories(paths []string) ScanResult {
	// 创建可取消的 context
	a.scanMu.Lock()
	a.scanCtx, a.scanCancel = context.WithCancel(context.Background())
	ctx := a.scanCtx
	a.scanMu.Unlock()

	var allProjects []NodeProject
	var mu sync.Mutex
	var totalSize int64
	var cancelled bool

	a.emitProgress("", 0, 0, false, false)

	for _, basePath := range paths {
		err := a.scanDirectoryWithProgress(ctx, basePath, &allProjects, &totalSize, &mu)
		if err == errScanCancelled {
			cancelled = true
			break
		}
	}

	sort.Slice(allProjects, func(i, j int) bool {
		return allProjects[i].DaysAgo > allProjects[j].DaysAgo
	})

	a.emitProgress("", len(allProjects), totalSize, true, cancelled)

	return ScanResult{
		Projects:     allProjects,
		Total:        len(allProjects),
		TotalSize:    totalSize,
		TotalSizeStr: formatSize(totalSize),
		Cancelled:    cancelled,
	}
}

// StopScan 停止扫描
func (a *App) StopScan() {
	a.scanMu.Lock()
	defer a.scanMu.Unlock()

	if a.scanCancel != nil {
		a.scanCancel()
	}
}

// emitProgress 发送扫描进度事件
func (a *App) emitProgress(currentPath string, foundCount int, currentSize int64, isComplete bool, isCancelled bool) {
	runtime.EventsEmit(a.ctx, "scan:progress", ScanProgress{
		CurrentPath:    currentPath,
		FoundCount:     foundCount,
		CurrentSize:    currentSize,
		CurrentSizeStr: formatSize(currentSize),
		IsComplete:     isComplete,
		IsCancelled:    isCancelled,
	})
}

// scanDirectoryWithProgress 扫描单个目录并发送进度
func (a *App) scanDirectoryWithProgress(ctx context.Context, basePath string, allProjects *[]NodeProject, totalSize *int64, mu *sync.Mutex) error {
	if _, err := os.Stat(basePath); os.IsNotExist(err) {
		return nil
	}

	return filepath.Walk(basePath, func(path string, info os.FileInfo, err error) error {
		// 检查是否已取消
		select {
		case <-ctx.Done():
			return errScanCancelled
		default:
		}

		if err != nil {
			return nil
		}

		if info.IsDir() && len(info.Name()) > 0 && info.Name()[0] == '.' {
			return filepath.SkipDir
		}

		if info.IsDir() {
			mu.Lock()
			a.emitProgress(path, len(*allProjects), *totalSize, false, false)
			mu.Unlock()
		}

		if info.IsDir() && info.Name() == "node_modules" {
			projectPath := filepath.Dir(path)
			folderName := filepath.Base(projectPath)

			if filepath.Base(filepath.Dir(projectPath)) == "node_modules" {
				return filepath.SkipDir
			}

			// 从 package.json 读取项目名称
			projectName := a.getProjectName(projectPath)
			if projectName == "" {
				projectName = folderName
			}

			modTime := a.getNodeModulesModTime(path)
			daysAgo := int(time.Since(modTime).Hours() / 24)
			size := a.getDirSize(ctx, path)

			// 检查是否在计算大小时被取消
			select {
			case <-ctx.Done():
				return errScanCancelled
			default:
			}

			project := NodeProject{
				Name:            projectName,
				FolderName:      folderName,
				Path:            projectPath,
				NodeModulesPath: path,
				LastModified:    modTime.UnixMilli(),
				LastModifiedStr: modTime.Format("2006-01-02 15:04"),
				DaysAgo:         daysAgo,
				Size:            size,
				SizeStr:         formatSize(size),
			}

			mu.Lock()
			*allProjects = append(*allProjects, project)
			*totalSize += size
			a.emitProgress(path, len(*allProjects), *totalSize, false, false)
			mu.Unlock()

			return filepath.SkipDir
		}

		return nil
	})
}

// getProjectName 从 package.json 获取项目名称
func (a *App) getProjectName(projectPath string) string {
	packageJSONPath := filepath.Join(projectPath, "package.json")
	data, err := os.ReadFile(packageJSONPath)
	if err != nil {
		return ""
	}

	var pkg PackageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		return ""
	}

	return pkg.Name
}

// getNodeModulesModTime 获取 node_modules 的最后修改时间
func (a *App) getNodeModulesModTime(nodeModulesPath string) time.Time {
	var latestTime time.Time

	if info, err := os.Stat(nodeModulesPath); err == nil {
		latestTime = info.ModTime()
	}

	lockFiles := []string{
		filepath.Join(filepath.Dir(nodeModulesPath), "package-lock.json"),
		filepath.Join(filepath.Dir(nodeModulesPath), "yarn.lock"),
		filepath.Join(filepath.Dir(nodeModulesPath), "pnpm-lock.yaml"),
	}

	for _, lockFile := range lockFiles {
		if info, err := os.Stat(lockFile); err == nil {
			if info.ModTime().After(latestTime) {
				latestTime = info.ModTime()
			}
		}
	}

	if latestTime.IsZero() {
		return time.Now()
	}

	return latestTime
}

// getDirSize 获取目录大小（支持取消）
func (a *App) getDirSize(ctx context.Context, path string) int64 {
	var size int64
	filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		// 每处理一定数量的文件检查一次取消
		select {
		case <-ctx.Done():
			return errScanCancelled
		default:
		}

		if err != nil {
			return nil
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size
}

// DeleteNodeModules 删除指定的 node_modules 目录
func (a *App) DeleteNodeModules(paths []string) DeleteResult {
	var deletedCount int
	var freedSize int64
	var errors []string

	for i, path := range paths {
		if filepath.Base(path) != "node_modules" {
			errors = append(errors, fmt.Sprintf("Invalid path: %s", path))
			continue
		}

		size := a.getDirSize(context.Background(), path)

		runtime.EventsEmit(a.ctx, "delete:progress", map[string]interface{}{
			"current": i + 1,
			"total":   len(paths),
			"path":    path,
		})

		err := os.RemoveAll(path)
		if err != nil {
			errors = append(errors, fmt.Sprintf("Failed to delete %s: %v", path, err))
			continue
		}

		deletedCount++
		freedSize += size
	}

	if len(errors) > 0 {
		return DeleteResult{
			Success:      false,
			Message:      fmt.Sprintf("Partial success, errors: %v", errors),
			DeletedCount: deletedCount,
			FreedSize:    freedSize,
			FreedSizeStr: formatSize(freedSize),
		}
	}

	return DeleteResult{
		Success:      true,
		Message:      fmt.Sprintf("Successfully deleted %d node_modules", deletedCount),
		DeletedCount: deletedCount,
		FreedSize:    freedSize,
		FreedSizeStr: formatSize(freedSize),
	}
}

// formatSize 格式化文件大小
func formatSize(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)

	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.1f GB", float64(bytes)/GB)
	case bytes >= MB:
		return fmt.Sprintf("%.1f MB", float64(bytes)/MB)
	case bytes >= KB:
		return fmt.Sprintf("%.1f KB", float64(bytes)/KB)
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}
