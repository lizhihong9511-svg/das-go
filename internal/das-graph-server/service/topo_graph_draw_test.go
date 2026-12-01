package service

import "testing"

func TestMapNewEnergyTypeName(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Wind turbine", "风机"},
		{"Photovoltaics", "光伏"},
		{"Biogas generation equipment", "沼气"},
		{"Energy storage", "储能"},
		{"EV charging connector", "充电枪"},
		// 带首尾空格
		{" Photovoltaics ", "光伏"},
		// 存量中文名透传
		{"风机", "风机"},
		{"光伏", "光伏"},
		// 未知类型透传，由成图服务兜底跳过
		{"Unknown type", "Unknown type"},
		{"", ""},
	}
	for _, c := range cases {
		if got := mapNewEnergyTypeName(c.in); got != c.want {
			t.Errorf("mapNewEnergyTypeName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
