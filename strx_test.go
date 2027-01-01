package strx

import "testing"

func TestNormalizeVersion(t *testing.T) {
	for version, want := range map[string]string{
		"010.014.006": "10.14.6", "10_14_6": "10.14.6", "010_014_006": "10.14.6",
		"10.0.0": "10.0.0", "00.00": "0.0", "10.14": "10.14", "0": "0", "100": "100",
		"": "", "1.": "1.", ".1": ".1", "01.0beta": "1.0beta", // not valid: only its numbers change
	} {
		got := NormalizeVersion(version)
		if got != want {
			t.Errorf("NormalizeVersion(%q) = %q, want %q", version, got, want)
		}
		if again := NormalizeVersion(got); again != got {
			t.Errorf("NormalizeVersion(%q) = %q, want it unchanged", got, again)
		}
	}
}

func TestIsValidVersion(t *testing.T) {
	for version, want := range map[string]bool{
		"9": true, "010.014": true, "10_14_6": true, "00.00": true,
		"": false, "1.": false, ".1": false, "1..2": false, "01.0beta": false, "v1": false, "-1": false, "١": false,
	} {
		if got := IsValidVersion(version); got != want {
			t.Errorf("IsValidVersion(%q) = %v", version, got)
		}
	}
}

func TestGetMajorVersion(t *testing.T) {
	for _, test := range []struct {
		version string
		major   int
		ok      bool
	}{
		{"010.014", 10, true}, {"10_14", 10, true}, {"00.1", 0, true},
		{"", 0, false}, {"10.x", 0, false}, {"99999999999999999999.1", 0, false},
	} {
		if major, ok := GetMajorVersion(test.version); major != test.major || ok != test.ok {
			t.Errorf("GetMajorVersion(%q) = %d, %v", test.version, major, ok)
		}
	}
}

func TestCompareVersions(t *testing.T) {
	for _, test := range []struct {
		a, b string
		want int
	}{
		{"17.9", "17.10", -1}, {"17", "17.0", 0}, {"17", "17.0.1", -1}, {"010.014", "10_14", 0}, {"00.00", "0", 0},
		{"99999999999999999999", "100000000000000000000", -1},
	} {
		if got := CompareVersions(test.a, test.b); got != test.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", test.a, test.b, got, test.want)
		}
		if got := CompareVersions(test.b, test.a); got != -test.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", test.b, test.a, got, -test.want)
		}
	}
}

func TestIsVersionAtMost(t *testing.T) {
	for _, test := range []struct {
		version, limit string
		want           bool
	}{
		{"9.4", "9", true}, {"9.4", "9.0", false}, {"10.0", "9", false},
		{"10.14.6", "10.14", true}, {"010_014_006", "10.014", true}, {"10.15", "10.14", false},
		{"", "9", false}, {"9", "", false}, {"9.x", "9", false},
	} {
		if got := IsVersionAtMost(test.version, test.limit); got != test.want {
			t.Errorf("IsVersionAtMost(%q, %q) = %v", test.version, test.limit, got)
		}
	}
}
