package main

import "testing"

func TestOptionsValidate(t *testing.T) {
	good := options{minArea: 0.005, workers: 1}
	if err := good.validate(); err != nil {
		t.Fatal(err)
	}
	bad := map[string]func(*options){
		"min-area zero": func(o *options) { o.minArea = 0 },
		"min-area > 1":  func(o *options) { o.minArea = 1.5 },
		"limit":         func(o *options) { o.limit = -1 },
		"workers":       func(o *options) { o.workers = 0 },
	}
	for name, breakIt := range bad {
		o := good
		breakIt(&o)
		if o.validate() == nil {
			t.Errorf("%s: want error", name)
		}
	}
}
