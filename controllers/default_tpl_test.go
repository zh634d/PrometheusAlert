package controllers

import (
	"testing"
)

// TestResolveDefaultTpl 测试默认模板回退逻辑
func TestResolveDefaultTpl(t *testing.T) {
	tests := []struct {
		name      string
		tpl       string
		alertType string
		expected  string
		fellBack  bool // 是否触发了回退
	}{
		// --- 回退场景:tpl 为空时自动补 prometheus-{type} ---
		{"tpl空+type=dd → 回退", "", "dd", "prometheus-dd", true},
		{"tpl空+type=yzj → 回退", "", "yzj", "prometheus-yzj", true},
		{"tpl空+type=lx → 回退", "", "lx", "prometheus-lx", true},
		{"tpl空+type=wx → 回退", "", "wx", "prometheus-wx", true},
		{"tpl空+type=fs → 回退", "", "fs", "prometheus-fs", true},
		{"tpl空+type=webhook → 回退", "", "webhook", "prometheus-webhook", true},
		{"tpl空+type=email → 回退", "", "email", "prometheus-email", true},

		// --- 不回退场景:tpl 已指定,尊重显式值 ---
		{"tpl已指定+type=dd → 不回退", "my-dd-tpl", "dd", "my-dd-tpl", false},
		{"tpl已指定+type=yzj → 不回退", "custom-yzj", "yzj", "custom-yzj", false},
		{"tpl已指定+type为空 → 不回退", "my-tpl", "", "my-tpl", false},
		{"tpl=同默认名+type=dd → 不回退", "prometheus-dd", "dd", "prometheus-dd", false},

		// --- 边界场景:两者都空 ---
		{"tpl空+type空 → 不回退", "", "", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := resolveDefaultTpl(tt.tpl, tt.alertType)

			if result != tt.expected {
				t.Errorf("❌ resolveDefaultTpl(tpl=%q, type=%q) = %q, 期望 %q",
					tt.tpl, tt.alertType, result, tt.expected)
				return
			}

			// 验证是否触发了回退
			actualFellBack := tt.tpl == "" && tt.alertType != "" && result != ""
			if actualFellBack != tt.fellBack {
				t.Errorf("❌ 回退判断不符: 期望 fellBack=%v, 实际 fellBack=%v",
					tt.fellBack, actualFellBack)
				return
			}

			t.Logf("✅ resolveDefaultTpl(tpl=%q, type=%q) = %q (fellBack=%v)",
				tt.tpl, tt.alertType, result, actualFellBack)
		})
	}
}

// TestResolveDefaultTpl_NoModificationWhenTplSpecified 确保显式指定的 tpl 不被修改
func TestResolveDefaultTpl_NoModificationWhenTplSpecified(t *testing.T) {
	specifiedTpls := []string{
		"prometheus-dd",       // 与默认名相同
		"my-custom-template",  // 自定义名
		"prometheus-yzj-test", // 旧版模板名
		"a",                   // 极短名
		"with spaces",         // 含空格
	}

	for _, tpl := range specifiedTpls {
		t.Run("tpl="+tpl, func(t *testing.T) {
			result := resolveDefaultTpl(tpl, "dd")
			if result != tpl {
				t.Errorf("❌ 显式指定的 tpl 不应被修改: 输入=%q, 输出=%q", tpl, result)
				return
			}
			t.Logf("✅ 显式 tpl 保持不变: %q", result)
		})
	}
}

// TestResolveDefaultTpl_NamingConvention 验证回退命名约定:prometheus-{type}
func TestResolveDefaultTpl_NamingConvention(t *testing.T) {
	channels := []string{"dd", "yzj", "lx", "wx", "fs", "webhook", "email", "rl", "workwechat"}

	for _, ch := range channels {
		t.Run("type="+ch, func(t *testing.T) {
			result := resolveDefaultTpl("", ch)
			expected := "prometheus-" + ch
			if result != expected {
				t.Errorf("❌ 命名约定不符: type=%q → 期望 %q, 实际 %q", ch, expected, result)
				return
			}
			t.Logf("✅ type=%q → %q", ch, result)
		})
	}
}
