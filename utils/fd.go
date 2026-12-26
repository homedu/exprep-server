package utils

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/smallnest/seq"
)

func EnsureFile(filePath string) error {
	// 1. 基础合法性校验：不能为空、不能含空字节、不能以 "/" 结尾（目录特征）
	if strings.TrimSpace(filePath) == "" ||
		strings.ContainsRune(filePath, '\x00') ||
		strings.HasSuffix(filePath, "/") {
		return fmt.Errorf("invalid file path: %q", filePath)
	}

	// 2. 清理路径并排除 "."、".." 等纯目录指向
	cleaned := filepath.Clean(filePath)
	if cleaned == "." || cleaned == ".." || strings.HasSuffix(cleaned, "/..") {
		return fmt.Errorf("invalid file path: %q", filePath)
	}

	// 3. 检查目标是否存在
	info, err := os.Stat(cleaned)
	if err == nil {
		if info.IsDir() {
			return fmt.Errorf("path %q already exists as a directory", filePath)
		}
		return nil // 文件已存在，什么也不做
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err // 权限不足等其他系统错误
	}

	// 4. 确保父目录存在并创建空文件
	if err := os.MkdirAll(filepath.Dir(cleaned), 0755); err != nil {
		return err
	}

	f, err := os.OpenFile(cleaned, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	return f.Close()
}

// EnsureDir 验证路径合法性（Linux 平台）；若目录已存在则什么也不做，不存在则递归创建该目录。
func EnsureDir(dirPath string) error {
	// 1. 基础合法性校验：不能为空、不能含空字节
	// 注意：与 EnsureFile 不同，目录路径允许以 "/" 结尾（如 "./logs/" 或 "/tmp/data/"）
	if strings.TrimSpace(dirPath) == "" || strings.ContainsRune(dirPath, '\x00') {
		return fmt.Errorf("invalid directory path: %q", dirPath)
	}

	// 2. 清理路径（会自动去掉末尾多余的 "/"，如 "./logs/" -> "logs"，根目录 "/" 保持 "/"）
	cleaned := filepath.Clean(dirPath)

	// 3. 检查目标路径当前状态
	info, err := os.Stat(cleaned)
	if err == nil {
		// 路径已存在：如果是普通文件而非目录，必须报错；如果已是目录，什么也不做
		if !info.IsDir() {
			return fmt.Errorf("path %q already exists as a file, not a directory", dirPath)
		}
		return nil
	}

	// 如果发生非“路径不存在”的其他系统错误（如权限不足、路径中间某段已是普通文件等）
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	// 4. 目录不存在，递归创建（包括所有缺失的父目录）
	if err := os.MkdirAll(cleaned, 0755); err != nil {
		return fmt.Errorf("%s -- (注意: 还可能是被删除的目录文件句柄仍被占用, 导致无法新建)", err.Error())
	}
	return nil
}

// RequireFile 验证路径合法性（Linux 平台）；要求目标必须是已存在的文件，否则报错。
func RequireFile(filePath string) error {
	// 1. 基础合法性校验：不能为空、不能含空字节、不能以 "/" 结尾（目录特征）
	if strings.TrimSpace(filePath) == "" ||
		strings.ContainsRune(filePath, '\x00') ||
		strings.HasSuffix(filePath, "/") {
		return fmt.Errorf("invalid file path: %q", filePath)
	}

	// 2. 清理路径并排除 "."、".." 等纯目录指向
	cleaned := filepath.Clean(filePath)
	if cleaned == "." || cleaned == ".." || strings.HasSuffix(cleaned, "/..") {
		return fmt.Errorf("invalid file path: %q", filePath)
	}

	// 3. 检查目标是否存在（不存在或有权限等系统错误时直接返回错误）
	info, err := os.Stat(cleaned)
	if err != nil {
		return err
	}

	// 4. 必须为文件，不能是目录
	if info.IsDir() {
		return fmt.Errorf("path %q exists, but it is a directory, not a file", filePath)
	}

	return nil
}

// RequireDir 验证路径合法性（Linux 平台）；要求目标必须是已存在的目录，否则报错。
func RequireDir(dirPath string) error {
	// 1. 基础合法性校验：不能为空、不能含空字节
	if strings.TrimSpace(dirPath) == "" || strings.ContainsRune(dirPath, '\x00') {
		return fmt.Errorf("invalid directory path: %q", dirPath)
	}

	// 2. 清理路径
	cleaned := filepath.Clean(dirPath)

	// 3. 检查目标是否存在（不存在或有权限等系统错误时直接返回错误）
	info, err := os.Stat(cleaned)
	if err != nil {
		return err
	}

	// 4. 必须为目录，不能是普通文件
	if !info.IsDir() {
		return fmt.Errorf("path %q exists, but it is a file, not a directory", dirPath)
	}

	return nil
}

// ListDeepFiles 深度遍历 dir，返回其下所有符合扩展名条件的文件的相对路径（相对于 dir）。
//
// 参数：
//   - dir:      要遍历的根目录
//   - trimExts: 为 true 时，返回的路径去掉文件扩展名
//   - exts:     扩展名集合（如 ".go"、"go"、".GO" 均可，不区分大小写）；
//     不提供则返回所有文件
func ListDeepFiles(dir string, trimExts bool, exts ...string) ([]string, error) {
	// 规范化扩展名集合：统一小写并确保以 "." 开头
	extSet := make(map[string]struct{}, len(exts))
	for _, e := range exts {
		e = strings.ToLower(strings.TrimSpace(e))
		if e == "" {
			continue
		}
		if !strings.HasPrefix(e, ".") {
			e = "." + e
		}
		extSet[e] = struct{}{}
	}

	var files []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// 只处理文件，跳过目录
		if d.IsDir() {
			return nil
		}
		ext := filepath.Ext(path)
		// 如果指定了扩展名，则进行过滤
		if len(extSet) > 0 {
			if _, ok := extSet[strings.ToLower(ext)]; !ok {
				return nil
			}
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if trimExts {
			rel = strings.TrimSuffix(rel, ext)
		}
		if rel != "" {
			files = append(files, rel)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

func ListDeepFileNames(dir string, trimExts bool, exts ...string) ([]string, error) {
	list, err := ListDeepFiles(dir, trimExts, exts...)
	if err != nil {
		return nil, err
	}
	return seq.From(list).Map(func(s string) string {
		_, f := filepath.Split(s)
		return f
	}).Collect(), nil
}

// ListSubDirs 返回 dir 下的一级子目录名,按字节序排序
func ListSubDirs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

// ListSubFiles 返回 dir 下一级的文件名(不含子目录,不递归),按字节序排序。
// exts 为可选的扩展名过滤,可传多个,例如 ".tsv", "txt";
// 不提供时返回全部文件。扩展名匹配不区分大小写,前导的点可写可不写。
func ListSubFiles(dir string, trimExts bool, exts ...string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	// 规范化扩展名:统一为小写并带前导点,空串忽略
	extSet := make(map[string]struct{}, len(exts))
	for _, ext := range exts {
		ext = strings.ToLower(strings.TrimSpace(ext))
		if ext == "" {
			continue
		}
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		extSet[ext] = struct{}{}
	}

	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		// 排除符号链接指向目录的情况
		if e.Type()&os.ModeSymlink != 0 {
			if fi, err := os.Stat(filepath.Join(dir, e.Name())); err != nil || fi.IsDir() {
				continue
			}
		}
		if len(extSet) > 0 {
			if _, ok := extSet[strings.ToLower(filepath.Ext(e.Name()))]; !ok {
				continue
			}
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)

	// 返回前统一处理:按需去掉扩展名
	if trimExts {
		for i, n := range names {
			names[i] = strings.TrimSuffix(n, filepath.Ext(n))
		}
	}

	return names, nil
}

func CopyFile(src, dst string) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	info, err := in.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("source is not a regular file")
	}

	// 若目标目录还不存在，自动创建
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}

	// 沿用源文件权限创建/截断目标文件
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := out.Close(); err == nil && closeErr != nil {
			err = closeErr
		}
	}()

	if _, err = io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

// FileContainsLine 检查文件中是否存在与 targetLine 完全一致的一行
func FileContainsLine(filePath string, targetLine string) (bool, error) {
	if err := RequireFile(filePath); err != nil {
		return false, err
	}

	file, err := os.Open(filePath)
	if err != nil {
		return false, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		// scanner.Text() 已经自动去掉了末尾的 \n 或 \r\n
		line := scanner.Text()
		if strings.TrimSpace(line) == strings.TrimSpace(targetLine) {
			return true, nil // 找到匹配行立即返回，无需继续读取剩余文件
		}
	}
	// 检查扫描过程中是否发生 I/O 错误
	if err := scanner.Err(); err != nil {
		return false, err
	}
	return false, nil
}

// GetExecutablePath 返回当前可执行文件的真实路径（已解析软链接）
func GetExecutablePath() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", err
	}
	realPath, err := filepath.EvalSymlinks(exePath)
	if err != nil {
		return exePath, nil
	}
	return realPath, nil
}

