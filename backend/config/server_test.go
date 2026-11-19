package config

import (
	"slices"
	"testing"
)

func TestPort(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want string
	}{
		{"未設定なら 8080", "", "8080"},
		{"空白だけでも 8080", " ", "8080"},
		{"設定したポート", "10000", "10000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PORT", tt.env)

			if got := Port(); got != tt.want {
				t.Errorf("Port() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAllowedOrigins(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want []string
	}{
		{"未設定なら localhost:5173", "", []string{"http://localhost:5173"}},
		{"空白だけでも localhost:5173", "  ", []string{"http://localhost:5173"}},
		{"1つ", "https://momo-pay.onrender.com", []string{"https://momo-pay.onrender.com"}},
		{
			"カンマ区切りで複数。前後の空白は外す",
			"http://localhost:5173, https://momo-pay.onrender.com",
			[]string{"http://localhost:5173", "https://momo-pay.onrender.com"},
		},
		{
			"末尾の / と空の項目は外す",
			"https://momo-pay.onrender.com/,,",
			[]string{"https://momo-pay.onrender.com"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ALLOWED_ORIGINS", tt.env)

			got := AllowedOrigins()
			if !slices.Equal(got, tt.want) {
				t.Errorf("AllowedOrigins() = %q, want %q", got, tt.want)
			}
		})
	}
}
