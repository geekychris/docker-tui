package buildcheck

import (
	"os"
	"regexp"
	"strconv"
	"testing"
)

// TestDockerModuleNotVulnerable asserts go.mod does not pin github.com/docker/docker
// at a version affected by GHSA-rg2x-37c3-w2rh, GHSA-x86f-5xw2-fm2r, GHSA-pxq6-2prw-chj9,
// GHSA-vp62-88p7-qqf5, GHSA-6m9p-4h64-m6vh and GO-2026-4887 (DOCKTUI-3).
// The registry lists no fixed release; 28.5.2 is the newest affected version known.
func TestDockerModuleNotVulnerable(t *testing.T) {
	data, err := os.ReadFile("../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`github\.com/docker/docker v(\d+)\.(\d+)\.(\d+)`).FindSubmatch(data)
	if m == nil {
		return // dependency removed or replaced
	}
	n := func(b []byte) int { v, _ := strconv.Atoi(string(b)); return v }
	maj, min, pat := n(m[1]), n(m[2]), n(m[3])
	if maj < 28 || (maj == 28 && (min < 5 || (min == 5 && pat <= 2))) {
		t.Errorf("github.com/docker/docker v%d.%d.%d is affected by 6 advisories; upgrade past 28.5.2, replace or remove it", maj, min, pat)
	}
}
