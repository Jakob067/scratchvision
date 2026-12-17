package main

import "testing"

func TestOptionsValidate(t *testing.T) {
	good := options{label: "person/yes", dir: "data", device: "0", n: 1}
	if err := good.validate(); err != nil {
		t.Fatal(err)
	}
	bad := map[string]func(*options){
		"label": func(o *options) { o.label = "" },
		"n":     func(o *options) { o.n = 0 },
		"every": func(o *options) { o.every = -1 },
	}
	for name, breakIt := range bad {
		o := good
		breakIt(&o)
		if o.validate() == nil {
			t.Errorf("%s: want error", name)
		}
	}
}
