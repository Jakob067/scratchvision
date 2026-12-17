package main

import "testing"

func TestOptionsValidate(t *testing.T) {
	if err := defaults().validate(); err != nil {
		t.Fatal(err)
	}
	bad := map[string]func(*options){
		"no data": func(o *options) { o.roots = []string{""} },
		"epochs":  func(o *options) { o.epochs = 0 },
		"val 0":   func(o *options) { o.valFraction = 0 },
		"val 1":   func(o *options) { o.valFraction = 1 },
		"out":     func(o *options) { o.out = "" },
	}
	for name, breakIt := range bad {
		o := defaults()
		breakIt(&o)
		if o.validate() == nil {
			t.Errorf("%s: want error", name)
		}
	}
}
