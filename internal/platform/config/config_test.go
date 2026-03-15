// Package config provides platform-level configuration management.
package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	// Save original env vars
	origPort := os.Getenv("PORT")
	origEnv := os.Getenv("ENV")

	// Clean up after test
	defer func() {
		if origPort != "" {
			os.Setenv("PORT", origPort)
		} else {
			os.Unsetenv("PORT")
		}
		if origEnv != "" {
			os.Setenv("ENV", origEnv)
		} else {
			os.Unsetenv("ENV")
		}
	}()

	tests := []struct {
		name    string
		setup   func()
		want    Config
		wantErr bool
	}{
		{
			name: "default config when no env vars set",
			setup: func() {
				os.Unsetenv("PORT")
				os.Unsetenv("ENV")
			},
			want: Config{
				Port:         "8080",
				Environment:  "development",
				ReadTimeout:  30,
				WriteTimeout: 30,
			},
			wantErr: false,
		},
		{
			name: "config from env vars",
			setup: func() {
				os.Setenv("PORT", "9000")
				os.Setenv("ENV", "production")
			},
			want: Config{
				Port:         "9000",
				Environment:  "production",
				ReadTimeout:  30,
				WriteTimeout: 30,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setup()
			got, err := Load()
			if (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got.Port != tt.want.Port {
				t.Errorf("Load().Port = %v, want %v", got.Port, tt.want.Port)
			}
			if got.Environment != tt.want.Environment {
				t.Errorf("Load().Environment = %v, want %v", got.Environment, tt.want.Environment)
			}
		})
	}
}
