package buildcheck

import (
	"os/exec"
	"testing"
)

// TestModuleBuildsAndVets asserts the whole module compiles and passes go vet
// (DOCKTUI-2: several files in the root package each declare main/formatBytes).
func TestModuleBuildsAndVets(t *testing.T) {
	for _, args := range [][]string{{"build", "./..."}, {"vet", "./..."}} {
		cmd := exec.Command("go", args...)
		cmd.Dir = ".."
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("go %v failed: %v\n%s", args, err, out)
		}
	}
}
