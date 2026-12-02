package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// LoadDotEnv 从当前工作目录向上查找 .env 并注入环境变量。
//
// 只服务于本地开发：让 IDE 直接点运行 / go run 时不用手工导出环境变量。
// 找不到 .env 就静默返回；已存在的环境变量不覆盖，IDE、CI、容器注入的优先级更高。
func LoadDotEnv() {
	path, ok := findDotEnv()
	if !ok {
		return
	}
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		// 值可以带引号；不带引号时允许行尾注释（" # xxx"），DSN 里的 & 不需要转义。
		if len(val) > 1 && (val[0] == '"' || val[0] == '\'') {
			val = strings.Trim(val, `"'`)
		} else if i := strings.Index(val, " #"); i >= 0 {
			val = strings.TrimSpace(val[:i])
		}
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
}

// findDotEnv 向上最多找 5 层，覆盖 IDE 把工作目录设为项目根或 cmd/server 两种情况。
func findDotEnv() (string, bool) {
	dir, err := os.Getwd()
	if err != nil {
		return "", false
	}
	for i := 0; i < 5; i++ {
		p := filepath.Join(dir, ".env")
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", false
}