// GetExecutableDir 返回当前可执行文件所在的目录
func GetExecutableDir() (string, error) {
	realPath, err := GetExecutablePath()
	if err != nil {
		return "", err
	}
	return filepath.Dir(realPath), nil
}

// GetWorkDir 返回当前进程的工作目录
func GetWorkDir() (string, error) {
	return os.Getwd()
}

// FindRelDirFromExe 从可执行文件所在目录往下搜索指定名称的文件夹，返回其相对路径
func FindRelDirFromExe(targetDirName string) (string, error) {
	exeDir, err := GetExecutableDir()
	if err != nil {
		return "", err
	}

	var foundAbsPath string
	errFound := errors.New("dir found")

	err = filepath.WalkDir(exeDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// 遇到无权限访问的子目录时跳过，避免中断整个搜索
			return filepath.SkipDir
		}
		// 排除根目录自身，只往下找子目录
		if path != exeDir && d.IsDir() && d.Name() == targetDirName {
			foundAbsPath = path
			return errFound // 找到第一个即提前终止遍历
		}
		return nil
	})

	if err != nil && !errors.Is(err, errFound) {
		return "", err
	}
	if foundAbsPath == "" {
		return "", fmt.Errorf("未在 %s 下找到目录: %s", exeDir, targetDirName)
	}

	// 计算相对于可执行文件目录的相对路径
	return filepath.Rel(exeDir, foundAbsPath)
}

// RemoveIfEmpty 如果指定路径的文件存在且为空文件（0 字节），则删除它；
// 如果文件不存在、不为空，或者不是普通文件（如目录），则什么也不做。
func RemoveIfEmpty(filePath string) error {
	// 使用 Lstat 避免误删软链接指向的非空目标文件（如需跟随软链接可改用 os.Stat）
	info, err := os.Lstat(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil // 文件不存在，什么也不做
		}
		return fmt.Errorf("检查文件状态失败 [%s]: %w", filePath, err)
	}
	// 如果是目录或非普通文件（如符号链接、设备文件），不做删除处理
	if !info.Mode().IsRegular() {
		return nil
	}
	// 只有文件大小严格为 0 字节时才执行删除
	if info.Size() == 0 {
		if err := os.Remove(filePath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("删除空文件失败 [%s]: %w", filePath, err)
		}
	}
	return nil
}
