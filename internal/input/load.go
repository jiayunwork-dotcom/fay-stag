package input

import (
	"fmt"
	"io"
	"os"
)

func LoadFile(path string) (*Input, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取算例文件失败: %w", err)
	}
	return ParseStrict(data)
}

func ReadFrom(r io.Reader) (*Input, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("读取输入失败: %w", err)
	}
	return ParseStrict(data)
}

func Load(loader Loader, path string) (*Input, error) {
	if path == "-" {
		return loader.FromReader()
	}
	return loader.FromFile(path)
}

type Loader interface {
	FromFile(path string) (*Input, error)
	FromReader() (*Input, error)
}

type StdinLoader struct{}

func (StdinLoader) FromFile(path string) (*Input, error) {
	return LoadFile(path)
}

func (StdinLoader) FromReader() (*Input, error) {
	return ReadFrom(os.Stdin)
}

type BytesLoader struct {
	Reader io.Reader
}

func (BytesLoader) FromFile(path string) (*Input, error) {
	return nil, fmt.Errorf("内存加载器不支持文件路径 %q", path)
}

func (l BytesLoader) FromReader() (*Input, error) {
	return ReadFrom(l.Reader)
}
