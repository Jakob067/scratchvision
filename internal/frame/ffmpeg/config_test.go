package ffmpeg

import "testing"

func TestConfigValidate(t *testing.T) {
	if err := DefaultConfig().validate(); err != nil {
		t.Fatalf("default config: %v", err)
	}
	bad := map[string]func(*Config){
		"device": func(c *Config) { c.Device = "" },
		"width":  func(c *Config) { c.Width = 0 },
		"height": func(c *Config) { c.Height = -1 },
		"fps":    func(c *Config) { c.FPS = 0 },
	}
	for name, breakIt := range bad {
		c := DefaultConfig()
		breakIt(&c)
		if c.validate() == nil {
			t.Errorf("%s: want error", name)
		}
	}
}
