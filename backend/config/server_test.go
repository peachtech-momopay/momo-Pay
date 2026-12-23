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

func TestAllowedIPs(t *testing.T) {
	tests := []struct {
		name    string
		env     string
		want    []string
		wantErr bool
	}{
		{"未設定なら nil", "", nil, false},
		{"IP は /32 になる", "203.0.113.10", []string{"203.0.113.10/32"}, false},
		{
			"CIDR・IPv6・前後の空白",
			" 198.51.100.0/24 , 2001:db8::1 ",
			[]string{"198.51.100.0/24", "2001:db8::1/128"},
			false,
		},
		{"CIDR のホスト部は落とす", "198.51.100.5/24", []string{"198.51.100.0/24"}, false},
		{"読めない値はエラー", "203.0.113.10,school", nil, true},
		{"読めない CIDR はエラー", "203.0.113.0/99", nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ALLOWED_IPS", tt.env)

			got, err := AllowedIPs()
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			var gotStr []string
			for _, p := range got {
				gotStr = append(gotStr, p.String())
			}
			if !slices.Equal(gotStr, tt.want) {
				t.Errorf("AllowedIPs() = %v, want %v", gotStr, tt.want)
			}
		})
	}
}

func TestSupabaseURL(t *testing.T) {
	tests := []struct {
		name    string
		env     string
		want    string
		wantErr bool
	}{
		{"末尾の / と空白は外す", " https://xxxx.supabase.co/ ", "https://xxxx.supabase.co", false},
		{"ローカル", "http://127.0.0.1:54321", "http://127.0.0.1:54321", false},
		{"未設定はエラー", "", "", true},
		{"https:// が無いのはエラー", "xxxx.supabase.co", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SUPABASE_URL", tt.env)
			got, err := SupabaseURL()
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Errorf("got (%q, %v), want (%q, wantErr %v)", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestSupabaseJWTSecret(t *testing.T) {
	const long = "super-secret-jwt-token-with-at-least-32-characters-long"
	tests := []struct {
		name    string
		env     string
		want    string
		wantErr bool
	}{
		{"未設定なら空（公開鍵方式だけ）", "", "", false},
		{"32文字以上なら使う", long, long, false},
		{"短い値はエラー", "secret", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SUPABASE_JWT_SECRET", tt.env)
			got, err := SupabaseJWTSecret()
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Errorf("got (%q, %v), want (%q, wantErr %v)", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
