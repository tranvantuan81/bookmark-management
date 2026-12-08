package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewConfig(t *testing.T) {
	testCases := []struct {
		name  string
		setup func(t *testing.T)

		expectedErr bool
		verifyFunc  func(cfg *Config)
	}{
		{
			name:  "default values",
			setup: func(t *testing.T) {},
			verifyFunc: func(cfg *Config) {
				assert.Equal(t, "bookmark_service", cfg.AppName)
				assert.Equal(t, 8080, cfg.AppPort)
				assert.NotEmpty(t, cfg.InstanceID)
			},
		},
		{
			name: "values from env",
			setup: func(t *testing.T) {
				t.Setenv("APP_NAME", "my_app")
				t.Setenv("APP_PORT", "9090")
				t.Setenv("INSTANCE_ID", "inst-1")
			},
			verifyFunc: func(cfg *Config) {
				assert.Equal(t, "my_app", cfg.AppName)
				assert.Equal(t, 9090, cfg.AppPort)
				assert.Equal(t, "inst-1", cfg.InstanceID)
			},
		},
		{
			name: "invalid port",
			setup: func(t *testing.T) {
				t.Setenv("APP_PORT", "abc")
			},
			expectedErr: true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.setup(t)

			cfg, err := NewConfig()

			if tc.expectedErr {
				assert.Error(t, err)
				assert.Nil(t, cfg)
				return
			}
			assert.NoError(t, err)
			tc.verifyFunc(cfg)
		})
	}
}
