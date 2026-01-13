package dotenv

import "testing"

func TestLoadDotenv(t *testing.T) {
	if PackageName != "dotenv" {
		t.Error("PackageName is wrong!")
	}
	Read()
	t.Log("Start testing the env package")
}
