// Package dataset stores labelled webcam frames for training.
package dataset

import (
	"fmt"
	"strings"
)

// ValidateLabel checks that label is a safe folder name such as "person/yes":
// lowercase letters, digits, '-' and '_', in parts separated by '/'. Labels
// become paths on disk, so anything like ".." or an absolute path must be
// rejected.
func ValidateLabel(label string) error {
	if label == "" {
		return fmt.Errorf("dataset: empty label")
	}
	for _, part := range strings.Split(label, "/") {
		if part == "" {
			return fmt.Errorf("dataset: label %q has an empty part", label)
		}
		for _, r := range part {
			if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
				return fmt.Errorf("dataset: label %q contains %q; use a-z, 0-9, '-' and '_'", label, r)
			}
		}
	}
	return nil
}
