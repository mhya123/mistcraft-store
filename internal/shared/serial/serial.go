package serial

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"
)

// Generate 生成“前缀 + 秒级时间戳 + 六位随机数字”的业务流水号。
func Generate(prefix string) string {
	return fmt.Sprintf("%s%s%s", strings.TrimSpace(prefix), time.Now().Format("20060102150405"), randomNumeric(6))
}

// GenerateWithAlphabet 生成“前缀-随机内容”格式的流水号。
func GenerateWithAlphabet(prefix, alphabet string, length int) (string, error) {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" || length <= 0 || length > 64 || len(alphabet) < 2 {
		return "", fmt.Errorf("invalid serial configuration")
	}
	seen := make(map[byte]struct{}, len(alphabet))
	for i := 0; i < len(alphabet); i++ {
		if _, exists := seen[alphabet[i]]; exists {
			return "", fmt.Errorf("serial alphabet contains duplicate characters")
		}
		seen[alphabet[i]] = struct{}{}
	}

	var result strings.Builder
	result.Grow(length)
	limit := big.NewInt(int64(len(alphabet)))
	for i := 0; i < length; i++ {
		value, err := rand.Int(rand.Reader, limit)
		if err != nil {
			return "", fmt.Errorf("generate serial content: %w", err)
		}
		result.WriteByte(alphabet[value.Int64()])
	}
	return prefix + "-" + result.String(), nil
}

func randomNumeric(length int) string {
	if length <= 0 {
		return ""
	}
	var result strings.Builder
	for i := 0; i < length; i++ {
		value, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			result.WriteByte('0')
			continue
		}
		fmt.Fprintf(&result, "%d", value.Int64())
	}
	return result.String()
}
