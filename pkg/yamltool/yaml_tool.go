package yamltool

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// 封装一个泛型解析函数
func UnmarshalYAMLWithError[T any](data []byte, target *T) error {
	var node yaml.Node
	err := yaml.Unmarshal(data, &node)
	if err != nil {
		return fmt.Errorf("配置文件(YAML)语法错误: %w", err)
	}

	err = node.Decode(target)
	if err != nil {
		// 这里可以根据 err 的类型做更细致的分类
		return fmt.Errorf("配置文件解析失败: %w (位置: 行 %d, 列 %d)",
			err, node.Line, node.Column)
	}
	return nil
}
