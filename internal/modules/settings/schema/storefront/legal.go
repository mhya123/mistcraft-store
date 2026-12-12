package settingsstorefront

import (
	_ "embed"

	"mistcraft.cn/mistcraft-store/internal/constants"
)

//go:embed legal/terms.zh-CN.html
var termsZhCN string

//go:embed legal/terms.zh-TW.html
var termsZhTW string

//go:embed legal/terms.en-US.html
var termsEnUS string

//go:embed legal/privacy.zh-CN.html
var privacyZhCN string

//go:embed legal/privacy.zh-TW.html
var privacyZhTW string

//go:embed legal/privacy.en-US.html
var privacyEnUS string

// DefaultLegalContent 返回各受支持语言的默认法律文案。
func DefaultLegalContent() map[string]interface{} {
	return map[string]interface{}{
		"terms": map[string]interface{}{
			constants.LocaleZhCN: termsZhCN,
			constants.LocaleZhTW: termsZhTW,
			constants.LocaleEnUS: termsEnUS,
		},
		"privacy": map[string]interface{}{
			constants.LocaleZhCN: privacyZhCN,
			constants.LocaleZhTW: privacyZhTW,
			constants.LocaleEnUS: privacyEnUS,
		},
	}
}
