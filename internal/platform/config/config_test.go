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
				Port:                  "8080",
				Environment:           "development",
				ReadTimeout:           30,
				WriteTimeout:          30,
				StreamConnectTimeout:  30,
				StreamIdleTimeout:     120,
				StreamShutdownTimeout: 10,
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
				Port:                  "9000",
				Environment:           "production",
				ReadTimeout:           30,
				WriteTimeout:          30,
				StreamConnectTimeout:  30,
				StreamIdleTimeout:     120,
				StreamShutdownTimeout: 10,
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
			if got.StreamConnectTimeout != tt.want.StreamConnectTimeout {
				t.Errorf("Load().StreamConnectTimeout = %v, want %v", got.StreamConnectTimeout, tt.want.StreamConnectTimeout)
			}
			if got.StreamIdleTimeout != tt.want.StreamIdleTimeout {
				t.Errorf("Load().StreamIdleTimeout = %v, want %v", got.StreamIdleTimeout, tt.want.StreamIdleTimeout)
			}
			if got.StreamShutdownTimeout != tt.want.StreamShutdownTimeout {
				t.Errorf("Load().StreamShutdownTimeout = %v, want %v", got.StreamShutdownTimeout, tt.want.StreamShutdownTimeout)
			}
		})
	}
}

func TestLoad_StreamTimeouts(t *testing.T) {
	// Save original env vars
	timeoutEnvs := []string{"STREAM_CONNECT_TIMEOUT", "STREAM_IDLE_TIMEOUT", "STREAM_SHUTDOWN_TIMEOUT"}
	origValues := make(map[string]string)
	for _, env := range timeoutEnvs {
		origValues[env] = os.Getenv(env)
	}

	// Clean up after test
	defer func() {
		for _, env := range timeoutEnvs {
			if orig := origValues[env]; orig != "" {
				os.Setenv(env, orig)
			} else {
				os.Unsetenv(env)
			}
		}
	}()

	tests := []struct {
		name    string
		setup   func()
		want    Config
		wantErr bool
	}{
		{
			name: "custom stream timeouts",
			setup: func() {
				os.Setenv("STREAM_CONNECT_TIMEOUT", "60")
				os.Setenv("STREAM_IDLE_TIMEOUT", "300")
				os.Setenv("STREAM_SHUTDOWN_TIMEOUT", "30")
			},
			want: Config{
				Port:                  "8080",
				Environment:           "development",
				StreamConnectTimeout:  60,
				StreamIdleTimeout:     300,
				StreamShutdownTimeout: 30,
			},
			wantErr: false,
		},
		{
			name: "invalid stream connect timeout falls back to default",
			setup: func() {
				os.Unsetenv("STREAM_CONNECT_TIMEOUT")
				os.Unsetenv("STREAM_IDLE_TIMEOUT")
				os.Unsetenv("STREAM_SHUTDOWN_TIMEOUT")
				os.Setenv("STREAM_CONNECT_TIMEOUT", "invalid")
			},
			want: Config{
				Port:                  "8080",
				Environment:           "development",
				StreamConnectTimeout:  30, // Falls back to default
				StreamIdleTimeout:     120,
				StreamShutdownTimeout: 10,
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
			if got.StreamConnectTimeout != tt.want.StreamConnectTimeout {
				t.Errorf("Load().StreamConnectTimeout = %v, want %v", got.StreamConnectTimeout, tt.want.StreamConnectTimeout)
			}
			if got.StreamIdleTimeout != tt.want.StreamIdleTimeout {
				t.Errorf("Load().StreamIdleTimeout = %v, want %v", got.StreamIdleTimeout, tt.want.StreamIdleTimeout)
			}
			if got.StreamShutdownTimeout != tt.want.StreamShutdownTimeout {
				t.Errorf("Load().StreamShutdownTimeout = %v, want %v", got.StreamShutdownTimeout, tt.want.StreamShutdownTimeout)
			}
		})
	}
}
