package input

import (
	"fmt"
	"io"
	"os"
)

// LoadFile 读取 JSON 算例文件并完成解析、默认补齐与物理校验。
// 路径不存在、不可读、JSON 非法或物理非法都返回 error。
func LoadFile(path string) (*Input, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取算例文件失败: %w", err)
	}
	return ParseStrict(data)
}

// ReadFrom 从任意 io.Reader 读取 JSON 算例（CLI 的 stdin 路径）。
// 用法与 LoadFile 相同，区别是数据来源不是文件。
func ReadFrom(r io.Reader) (*Input, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("读取输入失败: %w", err)
	}
	return ParseStrict(data)
}

// Load 按路径或 "-" 加载算例：路径为 "-" 时从 r 读取，否则打开文件。
// 供 CLI 子命令统一使用，避免每个命令重复写文件/stdin 分支。
func Load(loader Loader, path string) (*Input, error) {
	if path == "-" {
		return loader.FromReader()
	}
	return loader.FromFile(path)
}

// Loader 抽象算例来源（文件或标准输入），便于 CLI 与测试注入。
type Loader interface {
	FromFile(path string) (*Input, error)
	FromReader() (*Input, error)
}

// StdinLoader 从文件系统与 os.Stdin 加载算例。
type StdinLoader struct{}

// FromFile 委托 LoadFile。
func (StdinLoader) FromFile(path string) (*Input, error) {
	return LoadFile(path)
}

// FromReader 从 os.Stdin 加载算例。
func (StdinLoader) FromReader() (*Input, error) {
	return ReadFrom(os.Stdin)
}

// BytesLoader 从内存字节流加载算例，供测试注入。
type BytesLoader struct {
	Reader io.Reader
}

// FromFile 在内存模式下不可用，返回明确错误。
func (BytesLoader) FromFile(path string) (*Input, error) {
	return nil, fmt.Errorf("内存加载器不支持文件路径 %q", path)
}

// FromReader 从注入的 io.Reader 加载算例。
func (l BytesLoader) FromReader() (*Input, error) {
	return ReadFrom(l.Reader)
}
